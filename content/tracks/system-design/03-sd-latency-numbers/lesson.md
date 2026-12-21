---
id: sd-latency-numbers
title: Latency numbers every engineer should know
track: system-design
level: 0
minutes: 50
prerequisites: [sd-estimation, net-tcp-handshake, net-tls]
skills: [latency-numbers, round-trip-time, throughput-vs-latency, percentiles, latency-budget, tail-latency, fan-out]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Add a cache", "call the services in parallel", "put a CDN in front", "keep
the connection open": every one of these design moves exists because some
operations are thousands of times slower than others. If you do not know that
reading RAM takes about 100 nanoseconds, an SSD read tens of microseconds, and
a request from Bengaluru to the US about a quarter of a second, you cannot tell
which part of your design is slow, and you cannot answer "will this meet a
200 ms target?". Interviewers ask exactly that. They also ask about **tail
latency**: why the p99 matters more than the average, and why a request that
fans out to 100 servers is slow far more often than any single server. This
lesson gives you the table to memorise, the network costs of handshakes and
distance, percentiles, latency budgets, and the fan-out formula. In the lab you
measure your own machine and compute a real checkout path.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Computer times are too small to feel, so stretch them.
Pretend **1 nanosecond is 1 second** of Ravi's life in his kitchen. The salt
**already in his hand** takes 1 second to use. The jar on the **shelf behind
him** takes just under 2 minutes to fetch. Anything from the **godown
across town** takes most of a day: someone must go and come back. A delivery
from the **old warehouse where a clerk must first walk to the right rack**
takes months. A parcel **to Mumbai and back** takes most of a year, and one
**to the US and back** takes about 7 years. Ravi plans his cooking around
these trips: he keeps what he uses often in his hand or on the shelf, he sends
one boy for many things at once instead of many boys one after another, and he
never waits for a parcel from the US while customers wait for their dosa.

- salt in his hand (1 s) = **L1 CPU cache**, about 1 ns (the data the CPU core is already using)
- shelf behind him (100 s) = **RAM**, about 100 ns (main memory)
- godown across town (6-28 hours) = **NVMe SSD random read**, about 20-100 microseconds
- next-door shop round trip (about 6 days) = **network round trip inside one data centre zone**, about 0.5 ms
- old warehouse, clerk walks to the rack (about 4 months) = **hard disk seek**, about 5-10 ms (a metal arm must move)
- parcel to Mumbai and back (about 9.5 months) = **Bengaluru to Mumbai round trip**, about 20-30 ms
- parcel to the US and back (about 7 years) = **India to US round trip**, about 200-250 ms
- one boy fetching many things at once = **parallel calls** (total time = the slowest trip, not the sum)
- the one boy who gets lost on the way = **tail latency** (the slow 1% of requests, the p99)

The table, at computer speed and at "1 ns = 1 s" speed (typical values on
current hardware; treat each as an order of magnitude, not an exact figure):

```
operation                               typical time      if 1 ns = 1 s
--------------------------------------  ----------------  ------------------
L1 cache reference                      ~1 ns             1 second
L2 cache reference                      ~3-5 ns           a few seconds
main memory (RAM) reference             ~100 ns           ~1.7 minutes
NVMe SSD random 4 KB read               ~20-100 us        6-28 hours
SATA SSD random 4 KB read               ~100-200 us       1-2 days
round trip in the same zone             ~0.1-0.5 ms       1-6 days
round trip between zones, one region    ~1-2 ms           12-23 days
HDD seek (random read on a spinning     ~5-10 ms          2-4 months
disk)
Bengaluru <-> Mumbai round trip         ~20-30 ms         8-11 months
India <-> US round trip                 ~200-250 ms       6-8 years

units: 1 ms = 1,000 us (microseconds) = 1,000,000 ns (nanoseconds)
```

🎬 **What the system does, step by step.** Ravi taps "Home" in the TiffinBox
app in Bengaluru. Servers are in Mumbai, round trip time (RTT) 25 ms. The phone
has no open connection yet, uses TLS 1.3, and the DNS answer is already
cached. The page target is 300 ms. The right column is the clock and what is
left of the budget after each event.

```
event                                                   clock after it   budget left
------------------------------------------------------  ---------------  -----------
t=0     tap; DNS answer already cached on the phone     0 ms             300 ms
TCP     SYN goes to Mumbai, SYN-ACK comes back (1 RTT)  25 ms            275 ms
TLS     ClientHello out, ServerHello..Finished back     50 ms            250 ms
        (TLS 1.3 = 1 RTT); phone sends GET /home
        right behind its Finished message
net     request travels to Mumbai (half an RTT)         62.5 ms          237.5 ms
srv 1   session check in Redis, same zone: 0.5 ms       63.0 ms          237.0 ms
srv 2   IN PARALLEL: menus from Redis 1 ms, offers      83.0 ms          217.0 ms
        service 20 ms, recommendations 15 ms;
        wait for the slowest = 20 ms
srv 3   last 3 orders from Postgres, indexed: 5 ms      88.0 ms          212.0 ms
srv 4   build the JSON response: 2 ms                   90.0 ms          210.0 ms
net     response travels back (half an RTT)             102.5 ms         197.5 ms
phone   parse and draw the screen: 10 ms                112.5 ms         187.5 ms
done    Home screen visible. 75 ms of 112.5 ms was      112.5 ms         187.5 ms
        network (3 RTTs), 27.5 ms was server work
2nd tap "Orders", same connection: no TCP, no TLS:      +25 ms network   (new budget)
        1 RTT + 10 ms server + 10 ms draw = 45 ms       45 ms
```

What if the app opens a new HTTPS connection for each of the 4 API calls on
the Home screen instead of reusing one? Each call pays TCP + TLS again (50 ms
from Bengaluru to Mumbai), so 200 ms of the 300 ms budget is spent on
handshakes before the servers do any work, and from a phone on a slow 4G link
with a 100 ms RTT the page cannot meet its target at all.

## Learn

### 1. Why the numbers matter

Design is mostly deciding **where data lives** and **how many trips** a
request makes. The numbers tell you the cost of each trip. A few rules that
fall straight out of the table:

1. Memory is about **1,000x faster than an SSD** (100 ns vs about 100 us), and
   an SSD is about **100x faster than a spinning disk seek** (about 100 us vs
   about 10 ms). That is why hot data goes into RAM (a cache) and why
   databases on SSDs replaced spinning disks for random reads.
2. A network trip **inside one zone** (about 0.5 ms) costs as much as several
   thousand RAM reads. So one call that fetches 100 items beats 100 calls that
   fetch one item each (the "N+1 query" problem).
3. A trip **across the country** (about 25 ms) is 50x a trip inside a zone,
   and a trip **across the world** (about 225 ms) is about 450x. So you keep
   chatty conversations inside one zone and put data near users.

### 2. Distance: the speed of light is a hard floor

Light in optical fibre travels at about **200,000 km per second**, which is
**200 km per millisecond**. A round trip doubles the distance, so every
**100 km of fibre adds about 1 ms of round-trip time** at the very least.

1. Bengaluru to Mumbai is about 840 km in a straight line. Fibre follows roads
   and railways, so the path is longer, say 1,200 km. Floor: 1,200 / 100 =
   **12 ms** round trip. Real measurements: about **20-30 ms**, because of
   routers, queues and indirect routes.
2. Mumbai to the US East Coast is about 12,500 km in a straight line. Floor:
   about **125 ms**. Real: about **200-250 ms**, because undersea cables do not
   go straight.
3. No amount of money makes this faster. The only fixes are: be **closer**
   (a region or CDN edge near the users), or make **fewer round trips**.

### 3. Handshakes: the hidden round trips

A brand-new HTTPS request does not cost one round trip. It costs several:

| Step | Round trips | What happens |
|---|---|---|
| DNS lookup | 0 if cached; else one or more trips to resolvers | name to IP address |
| TCP handshake | 1 | SYN, SYN-ACK (the ACK rides with the next packet) |
| TLS 1.3 handshake | 1 | key exchange and certificate (TLS 1.2 needs 2) |
| HTTP request and response | 1 | the actual work, plus server time |
| **Total, new connection, TLS 1.3** | **3** | |
| **Total, reused (keep-alive) connection** | **1** | |
| HTTP/3 (QUIC), new connection | 2 | QUIC combines the transport and TLS handshake into 1 |

Worked example:
1. Bengaluru to Mumbai, RTT 25 ms. New connection: 3 x 25 = **75 ms** before
   any server time. Reused: **25 ms**. Saved: 50 ms per request.
2. Bengaluru to a US server, RTT 225 ms. New connection: 3 x 225 = **675 ms**.
   Reused: 225 ms. This is why apps for Indian users serve from Indian regions,
   and why CDNs end the TLS handshake at an edge server in the same city.
3. Inside a data centre (RTT 0.5 ms), a new connection costs only 1.5 ms, but
   at 10,000 calls a second the CPU spent on TLS handshakes adds up, so
   services keep **connection pools** to each other.

### 4. Throughput is not latency

**Latency** is how long one thing takes. **Throughput** (or bandwidth) is how
much gets through per second. A truck full of hard disks has huge throughput
and terrible latency.

```
time to move data = latency (round trips) + size / bandwidth
```

Network bandwidth is in bits per second: **1 Gbps = 125 MB/s**, 10 Gbps = 1.25 GB/s.

1. Copy a 1 GB database backup over 1 Gbps: 1,000 MB / 125 MB/s = **8 seconds**.
   Over 10 Gbps: 0.8 s.
2. Send a 20 KB menu to a phone on a 10 Mbps 4G link: 20 KB = 160 kilobits;
   160 / 10,000 kbps = **16 ms**, on top of the round trips.
3. Send a 2 MB photo on the same link: 16,000 kilobits / 10,000 = **1.6 s**.
   That is why images are resized, compressed and served from a CDN.

Typical disk throughput (sequential, estimates): HDD about 100-200 MB/s, SATA
SSD about 500 MB/s, NVMe SSD about 3-7 GB/s. Reading 1 MB sequentially from an
HDD therefore takes about 5-10 ms after the seek; from NVMe about 0.15-0.35 ms.

### 5. Percentiles: why averages lie

Collect the latency of every request and sort them. The **pN** (Nth percentile)
is the value that N% of requests are at or below.
- **p50** (the median): the typical request.
- **p95**: 1 in 20 requests is slower than this.
- **p99**: 1 in 100 requests is slower than this. This is the usual target in
  service level objectives (SLOs).

Worked example: Anu's notes API serves 100 requests. 98 take 20 ms, 2 take
2,000 ms (a garbage collection pause).
1. Average: (98 x 20 + 2 x 2,000) / 100 = (1,960 + 4,000) / 100 = **59.6 ms**.
   No request took 59.6 ms. The average describes nobody.
2. p50: sort, take the 50th value: **20 ms**.
3. p95: the 95th value: **20 ms**.
4. p99: the 99th value: **2,000 ms**. This is what 1 in 100 users feels.

Why p99 matters more than it sounds: one page load makes many requests, and
your most active users make the most page loads, so your best customers are
the ones who hit the tail most often. The lab has you write `percentile()`
yourself (the nearest-rank method used above: sort, then take the value at
position `ceil(N/100 x count)`).

### 6. Latency budgets: serial adds, parallel takes the slowest

A **latency budget** splits a target (for example "Home screen in 300 ms") into
an allowance per step, like a household budget.

1. **Serial** calls (one waits for the other): total = **sum**.
2. **Parallel** calls (all start together, you wait for all): total = **max**.

Worked example: TiffinBox's "Track my order" screen, server side.
1. Check the session: 1 ms.
2. Load the order from Postgres: 5 ms.
3. Then three independent things: rider location from Redis 1 ms, ETA service
   30 ms, restaurant status service 10 ms.
4. All serial: 1 + 5 + 1 + 30 + 10 = **47 ms**.
5. With step 3 in parallel: 1 + 5 + max(1, 30, 10) = 1 + 5 + 30 = **36 ms**.
6. Now the ETA service is the **critical path**: making the restaurant status
   faster saves nothing; making the ETA service faster saves every millisecond.

Only independent calls can run in parallel. The order must be loaded before
you know which rider to locate, so steps 1-2 stay serial.

### 7. Tail amplification: fan-out makes rare slowness common

When a request **fans out** to n servers in parallel and must wait for all of
them, it is as slow as the slowest one. If each server is slow with
probability p, independently:

```
P(at least one slow) = 1 - (1 - p)^n
```

With p = 1% (each server's p99 is "slow"):

```
servers (n)   1 - 0.99^n    meaning
-----------   -----------   -----------------------------------------
1             1.0%          the server's own p99
10            9.6%          about 1 in 10 requests hits a slow server
20            18.2%         about 1 in 5
100           63.4%         most requests are slow
1,000         99.996%       nearly every request is slow
```

So a search service that asks 100 index shards for every query has a p50 that
looks like a single shard's p99. To keep the whole request slow only 1% of the
time with 100 shards, each shard must be slow only `1 - 0.99^(1/100)` = about
**0.01%** of the time, 100x better than before. Fixes (from Google's paper
"The Tail at Scale", Dean and Barroso, 2013):

| Fix | How it works | Cost |
|---|---|---|
| Hedged requests | after the p95 time, send the same request to a second replica, use whichever answers first | a few % extra load |
| Timeouts with partial results | answer with 98 of 100 shards and mark the result partial | slightly worse results |
| Smaller fan-out | fewer, bigger shards, or a cache in front | bigger machines, less parallelism |
| Remove causes | fix GC pauses, noisy neighbours, slow disks | engineering time |

### 8. Trade-offs: ways to cut latency

| Technique | Saves | Costs |
|---|---|---|
| Cache in RAM (Redis, in-process) | a DB query (ms) becomes a memory read (sub-ms) | stale data, invalidation work, memory |
| Run independent calls in parallel | sum becomes max | more code, more load at once |
| Reuse connections (keep-alive, pools) | 2 RTTs per request | open connections use memory |
| Move closer (region in India, CDN edge) | tens to hundreds of ms per RTT | more regions to run, data copies |
| Batch (one call for 100 items) | 99 round trips | bigger responses, harder errors |
| Do it later (queue, async) | the user does not wait for SMS, email, analytics | the work finishes later; needs retries |
| Hedged requests | cuts the tail (p99) | extra load |

### 9. How to talk about latency in a design round

1. Put a target on the board early: "Home screen p99 under 300 ms."
2. Draw the request path and write a number next to every hop and call: RTT,
   Redis 0.5 ms, Postgres 5 ms, the payment provider 100+ ms.
3. Add serial calls, take the max of parallel ones, add the round trips, and
   compare with the target. Say which call is the critical path.
4. Name the tail: "This fans out to 20 shards, so about 18% of requests see a
   slow shard; I would add hedged requests and a timeout."
5. In an AI-pair round, check the AI's latency math: it often adds parallel
   calls as if they were serial, forgets the TCP and TLS round trips, or quotes
   an average where the target is a p99.

## Do it
Open the lab: you run a small benchmark on your own machine (a dict lookup, a
SQLite query and a localhost HTTP request) and save the result, write the
functions `serial`, `parallel`, `tail_prob`, `percentile` and a call-graph
`total` that hidden tests check, then compute TiffinBox's checkout latency
(new and reused connections) and its coupon fan-out tail.

## Check yourself
Take the quiz: order the latency table, handshake round trips, Gbps to MB/s,
p99 against the average, serial against parallel, and the fan-out formula.

## Interview angle
Interviewers want numbers next to boxes. Know the table well enough to say
"that is a cross-region call, about 25 ms per round trip, three of them on a
new connection", add serial calls and take the max of parallel ones, and talk
about p99, not averages. Mentioning tail amplification under fan-out and a
fix (hedged requests, timeouts with partial results) is a strong signal at any
level.
