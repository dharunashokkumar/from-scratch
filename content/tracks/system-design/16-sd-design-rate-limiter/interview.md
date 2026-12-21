### Q: Design a rate limiter for TiffinBox's public API that runs on 40 gateway servers.
**Mode:** no-ai

1. Requirements: per API key (100/min default, 1,000 for big partners), per phone number on `POST /auth/otp/send` (5 per 15 min, strict), 429 with headers, rules changeable without a deploy, under 1 ms added at p50, a few percent overshoot fine except for OTP, and the limiter must never take the API down.
2. Placement: middleware in the API gateway (Envoy/nginx/Kong), before any expensive work. Local counters do not work: 40 servers x 100 = 4,000 per minute per key.
3. Store: Redis Cluster in the same zone. Fixed window: `INCR rl:{key}:{minute}` plus `EXPIRE 60 NX` in one pipeline (one round trip, ~0.5 ms). Smooth limits: a token-bucket Lua script called with EVALSHA, atomic in Redis.
4. Numbers: 60,000 requests/s at peak x 2 commands = 120,000 commands/s; at 50,000 per shard that is 3 shards with replicas; 500,000 keys x 2 windows x 100 B = 100 MB.
5. Hot keys: a local pre-check that syncs every 100 ms (40 x 10 = 400 writes/s instead of 20,000), and a "denied until" memo in each gateway after a 429.
6. Failure: 5 ms timeout and a circuit breaker on Redis; per-route policy: menus fail open, OTP and login fail closed, orders fall back to a local per-gateway limit. Alert whenever the fallback is active.
7. Multi-region: per-region Redis and limits; global strict limits only for OTP, kept in one home region.
8. Rules in git + etcd with hot reload and shadow mode; headers `Retry-After`, `RateLimit-Limit/Remaining/Reset`.

**Follow-ups:**
- Why not a central rate-limit service? (Fine too, like Envoy's global rate limit service, but it adds a hop and a service that must be as available as the gateway; I start with the gateway calling Redis directly.)
- How do you test it? (Load test with many concurrent clients on one key and assert the allowed count, like the lab; chaos test with Redis killed and check each route's policy.)

### Q: Explain the race condition in a shared-counter limiter and every way you know to fix it.
**Mode:** no-ai

The naive code does `GET count; if count < limit: SET count + 1`. Two gateways can both GET the same value, both allow, and both SET the same new value: two requests pass and the counter moves by one. With many gateways in lock-step, a limit of 100 can let 200 through. Fixes:
1. A single atomic command: `INCR` returns the new value; allow if it is at most the limit.
2. A Lua script for logic that needs several steps (token bucket): Redis runs the whole script without other commands in between.
3. `MULTI/EXEC` to send INCR and EXPIRE together, or `WATCH` for optimistic check-and-set (retry if the key changed), which costs extra round trips under contention.
4. In a SQL database: a single conditional `UPDATE ... SET count = count + 1 WHERE key = ? AND count < ?` and check the affected row count, or `SELECT ... FOR UPDATE` / `BEGIN IMMEDIATE` to lock first (the lab does the UPDATE version).

**Follow-ups:**
- Why is `WATCH` worse than `INCR` here? (Under heavy contention on one key most transactions abort and retry, multiplying round trips.)
- Does INCR need a lock in Redis? (No: commands run one at a time on the main thread.)

### Q: Redis goes down during the IPL final. What does the limiter do?
**Mode:** no-ai

It was decided before the incident, per route:
1. The Redis client has a 5 ms timeout and a circuit breaker; after a few failures it stops calling Redis for 10 s, so gateways do not stack up waiting.
2. Browsing routes (menus, search, restaurant lists): fail open. Blocking them during the biggest evening of the year would be a self-inflicted outage, and their abuse costs little.
3. `POST /auth/otp/send` and login: fail closed. Each OTP is a paid SMS and login floods are attacks; users see "try again in a minute".
4. `POST /orders`: each gateway enforces a local limit (the key's limit divided by the number of gateways, with some slack), so orders keep flowing but no key gets unlimited access.
5. An alert fires the moment any gateway is in fallback; on-call restores Redis (promote the replica). Afterwards the postmortem asks why one Redis shard failure affected all keys.

**Follow-ups:**
- Why not just retry Redis until it answers? (Waiting turns a Redis outage into an API outage; requests pile up behind the limiter.)
- How do you know the fallback works? (A game day: kill the Redis primary in staging under load and check each route's behaviour and the alert.)

### Q: One delivery aggregator sends 20,000 requests per second with a single API key. What breaks and how do you fix it?
**Mode:** no-ai

All 20,000 operations per second for that key land on one Redis shard (one key maps to one slot), so that shard's CPU and latency climb while other shards idle, and every key on that shard gets slower. Fixes:
1. Local pre-check: each of the 40 gateways counts that key locally and syncs with `INCRBY` every 100 ms: 400 writes/s instead of 20,000. Between syncs a gateway allows only while its last known global total plus its local count is under the limit. Overshoot is bounded by roughly one sync interval of traffic.
2. Once the key is over its limit, cache "denied until the window ends" in each gateway, so its extra requests cost no Redis call.
3. Or split the key into 10 sub-keys on different shards, each with a tenth of the limit.
4. Commercially: give that partner its own dedicated limit tier and ask it to spread work across keys.

**Follow-ups:**
- How big is the overshoot with 100 ms syncs? (At most about what the gateways admit in 100 ms before seeing the new total; at 20,000 requests/s that is up to ~2,000 requests near the limit, so use a shorter interval as the key nears its limit.)
- Would a token-bucket Lua script avoid the hot key? (No: it is still one key on one shard; it only changes the algorithm.)

### Q: An AI assistant wrote this Redis limiter middleware. Review it.
**Mode:** ai-pair

```python
def allow(api_key, limit=100):
    key = f"rl:{api_key}"
    count = int(redis.get(key) or 0)
    if count >= limit:
        return False
    redis.set(key, count + 1)
    redis.expire(key, 60)
    return True
```

Flaws:
1. Read-then-write race: GET and SET are separate commands, so concurrent gateways lose increments and let more than the limit through. Fix: `INCR`.
2. No window in the key and `EXPIRE` on every request: the 60 s timer restarts on each call, so a client that never pauses for 60 s never gets a reset, and the "window" is really "since the last request". Fix: `rl:{api_key}:{minute}` and `EXPIRE ... NX` only on the first increment.
3. Three round trips (GET, SET, EXPIRE) per request instead of one. Fix: a pipeline or a Lua script.
4. If the process dies between SET and EXPIRE the key never expires.
5. No timeout or error handling: if Redis is down this raises on every request and takes the API down. Fix: a short timeout, a breaker, and a per-route fail-open / fail-closed policy.
6. No information for the client: return the remaining count and reset time so the gateway can send `RateLimit-*` and `Retry-After` headers.

Fixed version: `pipe = redis.pipeline(transaction=True); pipe.incr(k); pipe.expire(k, 60, nx=True); count, _ = pipe.execute()` with `k = f"rl:{{{api_key}}}:{now // 60}"`, allow if `count <= limit`, wrapped in a timeout + breaker with the route's fallback policy.

How I would verify: a concurrency test with 4 processes x 50 requests against a limit of 100 that asserts exactly 100 allowed (the lab's run_load.py), a test that the key expires 60 s after the window started even with steady traffic, and a test with Redis stopped that checks each route's policy.

**Follow-ups:**
- Which Redis version does `EXPIRE ... NX` need? (7.0 or later; on older versions use MULTI with SET NX EX before INCR, or a Lua script.)
- Why the braces in `rl:{anu}:1900`? (A Redis Cluster hash tag: keys with the same tag go to the same slot, needed when a script touches several keys of one client.)
