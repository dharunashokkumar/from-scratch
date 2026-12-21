---
id: ir-hiring-pipeline
title: The hiring pipeline - every stage from CV to joining, and the three roads through it
track: interview-rounds
level: 0
minutes: 50
prerequisites: []
skills: [round-pipeline-map, round-role-emphasis, round-hiring-timelines, round-prep-plan]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Most students prepare for "the interview" as if it were one exam. It is not.
A hiring process is a chain of 6 to 10 separate stages: a machine reads your
CV, a test checks your coding, a recruiter checks your story, engineers run
two to five different kinds of rounds, a manager checks how you work, HR
talks money and dates, and after the offer an agency checks that your CV was
true. Each stage has its own judge and its own way to fail. If you know the
chain before you start, you prepare for the rounds that this job really has
(a DevOps job is not a DSA marathon), you never miss a stage you did not know
existed, and you can plan your weeks. This lesson is the map for the whole
track: every later lesson zooms into one stage of it.

## Picture
![diagram](diagram.d2)

Read it top to bottom: every road starts with a screen of your CV and ends
with an offer and background verification. In the middle, the three roads
differ: an Indian IT mass recruiter puts a big in-centre test first, a
startup goes to practical work quickly, and a big product company runs a
long loop of separately scored rounds that a debrief combines.

## 💡 Understand it simply

🏠 **Real-life picture.** A hiring process is a **cricket team selection
trial**. First a clerk checks your registration form (age, district, past
scores) and rejects most forms without meeting anyone. The ones who pass get
a fitness test that everybody takes the same way, with a stopwatch. Then
coaches watch you in the nets, one skill at a time: one watches your batting,
one your fielding, one how you read a match situation. Each coach writes
marks on a card. The captain then talks to you to see if you fit the team.
The board's manager discusses your contract: fee, start date. You get a
selection letter. Before your first match, someone checks your documents:
is your birth certificate real, did you really play for that club?

- hiring pipeline = the whole trial, from form to first match
- resume screen = the clerk with the registration forms (today often software that reads your CV, projects and GitHub)
- AI interview = a recorded trial run by a machine instead of a coach (questions, a task, follow-ups; a human reads the result)
- recruiter screen = the first short chat with the team's organiser: who you are, why this team, can you join on time
- online assessment (OA) = the fitness test: same for everyone, timed, scored by a machine
- technical round = one coach in the nets, testing one skill (DSA, break-fix, design...)
- scorecard = the coach's card: each skill marked 1 to 4 with what they saw
- debrief = the coaches sitting together and combining their cards into one decision
- hiring manager round = the captain's chat: how you work, what you own, will you fit
- HR round = the contract talk: CTC (cost to company, in LPA = lakh per annum), joining date, notice period, documents
- offer = the selection letter
- background verification (BGV) = the document check before your first match: degree, dates, ID, past jobs
- campus drive = the trial held at your own college ground; off-campus = you travel to the trial yourself

The three roads you will meet, and what each one means for you:

```
road                        stages, in order                                   what it means for you
--------------------------  -------------------------------------------------  ---------------------------------------------
Indian IT mass recruiter    eligibility + resume screen -> big test (aptitude   one test day decides most of it; the test score
(campus or national test)   + coding, often in a centre) -> technical + HR      can decide your band (TCS: Digital or Prime
                            interview -> offer -> BGV                           needs the Advanced section)
startup                     CV or referral -> recruiter or founder call ->      fewer rounds, closer to real work; can end in a
                            1-3 practical rounds (scripting, break-fix, build)  paid work trial (Linear 2-5 days) or a full
                            -> sometimes a work trial -> offer                  build day (PostHog "SuperDay")
big product company         CV (often AI-screened) -> OA or recruiter screen    longest road; every round is scored on its own
                            -> 4-6 rounds (DSA, design, troubleshooting,        card, then a debrief decides; one weak card can
                            behavioral) -> debrief -> HR -> offer -> BGV        sink you, one strong must-have card can save you
```

🎬 **What happens in the pipeline, step by step.** Ravi applies off-campus
to Kaveri Cloud's Associate SRE campus-hire post (the same job as the screen
in [Screens and the rapid-fire round](/lessons/ir-screening-rapid-fire)).
Every event, from the click on "Apply" to his first day:

```
[day]   what happened                                     state after it (stage | result | what is still open)
------  ------------------------------------------------  ---------------------------------------------------------
Day 0   Ravi applies: CV, GitHub link, one-line note       Resume screen | waiting | nothing scheduled
Day 4   Email: "shortlisted", screen booked Day 7 11:00    Resume screen PASSED | screen booked, 20 min
Day 7   11:00 Meena (HR): intro + why Kaveri, 3 min        Recruiter screen | note: "clear, specific project"
        11:03 Kumar (SRE): 14 rapid-fire questions         rapid-fire card: overall 4.0 -> pass
        11:20 Meena: "OA link comes tomorrow"              Screens PASSED | OA next
Day 8   Email: OA link, 48-hour window, proctored          Online assessment | open until Day 10 23:59
Day 9   OA: 2 problems, 90 min, camera on, No-AI           OA | P1 all hidden tests, P2 9 of 12 -> cleared
Day 13  Email: onsite on Day 20, two technical rounds      Technical rounds | booked 10:00 and 14:00
Day 20  10:00 Round 1, break-fix, 60 min (Kumar)           break-fix card: overall 3.2 -> pass
        14:00 Round 2, nalsd (design with numbers), 60 min nalsd card: overall 2.8 -> borderline
Day 22  Hiring manager, Priya, 45 min                      HM card: overall 3.3 -> pass (stories + project probes)
Day 24  Debrief: Kumar, the nalsd interviewer, Priya       mean of the 3 cards = 3.1; no card below 2.5;
                                                           must-have (break-fix) >= 3 -> decision: HIRE
Day 26  HR call, Meena: CTC 9 LPA, joining date, docs      HR | verbal offer, joining 4 July
Day 27  Offer letter by email, "accept by Day 34"          Offer | open, 7 days to decide
Day 30  Ravi accepts; fills BGV form (degree, ID, address) BGV | agency checking
Day 41  BGV clear                                          Pipeline DONE | joining confirmed
```

Ten steps, 41 days, and at least six different judges. What if Ravi had prepared only
DSA, because "interviews are DSA"? He would have cleared the OA on Day 9 and
then walked into a break-fix round and a design round he had never practised,
on Day 20, with no time left to learn them.

## Learn

### 1. Where you meet the hiring pipeline: three roads

Every company runs some version of the chain in the picture, but in 2026
there are three common roads for a backend, DevOps or SRE fresher in India.

**Road 1: Indian IT mass recruiters.** These companies hire tens of thousands
of freshers, so the first stages are built for volume.
- **TCS** runs the National Qualifier Test (NQT) **in test centres only**
  (TCS iON centres). It takes 190 minutes: a Foundation part (numerical,
  verbal and reasoning, 75 minutes) and an Advanced part (advanced quant and
  reasoning 25 minutes, plus **advanced coding 90 minutes**). The Advanced
  part is needed for the Digital band (7.1-7.7 LPA for UG) and the Prime band
  (9.1-9.7 LPA for UG). After the test comes a skill-based interview. The 2026
  tests started on 10 March 2026 (tcs.com, read 2026-12).
- **Infosys** postponed online tests and evaluations for more than 20,000
  applicants (Specialist Programmer and Digital Specialist Engineer roles)
  after impersonation and malpractice, and added verification controls
  (People Matters, 2026-06-09).
- **AI screens at IT majors.** Wipro piloted AI first-level interviews from
  April 2025, Infosys uses AI shortlisting and chatbot interviews, HCLTech
  screens CVs with AI, and AI is said to be in roughly 70-80% of initial
  screenings at large IT firms. This comes from a prep-course seller citing
  the Economic Times (FACE Prep, 2026-08-12): second-hand, cross-check before
  you quote it.

**Road 2: startups.** Fewer stages, more real work, and many allow AI in some
rounds. 67% of startup interviewers said AI meaningfully changed their
process (interviewing.io survey, updated 2025-10-08).
- **Razorpay DevOps** (an aggregator of 4-5 candidate reports, *small
  sample*, Dataford 2026-08-01): a screen, architecture design and
  problem-solving; topics included Kubernetes, Linux, Docker, AWS, networking,
  high-latency troubleshooting, Python log parsing, IaC, alerting and CI/CD
  design.
- **PostHog**: no whiteboard. A one-hour technical talk on architecture and
  past work, then a **paid full "SuperDay"** building a small service that is
  too big to finish (it tests how you prioritise). AI is allowed for the build
  but you must defend it; AI is **banned** in the debugging session (PostHog
  handbook, read 2026-12).
- **Linear**: a **paid 2-5 day work trial** on a real project, with a
  kick-off, a check-in and a final presentation (Linear blog, 2023-12-13).

**Road 3: big product companies.** The longest road, with separately scored
rounds.
- **Google** added at least one in-person round to check fundamentals
  (Axios, 2025-08-12). Every SRE candidate takes one NALSD (non-abstract large
  system design) round with real numbers, plus a separate troubleshooting
  round (Google, 2018; techinterview.org, 2026-07-18).
- **Meta** piloted an AI-enabled coding round in October 2025: 60 minutes,
  multi-file project, debug then add a feature, replacing one of two onsite
  coding rounds (CoderPad, 2025-10-30).
- **Amazon**'s internal guidelines ban GenAI during interviews unless
  explicitly allowed; using it may disqualify you (ITPro citing Business
  Insider, 2025-03-14).
- **Flipkart SDE-2**, one candidate's report from an offline drive in January
  2026 (*small sample*): OA (2 hours, 2 medium problems: graph + trie), then
  **machine coding 90 minutes in person** (build Buy-Now-Pay-Later in memory),
  then LLD and a review of your own machine-coding code with a live
  extension, then DSA, then system design and the hiring manager.
- **GitLab** infrastructure/SRE: a 30-minute recruiter screen, a 90-minute
  technical interview (format varies by team), then hiring manager, peer and
  leadership interviews in STAR style (GitLab handbook, read 2026-12).

**Campus or off-campus.** Campus is still the main road in India: 87.8% of
companies recruit through campus, while 84% of UG students in a survey of
37,000 were unplaced, and 51% of organisations still use CGPA (Unstop, State
of Campus Hiring 2026). A **campus drive** squeezes the pipeline: a
pre-placement talk, a CGPA cut-off as the resume screen, the OA, and often
every interview on one or two days, with offers within days or weeks.
**Off-campus** you apply yourself (careers page, referral, job board) and the
stages are spread over weeks, as in Ravi's 41 days above. There is no
primary source on any one college's 2026 drive format, so read the drive
notice of your own placement cell carefully: it is your real schedule.

### 2. What each stage tests and how it is judged

| Stage | Who judges | Length | What decides it |
|---|---|---|---|
| Resume / AI screen | software, then a recruiter | no meeting | keywords, projects, commits, CGPA cut-off on campus |
| AI interview | an AI interviewer, a human reads the result | about 20-60 min (estimate) | your answers and explanations; on some, a task with an AI assistant and "why this approach?" follow-ups |
| Recruiter screen | recruiter / HR | about 30 min | 60-second intro, a real reason for this job, logistics; for SRE, words like SLI, SLO, toil, postmortem |
| Online assessment | a test platform, proctored | 90-120 min | hidden tests on 2 problems (TCS advanced coding 90 min; Flipkart OA 2 h) |
| Technical rounds | engineers, one per round | 45-90 min each | that round's rubric, 1-4 per dimension, with evidence |
| Hiring manager | your future manager | 30-60 min (estimate) | ownership, how you work, project depth, team fit |
| HR | HR partner | 20-45 min (estimate) | expectations, CTC, joining date, notice period, documents |
| Offer | - | - | a letter with CTC, role, location, joining date, deadline to accept |
| Background verification | an agency | days to weeks (estimate) | your CV matches records: degree, dates, ID, past jobs |

The technical rounds are where this track spends most of its time. They come
in **12 practice types** (the names used by `/mock-interview`): dsa-oa,
machine-coding, bug-squash, integration, code-review, break-fix, incident,
nalsd, scripting, defend-project, behavioral and rapid-fire. Every one of them
is scored on the same 1-4 scale (1 not shown or wrong, 2 partial or prompted,
3 solid = hire bar, 4 strong); the next lesson,
[How rounds are scored](/lessons/ir-modes-and-scoring), shows exactly how.

**Which rounds you get depends on the role.** This table is from Design Gurus
(2026-11-19). It is based on candidate reports, not public data, so read it as
a guide:

| Round | DevOps | SRE | Platform | Production eng |
|---|---|---|---|---|
| Coding / scripting | Medium | High | High | High |
| Linux + networking | Medium | High | Medium | High |
| Troubleshooting | Medium | High | Medium | High |
| Tool depth (K8s / Terraform / CI) | High | Medium | High | Low-med |
| Infra design | Medium | High | High | Medium |
| SLOs / alerting / incidents | Medium | High | Medium | Medium |

The research table has no "backend" column. For backend SDE roles, the loops
in section 1 (Flipkart SDE-2, Stripe's bug squash and integration rounds,
Meta's AI-enabled round) put DSA, machine coding and work on real code at the
centre, with system design for experienced hires. That is a reading of a few
reports, not survey data. In short: **SRE = everything High, troubleshooting
and design with numbers; DevOps = tool depth first; backend = DSA and
building code.**

### 3. How a pipeline runs over time

A pipeline is measured in days, not minutes. Two example timelines, both
invented for this track (real ones vary a lot):

```
Off-campus, product startup (example)          Campus drive, CampusCart (example)
Day 0     apply                                Day 0     pre-placement talk, register on portal
Day 3-7   resume screen result                 Day 2     CGPA filter + resume shortlist
Day 7     recruiter screen 30 min              Day 5     OA, 90 min, in the college lab, proctored
Day 10    practical round 1                    Day 12    results; interview day announced
Day 14    practical round 2                    Day 18    3-4 rounds on one day + HR, same day
Day 18    hiring manager                       Day 25    offer list published by the placement cell
Day 21    offer                                Day 25+   BGV after you accept; joining after graduation
```

Three things to plan around:
1. **Windows close.** OA links often have a 24-72 hour window (estimate; the
   email states it). Note the deadline in your calendar the minute it lands.
2. **Gaps are your preparation time.** In Ravi's trace, 11 days passed
   between the OA (Day 9) and the onsite (Day 20). That is when you drill the
   exact round types the email names.
3. **Ask the recruiter for the stages.** "How many rounds, what kind, how
   long, and is AI allowed in any of them?" is a normal question. Recruiters
   answer it, because a prepared candidate wastes less of their engineers'
   time.

### 4. In No-AI mode

Most stages of most pipelines are **No-AI**: you alone, no assistant, no
search, often on camera. TCS NQT is in a test centre, so AI is not even
possible. Amazon may disqualify you for GenAI use. Anthropic's own page says
take-homes and live interviews are without AI "unless we indicate otherwise"
(read 2026-12). PostHog bans AI in its debugging session. Google, Cisco and
McKinsey added in-person rounds because of cheating (Axios, 2025-08-12), and
IIT placement venues use biometric entry and restricted Wi-Fi (Mint,
2025-11-27). Rapid-fire, behavioral and project rounds are always No-AI. So
the default plan is: **be able to do every round with nothing but your own
head and a plain editor.** The rules of No-AI mode and how cheating is
detected are in [In-person and proctored rounds](/lessons/ir-integrity-proctoring).

### 5. In AI-pair mode

Some stages now allow or even expect AI, and score how you use it: Meta's
AI-enabled round (October 2025 pilot), Google's "code comprehension" pilot
with Gemini (select US teams, second half of 2026), Canva (backend, ML and
frontend candidates expected to use AI since June 2025), PostHog's SuperDay
build, and HackerRank's AI interviewer Chakra (generally available October
2026), which can replace the recruiter screen, take-home and engineer
follow-up in one sitting, with humans making the final call (TechCrunch,
2026-10-05). In these stages the interviewer scores five extra things:
problem breakdown, prompt quality, verifying output, catching AI bugs and
explaining choices. Two rules for the pipeline:
- **Read the invite.** It says whether AI is allowed. If it does not say,
  ask; never assume.
- **The AI interviewer is a judge, not a helper.** Talk to it as to a
  person; it records everything, and a human reads the result.

### 6. Common failure patterns

1. **Preparing for the wrong pipeline.** Looks like: six months of LeetCode
   for an SRE post whose loop is break-fix, incident and NALSD. Costs: you
   clear the OA and fail the rounds that decide. Fix: map the stages first
   (the lab of this lesson), then use the emphasis table.
2. **Ignoring the machine that reads your CV.** Looks like: a CV with "worked
   on cloud projects" and no links, no numbers, an empty GitHub. Costs: an AI
   screen never shortlists you, and nobody tells you why. Fix: one or two
   real projects with a README that says what you built, with numbers, and
   real commits.
3. **Missing a window.** Looks like: the OA email went to spam and the
   48-hour window closed. Costs: the whole pipeline, with no second chance.
   Fix: check spam daily while applying; put every deadline in a calendar.
4. **Not asking what the rounds are.** Costs: you walk into a machine-coding
   round expecting LeetCode. Fix: ask the recruiter in the screen (section 3).
5. **A CV that BGV cannot match.** Looks like: internship dates stretched by
   two months, a "lead" title you did not have. Costs: an offer withdrawn
   after you accepted, sometimes after you declined others. Fix: write only
   what a document can prove.
6. **Treating HR as a formality.** Costs: a joining date you cannot meet, a
   CTC you accept without understanding fixed versus variable pay. Fix: see
   [HR rounds, offers and negotiation](/lessons/ir-hr-offer) before your first
   HR call.
7. **One pipeline at a time.** Looks like: waiting six weeks for one company.
   Costs: if it fails on Day 40, you start from zero. Fix: run three to five
   pipelines in parallel and track them in one table (stage, date, next step).

### 7. A full worked example: Anu's recruiter call that maps the pipeline

Anu (Ravi's friend) is in a screen for TiffinBox's **backend intern** post
(six months, Bengaluru, off-campus, with a pre-placement offer possible at
the end). The screen questions are in lesson 04; here is the last part of the
call, where she maps the pipeline. Meena is the HR partner.

```
[00:00] I: That's all from my side. Any questions for me?
[00:04] C: Yes, a few. What are the next stages, in order?
[00:10] I: A live DSA round, 45 minutes, with an engineer. Then a machine coding
        round, 90 minutes: you build a small in-memory service from a spec.
        Then a behavioral round with the hiring manager, Priya. Then the offer.
[00:42] C: Is AI allowed in any of them?
[00:46] I: Not in DSA or behavioral. In machine coding you may use the AI
        assistant in our editor, but Priya's team will ask you to explain
        every part of the code.
[01:05] C: So DSA is No-AI and machine coding is AI-pair. Which language?
[01:10] I: Go, Java or Python for machine coding. Any language for DSA.
[01:20] C: How many days between rounds, and when would an offer come?
[01:25] I: About a week between rounds; the offer within a week of the last.
[01:40] C: Is there a background check for interns?
[01:44] I: Only your ID and a letter from your college at joining.
[01:58] C: Last one: what does a good first month look like for an intern?
[02:03] I: You ship one small API change to production with a buddy.
[02:30] C: Thank you, that helps me prepare. I'll watch for the DSA invite.
```

Anu's notes after the call, which she turns into a plan:

```
Stage              Type (mock name)  Length  Mode     Earliest date   Prepare with
Resume screen      -                 -       -        done            -
Recruiter screen   rapid-fire        20 min  No-AI    done            -
Round 1            dsa-oa (live)     45 min  No-AI    ~1 week         live DSA lesson + mock
Round 2            machine-coding    90 min  AI-pair  ~2 weeks        machine coding lesson + mock in both modes
Round 3            behavioral        45 min  No-AI    ~3 weeks        STAR lesson + mock
Offer              -                 -       -        ~4 weeks        HR/offer lesson
```

How the call itself was judged by Meena (the learner kit has no 1-4 card
for this part of the recruiter screen; this is her note):

| What Meena looks for | Her note | Evidence |
|---|---|---|
| asks about the process | strong | "What are the next stages, in order?" (00:04) |
| checks the mode, per round | strong | "Is AI allowed in any of them?" (00:42), restated as No-AI / AI-pair (01:05) |
| plans, does not panic | good | asks gaps and offer timing (01:20) |
| interest in the actual work | strong | "what does a good first month look like" (01:58) |

Meena's line in the system: "Prepared, specific, knows what interns do here.
Move to the DSA round." The questions cost Anu two and a half minutes and gave
her an exact plan for the next month, including the one round where she must
practise with an AI assistant and still explain every line.

### 8. How to prepare: the map of this track

Every mock round type has a lesson. Use this map when a recruiter tells you
your stages:

| Mock round (`/mock-interview <name>`) | Lesson in this track | Builds on |
|---|---|---|
| rapid-fire | [Screens and the rapid-fire round](/lessons/ir-screening-rapid-fire) | basics of every track |
| dsa-oa | [The online assessment](/lessons/ir-online-assessment), [The live DSA round](/lessons/ir-dsa-live-coding) | [Big-O](/lessons/dsa-big-o), [Patterns cheat sheet and timed OA](/lessons/dsa-patterns) |
| machine-coding | [The machine coding round](/lessons/ir-machine-coding) | [Machine coding: LRU cache and rate limiter](/lessons/dsa-machine-coding) |
| bug-squash, integration | [Bug squash and integration rounds](/lessons/ir-bug-squash-integration) | [Bug squash: debug an existing C++ codebase](/lessons/dsa-bug-squash) |
| code-review | [The code-review round](/lessons/ir-ai-code-review) | |
| scripting | [The scripting round](/lessons/ir-scripting-round) | [Text tools](/lessons/linux-text-tools) |
| break-fix | [The live break-fix round](/lessons/ir-break-fix-round) | [Troubleshooting a slow or broken server](/lessons/linux-troubleshooting) |
| incident | [The incident round](/lessons/ir-incident-round) | [Capstone: incident drill](/lessons/linux-incident-drill) |
| nalsd | [System design and NALSD rounds](/lessons/ir-system-design-round) | [Back-of-envelope estimation](/lessons/sd-estimation) |
| defend-project | [The project deep-dive](/lessons/ir-project-deep-dive) | your own project |
| behavioral | [The behavioural round](/lessons/ir-behavioral-star) | |

Rounds without their own mock type: the SQL round
([The SQL round](/lessons/ir-sql-round)) and the networking deep-dive
([The networking deep-dive round](/lessons/ir-networking-deep-dive)). HR and
the offer: [HR rounds, offers and negotiation](/lessons/ir-hr-offer). The
whole loop at once: [Capstone: a full mock loop](/lessons/ir-full-loop-mock).

A routine for every new application:
1. Write the pipeline (stages in order, type, length, mode) from the post and
   the recruiter's answers, like Ravi's notes above.
2. Mark the rounds your target role weights High in the emphasis table.
3. For each round, run its mock once early to find your level:
   `/mock-interview break-fix no-ai`, `/mock-interview scripting no-ai`.
4. Drill the weakest first, then run the mock again a week later.
5. Read the next lesson before your first mock, so you know how you will be
   scored.

## Do it
Open the lab: three job posts (a TiffinBox SRE intern, a Kaveri Cloud DevOps
engineer, a CampusCart backend SDE from a campus drive). Write each pipeline
in order, answer questions about rounds, hours and days from the posts, and
write a prep plan with the mock commands you would run.

## Check yourself
Take the quiz: the stages in order, what each one judges, the three roads,
the role emphasis table, and which company facts are small samples.

## Interview angle
Interviewers like candidates who know the process. Asking "what are the next
stages, is AI allowed, how long is each round?" in your recruiter screen
reads as preparation, not nerves. And when a hiring manager asks "why SRE and
not backend?", knowing that SRE loops weight troubleshooting, incidents and
design with numbers lets you answer with something real: you chose the role
whose rounds match the work you like.
