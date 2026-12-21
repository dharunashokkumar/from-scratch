---
id: aptitude-data-sufficiency
title: Data sufficiency
track: aptitude
level: 2
minutes: 45
prerequisites: [aptitude-ratio-proportion, aptitude-syllogisms]
skills: [sufficiency-test, ad-bce-elimination, yes-no-sufficiency, unique-value-check]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Data sufficiency (DS) gives you a question and two statements, and asks only
one thing: **is there enough information to answer?** You do not have to find
the answer. DS shows up in TCS NQT reasoning, Capgemini and Cognizant
reasoning, AMCAT and eLitmus style tests, bank-style papers and some product
company OAs, usually as 1-3 questions mixed with puzzles. The topics inside are
ordinary: ages, ratios, numbers, ranks, who is taller, who is related to whom.

DS rewards a different habit from normal maths: **stop as soon as you know**.
A student who solves every equation to the end spends 3 minutes per question;
a student who only asks "is there exactly one answer?" spends under a minute.
The same habit is what a good engineer uses when asked "do we have enough
logs to find the bug?"

## Picture
![diagram](diagram.d2)

Test statement I alone, then II alone, then both together. Each test either
leaves exactly one answer (sufficient) or more than one (not sufficient), and
the five options are just the five possible results.

## 💡 Understand it simply

🏠 **Real-life picture.** A parcel arrives at the hostel gate with no room
number on it. The guard has a list of every room in the hostel and two clue
slips from the courier. The guard does not care about delivering it yet; the guard
only wants to know: **do the clues leave exactly one room?** The guard reads slip I
and crosses out rooms. Then the guard starts again with the full list and reads only
slip II. Then the guard uses both slips together. "Sufficient" means one room left on
the list. Two or more rooms left means "not sufficient".

- question = the thing the guard must pin down (one room number, one age, one rank)
- candidate list = every answer still possible before any clue
- statement I, statement II = the two clue slips
- sufficient = exactly one candidate left (or, for a yes/no question, every candidate gives the same yes or the same no)
- not sufficient = two or more candidates with different answers
- "alone" = start again from the full list and use only that slip
- "together" = use both slips at once
- option letter = the guard's verdict, one of five fixed sentences

The five verdicts (same order in almost every paper, so learn them once):

```
option  I alone   II alone   both together   what you mark
------  --------  ---------  --------------  ---------------------------------------------
(a)     enough    not        (not needed)    I alone is sufficient, II alone is not
(b)     not       enough     (not needed)    II alone is sufficient, I alone is not
(c)     enough    enough     (not needed)    each statement alone is sufficient
(d)     not       not        enough          both together are needed, neither alone works
(e)     not       not        not             not sufficient even together

Elimination grid (AD / BCE):
  I alone enough?   yes -> answer is (a) or (c): now test II alone
                    no  -> answer is (b), (d) or (e): now test II alone
  II alone enough?  yes -> pick (c) from {a,c}  or (b) from {b,d,e}
                    no  -> pick (a) from {a,c}  or test BOTH: (d) if enough, else (e)
```

🎬 **What you do, step by step.** Question: *What is the two-digit number N?*
I: *The sum of the digits of N is 9.* II: *N is a multiple of 7.*

```
step you take                               what you hold after it
------------------------------------------  ------------------------------------------------------
start: N is any two-digit number            candidates: 10, 11, 12, ..., 99   (90 numbers)

TEST I ALONE (full list, slip I only)
  tens 1 -> 18 (1+8=9)                      kept: 18
  tens 2 -> 27                              kept: 18, 27
  tens 3 -> 36                              kept: 18, 27, 36
  tens 4 -> 45                              kept: 18, 27, 36, 45
  tens 5 -> 54                              kept: ... 54
  tens 6 -> 63                              kept: ... 63
  tens 7 -> 72                              kept: ... 72
  tens 8 -> 81                              kept: ... 81
  tens 9 -> 90                              kept: 18, 27, 36, 45, 54, 63, 72, 81, 90 (9 numbers)
  verdict                                   9 candidates -> I alone NOT sufficient
  elimination                               (a) and (c) gone; left (b), (d), (e)

TEST II ALONE (full list again, slip II only)
  7 x 2 .. 7 x 14                           kept: 14, 21, 28, 35, 42, 49, 56, 63, 70, 77, 84, 91, 98
  verdict                                   13 candidates -> II alone NOT sufficient
  elimination                               (b) gone; left (d), (e)

TEST BOTH (walk I's list, keep multiples of 7)
  18 / 7 = 2 rem 4                          drop    kept: -
  27 / 7 = 3 rem 6                          drop    kept: -
  36 / 7 = 5 rem 1                          drop    kept: -
  45 / 7 = 6 rem 3                          drop    kept: -
  54 / 7 = 7 rem 5                          drop    kept: -
  63 / 7 = 9 rem 0                          KEEP    kept: 63
  72 / 7 = 10 rem 2                         drop    kept: 63
  81 / 7 = 11 rem 4                         drop    kept: 63
  90 / 7 = 12 rem 6                         drop    kept: 63
  list ends                                 exactly ONE candidate (63) -> together sufficient
answer                                      (d) both together are needed, neither alone works
```

What if you stop after "together gives 63" and never test the statements
alone? Here you would be lucky, but on a question where statement I alone
already fixes the number you would tick (d) when the right answer is (a): the
alone tests always come first.

## Learn

### 1. What a DS question looks like

1. A **question**: either a **value question** ("What is x?", "What is
   Meena's age?") or a **yes/no question** ("Is n even?", "Is x > y?").
2. Two **statements**, I and II. Each one is true.
3. Five **fixed options** (a)-(e) from the table above. A few papers swap the
   order, so read the option list once at the start of the section, then
   reuse it.

You never write the answer to the question. You only judge the statements.

### 2. The "don't solve, just decide" rule

1. **Sufficient** for a value question means **exactly one value** is
   possible. You do not need to know what it is, only that it is one.
2. **Sufficient** for a yes/no question means the answer is **always yes or
   always no**. "Sometimes yes, sometimes no" is not sufficient. A sure "no"
   is sufficient.
3. Stop working the moment you can see "one value" or "more than one value".

**Worked example 1.** What is x? I: 5x - 7 = 2x + 11.

1. One equation, one unknown, x appears only to the first power.
2. That gives one value. Sufficient. Stop. (You never needed x = 6.)

### 3. The AD / BCE method (the fast shortcut)

1. Test **I alone**. If sufficient, the answer is (a) or (c). If not, it is
   (b), (d) or (e).
2. Test **II alone, forgetting I completely**. This is the step people get
   wrong: start from the original question again.
3. If you still have two letters, test **both together**.

**Worked example 2.** x is a positive integer. What is x? I: 3x + 5 = 26.
II: x squared = 49.

1. I: 3x = 21, one value. Sufficient: (a) or (c).
2. II alone: x = 7 or x = -7, but the question says x is positive, so x = 7.
   Sufficient.
3. Answer (c), each alone. (Without the word "positive", II would allow two
   values and the answer would be (a).)

### 4. Counting unknowns and equations

A quick test for value questions with letters:

1. Count the **unknowns** you need.
2. Count the **different (independent) equations** the statements give.
3. Linear equations: equations >= unknowns usually means one answer.
4. Check for the three escapes:
   - **the same equation in disguise** (x + y = 10 and 2x + 2y = 20 are one
     equation, not two);
   - **squares** (x squared = 49 gives two values unless a sign is known);
   - **the question needs less than you think** ("What is x + y?" may be
     answered by one equation without finding x and y).

**Worked example 3.** x and y are positive integers. What is x + y?
I: x - y = 4. II: 2x + 2y = 20.

1. I alone: (5, 1) gives 6, (6, 2) gives 8. Many sums. Not sufficient.
2. II alone: divide by 2, x + y = 10. That is exactly the question. Sufficient.
3. Answer (b).

### 5. Ages and ratios

A ratio alone never gives a value; it needs one real number to fix the
multiplier k.

**Worked example 4.** Priya : Meena ages = 3 : 4. What is Meena's age?
I: the sum of their ages is 35. II: in 5 years the ratio will be 4 : 5.

1. Write the ages as 3k and 4k.
2. I: 3k + 4k = 35, so k = 5. One value. Sufficient.
3. II alone: (3k + 5) / (4k + 5) = 4 / 5. Cross-multiply:
   15k + 25 = 16k + 20, so k = 5. One value. Sufficient.
4. Answer (c).

**Worked example 5.** What is Ravi's age? I: Ravi is 4 years older than Anu.
II: Anu is 20.

1. I: R = A + 4. Two unknowns, one equation. Not sufficient.
2. II: says nothing about Ravi. Not sufficient.
3. Together: R = 24. Answer (d).

### 6. Ranks and order

Remember: **rank from top + rank from bottom = total + 1**.

**Worked example 6.** In a class of 40, what is Kumar's rank from the top?
I: Anu is 10th from the top and Kumar is below Anu. II: Kumar is 15th from
the bottom.

1. I: Kumar could be 11th, 12th, ..., 40th. Not sufficient.
2. II: 40 - 15 + 1 = 26. One value. Sufficient.
3. Answer (b).

**Worked example 7.** Among P, Q, R, S (all different heights), who is the
tallest? I: P is taller than Q and R. II: S is shorter than R.

1. I: P beats Q and R, but S might beat P. Not sufficient.
2. II: nothing about P or Q. Not sufficient.
3. Together: S < R < P and Q < P. P beats all three. Answer (d).

### 7. Yes/no questions

1. Find one case that gives "yes" and one that gives "no". If you can, the
   statement is not sufficient.
2. If every case gives the same answer, it is sufficient, even when that
   answer is "no".

**Worked example 8.** n is a positive integer. Is n even? I: 3n is even.
II: n + 4 is a multiple of 3.

1. I: 3 is odd, so 3n is even only when n is even. Always yes. Sufficient.
2. II: n = 2 (2 + 4 = 6, yes even) and n = 5 (5 + 4 = 9, odd). Mixed. Not
   sufficient.
3. Answer (a).

**Worked example 9.** x, y are non-zero integers. Is x > y? I: x squared >
y squared. II: x + y > 0.

1. I: x = 3, y = 1 says yes; x = -3, y = 1 says no. Not sufficient.
2. II: x = 3, y = 1 yes; x = 1, y = 3 no. Not sufficient.
3. Together: x squared - y squared = (x - y)(x + y) > 0, and x + y > 0, so
   x - y > 0. Always yes. Answer (d).

### 8. Relations and the case list

For blood-relation and "who is where" items, draw a tiny family tree or row
for each statement and ask "is the relation fixed?".

**Worked example 10.** How is P related to Q? I: P is the brother of R.
II: R is the mother of Q.

1. I alone: we know P and R are siblings, but Q is not mentioned. Not
   sufficient.
2. II alone: P is not mentioned. Not sufficient.
3. Together: R is Q's mother and P is R's brother, so P is Q's maternal
   uncle. One fixed relation. Answer (d).

**Worked example 11.** How is Anu related to Kumar? I: Anu's mother is
Kumar's mother's only sister. II: Kumar is older than Anu.

1. I: Anu's mother and Kumar's mother are sisters, so Anu and Kumar are
   cousins. That is one fixed relation (the word "cousin" does not depend on
   gender or age). Sufficient.
2. II: ages say nothing about the relation. Not sufficient.
3. Answer (a).

Tip: when a statement mentions a gender word you do not have (brother vs
sister, son vs daughter), check whether the question's answer needs it. "Is P
Q's uncle?" needs P's gender; "Are P and Q related by blood?" may not.

### 9. How to list cases quickly

When you suspect "not sufficient", do not reason in the air; write two cases.

1. Pick the smallest numbers that obey the statement (for example x = 5,
   y = 1 for x - y = 4).
2. Change one thing and keep the statement true (x = 6, y = 2).
3. Compute the question for both (sums 6 and 8).
4. Different answers mean not sufficient. Same answer in every case you can
   build, plus a reason it must be so, means sufficient.

### 10. When even both fail

**Worked example 12.** Kumar, Priya and Meena sit in a row of three seats.
Who is in the middle? I: Kumar is not at the left end. II: Priya is to the
right of Meena.

1. List seatings that obey both: Meena-Kumar-Priya and Meena-Priya-Kumar.
2. Two different people in the middle. Answer (e).

Listing the few cases that survive is the safest way to answer (e) with
confidence.

### 11. Traps

- **Carrying I into II**: when you test II alone, you must forget I.
- **"I can't find the number, so it's not sufficient"**: if there is one
  value, it is sufficient even if the arithmetic is ugly.
- **A sure "no" is an answer**: for yes/no questions, "always no" is
  sufficient.
- **Squares and absolute values** give two values unless the sign is fixed.
- **Ratio with no real number** never fixes a value.
- **Same equation twice**: two statements that say the same thing are not
  two equations.
- **Hidden facts in the question**: "positive integer", "all heights
  different", "no ties" are part of every test.
- **Using real-world knowledge**: only the question and the statements count.

### 12. The 60-second method

1. (0-10 s) Read the question. Value or yes/no? Note hidden facts
   (positive, integer, different).
2. (10-25 s) I alone: one value / always same yes-no? Mark AD or BCE.
3. (25-40 s) II alone, from scratch. Narrow to one or two letters.
4. (40-55 s) Both together only if needed. List the surviving cases if
   unsure.
5. (55-60 s) Tick the letter. Do not compute the final number.

## Do it
Open the practice set: 12 DS questions, suggested time 15 minutes. All use the
same five options; answer with the letter, for example `answer 4 c`. The set
moves from simple equations to ratios, ranks, seating and a sign trick at the
end.

## Check yourself
Take the quiz: the five options, the AD/BCE elimination, yes/no sufficiency and
the classic traps.

## Interview angle
In the OA, DS checks whether you can judge information instead of grinding
through it. In technical and managerial interviews the same idea comes up as
"what would you need to know to answer this?": estimating a server's capacity,
debugging from a log, deciding whether a requirement is complete. Interviewers
notice candidates who say "with only this, there are still two possible
causes; I would need X to decide" instead of guessing. Practise saying the
counter-example out loud: "this statement allows both 24 and 26, so it is not
enough".
