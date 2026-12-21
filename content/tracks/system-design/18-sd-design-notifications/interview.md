### Q: Design a notification system for a food-delivery app (push, SMS, email, in-app).
**Mode:** no-ai

1. **Requirements:** one API for all services; push, SMS, email, in-app; templates in several languages; prefs and opt-outs per category and channel; campaigns; delivery status. OTPs to the provider in 1-2 s; no duplicates from retries; survive a provider outage.
2. **Estimates:** normal day ~2M notifications (~23/s) plus ~100k OTPs. Diwali push to 2M users in 10 min = 3,333/s. FCM call ~200 ms, so ~667 calls in flight (Little's law), a few async workers. Cost: the same campaign by SMS at ~Rs 0.20 = Rs 4 lakh; push is free; email ~$200 at SES list price.
3. **API:** `POST /v1/notifications {user_id, category, template, params, channels, dedupe_key, send_at}` -> 202 with an id; `GET` status; prefs endpoint; campaign endpoint.
4. **Pipeline:** API -> Kafka -> rules engine (dedupe with Redis `SET NX EX 86400`, opt-outs, quiet hours in the user's zone, marketing cap, render) -> queues per channel and priority -> workers -> provider adapters -> delivery reports into a delivery log. Retries with exponential backoff and jitter, DLQ after the last attempt.
5. **Reliability:** two SMS providers with a circuit breaker for critical traffic; temporary vs permanent errors; worker checks status before sending; alert on OTP queue age and DLQ size.
6. **India:** SMS templates and sender headers registered on DLT, template id sent with each SMS; promotional SMS only 10:00-21:00.

**Follow-ups:**
- Why 202 and not 200? (The API only accepts the job; sending happens later. 200 would promise more than we did.)
- Where do held night-time offers go? (A scheduler table keyed by release time, 08:00 in the user's zone; it re-publishes them.)
- How do you keep a template change from breaking queued jobs? (Versioned templates; the job stores the version.)

### Q: The SMS provider starts returning 503 for 40% of requests at 9 p.m. on Diwali. What happens and what do you do?
**Mode:** no-ai

The workers see temporary errors and retry with backoff (1 s, 2 s, 4 s + jitter), so most messages still go out on a later attempt but latency rises and the queue ages. The circuit breaker for provider A counts failures; past the threshold it opens and critical traffic (OTPs) goes to provider B at once, because an OTP expires in 5 minutes. Bulk SMS (if any) can wait or be paused. Alerts fire on OTP queue age (over 5 s) and provider error rate. After A recovers, the breaker half-opens and lets a few requests through before switching back. Afterwards: check that jitter stopped synchronised retry waves and that B had enough throughput agreed in the contract.

**Follow-ups:**
- Why not retry immediately in a tight loop? (It hammers a struggling provider and delays everything; backoff with jitter spreads the load.)
- What if both providers fail? (OTP falls back to another channel the user has, like email or a voice call; show "try again" in the app; page the on-call.)

### Q: How do you make sure a user never gets the same notification twice?
**Mode:** no-ai

Two places create duplicates. (1) **Producers retry:** the caller passes a dedupe key built from facts (`order:TB-1001:delivered`), and the rules engine does `SET dedupe:{key} NX EX 86400`; if the key exists, drop the event. A random id per attempt would not work. (2) **Workers retry:** a worker can crash after the provider accepted the message but before marking it SENT. Check the row's status before sending, use a short lease on the job, and pass our notification id as the provider's client reference where supported. Even then, delivery is at-least-once, not exactly-once; a rare duplicate OTP is harmless, a duplicate charge would not be, which is why notifications never trigger money movement.

**Follow-ups:**
- Why 24 hours for the key? (Longer than any realistic retry window, short enough to keep Redis small.)
- Should an event that was held for quiet hours record its key? (Only when it is actually sent, or the morning release would be blocked as a duplicate.)

### Q: How would you build preferences, quiet hours and frequency caps?
**Mode:** no-ai

Preferences per user: language, IANA time zone (`Asia/Kolkata`), and opt-outs as category -> set of channels. OTPs cannot be opted out. Quiet hours 22:00-08:00 in the user's zone, applied to marketing only; the check is `hour >= 22 or hour < 8` because it wraps midnight; held messages go to a scheduler. Frequency cap: a Redis sorted set per user of marketing send times; drop entries older than an hour, count the rest, send only if under 3; count only messages actually sent. All of it lives in the rules engine before any queue, so we never pay for a message we were going to drop.

**Follow-ups:**
- What if the user travels to Dubai? (Use the device's current zone if the app reports it, else the stored one; err towards not waking people.)
- What about a weekly cap too? (A second sorted set or a daily counter key with a TTL; same check.)

### Q: An AI assistant wrote this worker for the SMS queue. Review it.
**Mode:** ai-pair

```python
def worker():
    while True:
        job = queue.pop()
        for attempt in range(10):
            try:
                provider_a.send(job["phone"], job["text"])
                break
            except Exception:
                time.sleep(1)
        db.update(job["id"], status="SENT")
```

Flaws I would point out:
1. **Marks SENT even when all 10 attempts failed.** The status lies and nothing is retried later. Fix: only mark SENT on success; after the last attempt, mark FAILED and push the job to the DLQ.
2. **Retries every error, including permanent ones** (invalid number, unregistered). Fix: classify errors; retry only timeouts, 429 and 5xx.
3. **Fixed 1 s sleep, no backoff, no jitter**, and the sleep blocks the worker for up to 10 s per job, so the queue backs up. Fix: exponential backoff with jitter, and re-enqueue with a delay instead of sleeping inside the worker.
4. **Only provider A.** If A is down, OTPs fail. Fix: a circuit breaker per provider and failover to B for critical jobs.
5. **Pops before doing the work.** A crash loses the job. Fix: take a lease (visibility timeout) and ack only after the status is written; check the row's status first so a redelivered job is not sent twice.
6. **No DLT template id.** In India the SMS would be blocked by operator scrubbing. Fix: send the registered template id with each SMS.

How I would verify: tests with a fake provider that (a) fails permanently once: assert no retry and status FAILED, (b) fails with 503 twice then succeeds: assert 3 attempts with growing delays and status SENT, (c) is fully down: assert the job lands in the DLQ and status is not SENT, (d) has provider A's breaker open: assert the OTP goes to B. A fake clock keeps the tests instant, as in the lab.

**Follow-ups:**
- How do you test backoff without waiting? (Inject the clock and the sleep function; assert the requested delays.)
- What metric would have caught flaw 1 in production? (DLR delivery rate dropping while SENT stays high.)
