### Q: Define an SLI, an SLO and an SLA for TiffinBox checkout, and explain how you would use the error budget.
**Mode:** no-ai

1. SLI: `good checkout requests / valid checkout requests`, where good means HTTP 2xx and finished in under 1 s, and valid excludes client errors like a wrong OTP or an expired cart. Measured at the load balancer, so it includes our own slow servers.
2. SLO: 99.9% good over a rolling 30 days. Error budget: 0.1%, which is 43.2 minutes of full outage, or 50,000 bad requests if we serve 50 million a month.
3. SLA: 99.5% in the contract with restaurant partners, with fee credits below it. It is looser than the SLO so we act long before we owe money.
4. Use: while budget remains we ship features and do risky migrations. Alerts fire on burn rate: 14.4x for 1 hour (2% of the month's budget gone) pages on-call; a slow 1x-2x burn over a day opens a ticket. When the budget is spent, the error budget policy freezes risky launches and the team works on the top causes from postmortems.

**Follow-ups:**
- Why not 99.99%? (4.32 min a month leaves no room for one bad deploy; the user's network and the payment bank fail more often than that, so they would not notice the difference, but we would pay for much more spare capacity.)
- What if the SLO is met but users complain? (The SLI is measuring the wrong thing, for example server time instead of app-to-confirmation time; fix the SLI.)

### Q: The ratings service hangs after a bad deploy and TiffinBox's menu page p99 goes from 300 ms to 8 s. Walk me through it.
**Mode:** no-ai

Mitigate first, then root cause.
1. Confirm and scope: dashboards show menu p99 at 8 s, error rate rising, ratings p99 at the timeout; all zones; started 10:42, matching the ratings deploy.
2. Mitigate: roll back the ratings deploy. If that takes minutes, turn off the "show ratings" flag so the menu page stops calling it.
3. Why the whole page got slow: the ratings call had a 10 s timeout and no breaker. With 500 requests/s, `500 x 10 = 5,000` requests were waiting on ratings, far more than the 200 worker threads, so even menus that did not need ratings queued up.
4. Fixes after: timeout 150 ms from ratings' p99 of 80 ms, no retries on the page path, circuit breaker (open after 5 consecutive failures, half-open after 30 s), bulkhead of 20 concurrent ratings calls, and the menu renders without stars on any ratings failure. Canary deploys for ratings so a bad build reaches 5% of traffic first.
5. Blameless postmortem with these actions and owners.

**Follow-ups:**
- How do you test the fallback before the next incident? (Fault injection in staging and a small game day in production: make ratings hang and check the menu still loads in time.)
- Would retries have helped? (No: the service was hanging, so retries tripled the waiting work.)

### Q: How would you set timeouts and retries for app -> API gateway -> order service -> Postgres?
**Mode:** no-ai

1. Start from the user's budget: placing an order must answer in 2 s.
2. Each hop gets a timeout a bit above the p99 of the hop below and inside what is left of the deadline: Postgres query 300 ms (p99 60 ms), order service to Postgres 300 ms, gateway to order service 1 s, app to gateway 2 s. The gateway passes the remaining deadline down (gRPC deadlines or a header), so no hop works on a request the user has given up on.
3. Retries at one layer only: the order service retries Postgres once on a connection error, with jittered backoff (`random(0, min(cap, base x 2^i))`). The gateway and the app do not retry the order call automatically; the app shows "checking your order" and asks the order status endpoint.
4. A retry budget of 10% per client so an outage cannot triple the load. Every order request carries an idempotency key so a retry never places two orders.

**Follow-ups:**
- What happens if every layer retries 3 times? (3 x 3 x 3 = 27 calls per user action land on a database that is already failing: a retry storm.)
- Why jitter and not a fixed 1 s wait? (After an outage, all clients would return in the same second and knock the service over again.)

### Q: A customer pays for a TiffinBox order through UPI, the request times out, and the app retries. How do you make sure they are not charged twice?
**Mode:** no-ai

The timeout does not tell the app whether the payment happened. So:
1. The app creates an idempotency key once when the user taps Pay (a UUID), and sends it with every try.
2. The payment service, in one database transaction, inserts `(key, status=pending)` with a unique constraint, calls the payment gateway with the same key as its own reference, then stores the result.
3. A retry with the same key hits the unique constraint, reads the stored row and returns the same result. If the first try is still pending, it returns "in progress" and the app polls.
4. Keys are kept for 24 hours or more. A reconciliation job compares our payments with the gateway's settlement report daily, so any mismatch is found and refunded.

**Follow-ups:**
- Why not deduplicate on (user, amount)? (Two real orders of the same amount would be merged; the key must be per action.)
- Where must the key check happen relative to the charge? (Before it, in the same transaction that records the attempt; checking after charging is too late.)

### Q: An AI assistant wrote this retry helper for the payments client. Review it.
**Mode:** ai-pair

```python
def call_payments(payload):
    while True:
        try:
            r = requests.post(PAYMENTS_URL, json=payload)
            r.raise_for_status()
            return r.json()
        except Exception:
            time.sleep(1)
```

Flaws I would point out:
1. No timeout on `requests.post`: requests waits forever by default, so a hanging payments service blocks this thread for good. Fix: `timeout=(0.1, 1.0)` (connect, read).
2. `while True` never gives up, so one outage keeps every caller looping forever. Fix: at most 3 attempts in total, then raise.
3. It retries every exception, including 400/422 and "card declined", which can never succeed. Fix: retry only timeouts, connection errors, 503 and 429.
4. Fixed 1 s sleep with no jitter: after an outage all clients retry in lockstep. Fix: full jitter, `random.uniform(0, min(cap, base * 2 ** i))`.
5. Retrying a `POST` that moves money without an idempotency key can charge twice. Fix: create the key once per user action and send it on every try.
6. No circuit breaker or retry budget, and no logging or metric of retries, so a storm would be invisible. Fix: wrap it in a breaker and count retries.

How I would verify: unit tests with a fake `sleep`, a fake random generator and a fake server, like the lab: assert 3 calls then the error is raised, no retry on 400, delays within the jitter bounds, the same idempotency key on every try, and a timeout on a server that never answers.

**Follow-ups:**
- Where would you put the circuit breaker? (Around this client, shared by all requests in the process, with a fallback such as "payment pending, we will confirm by SMS".)
- How would you test the timeout? (Start a fake server that accepts and never answers, assert the call fails in about the read timeout.)

### Q: TiffinBox runs in three zones in Mumbai. How much spare capacity do you need, and what happens when a zone fails?
**Mode:** no-ai

With load split evenly, each zone carries 1/3. If one zone fails, the other two carry 1/2 each, which is 1.5x their normal load. So each zone must normally run at no more than about 66% of its capacity (100 / 1.5), plus room for spikes like an IPL final. On failure: load balancer health checks stop sending traffic to the dead zone within seconds; autoscaling adds instances in the survivors; the Postgres replica in another zone is promoted (expect tens of seconds of write errors, so clients retry with idempotency keys); Redis fails over to its replica. Two independent zones at 99.9% give in theory `1 - 0.001^2 = 99.9999%` for that tier, but only if deploys and config changes also roll out zone by zone; a global bad config breaks all zones together.

**Follow-ups:**
- Why not run two zones at 90%? (Losing one would put 180% on the other: a second outage.)
- What about a whole region failing? (Warm standby in another region with async replication; accept a few seconds of data loss (RPO) and minutes to switch DNS (RTO), and practise the switch.)
