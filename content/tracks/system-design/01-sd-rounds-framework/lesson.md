---
id: sd-rounds-framework
title: What a system design round tests, and a 45-minute plan
track: system-design
level: 0
minutes: 45
prerequisites: [net-url-journey, dbms-indexes]
skills: [design-round-structure, requirements-gathering, design-time-budget, nalsd, design-communication]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A system design round gives you one vague sentence ("Design Pastebin", "Design
the backend for a food delivery app") and 45 to 60 minutes. There is no single
right answer, so the interviewer does not check an answer. They watch **how you
work**: do you ask what is needed, do you use real numbers, do you pick between
options and say why, do you go deep on one part, and do you think about what
breaks. Most people who fail this round knew enough. They failed because they
started drawing boxes in minute one, spent 30 minutes on a part nobody asked
about, and ran out of time before the interesting part. This lesson gives you
the map of the round and a repeatable 8-phase plan with a time budget. Every
later lesson in this track plugs into one of these phases.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Anu wants a house built and goes to an architect. She
says only: "I want a house." A bad architect starts drawing a 5-bedroom villa
with a pool at once. A good architect first **asks questions**: how many people
live there, how much money, does grandmother need a ground-floor room, is it
Chennai rain or Delhi cold. Then the architect **measures the plot** and counts
rooms and water tanks. Then draws **where the doors are**, **where things are
stored**, and a **floor plan**. Then the architect **zooms into one hard part**,
say the plumbing for the top-floor bathroom, and explains it in detail. Then:
"What if the power goes? What if it floods?" Finally a **walk-through**: "Here
is your house, here is what I would do next." The meeting with Anu is only 45
minutes long, so the architect watches the clock the whole time.

- Anu, the client = the interviewer (knows the hidden needs, answers questions, judges you)
- "I want a house" = the prompt ("Design Pastebin"), always vague on purpose
- questions about family, budget, weather = **clarifying requirements** (functional and non-functional)
- measuring the plot, counting rooms and tanks = **estimation** (users, requests per second, storage)
- the doors of the house = the **API** (how the outside world gets in: `POST /pastes`, `GET /pastes/{id}`)
- cupboards and the storeroom = the **data model** (what is stored, where, with which keys)
- the floor plan = the **high-level diagram** (client, load balancer, app servers, database, cache)
- the top-floor plumbing in detail = the **deep dive** (one part explained to the bottom)
- power cut, flood, burst pipe = **bottlenecks and failures** (what breaks first and what you do)
- the final walk-through = the **wrap-up** (summary, trade-offs, next steps)
- the 45-minute meeting = the **time budget** (each phase gets its minutes, the deep dive gets the most)

Kinds of design rounds you can meet:

```
round                 what you design                          numbers needed                where you meet it
--------------------  ---------------------------------------  ----------------------------  ------------------------------------
product design        a user-facing service: Pastebin, chat,   rough: QPS, storage, cache    most backend SDE loops
                      URL shortener, news feed                 size
infra / NALSD         a fleet or pipeline with real machines:  real: servers, disks, RAM,    Google SRE (every SRE candidate gets
(non-abstract large   "serve 10 TB of logs a day from 3        network, cost, per region     one), SRE / platform / DevOps loops
system design)        regions"
low-level design /    classes, interfaces, code for one        none (correctness, clean      Indian product companies at SDE-1/2,
machine coding        service in memory                        design)                       e.g. Flipkart (candidate reports)
past-project design   your own homelab or API, defended        your real numbers             "tell me about a system you built"
talk                  under follow-ups

how the round is run  what is allowed                          what is scored on top
--------------------  ---------------------------------------  ---------------------------------------------
no-ai                 you, a whiteboard or a doc, nothing      your own reasoning; in person more often now
                      else (Amazon: no GenAI unless allowed)
ai-pair               an AI assistant may draft parts          clarifying the problem, checking the AI's
                      (Canva, Meta's AI-enabled round)         numbers, catching its flaws, fixing them
```

🎬 **What the system does, step by step.** One 45-minute round, prompt "Design
Pastebin-lite for Anu" (users paste text, get a short link, others open the
link). The right column is what is written on the whiteboard after each phase.

```
minute  phase / event                                  whiteboard after it
------  ---------------------------------------------  ----------------------------------------------------------
0       Interviewer: "Design Pastebin-lite."            (empty)
0-5     1. Clarify. Ask: who uses it? max size?        FUNCTIONAL: create paste -> get link; read by link;
        expiry? private pastes? edits? accounts?       optional expiry (1 day / 30 days / never)
        Interviewer: "No accounts, no edits.           NON-FUNCTIONAL: 1 M new pastes/day, 10 reads per write,
        1 million new pastes a day, 10 KB average,     avg 10 KB, max 1 MB; read p99 < 200 ms; 99.9% available;
        10 reads per write."                           a paste never changes once written
                                                       OUT OF SCOPE: accounts, editing, search, analytics
5-9     2. Estimate                                    writes = 1,000,000 / 86,400 = 11.6/s
                                                       reads  = 10 x 11.6 = 116/s, peak (x5) = ~580/s
                                                       storage = 1 M x 10 KB = 10 GB/day -> 3.65 TB/year
                                                       (x3 copies = ~11 TB/year)
9-12    3. API                                         POST /pastes {text, expires_in} -> 201 {id, url}
                                                       GET /pastes/{id} -> 200 text | 404 not found | 410 expired
12-15   4. Data model                                  pastes(id PK char(7), blob_key, size_bytes, created_at,
                                                       expires_at)  -> Postgres (small rows)
                                                       paste text -> object storage (S3-like), key = id
15-21   5. High-level diagram                          client -> load balancer -> API servers (x3)
                                                       API -> Redis cache (hot pastes) -> Postgres (metadata)
                                                       API -> object storage (text)
21-34   6. Deep dive (interviewer picks: "how do       id = 7 chars base62 = 62^7 = 3.5 trillion ids;
        you make the ids?")                            1 M/day uses 0.37 billion/year -> ~9,600 years to run out
                                                       option A random + retry on clash; option B counter +
                                                       base62 (guessable); pick A, say why; read path: cache
                                                       first, 116 reads/s is easy, hot pastes stay in Redis
34-41   7. Bottlenecks and failures                    DB primary dies -> promote replica (est. ~30 s of failed
                                                       writes, reads still served from cache/replicas);
                                                       Redis dies -> read from DB + object storage, slower;
                                                       one viral paste -> CDN in front of GET
41-45   8. Wrap-up                                     "Simple stateless API, metadata in Postgres, text in
                                                       object storage, cache for hot reads. Next: rate limits
                                                       on POST, an expiry cleanup job, metrics on p99."
45      Time up. Interviewer: "Thanks."                 every phase has something on the board; the deep dive
                                                       got the most minutes (13 of 45)
```

What if you skip phase 1 and start drawing at minute 0? You design accounts,
editing and full-text search that nobody asked for, reach minute 34 with no
numbers and no deep dive, and the interviewer writes "did not gather
requirements, no depth", which is a no-hire even if every box you drew was
correct.

## Learn

### 1. What the round is, and what it is not

A system design round is a conversation about building a software system that
serves many users. You get a short prompt and a whiteboard (in person), a
shared doc or a drawing tool (online). The interviewer plays the customer and
the senior engineer who reviews your plan.

It is **not**:
1. A quiz with one correct design. Two strong candidates can draw different
   systems and both pass.
2. A test of brand names. Saying "Kafka" earns nothing. Saying "a queue, because
   the 2,000 orders a second at dinner peak must not wait for the SMS service"
   earns a lot.
3. A coding round. An API signature or a table definition is about as much
   code as you write.

It **is** a sample of how you would behave in a real design review at work:
vague request in, clear plan out, with numbers and honest trade-offs.

### 2. Two families: product design and infra (NALSD)

| | Product design | Infra / NALSD |
|---|---|---|
| Typical prompt | "Design a URL shortener / chat / news feed" | "Design a log pipeline for 10 TB a day across 3 regions" |
| Focus | APIs, data model, read and write paths, caching | machines, disks, network, capacity, cost, failure domains |
| Numbers | rough: QPS, storage, cache size | real: how many servers, how many disks, how many Gbps |
| Who gets it | most backend SDE candidates | SRE, platform, DevOps, and backend at infra-heavy teams |

**NALSD** means *non-abstract large system design*. Google's SRE team said in a
public talk (SRECon18 Asia, "Interviewing for systems design skills") that
every SRE candidate gets one NALSD interview. "Non-abstract" means you may not
stop at "add more servers". You must say *how many*, show the arithmetic, and
check that the design fits real hardware. A typical NALSD step: "Each server
can handle 2,000 requests a second at 60% CPU. Peak is 25,000 a second. So I
need 13 servers, plus 2 spare so I can lose one during a deploy and still have
one more failure, so 15, per region." The next two lessons (estimation and
latency numbers) are the toolkit for exactly this.

### 3. What the interviewer writes down

Interviewers fill a scorecard after the round. The labels differ between
companies, but the same six signals show up everywhere:

| Signal | Weak (what they write) | Strong (what they write) |
|---|---|---|
| Clarifying requirements | "jumped into the solution" | "asked about scale, read/write ratio, consistency needs before designing" |
| Real numbers | "no estimates" or "numbers off by 1000x" | "estimated QPS and storage, used them to pick the database and cache size" |
| Trade-offs | "listed technologies" | "compared two options, picked one, named what it costs" |
| Depth on one part | "everything shallow" | "explained id generation / the read path down to keys, indexes and failure cases" |
| Failure handling | "assumed nothing breaks" | "said what happens when the DB primary, the cache, or a whole zone dies" |
| Communication | "silent for long stretches", "had to be dragged" | "drove the round, checked in, used the board clearly, managed time" |

"Drew the most boxes" is not on the list.

### 4. What changes with your level

The same prompt is scored differently for a fresher and for an experienced
engineer.

| | Fresher / SDE-1 | SDE-2 and above (and SRE) |
|---|---|---|
| Who drives | interviewer gives more hints, you follow well | you drive from start to end with little help |
| Expected depth | one clean, working design; basic scaling (cache, replicas, load balancer) | deep dive on 1-2 hard parts, several failure modes, cost |
| Numbers | order of magnitude right | right, and used to make decisions (shard or not, how many nodes) |
| Trade-offs | knows that options exist | defends a choice against pushback |
| Often replaced by | a low-level design / machine coding round | (no replacement; sometimes two design rounds) |

For freshers, many Indian product companies ask low-level design (classes and
code) instead of, or before, high-level design. This track covers high-level.

### 5. No-AI rounds and AI-pair rounds

Since 2025 the round comes in two modes (see the interview research notes):

1. **No-AI.** Many companies ban AI tools in live interviews. Amazon's internal
   guidance says GenAI use may disqualify a candidate. Google and others added
   in-person rounds to check fundamentals. In India, some companies run
   offline drives again (Flipkart's January 2026 SDE-2 drive was in person,
   per candidate reports). Here you need the latency table, the
   estimation tricks and the framework **in your head**.
2. **AI-pair.** Some companies allow or expect AI (Canva since June 2025; Meta
   piloted an AI-enabled coding round in October 2025). In a design setting
   this means the AI drafts parts of the design and you are scored on
   **checking** it: Are its numbers right? Did it skip a failure mode? Did it
   pick a tool for no reason? An AI draft for Pastebin might say "storage:
   1 M pastes x 10 KB = 10 TB per day". That is wrong by 1,000x (it is 10 GB a
   day), and an interviewer will watch whether you catch it.

The framework below works in both modes. In AI-pair mode you run the same 8
phases, but phases 2, 5 and 7 become "check and fix what the AI wrote".

### 6. The framework: 8 phases, 45 minutes

| # | Phase | Minutes | Output on the board |
|---|---|---|---|
| 1 | Clarify requirements | 5 | functional list, non-functional numbers, out of scope |
| 2 | Estimate | 4 | QPS (average and peak), storage per year, bandwidth if large |
| 3 | API | 3 | 2-4 endpoints with inputs, outputs, status codes |
| 4 | Data model | 3 | tables or key formats, which store holds what |
| 5 | High-level diagram | 6 | boxes and arrows for the main write path and read path |
| 6 | Deep dive | 13 | one hard part to the bottom: algorithm, keys, indexes, numbers |
| 7 | Bottlenecks and failures | 7 | what breaks first, what happens when each box dies |
| 8 | Wrap-up | 4 | 3-sentence summary, trade-offs, what you would do next |

Total: 5 + 4 + 3 + 3 + 6 + 13 + 7 + 4 = 45. For a 60-minute round, give the
extra 15 minutes mostly to the deep dive and failures.

How to run each phase:

1. **Clarify.** Ask about users and scale ("how many new pastes a day?"),
   the read/write ratio, size limits, latency target, availability target, and
   consistency ("must a reader see a paste the moment it is created?"). Write
   three headings: *Functional*, *Non-functional*, *Out of scope*. If the
   interviewer says "you decide", decide out loud and write it down.
2. **Estimate.** Turn the numbers into requests per second and bytes per year.
   Round hard. Say the arithmetic aloud. Lesson 02 is all about this.
3. **API.** Name each endpoint, its input, its output and the error cases.
   This forces you to be exact about what the system does.
4. **Data model.** What is stored, the primary key, and which store (relational
   database, key-value store, object storage). Pick by access pattern: "read by
   id only" fits a key-value lookup; "list by user, sorted by time" needs an
   index on `(user_id, created_at)`.
5. **High-level diagram.** Draw the path of one write and one read. Start
   simple: client, load balancer, stateless app servers, database. Add a cache
   or a queue only when a number from phase 2 asks for it.
6. **Deep dive.** Often the interviewer picks the part ("tell me more about the
   ids"). If not, pick the hardest part yourself. Give two options, compare
   them in a small table, choose, and go down to keys, sizes and edge cases.
7. **Bottlenecks and failures.** Walk your diagram box by box: "If this dies,
   what happens? How long until we notice? What does the user see?" Also: what
   is the first thing to fall over when traffic grows 10x?
8. **Wrap-up.** Three sentences: what you built, the main trade-off, what you
   would add with more time (rate limiting, metrics, multi-region).

### 7. Worked example: the numbers for Pastebin-lite

Given: 1,000,000 new pastes a day, 10 reads per write, 10 KB average paste.

1. Seconds in a day: 24 x 60 x 60 = 86,400.
2. Writes per second: 1,000,000 / 86,400 = 11.57, say **11.6/s**. Round-number
   version: 10^6 / 10^5 = 10/s. Both are fine to say; the exact one is 16% higher.
3. Reads per second: 10 x 11.6 = **116/s**. At an evening peak of 5x the
   average: about 580/s.
4. New data per day: 1,000,000 x 10 KB = 10,000,000 KB = 10,000 MB = **10 GB/day**.
5. Per year: 10 GB x 365 = 3,650 GB = **3.65 TB/year** (one copy). With 3
   copies for safety: about 11 TB/year.
6. Read bandwidth: 116/s x 10 KB = 1,160 KB/s = 1.16 MB/s, about 9.3 Mbps.
   Tiny.

What the numbers decide: 116 reads a second is easy for one database, so the
cache is for latency and for viral pastes, not for survival. 3.65 TB a year of
text is too much to keep cheaply in database rows forever, which is why the
text goes to object storage and only small metadata rows (well under 1 KB
each) go into Postgres. The numbers drove the design; that is exactly what the
interviewer wants to see.

### 8. The classic mistakes

| Mistake | What it costs you | Do this instead |
|---|---|---|
| Drawing at minute 0 | wrong problem, no requirements signal | 5 minutes of questions, written down |
| No numbers | cannot justify a cache, a shard or a queue | 4 minutes of estimates, rounded |
| "Add Kafka, Redis, Kubernetes" with no reason | looks like buzzwords | add a box only when a number needs it |
| 20 minutes on the API | no time for depth or failures | 3 minutes, 2-4 endpoints |
| Silent thinking | interviewer cannot score what they cannot hear | think aloud, check in every few minutes |
| Ignoring the hint | interviewer was steering you to the deep dive | when they ask "what about X?", go to X |
| Never mentioning failure | looks like you have not run production | walk each box: "if this dies..." |

### 9. How to talk about it in the round

A few sentences that make the structure visible:

1. Start: "Before I design, I want to ask a few questions about scale and what
   is in scope. Then I will do quick estimates, the API, the data model, a
   high-level diagram, and then go deep on the hardest part. Does that work?"
2. After clarifying: "So, in scope: create and read pastes with optional
   expiry. Out of scope: accounts, editing, search. Targets: 1 million writes a
   day, reads p99 under 200 ms, 99.9% available."
3. Choosing: "I have two options for ids: random or a counter. Random is not
   guessable but needs a clash check; a counter never clashes but leaks volume.
   Pastes may be private-ish links, so I pick random."
4. Checking time: "We are at about 20 minutes. I would like to go deep on the
   id generation and the read path, unless you prefer another part."
5. Ending: "To sum up: stateless API, metadata in Postgres, text in object
   storage, Redis for hot pastes. The main trade-off is an extra hop to object
   storage on a cache miss. With more time I would add rate limits on create
   and an expiry cleanup job."

## Do it
Open the lab: you run the first phases of a real round on paper for
"Pastebin-lite for Anu". You write the requirements under three headings, the
estimates from a scenario file (checked against the right numbers), the API,
your own 45-minute time plan (checked: it must add up to 45 and give the deep
dive the biggest share), and a short design note with the deep dive and
failures. Each step has a rubric so you can score yourself like an interviewer.

## Check yourself
Take the quiz: the 8 phases in order, what NALSD means, what an interviewer
scores, how the round changes by level and in AI-pair mode, and the Pastebin
numbers.

## Interview angle
The interviewer is not waiting for a correct diagram. They are filling a
scorecard: requirements, numbers, trade-offs, depth, failures, communication.
Say your plan in the first minute, write the requirements down, put numbers
on the board before boxes, give the deep dive the most time, and walk every box
through "what if it dies". In an AI-pair round, treat the AI's draft as a
junior's first attempt: check its arithmetic and its failure handling out loud.
