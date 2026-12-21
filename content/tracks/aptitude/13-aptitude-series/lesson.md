---
id: aptitude-series
title: Number and letter series
track: aptitude
level: 0
minutes: 40
prerequisites: [aptitude-speed-math]
skills: [difference-series, second-differences, ratio-series, squares-cubes-series, alternating-series, wrong-number-series, letter-positions, alphanumeric-series]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Series questions are in the logical or numerical reasoning section of almost
every OA: TCS NQT, Infosys (which loves letter and number puzzles), Wipro,
Cognizant, Capgemini, Accenture and AMCAT-style tests. Usually 2-4 questions:
"find the next number", "find the wrong number", "find the next letter group".
They are some of the fastest marks in the paper once you have a fixed order of
tests and know your squares, cubes, primes and letter positions by heart. They
also train the habit interviewers like: look at the data, guess a rule, check
the rule on every point before you trust it.

## Picture
![diagram](diagram.d2)

Run the tests from top to bottom and stop at the first rule that fits **every**
term you were given.

## 💡 Understand it simply

🏠 **Real-life picture.** The steps of the hostel staircase have numbers
painted on them. You cannot see the next step yet. To guess its number, you
measure how much each step rises compared to the one before it. If every step
rises the same, easy. If the rise itself grows by the same amount each time,
still easy. If each step is the one before it "doubled", you see that too.

- term = the number painted on one step
- difference = how much one step rises above the step before it (next - previous)
- second difference = how much the rise itself changes from step to step
- ratio = next / previous: is each step a "times 2" or "times 3" copy?
- multiply-add rule = each step is "double the last one, plus 1" (x 2 + 1)
- alternating series = two staircases (odd steps and even steps) built side by side, each with its own rule
- wrong number = one broken step: every step fits the rule except one
- letter position = the house number of a letter on Alphabet Street: A = 1, B = 2, ... Z = 26

The patterns to test, in this order:

```
test                    what you look at                 example                      next
----------------------  -------------------------------  ---------------------------  ---------------
1 differences           next - previous, same each time  7, 12, 17, 22                27   (+5)
2 second differences    differences grow steadily        2, 5, 10, 17, 26  (+3 +5 +7 +9)  37   (+11)
3 ratio                 next / previous, same each time  3, 6, 12, 24                 48   (x2)
4 multiply-add          x a + b each time                2, 5, 11, 23                 47   (x2 +1)
5 changing multiplier   x2, x3, x4 ...                   2, 4, 12, 48                 240  (x5)
6 squares / cubes       near 1 4 9 16 ... or 1 8 27 ...  0, 3, 8, 15, 24  (n^2 - 1)   35
7 primes                2 3 5 7 11 13 17 19 23 29 ...    2, 3, 5, 7, 11               13
8 sum of previous two   each = the two before added      3, 4, 7, 11, 18              29
9 alternating           odd places / even places apart   2, 10, 4, 8, 6, 6, 8         4
letters                 change letters to 1..26 first    D, I, N, S  (+5)             X
```

🎬 **What you do, step by step.** Find the next number:
3, 7, 15, 31, 63, ?

```
step you take                                  what you hold after it
---------------------------------------------  ---------------------------------------------
write the terms                                3   7   15   31   63   ?
test 1: differences                            +4  +8  +16  +32      -> not the same, keep going
test 2: second differences                     +4  +8  +16           -> not the same, keep going
notice: the differences double                 4 -> 8 -> 16 -> 32 (each x 2)
test 3: ratios                                 7/3, 15/7, 31/15, 63/31 -> all a bit more than 2
guess a multiply-add rule                      "x 2, then + 1"
check the guess on EVERY term, one per round:
  round 1: 3 x 2 + 1                           = 7    matches the 2nd term
  round 2: 7 x 2 + 1                           = 15   matches the 3rd term
  round 3: 15 x 2 + 1                          = 31   matches the 4th term
  round 4: 31 x 2 + 1                          = 63   matches the 5th term
  round 5: no more given terms to check        rule holds on all 4 links -> trust it
apply the rule once more                       63 x 2 + 1 = 127
second view (to be sure)                       terms are 2^2-1, 2^3-1, 2^4-1, 2^5-1, 2^6-1 -> next 2^7-1 = 127
answer                                         127
```

What if you look only at the first gap (+4) and keep adding 4? You answer 67
instead of 127, because you trusted a rule you never checked on the other
terms.

## Learn

### 1. One fixed order of tests

Most OA series are built from about ten patterns. Do not stare at the numbers
hoping to "see" it. Run the tests in this order, writing the result under the
series:

1. **Differences** (next - previous).
2. **Second differences** (differences of the differences).
3. **Ratios** (next / previous), when the numbers grow fast.
4. **Multiply-add**: is each term "x a + b" of the one before?
5. **Squares and cubes**: is each term near 1, 4, 9, 16, 25 ... or 1, 8, 27,
   64, 125 ...?
6. **Primes**.
7. **Sum of the previous two** (Fibonacci-like).
8. **Alternating**: split the odd places and the even places.

The moment one rule fits every link you were given, apply it once and stop.

Growth speed is a free hint: slow, even growth -> differences; fast growth ->
ratios or multiply-add; numbers going up and down -> alternating.

### 2. Constant differences

Worked example: 7, 12, 17, 22, ?
1. Differences: +5, +5, +5.
2. Next: 22 + 5 = **27**.

Falling series work the same: 50, 43, 36, 29 -> -7 each -> **22**.

### 3. Second differences

Worked example: 2, 5, 10, 17, 26, ?
1. Differences: +3, +5, +7, +9.
2. Differences of those: +2, +2, +2. Steady.
3. Next difference: 9 + 2 = 11. Next term: 26 + 11 = **37**.
4. Second view: the terms are n^2 + 1 (1+1, 4+1, 9+1, 16+1, 25+1). Next 6^2 + 1
   = 37. Two views agreeing is your proof.

### 4. Ratios

Worked example: 3, 6, 12, 24, ? -> each x 2 -> **48**.
Falling: 81, 27, 9, 3, ? -> each / 3 -> **1**.

**Changing multiplier**: 2, 4, 12, 48, 240, ? -> x2, x3, x4, x5 -> next x6 ->
**1440**.

### 5. Multiply-add

Rules like x 2 + 1, x 3 - 1, x 2 + 3. Find them by dividing roughly, then
looking at what is left over.

Worked example: 2, 5, 11, 23, ?
1. Each term is a bit more than double: 2 x 2 = 4, but the term is 5 (+1).
2. Check: 5 x 2 + 1 = 11. 11 x 2 + 1 = 23. Fits every link.
3. Next: 23 x 2 + 1 = **47**.

Mixed version: 1, 2, 6, 21, 88, ?
1. 1 x 1 + 1 = 2. 2 x 2 + 2 = 6. 6 x 3 + 3 = 21. 21 x 4 + 4 = 88.
2. Next: 88 x 5 + 5 = **445**.

### 6. Squares and cubes (learn these)

```
n:    1  2  3   4   5   6   7   8   9   10   11   12   13   14   15
n^2:  1  4  9  16  25  36  49  64  81  100  121  144  169  196  225
n^3:  1  8 27  64 125 216 343 512 729 1000
```

Typical disguises:
- n^2 - 1: 0, 3, 8, 15, 24 -> **35**.
- n^3 + 1: 2, 9, 28, 65 -> **126**.
- n^3 - n: 0, 6, 24, 60 -> **120**.
- n^2 + n (also n x (n+1)): 2, 6, 12, 20, 30 -> **42**.

When a term is one more or one less than a number in the table, test "square
plus or minus" or "cube plus or minus" first.

### 7. Primes

Primes have exactly two factors (1 and themselves). The ones below 50 come up
again and again: 2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47.

- Consecutive primes: 11, 13, 17, 19, ? -> **23**.
- Every other prime: 2, 5, 11, 17, 23, ? -> skip 29 -> **31**.

### 8. Sum of the previous two (Fibonacci-like)

Each term = the two before it added.
- 1, 1, 2, 3, 5, 8, ? -> **13**.
- 3, 4, 7, 11, 18, ? -> 11 + 18 = **29**.

Sign: the differences repeat the series itself (3, 4, 7, 11 has differences
1, 3, 4, 7).

### 9. Alternating (two series mixed together)

If the numbers go up, down, up, down, split them by position.

Worked example: 2, 10, 4, 8, 6, 6, 8, ?
1. Odd places (1st, 3rd, 5th, 7th): 2, 4, 6, 8 -> +2.
2. Even places (2nd, 4th, 6th): 10, 8, 6 -> -2.
3. The missing term is the 8th place, an even place: 6 - 2 = **4**.

Always count which place the missing term is in before you answer.

### 10. Find the wrong number

1. Find the rule that fits most of the terms.
2. Rebuild the series from the first term with that rule.
3. The term that does not match is the wrong one.

Worked example: 2, 5, 10, 17, 26, 38, 50.
1. Differences: +3, +5, +7, +9, +12, +12. The pattern +3, +5, +7, +9 should
   continue +11, +13.
2. Rebuild: 2, 5, 10, 17, 26, 37, 50 (n^2 + 1).
3. 38 should be 37. Wrong number: **38**. Note that the last term 50 fits, so
   only one term is off.

### 11. Letter series

Change letters into numbers, solve as a number series, change back.

```
A  B  C  D  E  F  G  H  I  J  K  L  M  N  O  P  Q  R  S  T  U  V  W  X  Y  Z
1  2  3  4  5  6  7  8  9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26
```

Memory trick **EJOTY**: E = 5, J = 10, O = 15, T = 20, Y = 25. From these you
reach any letter in one or two steps (R = T - 2 = 18).

Worked examples:
1. D, I, N, S, ? -> 4, 9, 14, 19 (+5) -> 24 = **X**.
2. A, C, F, J, O, ? -> 1, 3, 6, 10, 15 (+2, +3, +4, +5) -> +6 = 21 = **U**.
3. Z, X, V, T, ? -> 26, 24, 22, 20 (-2) -> 18 = **R**.
4. Opposite letters add up to 27 (A-Z, B-Y, C-X): AZ, BY, CX, ? -> **DW**.
5. Letter groups: ACE, BDF, CEG, ? -> each letter +1 -> **DFH**.

If the count runs past Z, wrap round: after Z comes A again (Y + 3 = B).

### 12. Alphanumeric series

Treat each part as its own series.
- 2B, 4D, 6F, ? -> numbers +2, letters +2 -> **8H**.
- B2, D4, F6, H8, ? -> letters B, D, F, H, J; numbers 2, 4, 6, 8, 10 -> **J10**.

### 13. Five OA-level series, start to finish

**Series A.** 6, 11, 21, 36, 56, ?
1. Differences: 5, 10, 15, 20. These go up by 5 each time.
2. Next difference: 25. Next term: 56 + 25 = **81**.

**Series B.** 3, 4, 8, 17, 33, ?
1. Differences: 1, 4, 9, 16. Those are squares: 1^2, 2^2, 3^2, 4^2.
2. Next difference: 5^2 = 25. Next term: 33 + 25 = **58**.
3. Lesson: when the differences look familiar, run test 5 (squares, cubes)
   on the differences, not on the terms.

**Series C.** 120, 60, 20, 5, 1, ?
1. The numbers shrink fast: try division. 120 / 60 = 2, 60 / 20 = 3,
   20 / 5 = 4, 5 / 1 = 5.
2. The divisor grows by 1: next divide by 6. 1 / 6 = **1/6**.
3. This is the changing-multiplier pattern run backwards.

**Series D.** BDF, HJL, NPR, ?
1. Inside each group the letters skip one: B D F (2, 4, 6).
2. First letters B, H, N = 2, 8, 14: +6 each time. Next first letter 20 = T.
3. Build the group the same way: T, V, X. Answer **TVX**.

**Series E.** Find the wrong number: 10, 14, 23, 39, 64, 100, 147.
1. Differences: 4, 9, 16, 25, 36, 47.
2. The first five are squares 2^2 to 6^2; the next should be 7^2 = 49.
3. Rebuild: 100 + 49 = 149. The given 147 is the **wrong number**.
4. Check the rest: 10 + 4 = 14, + 9 = 23, + 16 = 39, + 25 = 64, + 36 = 100.
   Only one term is off, so the answer is safe.

### 14. Traps examiners plant

- **A rule that fits only the first link.** Always check every link.
- **Two possible rules.** 1, 2, 4, ? could be 8 (x 2) or 7 (+1, +2, +3). OA
  questions usually give more terms or options that allow only one. Use every
  given term and pick the rule that fits all of them; if two still fit, the
  simplest one that is in the options wins.
- **Wrong place in an alternating series.** Count whether the missing term is
  in an odd or an even place.
- **Letter slips.** Writing positions from memory without the EJOTY anchors
  causes off-by-one errors (taking R as 17). Write the alphabet with numbers on
  your rough sheet in the first minute of the test.
- **Wrong-number questions: correcting the wrong term.** Find which term breaks
  the rule, not which term "looks odd". In 3, 5, 9, 17, 33, 64, 129 the even
  64 is the one that breaks "x 2 - 1".

### 15. The 60-second method

1. Glance at the growth: slow (differences), fast (ratio or multiply-add), up
   and down (alternating).
2. Write the differences under the terms. Then second differences or ratios if
   needed.
3. Compare with squares, cubes and primes if the numbers look familiar.
4. Check the rule on every link before applying it.
5. For letters: convert with EJOTY, solve, convert back.
6. If nothing fits in 60 seconds, mark it and move on; come back at the end.

## Do it
Open the practice set: **12 questions, about 14 minutes**. The questions are in
`/lab/questions.txt`. Save each answer with `answer <question-number> <value>`,
for example `answer 1 19`. Option questions (wrong number, letters) take the
option letter: `answer 11 b`. Press Check to see which ones pass.

## Check yourself
Take the quiz: 10 questions covering every pattern, including one wrong-number
question and the order of tests.

## Interview angle
In the OA, series are speed marks: the fixed order of tests keeps you from
freezing. In interviews, a series sometimes comes as a warm-up puzzle asked
aloud ("what comes next: 1, 11, 21, 1211...?"). The interviewer is not testing
whether you know the trick; they want to hear your process: "I checked the
differences, they were not constant; the ratio was not constant; I noticed the
terms describe the previous term..." Saying how you rejected each rule and
then checking your final rule on every term is what earns the mark. The same
habit is how you debug: form a hypothesis and test it against all the
evidence, not just the first log line.
