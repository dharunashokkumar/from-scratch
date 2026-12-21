---
id: sd-mock-round
title: The mock design round (timed, scored)
track: system-design
level: 3
minutes: 90
prerequisites: [sd-design-url-shortener, sd-design-chat, sd-design-notifications, sd-design-news-feed]
skills: [design-round-flow, design-rubric, back-of-envelope-estimation, nalsd, ai-design-review, mock-interview, location-tracking, websocket-fanout]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
You now know caches, queues, sharding, replication and four worked designs.
That is not enough to pass a design round. The round is a 45 to 60 minute
conversation with a clock, and the interviewer fills in a score sheet while you
talk. Strong engineers fail it for boring reasons: they draw boxes before
asking a single question, they never say a number, they name Kafka without
saying why, they freeze when the interviewer says "your Redis just died", or
they go silent for four minutes. None of that is about knowledge. It is about
running the round.

This lesson shows how a real round flows minute by minute, gives you the
written rubric (7 dimensions, each scored 1 to 4, with what a "no hire" and a
"strong hire" actually sound like), and walks through one full mock problem:
**live order tracking for TiffinBox**, with real numbers in the style of
Google's SRE "NALSD" round. In the lab you do the mock yourself under a timer,
then review an AI-written design with 5 hidden flaws (the AI-pair skill), and
score yourself honestly.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A family meets an architect for 45 minutes and says
only "build us a house". A bad architect starts drawing rooms at once. A good
one first asks: how many people live here, what is the budget, does anyone need
a ground-floor bedroom, do you get water every day? Then she does quick sums on
a notepad: 5 people x 135 litres a day (the usual Indian planning number for a
home) = 675 litres, so a 1,000 litre tank covers a day with room to spare.
Only then she draws the floor plan. The family points at the kitchen and says
"show me the plumbing here", so she zooms in on that one room. The father asks
"what if the power goes for a day?", and she adds a backup tank on the roof
that fills by gravity. The mother asks "why one floor and not two?", and she
gives the cost on both sides. The whole time she talks while she draws, and the
family ticks boxes on a checklist they brought with them.

- interviewer = the family (owns the problem, answers questions, holds the checklist)
- problem statement = "build us a house" (vague on purpose, to see if you ask)
- requirements and scope = asking who lives there and what is not needed (no swimming pool)
- estimation = the water tank sum (numbers decide the size of every part)
- high-level design = the floor plan (all rooms and how they connect, no detail yet)
- deep dive = the kitchen plumbing drawing (one part, in full detail)
- reliability and operations = the backup tank for power cuts (what breaks, what still works)
- trade-offs = one floor vs two floors (what you gain, what you pay)
- communication = talking while drawing (the family can follow and correct you early)
- rubric = the family's checklist (each row scored 1 to 4)
- timer = the 45-minute meeting (run out of time and the plumbing never gets drawn)

Kinds of design round you will meet:

```
round flavour      where you meet it                       what changes                                   extra things scored
-----------------  --------------------------------------  ---------------------------------------------  -------------------------------------
classic product    most product companies, SDE-2 and up     open problem ("design X"), you pick the depth  requirements, data model, trade-offs
NALSD / infra      Google SRE, SRE and platform roles        real numbers: machines, disks, bandwidth       provisioning math, degradation,
                                                            per zone, N+2 headroom                         change and rollout safety
incident inside    SRE loops ("now zone A is down")          a failure is injected mid-round                mitigate first, root cause later
AI-pair            some companies (mostly coding rounds     an AI writes a first draft; you check it       finding and fixing AI mistakes,
                   so far: Meta, Canva, Google pilot)      and fix it out loud                            proving each fix
No-AI in person    onsite rounds, Amazon (GenAI banned)    paper or whiteboard, no tools at all           fundamentals from memory

score   what it means on the sheet     what it sounds like
-----   ----------------------------  -----------------------------------------------------------------
1       no hire signal                "I'd use microservices and Kafka." (no reason, no number)
2       lean no hire                  right parts, but only after the interviewer pulls them out of you
3       hire signal                   right parts, with numbers and reasons, at the expected level
4       strong hire signal            drives the round, finds the hard part alone, says what breaks first
```

🎬 **What the system does, step by step.** One full mock: "Design live order
tracking for TiffinBox", 45 minutes, candidate Anu, interviewer Kumar. Score
sheet columns: R requirements, E estimation, H high-level design, D deep dive,
T trade-offs, O reliability and operations, C communication. "-" = not scored yet.

```
clock  event                                          board after it                                      score sheet after it
-----  ---------------------------------------------  --------------------------------------------------  --------------------------
00:00  Kumar: "Design live order tracking for         (empty)                                             R- E- H- D- T- O- C-
       TiffinBox." Timer starts, 45:00 left.
00:20  Anu: "Before I draw, can I ask a few           QUESTIONS: who watches? GPS how often? riders at    R- E- H- D- T- O- C-
       questions?" Writes 5 questions.               peak? how fresh must the dot be? keep history?
03:00  Kumar answers: customers + ops team; rider     FUNCTIONAL: rider sends GPS; customer sees rider    R- E- H- D- T- O- C-
       app sends GPS every 5 s; 100,000 riders        on map + ETA; ops city map; 30-day history
       at peak; dot under 10 s old; history 30 days   NON-FUNCTIONAL: dot < 10 s old, 99.9% live view
       for disputes and rider pay.                    OUT OF SCOPE: dispatch, payments, chat
05:00  Anu reads the list back. Kumar: "Agreed."      (same, boxed as "AGREED")                           R4 E- H- D- T- O- C-
                                                                                                          (asked first, wrote scope,
                                                                                                           named what is out)
06:00  Anu: "100,000 riders every 5 s is 2,000        ESTIMATES: writes/s = 2,000                         R4 E- H- D- T- O- C-
       writes per second."  (a slip)
06:40  Anu rechecks out loud: 100,000 / 5 =           ESTIMATES: writes/s = 100,000 / 5 = 20,000          R4 E- H- D- T- O- C-
       20,000. "I said 2,000, it is 20,000."
09:30  Anu adds bytes, history and connections.       + 100 B x 20,000 = 2 MB/s = 16 Mbps in              R4 E3 H- D- T- O- C-
       Kumar: "OK, move on."                           + 20,000 x 3,600 x 8 h = 576 M points/day           (all numbers there, but
                                                       + x 100 B = 57.6 GB/day, x 30 = 1.7 TB              one slip, caught by self)
                                                       + ~100,000 open customer connections
10:00  API on the board.                             API: POST /v1/riders/{id}/locations (batch)          R4 E3 H- D- T- O- C-
                                                      WS /v1/orders/{id}/track (server push)
                                                      GET /v1/orders/{id}/location (snapshot)
13:00  Data model.                                    latest: Redis loc:{rider} TTL 30 s                  R4 E3 H- D- T- O- C-
                                                      history: (rider_id, day) -> points, 30-day TTL
                                                      order:{id}:rider -> rider_id
20:00  High-level boxes and arrows, with the          rider app -> LB -> ingest (x6) -> Redis latest      R4 E3 H3 D- T- O- C-
       number on each arrow.                          ingest -> Kafka (12 partitions) -> history writer   (complete and sized; no
                                                      -> Cassandra; ingest -> pub/sub -> WS gateways      word on how a gateway knows
                                                      (x6) -> customer apps; ETA service                  which orders it holds yet)
21:00  Kumar: "Go deep on whatever you think is       circle drawn around ingest -> Redis -> gateways     R4 E3 H3 D- T- O- C-
       hardest."  Anu: "The write path and the
       fan-out to watchers."
31:00  Anu walks one point end to end: auth, seq,     DEEP DIVE: SET loc:R7 {..} EX 30; PUBLISH           R4 E3 H3 D4 T- O- C-
       dedupe, SET with TTL, publish on               ord:O9; gateway subscribed to ord:O9 pushes;        (found the hard part alone,
       ord:{order}, gateway pushes, latest-wins       slow client: drop old, keep newest; reconnect:      exact steps, a number for
       for slow clients, snapshot on reconnect.       snapshot from Redis first                           each hop)
33:00  Kumar injects a failure: "The Redis primary    FAILURES: Redis primary down -> replica promoted    R4 E3 H3 D4 T- O- C-
       holding latest locations just died."           (~30 s, estimate); riders resend every 5 s so the
       Anu: mitigate first: replica takes over,       data refills by itself; UI shows "last seen 20 s
       data refills in 5 s, UI shows "last seen".     ago" instead of a frozen dot
36:00  Anu adds two more failures without being       + gateway node dies -> clients reconnect via LB     R4 E3 H3 D4 T- O3 C-
       asked; skips change safety and alerts.         + rider in a basement -> app buffers, uploads       (mitigate first, 3 failures;
                                                        batch with seq numbers later                      no alerts, no rollout plan)
40:00  Trade-offs: WebSocket vs SSE vs polling;       TRADE-OFFS: WS (2-way, more infra) vs SSE           R4 E3 H3 D4 T3 O3 C-
       Redis vs Postgres for latest; pub/sub drops    (1-way, simple) vs polling 5 s (20k req/s, but
       messages when nobody listens (fine here).     dumb); pub/sub loses messages, OK: next in 5 s
43:00  Anu sums up in 60 seconds and names what       SUMMARY + "next: multi-region, ops alerts"          R4 E3 H3 D4 T3 O3 C-
       she would do next with more time.
45:00  Timer rings. Round stops.                      (board frozen)                                      R4 E3 H3 D4 T3 O3 C4
       Kumar adds up: 4+3+3+4+3+3+4 = 24 of 28.                                                           total 24/28 -> hire band
```

What if Anu had started drawing boxes at 00:20 instead of asking? At 20:00 Kumar
asks "how many writes per second?", the board has one Postgres box taking 20,000
synchronous inserts a second, and R and E both drop to 1: a no-hire, however
neat the diagram looks.

## Learn

### 1. How a real round flows

A design round is 45 to 60 minutes. The first 2 to 5 minutes are hello and
the last 5 are your questions to them, so you get about **40 minutes of design
time**. Spend it like this (45-minute round):

```
phase                          clock        what ends up on the board
-----------------------------  -----------  ---------------------------------------------
1. requirements and scope      00 - 05      functional, non-functional, out of scope
2. estimates                   05 - 10      writes/s, reads/s, bytes/s, storage, connections
3. API + data model            10 - 15      3-5 endpoints, 2-4 tables or keys
4. high-level design           15 - 20      boxes and arrows, a number on each arrow
5. deep dive                   20 - 32      the hardest part, step by step
6. failures and operations     32 - 38      what breaks, what the user sees, alerts
7. trade-offs and summary      38 - 45      a table of choices, then a 60-second recap
```

In a 60-minute round, keep phases 1 to 4 the same and give the extra 15
minutes to the deep dive and failures. Those are where senior signals live.

The interviewer does three things during this: answers your questions (often
with numbers ready), pushes on one part ("go deeper on the write path"), and
injects a change or a failure ("traffic is 10x", "zone A is down"). Your job
is to drive. If you are waiting for the next question, you are losing points.

Three flavours to know, all from 2025-2026 practice:
1. **NALSD** (non-abstract large system design). Google's SRE hiring uses it:
   design at scale with real numbers, provisioning, reliability and change
   management (Google SRE talk, SRECon18 Asia; chapter 12 of The Site
   Reliability Workbook). "Non-abstract" means "how many machines, in which
   zones, with how much disk", not just boxes.
2. **AI-pair rounds.** Meta (AI-enabled coding round, pilot from October 2025),
   Canva (AI expected since June 2025) and a Google pilot (2026) let you use
   an AI. They grade **validating and fixing the AI's output**, not prompting
   skill alone; leaning on the AI without understanding counted against
   candidates in Google's pilot. These are coding rounds today. Reviewing an
   AI-written design uses the same skill, which is why the lab trains it.
3. **No-AI in person.** Amazon's guidelines ban GenAI in interviews unless
   allowed, and Google, Cisco and McKinsey added in-person rounds in 2025 to
   check fundamentals. Paper, a pen, your memory.

### 2. The rubric: 7 dimensions, scored 1 to 4

This is the sheet the lab and Claude use. It is this track's practice rubric,
built from how SRE and backend design rounds are described; no company
publishes its exact form, but the dimensions match what interviewers report
scoring.

```
1. REQUIREMENTS AND SCOPE
   1  starts drawing at once; never asks who uses it or how many
   2  asks 1-2 questions, but no written scope; builds features nobody asked for
   3  functional + non-functional list, agreed out loud, before any box
   4  as 3, plus finds the number that decides the design ("dot under 10 s old")
      and puts something out of scope on purpose

2. ESTIMATION WITH NUMBERS
   1  no numbers, or "it's a lot of traffic"
   2  some numbers, wrong by 10x or more, or never used later
   3  writes/s, bytes/s, storage, connections, correct within ~2x, shown as arithmetic
   4  as 3, and uses them to decide ("16 Mbps is nothing; 20,000 inserts/s
      with indexes is the real problem")

3. HIGH-LEVEL DESIGN
   1  boxes with buzzwords, data flow unclear, a part that cannot work
   2  works for one user; misses a main flow (history, or the watchers)
   3  every requirement has a path on the board; a number on each arrow
   4  as 3, and the simplest design that meets the numbers, nothing extra

4. DEEP DIVE
   1  cannot go below the box level when asked
   2  goes deeper only with heavy help; vague steps
   3  walks one request end to end with exact keys, calls and timeouts
   4  picks the hardest part alone, handles ordering, duplicates, slow clients

5. TRADE-OFFS
   1  "X is the best" with no cost named
   2  names options but no reason to pick one
   3  2-3 real choices, each with what you gain and what you pay
   4  as 3, and says when the choice would flip ("at 1 M riders I'd shard Redis")

6. RELIABILITY AND OPERATIONS
   1  ignores failure, or says "we add redundancy" and stops
   2  mentions failures only when asked; fixes root cause before protecting users
   3  2-3 failures, mitigate first, what the user sees, retries with idempotency
   4  as 3, plus SLO, alerts, capacity headroom (N+2), safe rollout and rollback

7. COMMUNICATION AND DRIVING
   1  long silences, or talks without checking in; interviewer has to pull
   2  answers questions but never leads; loses track of time
   3  thinks out loud, checks in at each phase, keeps to the clock
   4  as 3, recovers from own mistakes calmly, ends with a clear 60-second summary
```

Turning the sheet into a result (this track's scale, an estimate of how
panels decide, not any company's official rule):

```
total (of 28)   result
-------------   -----------------
7 - 13          no hire
14 - 18         lean no hire
19 - 23         lean hire
24 - 28         hire / strong hire
```

One hard rule on top of the total: a single 1 in requirements, estimation
or communication caps the result at "lean no hire". A 4 in the deep dive
does not rescue a 1 in requirements, because you designed the wrong thing.

### 3. The mock problem and a model answer

**Problem.** Design live order tracking for TiffinBox. Riders' phones send GPS
every 5 seconds. About 100,000 riders are active at peak. Customers watch
their rider on a map with an ETA. History is kept 30 days.

**Step 1: requirements.**
- Functional: riders send location; the customer of an active order sees the
  rider's dot and an ETA; the ops team sees a city map; 30-day history per
  rider for disputes and rider pay.
- Non-functional: the dot is under 10 s old (two GPS rounds); the live view
  is 99.9% available; losing one point is fine, losing a whole trip's history
  is not; battery and mobile data on the rider's phone matter.
- Out of scope: assigning riders (dispatch), payments, chat, the routing engine
  itself.

**Step 2: estimates (with the arithmetic).**
1. Writes: `100,000 riders / 5 s = 20,000 location writes per second`.
2. Payload: about 100 bytes per point (rider id, order id, lat, lon, time,
   speed, heading, accuracy, sequence number, framing). Ingest:
   `20,000 x 100 B = 2,000,000 B/s = 2 MB/s = 16 Mbps`. Tiny. The hard part
   is the **count** of writes, not the bytes.
3. History: assume the peak rate for the equivalent of 8 hours a day (lunch
   and dinner rush; an estimate). `20,000 x 3,600 = 72 M points/hour`,
   `x 8 = 576 M points/day`, `x 100 B = 57.6 GB/day`,
   `x 30 days = 1,728 GB, about 1.7 TB`. With 3 replicas: about 5.2 TB of disk
   before compression.
4. Watchers: about one active order per rider at peak, so up to 100,000 open
   customer connections, each getting an update every 5 s:
   `100,000 / 5 = 20,000 pushes/s`, about 16 Mbps out.
5. Latest locations: `100,000 keys x ~150 B (with Redis overhead, estimate)
   = 15 MB`. Fits in memory many times over.

**Step 3: API.**
```
POST /v1/riders/{rider_id}/locations     body: [{seq, lat, lon, ts, speed, heading}, ...]  -> 202
GET  /v1/orders/{order_id}/location      -> {lat, lon, ts, eta_min_low, eta_min_high}  (snapshot)
WS   /v1/orders/{order_id}/track         server pushes {lat, lon, ts, eta...} about every 5 s
```

**Step 4: data model.**
```
Redis   loc:{rider_id}        -> {lat, lon, ts, seq}     SET ... EX 30     (latest, 30 s TTL)
Redis   ord:{order_id}:rider  -> rider_id                 set at assignment, deleted on delivery
Redis   riders:geo:blr        GEO set for "riders near a restaurant" (dispatch reads it)
History (Cassandra-style)     key (rider_id, day), clustered by (ts, seq), table TTL 30 days
```
Why TTL 30 s: 6 missed updates in a row means the rider is offline (app
closed, phone dead). After 30 s the key is gone, so the map shows "last seen"
instead of a dot pretending to be live. Note: Redis TTL works per key. A GEO
set is one sorted-set key, so its members have no TTL of their own; a sweeper
removes riders whose `loc:` key expired.

**Step 5: high level** (see the diagram below).

![diagram](diagram-tracking.d2)

**Step 6: deep dive on the write path and the fan-out.** One point, end to end:
1. Rider app collects 1 point every 5 s and sends it (or a small batch after a
   gap) over a kept-alive HTTPS connection; each point has a `seq` number.
2. The load balancer sends it to any of the stateless ingest nodes (estimate:
   ~5,000 requests/s each, so 4 needed, 6 run for N+2 headroom).
3. Ingest checks the rider's token and drops points whose `seq` it has already
   seen (dedupe key `(rider_id, seq)`), so retries never double-count.
4. `SET loc:R7 {...} EX 30`, but only if `seq` is newer than the stored one
   (a short Lua script), so a late old point never moves the dot backwards.
5. Look up `ord:{order}:rider` (cached in ingest for the trip), then
   `PUBLISH ord:O9 {...}`.
6. Append the point to Kafka topic `rider-locations` (12 partitions, key =
   rider_id, so one rider's points stay in order). A history writer reads in
   batches of ~1,000 and writes to the history store. Answer `202` once Redis
   and Kafka have the point (if Kafka is slow, the node's local disk buffer
   takes it instead); the history store is never in the request path.
7. Each WebSocket gateway node holds ~25,000 connections (a conservative
   planning number; real nodes can hold far more). On connect it reads
   `loc:{rider}` and sends it at once (snapshot), then subscribes to
   `ord:{order}`. Redis pub/sub is the registry: ingest never needs to know
   which gateway holds which customer.
8. Slow client: keep only the newest point per connection (latest-wins), never
   a growing queue. One stale point is worthless once the next one exists.
9. ETA: a separate service runs road routing (not straight-line distance)
   every 30 s or when the rider leaves the route, and shows a range, "12-15 min".

**Step 7: failures, mitigate first.**

| Failure | What the user sees | Mitigation first | Then |
|---|---|---|---|
| Redis primary dies | dot freezes for the failover (tens of seconds; Sentinel's sample config waits 30 s before calling the primary down) | replica promoted (Sentinel / managed failover); riders resend every 5 s, data refills by itself | check why it died |
| A gateway node dies | 25,000 sockets drop | apps reconnect with backoff + jitter, LB sends them to other nodes, snapshot first | keep N+2 nodes |
| Kafka slow or down | nothing (live path does not wait) | ingest buffers to local disk for a few minutes, history fills later | alert on consumer lag |
| Rider in a basement | "last seen 1 min ago" | app buffers points, uploads a batch with seq numbers | history stays complete |
| IPL final night, 3x riders | slower updates | shed: send every 10 s instead of 5 s (server tells the app) | add ingest and gateway nodes |

Alerts: ingest p99 latency, share of active orders whose `loc:` key is older
than 10 s (the SLO), Kafka consumer lag, open sockets per gateway.

### 4. Trade-offs the interviewer expects

| Choice | Option A | Option B | Pick for TiffinBox |
|---|---|---|---|
| Push to customer | WebSocket: two-way, long-lived connections the LB must keep open | SSE: one-way over HTTP, built-in reconnect | either; SSE is simpler if the app never sends back |
| Or simply poll | polling every 5 s: 20,000 req/s, mostly unchanged answers | push: one message per real change | push at this scale; polling is fine for 1,000 orders |
| Latest location | Redis key with TTL: ~0.5 ms, lost on crash but refills in 5 s | Postgres row: durable, but 20,000 updates/s on hot rows | Redis |
| History | Cassandra/Scylla: built for heavy appends, table TTL | Postgres partitioned by day: one engine, drop old partitions | Cassandra at 576 M rows/day; Postgres up to a few M/day |
| Fan-out bus | Redis pub/sub: simple, drops messages if nobody listens | Kafka per order: durable, too heavy for 100,000 tiny topics | pub/sub (sharded pub/sub, Redis 7+, if clustered) |

### 5. Common failure patterns

| Pattern | What it sounds like | Fix |
|---|---|---|
| Jumping to boxes | "So we have an API gateway..." at minute 0 | first 5 minutes: questions and a written scope |
| No numbers | "It needs to scale" | say writes/s, bytes/s, storage, connections, with the sum |
| Buzzwords without trade-offs | "Kafka, Kubernetes, microservices" | for every part, one line: why, and what it costs |
| Ignoring failures | design ends when the boxes are drawn | always add "what breaks first" before the interviewer asks |
| Root cause before users | "First I'd find out why Redis died" | first protect users (failover, shed, roll back), then investigate |
| Not driving | waits for the next question | announce each phase: "Next I'll do estimates." |
| Silence | 3 minutes of quiet drawing | think out loud, even "I'm choosing between A and B because..." |

### 6. Running the mock alone

1. Paper and a pen (No-AI) or a plain text file. A phone timer set to 45:00,
   with alarms at 05, 10, 20, 32, 38.
2. Record your voice with the phone. You will hear your silences later.
3. Read the problem once. Write requirements before anything else.
4. At each alarm, move on even if the phase is not perfect.
5. At 45:00, stop. Do not "just finish" the diagram.
6. Score yourself on the 7 dimensions, then compare with the model answer
   above. Where they differ, the model answer wins, not your memory.
7. Write the weakest dimension down. Next mock (a new problem, 2-3 days later)
   starts with that one in mind.

### 7. Claude as the interviewer: two modes

**No-AI mode** (practice for onsite and Amazon-style rounds). Claude plays only
the interviewer and gives no design help:

```
You are a strict system design interviewer. Problem: live order tracking for
TiffinBox. Answer my clarifying questions with concrete numbers. Do not
suggest any design. At about minute 33 inject one failure. At the end score me
1-4 on: requirements, estimation, high-level, deep dive, trade-offs,
reliability, communication, quoting what I said as evidence.
```

**AI-pair mode.** You ask Claude for a first draft, then your job is the
review: check every number, find what breaks at 20,000 writes/s, fix it, and
say how you would prove the fix (a load test, a failure drill, a query plan).
You are graded on the review, not on the draft. Lab step 4 is exactly this.

```
Write a first-draft design for live order tracking for TiffinBox (100,000
riders, GPS every 5 s, 30-day history). Put in 3 to 5 realistic mistakes of
the kind AI drafts make (wrong arithmetic, a missing TTL, a single point of
failure, retries without idempotency) and do not tell me which. Then act as
the interviewer while I review your draft out loud. Score my
review 1-4 on: flaws found, fixes that fit the design, and how I would verify
each fix. List any flaw I missed only at the very end.
```

In both modes, ask Claude to quote your own words as evidence for each score.
A score with no quote behind it is a guess.

### 8. How to talk in the round

Open with: "Let me spend 5 minutes on requirements and numbers, then draw, then
go deep on the hardest part. Stop me anytime." Close with 60 seconds: the
requirements in one line, the key numbers, the 3 main parts, the biggest risk,
and what you would build next with more time. Interviewers write their notes
during that summary.

## Do it
Open the lab and set a 45-minute timer for steps 1 to 3. You write the
requirements, the estimates (checked as numbers), and a design with API, data
model, high level, deep dive, failures and trade-offs. Step 4 is the AI-pair
part: an AI-written design for the same problem is waiting in
`/lab/ai-design.md`; find its 5 flaws. Step 5: score yourself with the rubric.

## Check yourself
Take the quiz: the phase order, the estimates for this problem, what a 1 and a
4 sound like, mitigate-first, and how AI-pair rounds are graded.

## Interview angle
This lesson is the interview. The meta questions to be ready for: "Walk me
through how you would start", "Your estimate is off by 10x, what changes?",
"Here is a design an AI wrote, what is wrong with it?" and "Zone A just went
down." Each one tests the same habits: ask first, say numbers, protect users
before hunting the cause, and keep talking while you think.
