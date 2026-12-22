---
id: aptitude-speed-math
title: Speed math for online assessments
track: aptitude
level: 0
minutes: 45
prerequisites: [aptitude-oa-strategy]
skills: [multiplication-tables, squares-cubes, fraction-percent-table, multiplication-shortcuts, near-base-multiplication, approximation, digit-sum-check, bodmas]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every quant question ends in arithmetic. In an OA you have about one minute a
question, and many tests either give no calculator or give an on-screen one
that is slower than your head for small numbers. If a percentage question
needs 17 x 24 and you take 40 seconds to multiply it on rough paper, you have
lost the question even though you knew the method. Speed math is not a topic
with its own questions (though simplification and approximation questions do
appear, usually 1-3 per quant section in TCS NQT, AMCAT and eLitmus-style
tests). It is the engine under every other topic: percentages, profit and
loss, interest, data interpretation.

This lesson gives you the facts to know by heart (tables to 20, squares to 30,
cubes to 15, the fraction-percent table), the five multiplication shortcuts,
approximation, the digit-sum check that catches mistakes in 5 seconds, and the
order of operations (VBODMAS).

## Picture
![diagram](diagram.d2)

The diagram is a decision map: look at the numbers in front of you, and it
tells you which shortcut to use, then how to check the answer.

## 💡 Understand it simply

🏠 **Real-life picture.** Think of Kumar, who runs a kirana shop and never uses
a calculator. Kumar knows the price chart by heart, counts from round Rs 100
notes and gives change, rounds a big bill to "about Rs 800" when a customer
only wants a rough idea, and before handing over the bill re-counts it in a
quick, rough way to catch a slip.

- tables, squares, cubes = the price chart Kumar knows by heart (no thinking, just recall)
- base = a round Rs 10 or Rs 100 note Kumar counts from (easy to multiply)
- deviation = how far a price is from that round note (+4 above, -3 below)
- shortcut = a trick that swaps a hard multiplication for an easy one (x25 is x100 then /4)
- approximation = rounding the bill when only a rough total is needed (options far apart)
- digit sum = the quick re-count at the end (catches most slips in seconds)
- VBODMAS = the order Kumar adds up a bill: brackets first, then "of", then x and /, then + and -

The shortcuts to keep in your pocket:

```
shortcut              plain meaning                          example
--------------------  -------------------------------------  ---------------------------------------
x 5                   x 10, then halve                       48 x 5 = 480 / 2 = 240
x 25                  x 100, then divide by 4                48 x 25 = 4800 / 4 = 1200
x 125                 x 1000, then divide by 8               64 x 125 = 64000 / 8 = 8000
x 9                   x 10, then subtract the number         37 x 9 = 370 - 37 = 333
x 99                  x 100, then subtract the number        345 x 99 = 34500 - 345 = 34155
x 11 (2 digits ab)    a, a+b, b  (carry if a+b > 9)          73 x 11 = 7 | 10 | 3 -> 803
square of n5          n x (n+1), then write 25               65^2: 6 x 7 = 42 -> 4225
near base 100         (100+a)(100+b) = 100(100+a+b) + ab     104 x 97 = 100 x 101 - 12 = 10088
around a middle       (m+d)(m-d) = m^2 - d^2                 47 x 53 = 2500 - 9 = 2491
digit sum check       digit sum of answer = digit sum of     104 -> 5, 97 -> 7, 5 x 7 = 35 -> 8
                      (digit sums multiplied)                10088 -> 17 -> 8  (match)
```

🎬 **What you do, step by step.** Priya buys 104 packets of biscuits at Rs 97
each. Kumar works out the bill with base 100 and checks it with digit sums.

```
step                                        numbers you hold after it
------------------------------------------  ----------------------------------------------
pick a base close to both numbers           base = 100
deviation of 104 from 100                   +4  (4 above)
deviation of 97 from 100                    -3  (3 below)
cross-add: 104 + (-3)  (or 97 + 4)          101   (both ways give 101: a free check)
multiply by the base                        101 x 100 = 10100
multiply the deviations                     (+4) x (-3) = -12
combine                                     10100 - 12 = 10088
CHECK with digit sums
digit sum of 104                            1 + 0 + 4 = 5
digit sum of 97                             9 + 7 = 16 -> 1 + 6 = 7
multiply them                               5 x 7 = 35 -> 3 + 5 = 8
digit sum of the answer 10088               1 + 0 + 0 + 8 + 8 = 17 -> 1 + 7 = 8
compare                                     8 = 8 -> answer passes
bill                                        Rs 10,088
```

What if you forget the sign of the deviations and add +12 instead of -12?
You write 10112, and the digit-sum check catches it: 10112 -> 5, not 8.

## Learn

### 1. Know these by heart (the price chart)

Most "slow math" is not slow thinking, it is slow recall. Learn these until
they come without effort. Ten minutes a day for two weeks is enough.

**Tables 11 to 20** (you already know 1 to 10):

```
  x     1    2    3    4    5    6    7    8    9   10
 11    11   22   33   44   55   66   77   88   99  110
 12    12   24   36   48   60   72   84   96  108  120
 13    13   26   39   52   65   78   91  104  117  130
 14    14   28   42   56   70   84   98  112  126  140
 15    15   30   45   60   75   90  105  120  135  150
 16    16   32   48   64   80   96  112  128  144  160
 17    17   34   51   68   85  102  119  136  153  170
 18    18   36   54   72   90  108  126  144  162  180
 19    19   38   57   76   95  114  133  152  171  190
 20    20   40   60   80  100  120  140  160  180  200
```

If you forget one, split the number: 17 x 8 = 10 x 8 + 7 x 8 = 80 + 56 = 136.
Or go from a round number: 19 x 7 = 20 x 7 - 7 = 140 - 7 = 133.

### 2. Squares and cubes to remember

**Squares 1 to 30:**

```
 1   1    6  36   11 121   16 256   21 441   26 676
 2   4    7  49   12 144   17 289   22 484   27 729
 3   9    8  64   13 169   18 324   23 529   28 784
 4  16    9  81   14 196   19 361   24 576   29 841
 5  25   10 100   15 225   20 400   25 625   30 900
```

Useful facts: a perfect square never ends in 2, 3, 7 or 8, so if an option
for "a square number" ends in 7, cross it out. Squares also give square roots
fast: since 43^2 = 1849, the square root of 1850 is just above 43.

**Cubes 1 to 15:**

```
 1    1    6   216   11  1331
 2    8    7   343   12  1728
 3   27    8   512   13  2197
 4   64    9   729   14  2744
 5  125   10  1000   15  3375
```

### 3. The fraction to percent table

This is the most used table in all of quant:

```
1/2  = 50%        1/8  = 12.5%      1/14 = 7.14%      1/20 = 5%
1/3  = 33.33%     1/9  = 11.11%     1/15 = 6.67%
1/4  = 25%        1/10 = 10%        1/16 = 6.25%
1/5  = 20%        1/11 = 9.09%      1/17 = 5.88%
1/6  = 16.67%     1/12 = 8.33%      1/18 = 5.56%
1/7  = 14.29%     1/13 = 7.69%      1/19 = 5.26%
```

Multiples follow: 3/8 = 3 x 12.5% = 37.5%; 5/6 = 100% - 16.67% = 83.33%;
2/7 = 28.57%. When a question says 12.5% of 640, think 1/8 of 640 = 80.

### 4. Multiplying by 5, 25, 125, 9 and 99

The idea: 5 = 10/2, 25 = 100/4, 125 = 1000/8, 9 = 10 - 1, 99 = 100 - 1.

Worked example: 48 x 25.
1. Write 48 x 100 = 4800.
2. Divide by 4: 4800 / 4 = 1200.
3. Answer: 1200.

Worked example: 345 x 99.
1. 345 x 100 = 34500.
2. Subtract 345 once: 34500 - 345 = 34155.
3. Answer: 34155.

### 5. Multiplying by 11

For a two-digit number ab: write a, then a + b, then b.

Worked example: 73 x 11.
1. Outer digits: 7 _ 3.
2. Middle: 7 + 3 = 10. Write 0 and carry 1 to the 7.
3. Answer: 8 0 3 = 803.

For three digits abc: a, a+b, b+c, c (with carries). 324 x 11 = 3 | 5 | 6 |
4 = 3564.

### 6. Squaring a number ending in 5

For n5 (n is the digits before the 5): multiply n by the next number, then
write 25.

Worked example: 65^2.
1. n = 6, next number 7, 6 x 7 = 42.
2. Write 25 after it: 4225.
3. Answer: 4225. Same for 115^2: 11 x 12 = 132, so 13225.

### 7. Near-base multiplication

When both numbers sit near a round base (10, 100, 1000), use their distance
from the base.

Worked example (both below): 96 x 98.
1. Base 100. Deviations: -4 and -2.
2. Cross: 96 - 2 = 94 (or 98 - 4 = 94).
3. 94 x 100 = 9400.
4. Deviations multiplied: (-4)(-2) = +8.
5. 9400 + 8 = 9408. Answer: 9408.

Worked example (one above, one below): 96 x 103.
1. Deviations: -4 and +3.
2. Cross: 96 + 3 = 99, so 9900.
3. Deviations multiplied: (-4)(+3) = -12.
4. 9900 - 12 = 9888. Answer: 9888.

Worked example (both above): 112 x 108.
1. Deviations: +12, +8. Cross: 112 + 8 = 120, so 12000.
2. 12 x 8 = 96. 12000 + 96 = 12096. Answer: 12096.

Slow safe method for comparison: 112 x 108 = 112 x 100 + 112 x 8 = 11200 +
896 = 12096. Same answer, more writing.

### 8. Numbers around a middle

If two numbers are equally far from a round middle, use (m + d)(m - d) = m^2 - d^2.

Worked example: 47 x 53.
1. Middle 50, distance 3.
2. 50^2 - 3^2 = 2500 - 9 = 2491. Answer: 2491.

### 9. Approximation: read the options first

If the options are far apart, round every number to something friendly, work
it out, and pick the nearest option.

Worked example: 49.8% of 1203 + 24.9 x 8.03 is about? Options: 700, 760, 800, 840.
1. 49.8% is about 50%, 1203 is about 1200: 50% of 1200 = 600.
2. 24.9 is about 25, 8.03 is about 8: 25 x 8 = 200.
3. 600 + 200 = 800. Answer: 800 (exact value 799.04).

Rules for safe rounding:
- Round one number up and the other down in a product when you can; the
  errors cancel.
- Do not approximate when options are close (like 798, 799, 800, 801). Then
  use the last digit or an exact method.

### 10. The digit-sum check (casting out nines)

The digit sum of a number is its digits added again and again until one digit
is left (9 counts as 0, so you can drop 9s). It survives +, - and x:

```
digit sum of (A x B)  =  digit sum of (digit sum of A x digit sum of B)
```

Worked example: is 4378 x 29 = 126962?
1. 4378: 4 + 3 + 7 + 8 = 22 -> 4.
2. 29: 2 + 9 = 11 -> 2.
3. 4 x 2 = 8.
4. 126962: 1 + 2 + 6 + 9 + 6 + 2 = 26 -> 8.
5. 8 = 8, so the answer passes. If an option gives 8 and another gives 7,
   you can pick without multiplying at all.

Limits: the check misses a swap of two digits (126962 vs 129662 have the same
sum). Use it to catch slips and to remove options, not as proof.

### 11. VBODMAS: the order of operations

```
V  vinculum (a bar over numbers)   do what is under the bar first
B  brackets  ( ) then { } then [ ] innermost first
O  of                              "of" means multiply, done before / and x
D  M  divide and multiply          left to right, in the order they appear
A  S  add and subtract             left to right, in the order they appear
```

Worked example: 48 / 6 x 2 + 3^2 - [12 - (8 - 2)].
1. Innermost bracket: 8 - 2 = 6.
2. Next bracket: 12 - 6 = 6.
3. Power: 3^2 = 9.
4. Left to right, / and x: 48 / 6 = 8, then 8 x 2 = 16.
5. Left to right, + and -: 16 + 9 = 25, then 25 - 6 = 19.
6. Answer: 19.

Worked example with "of": 1/2 of 40 / 4.
1. "of" first: 1/2 of 40 = 20.
2. Then 20 / 4 = 5. Answer: 5. (If you did 40 / 4 first and then halved, you
   would also get 5 here, but with "of" in longer expressions the order
   matters: 80 / 1/4 of 8 = 80 / 2 = 40, while 80 / (1/4) x 8 would be 2560.)

### 12. Traps

- **Division before multiplication always?** No. They have equal rank, go left
  to right: 24 / 4 x 2 = 12, not 3.
- **Sign of the deviation product.** One above and one below the base means
  you SUBTRACT the product.
- **Carry in the x 11 trick.** 85 x 11 is 935, not 8135.
- **Over-approximating when options are close.** Check the gap between
  options before rounding.
- **Percent vs fraction mix-up.** 1/8 is 12.5%, not 0.125%.
- **Squares of numbers ending in 5 with two digits in front.** 125^2 uses
  12 x 13 = 156, giving 15625.

### 13. The 60-second method (exam checklist)

```
look at the options     far apart? -> approximate. close? -> exact
look at the numbers     near 100 / 1000?          -> near-base
                        ends in 5, squared?       -> n(n+1) then 25
                        x 5, 25, 125, 9, 99, 11?  -> shortcut
                        equal distance from a middle? -> m^2 - d^2
fractions or percents   switch to the fraction table (12.5% = 1/8)
long expression         VBODMAS: bar, brackets, of, / x left-right, + - left-right
before you click        digit-sum check or last-digit check against the options
```

## Do it
Open the practice set: 12 questions (tables, squares and cubes, the
shortcuts, near-base multiplication, approximation, the digit-sum check and
VBODMAS) in about 12 minutes. Do them without a calculator. Save answers with
`answer <question-number> <value>`, for example `answer 2 4225`. Numbers
without units, option letters for option questions (`answer 9 c`).

## Check yourself
Take the quiz: which shortcut fits which numbers, the order of operations,
and catching a wrong answer with the digit-sum check.

## Interview angle
Speed math rarely appears as its own interview question, but it shows up
every time an interviewer asks you to estimate aloud: "about how many requests
a day is 300 per second?" (300 x 86,400 is about 300 x 90,000 = 27 million,
exact 25.9 million). Interviewers notice whether you round sensibly, say your
rounding out loud, and sanity-check the result. In an AI-pair round, they
watch whether you catch an AI's arithmetic slip instead of trusting it: a
digit-sum or last-digit check is a 5-second habit that looks very sharp.
