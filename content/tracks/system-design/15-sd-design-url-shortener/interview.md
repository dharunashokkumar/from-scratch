### Q: Design a URL shortener for TiffinBox's SMS and push campaigns.
**Mode:** no-ai

1. Requirements: shorten, redirect, optional alias and expiry. Redirects 99.99% available, p99 under 50 ms in India, codes hard to guess, a link never changes target. Analytics dashboard out of scope; we only emit click events.
2. Estimates (stated as assumptions): 100 million links a month = 38.6 writes/s (peak ~200/s), 100:1 reads = ~3,900/s (peak ~20,000/s), 6 billion links in 5 years x 500 B = 3 TB (9 TB with 3 replicas), hot 20% of a month = 10 GB of cache.
3. API: `POST /api/v1/links {url, alias?, expires_at?}` -> 201 {code}; 400/409/429. `GET /{code}` -> 302, 404 or 410.
4. Data: `links(code PK, long_url, owner_id, created_at, expires_at, status)`, sharded by hash(code), 8 shards with a replica each.
5. Codes: 7 random base62 characters (3.5 trillion space) inserted with the unique primary key; retry on the rare duplicate. Sparse, so guessing hits a real link only ~0.17% of the time at 6 billion links.
6. Read path: Redis cache-aside, LRU, negative caching of 404s for 60 s; 302 so every click is counted and links can be disabled; click events to Kafka, consumed into hourly counts.
7. Abuse: http/https only, max 2,048 chars, blocklist and safe-browsing check, per-key creation limits, a status flag to disable codes.
8. Failures: stateless app servers in 3 zones; Redis down -> database replicas behind a breaker; shard primary down -> redirects from the replica, creates retry; queue down -> drop click events, never block redirects.

**Follow-ups:**
- The same long URL is shortened twice. Same code or new code? (New code: different owners, expiries and stats. De-duplicate only per owner if asked, with an index on (owner_id, hash(long_url)).)
- How do you serve users in the US with low latency? (Read replicas and a cache in a US region, or put the redirect at the CDN edge; Mumbai to the US is about 200-250 ms round trip.)

### Q: Compare ways to generate the short code and pick one.
**Mode:** no-ai

| Option | Main gain | Main cost |
|---|---|---|
| Hash of URL mod 62^7 | same URL -> same code | collision check on every write, collisions grow |
| Global counter + base62 | no collisions | sequential and guessable; one central dependency |
| Id ranges per server | no per-link network call | lost ids on crash; still sequential unless scrambled |
| Snowflake 64-bit | no coordination, time-ordered | ~11 base62 characters, not short |
| Random 7 chars + unique key | unguessable, no coordinator | rare insert retry |

At 40-200 writes/s all of them are fast enough, so the decision is about guessability and moving parts. I pick random codes with a unique key. If the interviewer wants zero retries, ranges of 1,000 ids per server from a coordinator row, scrambled with a reversible multiply modulo 62^7 (by a constant with no factor in common with 62^7) before base62.

**Follow-ups:**
- How likely is a collision with random 7-character codes at 6 billion links? (Each new code hits an existing one with probability 6e9 / 3.5e12 = 0.17%; a second try almost always works.)
- How do custom aliases fit? (Same table and primary key, so a clash returns 409; reserve words like "api" and "admin" and require a minimum length.)

### Q: 301 or 302 for the redirect? Defend your choice.
**Mode:** no-ai

302 for TiffinBox. A 301 lets browsers (and some proxies) cache the redirect, so repeat clicks never reach us: lower load, but click counts are wrong and disabling a phishing link may not take effect for users who already have it cached. A 302 sends every click to us: about 3,900 requests per second on average, which a Redis-backed fleet handles easily, in exchange for accurate campaign analytics and full control. If load ever mattered more than analytics, a 302 with a short `Cache-Control: max-age` is a middle ground.

**Follow-ups:**
- What about 307 and 308? (They are the temporary and permanent versions that keep the HTTP method; for GET redirects they behave like 302 and 301.)
- When would you pick 301? (For permanent public links where load matters more than per-click counts and the target will never change, for example links printed on menus and packaging.)

### Q: The shortener is being used to spread phishing links. What do you do?
**Mode:** no-ai

Mitigate now: disable the reported codes (status = disabled, the redirect returns 410 with a warning page), purge them from the cache, and block the creating API key. Then prevent: check every new URL against a blocklist and a safe-browsing service (asynchronously re-check old links too); rate-limit creation per key and per IP; only allow http/https; require verified accounts for high volumes; add a preview page (`tbx.in/15FTGg+`) that shows the destination. Detect: alert on keys that create many links to new domains, and on links whose click pattern looks like spam campaigns.

**Follow-ups:**
- Why is 302 important here? (Disabling a code takes effect at once; a cached 301 would keep sending some users to the phishing page.)
- How fast must a disable take effect? (Seconds: delete the cache key on disable, do not wait for the TTL.)

### Q: An AI assistant generated this shortener code. Review it.
**Mode:** ai-pair

```python
import hashlib

def shorten(url):
    code = hashlib.md5(url.encode()).hexdigest()[:6]
    db.execute(f"INSERT OR REPLACE INTO links VALUES ('{code}', '{url}')")
    return code

def redirect(code):
    url = db.execute(f"SELECT url FROM links WHERE code = '{code}'").fetchone()[0]
    return 301, {"Location": url}
```

Flaws:
1. SQL injection: both queries build SQL with f-strings from user input. Fix: parameters (`?`).
2. `INSERT OR REPLACE` with a truncated hash: when two URLs share the first 6 hex characters, the second silently overwrites the first, so an old link starts pointing somewhere else. Fix: a plain INSERT with the unique key and a retry, or a collision-free id scheme.
3. 6 hex characters is only 16^6 = 16.8 million codes, far too few for 6 billion links. Fix: 7 base62 characters (3.5 trillion).
4. No URL validation: `javascript:` and `file:` links are accepted. Fix: http/https only, max length, blocklist.
5. `fetchone()[0]` crashes with a 500 on an unknown code. Fix: return 404.
6. 301 loses click analytics and makes disabling links unreliable. Fix: 302.
7. No expiry or status check, no cache.

How I would verify: tests like the lab's: two URLs forced to the same code must not overwrite each other; a quote in the URL must not break the SQL; `javascript:` gets 400; unknown code gets 404; redirect status is 302. I would also run the HTTP checks with curl against a real server.

**Follow-ups:**
- How would you force a collision in a test? (Patch the code function to return a fixed value for two URLs.)
- What else would you check in review? (That the database connection is not shared across threads unsafely, and that errors are logged.)
