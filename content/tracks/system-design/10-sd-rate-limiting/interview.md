### Q: Compare fixed window, sliding window log, sliding window counter, token bucket and leaky bucket. Which would you use for Anu's public notes API?
**Mode:** no-ai

- Fixed window: one counter per key per clock window. Tiny and fast (Redis INCR + EXPIRE), but up to 2x the limit can pass across a window edge (100 at 12:00:59, 100 at 12:01:00).
- Sliding window log: store the time of every allowed request and count those younger than the window. Exact, but memory heavy: 1,000,000 keys x 100 timestamps x 8 bytes = 800 MB.
- Sliding window counter: previous window's count weighted by its overlap plus the current count. Two counters per key (16 MB for 1,000,000 keys), close to exact; it is off only when the previous window's traffic was very uneven.
- Token bucket: capacity C, refill r per second. Allows a burst of C, then r per second; most requests in T seconds = C + r x T. Two numbers per key.
- Leaky bucket: a fixed-size queue drained at a fixed rate. Perfectly smooth output, but requests wait.

For the public API: token bucket per API key, for example capacity 20 and 100 per minute (r = 1.67/s). Real clients are bursty (an app opening fires a few requests at once), the burst is bounded and stated, and it is cheap to store. I would add a sliding log for low, must-be-exact limits like "3 OTPs per 10 minutes", and a leaky bucket only in front of a downstream that cannot take bursts.

**Follow-ups:**
- How many requests can a new key make in its first minute with C = 20, 100 per minute? (20 + 100 = 120.)
- When is fixed window good enough? (Daily quotas and login pages, where a 2x spike at midnight or at a minute edge is harmless.)

### Q: What do you key the limit on for TiffinBox, and where do you enforce it?
**Mode:** no-ai

Keys, combined:
1. Per IP at the edge (CDN or WAF): about 1,000 per minute, only to stop floods before they reach our servers. Not lower, because hostels and offices share one NAT IP; for IPv6, per /64 block.
2. Per user id at the API gateway once signed in: 100 per minute for normal endpoints.
3. Per route for expensive or sensitive actions: `/login` 5 attempts per 10 minutes per account and per IP; `/otp` 3 per 10 minutes per phone number (each SMS costs money); search 30 per minute.
4. Per partner API key with plan-based limits.

Where: edge for IP floods; API gateway for per-key and per-user limits in one place; inside the service for business rules that need data (phone number, order count). Also the client: honour Retry-After with backoff and jitter. And the database connection pool caps concurrency as a last line.

**Follow-ups:**
- Why not only at the edge? (The edge sees IPs, not users or phone numbers, and cannot apply business rules.)
- What do you return? (429, Retry-After, X-RateLimit-Limit / Remaining / Reset, and a JSON body naming the limit.)

### Q: Anu has 10 API servers, each with an in-memory token bucket of 100 per minute per key. A partner says they get far more than 100. Explain and fix.
**Mode:** no-ai

Each server has its own bucket per key. The load balancer spreads the partner's requests over 10 servers, so each server allows up to 100 per minute: up to 1,000 per minute in total. Fixes:
1. Shared state: keep the bucket in Redis and update it atomically (a Lua script that refills and takes a token in one step, so two servers cannot both take the last token). Cost: one Redis round trip, about 0.2-1 ms in the same zone, per request.
2. Sticky routing by API key (consistent hashing at the load balancer), so each key's bucket lives on one server. Cheaper, but a server restart forgets the counts and rebalancing moves keys.
3. Approximate: give each server limit / N and accept unfairness when traffic is uneven.
I would pick option 1 and decide the failure mode: if Redis is down, fail open for cheap reads (with a local fallback limit) and fail closed for login and OTP.

**Follow-ups:**
- How do you avoid a Redis call on every request at very high volume? (Local token caching: each server takes a batch of 10 tokens from Redis at a time, trading a little accuracy for fewer calls.)
- Multi-region? (Per-region limits, or a global limit with slightly delayed sync; exact global limits need cross-region round trips of 200 ms or more.)

### Q: During an IPL final, TiffinBox's own mobile app gets 429s from the menu API and users see errors. What went wrong and what do you change?
**Mode:** no-ai

The limit was sized for normal traffic, and our own app is a client too. Likely causes: the app retries failed calls immediately (no backoff), so every 429 creates more requests; many users behind carrier NAT share IPs, so per-IP limits trip; or one limit covers the whole API when only one endpoint was hot.

Changes:
1. Separate limits per route; menu reads are cheap and cached (lesson 06), so their limit can be high; protect the expensive order path instead.
2. Key on user id, not IP, for signed-in traffic.
3. The app honours Retry-After and uses exponential backoff with jitter; no retry storms.
4. Load shedding by priority: during spikes, drop analytics and recommendation calls first, keep checkout.
5. Alert on the 429 rate per route, so we see it before users tweet.

**Follow-ups:**
- Should internal service-to-service calls be rate limited? (Yes, per calling service, so one buggy service cannot take down a shared one; usually with higher limits.)
- How do you test limits before the match? (Load test at expected peak with the real client retry logic.)

### Q: An AI assistant wrote this token bucket for the API gateway. Review it.
**Mode:** ai-pair

```python
buckets = {}

def allow(key, now):
    tokens, last = buckets.get(key, (0, now))           # start empty
    tokens = tokens + (now - last) * RATE               # refill
    if tokens > 1:
        buckets[key] = (tokens - 1, last)
        return True
    return False                                         # reply 403
```

Flaws:
1. New keys start with 0 tokens, so a client's first request is always rejected. Fix: start full, `(CAPACITY, now)`.
2. No cap: `tokens` grows without limit, so a key idle for a day can fire tens of thousands of requests at once. Fix: `min(CAPACITY, ...)`.
3. `last` is never updated, so the same time span is refilled again on every call and the limiter barely limits. Fix: store `now` as the new `last` on every call, allowed or not.
4. `tokens > 1` rejects when exactly 1 token is left. Fix: `>= 1`.
5. On reject it does not save the refilled state and the comment says 403. Fix: save it, reply 429 with Retry-After = ceil((1 - tokens) / RATE).
6. A plain dict is not shared between gateway instances and has a read-modify-write race between threads. Fix: a lock per key locally, or an atomic Lua script in Redis across instances.

How I verify: the lab's tests with a fake clock. A new key with capacity 10 must allow exactly 10 instant requests; after 100 s of silence it must allow 10 again, not more; with one request every 0.5 s at 1 token/s it must allow C + T; and an HTTP test that the 6th quick request gets 429 with a Retry-After of 1 or 2 seconds.

**Follow-ups:**
- Why does `last` matter so much? (Refill is computed from elapsed time since the last update; never updating it counts the same seconds again and again.)
- How would you expose the state to clients? (X-RateLimit-Remaining = floor(tokens) after the request, X-RateLimit-Reset = when the bucket will be full again.)
