### Q: Where would you add a cache in TiffinBox's menu service, and how does it work?
**Mode:** no-ai

Between the API servers and Postgres, as a Redis cache using cache-aside:
1. Key `menu:{restaurant_id}`, value the menu JSON (~20 KB).
2. Read: GET from Redis; on a miss, query Postgres, SET with a 300 s TTL, return.
3. Write (price change): update Postgres, then DEL the key. The TTL is a safety net for lost deletes.
4. Size: 50,000 restaurants x 20 KB = ~1 GB; traffic is skewed, so a few hundred MB already gives a high hit ratio. One 4 GB Redis node with a replica, `maxmemory-policy allkeys-lru`.
5. Effect: at a 90% hit ratio, average latency drops from ~20 ms to ~2.5 ms, and Postgres sees 500 reads/s instead of 5,000.
6. If Redis is down, the API falls back to Postgres behind a rate limit / circuit breaker, and we warm the cache after recovery.

**Follow-ups:**
- Why 300 s and not 1 hour? (A price change must show within minutes; the delete normally makes it instant, the TTL bounds the damage when a delete is lost.)
- How do you stop a stampede on a popular restaurant's menu? (Single-flight lock per key, or serve the stale value while one request refreshes; jitter on TTLs.)

### Q: Compare write-through, write-back and cache-aside. When do you pick each?
**Mode:** no-ai

- Cache-aside (app reads DB on miss, deletes on write): default for most read-heavy data. Cache failure does not lose data.
- Write-through (write cache and DB together): reads right after writes must be fresh and are frequent, e.g. a user's session or profile. Every write pays twice and you may cache data nobody reads.
- Write-back (write cache, flush to DB later in batches): very high write rates where losing a few seconds is acceptable, e.g. view counters, likes. Never for payments or orders.
- Write-around (write DB only): data written once and rarely read soon, e.g. uploaded logs.

**Follow-ups:**
- How would you make write-back safer? (Persist the cache with AOF, replicate it, flush often, keep the batch idempotent.)
- What is the consistency guarantee of cache-aside? (Eventual: readers can see stale data for up to the TTL in the rare delete race.)

### Q: Explain how an LRU cache works and its time complexity.
**Mode:** no-ai

A hash map from key to node plus a doubly linked list ordered by last use. Get: look up the node (O(1)), move it to the front (O(1)). Put: insert at the front; if over capacity, remove the tail node and its map entry (O(1)). So both operations are O(1). In Python, OrderedDict with move_to_end and popitem(last=False) gives the same thing. Redis approximates LRU by sampling a few keys and evicting the oldest of the sample, which is cheaper than a full list.

**Follow-ups:**
- When is LFU better than LRU? (When a one-time scan of many cold items would flush the steady favourites out of an LRU.)
- How would you add TTL? (Store expires_at with each value and treat it as missing when now >= expires_at; Redis also deletes expired keys lazily and with a periodic sampler.)

### Q: Your Redis cache restarted empty during a Diwali sale and Postgres CPU went to 100%. What happened and how do you prevent it next time?
**Mode:** no-ai

An empty cache means every request misses at once (a cold-cache avalanche). Postgres was sized for the ~10% miss traffic, not 100%, so it fell over, which slowed every request and caused retries that made it worse.
Mitigate now: rate-limit or shed load on the expensive endpoints, serve a degraded page, let the cache fill gradually.
Prevent: a Redis replica with automatic failover (Sentinel or a managed service) so a restart does not lose the data; warm the hottest keys from a list before taking traffic; jitter TTLs so keys do not expire together; single-flight loading per key; a circuit breaker so the app protects Postgres instead of hammering it.

**Follow-ups:**
- How would you know the hit ratio dropped before users notice? (Export cache hits/misses as metrics and alert on hit ratio and DB QPS.)
- Would persistence (RDB/AOF) alone fix it? (It shortens the cold period after a restart, but failover to a replica is what avoids it.)

### Q: An AI assistant wrote this for price updates. Review it.
**Mode:** ai-pair

```python
def update_price(rid, item, price):
    menu = cache.get(f"menu:{rid}") or db.load_menu(rid)
    menu[item] = price
    cache.set(f"menu:{rid}", menu)      # keep cache fresh
    db.save_menu(rid, menu)
```

Problems I would point out:
1. It builds the new row from the cache, which may already be stale, so it can write old data back into the database (lost update).
2. It writes the cache before the database. If save_menu fails, the cache shows a price that is not real.
3. It sets instead of deletes: a concurrent update can leave the older menu in the cache.
4. The set has no TTL, so a wrong value can live forever.
5. Read-modify-write of the whole menu is racy even in the database; update just the one item in SQL (`UPDATE menu_items SET price = $1 WHERE restaurant_id = $2 AND item = $3`).

Fixed version: update the single row in Postgres inside a transaction, commit, then `cache.delete(f"menu:{rid}")`; the next reader reloads it with a TTL. I would verify with a test: read (cache filled), update, read again, and assert the new price and exactly one extra DB read, like the lab's step 4.

**Follow-ups:**
- How would you test the race? (Two threads updating different items of the same menu; assert both changes survive.)
- What if many services cache this menu? (Publish a "menu changed" event and let each service delete its own key.)
