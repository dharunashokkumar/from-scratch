---
id: aptitude-coding-decoding
title: Coding-decoding
track: aptitude
level: 0
minutes: 40
prerequisites: [aptitude-oa-strategy]
skills: [letter-shift-codes, reverse-alphabet-codes, position-number-codes, word-substitution, sentence-codes, symbol-codes-with-conditions]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Coding-decoding is a standard part of the logical reasoning section in TCS
NQT, Infosys, Wipro, Cognizant, Capgemini, Accenture, AMCAT and bank-style
tests: usually 1-3 questions, sometimes a set of 3-5 questions on one symbol
table. It is pure pattern spotting with no formulas, so a well-prepared
student finishes each one in 30-45 seconds. For engineers there is a bonus:
the same thinking (find the rule from examples, then apply it or reverse it)
is how you read an unfamiliar log format, a Caesar cipher in a CTF, or an
encoding like Base64 at a glance.

## Picture
![diagram](diagram.d2)

Every question is the same two moves: **find the rule** from the example
(plain word next to its code), then **apply it** (or reverse it) to the new
word.

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi and Anu sit in different rows of the class and
pass chits during the lecture. They write in a secret code so that the teacher
cannot read the chits. Both of them have the same code-book. You, the examiner,
find one old chit with the plain word written next to its code. From that one
chit you rebuild their code-book, and then you can read or write any chit.

- plain word = what Ravi actually wants to say ("DOG")
- coded word = what is written on the chit ("EPH")
- rule (key) = the page of the code-book that turns plain into coded
- encoding = using the rule forwards (plain -> code)
- decoding = using the rule backwards (code -> plain)
- letter position = the house number of each letter on Alphabet Street: A = 1 ... Z = 26
- shift = every letter walks the same number of houses along the street (+1, -2)
- wrap-around = Alphabet Street is a circle: one step after Z is A again
- reverse alphabet = the mirror street: A <-> Z, B <-> Y (positions add to 27)
- substitution = a nickname list: "sky is called sea"
- sentence code = two chits that share a word also share its code

The code types you will meet:

```
type                     plain -> code              how to spot it                    rule
-----------------------  -------------------------  --------------------------------  --------------------------
same shift               CAT -> DBU                 every letter moves the same       +1 each
backward shift           BOOK -> ZMMI               every letter moves back           -2 each, wrap round
growing shift            TEA -> UGD                 the gap grows letter by letter    +1, +2, +3
alternating shift        LION -> MHPM               +1, -1, +1, -1                    two shifts by position
reverse alphabet         CAT -> XZG                 positions add to 27               A<->Z, B<->Y
word reversed            PLANT -> TNALP             same letters, backwards           read right to left
pairs swapped            PENCIL -> EPCNLI           swap 1-2, 3-4, 5-6                pair swap
halves swapped           PENCIL -> CILPEN           first half and second half trade  half swap
letters to positions     DEAF -> 4516               digits are letter numbers         A=1 ... Z=26
position sum             DEAF -> 16                 one number for the word           add the positions
substitution             sky -> sea                 a list of "X is called Y"         follow the list once
sentence code            "mi la so" = 3 words       common words <-> common codes     compare sentences
symbol table + rule      734256 -> P@KM#&           digits -> symbols, then a rule    table, then conditions
```

🎬 **What you do, step by step.** In a code, GARDEN is written as IDVIKU. How
is PLANET written in that code?

```
step you take                                   what you hold after it
----------------------------------------------  ------------------------------------------------
write positions under the example               G7 A1 R18 D4 E5 N14   ->   I9 D4 V22 I9 K11 U21
find the move for each letter, one per round:
  round 1: G (7) -> I (9)                       +2
  round 2: A (1) -> D (4)                       +3
  round 3: R (18) -> V (22)                     +4
  round 4: D (4) -> I (9)                       +5
  round 5: E (5) -> K (11)                      +6
  round 6: N (14) -> U (21)                     +7
  round 7: no letters left                      rule found: +2, +3, +4, +5, +6, +7 by place
apply the rule to PLANET, one per round:
  round 1: P (16) + 2                           18 = R          code so far: R
  round 2: L (12) + 3                           15 = O          code so far: RO
  round 3: A (1) + 4                            5 = E           code so far: ROE
  round 4: N (14) + 5                           19 = S          code so far: ROES
  round 5: E (5) + 6                            11 = K          code so far: ROESK
  round 6: T (20) + 7                           27 -> past Z, wrap: 27 - 26 = 1 = A   code: ROESKA
  round 7: no letters left                      answer ROESKA
check one letter backwards                      K (11) - 6 = 5 = E, matches PLANET's 5th letter
```

What if you assume "every letter +2" after checking only the first letter? You
write RNCPGV instead of ROESKA, and the examiner has put that exact wrong
option in the list.

## Learn

### 1. Your toolkit: the alphabet with numbers

Write this on your rough sheet in the first minute of the test:

```
A  B  C  D  E  F  G  H  I  J  K  L  M  N  O  P  Q  R  S  T  U  V  W  X  Y  Z
1  2  3  4  5  6  7  8  9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26
26 25 24 23 22 21 20 19 18 17 16 15 14 13 12 11 10  9  8  7  6  5  4  3  2  1   (from the end)
```

Three memory tricks:
1. **EJOTY** = 5, 10, 15, 20, 25. Any letter is one or two steps from these
   (R = T - 2 = 18).
2. **Position from the end = 27 - position.** R is 18th, so 27 - 18 = 9th from
   the end.
3. **Opposite pairs** (positions add to 27): AZ, BY, CX, DW, EV, FU, GT, HS,
   IR, JQ, KP, LO, MN. Say them as words to remember them: "GT road", "HS
   school", "IR train", "LO = lo!"

### 2. Same-shift codes

Every letter moves the same number of places.

Worked example: BOOK is coded with +3. What is the code?
1. B (2) + 3 = 5 = E.
2. O (15) + 3 = 18 = R, twice.
3. K (11) + 3 = 14 = N.
4. Code: **ERRN**.

Wrap-around: past Z, start again at A. XYZ with +3: X (24) + 3 = 27 -> 27 - 26
= 1 = A; Y -> B; Z -> C. Code **ABC**. Backwards past A works the same: A - 2
= Y.

### 3. Changing shifts

The move can change from letter to letter, usually in a simple pattern.

1. Growing: TEA -> +1, +2, +3 -> T+1 = U, E+2 = G, A+3 = D -> **UGD**.
2. Alternating: LION -> +1, -1, +1, -1 -> M, H, P, M -> **MHPM**.

How to find it: write the move for **every** letter of the example, as in the
trace. The pattern of moves (all +2? +1 +2 +3? +1 -1?) is the rule.

### 4. Reverse-alphabet codes

A <-> Z, B <-> Y, and so on. Positions of a letter and its code add up to 27.

Worked example: CAT.
1. C = 3 -> 27 - 3 = 24 = X.
2. A = 1 -> 26 = Z.
3. T = 20 -> 7 = G.
4. Code: **XZG**.

How to spot it: if the code letters are "far" from the plain letters and the
first few pairs are opposite pairs (CX, AZ, TG), it is a mirror code.

### 5. Rearrangement codes

The letters stay the same, only their order changes. Spot it by checking that
the code has exactly the same letters as the word.

1. Reversed: PLANT -> **TNALP**.
2. Pairs swapped: PE NC IL -> EP CN LI -> **EPCNLI**.
3. Halves swapped: PEN | CIL -> **CILPEN**.
4. Each half reversed: MOT | HER -> TOM | REH -> **TOMREH**.

### 6. Letters to numbers

1. Positions side by side: DEAF -> 4, 5, 1, 6 -> **4516**.
2. Sum of positions: DEAF -> 4 + 5 + 1 + 6 = **16**.
3. A variation: positions doubled. If ABC = 246, then CAB = 6, 2, 4 = **624**.
4. Positions from the end: DOG -> 23, 12, 20, sum **55**.

Check a sum code with two examples if the question gives two; some codes use
"sum x number of letters" or "sum + 1". Test the simplest rule first.

### 7. Decoding: running the rule backwards

If the code is +2 and the chit says JQOG, subtract 2 from every letter:
J -> H, Q -> O, O -> M, G -> E -> **HOME**. A question that gives you the code
and asks for the word just reverses every step (minus instead of plus,
undo the swap, mirror again).

### 8. Word substitution

"If sky is called sea, sea is called water, water is called air..." The trick:
first answer the real-world question, then translate the answer **once**.

Worked example: pen is called pencil, pencil is called eraser, eraser is called
sharpener. What do you use to rub out a pencil mark?
1. In real life you use an eraser.
2. In this language, eraser is called sharpener.
3. Answer: **sharpener**. Do not keep following the chain (sharpener is not
   called anything else here; even if it were, you translate only once).

### 9. Sentence codes

Each sentence and its code have the same words in a different (hidden) order.
A word that appears in two sentences has its code in both codes.

Worked example: "mi la so" = "drink cold water", "so ve ta" = "water is pure",
"ta mi ru" = "pure drink here". Find the code for "cold".
1. Sentences 1 and 2 share "water"; codes 1 and 2 share "so". So water = so.
2. Sentences 2 and 3 share "pure"; codes share "ta". So pure = ta.
3. Sentences 1 and 3 share "drink"; codes share "mi". So drink = mi.
4. Sentence 1 is drink, cold, water = mi, ?, so. The leftover code is la.
5. cold = **la**. Also: is = ve, here = ru.

If a sentence has a word that appears nowhere else, its code can only be found
by removing every known code from that sentence. If two unknown words remain,
the answer "cannot be determined" is correct.

### 10. Symbol codes with conditions

These give a table (digit or letter -> symbol) and then rules like "if the
first digit is odd and the last digit is even, swap their codes".

Method, always in this order:
1. Code every character with the plain table.
2. Read the conditions **in the order given** and check each against the
   original digits (not the symbols).
3. Apply only the first condition that matches, unless the question says to
   apply all.
4. If no condition matches, the plain coding is the answer.

Worked example: 2 = M, 3 = @, 4 = K, 5 = #, 6 = P, 7 = &. Rule: if the first
digit is odd and the last is even, swap the codes of the first and last digits.
Code 734256.
1. Plain: & @ K M # P.
2. First digit 7 is odd, last digit 6 is even: the rule applies.
3. Swap first and last codes: **P@KM#&**.

### 11. Three OA-level codes, start to finish

**Code A (two steps in one rule).** MONKEY is written as XDJMNL. How is TIGER
written?
1. Same letters? No (X, D, J are not in MONKEY), so compute moves. The moves
   M -> X, O -> D look random, which is a hint that the order changed too.
2. Try reversing first: MONKEY backwards = YEKNOM. Now compare YEKNOM with
   XDJMNL: Y -> X, E -> D, K -> J, N -> M, O -> N, M -> L. Every move is -1.
3. Rule: reverse the word, then move every letter back by 1.
4. TIGER reversed = REGIT. Back by 1: R -> Q, E -> D, G -> F, I -> H, T -> S.
5. Answer: **QDFHS**.

**Code B (number code from two examples).** If CAT = 24 and DOG = 26, what is
RAT?
1. Test the simplest rule, the sum of positions: C 3 + A 1 + T 20 = 24. Yes.
2. Confirm on the second example: D 4 + O 15 + G 7 = 26. Yes.
3. RAT: R 18 + A 1 + T 20 = **39**.

**Code C (decoding a growing shift).** The rule is +1, +2, +3 for the 1st,
2nd and 3rd letters. A chit says DCW. What is the word?
1. Decoding reverses the rule: -1, -2, -3.
2. D - 1 = C. C - 2 = A. W - 3 = T.
3. Answer: **CAT**. Check forwards: C+1 = D, A+2 = C, T+3 = W. Matches.

### 12. Traps examiners plant

- **Checking only one letter.** The example has a growing shift; the wrong
  option uses the first letter's shift for all.
- **Forgetting wrap-around.** T + 7 is not "past the end", it is A.
- **Off-by-one positions.** Taking R as 17 or W as 22. Use EJOTY anchors.
- **Following a substitution chain twice.** Translate the real answer once.
- **Applying a condition to the symbols** instead of the original digits.
- **Mirror vs shift.** CAT -> XZG is a mirror, not a shift: the moves are
  different for every letter (+21, +25, -13), but the pairs add to 27.
- **Encode vs decode.** Read whether you are given the word or the code.

### 13. The 60-second method

1. Write the example word and its code one above the other, with positions.
2. Same letters, different order? Rearrangement. Different letters? Compute the
   move for every letter.
3. Moves all equal -> shift. Moves growing or alternating -> changing shift.
   Pairs add to 27 -> mirror.
4. Apply the rule letter by letter, wrap round past Z or A.
5. Check one letter of your answer backwards.
6. Match the option. The near-miss options differ by one letter: compare letter
   by letter, not at a glance.

## Do it
Open the practice set: **12 questions, about 13 minutes**. The questions are in
`/lab/questions.txt`. Coded-word questions are option questions: save the
letter, for example `answer 1 a`. Number codes take the number: `answer 2 297`.
Press Check to see which ones pass.

## Check yourself
Take the quiz: 10 questions covering shifts, mirrors, rearrangements, number
codes, substitution and sentence codes.

## Interview angle
In the OA, coding-decoding is a speed section: the alphabet row on your rough
sheet and a "write the move for every letter" habit make it near-certain marks.
In interviews it comes up less as a puzzle and more as a cousin: "this string
looks encoded, what is it?" (a Caesar shift, Base64, hex), or "here are three
input-output examples of a function, what does it do?". Interviewers want to see
that you build the rule from all the examples, test it on one you have not used,
and say clearly when the examples are not enough to decide.
