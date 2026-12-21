### Q: You get the prompt "Design Pastebin." Walk me through how you will use the next 45 minutes.
**Mode:** no-ai

I say the plan out loud first, so the interviewer can redirect me early:
1. **Clarify, about 5 minutes.** Scale (new pastes per day), read/write ratio, size limits, expiry, private or public, latency and availability targets, and what is out of scope. I write three headings on the board: Functional, Non-functional, Out of scope.
2. **Estimate, about 4 minutes.** With 1 M pastes a day: 1,000,000 / 86,400 = about 11.6 writes/s; 10 reads per write = about 116 reads/s, peak maybe 5x = about 580/s; 10 KB each = 10 GB a day = 3.65 TB a year for one copy.
3. **API, about 3 minutes.** `POST /pastes` returns 201 with an id; `GET /pastes/{id}` returns 200, 404 or 410.
4. **Data model, about 3 minutes.** A small metadata row per paste in Postgres, the text itself in object storage.
5. **High-level diagram, about 6 minutes.** Client, load balancer, stateless API servers, Redis for hot pastes, Postgres, object storage. One write path, one read path.
6. **Deep dive, about 13 minutes.** The part the interviewer picks, or I pick id generation: 7 base62 characters give 62^7 = 3.5 trillion ids; random ids with a clash check versus a counter; I choose random because counters are guessable.
7. **Failures, about 7 minutes.** Each box: what if it dies, what the user sees, how we recover.
8. **Wrap-up, about 4 minutes.** Summary, main trade-off, what I would add next.
Around minute 20 I check in: "I would like to go deep on ids and the read path, is that the right focus?"

**Follow-ups:**
- What if the interviewer refuses to give numbers? (Pick reasonable ones out loud, write them down as assumptions, and keep going.)
- What if you run out of time? (Skip polishing the API and data model; never skip the deep dive and failures, they carry the most score.)
- For a 60-minute round, where do the extra 15 minutes go? (Mostly the deep dive and failure handling, a little more estimation.)

### Q: What is the difference between a product design round and a NALSD round?
**Mode:** no-ai

A product design round asks for a user-facing service (URL shortener, chat, feed). It focuses on the API, the data model, the read and write paths and caching, with rough numbers. A NALSD round (non-abstract large system design, which Google gives to every SRE candidate) is about infrastructure with real resources: "serve 10 TB of logs a day from 3 regions". There you must say how many servers, disks and how much network you need, show the arithmetic, and check it fits real hardware. Example: peak 25,000 requests/s, each server handles 2,000/s at 60% CPU, so 12.5, round up to 13, plus 2 spare = 15 per region. NALSD also scores failure domains (a whole zone going down), capacity headroom and how you roll out changes safely.

**Follow-ups:**
- Why add 2 spare servers, not 1? (One can be down for a deploy or maintenance while another one fails; N+2 keeps you at capacity through both.)
- Where do per-server numbers come from? (A load test on the real service; in the round, state it as an assumption.)

### Q: What do you think the interviewer writes on the scorecard after a design round?
**Mode:** no-ai

Six signals, whatever the company calls them:
1. Requirements: did I ask about scale, ratio, consistency and scope before designing?
2. Numbers: did I estimate QPS and storage, and use them to decide (cache or not, shard or not)?
3. Trade-offs: did I compare options and name the cost of my choice?
4. Depth: did I go to the bottom of at least one part (keys, indexes, algorithm, edge cases)?
5. Failures: did I say what happens when the database, cache, an app server or a zone dies?
6. Communication: did I drive, think aloud, check in, manage time, and use hints?
A design that names many technologies but has no numbers or failure handling scores low.

**Follow-ups:**
- What changes for an SDE-2? (Expected to drive alone, go deeper, defend choices under pushback, and cover several failure modes.)
- What is the most common way to lose the round? (Starting to draw without requirements, then running out of time before any depth.)

### Q: An AI assistant drafted this Pastebin design in an AI-pair round. Review it.
**Mode:** ai-pair

The draft:
```
Requirements: users create and read pastes.
Estimates: 1M pastes/day x 10 KB = 10 TB/day. Reads: 1M/day = 1,000/s.
Storage: put everything in one Postgres table, text in a TEXT column.
Ids: auto-increment integer, exposed in the URL.
Scaling: add Kafka, Kubernetes and a Redis cluster.
Failures: Postgres is highly available, so nothing to worry about.
```

Flaws I would name, with fixes:
1. **No non-functional requirements or scope.** It never says read ratio, size limit, latency or availability targets. Fix: ask and write them (10 reads per write, 1 MB max, p99 < 200 ms, 99.9%).
2. **Storage is wrong by 1,000x.** 1,000,000 x 10 KB = 10,000,000 KB = 10 GB a day, not 10 TB. Fix: 10 GB/day, 3.65 TB/year one copy.
3. **Read rate is wrong twice.** It used writes, not reads (10 reads per write means 10 M reads a day), and 1 M/day is about 11.6/s, not 1,000/s. Fix: 10,000,000 / 86,400 = about 116 reads/s.
4. **Text in the database forever.** At 3.65 TB a year this makes the database large and backups slow. Fix: metadata in Postgres, text in object storage.
5. **Auto-increment ids in URLs.** Anyone can read every paste by counting up, and it leaks how many pastes exist. Fix: random 7-character base62 ids with a clash check.
6. **Technology with no number behind it.** 116 reads/s does not need Kafka or a Redis cluster. Fix: one Redis node for hot pastes only if latency needs it.
7. **"Highly available, nothing to worry about."** Fix: describe primary failure, replica promotion, the seconds of failed writes, and what the cache does meanwhile.

How I verify: I redo every number on the board (division by 86,400, KB to GB to TB), check each component against a number from the estimates, and walk each box through "what if it dies".

**Follow-ups:**
- Which flaw matters most? (The 1,000x storage error, because it drives cost and the storage choice.)
- How would you prompt the AI better next time? (Give it the numbers and scope first, ask it to show arithmetic, and ask for failure modes per component.)

### Q: You are 25 minutes into the round and have not started a deep dive. What do you do?
**Mode:** no-ai

Say it out loud and re-plan: "We are at 25 minutes. I will stop adding boxes and go deep on the read path, then spend the last minutes on failures." I pick the part with the most risk (for Pastebin, id generation or the hot-paste read path), compare two options with numbers, and keep 6-8 minutes for failures and a short wrap-up. Interviewers reward noticing the clock; they penalise running out of time with no depth.

**Follow-ups:**
- What if the interviewer keeps asking about small details? (Answer briefly, then ask: "Shall I go deeper here or move to failures?" Let them choose.)
- How do you avoid this next time? (A written time plan: clarify 5, estimate 4, API 3, data model 3, diagram 6, deep dive 13, failures 7, wrap-up 4.)
