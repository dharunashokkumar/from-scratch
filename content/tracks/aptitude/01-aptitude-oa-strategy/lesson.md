---
id: aptitude-oa-strategy
title: How online assessments work and how to attack them
track: aptitude
level: 0
minutes: 40
prerequisites: []
skills: [oa-pattern, time-budgeting, negative-marking, two-pass-method, option-elimination]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Almost every campus and off-campus hiring drive in India starts with an online
assessment (OA): a timed test on a computer, usually at a test centre or under a
webcam. Mass recruiters (TCS, Infosys, Accenture, Wipro, Cognizant, Capgemini)
use it to cut tens of thousands of applicants down to a few thousand for the
interview. Product companies use a shorter OA, often a small aptitude block and
then coding. You can be a good programmer and still be filtered out here,
because the OA is not testing whether you are clever. It tests whether you can
get the most marks out of a fixed number of minutes.

This lesson is the plan you use in every other aptitude lesson: how the tests
are built, how much time one question gets (about one minute), how negative
marking changes when you should guess, and the two-pass method that stops one
hard question from eating your whole section.

## Picture
![diagram](diagram.d2)

The diagram shows the life of one question in the two-pass method: a 10-second
look, then "do now", "mark for later" or "skip", and the guessing rule at the
end that depends on the marking scheme.

## 💡 Understand it simply

🏠 **Real-life picture.** An OA section is a **mess counter with a closing
time**. The counter shuts in 12 minutes. On the counter are 10 plates (the
questions). Some plates are easy to eat (one dal and rice), some are huge
thalis. You get one point for every plate you finish. If you take a plate,
start it, and leave it messy, the mess staff cut a quarter point (negative
marking). A smart student first walks the counter, eats every small plate,
puts a spoon on the big ones to come back to, and in the last minute decides
whether to grab a plate half-eaten or leave it.

- section = one counter with its own closing time (the section timer)
- question = one plate
- +1 = a finished plate (a correct answer)
- -0.25 = the fine for a messy plate (a wrong answer)
- skip = a plate you never touch (zero, no fine)
- mark for review = a spoon left on a big plate (come back in pass 2)
- pass 1 = first walk down the counter, small plates only
- pass 2 = second walk, the big plates you marked
- elimination = throwing away the options you know are wrong before you guess
- expected value (EV) = the average points a guess earns if you made that same guess many times
- sectional cut-off = a minimum you must reach on EVERY counter, not just in total

The rules you play by:

```
rule / tool            plain meaning                                   what it changes
---------------------  ----------------------------------------------  -------------------------------------------
time per question      total seconds / number of questions             usually about 60 s; check it before you start
10-second look         read the question and the options, then decide  do now / mark / skip; never stare
pass 1                 do every question you can finish in ~60 s       banks the easy marks first
pass 2                 return to marked questions with time left       hard marks only after easy ones are safe
no negative marking    a wrong answer costs 0                          never leave a blank; guess everything
+1 / -0.25, 4 options  blind guess EV = 1/4 - 3/4 x 1/4 = +1/16        guessing is slightly positive
  one option removed   EV = 1/3 - 2/3 x 1/4 = +1/6                     guessing is clearly worth it
  two options removed  EV = 1/2 - 1/2 x 1/4 = +3/8                     always guess
+1 / -1/3, 4 options   blind guess EV = 1/4 - 3/4 x 1/3 = 0            blind guess pointless; guess only after elimination
sectional cut-off      must clear each section separately              never sacrifice a whole section for another
reading options first  options tell you how exact you must be          far-apart options -> approximate
```

🎬 **What you do, step by step.** Ravi's quant section: 10 questions, 12
minutes, +1 for correct, -0.25 for wrong, 4 options each. Clock shows time
used.

```
step                                          clock   state after it
--------------------------------------------  ------  ---------------------------------------------------
read rules: 12 min / 10 q                     0:00    budget = 72 s a question; keep 1 min at the end
PASS 1
Q1  percentage, short                         0:45    solved in 45 s           done: Q1
Q2  long data table, 4 sub-steps              1:00    10 s look -> MARK        marked: Q2
Q3  ratio, short                              1:50    solved in 50 s           done: Q1 Q3
Q4  remainder question                        2:50    solved in 60 s           done: Q1 Q3 Q4
Q5  strange wording, no idea yet              3:05    15 s look -> MARK        marked: Q2 Q5
Q6  average, short                            3:45    solved in 40 s           done: Q1 Q3 Q4 Q6
Q7  profit and loss                           4:55    solved in 70 s           done: Q1 Q3 Q4 Q6 Q7
Q8  long probability                          5:10    15 s look -> MARK        marked: Q2 Q5 Q8
Q9  speed math                                6:00    solved in 50 s           done: 6 questions
Q10 simple interest                           6:45    solved in 45 s           done: 7 questions
end of pass 1                                 6:45    done 7, marked 3, time left 5:15
PASS 2
Q2  work through the table                    8:45    solved in 2:00           done: 8 questions
Q5  re-read, cut options (b) and (d)          10:15   2 options left           not sure
Q8  rule out option (a)                       11:15   3 options left           not sure
LAST MINUTE: guess or leave?
Q5  2 options left: EV = 1/2 - 1/2 x 0.25     11:25   +0.375 > 0 -> GUESS (c)
Q8  3 options left: EV = 1/3 - 2/3 x 0.25     11:35   +0.167 > 0 -> GUESS (b)
review: every answer saved?                   12:00   section closes, 10 answered
RESULT (revealed later)
8 solved: 7 right, Q7 had a slip              ----    +7 and -0.25
Q5 guess right                                ----    +1
Q8 guess wrong                                ----    -0.25
final                                         ----    8 right, 2 wrong: 8 - 0.5 = 7.5 out of 10
```

What if Ravi had gone strictly in order and fought Q2 first? Q2 ate 2 minutes
plus panic at the very start, the clock ran out on Q9 and Q10, and Ravi lost two
easy marks to win one hard one.

## Learn

### 1. What an OA looks like in 2026

Every company names its sections differently, but almost all OAs are built
from the same blocks:

1. **Quantitative aptitude (quant, numerical ability).** Percentages, ratio,
   profit and loss, time and work, speed, number system, probability. This
   track covers each one.
2. **Logical reasoning.** Series, coding-decoding, blood relations, seating
   puzzles, syllogisms, data sufficiency.
3. **Verbal ability.** Reading comprehension, sentence correction, fill in the
   blanks, para jumbles.
4. **Technical or pseudocode.** Read a small piece of code and predict the
   output; basic OS, networks, DBMS questions.
5. **Coding.** One to three programming problems with hidden test cases.
6. **Communication or behaviour.** Some companies add a spoken English test,
   an essay or a personality questionnaire.

How some common drives use these blocks (patterns change every hiring season,
so always read the official page of your drive before the test):

| Test | Usual structure (general pattern) |
|---|---|
| TCS NQT | Taken in-centre at TCS iON centres. **Foundation** part: numerical ability, verbal ability, reasoning ability. **Advanced** part: advanced quant and reasoning plus coding. Your score in the advanced part decides whether you are considered for higher-paying Digital or Prime roles. |
| Infosys | Reasoning, maths, verbal and often pseudocode or puzzle sections; higher roles add a harder coding round. |
| Accenture | Cognitive assessment (English, critical reasoning, abstract reasoning), a technical assessment, then coding and a communication test. |
| Wipro, Cognizant, Capgemini | An aptitude block (quant, logical, verbal), with coding, an essay, pseudocode or game-style reasoning depending on the drive. |
| AMCAT, eLitmus style tests | One test whose score many companies accept. Usually quant, reasoning and English modules; some are adaptive (the next question gets harder if you are right), and some are known for heavy negative marking. |
| Product companies | Often a short aptitude or MCQ block and then 2-3 coding problems on a platform like HackerRank. Here aptitude is a gate; coding decides. |

The common thread: **many questions, fixed time, separate section timers, and
often a cut-off per section.**

### 2. The one-minute rule

Before you read question 1, do the budget:

1. Read the section time and number of questions on the instruction screen.
2. Divide: `seconds per question = section seconds / questions`.
3. Keep about a minute (or 10% of the time) for the end: guessing and checking
   that every answer is saved.

Worked example. A section has 25 questions and 30 minutes, and you want 5
minutes at the end.
1. Working time = 30 - 5 = 25 minutes = 1500 seconds.
2. Per question = 1500 / 25 = 60 seconds.
3. Answer: one minute a question. If a question is not cracked in about 90
   seconds, mark it and move on.

Check halfway too. If 12 minutes are gone and only 8 questions are done in a
25-question section, you are behind: speed up on easy ones and mark faster.

### 3. Negative marking and the math of guessing

Negative marking means a wrong answer **takes marks away**. The common scheme
is +1 for right, -0.25 for wrong, 0 for blank. Some tests use -1/3, some use
none at all. Read it on the instruction screen every time, because it changes
your whole guessing plan.

The tool is **expected value (EV)**: the average result of a guess if you could
repeat it many times.

```
EV of a guess = P(right) x (marks for right) - P(wrong) x (penalty)
```

Worked example 1: blind guess, 4 options, +1 / -0.25.
1. P(right) = 1/4, P(wrong) = 3/4.
2. EV = 1/4 x 1 - 3/4 x 1/4 = 4/16 - 3/16 = 1/16 = 0.0625.
3. Answer: a blind guess earns about +0.06 on average. Barely positive.

Worked example 2: you can rule out one option.
1. 3 options remain: P(right) = 1/3, P(wrong) = 2/3.
2. EV = 1/3 - 2/3 x 1/4 = 1/3 - 1/6 = 1/6, about 0.167.
3. Answer: almost three times better than a blind guess.

Worked example 3: you can rule out two options.
1. 2 options remain: P(right) = 1/2, P(wrong) = 1/2.
2. EV = 1/2 - 1/2 x 1/4 = 1/2 - 1/8 = 3/8 = 0.375.
3. Answer: always guess here.

Worked example 4: +1 / -1/3, 4 options, blind.
1. EV = 1/4 - 3/4 x 1/3 = 1/4 - 1/4 = 0.
2. Answer: a blind guess is worth nothing on average and only adds risk. Guess
   only after you remove at least one option.

**Break-even penalty.** With k options, a blind guess has EV exactly zero when
the penalty is `1/(k-1)`: 1/3 for 4 options, 1/4 for 5 options. A smaller
penalty makes blind guessing slightly positive; a bigger one makes it negative.

Fast OA rule:
- No negative marking: fill every blank in the last minute.
- Small penalty (-0.25 on 4 options): guess when you have removed at least one
  option; blind guesses only if you truly have nothing else to do.
- Break-even or heavy penalty: guess only after elimination.
- Some tests (eLitmus style) penalise more as wrong answers pile up. There,
  stop guessing early and answer only what you have solved.

### 4. Working out your score

Score arithmetic appears both in planning and in the questions themselves.

Worked example. +1 / -0.25. Kumar attempts 40 questions and 32 are right.
1. Wrong = 40 - 32 = 8.
2. Score = 32 x 1 - 8 x 0.25 = 32 - 2 = 30.
3. Answer: 30.

Worked example, reverse. +2 for right, -0.5 for wrong. Anu attempts 50 and
scores 80. How many were right?
1. Let right = c. Then wrong = 50 - c.
2. 2c - 0.5(50 - c) = 80, so 2c - 25 + 0.5c = 80, so 2.5c = 105.
3. c = 42. Check: 42 x 2 = 84, 8 x 0.5 = 4, 84 - 4 = 80. Answer: 42.

Fast shortcut: if all 50 had been right the score would be 100. Each wrong
answer costs 2 + 0.5 = 2.5 (the mark you lose plus the penalty). 100 - 80 = 20,
20 / 2.5 = 8 wrong, so 42 right.

### 5. The two-pass method

1. **10-second look.** Read the question and glance at the options. Decide:
   - Do now: you see the method and it is short.
   - Mark: you see a method but it is long, or the wording needs a re-read.
   - Skip: a topic you have never studied.
2. **Pass 1.** Solve every "do now" question. Bank those marks.
3. **Pass 2.** Go back to the marked questions, shortest first.
4. **Last minute.** Use the EV rule to guess or leave the rest. Check that the
   answers are saved (some platforms need a "Save and Next" click).

Why it works: every question is worth the same one mark. A hard question is
not worth more, it only costs more time.

### 6. Option tricks that save time

1. **Read the options first.** If the options are 280, 300, 320, 340, you only
   need to know the answer is "about 300". Example: 49.8% of 601 is close to
   50% of 600 = 300. Answer (b) without exact multiplication.
2. **Eliminate by size.** A discount answer cannot be more than the price; a
   probability cannot be above 1; an average lies between the smallest and the
   largest value.
3. **Eliminate by last digit.** 37 x 43 must end in 1 (7 x 3 = 21). Any option
   not ending in 1 is out.
4. **Eliminate by divisibility.** If the answer must be a multiple of 9, check
   digit sums (lesson 02).
5. **Plug in the options.** "Which number leaves remainder 5 when divided by 12
   and 15?" Try each option instead of solving.

### 7. Sectional cut-offs

Many OAs need a minimum in **each** section, not just in the total. Example:
cut-off 60% in each of three 20-question sections. Priya scores 15, 11 and 14.
1. Section A: 15/20 = 75%. Clear.
2. Section B: 11/20 = 55%. Below 60%. Not clear.
3. Section C: 14/20 = 70%. Clear.
4. Total 40/60 = 66.7% looks fine, but Priya is out because of section B.

Lesson: never "sacrifice" verbal to spend more time on quant. Balanced beats
brilliant in one section.

### 8. Traps

- **Not reading the marking scheme.** Guessing blind under heavy negative
  marking can lose a cut-off.
- **"I've spent 3 minutes, I must finish it."** Time already spent is gone
  either way (the sunk cost trap). Mark it and move on.
- **Leaving blanks when there is no negative marking.** Free marks thrown away.
- **Not saving answers.** On many platforms an answer only counts after "Save".
- **Ignoring the section timer.** When a section timer runs out, it usually
  closes and you cannot return.
- **Exact working when options are far apart.** Approximate instead.
- **Practising without a clock.** Untimed practice builds accuracy, not speed.
  You need both.

### 9. The 60-second method (exam checklist)

```
before the section    read: total time, number of questions, marking, section timer
                      compute seconds per question; note the halfway checkpoint
each question         10 s: read question + options -> do now / mark / skip
                      do-now limit about 60-90 s, then mark it
halfway               compare questions done vs time used; adjust
pass 2                marked questions, shortest first
last minute           EV rule: guess where options were removed (or all, if no penalty)
                      make sure every answer is saved
```

## Do it
Open the practice set: 12 questions on time budgeting, negative-marking
expected value and score arithmetic, in about 15 minutes. Save each answer with
`answer <question-number> <value>`, for example `answer 3 1/16`. Give numbers
without units, fractions as `a/b` in lowest terms, and option letters for option
questions (`answer 5 b`).

## Check yourself
Take the quiz: reading a marking scheme, when to guess, and the order of the
two-pass method.

## Interview angle
OA strategy itself comes up in HR and campus interviews as "how did you prepare
for the test?" or "how do you manage time under pressure?". A good answer names
a method (one-minute budget, two passes, guessing only with positive expected
value) and a number ("I aimed for 25 attempts with 90% accuracy"). In technical
interviews, the same thinking shows up as estimation: explaining why a guess is
worth taking is the same skill as explaining a trade-off in a design. What
interviewers notice: whether you have a plan, whether you can explain it in
simple words, and whether you can do quick arithmetic aloud without panicking.
