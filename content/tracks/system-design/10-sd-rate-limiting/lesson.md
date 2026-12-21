---
id: sd-rate-limiting
title: Rate limiting
track: system-design
level: 2
minutes: 50
prerequisites: [sd-load-balancing, sd-caching, sd-queues-async, net-http1]
skills: [rate-limiting, fixed-window, sliding-window-log, sliding-window-counter, token-bucket, leaky-bucket, http-429, retry-after, api-gateway]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Anu's notes API serves 50,000 users. One user's buggy sync script sends 3,000
requests a second, Postgres CPU hits 100%, and every other user sees errors. A
bot hits TiffinBox's "send OTP" endpoint a million times, and every SMS costs
money. A **rate limiter** counts requests per caller and rejects the extra ones
with HTTP 429 before they reach anything expensive. It is one of the most
asked system design questions on its own ("design a rate limiter"), and it is
a follow-up in every API design ("how do you stop abuse?"). Interviewers check
that you know the algorithms by their exact behaviour (which one lets bursts
through, which one uses lots of memory), what to key on, where to enforce it,
and what the client sees. In the lab you build three limiters, catch the fixed
window's boundary flaw in a test, and put a token bucket in front of a real
HTTP server that answers 429 with Retry-After.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** An office has a free coffee counter, and a clerk who
must stop any one person from emptying the machine. Every employee shows an
**ID card**. Next to the clerk there is a **small jar of coupons for each
person**. A jar holds at most **5 coupons**, and the clerk drops in **one new
coupon every 2 seconds** into each jar that is not full. One cup costs one
coupon. A person with an empty jar gets a **slip: "come back in 2 seconds"**.
Other clerks in other offices use other rules: one keeps a **register page per
hour** and tears it out at the top of every hour; one writes the **exact time
of every cup** in a notebook and counts the cups of the last 60 minutes; one
lets cups out through a **tap that pours at a fixed speed**, and makes people
queue for it.

- the clerk = the **rate limiter** (decides allow or reject for each request)
- ID card = the **key** (API key, user id, IP address: who is asking)
- the jar = a **token bucket** for that key
- 5 coupons max = **capacity** (the biggest burst allowed at once)
- 1 coupon every 2 seconds = **refill rate** (0.5 tokens per second = the steady speed)
- one cup costs one coupon = each request takes **1 token**
- "come back in 2 seconds" slip = **HTTP 429** with a **Retry-After: 2** header
- register page torn out every hour = **fixed window** counter
- notebook with the exact time of every cup = **sliding window log**
- tap pouring at a fixed speed = **leaky bucket** (smooth output, people wait in line)

The algorithms side by side:

```
algorithm               how it counts                                burst behaviour                      memory per key
----------------------  -------------------------------------------  -----------------------------------  ------------------
fixed window            one counter per key per clock window         up to 2x limit across a window edge  1 counter
                        (12:00-12:01, 12:01-12:02 ...)
sliding window log      time of every allowed request; count those   exact: never more than limit in      up to `limit`
                        younger than the window                      any window                           timestamps
sliding window counter  this window's count + last window's count    close to exact (assumes last window  2 counters
                        weighted by how much of it still overlaps    was evenly spread)
token bucket            tokens refill at rate r up to capacity C;    burst of C at once, then rate r      tokens + time
                        each request takes 1
leaky bucket            requests join a queue that drains at a       none: output is perfectly smooth,    queue of waiting
                        fixed rate; full queue = reject              callers wait instead                 requests
```

🎬 **What the system does, step by step.** Anu's API, key `anu`, token bucket
with capacity 5 and refill 0.5 tokens per second (30 per minute). Before each
request the bucket gains `seconds since last request x 0.5` tokens, never more
than 5. Remaining = whole tokens left. Retry-After = `(1 - tokens) / 0.5`,
rounded up.

```
event                    tokens: refill -> after request          response
-----------------------  ---------------------------------------  ------------------------------------
t=0.0   request 1        new key, full: 5.00 -> 4.00               200  X-RateLimit-Remaining: 4
t=0.1   request 2        4.00 + 0.05 = 4.05 -> 3.05                200  Remaining: 3
t=0.2   request 3        3.05 + 0.05 = 3.10 -> 2.10                200  Remaining: 2
t=0.3   request 4        2.10 + 0.05 = 2.15 -> 1.15                200  Remaining: 1
t=0.4   request 5        1.15 + 0.05 = 1.20 -> 0.20                200  Remaining: 0
t=0.5   request 6        0.20 + 0.05 = 0.25 -> 0.25 (below 1)      429  Retry-After: (1-0.25)/0.5 = 1.5 -> 2
t=1.0   request 7        0.25 + 0.25 = 0.50 -> 0.50 (below 1)      429  Retry-After: 0.5/0.5 = 1.0 -> 1
t=2.0   request 8        0.50 + 0.50 = 1.00 -> 0.00                200  Remaining: 0
t=2.5   request 9        0.00 + 0.25 = 0.25 -> 0.25 (below 1)      429  Retry-After: 2
t=12.5  request 10       0.25 + 5.00 = 5.25, capped at 5 -> 4.00   200  Remaining: 4
                                                                   total: 7 allowed, 3 rejected

the same burst against a FIXED WINDOW of 5 per 60 s, and a SLIDING LOG of 5 per 60 s:
t=59.5  5 requests       fixed: window 0 count 0 -> 5, all 200      log: 5 times logged, all 200
t=60.5  5 requests       fixed: NEW window 1, count 0 -> 5, all 200 log: 5 still younger than 60 s, all 429
                         -> 10 requests in 1 second (2x the limit)  -> 5 in that minute, as promised
t=119.5 1 request        fixed: window 1 count 5 -> 429             log: the 59.5 entries are 60 s old,
                                                                     dropped -> 200
```

What if Anu protects Postgres with a fixed window of 100 per minute? A script
sends 100 requests at 12:00:59 and 100 more at 12:01:00, so the database takes
200 requests in about one second, twice the load the limit was chosen to
allow.

## Learn

### 1. Why limit at all

Four reasons, and an interviewer likes hearing all four:

1. **Abuse.** Password guessing on `/login`, scraping every restaurant menu,
   OTP flooding. An OTP SMS costs money: at an estimated 20 paise each, a
   million fake OTP requests cost TiffinBox about 2 lakh rupees.
2. **Fairness.** One customer's runaway script should not eat the capacity
   paid for by everyone else.
3. **Protecting downstreams.** The payment gateway or the SMS provider has its
   own limit. Going over it gets you errors or a ban, so you limit before you
   call them.
4. **Cost and plans.** Paid APIs (maps, SMS) bill per call, and API products sell
   tiers: free 60 per hour, paid 5,000 per hour (GitHub's REST API uses exactly
   those two numbers for anonymous and signed-in callers).

### 2. What to key on

The key decides whose counter a request uses.

| Key | Good for | Catch |
|---|---|---|
| IP address | anonymous traffic, login pages, floods at the edge | a college hostel or an office shares one NAT IP; attackers rotate IPs; with IPv6, limit per /64 block, not per address |
| User id | signed-in actions (orders, posts) | only after authentication |
| API key | partners and developers; per-plan limits | keys leak; pair with per-IP limits |
| Route | expensive or sensitive endpoints get their own, stricter limit | more config to keep |

Real systems combine them: TiffinBox allows 1,000 requests per minute per IP at
the edge, 100 per minute per user on the API, and 3 OTPs per 10 minutes per
phone number on `/otp`.

### 3. Fixed window

1. Window number = `floor(now / 60)` for a one-minute window.
2. Counter key: `rl:anu:28467301` (user plus window number).
3. Increment; if the result is above the limit, reject.
4. In Redis this is `INCR` plus `EXPIRE 60` on the first increment: tiny and fast.

The flaw, worked: limit 100 per minute. 100 requests at 12:00:59.5 fall in the
12:00 window; 100 more at 12:01:00.5 fall in the new 12:01 window. Both
windows say "100, fine", but 200 requests arrived within one second. **The worst
case across a boundary is 2x the limit.** For a login page that is acceptable;
for a fragile downstream it may not be.

### 4. Sliding window log

1. Keep the time of each allowed request per key (Redis sorted set, or a deque).
2. On a request, drop the times older than the window, count the rest.
3. Allow if the count is below the limit, then add the current time.

It is exact: no 60-second span ever holds more than the limit. The price is
memory. For 1,000,000 API keys at 100 requests per minute, each stored as an
8-byte timestamp: 1,000,000 x 100 x 8 = 800,000,000 bytes = 800 MB, before any
data structure overhead.

### 5. Sliding window counter

Keep only two counters per key: the previous window and the current one. Assume
the previous window's requests were spread evenly, and count the part that still
overlaps the last 60 seconds.

```
estimate = previous_count x (window - seconds_into_current_window) / window + current_count
```

Worked: limit 100 per minute. The previous minute had 80 requests. We are 15 s
into the current minute, which has 30 so far. The last 60 s cover the last
45 s of the previous minute: 80 x 45/60 = 60. Estimate = 60 + 30 = 90, below
100, so allow. Memory: 2 counters x 8 bytes x 1,000,000 keys = 16 MB instead of
800 MB. Cloudflare has written about running this approximation at its scale.
The catch: if the previous minute's 80 requests all came in its last 5 seconds,
the estimate is too low and a short burst slips through.

### 6. Token bucket

Each key has a bucket holding up to **C** tokens (capacity) that refills at
**r** tokens per second.

1. On a request, add `(now - last) x r` tokens, cap at C, set last = now.
2. If tokens >= 1, take one and allow; else reject.
3. Retry-After = `(1 - tokens) / r`, rounded up to whole seconds.

The key property: **most requests in T seconds = C + r x T**. Anu's plan of 100
per minute with capacity 20: r = 100/60 = 1.67 per second, and a new key can
make up to 20 + 100 = 120 requests in its first minute, then 100 per minute
forever. Bursts are allowed on purpose, which suits real clients (an app opening
fires 10 requests at once, then goes quiet). You store only two numbers per key.
AWS API Gateway throttles with a token bucket (default per account and region:
10,000 requests per second steady, burst 5,000), and Stripe has described using
token buckets for its API limits.

### 7. Leaky bucket

Requests go into a queue of fixed size that is drained at a fixed rate, like
water dripping from a hole. A full queue rejects. Output is perfectly smooth,
which is what you want in front of something that cannot take bursts at all
(an old billing system, a strict partner API). The cost: requests wait in the
queue, so latency goes up.

nginx's `limit_req` is a leaky bucket:

```
limit_req_zone $binary_remote_addr zone=perip:10m rate=10r/s;
limit_req zone=perip burst=20 nodelay;
limit_req_status 429;
```

`burst=20` allows 20 extra requests to queue; `nodelay` serves them at once
instead of spacing them out (which makes it behave much like a token bucket).
By default nginx rejects with 503; `limit_req_status 429` gives the correct code.

### 8. The trade-off table

| Algorithm | Accuracy | Bursts | Memory per key | Use when |
|---|---|---|---|---|
| Fixed window | 2x at edges | yes, at window edges | 1 counter | simple limits, login pages, quotas per day |
| Sliding log | exact | no | up to `limit` timestamps | low limits that must be exact (OTP: 3 per 10 min) |
| Sliding counter | approximate | small | 2 counters | high-volume API limits |
| Token bucket | exact for its rule | yes, up to C, by design | 2 numbers | public APIs, the usual default |
| Leaky bucket | exact output rate | no, they queue | a queue | protecting a downstream that needs a smooth rate |

### 9. Where to enforce it

1. **Client**: the polite client honours Retry-After and backs off with jitter.
   Never your only defence: attackers do not use your client.
2. **Edge (CDN, WAF)**: per-IP limits stop floods before they cost you servers.
3. **API gateway**: per API key and plan; one place for every service.
4. **Inside the service**: rules that need business data (3 OTPs per phone
   number, 10 orders per minute per user).
5. **In front of the database**: a fixed connection pool is a limiter too.

Local or shared? Anu runs 10 API servers behind a load balancer, each with an
in-memory limit of 100 per minute. A client spread across all 10 gets up to
1,000 per minute. Either divide (10 per server, only fair if traffic is spread
evenly) or keep the counters in a shared store such as Redis, with an atomic
increment or a small Lua script so two servers cannot both take the last token.
Lesson 16 designs that distributed limiter in full. One decision to make now:
when the limiter store is down, fail open (let requests through) for cheap
reads, and fail closed (reject) for login and OTP, where abuse costs more than
a short outage.

### 10. What the client sees

- **Status 429 Too Many Requests** (defined in RFC 6585). Not 403 (forbidden)
  or 503 (server broken): 429 tells the client it is their rate.
- **Retry-After**: seconds to wait (or an HTTP date), from the HTTP standard
  (RFC 9110).
- **X-RateLimit-Limit**, **X-RateLimit-Remaining**, **X-RateLimit-Reset**: not a
  standard but widely used (GitHub sends them, with Reset as a Unix time). An
  IETF draft defines standard `RateLimit` headers to replace them.
- A JSON body that says which limit was hit, so developers can fix their code.

### 11. How to talk about rate limiting in a design round

1. Say why (abuse, fairness, downstream, cost) and what you key on.
2. Pick the algorithm and say its burst behaviour: "token bucket, capacity 20,
   refill 100 per minute".
3. Say where: edge per IP, gateway per key, service for business rules.
4. Say the response: 429, Retry-After, remaining headers.
5. Say what happens across servers (shared Redis counter) and when the limiter
   store fails (fail open or closed, per route).

## Do it
Open the lab: you build a fixed window, a sliding window log and a token
bucket with a fake clock, prove the fixed window's 2x boundary burst in a test,
do the memory and burst arithmetic for Anu's plan, and put the token bucket in
front of a real HTTP server that returns 429 with Retry-After.

## Check yourself
Take the quiz: which algorithm allows what burst, token bucket arithmetic, the
sliding window counter estimate, keys and the right HTTP response.

## Interview angle
Interviewers want the exact behaviour, not just names: "fixed window lets 2x
through across an edge", "token bucket allows a burst of C then r per second",
"sliding log is exact but costs a timestamp per request". Then where you
enforce it, what key you use, the 429 with Retry-After, and the moment you say
"10 servers with local counters means 10x the limit, so I share counters in
Redis", you have answered the first follow-up before it is asked.
