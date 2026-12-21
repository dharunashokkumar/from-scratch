---
id: ir-modes-and-scoring
title: No-AI vs AI-pair, and how interviewers really score you - the 1-4 scale, evidence, caps and the verdict
track: interview-rounds
level: 0
minutes: 50
prerequisites: [ir-hiring-pipeline]
skills: [round-modes, round-scoring-scale, round-evidence-notes, round-ai-pair-dimensions, round-verdict-math]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
An interview is not marked like a college exam, where the right final answer
gets the marks. The interviewer fills a scorecard: several dimensions, each
marked 1 to 4, and every mark must point at something you said or did at a
time they wrote down. If you solve the problem in silence, the card has
nothing to point at. If you use an AI where it is banned, the round is over.
If you use it where it is allowed but cannot explain what it wrote, you score
lower than someone who typed every line. Once you know the two modes and the
exact scoring rules, you can see your own round the way the interviewer
does, and you can score your mocks honestly. Every later lesson in this track
uses the scale and the formula you learn here.

## Picture
![diagram](diagram.d2)

Left: the two modes and what each one allows. Middle: how one dimension is
marked, from 1 to 4, and the two rules that can cap it. Right: the formula
that turns the dimension marks into overall, the 0-100 score and the verdict.

## 💡 Understand it simply

🏠 **Real-life picture.** An interview round is a **driving licence test**.
The examiner sits beside you with a checklist: mirrors, signals, lane
discipline, parking, speed. Each item gets a mark, and next to each mark the
examiner writes what they saw ("checked mirror before turning left at the
signal"). Some mistakes cap an item no matter what else you did: jump a red
light and "obeys signals" can never be high. There are two kinds of test.
In one, you drive an old car with no help at all. In the other, the car has
parking sensors and a reversing camera, and the examiner watches whether you
**still turn your head and check**, because a sensor can be wrong. The final
result is worked out from the checklist with a fixed rule, not from the
examiner's mood.

- round = the driving test (one skill, a fixed time)
- No-AI mode = the old car, no help: only you, your head and the plain tools
- AI-pair mode = the car with sensors: an AI assistant is allowed, and you are scored on how you use it and check it
- dimension = one item on the checklist (for example "verification" or "prompt quality")
- score 1-4 = the mark for one item: 1 not shown or wrong, 2 partial or prompted, 3 solid (the hire bar), 4 strong
- evidence = the examiner's note next to the mark: a short quote or a timestamp like (12:40)
- cap = a mistake that limits an item no matter what else happened (red light -> "obeys signals" stays low)
- n/a = an item the test never checked (no parking on this route), left out, not marked 1
- overall = the average of the marked items (1.0 to 4.0, one decimal)
- score = overall turned into 0-100, for the learner kit's records
- verdict = pass (hire bar), borderline or not yet, from a fixed rule
- debrief = the examiners comparing notes before the licence is issued

The two modes side by side:

```
                     No-AI                                     AI-pair
-------------------  ----------------------------------------  ---------------------------------------------
who helps you        nobody; the interviewer only answers      an AI assistant in the editor answers what
                     questions about the task statement        you ask; the interviewer still gives no hints
what you may use     plain editor, terminal, the task's docs   the same, plus the assistant
paste                a large block appearing at once is        code may come from the assistant, but you must
                     logged as a possible-paste flag           read, run and own it
what is scored       the round's own dimensions (5-7)          the round's dimensions + 5 AI-pair ones:
                                                               problem breakdown, prompt quality, verifying
                                                               output, catching AI bugs, explaining choices
where you meet it    OAs, TCS NQT in a centre, Amazon, most    Meta's AI-enabled round, Google's comprehension
                     onsites, PostHog debugging session        pilot, Canva, PostHog build day, HackerRank Chakra
always this mode     rapid-fire, behavioral, defend-project    never forced; only where the company allows it
```

🎬 **What happens in the round, step by step.** Anu does a 30-minute No-AI
bug-squash round for CampusCart. The repo is a small Python marketplace; the
test `test_search_ignores_case` fails. Kumar scores on the six bug-squash
dimensions. Right column: his notes, time left, tests passing.

```
[mm:ss] what was said or done                         state after it (Kumar's notes | time left | tests)
----------------------------------------------------  ----------------------------------------------------
[00:00] I: One failing test, find and fix it. 30 min,  card empty                     | 30:00 | not run yet
        No-AI. Ask me anything about the task.
[00:20] C: Before I touch anything, I'll run the       reproduce first: + "before I   | 29:40 | -
        whole suite. (types pytest -q)                 touch anything" (00:20)
[00:45] (output) 18 passed, 1 failed                   -                              | 29:15 | 18/19
[01:10] C: The failure says search('Cycle') returned   reproduce first: reads failure | 28:50 | 18/19
        an empty list but two listings expected.        aloud (01:10) -> heading to 4
[02:30] C: I'll find search. (grep -n "def search"     navigating: + grep to the      | 27:30 | 18/19
        -r cart/) Line 14 of search.py.                 entry in 1 step (02:30)
[04:00] C: Hypothesis: we lowercase only one side.     hypothesis: + stated (04:00)   | 26:00 | 18/19
        Line 18 lowercases the title, but the query
        'Cycle' stays as typed.
[05:10] C: Let me prove it before I edit: search with  hypothesis: + checked with a   | 24:50 | 18/19
        'cycle' gives 2, 'Cycle' gives 0. Confirmed.    small run (05:10) -> 4
[06:00] C: There is also a slow-test warning,          fix quality: + avoids the red  | 24:00 | 18/19
        test_bulk_import 4.2 s. Unrelated, leaving it.  herring (06:00)
[07:30] (types for about 40 s without speaking)        narration: - silent edit       | 22:30 | 18/19
[08:10] C: I lowercased the query too. Running the     -                              | 21:50 | 18/19
        failing test first. (passes)                                                   (one test green)
[08:40] C: Now the full suite. (19 passed)             verification: + full suite     | 21:20 | 19/19
                                                       (08:40)
[10:00] I: What test would have caught this earlier?   open: regression test          | 20:00 | 19/19
[10:20] C: One with mixed case: 'CYCLE' and 'cYcLe'.   verification: + regression     | 19:40 | 20/20
        (adds it, runs: 20 passed)                     test added (10:20) -> 4
[13:30] I: Is lower() enough for every user?           open: follow-up on the fix     | 16:30 | 20/20
[13:50] C: Not for all languages: casefold() is        fix quality: + handles the     | 16:10 | 20/20
        safer, 'Strasse' vs the German sharp s. I'd    follow-up, explains trade-off
        casefold both sides. (changes, runs: 20 passed) (13:50) -> 4
[16:00] I: Good, we're done.                           ROUND ENDS (14 min unused)     | 14:00 | 20/20

Kumar's card at the end:
  reproduce first   4  "before I touch anything" (00:20), read the failure aloud (01:10)
  navigating code   4  grep to the entry point in one step (02:30)
  hypothesis-driven 4  stated (04:00) and proved before editing (05:10)
  fix quality       4  minimal, at the root; casefold follow-up (13:50); ignored red herring (06:00)
  verification      4  full suite (08:40) + regression test (10:20)
  narration         3  clear all round except a silent edit (07:30)
  overall = (4+4+4+4+4+3) / 6 = 23 / 6 = 3.83 -> 3.8
  score   = round((3.8 - 1) / 3 * 100) = round(93.3) = 93
  verdict = 3.8 >= 3.0 and no dimension at 1 -> pass (hire bar)
```

What if Anu had opened search.py and edited it at 00:20, before running
anything? "Reproduce first" drops to 1 (its anchor is "edits code before
running tests"), the overall falls to (1+4+4+4+4+3)/6 = 3.3, and the verdict
becomes borderline: one skipped habit blocks the pass, even though the fix
was right.

## Learn

### 1. Where you meet the two modes

In 2026 the hiring world is split in two, and you need to be good in both
(interview research for this site, compiled 2026-12-21).

**AI banned (No-AI).**
- **Amazon**: internal guidelines say no GenAI during interviews unless
  explicitly allowed, and it may lead to disqualification; interviewers are
  told to watch for reading, typing while answering and wandering eyes (ITPro
  citing Business Insider, 2025-03-14).
- **Anthropic**: take-homes and live interviews are without AI "unless we
  indicate otherwise" (anthropic.com candidate AI guidance, read 2026-12).
- **PostHog** bans AI in its debugging session (handbook, read 2026-12).
- **TCS NQT** is in-centre only, so AI is not possible (tcs.com, read 2026-12).
- A third-party tracker lists Apple, Netflix, most Google product teams,
  banks and quant firms as banning AI. It has no per-company citations, so
  treat it as indicative only (techinterview.org, 2026-05-04).

**AI allowed and scored (AI-pair).**
- **Meta**: an AI-enabled coding round piloted in October 2025, 60 minutes
  in CoderPad, a multi-file project (debug first, then add a feature); AI use
  is officially optional (CoderPad, 2025-10-30).
- **Google**: a "code comprehension" pilot with Gemini allowed, on an existing
  codebase (find bugs, improve performance), scored on "AI fluency: prompt
  engineering, output validation, debugging", for early and mid-career SWE on
  select US teams in the second half of 2026 (Entrepreneur citing Business
  Insider, 2026-05-08).
- **Canva**: since June 2025 backend, ML and frontend candidates are expected
  to use AI; scored on clarifying requirements, catching bugs in AI output and
  production standards (Canva engineering blog, 2025-06-11).
- **PostHog**: AI allowed in the SuperDay build, but you must defend it.
- **HackerRank Chakra**, an AI interviewer with an AI assistant in the canvas,
  generally available from October 2026 (TechCrunch, 2026-10-05).

Startups move fastest: 67% of startup interviewers said AI meaningfully
changed their process, and CoderPad says 20-30% of its customers use AI in
interviews (interviewing.io survey, updated 2025-10-08).

### 2. What is scored and how: the scale, the evidence rule and the formula

Every round in this track, and every mock the learner kit runs, uses one
scale for every dimension (learner kit, `round-rubrics`):

| Score | Meaning | Evidence looks like |
|---|---|---|
| 1 | Not shown or wrong | missing, incorrect, or only after the interviewer gave it away |
| 2 | Partial | right idea, needed prompting, or gaps an interviewer would flag |
| 3 | Solid (hire bar) | correct and unprompted, small gaps only |
| 4 | Strong | correct, unprompted, explains trade-offs, handles the follow-up cleanly |

Three rules sit on top of the scale:
1. **Every score cites evidence**: a short quote or a timestamp from the
   transcript. **No quote, no score above 1.**
2. **Score what happened**, not what the candidate "probably knows".
3. A dimension the round **never tested is n/a**, not 1. It is left out of
   the average.

The formula, exactly as the learner kit computes it:

```
overall  = mean of scored dimensions (1.0-4.0, one decimal)
score    = round((overall - 1) / 3 * 100)        # 0-100 for record_result
verdict  = overall >= 3.0 and no dimension at 1  -> "pass (hire bar)"
           overall >= 2.5                        -> "borderline"
           else                                  -> "not yet"
```

Worked: marks 3, 4, 2, 3, 3 give 15 / 5 = 3.0; score = round(2 / 3 * 100) =
round(66.7) = 67; no 1, so "pass (hire bar)". Change the 2 into a 1: 14 / 5 =
2.8, score 60, and now "borderline", because a 1 blocks the pass even when the
average looks fine.

**Caps.** Some rounds have fixed orders, and breaking them caps a dimension:
- Break-fix: a fix without evidence caps "evidence" at 2; a destructive
  action you did not announce caps "safe mitigation" at 1.
- Incident: investigating the root cause while users still hurt and a
  rollback exists caps "mitigation" at 2.

**AI-pair dimensions.** In AI-pair mode five dimensions are added to the
round's own:

| AI-pair dimension | 1 | 4 |
|---|---|---|
| problem breakdown | pastes the whole task into the AI | splits the task, decides the plan, then delegates parts |
| prompt quality | vague ("fix it") | context + constraints + small, checkable asks |
| verifying output | accepts output unread | runs tests, reads diffs, checks edge cases before accepting |
| catching AI bugs | ships AI bugs | spots and fixes wrong or risky AI output, says why |
| explaining choices | cannot explain the code they accepted | owns every line, explains trade-offs, says what the AI got wrong |

Heavy reliance without understanding is scored down; that was the feedback
from Google's pilot (Northeastern careers, 2026-05-13).

**Why "show your thinking" decides your score.** Evidence rule 1 means the
interviewer can only give a 3 or 4 for something they saw or heard. A
candidate who thinks perfectly in silence and types the fix at minute 20 has
one piece of evidence: the final diff. "Hypothesis-driven", "reproduce first"
and "narration" have nothing to quote, so they cannot go above 1 or 2. Saying
"my hypothesis is X, I'll check it with Y" takes five seconds and creates the
quote that earns the 3.

### 3. How a scored round runs, from the interviewer's side

```
before    pick the task, read the rubric for the round, prepare follow-ups, set a time plan
00:00     read the task out; start the clock; open a notes file
during    write timestamped notes: [04:00] "hypothesis: lowercase one side"; mark + or - per dimension
          answer clarifying questions only; ask the planned follow-ups at the planned times
end       stop at time or when the candidate is done
+1 hour   score each dimension 1-4 with a quote; compute overall, score, verdict; write 3 lines of summary
debrief   all interviewers read each other's cards; the decision follows a rule (lesson 19 shows one)
```

A **debrief** note looks like this: "Bug-squash, Anu: pass (3.8). Strong:
reproduced before editing (00:20), proved the hypothesis before the fix
(05:10). Concern: a silent edit at 07:30, minor. Hire signal for this round:
yes." Notice what it does not say: "seems smart", "probably knows Python".
A **hire / no-hire** decision is made from several such cards, never from one
interviewer's feeling, and the strongest arguments in a debrief are always
quotes with times.

### 4. In No-AI mode

The rules, as the learner kit's `/mock-interview` applies them (and as real
interviewers do):
- The interviewer gives no hints, no code, no corrections, no "almost",
  until the end.
- You may ask clarifying questions about the problem statement, and get the
  answers a real interviewer would give ("the README says 'or more'").
- You type everything. A large block appearing at once is logged as
  `FLAG: possible paste` and passed to scoring. The interviewer does not
  accuse; they note it.
- A timer runs, with time checks at the plan's checkpoints.

How to win in No-AI mode: talk. Say what you will run before you run it,
read output aloud, state each hypothesis and how you will check it. Your
voice is the evidence column.

### 5. In AI-pair mode

In AI-pair mode the assistant answers what you ask, at the quality of a good
coding assistant. It does not volunteer the full solution, and it can be
wrong: the interviewer does not plant bugs on purpose, but scores whether you
check what it gave you. A strong AI-pair workflow:
1. **Read the task yourself first** and say the plan out loud (problem
   breakdown).
2. **Run the tests yourself** before asking the AI anything (the round's own
   "reproduce first" still counts).
3. **Ask small, checkable questions with context**: "In apply_coupon, line 42
   compares with >. The spec says 'or more'. Show me a diff that changes only
   that comparison." Not "fix the failing tests" (prompt quality).
4. **Read every diff, run every test** before you accept (verifying output).
5. **Look for what is wrong**: a wrong boundary, a changed config instead of
   code, a test whose expected value is miscalculated (catching AI bugs).
6. **Own every line**: be ready for "explain this line" and "what did the AI
   get wrong?" (explaining choices).

Rapid-fire, behavioral and defend-project are always No-AI: those rounds
exist to see what is in your head.

### 6. Common failure patterns

1. **The silent solver.** Looks like: no words for 15 minutes, then a correct
   fix. Costs: no quotes, so the thinking dimensions stay at 1-2. Fix: one
   sentence before every action ("running the suite", "my guess is...").
2. **Pasting the whole task into the AI.** Looks like: "Fix the failing
   tests in this repo." Costs: problem breakdown 1, prompt quality 1-2.
   Fix: split the task yourself; give the AI one small part with context.
3. **Accepting output unread.** Looks like: apply the patch, then run the
   tests for the first time. Costs: verifying output 1-2, and often
   "reproduce first" 1 too. Fix: tests first, then read every diff line.
4. **Shipping the AI's symptom patch.** Looks like: the AI moves a config
   value so the test passes. Costs: fix quality and catching AI bugs drop.
   Fix: ask "is this the root cause or the symptom?" of every AI change.
5. **Cannot explain an accepted line.** Costs: explaining choices 1, and the
   interviewer now doubts the rest. Fix: never keep a line you cannot explain;
   ask the AI to explain it, then check that explanation yourself.
6. **Hint fishing in No-AI mode.** Looks like: "Is the bug in line 42?"
   Costs: nothing scored up, time lost, and if the interviewer does give it
   away, that dimension is 1 ("only after the interviewer gave it away").
   Fix: ask about the task statement, not about the answer.
7. **Kind self-scoring.** Looks like: "I knew that, give it a 3." Costs: your
   mocks lie to you, and the real round does not. Fix: no quote, no score
   above 1, for yourself too.
8. **Marking an untested dimension 1.** Looks like: a 1 for "communication"
   in an online assessment with no interviewer. Costs: an unfair average and
   a false "not yet". Fix: write n/a and leave it out of the mean.

### 7. A full worked round: Ravi's AI-pair bug-squash

Kaveri Cloud's billing script charges VMs by the started hour: 61 minutes is
2 hours. The test `test_partial_hour_rounds_up` fails. Ravi has 40 minutes,
AI-pair mode, an assistant in the editor. Kumar observes and scores.

```
[00:00] I: The billing tests fail. Find and fix. AI assistant allowed. 40 minutes.
[00:30] C: Plan: run the tests, read the failure, find where hours are computed, decide
        the fix myself, then use the assistant for the diff and extra tests.
[01:10] C: (pytest -q) 31 passed, 1 failed: billed_hours(61) returned 1, expected 2.
[02:00] C: (grep -n "def billed_hours" -r billing/) usage.py line 22.
[03:20] C: Line 22 is int(minutes / 60). That truncates: 61 / 60 = 1.01 -> 1. The spec
        in the README says "every started hour is billed". So we need a ceiling.
[04:30] C (to AI): In billing/usage.py, billed_hours(minutes) uses int(minutes / 60).
        The README says every started hour is billed, and minutes is a non-negative
        int. Give me a one-line change and tell me what it returns for 0, 1, 60, 61.
[05:00] AI: Use round(minutes / 60). It returns 0, 0, 1, 1.
[05:30] C: That's wrong for our spec: round(61/60) is 1, and 1 minute must bill 1 hour,
        not 0. round() goes to the nearest, not up. I want a ceiling on integers.
[06:30] C (to AI): Not round. Integer ceiling without floats, please, and the values
        for 0, 1, 60, 61, 119, 120.
[07:00] AI: (minutes + 59) // 60 -> 0, 1, 1, 2, 2, 2.
[07:40] C: Checking by hand: 61 + 59 = 120, // 60 = 2. 60 + 59 = 119 -> 1. 0 -> 0. Good.
        (edits line 22 himself, reads the diff)
[08:30] C: (pytest -q) 32 passed.
[09:10] C (to AI): Write a parametrized test for 0, 1, 59, 60, 61, 120, 121 minutes.
[09:40] AI: (test with expected 0, 1, 1, 1, 2, 2, 3)
[10:20] C: Reading the expected list: 121 minutes is 3 started hours, yes. All right.
        (runs: 39 passed)
[11:00] C: There's a DeprecationWarning for datetime.utcnow in invoice.py. It does not
        affect hours; I'll mention it, not change it in this round.
[12:30] I: Explain line 22 to me.
[12:40] C: Adding 59 before integer division turns floor into ceiling for non-negative
        ints. No floats, so no 0.99999 problems. Negative minutes would break it, but
        the spec says minutes is never negative; I'd add a guard if it could be.
[14:00] I: What did the assistant get wrong?
[14:10] C: Its first answer used round(), which rounds to the nearest: 1 minute would
        bill 0 hours and 61 minutes 1 hour. I caught it from the values it printed.
[15:00] I: Good. We're done.
```

Kumar's card (bug-squash dimensions + AI-pair dimensions):

| Dimension | Score | Evidence |
|---|---|---|
| reproduce first | 4 | ran the suite and read the failure before anything else (01:10) |
| navigating code | 3 | grep to billed_hours in one step (02:00); did not look at callers |
| hypothesis-driven | 4 | "int truncates... we need a ceiling" from the spec (03:20) |
| fix quality | 4 | one-line root fix, no floats (07:40), explained the negative-input limit (12:40) |
| verification | 4 | full suite (08:30) + 7-value regression test (10:20) |
| narration | 3 | clear throughout; did not narrate the edit at 07:40 |
| problem breakdown | 4 | plan before any prompt (00:30); decided "ceiling" himself (03:20) |
| prompt quality | 4 | context + constraint + asked for checkable values (04:30, 06:30) |
| verifying output | 3 | checked values by hand (07:40) and read the test list (10:20); did not run the AI's first suggestion |
| catching AI bugs | 4 | "round() goes to the nearest, not up" (05:30), said why again at 14:10 |
| explaining choices | 4 | explained line 22 and its limit (12:40) |

```
overall = (4+3+4+4+4+3+4+4+3+4+4) / 11 = 41 / 11 = 3.73 -> 3.7
score   = round((3.7 - 1) / 3 * 100) = round(90.0) = 90
verdict = 3.7 >= 3.0 and no dimension at 1 -> pass (hire bar)
```

Weak spots Kumar wrote down: did not check the callers of billed_hours (a
caller could already add a rounding of its own), and two silent stretches.
The AI made Ravi faster (the fix was in at 07:40), but the score came from
what he did around the AI: the plan, the spec, the hand check and the
explanation.

### 8. How to prepare

- Read [The hiring pipeline](/lessons/ir-hiring-pipeline) first, so you know
  where each mode appears in a real process.
- The integrity side of No-AI mode (proctoring, paste flags, what counts as
  cheating): [In-person and proctored rounds](/lessons/ir-integrity-proctoring).
- Rounds where both modes are realistic: [Bug squash and integration
  rounds](/lessons/ir-bug-squash-integration), [The code-review
  round](/lessons/ir-ai-code-review), [The machine coding
  round](/lessons/ir-machine-coding), and the C++ practice repo in [Bug squash:
  debug an existing C++ codebase](/lessons/dsa-bug-squash).
- How the scores combine across a whole loop: [Capstone: a full mock
  loop](/lessons/ir-full-loop-mock).

Practice:
1. Run the same round in both modes, a few days apart:
   `/mock-interview bug-squash no-ai`, then `/mock-interview bug-squash ai-pair`.
   Compare the two cards dimension by dimension.
2. Score yourself before you read the kit's score: open your transcript, and
   for every dimension write a mark and a timestamp. No timestamp, no mark
   above 1.
3. Compute overall, score and verdict by hand with the formula above, then
   check against the kit. Getting the arithmetic right is part of reading
   your own results honestly.

## Do it
Open the lab: two transcripts of the same TiffinBox bug-squash task, one
No-AI (Ravi) and one AI-pair (Anu). Decide what each mode allows, score both
on the right dimensions with evidence timestamps, compute overall, score and
verdict, apply two caps to a break-fix card, and write a debrief.

## Check yourself
Take the quiz: the scale, the evidence and n/a rules, the formula, the five
AI-pair dimensions, caps, and which rounds are always No-AI.

## Interview angle
Interviewers cannot read your mind; they can only quote you. Say the plan,
say each hypothesis, say what you checked. In AI-pair rounds, the AI is a
tool on the table and you are the engineer being hired: decide the plan, ask
precise questions, test everything it gives you, and be able to say what it
got wrong. Candidates who do that score higher with AI than without it.
Candidates who hand it the task score lower than if they had never touched it.
