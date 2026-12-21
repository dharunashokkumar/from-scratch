---
id: ir-project-deep-dive
title: The project deep-dive - defend your own work, one probe at a time
track: interview-rounds
level: 1
minutes: 50
prerequisites: [ir-screening-rapid-fire]
skills: [round-project-one-liner, round-project-architecture, round-project-decisions, round-project-numbers, round-project-ownership]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Tell me about a project you built" is the question you will hear most
often in your life as a candidate. On campus it is how most technical
interviews start. At product companies it can be a whole round: you explain
something you built, and the interviewer keeps asking "why?" and "what if?"
until you reach the edge of what you know. It is the only round where you
choose the topic, and that is exactly why it is unforgiving: nobody else
knows your project, so every gap is yours.

In 2026 there is one more reason. AI tools can write a working project in an
afternoon, so a project on your CV proves little by itself. What proves
something is you, defending it: why it is built this way, what broke, what
the numbers are, and which parts you wrote. This lesson teaches a seven-part
template you can fill for any project, and how to survive the escalating
probes, from "what is it?" to "what would you change?".

## Picture
![diagram](diagram.d2)

Read it top to bottom: the interviewer climbs a ladder of probes, each one
deeper than the last. On the right is the template that answers each rung.
Most weak candidates are fine on rung 1 and fall off at rung 3 or 4. The
table at the bottom is the scorecard.

## 💡 Understand it simply

🏠 **Real-life picture.** The project deep-dive is a **house inspection**.
You built a house (your project) and now an engineer walks through it with
you. At the gate he asks "what is this house for, who lives here?" (the
one-liner). Then "show me the rooms and how water and power flow between
them" (architecture). Then "who built this wall, you or the contractor?"
(your part). Then "why a tin roof and not concrete?" (a decision). Then
"how many litres does the tank hold, how many people use it?" (numbers).
Then he turns off the main water valve: "now what still works?" (failure).
At the end: "if you built it again, what would you do differently?". If you
built the house yourself, every question is easy. If you bought it
furnished and painted your name on the gate, you are fine at the gate and
lost by the second room.

- deep-dive = the inspection (30-45 minutes, one project, many "why?")
- one-liner = "what is this house for, who lives here?" in one sentence
- architecture = the rooms and the pipes between them (components and data flow)
- my part = which walls you built yourself, which the contractor (a teammate, a tutorial, an AI) built
- decision = one choice you made, the options you rejected, and why
- numbers = tank size and family size: users, requests a day, latency, cost, uptime
- failure = the engineer closing the main valve: what breaks, what still works
- probe = the next, deeper question on the answer you just gave
- ownership = being able to say truthfully who built each part

The rungs of the ladder, and what falling off each one sounds like:

```
probe rung                   strong answer sounds like                         falling off sounds like
---------------------------  ------------------------------------------------  ---------------------------------------
1 what / why / who           "Logos of listed Indian companies, for small       "It's a logo API, very fast"
                             apps that show a logo beside a stock name"
2 architecture               "client -> edge cache -> tunnel -> Go service ->   "frontend, backend, database"
                             Postgres lookup -> PNG on disk"
3 my part                    "I wrote the service and scraper; an AI drafted    "we did everything together"
                             the resize endpoint, I fixed its cache key"
4 one decision               "Postgres over a JSON file or SQLite; honestly     "the tutorial used it"
                             SQLite was simpler, Postgres was a learning pick"
5 numbers                    "3,000 requests a day, origin p95 38 ms"          "a lot of users", "it's fast"
6 failure                    "home internet down: the edge still serves         "I never thought about that"
                             cached logos, uncached ones fail"
7 scale 10x / redo           "30,000 a day is one request every 3 s; I'd add    "I'd use Kubernetes and microservices"
                             backups and a second origin first"
```

🎬 **What happens in the round, step by step.** Anu defends her final-year
project, a shopping website, with Priya (hiring manager) at Kaveri Cloud.
No-AI, 30 minutes planned. The right column is what Priya writes, and how
far up the ladder Anu got.

```
[mm:ss] what was said                                       state after it (Priya's notes | ladder rung | time left)
---------------------------------------------------------   -----------------------------------------------------------
[00:00] I: Tell me about the project on your CV.             notes: empty | rung 0 | 30:00
[00:05] C: It's a full e-commerce website, with cart,       notes: "what is it for? unclear; a feature list"
        payment, admin panel, everything. We used MERN          | rung 1 shaky | 28:35
        stack. It is fully scalable. (90 seconds of
        feature list)
[01:40] I: Who uses it?                                      notes: probing who | rung 1 | 28:20
[01:45] C: Anyone can use it. We deployed it for the         notes: "no users; a class demo" | rung 1 done
        project review.                                        | 28:00
[02:10] I: Draw how a request to add an item to the cart     notes: asked for architecture | rung 2 | 27:50
        flows through it.
[02:20] C: Frontend calls the backend, backend calls the     notes: "3 boxes, no data flow, no state" | rung 2 weak
        database.                                              | 27:30
[03:00] I: Where is the cart stored between requests?        notes: probe on state | rung 2 | 27:00
[03:10] C: In the database... or local storage. I'd          notes: "does not know where state lives" | rung 2 fails
        have to check the code.                                | 26:40
[03:40] I: Which parts did you write yourself?               notes: ownership probe | rung 3 | 26:20
[03:45] C: We all worked on everything together.             notes: "'we' only, no 'I'" | rung 3 weak | 26:10
[04:10] I: Okay, which file would I find your code in?       notes: second ownership probe | rung 3 | 25:50
[04:20] C: Mostly... ChatGPT generated the backend and I     notes: "AI wrote backend; she joined it; cannot say
        fixed errors and connected it.                         which parts she understands" | rung 3 | 25:30
[04:40] I: Fair. Why MongoDB for orders and payments?        notes: decision probe | rung 4 | 25:20
[04:50] C: The tutorial used it, and it is faster than SQL.  notes: "no alternatives weighed; 'faster' unsupported"
                                                               | rung 4 fails | 25:00
[05:30] I: How many orders has it handled?                   notes: numbers probe | rung 5 | 24:30
[05:35] C: Maybe 50 test orders. It can handle millions      notes: "50 test orders; 'millions' unsupported claim"
        because it's scalable.                                 | rung 5 weak | 24:10
[06:20] I: What happens if the payment call times out after  notes: failure probe | rung 6 | 23:40
        the order is saved?
[06:30] C: (long pause) I'm not sure, I didn't think about    notes: "honest, but no idea of failure modes"
        that.                                                  | rung 6 fails | 23:10
[07:00] I: Thanks, let's move to some questions for you.     ROUND ENDS EARLY | 23:00 unused

Priya's sheet:
  problem + why        feature list, no real users (00:05, 01:45)            -> 1
  architecture         three boxes, cannot place cart state (02:20, 03:10)   -> 1
  decisions            "the tutorial used it" (04:50)                         -> 1
  depth on probes      lost at the first state probe (03:10)                  -> 1
  ownership + honesty  "we" only, then admits ChatGPT wrote the backend; honest -> 2
                       at the end, but cannot separate her work (03:45, 04:20)
  results              50 test orders, "millions" unsupported (05:35)        -> 1
  overall              (1 + 1 + 1 + 1 + 2 + 1) / 6 = 1.2 -> score 7 -> not yet
```

Anu wrote real code in that project, and she was honest when pushed. She
failed because she had never prepared the seven parts. What if Anu had
opened with "A small shop site for my college's T-shirt club; 50 orders in
its first week; I wrote the cart and checkout, an AI drafted the product
listing pages" and had known where the cart lives? She would have climbed
to rung 5 or 6, and the same project would have scored around 3.

## Learn

### 1. Where you meet this round

You meet the project deep-dive in three forms.

1. **As a part of almost every technical interview.** On campus, the
   interviewer very often starts from the projects on your CV and keeps
   asking until they find the edge. This is usually 10-15 minutes inside a
   longer round, and it often decides how the rest of the round goes.
2. **As a round of its own at some product companies.** Google's
   "Googleyness" round was reported to add a technical design talk on your
   past work (Entrepreneur citing Business Insider, 2026-05-08). PostHog
   starts with a one-hour technical talk on architecture and past work
   before its paid build day (PostHog handbook, read 2026-12). In Flipkart's
   SDE-2 loop, one candidate reports a review of their own machine-coding
   code with a live extension (LeetCode Discuss, January 2026, a single
   report).
3. **Before any human, from software.** Large Indian IT firms use AI to
   screen CVs and score applied projects and public coding activity: Wipro
   piloted AI first-level interviews from April 2025, Infosys uses AI
   shortlisting and chatbot interviews, HCLTech screens CVs with AI (FACE
   Prep, 2026-08-12, citing the Economic Times from June 2025; second-hand,
   and the publisher sells prep). AI video interviewers such as Grapevine's
   Round1 also ask you to explain your work (Mint, 2025-05-05).

The trend behind all three: companies added "defend your take-home live"
follow-ups and more probing questions because AI made a finished project
cheap (this site's research, 2026). And on campus, 21% of organisations are
fully skills-first while 51% still use CGPA (Unstop, State of Campus Hiring
2026): a project you can defend is how you show skill beyond marks.

### 2. What it tests and how it is scored

The learner kit scores the `defend-project` round on six dimensions, each
1 to 4:

| Dimension | 1 looks like | 4 looks like |
|---|---|---|
| problem + why | unclear what it does | one-sentence problem, who uses it, why it matters |
| architecture | cannot draw it | draws it, data flow, each part's job |
| decisions | "the tutorial did it" | names alternatives considered and why rejected |
| depth on probes | collapses at 2nd follow-up | handles failure modes, scaling, security probes |
| ownership + honesty | cannot separate own work from AI/teammates | clear what they built, what AI wrote, limits admitted |
| results | none | numbers: users, latency, cost, uptime |

Scale: 1 not shown or wrong, 2 partial or prompted, 3 solid (hire bar),
4 strong. Overall is the mean of the six; "pass" needs overall >= 3.0 and no
dimension at 1; "borderline" needs >= 2.5. Every score must cite a quote or
a timestamp.

What decides most of these rounds, in practice:
- **Results at 1 is common and avoidable.** "It's fast" and "lots of users"
  score 1. One real number (even "3 friends use it daily") scores higher
  than an impressive guess.
- **Ownership is a gate.** If you cannot say which parts you wrote, every
  other answer is doubted. Saying "the AI drafted this, I rewrote it after
  a bug" is not a weakness; it is a 4 on ownership if you can explain the
  rewrite.
- **A small project defended well beats a big one defended badly.** The
  interviewer scores your understanding, not the feature list.

### 3. How the round runs, minute by minute

The kit's pack for this round is 8-10 probing questions that climb a
ladder: what/why -> architecture -> one decision -> failure modes ->
scale 10x -> what you would redo. A 35-minute version:

```
00:00-02:00   "Tell me about it": your one-liner plus 3-4 sentences (problem, users, your role)
02:00-08:00   architecture: draw it (whiteboard, paper, or shared doc), follow one request end to end
08:00-12:00   your part: which files/parts are yours, what a teammate / tutorial / AI did
12:00-17:00   one decision: what you chose, what you rejected, why
17:00-21:00   numbers: users, requests, latency, size, cost, uptime; how you measured them
21:00-27:00   failure: "X goes down, what happens?", "what was your worst bug?"
27:00-32:00   scale 10x and security: what breaks first, what would you add
32:00-35:00   what would you change if you started again; your questions
```

Prepare your answer to each rung as the seven-part template, in this
order: **One-liner, Architecture, My part, A decision, Numbers, Failure,
What I would change.** You will fill it for a sample project in the lab,
then for your own.

### 4. In No-AI mode

This round is always No-AI. In practice:
- Know your project without the repo open. You may be asked to share your
  GitHub; ask first ("would it help if I share the repo?") and then walk
  through it, but your answers must not depend on reading it.
- Draw the architecture yourself, live. Practise drawing it in under two
  minutes: boxes, arrows, and what travels on each arrow.
- Numbers come from your memory, with how you got them: "about 3,000
  requests a day, from a week of access logs, health checks removed".
- When you reach the edge, say so: "I didn't measure that; I'd expect X
  because Y, and I'd check it with Z." That is honesty on a probe, and it
  keeps "depth on probes" at 2-3 instead of 1.

### 5. Why this round is always No-AI

The learner kit refuses to run `defend-project` in AI-pair mode, and real
interviewers would too. The round exists to measure what is in **your**
head about **your** work; an assistant answering "why did you pick
Postgres?" tells them nothing about you.

AI still matters, in two ways:
- **Before the round**, an AI screener may already have read your repo,
  your README and your commit history. A README that says what the project
  does, how it is built, and which parts an AI wrote is your first answer.
- **Inside the round**, "how much did AI write?" is now a standard probe.
  The strong answer is specific: which parts, what you checked, what you
  changed, and what it got wrong. Using AI to build the project is fine;
  being unable to explain what it built is not.

### 6. Common failure patterns

1. **The feature list.** Looks like: 90 seconds of "cart, login, payment,
   admin panel". Costs: problem + why stays at 1; nobody knows what it is
   for. Fix: one sentence: what it does, for whom, and why that matters.
2. **The three-box architecture.** Looks like: "frontend, backend,
   database". Costs: architecture 1-2. Fix: follow one real request end to
   end, naming every hop and where the state lives.
3. **The "we" fog.** Looks like: "we built everything together". Costs:
   ownership 1-2, and the interviewer cannot credit you for anything. Fix:
   "I wrote X and Y; Anu wrote Z; an AI drafted W and I changed V".
4. **"The tutorial did it."** Looks like: no reason behind a choice. Costs:
   decisions 1. Fix: for one decision, know two alternatives and why you
   rejected each. One decision done well is enough.
5. **Adjectives instead of numbers.** Looks like: "fast", "scalable", "lots
   of users". Costs: results 1, and "scalable" invites a probe you cannot
   answer. Fix: three real numbers and how you measured them.
6. **Never thought about failure.** Looks like: a long pause at "what if
   the database goes down?". Costs: depth on probes 1. Fix: for each
   component in your diagram, know what happens when it disappears.
7. **Over-claiming.** Looks like: "it can handle millions". Costs: one
   unsupported claim makes every number doubtful. Fix: say what you
   measured and what you would expect, separately.
8. **Defending a bad decision to the death.** Looks like: arguing that
   storing passwords in plain text was fine. Costs: depth and honesty.
   Fix: "That was a mistake; here's what I'd do now and why."

### 7. A full worked round

Ravi defends the logo API from his homelab with Kumar (SRE), Kaveri Cloud,
No-AI, 35 minutes planned.

```
[00:00] I: Tell me about the project you're proudest of.
[00:05] C: A free public API that serves logos of listed Indian companies, so students and
        small fintech apps can show a company's logo next to its name. It runs on my
        Proxmox home server and serves about 3,000 requests a day.
[00:30] I: Who uses it?
[00:33] C: Two stock-tracking side projects I know of and some anonymous clients; I see
        them only as user agents in the logs.
[00:55] I: Draw one request for me.
[01:00] C: (draws) Client -> Cloudflare edge, which caches responses -> Cloudflare Tunnel
        into my home network, so I open no ports -> a Go service in a Docker container
        inside an LXC -> it looks up the company code in a small Postgres table -> reads the
        PNG from disk -> returns it with a cache header of one day. About 1,240 logos, 180 MB.
[02:40] I: Why does Cloudflare cache it?
[02:45] C: Logos almost never change, so the edge answers most requests and my home
        upload line and server stay quiet.
[03:10] I: Which parts did you write?
[03:15] C: I wrote the Go service, the Postgres schema and the scraper that collects logos.
        I set up the tunnel and the containers. An AI assistant drafted the image-resize
        endpoint; I rewrote its cache key, because it ignored the size parameter and served a
        64-pixel logo to someone who asked for 256.
[04:10] I: How did you find that bug?
[04:13] C: A user opened a GitHub issue with a screenshot. I reproduced it with curl,
        wrote a test with two sizes, and the fix was adding size to the key.
[05:00] I: Why Postgres for a lookup table this small? A JSON file would do.
[05:05] C: I considered a JSON file and SQLite. JSON means a redeploy for every new
        company; SQLite was fine, but I already run Postgres for other things and wanted
        to learn backups on it. Honestly, SQLite would have been simpler; Postgres was a
        learning choice.
[06:10] I: Numbers. Latency?
[06:12] C: p95 at the origin is about 38 ms, from the Go service's own histogram over a
        week. At the edge it is lower for cached logos, but I haven't measured from users.
[06:50] I: Why p95 and not the average?
[06:53] C: The average hides the slow tail. A few slow requests are the ones users feel.
[07:30] I: Uptime?
[07:33] C: In March it went down twice, for hours, because the Go process hung after a
        disk-full error. I wrote a Python health check that restarts the service and alerts
        my phone; since then downtime per incident is under five minutes.
[08:40] I: What happens if your home internet goes down for a day?
[08:45] C: Cloudflare keeps serving cached logos until their cache time runs out, so
        popular ones keep working; any logo not in the edge cache fails. I can't fix that
        with one home server: a second origin in a cheap cloud VM would.
[10:00] I: Traffic goes 10x. What breaks first?
[10:05] C: Probably nothing at the origin: 30,000 a day is about one request every three
        seconds on average, and the edge absorbs most of it. The first real limit is my
        home upload line if cache misses grow, and the single server.
[11:20] I: Security?
[11:22] C: It's read-only, no auth needed. I rate-limit per IP at Cloudflare. The scraper
        runs separately with no inbound access.
[12:10] I: What would you change?
[12:12] C: Backups and a second origin before any new feature: today one disk failure
        loses the logo set, and I'd need a day to rebuild it from the scraper.
[13:00] I: Good. Let's move on.
```

| Dimension | Score | Evidence |
|---|---|---|
| problem + why | 4 | one sentence with users and purpose (00:05, 00:33) |
| architecture | 4 | full request path with each part's job and what is cached where (01:00, 02:45) |
| decisions | 4 | JSON and SQLite considered, rejected with reasons; admits SQLite was simpler (05:05) |
| depth on probes | 4 | internet down: edge cache behaviour and its limit (08:45); 10x worked out with a number (10:05) |
| ownership + honesty | 4 | what he wrote, what the AI drafted, the bug he fixed in it (03:15); "haven't measured from users" (06:12) |
| results | 3 | 3,000 a day, p95 38 ms with source, downtime under five minutes; no user-side latency (06:12, 07:33) |

Overall (4 + 4 + 4 + 4 + 4 + 3) / 6 = 3.8 -> score 93 -> pass. Notice what
did not hurt him: admitting a learning choice (05:05) and an unmeasured
number (06:12). Both were honest edges, said before the interviewer found
them.

### 8. How to prepare

The probes on a backend or SRE project draw on these lessons:
- Architecture and numbers: [Back-of-envelope estimation](/lessons/sd-estimation),
  [Latency numbers every engineer should know](/lessons/sd-latency-numbers),
  [Caching](/lessons/sd-caching), [Design a URL shortener](/lessons/sd-design-url-shortener)
- Failure and operations: [Reliability: SLOs, timeouts, retries and circuit breakers](/lessons/sd-reliability),
  [Observability: metrics, logs and traces](/lessons/sd-observability),
  [Health checks, depends_on and liveness vs readiness](/lessons/docker-healthchecks),
  [systemd services](/lessons/linux-systemd)
- Data: [Indexes - finding rows without reading the whole table](/lessons/dbms-indexes),
  [Backups, point-in-time recovery and replication](/lessons/dbms-backup-replication)
- The request path: [Load balancers and reverse proxies](/lessons/net-load-balancers),
  [CDNs and HTTP caching](/lessons/net-cdn)

A routine that works:
1. Fill the seven-part template for your best project (lab step 5). Keep it
   to one page.
2. Draw the architecture from memory, timed, until it takes under two
   minutes.
3. For every box in the drawing, write one line: "if this disappears, then
   ...".
4. Collect three real numbers. If you have none, measure them this week:
   count log lines, time requests, check the disk.
5. Run `/mock-interview defend-project no-ai` in your learner workspace. The
   interviewer asks which project, reads its README if it is in your
   workspace, and climbs the ladder. Defend-project is always No-AI.

## Do it
Open the lab: defend Ravi's URL shortener. Read its README, logs and
latency sample, take the interviewer's probes one at a time with `reveal`,
compute the real numbers (redirects a day, 404 share, p95, what survives a
database outage, peak at 10x), write the seven-part answer, then fill the
same template for your own project.

## Check yourself
Take the quiz: the seven parts and their order, the six dimensions, p95 by
nearest rank, and what a strong ownership answer sounds like.

## Interview angle
The deep-dive rewards preparation more than talent. A one-line purpose, a
drawing you can make in two minutes, a clear "I wrote this, the AI wrote
that", one decision with real alternatives, three measured numbers, and an
answer for "what if this part dies?" put you above most candidates, whatever
the size of the project. The honest edges ("I haven't measured that") cost
nothing; the unsupported claims cost everything.
