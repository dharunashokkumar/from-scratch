---
id: ir-system-design-round
title: The system design round as a round - how the hour runs, how it is scored, and NALSD with real numbers
track: interview-rounds
level: 3
minutes: 90
prerequisites: [ir-incident-round, sd-rounds-framework, sd-estimation, sd-reliability]
skills: [round-design-time-plan, round-nalsd-estimation, round-nalsd-provisioning, round-nalsd-failure-modes]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
The System design track teaches you what to put on the whiteboard: caches,
queues, sharding, replication, and five full designs. This lesson is about the
**round**: the 45 or 60 minutes with a person who is filling a scorecard while
you talk. Many students who know the content still fail because they spend 25
minutes on requirements, never say a number, or reach minute 55 with no time
for the failure questions that carry the most points. For SRE, platform and
infra roles the round is usually **NALSD** (non-abstract large system design):
the same hour, but every box needs a real number of machines, disks and
gigabits, and the follow-ups test those numbers. This lesson gives you the
hour as a script and drills the numbers part, which is the part most people
skip.

## Picture
![diagram](diagram.d2)

Top: the 60-minute NALSD plan in five phases. Bottom: the chain of numbers
that the round is really about: each number feeds the next, and the
interviewer's failure follow-ups test the last ones.

## 💡 Understand it simply

🏠 **Real-life picture.** A NALSD round is **planning the kitchen for a
wedding with 5,000 guests**. A normal design round is choosing the menu: what
dishes, in what order, who serves what. A NALSD round asks the caterer harder
questions. How many guests per hour at the peak (the lunch rush)? How many
plates can one cook make per hour? So how many cooks, how many stoves, how
many gas cylinders? If one of the three kitchens loses gas, can the other two
still feed everyone? How many spare cooks in case two fall ill? The menu
still matters, but the caterer who says "we'll add more cooks if needed"
without a number does not get the contract.

- requirements + SLOs = how many guests, how fast each must be served, what is NOT on the menu
- estimates = the arithmetic: guests per hour, plates per cook, so cooks needed
- design = the menu and the kitchen layout (data flow: where each dish goes next)
- provisioning = the exact count of cooks and stoves per kitchen, with spares
- failure domain (zone) = one kitchen with its own gas line; it can fail as a whole
- headroom = not planning cooks at 100% busy, so a rush does not break them
- N+2 = two extra cooks per kitchen: one off sick, one more failing during the rush
- failure follow-ups = "kitchen 2 lost its gas at 1 PM; what happens?"
- scorecard = the client's checklist: did the caterer ask the right questions, show the maths, plan for trouble?

Kinds of design round and what each one scores:

```
round                     typical length  prompt looks like                         scored mostly on
------------------------  --------------  ----------------------------------------  ----------------------------------------
product design (HLD)      45-60 min       "design a URL shortener / chat / feed"    requirements, APIs, data model, trade-offs
NALSD / infra design      60 min          "log ingestion for 50,000 servers"        real numbers, provisioning per zone,
                                                                                    failure domains, operations
low-level design (LLD)    45-90 min       "design the classes for a parking lot"    entities, interfaces, extensibility
design review (AI-pair)   30-45 min       "here is a design an AI wrote; review"    finding the flaws, explaining why

estimation levels on the scorecard
no numbers                                                                          estimation 1
numbers only after the interviewer gave them                                        estimation 2
QPS, bytes, Gbps, TB/day with the maths shown                                       estimation 3
all of that, rounded sanely, and USED to decide (how many, which store)            estimation 4
```

🎬 **What happens in the round, step by step.** Kaveri Cloud, Kumar
interviewing Ravi for an SRE role, No-AI, 60 minutes. The prompt: "Design the
thumbnail service: customers upload images, and for each image we make three
thumbnail sizes." The right column is the state after each exchange.

```
[mm:ss] what was said or done                                   state after it
--------------------------------------------------------------  --------------------------------------------------
[00:00] I: Kaveri wants a thumbnail service. Images come in,    sheet: empty | 60:00 left | numbers: none
        three thumbnail sizes go out. Go.
[00:20] C: Plan for the hour: 10 minutes requirements, 15       time plan said at minute 0 (+)
        estimates, 20 design and provisioning, 10 failures,
        5 operations. Stop me if you want a different focus.
[00:40] I: Fine.
[00:50] C: How many uploads per second, average and peak?       requirements: scale
[01:00] I: 600 a second on average, 2,000 at peak.              numbers: 600 avg, 2,000 peak
[01:20] C: Image size? And how long may a thumbnail take to     requirements: size + latency SLO
        appear?
[01:35] I: 2 MB on average. 99% within 5 seconds.               SLO: p99 < 5 s
[01:50] C: Keep the originals? How long? Thumbnails?            requirements: durability + retention
[02:05] I: Originals 1 year, thumbnails forever. Never lose     open: CPU cost per image
        an original once we said "uploaded".
[02:30] C: Out of scope: image editing, a CDN for serving,      scope stated | 57:30 left
        face detection. Agreed?
[02:40] I: Agreed.
[03:00] C: How much CPU does one thumbnail job take, and what   asks for the provisioning facts (+)
        machines do we have?
[03:15] I: 150 ms of one core for all three sizes. Machines
        have 32 cores; Kaveri plans at 70% CPU. Three zones,
        and the rule is: peak with one zone down, then N+2.
[03:40] C: Requirements done at 3:40, early. Estimates now.     requirements: 4 | ahead of plan
[04:00] C: Bandwidth in: 2,000 x 2 MB = 4 GB/s at peak,         estimation: bytes/s and Gbps shown
        32 Gbps. Average 600 x 2 MB = 1.2 GB/s, 9.6 Gbps.
[05:30] C: CPU at peak: 2,000 x 0.15 core-seconds = 300 cores.  estimation: cores from the job cost
        Usable per machine: 32 x 0.7 = 22.4. 300 / 22.4 = 13.4,
        so 14 machines to carry peak with nothing broken.
[07:30] C: Zone rule: with one of three zones down, two carry   provisioning: zone math said out loud
        all of it: 7 each. Plus 2 per zone: 9 per zone, 27.
[09:00] C: Storage, originals: 600 x 86,400 x 2 MB = about      estimation: storage per day and year
        104 TB a day, about 38 PB a year at 1 year retention.
        That is the real cost here, not the CPUs.
[11:00] C: Thumbnails: about 60 KB for all three per image?     asks instead of inventing a number
[11:10] I: Yes, 60 KB.
[11:20] C: 600 x 86,400 x 60 KB = about 3.1 TB a day. Small.    estimation: 4 (used to decide)
        So: originals in object storage with 3 copies across
        zones, thumbnails in the same store, different bucket.
[13:00] I: Good. Design?                                        12 min ahead of plan | 47:00 left
[13:10] C: Upload API -> write the original to object storage   design: data flow with a reason per box
        (3 copies) -> only then answer "uploaded" -> put a job
        on a queue -> workers pull jobs, make 3 sizes, write
        them, mark done. The queue absorbs the 3.3x peak and
        lets a worker die without losing a job.
[16:30] I: Why not make the thumbnails inside the upload call?  probe on a trade-off
[16:45] C: Then upload latency includes 150 ms of CPU, and a    trade-offs: two options compared
        spike in uploads becomes a spike in CPU on the API
        boxes. The queue costs a few seconds of delay, which
        fits the 5 s SLO. Trade-off accepted.
[19:00] C: Provisioning check: 27 workers. Network per worker   provisioning: 4 (CPU + network checked)
        at peak: 4 GB/s read / 14 busy = about 0.29 GB/s,
        2.3 Gbps each. On 10 Gbps cards, fine.
[22:00] I: Failure follow-ups. Zone b goes down at peak.        FAILURES phase | 38:00 left
[22:15] C: 18 workers left, 18 x 22.4 = 403 cores against 300   reliability: zone loss with numbers
        needed. Still fine. Originals have 2 of 3 copies;
        the store re-replicates when b is back.
[24:30] I: The object store gets slow: writes take 2 s.         dependency slow
[24:45] C: Uploads wait 2 s: still inside a sane upload time.   reliability: timeouts + where retries go
        Workers: set a write timeout, retry with backoff and
        jitter on the WORKER, not on the client, so we don't
        multiply load. Queue lag grows; alert when the oldest
        job is older than 4 s, before the 5 s SLO breaks.
[28:00] I: A customer bulk-uploads at 10x for an hour.          10x spike
[28:15] C: 10x average is 6,000/s: 900 cores, more than 27 x   reliability: 4 (degrades on purpose)
        22.4 = 605. The queue holds the jobs; per-customer
        quotas so one customer can't starve others; thumbnails
        for that customer arrive late, not lost; scale workers
        up, and tell the customer the SLO is at risk.
[33:00] I: Operations?                                          OPERATIONS | 27:00 left
[33:10] C: Roll out workers zone by zone with a canary; alert   operations: 4
        on queue age and on failed jobs; a quarterly capacity
        review using the measured 150 ms per image.
[36:00] I: That's what I wanted. Questions?                     ROUND ENDS at 36:00 (finished early)
[36:10] C: What does an SRE here own in the first six months?
[38:00] I: (answers) Thanks, Ravi.

Kumar's sheet: requirements + SLOs 4 (scale, size, p99 5 s, retention, scope by
03:40), estimation 4 (32 Gbps, 300 cores, 104 TB/day, used to pick the store),
design 4 (flow with a reason per box), provisioning 4 (14 -> 7 per zone -> 9 -> 27,
network per worker), reliability 4 (zone loss, slow store, 10x spike, all with
numbers), operations 4, trade-offs 3 (one comparison, at 16:45). Overall 27 / 7 = 3.9
-> score 95 -> pass.
```

What if Ravi had said "we'll autoscale the workers" instead of "14, then 9 per
zone, 27"? Kumar's zone-loss follow-up would have had nothing to test:
estimation and provisioning at 1-2, and on a NALSD round that is the round.

## Learn

### 1. Where you meet this round

- **Google SRE.** Every SRE candidate takes one NALSD interview: a design at
  scale with real numbers, provisioning estimates, reliability and change
  management (Google Research, "Interviewing for systems design skills",
  SRECon18 Asia, 2018). A 2026 write-up of what SRE interviewers score lists
  infra/NALSD design as a 60-minute round on real numbers (capacity,
  provisioning), graceful degradation, dependency failures and where retries
  and timeouts go (techinterview.org, 2026-07-18).
- **How much it weighs.** Infra design is rated high weight for SRE and
  platform roles and medium for DevOps and production engineering (Design
  Gurus, 2026-11-19, candidate-report based, no public data). System design
  as a whole carries more weight in loops than before (Pragmatic Engineer,
  December 2024).
- **Product companies.** Stripe runs system design for experienced hires
  (Aced/Exponent guide, 2025-2026 candidate reports, small sample).
  Google's "Googleyness" round adds a technical design talk on your past work
  (Entrepreneur citing Business Insider, 2026-05-08).
- **India.** Flipkart's January 2026 offline SDE-2 drive ended with system
  design plus the hiring manager, after OA, machine coding, LLD and DSA (one
  candidate report, small sample). Razorpay's DevOps loop has an architecture
  design round (Dataford, 2026-08-01, 4-5 reports, small sample). For freshers
  on campus, the design round is often LLD instead (see the
  [rounds framework](/lessons/sd-rounds-framework)).

### 2. What it tests and how it is scored

The kit's `nalsd` rubric (from `round-rubrics/rubrics.md`):

| Dimension | 1 looks like | 4 looks like |
|---|---|---|
| requirements + SLOs | jumps to boxes | asks scale, latency, durability; states SLOs |
| estimation | no numbers | QPS, storage, bandwidth, machines; sane rounding, shows math |
| design | vague boxes | clear data flow, right storage, why each part |
| provisioning | ignores capacity | machines/disks/network per zone with headroom |
| reliability | single points of failure | failure domains, retries/timeouts placement, graceful degradation |
| operations | none | rollout, monitoring, alerting, capacity reviews |
| trade-offs | one option | compares 2 options with cost/latency/complexity |

Scale 1 not shown, 2 partial or prompted, 3 solid (hire bar), 4 strong.
Overall is the mean of the seven; pass needs at least 3.0 and no 1.

The kit sets no special cap for nalsd, but the scale's anchors bite hard
here: numbers you produce only after the interviewer hands them to you are a
2 ("needed prompting"), and "add more servers" with no count is a 1 on
provisioning. Two dimensions (provisioning and reliability) are decided
almost entirely in the last 25 minutes, which is why running out of time is
the most expensive mistake in this round.

### 3. How the round runs, minute by minute

```
00-01   Say the time plan out loud (10 / 15 / 20 / 10 / 5) and ask if they want a different focus
01-10   Requirements + SLOs: scale (avg and peak), sizes, latency SLO, durability, retention, out of scope.
        Ask for the hardware facts now (cost per request, machine size, zones, capacity rule)
10-25   Estimates: rate -> bytes/s -> Gbps -> per day -> retention -> copies. Write each step.
        Decide something with each number ("104 TB a day: storage is the cost")
25-45   Design + provisioning: the data flow with a reason per box, then the counts per zone:
        peak / capacity per machine, one zone down, + N+2; check network and disk too
45-55   Failure modes: zone loss, a slow dependency, a 10x spike. Say what users see,
        what the system does by itself, what you do, with the numbers
55-60   Operations: rollout (canary, zone by zone), alerts tied to the SLO, capacity reviews
```

A 45-minute product round uses the same shape with less arithmetic; the
[45-minute plan](/lessons/sd-rounds-framework) in the System design track
gives its phases. If you are ahead (Ravi was 12 minutes ahead at 13:00), spend
it on failures, not on more boxes.

### 4. In No-AI mode

The default, and Google adds in-person rounds to check fundamentals (Axios,
2025-08-12). On a whiteboard or a shared doc:
- **Keep a numbers column** on the side of the board: every estimate with its
  unit. You will point at it in the failure questions.
- **Round out loud**: "86.4 TB, call it 90". Interviewers want sane
  rounding, not decimals; say when you round.
- **Ask for facts you cannot know** (cost per request, machine size) instead
  of inventing them; if they say "assume", state your assumption.
- **Check in** at each phase change: "estimates done, moving to design unless
  you want more here."

### 5. In AI-pair mode

The kit lists nalsd among the rounds where AI-pair is realistic, mostly as a
design review: an assistant (or the interviewer) hands you a design and you
find what is wrong. The System design track's
[mock design round](/lessons/sd-mock-round) has exactly that drill: an
AI-written design with hidden flaws. In practice:
- Use the assistant for arithmetic you then check ("2,000 x 2 MB in Gbps"),
  never for the numbers' meaning.
- Ask it for a failure list ("what fails in this design if one zone dies?")
  and verify each claim against your own numbers; assistants often say "add
  a cache" where the bottleneck is disk.
- Expect "why this?" on every box you accepted. "The assistant suggested it"
  scores 1 on explaining choices.

### 6. Common failure patterns

1. **25 minutes of requirements.** Looks like: questions about every
   feature. Costs: no time for provisioning and failures (two dimensions).
   Fix: 10 minutes, and ask for the numbers you need, not every feature.
2. **No numbers, or numbers that go nowhere.** "It's a lot of data." Costs:
   estimation 1-2. Fix: every estimate ends in a decision ("so storage is the
   cost", "so a queue, not synchronous").
3. **"Autoscale" instead of a count.** Costs: provisioning 1, and the
   follow-ups have nothing to test. Fix: peak / per-machine capacity, one
   zone down, + N+2, per zone.
4. **Unit slips.** Bytes vs bits (1 GB/s is 8 Gbps), 1,000 vs 1,024, per
   second vs per day. Costs: estimation drops and every later number is wrong.
   Fix: write units on every line; use decimal units unless told otherwise.
5. **Happy path only.** The design works until something fails. Costs:
   reliability 1. Fix: for each box, say what happens when it is slow, dead,
   or flooded, and where the timeout and retry live.
6. **Repeating a memorised design.** You draw the URL shortener for a log
   pipeline. Costs: design and trade-offs at 2. Fix: start from this prompt's
   requirements; reuse building blocks, not whole designs.

### 7. A full worked round

Kaveri Cloud, Priya (hiring manager) and Kumar interviewing Anu for a
platform role, No-AI, 60 minutes. Prompt: "Backups for our 20,000 managed
Postgres databases." Shown here from minute 2, after the time plan was agreed.

```
[02:00] C: Sizes? I'd like the average and the biggest database, and how much changes per day.
[02:15] I: Average 50 GB, biggest 2 TB. About 5% of each database changes per day.
[02:40] C: What must a backup give us? Point-in-time restore, and how far back?
[02:55] I: Restore to any second in the last 30 days. Restore a 50 GB database within 1 hour.
[03:20] C: So: weekly full backups plus the write-ahead log (WAL) continuously, kept 30 days.
        Hardware: how fast can one backup worker move data, and where do backups go?
[03:40] I: 500 MB/s per worker. Object storage, 2:1 compression. Three zones, the usual N+2.
[04:00] C: Total data: 20,000 x 50 GB = 1 PB. WAL: 5% of 1 PB = 50 TB a day.
[05:30] C: Fulls once a week, spread evenly: 1 PB / 7 = about 143 TB a day. Plus WAL 50 TB:
        about 193 TB a day. Per second: 193 TB / 86,400 = about 2.2 GB/s, 18 Gbps, all day.
[08:00] C: Workers: 2.2 GB/s / 0.5 = 4.5, so 5 to carry it. One zone down: two zones carry 5, so
        3 per zone, + 2 = 5 per zone, 15 in total. Cheap; the network is the thing to watch.
[10:30] C: Storage for 30 days: fulls, keep 5 weekly copies to cover 30 days = 5 PB; WAL 30 x 50 TB
        = 1.5 PB; 6.5 PB raw, / 2 compression = about 3.3 PB in object storage.
[12:30] I: Now restores. The 2 TB database.
[12:45] C: 2 TB in 1 hour is 2,000 GB / 3,600 s = about 560 MB/s, more than one worker's 500.
        So the SLO as stated fails for the biggest one. Options: restore in parallel streams
        (split the full backup into chunks, 4 workers in parallel), or agree a different SLO for
        databases over 1 TB. I'd propose both and ask which the product wants.
[16:00] C: Design: an agent on each database host streams WAL every few seconds to object storage;
        a scheduler starts each database's weekly full on its own day (database id mod 7), so
        the load is flat; workers pull jobs from a queue; every backup gets a checksum and a
        catalogue entry (database, time range, location).
[22:00] C: The part people forget: a backup that was never restored is a hope. A daily job
        restores a random 1% of databases into a sandbox and checks a query. That's about
        200 restores a day: 200 x 50 GB = 10 TB, about 5.5 hours of one worker. Cheap.
[27:00] I: Zone a's object storage is lost for six hours.
[27:15] C: Backups are written with copies in all three zones, so restores work from b and c. New
        backups keep flowing to the two zones left; when a returns, it re-replicates. The 15
        workers are spread over 3 zones, so 10 remain, double the 5 needed.
[31:00] I: A customer's database writes 10x WAL for a day.
[31:15] C: 2.5 GB x 10 = 25 GB that day; one worker does that in under a minute. The risk is not
        throughput, it's cost and retention, so alert on WAL growth per database and tell the
        customer. If WAL upload falls behind, the agent buffers on the host disk, and we page
        before that disk fills.
[36:00] I: Operations?
[36:10] C: Alerts: "no WAL uploaded for 5 minutes" per database, failed restore tests, weekly
        full missing. Rollout of a new agent: 1% of databases, then 10%, with the restore test as
        the gate. Monthly capacity review against measured WAL rates.
[40:00] I: Why weekly fulls and not daily?
[40:10] C: Daily fulls would move 1 PB a day, about 93 Gbps, five times the traffic, for a faster
        restore (less WAL to replay). Weekly fulls with continuous WAL keep traffic near 18 Gbps;
        the cost is replaying up to 7 days of WAL. For the 2 TB case I'd take daily fulls for just
        the biggest databases.
[44:00] I: Good. Let's stop there.
```

| Dimension | Score | Evidence |
|---|---|---|
| requirements + SLOs | 4 | sizes, change rate, PITR 30 days, restore SLO, hardware facts asked (02:00-03:40) |
| estimation | 4 | 1 PB, 50 TB/day WAL, 193 TB/day, 2.2 GB/s, 18 Gbps, 3.3 PB (04:00-10:30) |
| design | 4 | WAL streaming, spread fulls, queue, checksums, catalogue (16:00) |
| provisioning | 4 | 5 workers -> 3 per zone -> 5 per zone, 15; restore throughput for 2 TB (08:00, 12:45) |
| reliability | 4 | restore tests, zone loss with numbers, host-disk buffer (22:00-31:15) |
| operations | 4 | per-database alerts, restore-test gate on rollout, capacity review (36:10) |
| trade-offs | 4 | weekly vs daily fulls with traffic numbers; two options for the 2 TB SLO (12:45, 40:10) |

Overall 28 / 7 = 4.0 -> score 100 -> pass. Note what earned it: the numbers
found a broken SLO (12:45), and Anu proposed options instead of hiding it.

### 8. How to prepare

The System design track teaches the content; this round needs all of it.
Do not re-learn the designs here; go to them:
- [What a system design round tests, and a 45-minute plan](/lessons/sd-rounds-framework)
- [Back-of-envelope estimation](/lessons/sd-estimation) and
  [Latency numbers every engineer should know](/lessons/sd-latency-numbers)
- [Scaling up and scaling out](/lessons/sd-scaling),
  [Load balancing](/lessons/sd-load-balancing),
  [Queues and async processing](/lessons/sd-queues-async)
- [Databases at scale: replication and sharding](/lessons/sd-databases-at-scale),
  [Consistency, CAP and quorums](/lessons/sd-consistency-cap),
  [Object storage, uploads and CDNs](/lessons/sd-storage-cdn)
- [Observability: metrics, logs and traces](/lessons/sd-observability) and
  [Reliability: SLOs, timeouts, retries and circuit breakers](/lessons/sd-reliability)
- Worked product designs: [Design a URL shortener](/lessons/sd-design-url-shortener),
  [Design a distributed rate limiter](/lessons/sd-design-rate-limiter),
  [Design a chat app (WhatsApp-like)](/lessons/sd-design-chat),
  [Design a notification system](/lessons/sd-design-notifications),
  [Design a news feed](/lessons/sd-design-news-feed)
- [The mock design round (timed, scored)](/lessons/sd-mock-round)
- Infra facts: [Regions, Availability Zones and edge locations](/lessons/cloud-regions-azs),
  [Backups, point-in-time recovery and replication](/lessons/dbms-backup-replication)

Practice routine:
1. Learn the provisioning sentence by heart: "peak divided by per-machine
   capacity, one zone down, plus two per zone". Use it in every infra prompt.
2. Do one NALSD prompt a week on paper with a 60-minute timer and a numbers
   column; check every unit at the end.
3. For every design you practise, write the three failure follow-ups (zone
   loss, slow dependency, 10x spike) and answer them with numbers.
4. Run `/mock-interview nalsd no-ai` with style `google-sre`; use
   `/mock-interview nalsd ai-pair` for the design-review variant.

## Do it
Open the lab: a 60-minute NALSD round for Kaveri Cloud's log ingestion from
50,000 servers. Write the estimates (lines per second, Gbps, TB per day, 30
days on disk), provision ingest servers and storage nodes per zone with the
capacity rule, plan the hour, write the design with its six headings, and
answer the three failure follow-ups with numbers.

## Check yourself
Take the quiz: the time plan, bits and bytes, the zone-loss provisioning
sentence, and what earns a 4 on estimation.

## Interview angle
In a NALSD round the interviewer is waiting for one moment: when your
numbers decide something. "Storage is 1.5 PB, so that is the cost", "one zone
down still leaves 3.4 GB/s for a 3 GB/s peak", "the restore SLO fails for the
2 TB database". Get there by minute 25 and keep 15 minutes for failures.
