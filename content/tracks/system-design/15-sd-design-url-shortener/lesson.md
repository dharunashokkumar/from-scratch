---
id: sd-design-url-shortener
title: "Design a URL shortener"
track: system-design
level: 3
minutes: 75
prerequisites: [sd-rounds-framework, sd-estimation, sd-caching, sd-databases-at-scale, sd-queues-async, sd-reliability]
skills: [url-shortener-design, base62-encoding, id-generation, snowflake-ids, http-redirects, capacity-estimation, read-heavy-design, abuse-prevention]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Design a URL shortener" (like bit.ly or tinyurl) is the most common first system
design question, because it is small enough to finish in 45 minutes and still has
every part an interviewer wants to see: clear requirements, back-of-the-envelope
numbers, a short API, a data model, a read-heavy path that needs a cache, a real
algorithm question (how do you make short, unique codes?), an HTTP detail with a
trade-off (301 or 302?), async analytics and abuse handling. If you can run this
round cleanly, you have a template for every other "design X" question. This lesson
walks the whole round for TiffinBox, which wants short links in its SMS and push
messages, and in the lab you build a working shortener and size the real one.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of the **cloak room at Bengaluru City railway
station**. You hand over a **big, awkward bag**; the clerk writes it in a **register**
under the **next number** and gives you a **small brass token** with a short code
stamped on it. Anyone who later shows that token is **sent to the right shelf**.
There are three clerks, and so they never give out the same number, the station
master gives each clerk a **roll of 1,000 pre-numbered tokens** at a time. The 20
tokens people ask about most are **chalked on a board** by the counter, so the clerk
does not open the register for them. The guard **refuses dangerous bags**. Some
tokens have an **"until 31 October" date** stamped on them. Every time someone shows
a token, a boy **drops a slip in a box**; at the end of the hour the office counts
the slips. And the clerk can answer in two ways: "your bag is **permanently** on
shelf 9, remember that and never ask me again", or "**for now** it is on shelf 9,
ask me next time too".

- big bag = the long URL (`https://tiffinbox.in/offers/diwali?utm_source=sms...`)
- brass token = the short code (`15FTGg`), stamped in a 62-letter alphabet so it stays short
- register = the database (code -> long URL, created_at, expires_at)
- next number = the ID generator (each link gets a unique number, then the number becomes the code)
- roll of 1,000 tokens per clerk = range allocation (each app server gets a block of ids, no clash)
- board by the counter = the cache (Redis: hottest codes, answered without the database)
- guard refusing bags = abuse checks (only http/https, blocklists, rate limits on creation)
- "until 31 October" stamp = expiry (after it the code answers 404 or 410)
- slip in a box = a click event put on a queue (analytics counted later, never in the way)
- "permanently on shelf 9" = HTTP 301 (the browser remembers it and stops asking us)
- "for now on shelf 9" = HTTP 302 (the browser asks us every time, so we can count every click)

Ways to make the code (the deep dive of this round):

```
method                       how                                          good                         bad
---------------------------  -------------------------------------------  ---------------------------  ----------------------------------------
hash + collision check       md5(url) mod 62^7 -> 7 chars; if taken,     same URL -> same code         a read before every write; collisions
                             add a salt and hash again                    (free de-duplication)         grow as the table fills
global counter + base62      one DB sequence / Redis INCR -> base62       never collides, simple        one central box; codes are guessable
ID ranges per server         coordinator hands out blocks of 1,000 ids;   no network call per link,     a crash wastes the rest of a block;
                             server counts inside its block               no collisions                 still sequential unless scrambled
Snowflake-style id           41-bit time + 10-bit machine + 12-bit seq    no coordination at all        ~11 base62 chars: not short any more
random code + unique index   7 random base62 chars, INSERT; retry if      unguessable, simple           a retry on rare collisions
                             the unique index says "taken"
```

🎬 **What the system does, step by step.** Two app servers (A and B), one
Postgres table `links`, a Redis cache, a click queue. The id counter starts at
1,000,000,000 so every code has 6 characters. Blocks of 1,000 ids.

```
event                                              state after it
-------------------------------------------------  --------------------------------------------------------------
t=0    A asks coordinator for a block              coordinator next=1,000,001,000; A owns 1,000,000,000-999
t=0    B asks coordinator for a block              coordinator next=1,000,002,000; B owns 1,000,001,000-1,999
t=1    POST /shorten  url=.../offers/diwali        A: id 1,000,000,000 -> encode -> "15FTGg"
       (to server A)                               links: {15FTGg -> .../offers/diwali}; A next=1,000,000,001
t=2    POST /shorten  url=.../offers/ipl           B: id 1,000,001,000 -> "15FTWo"
       (to server B)                               links: {15FTGg, 15FTWo}; B next=1,000,001,001
t=3    POST /shorten  url=javascript:alert(1)      400 Bad Request (not http/https); nothing stored
t=10   GET /15FTGg  (customer taps the SMS)        cache MISS -> Postgres -> found -> 302 Location: .../diwali
                                                   cache: {15FTGg}  queue: [click 15FTGg]
t=11   GET /15FTGg                                 cache HIT -> 302 (no DB read)
                                                   cache: {15FTGg}  queue: [click 15FTGg, click 15FTGg]
t=12   GET /zzzzzz  (typo)                         cache miss -> DB miss -> 404; cache stores "not found" for 60 s
                                                   cache: {15FTGg, zzzzzz=NONE}
t=60   analytics worker drains the queue           clicks: {15FTGg: 2}  queue: []
t=70   server A crashes and restarts               ids 1,000,000,001-999 are never used (lost, harmless)
t=71   A asks coordinator for a block              coordinator next=1,000,003,000; A owns 1,000,002,000-2,999
t=72   POST /shorten  url=.../menu/7  (to A)       A: id 1,000,002,000 -> "15FUcw"; links: 3 rows
t=73   GET /15FTWo                                 cache miss -> DB -> 302 Location: .../ipl; queue: [click 15FTWo]
```

What if the code is just the first 7 characters of the URL's hash, with no
collision check? One day two different URLs get the same code, the second insert
overwrites the first or fails silently, and customers tapping Ravi's Diwali offer
land on somebody else's page.

## Learn

We run the 8-phase, 45-minute framework from lesson 01. The numbers below are the
interview's assumptions, labelled as estimates.

### 1. Clarify requirements (5 min)

Functional:
1. Shorten: given a long URL, return a short code (`tbx.in/15FTGg`).
2. Redirect: `GET /<code>` sends the browser to the long URL.
3. Custom alias (`tbx.in/diwali-sale`), optional.
4. Expiry date, optional.

Non-functional (agreed with the interviewer):
1. Redirects are the product: target 99.99% availability and p99 under 50 ms
   inside India.
2. Codes must not be easy to guess one after another (some links point to private
   order pages).
3. A link, once created, must never point somewhere else.

Out of scope or async: the analytics dashboard (we collect click events, a separate
system shows them), user accounts, link editing.

### 2. Estimate (4 min)

Assumptions: 100 million new links per month, 100 reads per write, 500 bytes per
stored link (URL up to ~2 KB is rare; average estimated), 5 years kept.

1. Writes: `100,000,000 / (30 x 86,400 s) = 100,000,000 / 2,592,000 = 38.6/s`.
   Peak (IPL final, Diwali campaigns) ~5x: about 200/s.
2. Reads: `38.6 x 100 = 3,858/s`, peak about 20,000/s.
3. Rows: `100 million x 12 x 5 = 6 billion` links.
4. Storage: `6,000,000,000 x 500 B = 3,000,000,000,000 B = 3 TB`, about 9 TB with
   3 replicas.
5. Cache: the hottest 20% of one month's links: `20,000,000 x 500 B = 10 GB`: one
   Redis node with a replica.
6. Bandwidth: a redirect response is under 1 KB; 20,000/s x 1 KB = 20 MB/s at peak.
   Not a concern.

Conclusion to say aloud: "Writes are tiny, reads are 100x and must be fast, storage
is a few TB: this is a read-heavy key-value lookup with a cache in front."

### 3. Code length: the base62 math

Base62 uses `0-9`, `a-z`, `A-Z`: 62 symbols, all safe in a URL path. With L
characters you get 62^L codes:

```
62^5 =           916,132,832   (~0.9 billion)   too small for 6 billion
62^6 =        56,800,235,584   (~56.8 billion)  enough for 6 billion
62^7 =     3,521,614,606,208   (~3.5 trillion)  what we pick
```

Six characters would hold 5 years of links. We pick 7 anyway: room for growth and,
more important, room to make codes **sparse**. With 6 billion links spread over 3.5
trillion codes, a random guess hits a real link only `6e9 / 3.5e12 = 0.17%` of the
time, which makes scraping by guessing slow and easy to rate-limit.

Encoding is like writing a number in base 10 with 62 digits:
`125 = 2 x 62 + 1 -> "21"`. Decoding reverses it. The lab has you write both.

### 4. API (3 min)

```
POST /api/v1/links   {"url": "https://...", "alias": "diwali-sale"?, "expires_at": "2026-11-01"?}
     201 {"code": "15FTGg", "short_url": "https://tbx.in/15FTGg"}
     400 bad URL  |  409 alias taken  |  429 too many links from this key
GET  /{code}
     302 Location: <long url>   |  404 unknown  |  410 expired or disabled
```

Creation needs an API key (Ravi's marketing tool, partner restaurants) and is rate
limited (lesson 16 designs that limiter).

### 5. Data model (3 min)

```
links
  code        varchar(16)  primary key      -- "15FTGg" or "diwali-sale"
  long_url    text         not null
  owner_id    bigint
  created_at  timestamptz
  expires_at  timestamptz  null
  status      smallint                      -- 0 active, 1 disabled (abuse)
```

Every read is "find by exact code", which fits a key-value store (DynamoDB,
Cassandra) or Postgres. 3 TB is more than one comfortable Postgres node, so shard by
a hash of `code` (lesson 07): 8 shards of ~400 GB each, each with a replica in
another zone. The code is the primary key, so custom aliases and generated codes
share one namespace and the unique key stops clashes.

### 6. High-level design (6 min)

Write path: client -> load balancer -> stateless app server -> validate URL -> get
an id -> encode -> insert -> return the code.

Read path: browser -> load balancer -> app server -> Redis `GET code` -> on a miss
the database shard -> fill the cache -> `302 Location` -> publish a click event to
the queue without waiting.

### 7. Deep dive: generating the id

| Option | Per-link cost | Collisions | Guessable | Code length | Single point of failure |
|---|---|---|---|---|---|
| Hash + check | 1 read + 1 write | yes, rising as the table fills | no | 7 | no |
| Global counter | 1 call to the counter | none | yes (sequential) | 6-7 | yes, unless replicated |
| Ranges per server | none (memory) | none | yes, unless scrambled | 6-7 | coordinator, only every 1,000 links |
| Snowflake-style | none | none | partly (time-ordered) | ~11 | no |
| Random + unique index | 1 insert (rarely 2) | rare, retried | no | 7 | no |

Notes on each:
1. **Hash**: take `md5(url)` modulo 62^7. The same URL always gets the same code,
   which is free de-duplication, but then two owners share one link and its expiry
   and stats. Every new link needs a lookup, and with 6 billion links each new
   one collides 0.17% of the time.
2. **Global counter**: a Postgres sequence easily does far more than 200 ids/s, so
   load is not the issue. The issues: one central dependency on the write path, and
   `15FTGg, 15FTGh, 15FTGi` let anyone walk through every link.
3. **Ranges**: the coordinator (one Postgres row updated with
   `UPDATE ranges SET next = next + 1000 RETURNING next`) is called once per block.
   With 10 app servers sharing ~40 writes/s, each uses ~4 ids/s, so a block of 1,000 lasts about 4 minutes, so the coordinator
   can be down for minutes without stopping writes. Scramble the number before
   encoding with a reversible mix (for example multiply by a large constant that shares no
   factor with 62^7, so odd and not a multiple of 31, modulo 62^7) so codes look random but stay unique.
4. **Snowflake** (Twitter's design): 1 sign bit, 41 bits of milliseconds (about 69
   years), 10 bits of machine id (1,024 machines), 12 bits of sequence (4,096 ids per
   millisecond per machine). Great for ordered ids in a database; but 64-bit ids need
   about 11 base62 characters, so they are not short.
5. **Random + unique index**: generate 7 random characters and insert; the primary
   key rejects a duplicate and you try again. Simple and unguessable.

Pick and say why: "Ranges with a scramble, or random codes with a unique index. At
our write rate both are easy; I prefer random codes because they need no
coordinator and are unguessable by design."

### 8. 301 or 302

| | 301 Moved Permanently | 302 Found (or 307) |
|---|---|---|
| Browser caches it | yes, can skip us next time | no, asks us every time |
| Load on us | lower | every click hits us |
| Click analytics | clicks after the first can be lost | every click counted |
| Change or disable the link later | browsers may keep the old target | takes effect at once |

TiffinBox wants campaign click counts and the power to disable a phishing link, so
it uses **302**. With caching headers (`Cache-Control: max-age`) you can tune the
middle ground.

### 9. Cache, analytics, abuse

1. **Cache**: Redis `code -> long_url`, cache-aside, LRU, 10 GB, TTL of a day. Link
   traffic is very skewed (one SMS campaign to 2 million users), so the hit ratio is
   high. Cache "not found" for 60 s to stop typo floods and scanners. A hot campaign
   code can also sit in each app server's memory for a few seconds.
2. **Analytics**: the redirect handler publishes `{code, time, country from IP,
   user agent, referrer}` to a queue (Kafka) and returns. Consumers count per code
   per hour into a column store. If the queue is down we drop click events: analytics
   is a soft dependency, redirects are not (lesson 14).
3. **Abuse**: accept only http/https and URLs up to 2,048 characters; check new
   URLs against a blocklist and a safe-browsing service; rate-limit creation per API
   key; a `status` column lets support disable a code (returns 410 with a warning
   page). Expired links: check `expires_at` on read, and a nightly job deletes them.

### 10. Bottlenecks and failures (7 min)

1. App server dies: stateless, the load balancer routes around it.
2. Redis dies: reads go to the database replicas (5,000-20,000/s spread over 8 shards
   is fine) behind a circuit breaker; promote the Redis replica.
3. A database shard primary dies: redirects keep working from its replica;
   new links to that shard fail for the seconds a failover takes, and clients retry.
4. Coordinator down (ranges option): servers keep using their current blocks.
5. A whole zone down: three zones, each run at 66% or less (lesson 14).
6. 10x traffic: add app servers and cache replicas; the database barely notices.

### 11. How to talk about it in a design round

Lead with the conclusion from the numbers ("read-heavy key-value lookup"), spend
your deep-dive minutes on id generation with the table above, choose and justify,
say "302 because we need click counts", put analytics behind a queue, and name the
abuse controls. The wrap-up: "Random 7-character base62 codes with a unique index,
a sharded key-value table, Redis in front of it for 3,900 reads per second on
average, and click events through Kafka. The main trade-off is 302 over 301: more
load on us in exchange for accurate analytics and the power to disable links."

## Do it
Open the lab: you write base62 encode and decode, then a real HTTP shortener in
Python with sqlite (`POST /shorten` -> 201, `GET /<code>` -> 302, 400 for bad URLs,
404 for unknown codes), and finally the estimates for the real TiffinBox system.

## Check yourself
Take the quiz: base62 lengths, QPS and storage math, id generation trade-offs,
301 versus 302 and where analytics belongs.

## Interview angle
This question is about pacing and trade-offs, not about the trivial lookup. Strong
candidates finish the estimates in 4 minutes, compare at least three id schemes in a
table, pick one for a stated reason, mention guessability, choose 302 for analytics,
and walk each box's failure. Weak candidates spend 20 minutes on the API or say
"use a hash" without handling collisions.
