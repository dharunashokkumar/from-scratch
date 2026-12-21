---
id: sd-estimation
title: Back-of-envelope estimation
track: system-design
level: 0
minutes: 50
prerequisites: [sd-rounds-framework]
skills: [back-of-envelope, qps-estimation, peak-traffic, storage-estimation, bandwidth-estimation, cache-sizing, server-count-n-plus-2]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every design decision hides a number. "Do we need a cache?" depends on how many
reads per second. "One database or ten?" depends on how many writes and how
many terabytes. "How many servers?" is pure arithmetic. In the round you get 4
or 5 minutes to turn "2 million users" into requests per second, gigabytes per
year, megabits per second and a server count, without a calculator, out loud.
Interviewers do not want exact answers. They want the **right order of
magnitude**, the arithmetic shown, and the number then **used** to decide
something. A candidate who says "about 600 writes a second, one Postgres
primary handles that easily, so no sharding yet" beats one who draws ten shards
"for scale". This lesson gives you the units, the time tricks, the six standard
estimates and the way to say them aloud.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's family is planning his sister's wedding lunch
in Namakkal. Nobody knows the exact guest count, but the cook needs a plan
today. So they estimate. "About 1,000 guests (**people**). Each eats one meal
(**requests per person**). Lunch is served only from 12:30 to 2:00, so it is a
**rush**, not spread over the whole day. One cook serves 100 plates an hour
(**capacity of one worker**). The rice godown must hold 1,000 meals' worth
(**storage**). The road to the hall carries the vans (**bandwidth**). The
popular sweet goes in the small fridge near the counter (**cache**). And hire 2
extra cooks in case one falls sick and one is stuck in traffic (**spares**)."
Nobody counts grains of rice. Round numbers are enough to decide how many cooks
and how big a godown.

- guests = **DAU**, daily active users (people who use the app on a given day)
- meals per guest = **requests per user per day** (menu views, orders)
- meals in a day = **requests per day** (DAU x requests per user)
- meals per minute if spread over the whole day = **average QPS** (queries per second = per day / 86,400)
- the 12:30-2:00 rush = **peak QPS** (average x a peak factor, for example 5x at dinner, more on IPL final night)
- one cook's plates per hour = **per-server capacity** (requests per second one server handles safely)
- godown space = **storage** (records x size x days kept x copies)
- vans on the road per hour = **bandwidth** (bytes per second x 8 = bits per second)
- the small fridge for the favourite sweet = **cache memory** (keep the hot 20% that gets about 80% of reads)
- 2 extra cooks = **N+2 headroom** (survive one failure while another server is down for a deploy)
- "about 1,000", not "1,013" = **rounding** (powers of 10, so the math fits in your head)

The six estimates you can be asked for:

```
estimate          formula                                              unit        decides
----------------  ---------------------------------------------------  ----------  --------------------------------------
average QPS       DAU x requests per user per day / 86,400             req/s       baseline load, cost
peak QPS          average QPS x peak factor (2-10x)                    req/s       how many servers, DB size, autoscaling
storage           records/day x bytes each x days kept x copies        GB, TB      DB vs object storage, sharding, cost
bandwidth         QPS x bytes per response x 8                         Mbps, Gbps  network, CDN, egress bill
cache memory      hot items (about 20%) x bytes each x overhead        GB          one Redis node or a cluster
servers           peak QPS / per-server capacity, round UP, then +2    servers     fleet size, cost, failure tolerance
```

🎬 **What the system does, step by step.** Ravi estimates TiffinBox in the
round, out loud. The right column is everything written on the board after
each step. (These are estimates; the numbers are chosen to be realistic.)

```
step  what Ravi says / does                              board after it
----  -------------------------------------------------  ------------------------------------------------------------
1     "2 million daily active users."                    DAU = 2,000,000
2     "Each opens about 10 menus a day."                 DAU 2 M | menu reads/day = 2 M x 10 = 20 M
3     "Average: 20 M / 86,400."                          menu reads avg = 231/s   (trick: 2x10^7 / 10^5 = 200/s)
4     "Dinner peak is about 5x average."                 menu reads peak = 231 x 5 = 1,157/s
5     "1 in 10 users orders once a day."                 orders/day = 200,000 | avg 2.3/s | peak 11.6/s
6     "An order record is about 5 KB, stored 3 times."   orders/day 200,000 x 5 KB = 1 GB | x3 copies = 3 GB/day
7     "Keep orders for a year."                          storage = 3 GB x 365 = 1,095 GB = ~1.1 TB/year
8     "A menu response is 20 KB, at peak reads."         egress = 1,157 x 20 KB = 23,140 KB/s = 23.1 MB/s
                                                         x 8 = 185 Mbps at peak
9     "50,000 restaurants x 20 KB menu = 1 GB. Hot 20%." cache = 0.2 GB -> one small Redis node is plenty
10    "One API server: 400 req/s at a safe 60% CPU."     peak total = 1,157 + 11.6 = 1,169 req/s
                                                         1,169 / 400 = 2.9 -> round UP to 3 -> +2 spare = 5 servers
11    "Sanity check: 5 servers for 2 M users?"           5 servers, 1.1 TB/year, 185 Mbps, 0.2 GB cache:
                                                         plausible for one city -> stop estimating, start designing
```

What if Ravi forgets the peak factor and sizes for the average? He buys 3
servers for 231 menu reads a second (1 server + 2 spare), and at 8 pm on IPL
final night the real 1,169 requests a second need 2.9 servers' worth of
capacity, so all 3 run at their limit with no spare, and one crash or one
deploy takes TiffinBox down exactly when everyone is ordering dinner.

## Learn

### 1. Why rough numbers are enough

An estimate in a design round has one job: to **pick between designs**. The
choice changes only when a number moves by about 10x. 400 writes a second and
500 writes a second lead to the same design (one database primary). 400 and
40,000 do not (the second needs sharding or a queue). So you round freely,
keep one or two significant digits, and never spend a minute on the third
digit. You do spend a sentence on what the number means.

### 2. Units: powers of 10 and powers of 2

Computers count in powers of 2; disks, networks and cloud bills mostly count
in powers of 10. They are close enough that you treat them as equal in a round:

```
power of 2   exact value              about    name (decimal / binary)
----------   ----------------------   ------   -------------------------
2^10         1,024                    10^3     KB / KiB   (thousand)
2^20         1,048,576                10^6     MB / MiB   (million)
2^30         1,073,741,824            10^9     GB / GiB   (billion)
2^40         1,099,511,627,776        10^12    TB / TiB   (trillion)
2^50                                  10^15    PB / PiB
```

The error grows a little each step (2^30 is 7% more than 10^9, 2^40 is 10%
more than 10^12) and never changes a design. Sizes worth remembering
(estimates for typical data):

| Thing | Typical size |
|---|---|
| a user id, timestamp, small number | 8 bytes |
| a short text field (name, city) | 50-100 bytes |
| a database row with a dozen columns | 0.5-2 KB |
| a JSON API response (menu, profile) | 5-50 KB |
| a phone photo, compressed | 200 KB - 2 MB |
| one minute of 1080p video | about 40-130 MB (depends on bitrate) |

### 3. Time: 86,400 and the 10^5 trick

1. One day = 24 x 60 x 60 = **86,400 seconds**. Round it to **10^5** (100,000).
   The trick makes your per-second answers about 14% low (86,400 / 100,000 =
   0.864), which is fine for choosing a design. Say "about".
2. One month (30 days) = 2,592,000 s, about **2.5 million**.
3. One year = 31,536,000 s, about **3 x 10^7**.
4. The rule to memorise: **1 million a day is about 12 a second** (exactly
   11.57). So 100 million a day is about 1,200/s and 1 billion a day about
   12,000/s.

Worked example with a payments network: suppose it handles 20 billion
payments a month (UPI was in this range in 2025).
`20 x 10^9 / 2.6 x 10^6 = 7,700 payments a second on average`. Payments bunch
up on salary day and festival evenings, so the peak is several times that.

### 4. Traffic: from users to requests per second

The chain, every time:
1. **DAU.** Given, or estimate it (for example, 20% of 10 million registered
   users are active on a day = 2 million).
2. **Actions per user per day.** Split reads and writes; they scale differently.
3. **Per day** = DAU x actions.
4. **Average QPS** = per day / 86,400.
5. **Peak QPS** = average x **peak factor**. A global app spread across time
   zones may see 2-3x. A single-city food app with sharp lunch and dinner
   rushes sees more like 5x, and an IPL final or a Diwali sale can push it to
   10x or beyond for an hour. These are estimates: say the factor you chose
   and why.
6. **Read/write ratio** = reads / writes. A menu app is read-heavy (100:1 or
   more); a GPS tracker is write-heavy.

Worked example, write-heavy: TiffinBox delivery partners send their location.
1. At the dinner peak, 20,000 partners are on a delivery.
2. Each phone sends a GPS ping every 4 seconds.
3. Writes = 20,000 / 4 = **5,000 writes a second**.
That is already more than the 1,169 requests a second of all menu reads and
orders together, so the location store gets its own design (an in-memory
store keeping only the latest point per partner, not a row per ping in
Postgres). The number made the decision.

### 5. Storage

```
storage = records per day x bytes per record x days kept x copies
```

1. Records per day from step 3 above.
2. Bytes per record: add up the fields, or use the size table.
3. Days kept: forever, 1 year, 30 days? Ask. Logs are often 30-90 days.
4. Copies: databases keep replicas; distributed stores often use a
   **replication factor of 3** (HDFS's default is 3).

Worked example, Anu's notes API: 5,000,000 notes written a day, 2 KB each,
kept forever, 3 copies.
1. Per day: 5,000,000 x 2 KB = 10,000,000 KB = 10 GB.
2. With 3 copies: 30 GB a day.
3. Per year: 30 GB x 365 = 10,950 GB, about **11 TB a year**.
4. In 5 years: about 55 TB. That does not fit comfortably on one database
   server's disks, so by year two or three Anu needs sharding, or old notes
   moved to cheaper storage. Say this; it is the point of the estimate.

### 6. Bandwidth

```
bandwidth (bits/s) = requests per second x bytes per response x 8
```

1. Network speeds are in **bits** per second; file sizes are in **bytes**.
   Multiply by 8. Forgetting this is the most common bandwidth mistake.
2. **1 Gbps = 125 MB/s** (1,000,000,000 / 8 = 125,000,000 bytes).
3. Worked example (from the trace): 1,157 menu reads/s x 20 KB = 23,140 KB/s =
   23.1 MB/s x 8 = **185 Mbps** at peak. One server's 1 Gbps card could carry
   it, but it is spread over several servers anyway, and a CDN could serve the
   menu images.
4. Ingress (data in) and egress (data out) are separate. Clouds usually charge
   for egress, so egress is the one that shows up on the bill.

### 7. Cache memory: the 80/20 rule

Traffic is skewed: a small share of items gets most reads. The usual rule of
thumb (an estimate, not a law) is that **about 20% of items get about 80% of
the reads**.

1. Total size of the items: 50,000 menus x 20 KB = 1,000,000 KB = **1 GB**.
2. Hot 20%: **0.2 GB**.
3. Add overhead: Redis stores keys, pointers and metadata next to your values;
   plan for about 1.5-2x the raw size (estimate) = 0.3-0.4 GB.
4. Decision: fits in a single small Redis node. If the answer had been
   500 GB, you would say "shard the cache across nodes".

Another way, from traffic: cache what one day of reads touches. 20 M reads a
day over 50,000 menus touch most of them, so cache all 1 GB. Both answers say
"one node", which is all the decision needs.

### 8. Server count with headroom

1. **Per-server capacity**: how many requests a second one server handles
   while staying healthy (for example below 60-70% CPU, latency on target).
   This comes from a load test. In the round, state an assumption: a simple
   JSON API server often handles some hundreds to a few thousand requests a
   second; a heavy endpoint (image resize, PDF) far fewer.
2. `servers = peak QPS / per-server capacity`, **rounded up**. 2.1 servers
   means 3, never 2.
3. Add **N+2**: one spare so a server can be down for a deploy or a kernel
   patch, and a second spare so another can fail at the same time, and you
   still serve the peak. Google's SRE book describes this N+2 practice.
4. Worked example: 1,169 req/s / 400 per server = 2.92, round up to 3, plus 2
   = **5 servers**. For a whole availability zone failing, spread them over 2
   or 3 zones and check each remaining zone can carry the peak.

### 9. The round-numbers trick and saying it aloud

Write every number as `a x 10^n` with `a` between 1 and 10, then multiply the
`a`s and add the exponents.

1. `2 million x 10 = 2 x 10^6 x 10^1 = 2 x 10^7` reads a day.
2. `2 x 10^7 / 10^5 = 2 x 10^2 = 200/s`.
3. `200 x 5 = 1,000/s` at peak.
4. `1,000/s x 20 KB = 20,000 KB/s = 20 MB/s, x 8 = 160 Mbps`.

How it sounds: "Two million users, ten menus each, is twenty million reads a
day. A day is about ten to the five seconds, so about two hundred reads a
second on average, call it a thousand at the dinner peak. At twenty kilobytes
each that is twenty megabytes a second, about one sixty megabits. Small: one
Redis node and a handful of API servers." The exact numbers (1,157/s, 185
Mbps) are 15% higher. Same design.

Always finish with a **sanity check**: does the result fit the world? "5
servers for 2 million users in one city" is plausible. "5,000 servers" or
"half a server" means a slip of 1,000x somewhere: find it before moving on.

### 10. Trade-offs and choices inside an estimate

| Choice | Option A | Option B | When to pick which |
|---|---|---|---|
| Day length | 86,400 s exact | 10^5 s rounded | rounded in a no-AI round; exact when a check or a bill depends on it |
| Size for | average | peak | always peak for servers and databases; average for monthly cost |
| Peak factor | 2-3x | 5-10x | 2-3x for global, smooth traffic; 5-10x for one city, meal times, live sport |
| Storage copies | 1 | 3 | say both: raw data size, then with replication |
| Cache size | everything | hot 20% | everything if it is small (a few GB); hot set if it is huge |
| Headroom | N+1 | N+2 | N+2 for anything users wait on; N+1 for batch jobs that can wait |

### 11. How to talk about estimates in a design round

1. Ask for the inputs first: DAU, actions per user, sizes, retention, peak
   pattern. If the interviewer says "you decide", decide out loud.
2. Do reads and writes separately.
3. Write each step on the board, not only the result.
4. Round to one or two digits and say "about".
5. End each estimate with what it **decides**: "So one Postgres primary is
   fine for writes, reads go to a cache and two replicas, storage is 1.1 TB a
   year, no sharding for now."
6. In an AI-pair round, redo the AI's arithmetic on the board. AI drafts often
   slip a unit (KB vs MB, bytes vs bits) or divide by 3,600 instead of 86,400.

## Do it
Open the lab: you estimate TiffinBox from a scenario file (order and menu QPS,
peak, storage with replicas, cache size, peak egress, servers with N+2, and
the IPL night), then turn the formulas into small Python functions that hidden
tests check, and finish with a note that says the estimate aloud.

## Check yourself
Take the quiz: per-day to per-second, the bytes-to-bits trap, storage with
replication, cache size from the 80/20 rule, and rounding servers up with N+2.

## Interview angle
Spend 4-5 minutes on estimates, not 15. Show the chain (DAU, per day, average,
peak, storage, bandwidth, cache, servers), round hard, label assumptions, and
say what each number decides. A sanity check at the end ("does 5 servers for 2
million users sound right?") is the habit that catches 1,000x slips, and
interviewers notice it.
