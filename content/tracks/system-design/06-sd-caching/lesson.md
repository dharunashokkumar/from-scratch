---
id: sd-caching
title: Caching
track: system-design
level: 1
minutes: 45
prerequisites: [sd-load-balancing, sd-latency-numbers]
skills: [cache-aside, write-through, write-back, lru-eviction, ttl, cache-invalidation, cache-stampede, redis]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Almost every system design answer has a cache in it, and almost every
interviewer then asks the same three questions: "What happens on a miss?",
"How do you keep the cache from serving old data?" and "What happens when the
cache dies?" A cache can turn a 20 ms database read into a 0.5 ms memory read
and cut the load on your database by 90%. A badly designed cache serves wrong
prices, melts the database the moment it restarts, or eats all your memory.
This lesson gives you the patterns, the numbers and the failure stories, and
in the lab you build a real LRU cache with expiry and measure its hit ratio.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi runs the kitchen of his restaurant. All the
ingredients live in the **storeroom in the basement**: everything is there,
but each trip down and back takes 50 seconds. Next to the stove there is a
**small shelf** that holds only 3 boxes. Reaching the shelf takes 1 second.
Every box on the shelf has a **sticky note with a "use by" time**. When the
shelf is full and Ravi needs a new box, he throws out the box he has **not
touched for the longest time**. When the supplier changes a recipe (say the
sambar powder), Ravi must **throw away the old box on the shelf**, or the cooks
keep using the old one.

- storeroom = the database (always right, but slow: about 20 ms per query)
- shelf by the stove = the cache (Redis or memory: about 0.5 ms, but small)
- 3 boxes = the capacity (how many items the cache can hold)
- finding the box on the shelf = a **hit** (fast path)
- box not on the shelf, walk to the storeroom = a **miss** (slow path)
- "use by" sticky note = **TTL**, time to live (after it, the box counts as gone)
- throw out the least recently touched box = **LRU eviction** (least recently used)
- throw away the old box when the recipe changes = **invalidation**
- hits divided by all requests = **hit ratio** (how often the shelf saved a trip)

Ways to run the shelf (cache patterns):

```
pattern        on a READ                              on a WRITE                                  catch
-------------  -------------------------------------  ------------------------------------------  ---------------------------------
cache-aside    app checks cache; on miss reads DB,    app writes DB, then DELETES the cache key   app code does the work; most common
               then puts the result in the cache
read-through   app asks cache; the CACHE loads from   (same as cache-aside or write-through)      needs a cache library/provider
               the DB on a miss
write-through  read from cache                        app writes cache AND DB, both, every time   slower writes, cache always fresh
write-back     read from cache                        app writes cache only; DB updated LATER     fastest writes, data lost if cache dies
write-around   (cache-aside reads)                    write goes to DB only, cache not touched    fresh writes miss once, no cache pollution

eviction       which box goes when the shelf is full
-------------  ----------------------------------------------------------
LRU            the one not touched for the longest time      (good default)
LFU            the one touched the fewest times               (good for steady favourites)
FIFO           the one that came in first                     (simple, often worse)
TTL            any box past its "use by" time                 (fights old data, not memory)
```

🎬 **What the system does, step by step.** TiffinBox shows restaurant menus.
Cache-aside, capacity 2, TTL 60 s, one database. Clock starts at t=0.

```
event                                   cache after it (most recent last)           DB reads  result
--------------------------------------  ------------------------------------------  --------  -----------------------------
t=0   GET menu:7 (Meghana Foods)        miss -> read DB -> put                        1       menu v1, 20.5 ms
                                        [menu:7 v1 exp=60]
t=1   GET menu:7                        hit                                           1       menu v1, 0.5 ms
                                        [menu:7 v1 exp=60]
t=2   GET menu:9 (Vidyarthi Bhavan)     miss -> read DB -> put                        2       menu v1, 20.5 ms
                                        [menu:7 exp=60, menu:9 exp=62]
t=3   GET menu:7                        hit, menu:7 becomes most recent              2       0.5 ms
                                        [menu:9 exp=62, menu:7 exp=60]
t=4   GET menu:4 (CTR)                  miss -> read DB -> put; cache is over 2,      3       20.5 ms
                                        evict least recent = menu:9
                                        [menu:7 exp=60, menu:4 exp=64]
t=5   GET menu:9                        miss again (it was evicted) -> DB -> put,     4       20.5 ms
                                        evict menu:7
                                        [menu:4 exp=64, menu:9 exp=65]
t=10  Ravi changes menu:4 price         write DB (v2), then DELETE menu:4             4       DB has v2
      (masala dosa 90 -> 110)           [menu:9 exp=65]
t=11  GET menu:4                        miss -> read DB (v2) -> put                   5       new price 110, correct
                                        [menu:9 exp=65, menu:4 v2 exp=71]
t=66  GET menu:9                        found, but 66 >= 65: expired -> drop ->       6       20.5 ms
                                        read DB -> put
                                        [menu:4 exp=71, menu:9 exp=126]
t=67  GET menu:9                        hit                                           6       0.5 ms

total: 9 requests, 3 hits, 6 misses -> hit ratio 3/9 = 33%
```

What if Ravi updates the price in the database but forgets to delete
`menu:4` from the cache? Every customer keeps seeing masala dosa at 90 for up
to 60 more seconds (until the TTL runs out), and orders get charged a price the
menu no longer shows.

## Learn

### 1. What a cache is, in numbers

A **cache** is a small, fast copy of data that lives somewhere slower. You
keep it because reading the copy is much cheaper than reading the original.

Typical times inside one data centre (round numbers you can say out loud in an
interview; the latency lesson has the full table):

```
read from a Python dict in the same process       ~0.0001 ms  (100 ns)
read from Redis on another machine, same zone     ~0.2-1 ms   (network round trip + lookup)
simple indexed Postgres query                     ~1-5 ms
menu query with joins (items, prices, offers)     ~20-50 ms
```

The one formula you need:

```
average latency = hit_ratio x cache_time + (1 - hit_ratio) x (cache_time + db_time)
```

Worked example for TiffinBox menus, cache 0.5 ms, database 20 ms:
1. Hit ratio 0% (no cache): every request pays 20 ms.
2. Hit ratio 90%: `0.9 x 0.5 + 0.1 x 20.5 = 0.45 + 2.05 = 2.5 ms`.
3. Hit ratio 99%: `0.99 x 0.5 + 0.01 x 20.5 = 0.495 + 0.205 = 0.7 ms`.

The database load drops even more clearly. If TiffinBox serves 5,000 menu
reads per second, a 90% hit ratio means only 500 reach Postgres; 99% means 50.
That is the real reason caches exist: **they protect the database**, which is
the hardest part of the system to scale.

### 2. Where caches live

A request passes many caches on its way. From the user outwards in:

| Layer | Example | What it holds | Who controls it |
|---|---|---|---|
| Browser | HTTP cache | images, JS, API responses with `Cache-Control` | you, via headers |
| CDN | Cloudflare, CloudFront, Akamai | static files, sometimes whole pages | you, via headers and rules |
| Reverse proxy | nginx `proxy_cache`, Varnish | full HTTP responses | you |
| App, in-process | a dict / LRU in each server | hot small objects, config | each app instance on its own |
| Distributed cache | Redis, Memcached | objects shared by all app servers | you |
| Database | Postgres shared buffers, OS page cache | table and index pages | the database |

In a design round, "add a cache" usually means a **distributed cache**
(Redis) between the app servers and the database. In-process caches are faster
but every app server has its own copy, so 20 servers mean 20 copies that can
disagree with each other.

### 3. Reading: cache-aside step by step

**Cache-aside** (also called lazy loading) is the default answer. The app does
the work:

1. Build the key: `menu:7`.
2. `GET menu:7` from Redis.
3. Found? Return it. Done (a hit).
4. Not found (a miss): run the SQL query on Postgres.
5. `SET menu:7 <json> EX 300` (store it with a 300 s TTL).
6. Return the result.

Good: only data that someone actually asked for gets cached, and if Redis dies
the app still works (slower) by going to the database.
Bad: the first read of every item is slow, and the code must handle the
invalidation itself.

**Read-through** is the same flow, but the cache library does steps 4-5 for
you (you give it a "loader" function). Same trade-offs, less code in the app.

### 4. Writing: four patterns

| Pattern | Write steps | Read after write | Risk |
|---|---|---|---|
| Cache-aside + delete | 1. write DB 2. delete key | next read misses, loads fresh | tiny race window (see 6) |
| Write-through | 1. write DB 2. write cache | fresh at once | every write pays both; caches data nobody may read |
| Write-back (write-behind) | 1. write cache 2. later, a batch writes DB | fresh at once | cache crash before flush = **lost writes** |
| Write-around | 1. write DB only | stale until TTL, or miss if not cached | fine for write-once data (logs, uploads) |

Rules of thumb:
- Money, orders, stock counts: cache-aside with delete, or no cache at all.
  Never write-back.
- View counters, "likes", analytics: write-back is fine. Losing a few seconds of
  likes in a crash is acceptable; doing 50,000 DB writes a second is not.
- Data written once and read rarely: write-around.

### 5. Eviction: what leaves when the cache is full

Memory is limited, so the cache must pick a victim.

1. **LRU** (least recently used): drop the item not read for the longest time.
   Works for most traffic, because what was popular a minute ago is usually
   popular now. Redis offers it as `maxmemory-policy allkeys-lru`.
2. **LFU** (least frequently used): drop the item read the fewest times. Better
   when a few items are steady favourites and a scan of old items would push
   them out of an LRU. Redis: `allkeys-lfu`.
3. **FIFO**: drop the oldest inserted. Simple, ignores popularity.
4. **TTL expiry**: not really eviction. It removes items by age so data cannot
   be older than the TTL. You almost always combine TTL with LRU.

How an LRU works inside (the lab builds this):
1. A **hash map** from key to node gives O(1) lookup.
2. A **doubly linked list** keeps nodes in "last used" order.
3. `get`: find the node in the map, move it to the "most recent" end.
4. `put`: add a node at the "most recent" end; if over capacity, remove the
   node at the "least recent" end and delete it from the map.

Python's `collections.OrderedDict` is exactly this pair:
`move_to_end(key)` and `popitem(last=False)` are both O(1).

Careful: by default Redis does not evict at all (`maxmemory-policy noeviction`
returns errors for writes when memory is full). Set `maxmemory` and a policy on
any Redis used as a cache.

### 6. Invalidation: keeping the copy honest

"There are only two hard things in computer science: cache invalidation and
naming things." Here is how to make the first one manageable.

1. **Delete, don't update.** On a write, update the database, then **delete**
   the cache key. The next reader reloads fresh data. If you *set* the new value
   instead, two writers racing can leave the older value in the cache forever.
2. **Always set a TTL anyway.** Deletes get lost (a crash between step 1 and
   step 2, a network blip). The TTL caps how long a wrong value can live. Pick
   it from the business: menu prices 5 minutes, a user's profile 1 hour, the
   list of cities 1 day.
3. **The race that remains.** Reader A misses, reads the OLD row from the
   database, pauses; writer B updates the row and deletes the key; reader A wakes
   up and puts the OLD row into the cache. The TTL is what eventually fixes this.
   If it matters, delete again a second later ("delayed double delete") or
   store a version number with the value.
4. **Versioned keys.** Put a version in the key: `menu:7:v12`. When the menu
   changes, bump the version; old keys are never read again and expire on their
   own. Great for things like compiled templates or config.
5. **Event-driven invalidation.** For many readers of the same data, publish a
   "menu 7 changed" event (Kafka, Redis pub/sub, Postgres logical replication /
   CDC); each service deletes its own keys.

### 7. The classic failures (interviewers love these)

| Problem | What happens | Fix |
|---|---|---|
| **Stampede** (thundering herd) | A hot key expires; 2,000 requests miss at the same moment and all hit the DB | single-flight lock (one request reloads, the rest wait or get the old value), refresh early before expiry |
| **Avalanche** | Many keys were set at the same time with the same TTL and all expire together; or Redis restarts empty | add random jitter to TTLs (300 s +- 30 s), warm the cache before sending traffic, rate-limit DB access |
| **Penetration** | Requests for keys that do not exist (`menu:99999999`) always miss and always hit the DB; often an attack | cache the "not found" for a short TTL (negative caching), a Bloom filter of valid ids, validate input |
| **Hot key** | One key (IPL final score, a celebrity) gets 100k reads/s, more than one Redis node can serve | in-process cache in front of Redis for that key, replicate the key across nodes (`score:final:1..10`) |
| **Big key** | One value is 50 MB; every read blocks the Redis thread | split it, compress it, or store it in object storage and cache a pointer |

### 8. Sizing a cache with real numbers

Ask "how big must the cache be?" and answer with arithmetic:

1. Items: TiffinBox has 50,000 restaurants in Bengaluru.
2. Size of one item: a menu as JSON is about 20 KB.
3. Everything: `50,000 x 20 KB = 1,000,000 KB = about 1 GB`.
4. Traffic is skewed (a few restaurants get most orders). Caching the top 20%
   is `200 MB` and usually gives a high hit ratio; the lab measures how high.
5. Add room for Redis overhead (often 1.5-2x for small keys) and growth: a
   single Redis node with 4 GB is plenty. Add a replica for failover.

If the answer had been 500 GB, you would say "that does not fit on one node,
so I shard the cache with consistent hashing" (lesson 07 explains how).

### 9. Redis or Memcached?

| | Redis | Memcached |
|---|---|---|
| Data types | strings, hashes, lists, sets, sorted sets, streams | strings only |
| Persistence / replication | yes (RDB, AOF, replicas, Sentinel, Cluster) | no |
| Threads | single main thread per node (I/O threads optional) | multi-threaded |
| Typical use | cache + leaderboards, rate limits, queues, sessions | a plain, very large key-value cache |

Default answer in an interview: Redis, unless you only need a dumb cache and
want to use many CPU cores per node.

### 10. How to talk about caching in a design round

When you draw a cache, say these six things without being asked:
1. **What** you cache and the key format (`menu:{restaurant_id}`).
2. **Pattern**: cache-aside reads, delete on write.
3. **TTL** and why that number.
4. **Eviction** policy and size estimate (`~1 GB, allkeys-lru`).
5. **Expected hit ratio** and what it saves the database.
6. **Failure**: if Redis is down, the app reads the DB with a rate limit (and
   the circuit breaker from lesson 14), and you warm the cache after restart.

## Do it
Open the lab: you build an LRU cache with TTL in Python, put it in front of a
slow fake database with cache-aside, fix a stale-price bug with invalidation,
and measure the hit ratio on 50,000 realistic requests.

## Check yourself
Take the quiz: hit-ratio math, which write pattern fits which data, LRU order,
and the stampede / avalanche / penetration failures.

## Interview angle
"Add a cache" earns nothing on its own. Interviewers score the follow-ups: the
key and TTL you chose, how writes invalidate it, your hit-ratio estimate and
what it does to database load, and what happens when the cache is cold or down.
Mention stampede protection on hot keys and you are ahead of most candidates.
