---
id: sd-design-rate-limiter
title: "Design a distributed rate limiter"
track: system-design
level: 3
minutes: 75
prerequisites: [sd-rate-limiting, sd-caching, sd-reliability, dbms-transactions-acid]
skills: [distributed-rate-limiting, redis-atomic-ops, redis-lua, race-conditions, fail-open-fail-closed, hot-keys, multi-region-limits, rate-limit-headers]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Lesson 10 taught the algorithms (fixed window, sliding window, token bucket) on one
machine. Real APIs run on many servers, so the counter must be shared, and that is
where the interview gets interesting: the read-then-write race that lets twice the
limit through, the atomic Redis operations that fix it, the extra network hop on
every request, one huge customer whose key melts one Redis shard, and the question
every interviewer asks: "Redis is down. Do you let everyone in or no one?" This
lesson designs the limiter for TiffinBox's public API end to end. In the lab you
watch a naive shared counter let 200 requests through a limit of 100, make it
atomic so exactly 100 pass, write the fail-open / fail-closed policy, and size the
Redis.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The college canteen has **4 serving counters**. Each
student may take **3 free lunches a week**. The tally of who had how many is kept in
**one notebook in the office**, and each counter clerk **phones the office** before
serving. One day two clerks phone at the same second about Ravi: both hear "2 so
far", both serve him, both say "write 3". Ravi got **4 lunches**, and the notebook
says 3. The fix: the office clerk does **"check and tick" as one action**: "if
below 3, tick and say yes, else say no", and answers one phone at a time. Phoning
takes time, so for a student who comes very often each counter keeps **its own small
tally** and phones the office **once every few minutes** with the total. If the
office phone is **dead**, each counter needs a rule: free water is **served anyway**,
but free meal coupons (which cost money) **stop**. The Mysuru campus has **its own
office and notebook**. The limits are pinned on a **notice board** that the office
can change without closing the canteen. And the clerk tells each student "**1 lunch
left this week, resets Monday**".

- serving counter = an API gateway server (40 of them behind the load balancer)
- student = an API key (or an IP address, or a user id)
- office notebook = the shared counter store (Redis)
- phoning the office = one network round trip per request (~0.5 ms in the same zone, estimate)
- two clerks hearing "2" = the read-then-write race (lost update, more than the limit gets in)
- "check and tick as one action" = an atomic operation (INCR, or a Lua script)
- counter's own small tally = local pre-check with periodic sync (fewer calls, small overshoot)
- dead office phone = Redis down or too slow
- water served anyway = fail-open (allow the request)
- meal coupons stop = fail-closed (reject the request)
- Mysuru office = a second region with its own Redis (per-region limits)
- notice board = rule config with hot reload (change limits without a deploy)
- "1 left, resets Monday" = response headers (RateLimit-Remaining, RateLimit-Reset, Retry-After)

Where the limiter can live:

```
placement                    how it works                                  good                            catch
---------------------------  --------------------------------------------  ------------------------------  ----------------------------------
in each app server, local    a dict per process                            zero latency, no dependency     40 servers = 40x the limit
gateway middleware + Redis   nginx / Envoy / Kong filter calls Redis       one place, before the app       gateway team owns rule logic
sidecar + Redis              a proxy next to each service (service mesh)   per-service limits, same code   one more process per pod
central rate-limit service   gateways ask it over gRPC (Envoy's global     rules and logic in one place    one more network hop and service
                             rate limit service), it talks to Redis                                         that must never go down

when Redis is down:
fail-open     allow every request             API stays up; abuse and costs are unguarded
fail-closed   reject every request            safe for money/abuse; a Redis outage = an API outage
local limit   each gateway enforces limit/N   middle ground; uneven load balancing makes it rough
```

🎬 **What the system does, step by step.** Limit: 3 requests per minute for
API key `anu`. Two gateways, G1 and G2. The key is `rl:anu:1900` (the 19:00
minute). First the naive version (GET, decide, SET), then the atomic one.

```
NAIVE (GET then SET)                         Redis after it          G sees  result
-------------------------------------------  ----------------------  ------  ----------------------------
19:00:00.000  G1 GET rl:anu:1900             {}                      0       0 < 3, will allow
19:00:00.001  G2 GET rl:anu:1900             {}                      0       0 < 3, will allow
19:00:00.002  G1 SET rl:anu:1900 1           {anu:1900=1}            -       request 1 ALLOWED
19:00:00.003  G2 SET rl:anu:1900 1           {anu:1900=1}            -       request 2 ALLOWED (lost update)
19:00:00.010  G1 GET -> 1, SET 2             {anu:1900=2}            1       request 3 ALLOWED
19:00:00.011  G2 GET -> 2                    {anu:1900=2}            2       2 < 3, will allow
19:00:00.012  G1 GET -> 2                    {anu:1900=2}            2       2 < 3, will allow
19:00:00.013  G2 SET 3                       {anu:1900=3}            -       request 4 ALLOWED
19:00:00.014  G1 SET 3                       {anu:1900=3}            -       request 5 ALLOWED
                                             5 allowed, limit 3, the counter says 3

ATOMIC (INCR, then EXPIRE NX on the first)   Redis after it          INCR    result
-------------------------------------------  ----------------------  ------  ----------------------------
19:00:00.000  G1 INCR rl:anu:1900            {anu:1900=1, ttl 60}    1       1 <= 3 ALLOWED, Remaining: 2
19:00:00.001  G2 INCR rl:anu:1900            {anu:1900=2}            2       2 <= 3 ALLOWED, Remaining: 1
19:00:00.010  G1 INCR                        {anu:1900=3}            3       3 <= 3 ALLOWED, Remaining: 0
19:00:00.011  G2 INCR                        {anu:1900=4}            4       4 > 3 -> 429, Retry-After: 60
19:00:00.012  G1 INCR                        {anu:1900=5}            5       5 > 3 -> 429, Retry-After: 60
19:00:30.000  G2 INCR                        {anu:1900=6}            6       6 > 3 -> 429, Retry-After: 30
19:01:00.000  key rl:anu:1900 expires        {}                      -       (the 19:00 window is over)
19:01:00.200  G1 INCR rl:anu:1901            {anu:1901=1, ttl 60}    1       new window: ALLOWED, Remaining: 2
                                             exactly 3 allowed in the 19:00 window
```

What if the gateway runs INCR and crashes before EXPIRE? The key never expires:
with one key per user (`rl:anu`) the counter only grows and Anu stays blocked
forever after her first 3 requests; with one key per minute the dead keys pile up
and waste Redis memory.

## Learn

### 1. Requirements for TiffinBox's public API

TiffinBox opens a public API for restaurant partners and delivery aggregators.

Functional:
1. Limit per API key: default 100 requests per minute, big partners 1,000.
2. Limit per IP for calls without a key (login, OTP): `POST /auth/otp/send` at most 5
   per 15 minutes per phone number, because each OTP SMS costs money.
3. Rejected requests get `429 Too Many Requests` with headers that say when to retry.
4. Rules change without a deploy.

Non-functional:
1. Shared across all 40 gateway servers: the limit is per key, not per server.
2. Added latency: under 1 ms at p50, a few ms at p99.
3. Accuracy: a few percent over the limit is acceptable for normal keys; OTP limits
   must be strict.
4. The limiter must never be the reason the API is down.

### 2. Why local counters are not enough

With 40 gateways behind a round-robin load balancer and a local limit of 100 per
minute on each, one key can get `40 x 100 = 4,000` requests per minute. Dividing the
limit (`100 / 40 = 2.5` per gateway) breaks as soon as traffic is uneven (keep-alive
connections stick to one gateway) or autoscaling changes 40 into 55. So the count
must live in one shared place that every gateway can update in well under a
millisecond: Redis.

### 3. The race in read-then-write

The naive code is `count = GET key; if count < limit: SET key count + 1; allow`.
Between the GET and the SET, other gateways run the same lines.
1. G1 reads 2. 2. G2 reads 2. 3. Both decide "allowed". 4. Both write 3.
Two requests passed, the counter moved by one. Under real load, with many gateways
in lock-step, a limit of 100 can let 200 or more through (the lab shows all 200 of
200 getting through a limit of 100). This is the same lost-update problem as two
bank transfers without a transaction (dbms-transactions-acid).

### 4. Atomic operations fix it

Redis runs commands one at a time on its main thread, so a single command is
atomic: no other client's command runs in the middle of it.

1. **Fixed window with INCR**: `INCR rl:anu:1900` adds one and returns the new value
   in one step. Allow if the value is at most the limit. Then set the expiry only on
   the first increment: `EXPIRE rl:anu:1900 60 NX` (the `NX` option exists since
   Redis 7.0), or send `INCR` and `EXPIRE` together in a `MULTI`/`EXEC` transaction.
   Send both in one pipeline so it costs one round trip.
2. **Token bucket with a Lua script**: Redis runs a whole Lua script atomically.
   The script reads `tokens` and `last_refill` from a hash, adds the refill, takes a
   token if there is one, writes both back and returns allowed/denied plus tokens
   left. Load it once with `SCRIPT LOAD` and call it with `EVALSHA` (one round trip):

```
local b = redis.call('HMGET', KEYS[1], 'tokens', 'ts')
local cap, rate, now = tonumber(ARGV[1]), tonumber(ARGV[2]), tonumber(ARGV[3])
local tokens = tonumber(b[1]) or cap
local ts = tonumber(b[2]) or now
tokens = math.min(cap, tokens + (now - ts) * rate)
local ok = 0
if tokens >= 1 then tokens = tokens - 1; ok = 1 end
redis.call('HSET', KEYS[1], 'tokens', tokens, 'ts', now)
redis.call('EXPIRE', KEYS[1], math.ceil(cap / rate) * 2)
return {ok, math.floor(tokens)}
```

3. **Clock**: if each gateway passes its own `now`, clock differences between
   gateways leak into the math. Either keep gateway clocks synced with NTP (a few ms
   of drift is harmless for per-minute limits) or read Redis's own `TIME` inside the
   script.
4. **Redis Cluster**: all keys a script touches must hash to the same slot. Put the
   identifying part in braces, `rl:{anu}:1900`, so related keys stay together.

### 5. The latency budget

Every request now pays one Redis round trip: about 0.2-1 ms inside a zone
(estimate; measure yours). Rules for keeping it small:
1. Redis in the same zone as the gateways, persistent connection pools, pipelined
   commands.
2. A strict timeout on the Redis call (for example 5 ms). A limiter that waits 2 s
   for Redis has turned a Redis hiccup into an API outage.
3. Check the limit before any expensive work (authentication lookups aside), so
   rejected requests cost almost nothing.

### 6. Hot keys and local pre-checks

One key lives on one Redis shard. If a big aggregator sends 20,000 requests/s with
one key, all 20,000 operations/s hit one shard, while the other shards are idle.
Two fixes:
1. **Local pre-check with periodic sync**: each gateway counts locally and sends
   `INCRBY rl:{bigagg}:1900 <local count>` every 100 ms, reading back the global total.
   Between syncs it allows only while its last known total plus its local count is
   under the limit. With 40 gateways that is `40 x 10 = 400` writes/s for that key
   instead of 20,000. The price: up to 100 ms of stale view, so a small overshoot
   near the limit.
2. **Split the key**: `rl:{bigagg:0..9}` with a limit of 1/10 each, spread over shards;
   each gateway picks a sub-key at random. Coarser, but simple.

Also: once a key is over its limit, cache "denied until 19:01" in the gateway's
memory, so a client hammering after its 429 does not cost a Redis call per request.

### 7. Fail-open, fail-closed, or local

Redis will go down or slow down. Decide per route, in advance:

| Route | Policy when Redis is down | Why |
|---|---|---|
| `GET /restaurants/*/menu`, search | fail-open | blocking browsing hurts every user; abuse costs little |
| `POST /auth/otp/send`, login | fail-closed | each OTP is a paid SMS; login floods are an attack |
| `POST /orders` | local limit per gateway | keep taking orders, but cap each server |

A circuit breaker on the Redis client (lesson 14) makes the switch fast: after a few
timeouts, stop calling Redis for 10 s and apply the policy directly. Alert on it:
running fail-open silently for a day is an incident.

### 8. Multi-region

TiffinBox serves from Mumbai and Hyderabad.
1. **Per-region limits** (default): each region has its own Redis and enforces the
   limit on its own traffic. A key that sends to both regions can get up to twice the
   limit; split the limit by expected share (say 70/30) if that matters.
2. **Global limits**: sync counts across regions asynchronously every second or so.
   A synchronous cross-region check on every request would add a round trip of tens
   of milliseconds (estimate) and make each region depend on the other.
3. Use strict global limits only where money is at stake (OTP SMS per phone number),
   and keep those on one home region.

### 9. Rules, reload and headers

1. Rules live in a versioned config (a YAML file in git, served through a config
   store such as etcd): `{match: "/auth/otp/send", key: "phone", limit: 5, window: "15m",
   on_store_down: "closed"}`. Gateways watch it and reload in seconds, keeping the old
   rules if the new file fails validation.
2. New rules start in **shadow mode**: they log "would reject" without rejecting, so
   you see who would be hit before you turn them on.
3. Headers: `429 Too Many Requests` (defined in RFC 6585) with `Retry-After: 30`, plus
   `RateLimit-Limit`, `RateLimit-Remaining` and `RateLimit-Reset` (an IETF draft; many
   APIs still send `X-RateLimit-*`). Good clients use them to slow down instead of
   retrying blindly.

### 10. Sizing the Redis (worked example)

Estimates for an IPL final evening: 60,000 requests/s at peak, 2 commands each (INCR
and EXPIRE), 500,000 active keys with 2 windows alive each, about 100 bytes per key
with overhead, and a target of at most 50,000 commands/s per shard.
1. Commands: `60,000 x 2 = 120,000/s`.
2. Shards: `120,000 / 50,000 = 2.4`, round up to **3**, each with a replica.
3. Memory: `500,000 x 2 x 100 B = 100 MB`. Tiny: the limit is CPU per shard, not memory.
4. With a Lua token bucket it is 1 command per request: 60,000/s, so 2 shards.

### 11. Trade-offs

| Decision | Option A | Option B |
|---|---|---|
| Algorithm | fixed window INCR: 1 key, cheap, bursty at window edges | token bucket Lua: smooth, 1 script call, more logic |
| Accuracy vs cost | Redis on every request: exact, +0.5 ms | local pre-check: fewer calls, small overshoot |
| Redis down | fail-open: available, unguarded | fail-closed: guarded, unavailable |
| Regions | per-region: fast, independent, up to Nx the limit | global: accurate, slower, coupled |

### 12. How to talk about it in a design round

1. Pin the requirements: per key or per IP, the limits, strictness, latency budget.
2. Place it (gateway middleware with Redis) and say why local counters fail.
3. Show the race and the atomic fix (INCR with expiry, or a Lua token bucket).
4. Give numbers: one round trip of ~0.5 ms, 120,000 commands/s, 3 shards, 100 MB.
5. Handle hot keys, the Redis-down policy per route, multi-region, rule reload and
   headers. Close with the trade-off you chose and why.

## Do it
Open the lab: run a load test where 4 processes share a naive counter and let all
200 requests through a limit of 100, make the counter atomic so exactly 100 pass,
write the fail-open / fail-closed policy with tests, and size the Redis for an IPL
evening.

## Check yourself
Take the quiz: the read-then-write race, which Redis operations are atomic, the
INCR/EXPIRE trap, fail-open versus fail-closed, hot keys and the sizing math.

## Interview angle
The algorithm is lesson 10; this round is scored on the distributed parts. Say out
loud where the race is and how INCR or a Lua script removes it, give the latency and
capacity numbers, choose fail-open or fail-closed per route with a reason, and
explain what a single huge customer does to one Redis shard. Candidates who stop at
"use a token bucket in Redis" leave most of the points on the table.
