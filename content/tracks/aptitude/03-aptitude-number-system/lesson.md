---
id: aptitude-number-system
title: Number system
track: aptitude
level: 0
minutes: 50
prerequisites: [aptitude-speed-math]
skills: [number-types, divisibility-rules, factors-count, hcf-lcm, remainders, power-cycles, unit-digit, trailing-zeros]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
The number system is the grammar of quant. Divisibility, factors, HCF and LCM,
remainders and unit digits appear directly in almost every OA (usually 1-3
questions in the quant or numerical ability section of TCS NQT, Infosys,
AMCAT and eLitmus-style tests), and they hide inside other topics: LCM in time
and work, HCF in tile and packing problems, remainders in calendar and clock
questions. Product-company OAs and coding rounds use the same ideas (gcd,
modular arithmetic, `n % k`, trailing zeros of a factorial) in code.

These questions look scary because the numbers are huge (7^95, 125!), but each
one has a short pattern. Once you know the pattern, they are among the fastest
marks in the paper.

## Picture
![diagram](diagram.d2)

The diagram sorts number-system questions by the words in the question
("largest", "smallest", "remainder", "last digit", "zeros at the end") and
points each to its method.

## 💡 Understand it simply

🏠 **Real-life picture.** Meena runs a sweet shop and packs laddoos into
boxes. Some box sizes pack an order perfectly, some leave a few laddoos loose.
When two orders come in, Meena wants one box size that works for both. When two
delivery boys come back to the shop on different rounds, Meena wants to know
when they meet again. And like the days of the week, the counting patterns
repeat.

- factor = a box size that packs the laddoos with none loose (12 packs in boxes of 1, 2, 3, 4, 6, 12)
- prime = a number of laddoos that packs only in boxes of 1 or all in one box (7, 13)
- HCF = the BIGGEST box size that packs two orders exactly (84 and 126: boxes of 42)
- LCM = the SMALLEST number of laddoos that fits boxes of 4 AND boxes of 6 exactly (12)
- remainder = the loose laddoos left after filling boxes (100 in boxes of 7: 14 boxes, 2 loose)
- cycle = the week: count on and the pattern of remainders comes back to the start
- unit digit = the last digit; it also repeats in a short cycle
- trailing zeros = the 10-packs you can make; each needs one 2 and one 5

The rules and shortcuts in one place:

```
tool                     plain meaning                                  example
-----------------------  ---------------------------------------------  -------------------------------------
divisible by 3 / 9       digit sum divisible by 3 / 9                   5481: 18 -> by 3 and by 9
divisible by 4 / 8       last 2 / last 3 digits divisible by 4 / 8      7316: 16 -> by 4
divisible by 11          (odd places sum) - (even places sum) = 0, 11k  918082: 9-1+8-0+8-2 = 22 -> yes
number of factors        N = p^a x q^b x r^c -> (a+1)(b+1)(c+1)         360 = 2^3 3^2 5 -> 4x3x2 = 24
HCF x LCM                for two numbers: = product of the numbers      42 x 252 = 84 x 126
"largest" + "exactly"    HCF                                            biggest tile, biggest box
"smallest" + "together"  LCM                                            bells ring together again
same remainder r         HCF of the DIFFERENCES                         205, 359, 667 -> HCF(154, 308) = 154
remainder r in each      LCM + r                                        12, 15, 20, rem 5 -> 60 + 5 = 65
remainder of a product   multiply the remainders, reduce again          37 x 41 x 43 mod 9 = 1x5x7 = 35 -> 8
remainder of a power     find the cycle of remainders, use the place    3^50 mod 7: cycle 6, place 2 -> 2
unit digit of a power    2, 3, 7, 8 cycle in 4; 4, 9 cycle in 2;        7^95: 95 = 4x23 + 3 -> 7^3 -> 3
                         0, 1, 5, 6 never change
trailing zeros of n!     n/5 + n/25 + n/125 + ... (whole parts)         100! -> 20 + 4 = 24
```

🎬 **What you do, step by step.** Find the remainder when 3^50 is divided
by 7. You cannot work out 3^50 (it has 24 digits), so you walk the cycle,
carrying only the remainder each round.

```
step                                       remainder you hold after it
-----------------------------------------  ---------------------------------------
round 1: 3^1 = 3                           3 / 7 -> remainder 3
round 2: 3^2 -> 3 x 3 = 9                  9 = 7 + 2 -> remainder 2
round 3: 3^3 -> 2 x 3 = 6                  6 < 7 -> remainder 6
round 4: 3^4 -> 6 x 3 = 18                 18 = 14 + 4 -> remainder 4
round 5: 3^5 -> 4 x 3 = 12                 12 = 7 + 5 -> remainder 5
round 6: 3^6 -> 5 x 3 = 15                 15 = 14 + 1 -> remainder 1  <- back to 1: STOP
cycle found                                3, 2, 6, 4, 5, 1  (length 6, then it repeats)
place of power 50 in the cycle             50 = 6 x 8 + 2 -> place 2
read place 2 of the cycle                  remainder 2
check: 3^50 = (3^6)^8 x 3^2                1^8 x 9 = 9 -> 9 mod 7 = 2  (same)
answer                                     2
```

What if you divide the power by the divisor (50 / 7, leftover 1) instead of by
the cycle length (50 / 6, leftover 2)? You read place 1 and answer 3, which is
wrong.

## Learn

### 1. Types of numbers

1. **Natural numbers**: 1, 2, 3, ... (counting numbers).
2. **Whole numbers**: 0, 1, 2, 3, ... (natural numbers plus zero).
3. **Integers**: ..., -2, -1, 0, 1, 2, ... (whole numbers and their negatives).
4. **Rational numbers**: can be written p/q with q not 0: 3/4, -5, 0.75,
   0.333... Every terminating or repeating decimal is rational.
5. **Irrational numbers**: cannot be written as p/q: the square root of 2,
   pi. Their decimals never end and never repeat.
6. **Prime**: exactly two factors, 1 and itself: 2, 3, 5, 7, 11, 13, ...
   There are 25 primes below 100. **2 is the only even prime.**
7. **Composite**: more than two factors: 4, 6, 8, 9, ...
   **1 is neither prime nor composite.**
8. **Co-prime**: two numbers whose HCF is 1, like 8 and 15 (neither needs to
   be prime).

To test if a number like 191 is prime: check primes up to its square root
(13^2 = 169, 17^2 = 289, so check 2, 3, 5, 7, 11, 13). None divides 191, so it
is prime.

### 2. Divisibility rules from 2 to 13

| By | Rule | Example |
|---|---|---|
| 2 | last digit even | 3,458 |
| 3 | digit sum divisible by 3 | 5,481 -> 18 |
| 4 | last two digits divisible by 4 | 7,316 -> 16 |
| 5 | last digit 0 or 5 | 2,345 |
| 6 | divisible by 2 and by 3 | 1,254 (even, sum 12) |
| 7 | double the last digit, subtract from the rest; repeat | 3,654 -> 365 - 8 = 357 -> 35 - 14 = 21 |
| 8 | last three digits divisible by 8 | 9,128 -> 128 |
| 9 | digit sum divisible by 9 | 5,481 -> 18 |
| 10 | last digit 0 | 4,560 |
| 11 | alternate sum (odd places minus even places) is 0 or a multiple of 11 | 918,082 -> 22 |
| 12 | divisible by 3 and by 4 | 7,320 (sum 12, ends 20) |
| 13 | add 4 times the last digit to the rest; repeat | 2,197 -> 219 + 28 = 247 -> 24 + 28 = 52 = 4 x 13 |

Worked example: is 918,082 divisible by 11?
1. Digits from the left: 9, 1, 8, 0, 8, 2.
2. Alternate signs: 9 - 1 + 8 - 0 + 8 - 2 = 22.
3. 22 = 2 x 11, so yes. (918,082 = 11 x 83,462.)

For a composite divisor, split it into **co-prime** parts: 12 = 3 x 4 works,
but 12 = 2 x 6 does not (6 is divisible by 2 already).

### 3. Prime factorisation and the number of factors

Break the number into primes by repeated division.

Worked example: how many factors does 360 have?
1. 360 = 2 x 180 = 2 x 2 x 90 = 2 x 2 x 2 x 45 = 2^3 x 3^2 x 5^1.
2. Each factor uses 2 zero to three times (4 choices), 3 zero to two times
   (3 choices), 5 zero or one time (2 choices).
3. Number of factors = (3+1)(2+1)(1+1) = 4 x 3 x 2 = 24.

Slow safe method: list them in pairs (1 x 360, 2 x 180, 3 x 120, ...) and count.
It works but takes minutes. The formula takes seconds.

Shortcut fact: a number has an **odd** number of factors only if it is a perfect
square (36 has 9 factors because 6 x 6 pairs with itself).

### 4. HCF and LCM

**HCF** (highest common factor, also called GCD): the largest number that
divides all of them. **LCM** (least common multiple): the smallest number that
all of them divide.

Worked example: HCF and LCM of 84 and 126.
1. 84 = 2^2 x 3 x 7. 126 = 2 x 3^2 x 7.
2. HCF: take each common prime with its **smallest** power: 2^1 x 3^1 x 7 = 42.
3. LCM: take every prime with its **largest** power: 2^2 x 3^2 x 7 = 252.
4. Check: 42 x 252 = 10,584 = 84 x 126. (HCF x LCM = product, for two numbers.)

Fast HCF for big numbers (Euclid): HCF(a, b) = HCF(b, a mod b).
HCF(126, 84) -> HCF(84, 42) -> HCF(42, 0) = 42.

For fractions: HCF of fractions = HCF of numerators / LCM of denominators;
LCM of fractions = LCM of numerators / HCF of denominators.

### 5. HCF and LCM word problems: read the key word

1. **"Ring together", "meet again", "smallest number divisible by"**: LCM.
   Three bells ring every 6, 8 and 12 minutes and ring together at 9:00 AM.
   LCM(6, 8, 12) = 24, so they ring together again at 9:24 AM.
2. **"Largest tile", "biggest box", "greatest length that measures exactly"**:
   HCF. A floor is 4.8 m by 3.6 m. Work in cm: 480 and 360. HCF = 120, so the
   largest square tile is 120 cm, and the floor needs (480/120) x (360/120) =
   4 x 3 = 12 tiles.
3. **"Largest number that leaves the SAME remainder"**: HCF of the
   differences. For 205, 359 and 667: differences 154, 308, 462. HCF = 154.
   Check: each leaves remainder 51 when divided by 154.
4. **"Smallest number that leaves remainder r in each case"**: LCM + r.
   Divided by 12, 15 and 20 leaves 5 each time: LCM = 60, answer 65.
5. **"Leaves remainders 8, 11, 16 when divided by 10, 13, 18"**: the gaps
   10 - 8 = 13 - 11 = 18 - 16 = 2 are equal, so the answer is LCM - 2.

### 6. Remainders

Division: `dividend = divisor x quotient + remainder`, with
0 <= remainder < divisor. 100 = 7 x 14 + 2.

Rule: you may replace every number by its remainder **before** adding or
multiplying, and reduce at the end.

Worked example: remainder of 37 x 41 x 43 when divided by 9.
1. 37 mod 9 = 1, 41 mod 9 = 5, 43 mod 9 = 7.
2. Multiply the remainders: 1 x 5 x 7 = 35.
3. 35 mod 9 = 8. Answer: 8.

**Negative remainder trick**: 17 mod 18 can be written as -1. So 17^23 mod 18
= (-1)^23 = -1, which means 18 - 1 = 17. Odd power of -1 is -1, even power is +1.

### 7. Remainder of a big power: find the cycle

1. Compute the remainder of a^1, a^2, a^3, ... one round at a time, carrying
   only the remainder.
2. Stop when you get back to 1 (or to the first remainder): that is the cycle.
3. Divide the power by the **cycle length**. The leftover tells you the place
   in the cycle (leftover 0 means the last place).

Worked example: 2^100 divided by 7.
1. 2^1 -> 2, 2^2 -> 4, 2^3 -> 8 -> 1. Cycle: 2, 4, 1 (length 3).
2. 100 = 3 x 33 + 1, leftover 1.
3. Place 1 of the cycle: 2. Answer: 2.

### 8. Unit digit (last digit) of a power

Only the last digit of the base matters. The last digits cycle:

```
last digit 2:  2, 4, 8, 6        (cycle 4)
last digit 3:  3, 9, 7, 1        (cycle 4)
last digit 7:  7, 9, 3, 1        (cycle 4)
last digit 8:  8, 4, 2, 6        (cycle 4)
last digit 4:  4, 6              (cycle 2: odd power 4, even power 6)
last digit 9:  9, 1              (cycle 2: odd power 9, even power 1)
last digit 0, 1, 5, 6: always itself
```

Worked example: unit digit of 7^95.
1. Cycle of 7: 7, 9, 3, 1 (length 4).
2. 95 = 4 x 23 + 3, leftover 3.
3. Place 3: 3. Answer: 3.

Worked example: unit digit of 12^40 x 23^31.
1. 12^40: last digit 2, 40 = 4 x 10, leftover 0 -> last place -> 6.
2. 23^31: last digit 3, 31 = 4 x 7 + 3 -> place 3 -> 7.
3. 6 x 7 = 42 -> unit digit 2. Answer: 2.

### 9. Trailing zeros of n!

n! (n factorial) = 1 x 2 x 3 x ... x n. Each zero at the end comes from one
10 = 2 x 5. There are always more 2s than 5s, so count the 5s.

Worked example: zeros at the end of 125!.
1. 125 / 5 = 25 (multiples of 5 give one 5 each).
2. 125 / 25 = 5 (multiples of 25 give a second 5).
3. 125 / 125 = 1 (125 gives a third 5).
4. 125 / 625 = 0: stop.
5. Total: 25 + 5 + 1 = 31. Answer: 31.

Fast version: keep dividing by 5 and add the whole parts: 125 -> 25 -> 5 -> 1,
sum 31. For 100!: 20 + 4 = 24.

### 10. Traps

- **1 is prime.** It is not. And 2 is prime even though it is even.
- **Dividing the power by the divisor instead of the cycle length.** See the
  what-if above.
- **Leftover 0 in a cycle.** It means the LAST place of the cycle, not "no
  answer": 2^40 ends in 6.
- **HCF vs LCM mix-up.** "Largest" problems often still use HCF and
  "smallest" ones LCM, but read what is being measured: "least number of
  tiles" is still an HCF problem (biggest tile gives fewest tiles).
- **Counting only n/5 for trailing zeros.** 100! has 24 zeros, not 20.
- **Units mixed.** Convert 4.8 m and 360 cm to the same unit before HCF.
- **Splitting divisors that are not co-prime.** Test 24 with 3 and 8, not 4 and 6.

### 11. The 60-second method (exam checklist)

```
read the key word     largest / exactly / biggest tile        -> HCF
                      smallest / together / again             -> LCM
                      same remainder                          -> HCF of differences
                      remainder r in each                     -> LCM + r
                      remainder of a big product or power     -> reduce, then cycle
                      last digit                              -> unit-digit cycle (4 or 2)
                      zeros at the end of n!                  -> n/5 + n/25 + n/125
factor count          prime factorise, add 1 to each power, multiply
before you click      check the answer against one condition of the question
```

## Do it
Open the practice set: 12 questions on factors, HCF and LCM word problems,
remainders, cycles, unit digits and trailing zeros, in about 14 minutes. Save
answers with `answer <question-number> <value>`, for example `answer 7 31`.
Numbers only; option letters for option questions (`answer 8 d`).

## Check yourself
Take the quiz: choosing HCF or LCM, cycles of remainders and unit digits,
factor counts and trailing zeros.

## Interview angle
In OAs these are quick one-mark questions. In interviews they come back in
two ways. First as a puzzle asked aloud: "what is the last digit of 7^2026?"
or "how many zeros does 100! end with, and why?" The interviewer wants the
reason (count the 5s because 2s are more common), not a memorised number.
Second in coding rounds: Euclid's gcd, `lcm = a / gcd(a, b) * b` (divide first
to avoid overflow), modular exponentiation for `a^b mod m`, and counting
trailing zeros of n! in O(log n). Being able to explain the math behind the
code is what separates a strong answer from a copied one.
