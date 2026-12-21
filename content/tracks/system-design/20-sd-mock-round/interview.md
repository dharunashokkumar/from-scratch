### Q: "Design live order tracking for TiffinBox." Walk me through how you would start.
**Mode:** no-ai

I would not draw anything for the first 5 minutes. I say the plan out loud first: "5 minutes on requirements, 5 on numbers, then API and data model, the high-level picture, a deep dive on the hardest part, failures and trade-offs. Stop me anytime."

1. Questions (the answers decide the design): Who watches: only the customer of the order, or also ops? How often does the rider app send GPS? How many riders at peak? How fresh must the dot be? How long is history kept, and what is it used for?
2. With the answers (every 5 s, 100,000 riders, dot under 10 s old, 30 days for disputes and pay), I write three short lists and read them back:
   - Functional: rider sends location; customer sees rider + ETA; ops city map; 30-day history.
   - Non-functional: dot under 10 s old, 99.9% for the live view, one lost point is fine, a lost trip is not (pay depends on it), rider battery matters.
   - Out of scope: dispatch, payments, chat, the routing engine itself.
3. Numbers, as arithmetic on the board: 100,000 / 5 = 20,000 writes/s; x 100 B = 2 MB/s = 16 Mbps; 20,000 x 3,600 x 8 peak-hour equivalents = 576 M points/day = 57.6 GB/day, about 1.7 TB for 30 days (x3 replicas about 5.2 TB); about 100,000 open customer connections, 20,000 pushes/s.
4. Then I say what the numbers mean: "Bandwidth is nothing. The hard parts are 20,000 small writes a second and keeping 100,000 connections fed, so the history store must stay off the request path and the latest location belongs in memory with a TTL."

Only after that do I draw boxes. That order is what the requirements and estimation rows of the rubric reward.

**Follow-ups:**
- What if the interviewer says "just assume whatever you want"? (State the assumptions out loud with numbers, write them on the board, and ask "is that reasonable?" so they can correct you early.)
- Why read the requirements back? (It catches a wrong assumption at minute 5 instead of minute 30, and it shows you drive the round.)
- How long is too long for questions? (Past about 5-7 minutes you are stalling; take a default and move on.)

### Q: Your estimate is off by 10x: it is 1,000,000 riders at peak, not 100,000. What changes?
**Mode:** no-ai

First I redo the numbers out loud, then I walk the board box by box and say what changes and what does not.

- Writes: 1,000,000 / 5 = 200,000 writes/s; 160 Mbps in. Still small in bytes.
- Ingest: at about 5,000 requests/s per node (planning estimate), 40 nodes plus headroom instead of 4. They are stateless, so this is just more of the same.
- Latest locations: 1 M keys x ~150 B = 150 MB, still tiny, but 200,000 SETs/s plus reads is more than I want on one Redis primary. I shard by rider_id across several primaries (Redis Cluster). Classic PUBLISH in a cluster is broadcast to every node, so I switch to sharded pub/sub (SPUBLISH, Redis 7.0+) keyed by order.
- Kafka: same topic, more partitions (12 -> about 96) and more history-writer consumers.
- History: 576 GB/day, about 17 TB per 30 days, about 52 TB with 3 replicas before compression. Now storage cost matters: compress, keep every point for 7 days and 1 point in 6 after that (the pay calculation runs daily, so it already has its numbers), or move older days to object storage as columnar files.
- Watchers: about 1 M connections, so about 40 gateway nodes at 25,000 each, plus headroom.
- Rider phones: make the interval adaptive (10 s when the rider is standing still) to cut writes without hurting freshness when moving.

What does not change: the API, the data model, the shape of the design. That is the point to make: a good design scales by adding nodes and partitions, not by redrawing. And the reverse: at 10x smaller (10,000 riders, 2,000 writes/s), I would drop Kafka and Cassandra, write latest to Redis and history in batches to one partitioned Postgres, and say so.

**Follow-ups:**
- Which part breaks first at 10x? (The single Redis primary for latest plus pub/sub; then the history store's disk.)
- How do you find out the real peak before launch? (Last year's IPL-final and Diwali dashboards for active riders, plus a load test at 2x that number.)
- Would you still keep every point for 30 days? (Only if pay or disputes need them; otherwise downsample after 7 days and say what you lose.)

### Q: An AI assistant wrote this design for the same problem. Review it.
**Mode:** ai-pair

```text
1. Customers poll GET /orders/{id}/location every 1 second for a smooth map.
2. Every point is ZADDed to a Redis sorted set history:{rider_id} (score = timestamp);
   30 days of history stay in Redis so lookups are fast.
3. Ingest publishes to Kafka topic locations, keyed by city, so each city is processed in order.
4. Live riders are kept in one GEO set riders:all. After each GEOADD we run
   EXPIRE riders:all 30 so offline riders drop out after 30 seconds.
5. The history writer gets points by SUBSCRIBing to the same Redis pub/sub channels
   that feed the customer gateways, and writes them to the history store.
```

The flaws, the fix for each, and how I would verify it:

1. **Polling every 1 s.** 100,000 watchers x 1 req/s = 100,000 req/s, five times the write rate, and 4 of 5 answers are the same point (GPS only changes every 5 s). Fix: push over WebSocket or SSE when a point arrives (20,000 pushes/s), or at least poll every 5 s with the snapshot cached. Verify: load test both and compare requests/s and p99 at the API.
2. **30 days of history in Redis.** 57.6 GB/day x 30 = about 1.7 TB of RAM, doubled for a replica, plus Redis overhead per entry; a restart without persistence loses it all. Fix: history in a disk store built for appends (Cassandra/Scylla, or partitioned Postgres at smaller scale) with a 30-day TTL; Redis keeps only the latest point. Verify: size the RAM bill on paper, and run the 30-day retention job on a test table.
3. **Kafka keyed by city.** Bengaluru alone may be a big share of the traffic and all of it lands on one partition, read by one consumer: a hot partition that caps throughput. Order is only needed per rider, not per city. Fix: key by rider_id. Verify: per-partition lag and bytes in a load test with real city skew.
4. **EXPIRE on the GEO set.** A GEO set is one sorted-set key; EXPIRE applies to the whole key, not to each rider. With 20,000 GEOADDs a second the TTL keeps being reset, so no rider ever drops out; if updates ever pause for 30 s, every rider vanishes at once. Fix: per-rider key loc:{rider} with EX 30, plus a sweeper that removes riders from the GEO set when their key is gone. Verify: stop one test rider, check it leaves the GEO set within about 30 s while others stay.
5. **History fed from pub/sub.** Redis pub/sub is fire-and-forget: while the history writer restarts or falls behind, messages are dropped, and the history is used for pay. Fix: the history writer consumes Kafka (durable, replayable, with offsets); pub/sub is only for the live view, where a lost point is replaced in 5 s. Verify: kill the writer for a minute during a load test and count rows: none missing after it catches up.

How I would run the AI here: ask it for a first draft, then check every number it states against my own estimates before reading its boxes, and ask it "what happens when this component restarts?" for each part. I accept nothing I have not checked.

**Follow-ups:**
- The AI says "Redis can do 1 M ops/s so polling is fine". Response? (Throughput is not the issue alone: 80% of those requests carry no new data, and every one costs a TLS request through the load balancer and app. Push is cheaper and fresher.)
- How do you show the interviewer you are verifying, not trusting? (Say the check out loud: "it claims X; 20,000 x 100 B is Y; that matches / does not match".)
- Which flaw would you fix first? (History from pub/sub and history in RAM: they lose pay data. Polling and city keys cost money and latency but lose nothing.)

### Q: You have 6 WebSocket gateway nodes. How does one GPS point reach exactly the right customer?
**Mode:** no-ai

Step by step for rider R7 carrying order O9:
1. The customer's app opens `WS /v1/orders/O9/track`; the load balancer picks any gateway, say gw-3.
2. gw-3 checks the customer owns O9, reads `ord:O9:rider` (R7), sends the snapshot from `loc:R7` at once, then SUBSCRIBEs to channel `ord:O9`.
3. R7 sends a point. Ingest sets `loc:R7` (only if the seq is newer, EX 30), then PUBLISHes the point on `ord:O9`.
4. Redis delivers it only to subscribers of `ord:O9`, which is gw-3. gw-3 writes it to that one socket.
5. If the socket is slow, gw-3 keeps only the newest point for it (latest-wins), so memory never grows.

So pub/sub is the registry: no table of "which customer is on which gateway". The alternative is an explicit registry (`conn:O9 -> gw-3`, written on connect, with a TTL refreshed by heartbeats) and ingest calling gw-3 directly. That saves Redis broadcast work at very large scale but adds a table that goes stale when a gateway dies. At 100,000 watchers, pub/sub is simpler; in Redis Cluster use sharded pub/sub so a message does not go to every node.

Failures: if gw-3 dies, its 25,000 customers reconnect with backoff and jitter (spread over, say, 10-30 s so the others are not flooded), land on other gateways, get the snapshot, and continue. For a deploy, drain one gateway at a time instead of killing it.

**Follow-ups:**
- Why not sticky sessions? (Nothing in a gateway is needed after a reconnect: the snapshot comes from Redis. Stateless reconnects are simpler.)
- SSE or WebSocket here? (The customer never sends anything back, so SSE is enough and reconnects for you; WebSocket is fine if the app already uses it for chat.)
- How do you know updates reach customers in time? (Put the point's GPS time in every push; the app reports age at display; alert when the p99 age goes over 10 s.)

### Q: NALSD style: how many machines for the live path, across 3 zones, and why?
**Mode:** no-ai

Planning numbers below are estimates; I would confirm each with a load test.

- Ingest: 20,000 req/s at ~5,000 per node = 4 nodes needed. To survive losing a whole zone, the other 2 zones must hold 4 nodes: 2 per zone x 3 zones = 6 total, and 4 remain after a zone loss. Add 1 per zone so a rolling deploy during a zone outage still fits: 9.
- Gateways: 100,000 connections at ~25,000 per node = 4 needed; same zone math: 6, or 9 with deploy headroom.
- Redis (latest + pub/sub): about 15 MB of data and ~20,000 writes/s plus pushes: one shard is enough; 1 primary + 2 replicas, one per zone, automatic failover.
- Kafka: 3 brokers, one per zone, replication factor 3, min.insync.replicas = 2, so one zone down still accepts writes. 2 MB/s in is light.
- History store: 1.73 TB x 3 replicas = about 5.2 TB before compression. Keeping disks at most about half full for compaction and growth: 4 TB disks hold 2 TB each, so 3 nodes minimum; run 6 (2 per zone) for write throughput and so a zone loss leaves 4.

Then I say what degrades first under overload: the history writer falls behind (Kafka buffers it, users see nothing), before the live path. And I would ship any change to ingest with a canary in one zone, comparing the p99 and the "dot older than 10 s" rate before rolling on.

**Follow-ups:**
- Why "N+2" and not "N+1"? (One node can be down for a deploy or repair while another fails unexpectedly.)
- Zone A goes down mid-round: what do you do first? (Mitigate: shift traffic to B and C at the load balancer, confirm capacity holds, check Redis failed over; investigate later.)
- What is your SLI for this system? (Share of active orders whose latest point is under 10 s old, measured every minute; SLO 99.9%.)
