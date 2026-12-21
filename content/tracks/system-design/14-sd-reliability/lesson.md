---
id: sd-reliability
title: "Reliability: SLOs, timeouts, retries and circuit breakers"
track: system-design
level: 2
minutes: 60
prerequisites: [sd-observability, sd-load-balancing, sd-queues-async]
skills: [sli-slo-sla, error-budget, availability-math, timeouts, retries-backoff-jitter, retry-budget, idempotency, circuit-breaker, bulkhead, graceful-degradation, load-shedding, zone-failover]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every system you design will call other systems over a network, and every one of
those calls will sometimes be slow or fail. The question an interviewer (and an
on-call night) really asks is: when one small part breaks, does the whole product
go down with it? In most outages the first broken thing is small (a ratings
service, a DNS record, one database replica) and the damage comes from what the
callers do next: they wait forever, they retry all at once, they pile up threads
until they fall over too. This lesson gives you the numbers that define "reliable
enough" (SLOs and error budgets), the availability math for chains and replicas,
and the tools that stop one failure from spreading: timeouts, retries with
backoff and jitter, idempotency, circuit breakers, bulkheads, graceful
degradation, load shedding and zone failover. In the lab you build the retry and
circuit breaker code yourself and do the math Kumar's SRE team uses every month.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's restaurant kitchen gets some things from outside
suppliers by phone: the chutney comes from Lakshmi's shop, the sweets from Mohan's.
When a cook phones Lakshmi, he does not hold the phone forever: after **20 seconds
of ringing he hangs up**. If nobody answered, he **waits a little and calls again**,
and each time he waits longer, and every cook picks a **slightly different wait**, so
ten cooks do not all redial at the same second and jam Lakshmi's line. After **3
failed calls in a row**, the manager sticks a **note on the phone: "Lakshmi's shop
is closed. Do not call for 30 minutes."** When the 30 minutes are up, **one cook
tries once**. If Lakshmi answers, the note comes off; if not, a new 30-minute note
goes up. Each supplier has **its own phone line**, so a stuck call to Lakshmi never
blocks orders to Mohan. While the chutney is missing, the kitchen **still serves
dosa, just without that chutney**. When the dining hall is packed, the guard at the
door **turns new guests away politely** instead of letting 200 people wait two hours.
Every order slip has a **number on it**, so if Lakshmi hears the same order twice she
packs it once. The owner allows the kitchen **10 bad plates a month**; while some of
that allowance is left the cooks may try new dishes, and once it is used up they
stop experimenting and fix the basics.

- network call = a phone call to a supplier (it can ring forever or drop)
- timeout = hang up after 20 seconds (never wait forever)
- retry = call again (only helps if the problem is short-lived)
- exponential backoff = wait 1, 2, 4, 8 minutes between calls (give the supplier room to recover)
- jitter = each cook picks a random wait up to that limit (callers do not come back in one wave)
- circuit breaker = the "do not call for 30 minutes" note (stop calling a dead supplier at all)
- half-open = one cook tries once after the note expires (a single test call)
- bulkhead = a separate phone line per supplier (one stuck call cannot block the others)
- graceful degradation = dosa without chutney (serve the most important part, drop the rest)
- load shedding = the guard turning guests away at the door (say "no" fast instead of failing slowly)
- idempotency key = the number on the order slip (a repeated request is done only once)
- SLO = "at most 10 bad plates a month" (the reliability target)
- error budget = the bad plates still allowed this month (room to take risks)

The tools, side by side:

```
tool                  what it does                                   protects against                  cost / catch
--------------------  ---------------------------------------------  --------------------------------  -------------------------------------
timeout               give up on a call after T ms                   threads stuck forever              too short = false failures
retry                 try the same call again                        short blips (a dropped packet)     more load on a sick service
backoff + jitter      wait base*2^i, random in [0, that]             retry waves hitting all at once    slower recovery for one user
retry budget          retries <= 10% of requests                     retry storms (load x 3, x 27)      some requests fail that might not have
idempotency key       server remembers key -> result                 double charge, double order        storage for keys, key expiry
circuit breaker       stop calling after N failures, test later      hammering a dead service           needs a fallback answer
bulkhead              separate pool per dependency                   one slow dependency eats all       pools must be sized
graceful degradation  serve a smaller page                           a non-critical part is down        product must agree what is optional
load shedding         reject early with 503 / 429                    overload collapse                  some users see an error at once
zone failover         run in 3 zones, move traffic                   a whole data centre lost           spare capacity you pay for
```

🎬 **What the system does, step by step.** TiffinBox's menu page calls the ratings
service to show stars. The call has a 200 ms timeout and a circuit breaker with
threshold 3 consecutive failures and a 30 s reset timeout. At t=0 a bad deploy
makes the ratings service hang (it accepts connections but never answers).

```
event                                         breaker state after it            ratings calls  what the user gets
--------------------------------------------  --------------------------------  -------------  ----------------------------------
t=0.0   bad ratings deploy: it hangs          closed, failures=0                0              (nothing yet)
t=1.0   req A: GET /menu/7, call ratings      waits 200 ms -> timeout           1              menu WITHOUT stars, 205 ms
                                              closed, failures=1
t=2.0   req B: GET /menu/9, call ratings      timeout at t=2.2                  2              menu without stars, 205 ms
                                              closed, failures=2
t=3.0   req C: GET /menu/4, call ratings      timeout at t=3.2 -> 3 in a row    3              menu without stars, 205 ms
                                              OPEN, opened_at=3.2
t=4.0   req D: GET /menu/7                    open: no call at all              3              menu without stars, 5 ms
t=20.0  req E: GET /menu/2                    open: no call                     3              menu without stars, 5 ms
t=33.2  30 s since opened_at                  HALF_OPEN (next call is a test)   3              (nothing yet)
t=34.0  req F: trial call, still hangs        timeout at t=34.2                 4              menu without stars, 205 ms
                                              OPEN again, opened_at=34.2
t=50.0  Kumar rolls back the ratings deploy   still OPEN (it cannot know yet)   4              (ratings is healthy now)
t=55.0  req G: GET /menu/9                    open: no call                     4              menu without stars, 5 ms
t=64.2  30 s since opened_at                  HALF_OPEN                         4              (nothing yet)
t=65.0  req H: trial call answers in 40 ms    CLOSED, failures=0                5              full menu WITH stars, 45 ms
t=66.0  req I: GET /menu/4                    closed, call answers in 40 ms     6              full menu with stars, 45 ms

total: 9 requests, 0 errors shown to users, 4 calls wasted on the broken service (A, B, C, F),
3 requests (D, E, G) answered in 5 ms instead of 205 ms.
```

What if the ratings call had no timeout at all? Requests A, B and C would wait
forever, every new menu request would pile up behind them, the menu service would
run out of worker threads within seconds, and the whole menu page would go down
even though only the stars were broken.

## Learn

### 1. SLI, SLO, SLA: say what "reliable" means in numbers

1. **SLI** (service level indicator): a measurement, always "good events divided by
   valid events". For TiffinBox checkout: `successful checkout requests that finished
   in under 1 s / all checkout requests` (client errors like a wrong OTP are not
   counted as bad).
2. **SLO** (service level objective): the target for that SLI over a window. "99.9% of
   checkout requests are good, measured over 30 days."
3. **SLA** (service level agreement): a contract with a penalty, usually money back.
   It is always looser than the SLO (for example SLO 99.9%, SLA 99.5%), so the team
   gets a warning long before the company owes anyone money.

Never promise 100%. The user's phone, their mobile network and the payment bank
all fail more often than that, so the extra cost buys nothing the user can feel.

### 2. Error budgets: the arithmetic

The **error budget** is `1 - SLO`: the amount of failure you are allowed. A 30-day
month has `30 x 24 x 60 = 43,200` minutes.

| SLO | Bad fraction | Budget per 30 days |
|---|---|---|
| 99% | 1 in 100 | 432 min = 7.2 hours |
| 99.5% | 1 in 200 | 216 min = 3.6 hours |
| 99.9% ("three nines") | 1 in 1,000 | 43.2 min |
| 99.95% | 1 in 2,000 | 21.6 min |
| 99.99% ("four nines") | 1 in 10,000 | 4.32 min |

For request-based SLOs, count requests instead of minutes. If checkout serves 50
million requests a month at 99.9%, `50,000,000 x 0.001 = 50,000` may fail.

How teams use it:
1. Budget left: ship features, run experiments, do risky migrations.
2. Budget spent: freeze risky launches, spend the time on reliability fixes. This
   **error budget policy** is agreed in advance, so nobody argues during an outage.
3. Alert on **burn rate**, how fast the budget is being used. Burn rate 1 spends
   exactly the whole budget in 30 days. Burn rate 14.4 for one hour spends
   `14.4 x 1 h / 720 h = 2%` of the monthly budget: page a human. A slow burn of 1
   over many hours can open a ticket instead.

Worked example: TiffinBox checkout has a 99.9% SLO. A bad deploy causes a 25-minute
outage. Budget left this month: `43.2 - 25 = 18.2` minutes. One more incident like
that and launches stop.

### 3. Availability math: chains and replicas

1. **In series** (you need ALL of them): multiply. Checkout needs the gateway
   (99.95%), the order service (99.9%), payments (99.9%) and Postgres (99.95%):
   `0.9995 x 0.999 x 0.999 x 0.9995 = 0.99700`, about **99.70%**, which is about
   129 minutes of downtime per 30 days. Two 99.9% services in series give
   `0.999 x 0.999 = 0.998` = 99.8%. Every dependency you add lowers the ceiling.
2. **In parallel** (you need ANY ONE): multiply the chances of failure. Two replicas
   at 99% each: both down = `0.01 x 0.01 = 0.0001`, so availability is
   `1 - 0.0001 = 99.99%`.
3. The catch: parallel math assumes the copies fail **independently**. Two replicas
   in the same zone, on the same rack, or running the same bad deploy fail
   together, and then you get 99%, not 99.99%. That is why replicas go in
   different zones and deploys roll out a few machines at a time.

Rule: a service cannot be more available than its hard dependencies in series, so
either make the dependency more available (replicas) or make it soft (degrade
without it).

### 4. Timeouts on every network call

Many HTTP clients wait forever by default: Python's `requests` has no timeout unless
you pass one, and Go's `http.Client` with a zero `Timeout` never times out. A call
with no timeout turns one slow dependency into stuck threads everywhere.

How much damage a slow call does, with Little's law (busy workers = arrival rate x
time each request is held):
1. The menu service gets 500 requests/s and each calls ratings.
2. Ratings hangs. With a 200 ms timeout, `500 x 0.2 = 100` requests wait at any moment.
3. With a 30 s timeout, `500 x 30 = 15,000` wait. A service with 200 worker threads
   is full within half a second.

How to pick the number:
1. Look at the dependency's latency in your metrics, for example ratings p99 = 80 ms.
2. Set the timeout a bit above p99 (here 150-200 ms), so normal slow calls succeed
   and broken ones are cut off.
3. Check it fits the caller's own budget. If the whole menu page must answer in
   500 ms, the ratings timeout cannot be 2 s.
4. Pass a **deadline** down the chain (gRPC does this): if the page has 500 ms and the
   gateway used 120 ms, the next service gets 380 ms, not a fresh 500.
5. Use separate connect and read timeouts. A connect inside one zone takes under a
   millisecond, so a 100 ms connect timeout is generous.

### 5. Retries with exponential backoff and full jitter

Retry only what can succeed next time:
1. Retry: timeouts, connection refused or reset, 503 Service Unavailable, 429 Too Many
   Requests (after its `Retry-After`).
2. Never retry: 400 Bad Request, 401, 403, 404, 422, "card declined". The answer will
   be the same.
3. Retry a write (`POST /orders`) only if it is idempotent (section 7).

**Exponential backoff** doubles the maximum wait each time; **full jitter** picks the
real wait at random between 0 and that maximum:

```
delay_i = random_between(0, min(cap, base x 2^i))       i = 0 for the first retry
base = 100 ms, cap = 2 s:
retry 0: 0..100 ms   retry 1: 0..200 ms   retry 2: 0..400 ms
retry 3: 0..800 ms   retry 4: 0..1600 ms  retry 5: 0..2000 ms (capped)
```

Why the randomness matters: after a 2-minute outage of TiffinBox's notification
service, 10,000 phones reconnect. With a fixed 1 s retry they arrive as one wave of
10,000 every second and knock the service over again. With full jitter they spread
over the whole window and the service recovers.

### 6. Retry storms and retry budgets

Retries multiply across layers. The app tries 3 times, the API gateway tries 3
times for each of those, the order service tries 3 times for each of those:
`3 x 3 x 3 = 27` calls hit a database that is already failing. A small overload
becomes a total one.

Fixes:
1. Retry at **one layer only**, usually the one right above the failing service.
   The layers above pass the error up.
2. Cap attempts per request (3 total is a common choice).
3. Keep a **retry budget** per client: retries may be at most about 10% of requests
   (the Google SRE book suggests this ratio). When the budget is used up, fail fast
   instead of retrying. Envoy and gRPC have this built in.
4. When a server is overloaded, it says so (`503` + `Retry-After`, or a
   "do not retry" error) so callers back off.

### 7. Idempotency: making retries safe

A timeout does not tell you whether the server did the work. Anu's notes API times
out on `POST /notes`; maybe the note was saved and only the answer was lost. A blind
retry creates two notes. For TiffinBox payments it charges a customer twice.

The fix is an **idempotency key**:
1. The client creates a unique key once per user action: `idem-key: 7f3a...`.
2. The server, inside the same transaction as the work, stores `key -> result`.
3. A retry with the same key finds the stored result and returns it without doing
   the work again.
4. Keys expire after a while (for example 24 hours), long after any retry stops.

Stripe's API works exactly like this with its `Idempotency-Key` header. Some
operations are naturally idempotent: `PUT /notes/7 {text}` and `DELETE /notes/7`
give the same result if repeated; `POST` and "add 1" are not.

### 8. Circuit breakers, bulkheads, degradation, shedding

1. **Circuit breaker** (three states). Closed: calls go through, failures are
   counted. Open: after N failures (for example 5 in a row, or 50% of the last 20)
   calls fail at once without touching the network, and the caller uses a fallback.
   Half-open: after a reset timeout (for example 30 s) one trial call goes through;
   success closes the breaker, failure opens it again. It protects the caller's
   threads AND gives the sick service room to recover.
2. **Bulkhead**: separate pools per dependency. The menu service gives ratings at most
   20 concurrent calls and payments its own 50, so a hanging ratings service can
   block 20 threads, not all 200.
3. **Graceful degradation**: decide with product which parts are optional. Ratings
   down: show menus without stars. Recommendations down: show a fixed "popular near
   you" list from cache. Payments down: hide UPI and keep cash on delivery. Order
   placement is never optional, so it gets the most redundancy.
4. **Load shedding**: when in-flight requests pass a limit (say 400 per server), reject
   new ones at once with 503. A "no" in 1 ms is better than a "yes" that times out
   after 10 s, because timed-out work still burns CPU. Shed by priority: during an IPL
   final, drop "browse restaurants" before "place order".

### 9. Failover across zones

A **zone** (availability zone) is a separate data centre in one region, for example
AWS ap-south-1 (Mumbai) has three. Run TiffinBox in 3 zones behind a load balancer.
If one zone dies, the other two take its traffic: each goes from 1/3 to 1/2 of the
load, which is 1.5x. So each zone must normally run at no more than about 66% of its
capacity, or the failover itself overloads the survivors. Postgres keeps a
synchronous or near-synchronous replica in another zone and promotes it when the
primary's zone fails; the load balancer stops sending traffic to failed health checks.

### 10. Trade-offs in one table

| Choice | Gain | Cost |
|---|---|---|
| Short timeout | threads freed fast | false failures on slow but healthy calls |
| Long timeout | fewer false failures | thread pile-ups when a dependency hangs |
| More retries | survives longer blips | multiplies load during real outages |
| Breaker threshold low | fails fast | trips on a few random errors |
| Breaker threshold high | fewer false trips | more calls wasted on a dead service |
| Higher SLO | happier users | much more spare capacity, slower launches |

### 11. How to talk about reliability in a design round

1. State an SLO for the critical path ("99.9% of order placements succeed in under 1 s")
   and turn it into a budget (43.2 min per month).
2. Mark each dependency hard or soft, and give the degraded behaviour for each soft one.
3. Put a timeout on every arrow, derived from p99, and say where retries happen (one
   layer, jittered backoff, retry budget) and that writes carry idempotency keys.
4. Add breakers and bulkheads on calls to dependencies you do not own.
5. Explain zone failover and the spare capacity it needs.

SRE interviews score incident answers in a fixed order: confirm the alert, scope the
impact, **mitigate first** (roll back, shift traffic, turn a flag off, shed load),
and only then look for the root cause, then write a blameless postmortem. A candidate
who starts reading code while checkout is down loses points even if they find the bug.

## Do it
Open the lab: you write backoff with full jitter, a retry helper that never retries
bad input, and a circuit breaker that moves closed -> open -> half-open -> closed,
all tested with fake clocks and fake randomness. Then you work out error budgets and
availability for Kumar's monthly SLO review.

## Check yourself
Take the quiz: error budget minutes, series and parallel availability, which errors
to retry, the full-jitter formula, the breaker states and the incident order.

## Interview angle
Interviewers listen for numbers and failure paths, not tool names. Saying "add a
circuit breaker" earns little; saying "ratings is a soft dependency: 150 ms timeout
from its 80 ms p99, no retries on the page path, a breaker that opens after 5
failures and shows menus without stars" earns a lot. In SRE rounds, mitigate first
and say so out loud, then find the root cause.
