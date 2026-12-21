---
id: ir-full-loop-mock
title: Capstone - run a full mock loop on yourself, score it like a debrief, and turn it into a drill plan
track: interview-rounds
level: 3
minutes: 90
prerequisites: [ir-modes-and-scoring, ir-break-fix-round, ir-incident-round, ir-system-design-round, ir-behavioral-star]
skills: [round-loop-planning, round-self-scoring, round-debrief-decision, round-improvement-loop]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A real onsite is not one round. It is four to six rounds in one day (or one
week), each with a different interviewer and a different card, and a debrief
that combines them. People who are fine in a single 45-minute mock fail loops
for reasons a single mock never shows: they are tired by round four, they
carry a bad round into the next one, they never practised the round the role
cares about most, or they cannot tell which of six weak spots to fix first.
This capstone puts the whole track together: you plan a full loop for a real
target role, run it on yourself with `/mock-interview`, score every round
with evidence, decide hire or no hire with a fixed rule, and turn the result
into the next two weeks of drills.

## Picture
![diagram](diagram.d2)

Top: one loop day, round by round, with the breaks between them. Middle:
each round produces its own card and overall. Bottom: the debrief applies the
decision rule, and the weakest card feeds the improvement loop (drill, then
run that round again).

## 💡 Understand it simply

🏠 **Real-life picture.** A full loop is a **decathlon**: ten athletics events
in two days. The athlete does not run one race; they sprint, throw, jump and
run long, one event after another, with short rests in between. Each event
has its own judges and its own points. At the end, the selectors look at the
whole sheet with a rule: a good total, no event where the athlete collapsed,
and real strength in the event the team needs most. A wise athlete plans the
day: warm up first, rest between events, eat at the right time, and never
lets a bad long jump ruin the javelin. After the competition the coach looks
at the sheet and says: "Your hurdles cost you most. For two weeks we drill
hurdles, then we test again."

- loop = the decathlon: all the rounds of one hiring process, back to back
- round card = the points sheet for one event: dimensions 1-4 with evidence, overall, verdict
- debrief = the selectors with the whole sheet, deciding together
- decision rule = the selectors' fixed rule: every round >= 2.0, loop mean >= 3.0, must-have round >= 3.0
- loop mean = the average of the six round overalls
- must-have round = the event the team needs most (troubleshooting for SRE, tool depth for DevOps)
- break = the rest between events; it is where you score the last round and reset
- self-scoring = being your own judge, with the same rule: no quote, no score above 1
- weak spot = the event with the lowest points, or a dimension at 1-2 that appears in several rounds
- drill = focused practice on one weak spot (`/quiz-me`, `/make-lab`, one mock round)
- improvement loop = test -> find the weakest -> drill -> test that round again

Three ways to schedule a loop, and what each one costs:

```
schedule               what it looks like                              good for                 cost / risk
---------------------  ----------------------------------------------  -----------------------  ---------------------------------
one day (real onsite)  5-6 rounds, 09:30-17:00, 15-30 min breaks,      a week before a real     tiring; that is the point: it shows
                       lunch                                           onsite                   where your energy runs out
two half days          3 rounds each morning, two days in a row        first full loop,         less fatigue signal than a real day
                                                                       college weeks
one round a day        6 rounds over one week, same time daily         learning a round type    no fatigue at all; does not test
(spread)                                                               for the first time       the day itself
```

🎬 **What happens in the loop, step by step.** Anu runs a full self-loop for
a Kaveri Cloud DevOps engineer post on a Saturday. Must-have round for
DevOps: tool depth (the rapid-fire on Kubernetes, Terraform and CI). Every
step, from the first round to the drill plan:

```
[time]  what happened                                       state after it (card | loop so far | energy, what is open)
------  --------------------------------------------------  ------------------------------------------------------------
09:30   /mock-interview rapid-fire no-ai, tool depth        -                                       | fresh
        (20 min): 16 questions on K8s, Terraform, CI
09:50   round ends; she scores it with quotes (10 min)      rapid-fire 3.5 (4,3,4,3) pass           | 1 of 6, must-have >= 3
10:00   break 15 min: water, walk, no phone                 -                                       | reset
10:15   /mock-interview scripting no-ai (45 min):           -                                       | fresh
        p95 latency per endpoint from a 1,500-line log
11:00   scored: crashed on 12 malformed lines at first      scripting 2.8 (3,3,2,3,3,3) borderline  | 2 of 6
11:10   break 15 min                                        -                                       | a bit low after the crash
11:25   /mock-interview break-fix no-ai (60 min):           -                                       | focused
        a CI runner that cannot pull images
12:25   scored: scoped first, steady, nothing above 3       break-fix 3.0 (all six at 3) pass       | 3 of 6
12:35   lunch 45 min, away from the desk                    -                                       | reset
13:20   /mock-interview incident no-ai (45 min):            -                                       | sleepy after lunch
        deploy at 13:05, 5xx rising in one region
14:05   scored: debugged a config diff for 9 min while a    incident 2.7 (3,3,2,3,3,2) borderline   | 4 of 6
        rollback existed -> mitigation capped at 2          mitigation capped at 2 (cap rule)
14:15   break 20 min                                        -                                       | tired, says so in notes
14:35   /mock-interview nalsd no-ai (60 min): artifact      -                                       | slow start
        cache for 300 engineers, with numbers
15:35   scored: good estimates, no rollout or alerting      nalsd 2.9 (3,3,3,3,3,2,3) borderline    | 5 of 6
15:45   break 15 min                                        -                                       | last push
16:00   /mock-interview behavioral no-ai (45 min):          -                                       | relaxed, stories ready
        4 STAR prompts incl. an outage she caused
16:45   scored                                              behavioral 3.7 (4,4,3,4,3,4) pass       | 6 of 6
16:55   debrief with herself, the rule on paper:            mean = (3.5+2.8+3.0+2.7+2.9+3.7)/6
        every round >= 2.0?          yes (lowest 2.7)            = 18.6 / 6 = 3.10
        loop mean >= 3.0?            yes (3.10)
        must-have (rapid-fire) >= 3? yes (3.5)              DECISION: HIRE
17:10   improvement loop: lowest card = incident 2.7,       drills: /quiz-me incident order,
        the cap came from root cause before rollback        /mock-interview incident no-ai next Saturday;
                                                            then scripting (malformed lines) the week after
```

What if Anu had skipped the cards and judged the day by feel? She would have
called it "bad" (she felt tired from 13:20) and drilled DSA, which was not even
in the loop, instead of the one habit that cost her the most: rolling back
first while users still hurt.

## Learn

### 1. Where you meet a full loop

A "loop" is every round of one process for one candidate. Real loops from
the research for this site (compiled 2026-12-21):
- **Flipkart SDE-2**, one candidate's report from an offline drive in January
  2026 (*small sample*): OA (2 hours, 2 medium: graph + trie) -> machine coding
  90 minutes in person (Buy-Now-Pay-Later in memory) -> LLD and a review of
  your own machine-coding code with a live extension -> DSA -> system design
  and the hiring manager.
- **Google SRE**: every SRE candidate takes one NALSD interview with real
  numbers, plus a separate troubleshooting round (Google, 2018;
  techinterview.org, 2026-07-18), and Google added at least one in-person
  round (Axios, 2025-08-12).
- **Meta**: the AI-enabled round piloted in October 2025 replaces one of two
  onsite coding rounds (CoderPad, 2025-10-30), so one loop can mix No-AI and
  AI-pair rounds.
- **GitLab infrastructure/SRE**: a 30-minute recruiter screen, a 90-minute
  technical interview, then hiring manager, peer and leadership interviews
  in STAR style (GitLab handbook, read 2026-12).
- **PostHog**: a one-hour technical talk on past work, then a paid full
  "SuperDay" building a small service that is too big to finish (handbook,
  read 2026-12): a loop squeezed into one long day.
- **Linear**: a paid 2-5 day work trial with a kick-off, a check-in and a
  final presentation (Linear blog, 2023-12-13): a loop spread over a week.
- **TCS NQT**: 190 minutes in one sitting at a test centre (tcs.com, read
  2026-12): the mass-recruiter version of "everything in one go".

On Indian campus drives, several technical rounds and HR are often on the
same day (as in the CampusCart drive in lesson 01's lab). So whether you
target a campus drive, a startup or a big company, you will at some point
face three or more rounds back to back.

### 2. How a loop is scored

**Each round first.** Every round gets its own card, scored exactly as in
[How rounds are scored](/lessons/ir-modes-and-scoring): dimensions 1-4 with
evidence, `overall` = mean of the scored dimensions (one decimal), `score` =
round((overall - 1) / 3 * 100), and the verdict (pass needs overall >= 3.0 and
no dimension at 1; borderline >= 2.5). Caps apply inside each round (break-fix
evidence max 2 for a fix without evidence, safe mitigation max 1 for an
unannounced destructive step; incident mitigation max 2 for root cause before
rollback). A dimension not tested is n/a.

**Then the debrief.** Real companies combine cards in different ways, and
none of their exact rules is in this track's sources. So this track uses one
simple, stated rule for every mock loop, so that your loops are comparable
from month to month:

```
HIRE     if  every round overall >= 2.0
         and loop mean (average of the round overalls, 2 decimals) >= 3.0
         and the role's must-have round overall >= 3.0
NO HIRE  otherwise (write down which part failed)
```

**The must-have round** comes from the role emphasis table (Design Gurus,
2026-11-19, candidate-report based): for **SRE**, troubleshooting is High (so
break-fix is the must-have in this track's SRE loops); for **DevOps**, tool
depth is the only High row (the tool-depth rapid-fire); for **backend**,
lesson 01 explains why DSA and machine coding are central (a reading of a few
reports, not survey data). Pick the must-have before the loop, not after you
see the scores.

Why the three parts? The minimum (>= 2.0) catches a collapse: one round
where you showed almost nothing is a real risk in the job. The mean (>= 3.0)
is "at the hire bar on average". The must-have catches the candidate who is
good at everything except the thing the team needs every day.

### 3. How the mock loop runs

**Pick the target.** One real or invented job post, the role, its rounds
(lesson 01 shows how to read them), the must-have round, and the mode of each
round.

**Book the time.** For a one-day loop, a window like 09:30-17:00, rounds in
the lengths the rubrics give (rapid-fire 15-20 min, dsa-oa 90 min as an OA
or 45 live, scripting 30-45, break-fix 45-60, incident 30-45, nalsd 60,
behavioral 30-45, defend-project 30-45, machine-coding 90), a break of at
least 15 minutes after every round, and a real lunch. Put the must-have round
where your energy is best (for most people, late morning), the rapid-fire
first as a warm-up, and the behavioral round last (stories are easier when
tired than design math).

**Run one round at a time.** `/mock-interview <round> <mode> [style]` runs
exactly one round; the learner kit refuses to start a second mock while one
is active, and saves each transcript in `mocks/`. After each round: score it
with quotes in the first 10 minutes of the break, while you still remember.
Then stand up, drink water, look away from screens. Do not reread a bad
round's transcript in the next break; it is scored, it is done.

**Debrief at the end.** Write the six overalls in one table, compute the mean,
apply the rule, and write one line per round: the best moment and the worst
moment, each with a timestamp.

### 4. In No-AI mode

Most of a loop is No-AI: real OAs, rapid-fire, behavioral and defend-project
always, and every round at a company that bans AI (Amazon may disqualify you
for GenAI use; Anthropic's live interviews are without AI unless stated). Run
your first full loop all No-AI: it is the strictest test of what you can do,
and the learner kit only lets a **No-AI** mock count toward level 4
("interview-ready") for a skill.

### 5. In AI-pair mode

If your target company has an AI-allowed round (Meta's AI-enabled coding
round, Canva's AI-assisted coding, PostHog's build day), put **one** AI-pair
round in your loop at that place, the way Meta replaces one of two coding
rounds. Realistic choices are machine-coding, bug-squash, integration,
code-review, scripting or nalsd. Score it with the five extra AI-pair
dimensions. Two rules: never more than the target really allows (a loop that
is AI-pair everywhere tests nothing about the real day), and AI-pair mocks
never raise a skill to level 4 in the learner kit.

### 6. Common failure patterns

1. **No breaks.** Looks like: six rounds back to back "to save time". Costs:
   rounds 4-6 score lower for reasons that are not skill, and you cannot tell
   which is which. Fix: 15 minutes minimum after every round, written into
   the plan.
2. **Carrying a bad round.** Looks like: the scripting round crashes and the
   next round starts with "I'm bad at this anyway". Costs: two weak cards
   instead of one. Fix: score it, close it, take the break, start the next one
   with its plan.
3. **Kind self-scoring.** Looks like: "I would have rolled back, give it a
   3." Costs: a loop that says "hire" and a real one that says "no". Fix: no
   quote, no score above 1; apply the caps; score what happened.
4. **Choosing the must-have after seeing the scores.** Costs: the rule stops
   meaning anything. Fix: write the must-have in the plan, before 09:30.
5. **Drilling strengths.** Looks like: another behavioral practice because it
   felt good. Costs: the weak card stays weak. Fix: drill the lowest card
   first; if two are close, drill the must-have one.
6. **Loop after loop, no drills in between.** Costs: the same scores every
   week. Fix: one loop, then one to two weeks of drills on the top two weak
   spots, then rerun only those rounds, then the next full loop.
7. **Only AI-pair practice.** Costs: the real No-AI onsite feels like a new
   world. Fix: first loop all No-AI; add one AI-pair round only where the
   target allows it.

### 7. A full worked loop: the debrief for Anu's day

Anu's cards are in the step-by-step trace above. Here is the key moment that
capped her incident round, then the debrief she ran with the rule, the way a
panel would (Kumar and Priya play the panel when she reviews it with them the
next week).

The incident round, from 13:20 (minutes from the start of that round):

```
[00:00] I: Alert: 5xx on the API in ap-south-1 is 8%, normal is 0.2%. Go.
[00:40] C: Is it real? I'd check the dashboard and the status page reports.
[01:10] I: Dashboard confirms: 8% 5xx in one region since 13:07.
[01:30] C: Scope: which endpoints, what share of users, any recent change?
[02:00] I: All write endpoints. About 30% of users are in that region. A deploy of
        api v2.14 finished at 13:05.
[02:30] C: Let me look at the diff of v2.14 to see what changed in the config.
[03:00] I: (shows the diff: a new connection pool setting)
[04:40] C: The pool size went from 50 to 5... and the timeout changed too...
[08:10] C: I think the pool of 5 is too small for write traffic.
[11:40] C: So, first we should roll back to v2.13 to stop the errors, then test the
        pool fix in staging.
[12:20] I: Rollback done, 5xx back to 0.2%.
[13:00] C: I'll post a status update: impact, rollback done, next update in 30 min.
...
[38:00] C: Postmortem items: a canary step for config changes, an alert on pool waits.
```

At 02:00 Anu knew three things: users were hurting, a deploy had just
finished, and a rollback existed. She investigated the diff for over nine
minutes (02:30 to 11:40) before rolling back. That is exactly the incident
cap: investigating while a known rollback exists and users hurt caps
mitigation at 2, whatever came later.

Her incident card:

| Dimension | Score | Evidence |
|---|---|---|
| confirm alert | 3 | checked the dashboard and user reports first (00:40) |
| scope impact | 3 | endpoints, users, recent change (01:30); no revenue path |
| mitigation | 2 | capped: rollback only at 11:40, a deploy and a rollback were known at 02:00 |
| investigation | 3 | correlated with the v2.14 deploy, read the diff (02:30-08:10) |
| communication | 3 | status update with next-update time (13:00); no roles named |
| follow-up | 2 | two postmortem items, no owners or metrics (38:00) |

Overall (3+3+2+3+3+2)/6 = 16/6 = 2.67 -> 2.7, score round(1.7/3*100) = 57,
borderline.

The debrief, as Anu ran it with the rule on paper:

```
[00:00] Anu: Six cards. Rapid-fire 3.5, scripting 2.8, break-fix 3.0, incident 2.7,
        nalsd 2.9, behavioral 3.7.
[00:30] Kumar: Lowest is 2.7, so every round is at least 2.0. Mean?
[00:40] Anu: 18.6 over 6 is 3.10. At the bar.
[01:00] Priya: Must-have for DevOps here is tool depth. The rapid-fire is 3.5, so yes.
[01:20] Kumar: Then the rule says hire. But I'd write the risk: incident mitigation 2,
        root cause before rollback at 02:30-11:40. On-call would show that in week one.
[02:00] Priya: And nalsd: operations was 2, no rollout plan, no alerts. Same theme:
        thinking about the change, not the users.
[02:40] Anu: So the drill is one habit: mitigate first, then investigate. Incident first,
        then the operations part of design.
[03:10] Kumar: Decision: hire, with two named risks. Re-test incident in a week.
```

Her improvement plan from it:

```
week 1   /quiz-me incident order (the fixed order: confirm -> scope -> mitigate -> investigate -> communicate)
         re-read the incident lesson's failure patterns; say "rollback first?" out loud at minute 2 of every drill
         Saturday: /mock-interview incident no-ai          target: mitigation >= 3, no cap
week 2   scripting: /make-lab round-scripting-malformed-lines (skip and count bad lines)
         nalsd: practise the last 10 minutes (rollout, monitoring, alerting) on two old prompts
         Saturday: /mock-interview scripting no-ai, then /mock-interview nalsd no-ai
week 4   the next full loop, same schedule, compare the six overalls with this one
```

The loop said "hire", and she still has a clear plan. That is the point of
scoring it: the decision tells you whether you are ready, and the lowest card
tells you what to do next either way.

### 8. How to prepare

Lessons for every round you may put in a loop:
- Screens and fundamentals: [Screens and the rapid-fire round](/lessons/ir-screening-rapid-fire),
  [The networking deep-dive round](/lessons/ir-networking-deep-dive), [The SQL round](/lessons/ir-sql-round)
- Coding: [The online assessment](/lessons/ir-online-assessment),
  [The live DSA round](/lessons/ir-dsa-live-coding),
  [The scripting round](/lessons/ir-scripting-round),
  [The machine coding round](/lessons/ir-machine-coding),
  [Bug squash and integration rounds](/lessons/ir-bug-squash-integration),
  [The code-review round](/lessons/ir-ai-code-review)
- Systems: [The live break-fix round](/lessons/ir-break-fix-round),
  [The incident round](/lessons/ir-incident-round),
  [System design and NALSD rounds](/lessons/ir-system-design-round), and from the
  other tracks [Troubleshooting a slow or broken server](/lessons/linux-troubleshooting),
  [Capstone: incident drill](/lessons/linux-incident-drill) and
  [The mock design round](/lessons/sd-mock-round)
- People: [The project deep-dive](/lessons/ir-project-deep-dive),
  [The behavioural round](/lessons/ir-behavioral-star),
  [HR rounds, offers and negotiation](/lessons/ir-hr-offer)
- The rules of the game: [The hiring pipeline](/lessons/ir-hiring-pipeline),
  [How rounds are scored](/lessons/ir-modes-and-scoring),
  [In-person and proctored rounds](/lessons/ir-integrity-proctoring)

The improvement loop with the learner kit:
1. Run the loop: one `/mock-interview <round> <mode>` per round, in your
   planned order, scored after each.
2. Read the kit's weak spots for each round (it lists three, each with a
   drill: `/quiz-me <topic>`, `/make-lab <skill>`, `/mock-interview <round>
   no-ai`).
3. Drill the lowest card first (the must-have one if two are close) for one
   to two weeks.
4. Rerun only that round, No-AI. A skill reaches level 4 (interview-ready)
   only from a No-AI mock where its questions scored >= 3 and the skill was
   at level 3 at least 7 days earlier, so spacing the rerun a week out is
   also what moves your skills map.
5. Every four to six weeks, run the next full loop and compare the six
   overalls with the last one. Finish each day with `/wrap-up`.

## Do it
Open the lab: Ravi's six round cards from a TiffinBox SRE self-loop are in
/lab/loop/. Compute each round's overall (with a cap and an n/a), the loop
mean and the decision under the rule, pick the round to drill and its
command, then plan your own loop day within a time window with real breaks,
and reflect on it after you run it.

## Check yourself
Take the quiz: the decision rule, the must-have round per role, loop
arithmetic, caps inside a loop, scheduling and breaks, and the improvement
loop.

## Interview angle
A full mock loop is the closest thing to the real day, and the habit it
builds is what interviewers notice: a candidate who stays steady in round
five, who says "rollback first" without being asked, and who can tell a
hiring manager exactly what they are working on improving ("I drilled
mitigation-first for two weeks after a mock where I debugged before rolling
back") sounds like someone who will keep getting better on the job.
