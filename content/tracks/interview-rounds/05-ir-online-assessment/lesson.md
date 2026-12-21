---
id: ir-online-assessment
title: The online assessment (OA) - timed problems, hidden tests and partial marks
track: interview-rounds
level: 1
minutes: 60
prerequisites: [ir-screening-rapid-fire, dsa-big-o]
skills: [round-oa-time-plan, round-constraint-reading, round-partial-credit, round-oa-proctoring]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
For most Indian campus drives and many big-company processes, the online
assessment (OA) is the gate: a timed test with coding problems, checked by
hidden tests, with no human watching how you think. Thousands sit it; a small
fraction move on. It is the one round where a perfect idea is worth zero if it
does not compile in time, and a slow but correct program can still bank half
the marks. The OA rewards a plan more than raw talent: read everything first,
let the constraints pick the algorithm, bank partial marks early, and keep
minutes for edge cases.

## Picture
![diagram](diagram.d2)

Top: the 90-minute time plan for two problems. Middle: the table that turns
the size limit n into the complexity you need. Bottom: the kinds of hidden
tests every submission meets, each worth its own marks.

## 💡 Understand it simply

🏠 **Real-life picture.** An OA is a **practical exam with sealed envelopes**.
The question paper shows two sample envelopes with input and the right
output. But your marks come from ten sealed envelopes the examiner opens
later: some normal, one with a single item, one with huge numbers, one so big
that a slow method is still running when the bell rings. Each envelope you
get right is marks in your pocket. The examiner keeps your best attempt per
question. You cannot ask anyone anything, and a camera watches you.

- OA = the practical exam (timed, alone, machine-checked)
- problem statement = the question paper
- constraints = the size of the box printed on the paper ("n <= 2 * 10^5"); it tells you how fast your method must be
- sample tests = the two envelopes you can open (visible)
- hidden tests = the sealed envelopes that decide your marks
- partial marks = marks per envelope, not per question
- TLE (time limit exceeded) = the bell rang before your method finished one envelope
- brute force = the slow, obviously correct method; it opens the small envelopes
- proctoring = the camera, the tab-switch log, the invigilator in the centre
- submit = hand in an attempt; on many platforms your best attempt counts

What the judge says back, and what it means for your marks:

```
verdict                     meaning                                       what to do
--------------------------  --------------------------------------------  --------------------------------------------
Accepted                    output matched, inside the time limit         bank it, move on
Wrong Answer                output differs on that test                   think edge cases: n = 1, all equal, overflow
Time Limit Exceeded (TLE)   too slow for that test (often the big ones)   read the constraints again: you need a lower O()
Runtime Error               crashed: out-of-range index, stack overflow,  check array sizes, recursion depth, division by 0
                            division by zero
Compile Error               no test ran at all: 0 marks                   compile locally before every submit
partial (e.g. 6/10)         some tests right: marks for those only        bank it first, improve after
```

🎬 **What happens in the round, step by step.** Anu's 90-minute OA, two
problems: P1 easy (5 hidden tests, 10 marks each = 50), P2 medium (10 tests,
10 marks each = 100). The right column is the state after each event.

```
[mm:ss] what happened                                     state after it (P1 | P2 | marks banked | time left)
------------------------------------------------------    -----------------------------------------------------
[00:00] starts; opens P1 only, skips P2 for now           P1 0/5 | P2 not read | 0   | 90 min
[03:00] starts coding two nested loops for P1             no constraint check yet  | 87
        (did not read "n <= 2 * 10^5")
[15:00] samples pass; submits                             P1 3/5 (2 x TLE) | 30     | 75
[17:00] NOW reads constraints: n^2 = 4 * 10^10, too       P1 3/5 | 30               | 73
        slow; rewrites with an unordered_map
[27:00] submits                                           P1 4/5 (test 5 Wrong Answer) | 40 | 63
[30:00] hunts the wrong answer for 10 minutes; thinks     P1 4/5 | 40               | 60
        the map is broken (it is the int count overflowing)
[40:00] gives up on it; opens P2 for the first time       P2 0/10 | 40              | 50
[42:00] reads P2; idea: binary search on the answer,      P2 0/10 | 40              | 48
        unsure about the bounds
[50:00] writes a brute force; samples pass;               P2 0/10 (NOT submitted) | 40 | 40
        does NOT submit ("I'll submit the real one")
[55:00] starts the binary search version                  P2 0/10 | 40              | 35
[70:00] compile errors in a lambda                        P2 0/10 | 40              | 20
[78:00] still not compiling; brute force still unsent     P2 0/10 | 40              | 12
[88:00] compiles; no time left to test it                 P2 0/10 | 40              | 2
[89:30] submits untested binary search                    P2 7/10 (3 Wrong Answer) | 110 | 0:30
[90:00] TIME UP                                           FINAL: P1 40 + P2 70 = 110 of 150
```

What if Anu had read both problems and the constraints in the first 5
minutes, submitted the brute force at 50:00 (6/10 = 60 banked) and spent 2
minutes changing her int count to long long? She would have had 50 + 60 = 110
banked by minute 55, with 35 minutes left to try the fast P2 safely, instead
of reaching 110 with 30 seconds to spare on a lucky untested submit.

## Learn

### 1. Where you meet this round

- **TCS NQT, India's mass recruiter test.** It is held in-centre only, at TCS
  iON centres: 190 minutes in total, a Foundation part (numerical, verbal and
  reasoning, 75 minutes) and an Advanced part (advanced quant and reasoning
  25 minutes, plus **advanced coding 90 minutes**). You need the Advanced part
  for the Digital band (7.1-7.7 LPA for UG) and the Prime band (9.1-9.7 LPA
  for UG); after the test comes a skill-based interview. The 2026 tests ran
  from 10 March 2026 (tcs.com NQT page, read 2026-12).

  ```
  TCS NQT (in-centre, 190 min)
    Foundation   numerical + verbal + reasoning        75 min   needed for every band
    Advanced     advanced quant + reasoning             25 min   needed for Digital / Prime
                 advanced coding                        90 min
  ```

- **Product companies.** One candidate report from a Flipkart SDE-2 offline
  drive in January 2026 describes a 2-hour OA with 2 medium problems (a graph
  one and a trie one) before machine coding (LeetCode Discuss, Jan 2026; one
  report, a small sample).
- **Why OAs moved back into rooms.** Infosys postponed online tests for more
  than 20,000 applicants (Specialist Programmer, Digital Specialist Engineer)
  after impersonation and malpractice, and added verification controls
  (People Matters, 2026-06-09). IIT placement test venues use biometric entry,
  restricted Wi-Fi, and proctoring with motion sensing and tab-switch
  detection (Mint, 2025-11-27). A 2026 article reports a shift back to
  offline and pen-and-paper tests on campus, but with unnamed sources and no
  data (CareerIndia, 2026-11-18): treat that as weak.

For DSA, the OA is the gate on the campus route: no OA score, no interview.

### 2. What it tests and how it is scored

There are two layers of scoring.

**The machine layer.** Each problem has hidden tests: samples, edge cases
(n = 1, all equal, no answer), overflow cases (answers past the int limit of
about 2.1 * 10^9) and worst-case sizes (where an O(n^2) solution times out).
Each passed test gives marks. Platforms differ on whether your best or your
last submission counts; read the instructions on the first screen.

**The human layer.** Your code is often read later, and the learner kit scores
an OA with the `dsa-oa` rubric:

| Dimension | 1 looks like | 4 looks like |
|---|---|---|
| correctness | fails the samples | passes all hidden tests including edge cases |
| complexity | brute force that times out, cannot state O() | optimal or near, states time and space and why |
| edge cases | none considered | lists empty, one, negative, overflow, duplicates before coding |
| code quality | unreadable, global mess | clear names, small functions, idiomatic C++ (vector, long long, const&) |
| time management | stuck on one problem to the end | attempts both, banks partial credit, stops to test |
| communication (live only) | silent | states approach, checks with the interviewer |

In an OA nobody listens, so communication is `n/a`, not 1. The scale is 1-4,
overall is the mean of the scored dimensions, pass needs overall >= 3.0 with
no dimension at 1, borderline needs >= 2.5.

### 3. How the round runs, minute by minute

The kit's default plan for two problems in 90 minutes:

```
00-05   read BOTH problems, write the constraints and the target O() next to each
05-45   problem 1 (usually the easier one): code, run samples, add your own edge tests, submit
45-85   problem 2: brute force first and submit it, then the faster idea, then resubmit
85-90   edge cases, re-read the statements, final submits
```

Many people give the easy problem less (25-30 minutes) and the hard one more;
that is fine as long as you decide it at minute 5, not at minute 60.

**Reading constraints to pick the complexity.** A judge does very roughly
10^8 simple steps per second. Put the largest n into your idea's O() and
compare:

```
largest n       what fits in ~1-2 s           example
-------------   ---------------------------   ---------------------------------------------
n <= 20         O(2^n), O(2^n * n)            try every subset
n <= 500        O(n^3)                         three nested loops
n <= 5000       O(n^2)                         every pair
n <= 10^5..10^6 O(n log n) or O(n)            sort + scan, hash map, two pointers, binary search
n <= 10^18      O(log n) or a formula          binary search on the answer, math
```

So: n <= 10^5 means O(n log n) or better. Worked example: n = 2 * 10^5 and an
"every pair" loop is about n^2 = 4 * 10^10 steps, so 400 seconds: Time Limit
Exceeded on every big test. Values matter too: 2 * 10^5 values up to 10^9
add up to 2 * 10^14, so sums and counts need `long long`.

**When to submit a brute force.** Almost always, if you have one and the real
idea is not ready: a correct slow program passes the small tests (often 40-60%
of the marks) and costs you 5-10 minutes. Submit it, keep a copy, then work on
the fast version in a new file. On a "best submission counts" platform you
cannot lose those marks; on a "last submission counts" platform, only resubmit
when the new version passes at least the samples and your own edge tests.

### 4. In No-AI mode

Every real OA is No-AI. In-centre tests (TCS NQT) make anything else
impossible; online ones are proctored: webcam, screen and tab-switch logs,
sometimes a locked browser. Practical rules:
- One window: the test. No second screen, no phone, no "quick look" at
  documentation unless the platform provides it.
- Type your own code. Large blocks that appear at once look like paste and
  are flagged.
- Keep a scratch file or paper for the plan: constraints, target O(), edge
  cases. It is allowed and it is what keeps you calm.
- Compile and run samples locally (or with the "run" button) before every
  submit. A Compile Error gives 0 marks on every test.

### 5. In AI-pair mode

Real OAs ban AI, so AI-pair is **practice only** here. It is still useful after
a No-AI attempt: run `/mock-interview dsa-oa ai-pair` on a problem you already
tried alone, and use the assistant like a strict teammate. Ask it to generate
edge-case tests from the constraints, to review your complexity claim, or to
explain a failing test. You are scored on how you break the problem down, what
you ask, and whether you check what it gives you. Never let AI-pair practice
replace No-AI practice: the kit only raises a skill to level 4
(interview-ready) from a No-AI mock.

### 6. Common failure patterns

1. **Coding before reading the constraints.** Looks like: a nested loop for
   n = 2 * 10^5. Costs: every large test times out. Fix: write "n = ..., so
   O(...)" in your scratch file before the first line of code.
2. **Never opening problem 2.** Looks like: 70 minutes on problem 1. Costs:
   the easy marks of problem 2 (its small tests) are never collected. Fix:
   read both at minute 0-5 and set a hard switch time.
3. **Holding back the brute force.** Looks like: a working slow solution sits
   unsubmitted while you chase the fast one. Costs: 40-60% of a problem, if
   time runs out. Fix: submit it the moment the samples pass.
4. **int overflow.** Looks like: everything passes except one big test, Wrong
   Answer. Costs: one or more tests, and often 10+ minutes of confused
   debugging. Fix: `long long` for every count, sum and product by default.
5. **Debugging by staring.** Looks like: re-reading the same code for 10
   minutes. Costs: time. Fix: write a tiny test that targets one edge case
   (n = 1, all equal, maximum values) and run it.
6. **Untested last-second submits.** Costs: on "last submission counts"
   platforms, a broken last submit replaces a good one. Fix: stop coding at
   minute 85; only resubmit what passes your own tests.

### 7. A full worked round

Ravi's practice OA (TCS NQT-style coding section, 90 minutes, No-AI).
P1 "Attendance shortage": n students, each with `attended` out of `C` classes;
print how many are below 75%. n <= 10^5, C <= 10^9. P2 "Platforms at Chennai
Central": n trains with arrival and departure times in one day (0000-2359);
print the minimum number of platforms so no train waits. A platform freed at
time t can take a train arriving at t + 1, not at t. n <= 2 * 10^5.
`I:` lines are the platform; `C:` lines are Ravi's own notes, typed in his
scratch file as he goes.

```
[00:00] I: Test started. 2 problems, 90 minutes. Webcam on; tab switches are logged.
[00:01] C: P1 read. n <= 10^5 -> O(n). attended * 100 can be 10^11 -> long long.
        Compare attended * 100 < 75 * C in integers, no double (0.75 rounding traps).
[00:03] C: P2 read. n <= 2 * 10^5 -> every pair is 4 * 10^10: too slow.
        Sort arrivals and departures, sweep: O(n log n). Edge: same minute counts as overlap.
[00:05] C: Plan: P1 done by 20, P2 brute by 30, real P2 by 70, buffer 70-90.
[00:06] C: (codes P1)
[00:13] C: Samples pass. My tests: n = 1; attended = 0; exactly 75% (3 of 4) -> not short.
[00:16] I: P1 submitted: 10/10 tests passed.
[00:17] C: P2 brute: for each train, count trains overlapping its arrival minute; max. O(n^2).
[00:25] I: P2 submitted: 6/10 passed, 4 Time Limit Exceeded.          (60% banked)
[00:26] C: (codes sort + two pointers, keeps brute in p2_brute.cpp)
[00:41] C: Sample 2 gives 2, expected 3. Trains 0900-0910 and 0910-0920 overlap at 0910.
        I free the platform first on a tie. Fix: if arr[i] <= dep[j], new platform.
[00:47] I: P2 submitted: 9/10 passed, 1 Wrong Answer.
[00:48] C: What is special? n = 1 fine; all same time fine. Midnight! I used 0 as
        "no train" in my loop. A train at 0000 is real. Custom test: 1 train 0000-0005 -> 1.
[00:55] C: Got 0. Removed the sentinel, loop on indexes instead.
[00:58] I: P2 submitted: 10/10 tests passed.
[01:00] C: Buffer: re-read both statements, re-ran all my tests. Nothing else.
[01:12] I: Test ended by candidate. Final: P1 10/10, P2 10/10.
```

The state at key moments: banked 50% of the total by 00:25 (P1 full + P2
brute), 95% by 00:47, 100% by 00:58, with 32 minutes unused.

| Dimension | Score | Evidence |
|---|---|---|
| correctness | 4 | final 10/10 on both (00:16, 00:58) |
| complexity | 4 | "n <= 10^5 -> O(n)" and "every pair 4 * 10^10, sort + sweep O(n log n)" before coding (00:01, 00:03) |
| edge cases | 3 | exactly-75% and n = 1 listed before coding (00:13); the midnight train found only after a failed submit (00:48) |
| code quality | 3 | long long and integer comparison (00:01); a 0 sentinel hack he had to remove (00:55) |
| time management | 4 | brute banked at 00:25, done at 00:58 with a buffer |
| communication | n/a | OA, nobody listens |

Overall (4 + 4 + 3 + 3 + 4) / 5 = 3.6 / 4 -> score 87 -> pass. Weak spot: edge
cases at the boundaries of the value range (0000, 2359), not only of n.

### 8. How to prepare

The OA draws on the DSA track, plus speed:
- [Big-O: how fast is fast enough](/lessons/dsa-big-o) for reading constraints
- [Patterns cheat sheet and timed OA](/lessons/dsa-patterns) for picking the pattern under time
- [Hashing and unordered_map](/lessons/dsa-hashing), [Sorting](/lessons/dsa-sorting),
  [Two pointers](/lessons/dsa-two-pointers), [Binary search](/lessons/dsa-binary-search)
  (including binary search on the answer)
- [Arrays and vectors](/lessons/dsa-arrays) and [How programs use memory](/lessons/dsa-memory)
  for overflow and sizes
- [Graphs: BFS and DFS](/lessons/dsa-graphs) for the graph problems product OAs like

Practice routine:
1. Once a week, a full 90-minute two-problem set, timer on, No-AI, with the
   plan written at minute 5.
2. For every problem: brute force first, submit, then optimise. Make it a
   habit so you do it under stress.
3. Keep an "edge case list" file and read it before every submit: n = 1,
   all equal, maximum values, negative values, the boundaries of the value
   range (0, midnight, 10^9).
4. Run `/mock-interview dsa-oa no-ai` (add `tcs-nqt` or `flipkart` as the
   style). AI-pair (`/mock-interview dsa-oa ai-pair`) only after a No-AI try.

## Do it
Open the lab: plan a 90-minute OA from the constraints, solve an easy problem
in C++ against hidden tests with overflow and worst-case sizes, bank a brute
force for the medium one, then make it fast, and finally do the partial-marks
math for Anu at minute 78.

## Check yourself
Take the quiz: constraints to complexity, judge verdicts, when to submit a
brute force, the TCS NQT structure, and expected-marks decisions.

## Interview angle
OA results are often the only thing the next interviewer sees about your DSA,
and some companies ask you about your OA code in the next round. Be ready to
say why you chose your approach ("n was 2 * 10^5, so pairs were out"), what
your brute force was, and which edge case cost you a submit.
