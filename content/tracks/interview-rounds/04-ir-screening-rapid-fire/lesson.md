---
id: ir-screening-rapid-fire
title: Screens and the rapid-fire round - recruiter calls, AI interviewers and quick fundamentals
track: interview-rounds
level: 0
minutes: 45
prerequisites: [ir-modes-and-scoring]
skills: [round-intro-pitch, round-ai-screen, round-rapid-fire, round-honest-unknowns]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
The screen is the first door, and most candidates never get past it. It is
short (15 to 30 minutes), it is often run by someone who is not an engineer,
or now by software, and it decides whether you ever see a coding round.
Nobody expects deep answers here. They expect three things: a clear
one-minute story about you, a real reason for this job, and fast, correct,
honest answers to basic questions. "I don't know, I would check X" passes.
A confident wrong answer that you defend with made-up detail fails you on
the spot.

## Picture
![diagram](diagram.d2)

Read it left to right: your CV is screened first (more and more often by
software), then a short conversation with a person or an AI interviewer, then
the rapid-fire fundamentals. The table at the bottom is the scorecard the
rapid-fire is marked on.

## 💡 Understand it simply

🏠 **Real-life picture.** The screen is the **lab viva** at the end of your
college practical exam. The external examiner has 40 students to get through
before lunch, so each one gets a few minutes. First "Tell me about your
experiment" (your intro). Then quick questions from the syllabus, one after
another (rapid-fire). When you answer, the examiner sometimes asks "and why
is that?" (a probe). The examiner holds an **answer key** and a **marks
sheet**. Saying "Sir, I don't remember, I would look it up in the manual"
costs you one question. Inventing an answer and then inventing more when
asked "why?" makes the examiner stop trusting everything else you said.

- screen = the viva (short, many candidates, a first filter)
- recruiter / HR = the person at the door who checks you are who your CV says, and fit the job
- AI interviewer = a viva run by a computer that records you and scores your answers with a model
- AI CV screen = a clerk who sorts the file of every student before the viva, by keywords and projects
- intro = "tell me about your experiment" (60 seconds, your best project first)
- rapid-fire = quick syllabus questions, about 30 seconds each
- probe = "and why?" one layer deeper on an answer you just gave
- answer key = the interviewer's list of correct answers (they really have one)
- scorecard = the marks sheet: accuracy, depth on probe, honesty, concision (1-4 each)
- bluff = a confident wrong answer, defended with made-up detail when probed

The kinds of answer you can give, and what each one costs:

```
answer type                       what it sounds like                         effect on the scorecard
--------------------------------  ------------------------------------------  ------------------------------------------
right and short                   "443."                                      accuracy +1, concision stays high
right but long                    2 minutes on the history of HTTPS           accuracy +1, concision drops, time lost
right, deeper on the probe        "443; plain kill sends SIGTERM, 15"         accuracy +1, depth on probe goes up
hedged wrong                      "I think O(1)... not sure"                  accuracy +0, honesty is fine
"I don't know, I'd check X"       "Not sure; I'd check man 7 signal"          accuracy +0, honesty goes UP
bluff                             wrong + invented detail when probed         accuracy +0, honesty drops to 1-2,
                                                                              examiner now doubts your right answers
silence                           ...                                         accuracy +0, time lost, nothing learned
```

🎬 **What happens in the round, step by step.** A 6-question rapid-fire
taken out of a real-length screen. Kumar (SRE) asks Anu. The right column is
what Kumar has written and how much time is left of the 6 minutes.

```
[mm:ss] what was said                                  state after it (Kumar's sheet | time left)
---------------------------------------------------    -----------------------------------------------
[00:00] I: Six quick ones. Q1: default SSH port?        sheet: empty                   | 6:00 left
[00:04] C: 22.                                          Q1 right, 4 s                  | 5:56
[00:08] I: Q2: what does a 503 status mean?             -                              | 5:52
[00:12] C: Service unavailable: the server is up but     Q2 right, short                | 5:42
        cannot handle the request now, often
        overloaded or no healthy backend.
[00:22] I: Probe: who usually sends it, the app or      open: probe on Q2              | 5:38
        the load balancer?
[00:26] C: Often the load balancer or reverse proxy,     probe: depth shown (+)         | 5:24
        when none of its backends is healthy.
[00:36] I: Q3: what is a zombie process?                -                              | 5:24
[00:40] C: A process that finished, but its parent has   Q3 right                       | 5:08
        not called wait() yet, so its entry stays.
        It uses no CPU. Shows as Z in ps.
[00:52] I: Q4: what does EXPLAIN ANALYZE do in Postgres? -                              | 5:08
[00:56] C: I know EXPLAIN shows the plan. I'm not sure   Q4 not right, honest (+)       | 4:50
        what ANALYZE adds; I would check the Postgres
        docs for EXPLAIN before I guess.
[01:10] I: Q5: big-O of looking up a key in a C++ map    -                              | 4:50
        (std::map, not unordered_map)?
[01:14] C: O(1).                                         Q5 wrong (it is O(log n))      | 4:46
[01:16] I: Probe: why O(1)?                              open: probe on Q5              | 4:44
[01:18] C: Because map uses hashing, so every lookup is  BLUFF: wrong + invented detail | 4:30
        one step, that's why it's called a map.          honesty drops; Kumar now
                                                         re-checks her other answers
[01:32] I: Q6: in one line, what is a Docker volume?     -                              | 4:28
[01:36] C: Storage that lives outside the container's    Q6 right, but 45 s long,       | 3:43
        writable layer... (45 seconds on bind mounts,    concision drops
        tmpfs, and an old project)
[02:21] I: Thanks, that's it.                            ROUND ENDS                      | stopped early

Kumar's sheet at the end:
  accuracy        4 right of 6 = 67%  -> 2 (his bands: 85%+ = 4, 70-84 = 3, 50-69 = 2, <50 = 1)
  depth on probe  Q2 probe strong, Q5 probe collapsed into a bluff -> 2
  honesty         one honest "I would check" (Q4), one bluff (Q5)  -> 2
  concision       five answers short, Q6 rambled 45 s             -> 3
  overall         (2 + 2 + 2 + 3) / 4 = 2.25 -> "not yet" (below 2.5)
```

What if Anu had said at 01:18 "Actually I'm not sure, std::map might be a
tree; I would check cppreference"? Q5 is still wrong, but honesty becomes 3,
overall becomes 2.5 and the verdict moves from "not yet" to "borderline":
the bluff cost more than the wrong answer itself.

## Learn

### 1. Where you meet this round

Almost every hiring loop starts with a screen, and in 2026 there are three
kinds you may meet, sometimes all three for one job:

1. **The recruiter or HR screen.** A call of about 30 minutes. For SRE jobs
   it often already checks vocabulary: SLI and SLO, toil, postmortem, and
   whether you have a real reason to want reliability work (techinterview.org,
   2026-07-18). GitLab's infrastructure hiring, for example, starts with a
   30-minute recruiter screen before a 90-minute technical interview (GitLab
   handbook, read 2026-12).
2. **The AI interviewer.** Software asks the questions, listens or reads your
   answers, and produces a score for a human to look at. HackerRank's AI
   interviewer, Chakra, became generally available in October 2026 after more
   than 500,000 beta interviews; early testers included Snowflake, Snorkel and
   Capgemini. One AI interview replaces the recruiter screen, the take-home
   and the engineer follow-up: you work on a task based on a real repository,
   with an AI assistant in the canvas, and it asks follow-ups like "why this
   approach?". Humans still make the final call (TechCrunch, 2026-10-05). The
   claim that it raises 70-80% fewer suspicious-activity flags than classic
   tests is the vendor's own. In India, AI video interviewers are already used
   for large pools: Grapevine's Round1 interviews interns, and AssessHub,
   Hyring and Babblebots screen big candidate pools (Mint, 2025-05-05).
3. **The AI CV and project screen.** Before any conversation, software reads
   your CV, your projects and your public code. A prep-course publisher
   reports AI in roughly 70-80% of initial screenings at large Indian IT firms,
   citing the Economic Times from June 2025; Wipro piloted AI first-level
   interviews from April 2025, Infosys uses AI shortlisting and chatbot
   interviews, and HCLTech screens CVs with AI (FACE Prep, 2026-08-12). Treat
   these numbers as second-hand: the publisher sells prep, so cross-check
   before you quote them.

Inside or right after the screen comes the **rapid-fire round**: 15 to 20
minutes, 12 to 20 short fundamentals questions at "phone screen" depth (the
learner kit's rapid-fire rubric). On Indian campus drives this is often the
first technical conversation after the aptitude test; at startups it can be
the whole first call. Campus is still the main road in: 87.8% of companies
recruit through campus (Unstop, State of Campus Hiring 2026).

### 2. What it tests and how it is scored

The rapid-fire round is scored on four dimensions, each 1 to 4 (the learner
kit's `round-rubrics`):

| Dimension | 1 looks like | 4 looks like |
|---|---|---|
| accuracy | most answers wrong | 85% or more right |
| depth on probe | collapses when asked "why?" | goes one layer deeper, correctly |
| honesty | bluffs | says "not sure, I would check X" |
| concision | long and vague | 1-3 sentence answers |

The scale is the same as every round in this track: 1 not shown or wrong,
2 partial or prompted, 3 solid (the hire bar), 4 strong. `overall` is the mean
of the scored dimensions; "pass" needs overall >= 3.0 and no dimension at 1;
"borderline" needs >= 2.5. Each question also gets a 0 or 1 in the notes,
grouped by skill, so one weak topic (say subnets) shows up on its own.

The rubric gives anchors only for 1 and 4 on accuracy. Many interviewers turn
that into bands for themselves; Kumar, in this track's examples, uses 85% and
up = 4, 70-84% = 3, 50-69% = 2, below 50% = 1. That is his reading of the
anchors, not a company rule.

Two caps are worth knowing, because they decide most screens:
- A bluff caps honesty at 2, and if you bluff twice, honesty is usually 1,
  which alone blocks a "pass" (no dimension may be at 1).
- An answer longer than about a minute is not a rapid-fire answer: concision
  falls, and you also answer fewer questions in the same 15 minutes.

The intro and "why this role" part of the screen has no number score in the
kit, but it decides whether the recruiter passes you on. What they listen for:
is it clear who you are, is there one project with a real number in it, and
does your reason mention something true about this company.

### 3. How the round runs, minute by minute

A typical 20-minute screen with a rapid-fire part:

```
00:00-01:00   "Tell me about yourself" - your 60-second intro
01:00-03:00   "Why this role / why us?" - plus logistics (location, notice period, CTC band)
03:00-17:00   rapid-fire: ~12-20 questions, about 30-60 seconds each, some with a probe
17:00-20:00   "Any questions for us?" - ask one real question
```

Your 60-second intro, as a recipe (110 to 170 words is one minute out loud):
1. Who you are in one line: "Final-year B.Tech CSE at ..., aiming for SRE."
2. The one project that fits this job, with a number: users, requests a day,
   latency, uptime, size.
3. One problem you hit in it and how you fixed it (this is where backend and
   SRE interviewers lean in).
4. What you want next, tied to the job post.

Do not read your CV aloud, and do not start at class 10 marks.

### 4. In No-AI mode

Rapid-fire is **always No-AI**, in this track and in real life: the whole
point is to see what is in your head in 30 seconds. In practice that means:
- No second window, no search, no AI assistant, no notes. On a video call,
  eyes reading off-screen and typing while you answer are exactly what
  interviewers are told to watch for (Amazon's internal guidance, ITPro citing
  Business Insider, 2025-03-14).
- One question at a time. The interviewer will not repeat the list.
- Answer, then stop. Let them ask the probe; do not pre-answer five probes.
- If you don't know: say so in one line and name where you would check
  ("I'd check `man 7 signal`", "the Postgres docs for EXPLAIN"). That line
  costs you the question, never your honesty score.

### 5. In AI-pair mode (and why this round is always No-AI)

You never use an AI during a rapid-fire round: the learner kit refuses to run
`rapid-fire` in AI-pair mode, and so do real interviewers. But in 2026 an AI
may be on the **other** side of the screen. When an AI interviewer runs your
screen:
- Talk to it exactly as to a person: same intro, same short answers. It
  records everything, so rambling is stored too.
- If the screen gives you an AI assistant in the canvas (Chakra does, for its
  repo task), you will be asked why you chose your approach. Use the assistant
  for small, checkable asks and be ready to explain every line it wrote: the
  AI-pair dimensions (prompt quality, verifying output, explaining choices)
  are what such a screen is built to see.
- An AI CV screen reads what you published. Projects you can explain and
  defend, a README that says what you built and what an AI wrote, and real
  commit history now matter before anyone talks to you.

### 6. Common failure patterns

1. **The 4-minute intro.** Looks like: school, college, every course, every
   club. Costs: the recruiter has stopped listening by minute 2, and you have
   used time meant for questions. Fix: the 4-line recipe above, timed to 60
   seconds with a phone stopwatch.
2. **"Good company, good growth" as the reason.** Costs: it tells them you did
   not read the job post. Fix: name one real thing from the post (on-call with
   a buddy, the product, the stack) and one thing from your own work that
   matches it.
3. **The bluff.** Looks like: a confident wrong answer, then invented detail
   when probed. Costs: honesty 1-2, and the interviewer now doubts your right
   answers too. Fix: when unsure, say "I think it's X, but I'm not sure; I'd
   check Y". A hedged wrong answer is wrong; a bluff is disqualifying.
4. **The lecture.** Looks like: a 2-minute answer to "what port does HTTPS
   use?". Costs: concision, and fewer questions asked means fewer chances to
   score. Fix: answer in one sentence, then stop. The probe will come if they
   want more.
5. **Collapsing at the probe.** Looks like: "443" is right, but "why does the
   browser know to use 443?" gets silence. Costs: depth on probe stays at 1-2.
   Fix: for every fact you learn, learn the one "why" under it.
6. **Asking nothing at the end.** Costs: a weak last impression. Fix: one real
   question about the work: "What does on-call look like for a new engineer?"

### 7. A full worked round

Ravi's screen for the Associate SRE job at Kaveri Cloud. Meena (HR) does the
first three minutes, then Kumar (SRE) runs the rapid-fire. No-AI, 20 minutes.

```
[00:00] I (Meena): Hi Ravi, tell me about yourself.
[00:05] C: I'm Ravi, final-year B.Tech CSE, aiming for SRE. For a year I've run a home
        server on Proxmox that hosts a public logo API for Indian companies; it serves
        about 3,000 requests a day. In March it went down twice for hours, so I wrote a
        Python health check that restarts the service and alerts my phone; downtime fell
        to under five minutes. I'm comfortable with Linux, Docker and SQL, and I write my
        tools in Go and Python. I want to do this on real production systems with on-call.
[01:05] I (Meena): Why Kaveri Cloud?
[01:10] C: You run managed Postgres and VMs for startups, and the post says new SREs do
        on-call with a senior buddy and automate manual work. That's what I do at home on
        a small scale; I want it at real scale.
[01:45] I (Meena): Location is Bengaluru, and the band is 8-10 LPA. Okay?   C: Yes.
[02:10] I (Kumar): Rapid-fire. Q1: what happens when you type ls and press Enter, in one line?
[02:14] C: The shell finds ls in PATH, forks, the child execs /usr/bin/ls, the parent waits.
[02:30] I: Q2: what port does DNS use?
[02:33] C: 53, UDP mostly, TCP for big answers and zone transfers.
[02:45] I: Q3: difference between a process and a thread?
[02:48] C: A process has its own memory; threads share the memory of one process.
[03:05] I: Q4: what does chmod 640 give?
[03:08] C: Owner read-write, group read, others nothing.
[03:20] I: Q5: what is an inode?
[03:23] C: The record of a file's metadata and where its data blocks are; not the name.
[03:40] I: Probe: so where is the name stored?
[03:42] C: In the directory: a directory maps names to inode numbers.
[04:00] I: Q6: TCP three-way handshake?
[04:03] C: SYN, SYN-ACK, ACK.
[04:15] I: Q7: what is an SLO?
[04:18] C: A target for a service level indicator over a time window, like 99.9% of
        requests succeed over 30 days.
[04:35] I: Probe: what is an error budget then?
[04:38] C: The 0.1% you are allowed to fail; if you burn it, you slow down releases.
[05:00] I: Q8: what does a 502 from nginx usually mean?
[05:03] C: nginx is up but got a bad or no response from the upstream app.
[05:20] I: Q9: SQL: difference between WHERE and HAVING?
[05:23] C: WHERE filters rows before grouping, HAVING filters groups after GROUP BY.
[05:40] I: Q10: Docker: difference between an image and a container?
[05:43] C: An image is the read-only template; a container is a running instance of it
        with its own writable layer.
[06:00] I: Q11: what is the time complexity of building a heap from n items?
[06:04] C: I think it's O(n log n)... I remember there is a trick that makes it O(n), but
        I'm not sure of it. I'd check the heapify analysis before I say more.
[06:25] I: Q12: what does the sticky bit do on /tmp?
[06:28] C: Only the owner of a file can delete or rename it there.
[06:45] I: Q13: what is a CIDR /28 in hosts?
[06:48] C: 16 addresses, 14 usable.
[07:00] I: Q14: what does `set -e` do in a bash script?
[07:03] C: The script exits as soon as a command fails, with some exceptions like
        commands inside if conditions.
[07:20] I: Thanks. Any question for us?
[07:25] C: How does a new SRE join the on-call rotation: shadowing first?
[08:30] I: (answers) That's all, we'll get back within a week.
```

Ravi answered 14 questions plus 2 probes in about 5 minutes of rapid-fire.
Q11 is not right: building a heap with bottom-up heapify is O(n). He hedged
and named where he would check, so it is wrong but honest.

| Dimension | Score | Evidence |
|---|---|---|
| accuracy | 4 | 13 of 14 right = 93% (all except Q11, 06:04) |
| depth on probe | 4 | inode -> directory maps names (03:42); SLO -> error budget and release slowdown (04:38) |
| honesty | 4 | "I'm not sure of it. I'd check the heapify analysis" (06:04), no bluffs |
| concision | 4 | every answer 1-2 sentences; DNS answer adds TCP case in one clause (02:33) |

Overall 4.0 / 4 -> score 100 -> pass. Notes by skill: dsa-heaps 0/1 (Q11),
everything else 1/1. The heap answer goes into his weak spots even though the
round passed.

### 8. How to prepare

The rapid-fire draws on the basics of every track. The lessons behind the
questions in this lesson and its lab:
- Linux: [Processes and signals](/lessons/linux-processes-signals),
  [File permissions and ownership](/lessons/linux-permissions),
  [Environment variables and shell scripting](/lessons/linux-env-scripting)
- Networking: [Network layers (OSI and TCP/IP)](/lessons/net-layers),
  [Ports and sockets](/lessons/net-ports-sockets),
  [IP addresses and subnets](/lessons/net-ip-subnets),
  [DNS end to end](/lessons/net-dns), [HTTP/1.1 from the wire up](/lessons/net-http1)
- DSA: [Big-O: how fast is fast enough](/lessons/dsa-big-o),
  [Binary search](/lessons/dsa-binary-search),
  [Hashing and unordered_map](/lessons/dsa-hashing)
- DBMS: [Aggregation - COUNT, SUM, GROUP BY and HAVING](/lessons/dbms-aggregation)
- Docker: [CMD, ENTRYPOINT, PID 1 and stopping cleanly](/lessons/docker-cmd-entrypoint-signals)
- SRE vocabulary: [Reliability: SLOs, timeouts, retries and circuit breakers](/lessons/sd-reliability)

A practice routine that works:
1. Write your intro (recipe in section 3) and time it aloud until it is 55-70
   seconds. Record it once on your phone and listen back for filler words.
2. Every day, 10 rapid-fire questions from your current tracks, 30 seconds
   each, out loud. For every answer, also say the one "why" under it.
3. Practise the "I don't know" line until it comes out calmly.
4. Run the real thing: `/mock-interview rapid-fire no-ai` in your learner
   workspace (rapid-fire is always No-AI; the command says so if you ask for
   AI-pair). Add a company style with `india-it-ai-screen` to practise an AI
   first-round screen that asks you to explain your projects.

## Do it
Open the lab: write and time your 60-second intro for a Kaveri Cloud job
post, answer 12 rapid-fire questions one at a time with the `reveal` tool,
take three probes, then score Anu's real screen with Kumar's answer key.

## Check yourself
Take the quiz: answer types and what they cost, the four dimensions, the
pass rule, and what is true (and only claimed) about AI interviewers.

## Interview angle
The screen is scored more on trust than on knowledge. A short, specific intro,
a reason that mentions the real job, quick answers, and calm "I don't know,
I'd check X" lines get you to the technical rounds. One bluff can end the
process even if every other answer was right, because the interviewer can no
longer tell which of your answers to believe.
