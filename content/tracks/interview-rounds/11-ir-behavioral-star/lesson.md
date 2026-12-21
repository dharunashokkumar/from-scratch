---
id: ir-behavioral-star
title: The behavioural round - real stories in STAR, told in under three minutes
track: interview-rounds
level: 1
minutes: 50
prerequisites: [ir-project-deep-dive]
skills: [round-star-structure, round-story-specificity, round-ownership-i-not-we, round-blameless-framing, round-story-bank]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every loop has a round where nobody asks you to code. Instead: "Tell me
about a time you disagreed with a teammate", "Tell me about a failure",
"Tell me about an outage you handled". Many engineers treat this as the easy
round and lose offers in it, because they ramble, say "we" for everything,
answer with what they "would usually do", or quietly blame someone else.

For SRE and DevOps roles this round matters even more. The job is mostly
about what you do when things break and how you talk about it afterwards, so
interviewers listen for ownership ("I rolled it back"), calm, numbers, and a
blameless view of causes. This lesson teaches STAR (Situation, Task,
Action, Result), how to fit a real story into two or three minutes, how to
make "I" visible without sounding arrogant, and how to build a small bank of
stories that covers most questions.

## Picture
![diagram](diagram.d2)

Read it left to right: a question comes in, you pick a story from your
bank, and you tell it in four parts with a rough time budget. The follow-ups
on the right are where weak stories collapse. The table is the scorecard.

## 💡 Understand it simply

🏠 **Real-life picture.** A behavioural answer is a **cricket match
report**, not ball-by-ball commentary. Commentary tells you every ball, the
weather, the crowd, the DJ at the break. A match report says: the match and
the score when you walked in (Situation), how many runs your side needed and
what your job was (Task), the shots **you** played and why (Action), the
final score (Result), and what you practise now because of it (what you
learned). A good match report takes two minutes to read. Nobody remembers
the commentary.

- behavioural round = asking you to describe real past events, to predict how you will act
- story = one real event, with a date, people, and numbers (not "usually")
- STAR = Situation, Task, Action, Result (the order of a match report)
- Situation = where and when, in two or three sentences (the match and the score)
- Task = what YOU had to achieve or own (your job in that match)
- Action = the steps YOU took, with "I" (your shots, the biggest part)
- Result = what changed, with a number (the final score)
- learning = what you do differently now (what you practise in the nets)
- follow-up = the interviewer's "what would you do differently?" or "what did you measure?"
- blameless = explaining causes as systems and decisions, not "it was X's fault"

How long each part should be in a 2-3 minute answer (people speak about
130 words a minute):

```
part                 share     words (of ~300)   what goes in                           classic mistake
-------------------  --------  ----------------  -------------------------------------  ------------------------------
Situation            ~15%      40-50             when, where, what system, how big     5 minutes of background
Task                 ~10%      25-35             your responsibility, the goal          skipping it: "and then..."
Action               ~50%      130-160           3-5 steps, each starting with "I"     "we discussed and we decided"
Result               ~15%      40-50             numbers: time, users, errors, money    "it went well"
What I learned       ~10%      25-35             one concrete change you made since     "I learned teamwork is important"
total                100%      260-390           2 to 3 minutes out loud                10 minutes, or 30 seconds
```

🎬 **What happens in the round, step by step.** Anu, Kaveri Cloud's
behavioural round, with Priya (hiring manager). The question: "Tell me
about a time something you were responsible for failed." The right column
is Priya's notes: which STAR parts she has heard, the count of "I" and "we"
in the actions, and time used.

```
[mm:ss] what was said                                      state after it (Priya's notes | I : we | time used)
--------------------------------------------------------   ---------------------------------------------------------
[00:00] I: Tell me about a time something you were          notes: S? T? A? R? | 0 : 0 | 0:00
        responsible for failed.
[00:10] C: Okay so, our college had this hackathon, it was  notes: S partly (a hackathon) | 0 : 0 | 0:40
        really big, there were teams from other colleges,
        the poster was very nice...
[00:50] C: ...and we had made a registration site, we used   notes: S: registration site | 0 : 3 | 1:30
        Firebase first, then we changed to our own server,
        we were five people...
[01:40] C: ...and on the first day it became slow, and we    notes: problem appears at 1:40; T still missing
        were all very tense, we called each other.             | 0 : 5 | 2:10
[02:15] C: Then we found that the database was not          notes: A: "we found", "we added"; no "I"
        indexed, so we added an index and it was okay.         | 0 : 7 | 2:40
[02:45] C: Actually the main issue was one senior who wrote notes: BLAME a person; not blameless
        the queries without thinking, he never tests.          | 0 : 7 | 3:00
[03:05] C: But overall it was a good learning experience.   notes: R: none, no number | 0 : 7 | 3:15
[03:20] I: What did YOU do, personally?                      notes: follow-up on ownership | 0 : 7 | 3:20
[03:25] C: I was part of the team that fixed it. I helped   notes: A: "helped" only | 2 : 7 | 3:50
        with the index.
[03:55] I: How slow was it, and for how long?                notes: follow-up on impact | 2 : 7 | 3:55
[04:00] C: Very slow. Maybe one hour? I don't remember.     notes: R: no number | 2 : 7 | 4:10
[04:15] I: What would you do differently?                    notes: follow-up on learning | 2 : 7 | 4:15
[04:20] C: Test more, and work as a team.                    notes: learning: generic | 2 : 7 | 4:30
[04:35] I: Thanks. Next question.                            STORY ENDS | 2 : 7 | 4:35

Priya's sheet for this story:
  structure          problem at 1:40, no Task, no Result; 4.5 minutes      -> 1
  specificity        one real event, but no dates, no numbers              -> 2
  ownership          "we" 7 times, "I helped" only when asked (03:25)      -> 1
  blameless framing  "one senior ... he never tests" (02:45)               -> 1
  impact             "very slow, maybe one hour" (04:00)                   -> 1
  learning           "test more, work as a team" (04:20)                   -> 2
  overall            (1 + 2 + 1 + 1 + 1 + 2) / 6 = 1.3 -> score 10 -> not yet
```

Anu really did fix that site. What if she had started with "In March, at
our college hackathon, I owned the registration backend; on day one, pages
took 9 seconds for about two hours" and said "I found the missing index with
EXPLAIN, I added it, page time fell to 300 ms"? The same event would score
3 or more. The story was fine; the telling cost her the round.

## Learn

### 1. Where you meet this round

You meet a behavioural round in almost every loop, under different names:
"HR round", "hiring manager round", "culture fit", "values", "leadership".

- **SRE and infrastructure loops** commonly have a behavioural or incident
  retrospective round of about 45 minutes, scored on ownership, blameless
  multi-factor framing and concrete follow-up with metrics
  (techinterview.org, 2026-07-18; Design Gurus, 2026-11-19, based on
  candidate reports). Even the recruiter screen for SRE checks postmortem
  vocabulary (techinterview.org, 2026-07-18).
- **GitLab's infrastructure hiring** follows the technical interview with
  hiring manager, peer and leadership interviews that are behavioural and
  scenario-based, using STAR (GitLab handbook, read 2026-12).
- **Amazon** bans GenAI during interviews unless explicitly allowed and says
  using it may lead to disqualification (ITPro citing Business Insider,
  2025-03-14). The learner kit's `amazon` style pairs that No-AI rule with
  Leadership Principles behavioural questions.
- **Indian campus drives** usually end with an HR or managerial round that
  asks the same kind of questions: a conflict in your project team, a time
  you failed, why you chose this field.

Why companies care: it is the cheapest way to predict how you will behave at
3 a.m. during an outage, or when a teammate disagrees with you. Past
behaviour, told in detail, is the evidence.

### 2. What it tests and how it is scored

The learner kit scores `behavioral` on six dimensions, each 1 to 4:

| Dimension | 1 looks like | 4 looks like |
|---|---|---|
| structure | rambling | Situation, Task, Action, Result in < 3 min |
| specificity | "we usually..." | one real event, names, dates, numbers |
| ownership | blames others or says "we" only | clear "I did", owns mistakes |
| blameless framing | blames a person | systems view, multi-factor causes |
| impact | none | measurable result |
| learning | none | concrete change they made after |

Scale: 1 not shown or wrong, 2 partial or prompted, 3 solid (hire bar),
4 strong. Overall is the mean; "pass" needs overall >= 3.0 and no dimension
at 1. Each story is scored, then the round's score is the mean over the
stories (the kit's pack is 4 prompts: conflict, failure, ownership,
incident/postmortem, each with two follow-ups).

Things that cap a story in practice:
- A hypothetical answer ("I would usually...") gives specificity 1, because
  there is no event to score.
- Blaming a person by name or role ("the senior never tests") gives
  blameless framing 1, even if the story is otherwise strong.
- "We" with no "I" anywhere gives ownership 1-2: the interviewer cannot
  tell what you did.
- No number in the result gives impact 1-2.

### 3. How the round runs, minute by minute

A 45-minute behavioural round with four prompts:

```
00:00-03:00   small talk, "tell me about yourself" (your 60-second intro)
03:00-12:00   prompt 1 (often conflict): your story ~3 min, two follow-ups ~5 min
12:00-21:00   prompt 2 (failure or mistake)
21:00-30:00   prompt 3 (ownership: something you drove without being asked)
30:00-40:00   prompt 4 (for SRE: an incident or outage, and its postmortem)
40:00-45:00   your questions
```

Inside each story, the time budget from the table above: about 20-30
seconds of Situation and Task together, 90 seconds of Action, 30 seconds of
Result, 15 seconds of what you learned. Then stop and wait. The follow-ups
are where the interviewer checks the story is real: "what exactly did you
type?", "what would you do differently?", "how did you measure that?", "what
did the other person say?".

### 4. In No-AI mode

This round is always No-AI, and it is also nearly always without notes.
That means your stories must be in your head before the day:
- Keep a **story bank**: 6-8 real events, each written once in STAR with its
  numbers. Most questions can be answered by one of them.
- Map each story to the questions it can answer. One outage story can
  answer "a failure", "working under pressure", "a time you took ownership"
  and "a postmortem".
- On a video call, do not read the bank from a second window. Interviewers
  are told to watch for reading and wandering eyes (Amazon's guidance,
  ITPro, 2025-03-14). If you blank, ask for ten seconds: "Let me think of
  the best example."
- Answer the question that was asked. If they ask for a failure, a story
  where everything went well is a dodge.

### 5. Why this round is always No-AI

The learner kit refuses to run `behavioral` in AI-pair mode. Your stories
are evidence about you; an assistant can only produce stories about nobody.

Two uses of AI are fine **before** the round, and one is never fine:
- Fine: asking an assistant to play the interviewer and fire follow-ups at
  your written story ("what did you measure?", "what did the other person
  say?").
- Fine: asking it to point at weak spots in your STAR draft (a missing
  number, too many "we"s), as the lab's checks do.
- Never: letting it invent or "improve" events. A made-up story collapses at
  the second follow-up, because you cannot answer "what exactly did you type
  into the terminal?" about something that never happened, and the round
  becomes an integrity problem.

### 6. Common failure patterns

1. **The hypothetical.** Looks like: "In such situations I usually stay calm
   and communicate." Costs: specificity 1; there is nothing to score. Fix:
   start with a date and a place: "In March, at our hackathon..."
2. **The "we" fog.** Looks like: "we discussed, we decided, we fixed". Costs:
   ownership 1-2. Fix: every Action sentence starts with "I": "I read the
   logs", "I proposed", "I rolled back". Use "we" only for real joint
   decisions, and say what your part in them was.
3. **The happy ending with no number.** Looks like: "it went well and
   everyone was happy". Costs: impact 1-2. Fix: one number: minutes of
   downtime, users affected, errors per day, seconds of page load, before
   and after.
4. **The blame.** Looks like: "the senior pushed bad code". Costs: blameless
   framing 1, and it tells the interviewer how you will talk about them. Fix:
   name the gap in the system ("there was no load test before launch, and
   the app opened one database connection per request"), not the person.
5. **The commentary.** Looks like: five minutes on the poster, the DJ and the
   team. Costs: structure 1, and fewer stories fit in the round. Fix: two
   sentences of Situation, then your Task.
6. **The fake weakness.** Looks like: "my weakness is that I work too
   hard". Costs: specificity and learning, and some trust. Fix: a real,
   small, fixed weakness with what you now do about it.
7. **The invented story.** Looks like: a polished story with no detail
   when probed. Costs: everything, if it is noticed. Fix: only real events;
   a small true story beats a big false one.
8. **One story for everything.** Looks like: the same hackathon for all four
   prompts. Costs: the interviewer learns one thing about you four times.
   Fix: a bank of 6-8, mapped to the common prompts.

### 7. A full worked round

Ravi, Kaveri Cloud, hiring manager round with Priya, 45 minutes, No-AI.
Two of the four prompts are shown, with their follow-ups.

```
[03:00] I: Tell me about a time something you were responsible for broke.
[03:05] C: (Situation) In February, our college tech fest opened online registration at 10 a.m.
        The site ran on one 1 GB cloud VM with Postgres, and about 1,200 students tried to
        register in the first ten minutes.
[03:20] C: (Task) I owned the backend on a three-person team, so getting registration back
        up was my job.
[03:28] C: (Action) At 10:02 pages started failing. I opened the app log and saw "too many
        connections" from Postgres: the app opened a new database connection for every request,
        and Postgres allows 100. First I stopped the bleeding: I put a static page on nginx
        saying registration would reopen at 10:45, so students stopped refreshing. Then I
        set the app's connection pool to 20 and put PgBouncer in front of Postgres. I ran a
        load test with 500 simulated users on a copy before reopening, and it held. I
        reopened at 10:42 and posted on the fest group that it was back.
[04:50] C: (Result) Registration was down for 40 minutes; 1,180 students registered by noon.
        At the next fest, with the same setup plus the load test, 3,100 registered with no
        downtime.
[05:10] C: (Learned) No launch of mine goes out now without a load test at twice the
        expected users; it is the first line of my checklist.
[05:25] I: Why didn't you just make the VM bigger?
[05:28] C: A bigger VM would raise the limit, but each request would still open a
        connection; at 2,000 students it would fail again. The pool fixes the cause.
[06:05] I: Whose fault was it?
[06:08] C: Nobody's alone. The framework default opened connections per request, we had
        no load test in our launch steps, and I hadn't checked the connection limit. I fixed
        the two that were mine: the pool and the checklist.
[06:40] I: Thanks. Tell me about a time you disagreed with a teammate.
[06:45] C: (Situation) Last semester Anu and I built a placement-prep bot for our class, for
        about 60 students. (Task) I had to decide how we stored practice results.
        (Action) Anu wanted a Google Sheet, because the class reps could read it. I wanted
        SQLite, because the sheet's API was slow and rate limited. I asked her what she
        needed most: she needed the reps to see weekly totals. So I proposed SQLite for the
        bot plus a script I wrote that exports a weekly sheet every Sunday. We tried it for
        two weeks. (Result) Bot replies stayed under a second, and the reps got their sheet
        every Sunday; Anu later reused the export script for her own project. (Learned) I
        now ask what the other person needs before I argue for a tool.
[08:20] I: What if she had still said no?
[08:25] C: Then we'd go with her sheet for the two weeks and measure; I'd rather lose an
        argument with data than win it by talking.
```

Priya's scorecard, mean over the two stories shown:

| Dimension | Score | Evidence |
|---|---|---|
| structure | 4 | both stories in clear STAR order, each about two minutes (03:05-05:10, 06:45-08:20) |
| specificity | 4 | February, 10 a.m., 1 GB VM, 100 connections, 1,200 students (03:05-03:28) |
| ownership | 4 | "I opened the app log", "I put a static page", "I set the pool" (03:28); owns "I hadn't checked" (06:08) |
| blameless framing | 4 | "Nobody's alone... framework default, no load test, I hadn't checked" (06:08) |
| impact | 4 | 40 minutes down, 1,180 by noon, 3,100 with no downtime later (04:50) |
| learning | 3 | concrete checklist change (05:10); second story's lesson is softer (08:20) |

Overall (4 + 4 + 4 + 4 + 4 + 3) / 6 = 3.8 -> score 93 -> pass.

### 8. How to prepare

Behavioural stories are made of the technical work you have done. The
lessons whose labs give you story material:
- Incidents and postmortems: [Capstone: incident drill](/lessons/linux-incident-drill),
  [Network incident drill](/lessons/net-incident-drill),
  [Incident drill: the shop is down](/lessons/k8s-incident-drill),
  [Troubleshooting a slow or broken server](/lessons/linux-troubleshooting)
- Database stories like the one above: [Fix a slow query - the debugging method](/lessons/dbms-slow-query-fix),
  [Query plans - reading EXPLAIN like a map](/lessons/dbms-query-plans),
  [PostgreSQL administration - processes, config, roles, connections](/lessons/dbms-postgres-admin)
- The vocabulary of blameless reviews and SLOs:
  [Reliability: SLOs, timeouts, retries and circuit breakers](/lessons/sd-reliability),
  [Observability: metrics, logs and traces](/lessons/sd-observability)

A routine that works:
1. List 8 real events from the last two years: projects, outages, team
   fights, mistakes, things you started yourself.
2. Write each once in STAR, 260-390 words, with at least one number and at
   least three "I" sentences in Action (the lab checks exactly this).
3. Make a table: story -> which prompts it answers (conflict, failure,
   ownership, incident, pressure, learning something fast).
4. Say each one aloud with a timer. Over three minutes? Cut Situation first.
5. Run `/mock-interview behavioral no-ai` in your learner workspace: four
   prompts, two follow-ups each, scored on the six dimensions above.
   Behavioral is always No-AI; it also covers the HR-style questions you
   will meet in the HR and offer lesson.

## Do it
Open the lab: turn a rambling transcript into a STAR story that fits in
two to three minutes, with "I" in the actions and a number in the result;
judge six answer snippets as strong or weak and say why; then write three
of your own stories for conflict, failure and ownership.

## Check yourself
Take the quiz: the four STAR parts, the six dimensions, words per minute,
blameless framing, and which answers score 1 on specificity.

## Interview angle
The behavioural round is scored on evidence, just like a coding round. Real
events, told in order, with "I" for your actions, numbers for the result,
causes described as systems rather than people, and one concrete change you
made afterwards. Prepare the stories before you need them; nobody tells a
good one from a blank start.
