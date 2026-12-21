---
id: aptitude-percentages
title: Percentages
track: aptitude
level: 0
minutes: 50
prerequisites: [aptitude-speed-math]
skills: [percent-of, percent-change, percent-multiplier, base-change, successive-percent, compound-growth, expenditure-consumption, percent-word-problems]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Percentages are the single most used idea in quantitative aptitude. Usually
2-4 questions in a quant section are pure percentage questions (TCS NQT
numerical ability, Infosys, Accenture cognitive, Wipro, Cognizant, Capgemini,
AMCAT and eLitmus-style tests), and many more depend on them: profit and loss,
discount, simple and compound interest, data interpretation tables and charts.
If percentages are slow, half the quant paper is slow.

The good news: almost every percentage question uses one of six ideas: a
percent as a fraction, percent change, the multiplier, change of base,
successive change, and price x consumption. This lesson builds each one with a
slow safe method and a fast exam shortcut.

## Picture
![diagram](diagram.d2)

The diagram shows the multiplier idea: every percentage change is "multiply by
something", and chains of changes are chains of multiplications.

## 💡 Understand it simply

🏠 **Real-life picture.** Think of **paise in a rupee**. One rupee has 100
paise. "15 percent" just means "15 paise out of every rupee". A 10% fee hike on
your hostel mess bill means every rupee of the OLD bill gets 10 more paise, so
every old rupee becomes Rs 1.10. Next year's hike is counted on the NEW bill,
so the new rupees also get 10 paise each, and the hike itself grows.

- percent (%) = paise out of every rupee (15% = 15 paise per rupee = 15/100)
- base = the amount whose rupees you are counting paise on (always "the old value" or "the value after 'of' / 'than'")
- percent change = paise added or removed per rupee of the OLD amount
- multiplier = what one old rupee becomes (up 10%: Rs 1.10; down 20%: Rs 0.80)
- successive change = a second change counted on the NEW amount, not the old one
- compound growth = the same change repeated every year on the latest amount
- percentage point = a plain difference between two percents (8% to 10% is 2 points, but a 25% rise)

The formulas and shortcuts:

```
idea                    plain meaning                                  example
----------------------  ---------------------------------------------  ----------------------------------------
x% of y                 x/100 x y                                      35% of 240 = 84
x% of y = y% of x       swap when one side is easy                     16% of 25 = 25% of 16 = 4
what % is A of B        A / B x 100                                    45 of 180 -> 25%
percent change          (new - old) / old x 100                        800 -> 920: 120/800 = 15%
multiplier              up r%: x (1 + r/100), down r%: x (1 - r/100)   +20% -> x 1.2, -15% -> x 0.85
reverse (find old)      old = new / multiplier                         640 after -20% -> 640/0.8 = 800
change of base          A is r% more than B -> B is r/(100+r) less     25% more -> 25/125 = 20% less
                        A is r% less than B -> B is r/(100-r) more     20% less -> 20/80 = 25% more
successive a%, b%       net = a + b + ab/100 (use minus for falls)     +20, -10 -> 20 - 10 - 2 = +8%
same change n times     final = start x (1 + r/100)^n                  20000 x 1.1^3 = 26620
expenditure             spend = price x consumption                    price +25% -> cut use by 25/125 = 20%
```

🎬 **What you do, step by step.** Ravi's mess bill is Rs 20,000 a year. The
fee rises 10% every year. What is it after 3 years?

```
step                                        bill you hold after it
------------------------------------------  ----------------------------------------
start                                       Rs 20,000
year 1: 10% of 20,000 = 2,000               20,000 + 2,000 = Rs 22,000
year 2: 10% of 22,000 = 2,200 (new base!)   22,000 + 2,200 = Rs 24,200
year 3: 10% of 24,200 = 2,420 (new base!)   24,200 + 2,420 = Rs 26,620
3 years done: stop                          Rs 26,620
check with the multiplier                   20,000 x 1.1 x 1.1 x 1.1 = 20,000 x 1.331 = 26,620
total rise                                  6,620 on 20,000 = 33.1%  (not 30%)
check with the successive formula           10 + 10 + 10x10/100 = 21% for 2 years,
                                            then 21 + 10 + 21x10/100 = 33.1% for 3 years
```

What if you simply add 10% three times and say "30% of 20,000"? You get Rs
26,000 and lose the 620 that the hikes earned on earlier hikes, which is
exactly the wrong option examiners put next to 26,620.

## Learn

### 1. What a percent is

"Percent" means "per hundred". 15% = 15/100 = 0.15. Every percent is a
fraction, and every fraction is a percent: multiply by 100.

Use the fraction table from the speed math lesson. The most used ones:

```
50% = 1/2     25% = 1/4     20% = 1/5      12.5% = 1/8     10% = 1/10
33.33% = 1/3  66.67% = 2/3  16.67% = 1/6   37.5% = 3/8     8.33% = 1/12
```

When you see 12.5%, think "divide by 8". When you see 16.67%, think "divide
by 6". This turns most percentage questions into one division.

### 2. Finding x% of y

**Slow safe method:** x/100 x y.

**Fast split method:** build the percent out of easy pieces: 10% (move the
decimal one place), 5% (half of 10%), 1% (move it two places).

Worked example: 35% of 240.
1. 10% of 240 = 24, so 30% = 72.
2. 5% = half of 24 = 12.
3. 35% = 72 + 12 = 84. Answer: 84.

**Swap trick:** x% of y = y% of x, because both are xy/100.
16% of 25 is hard, 25% of 16 is a quarter of 16 = 4. Answer: 4.

### 3. What percent is A of B

Divide the part by the whole and multiply by 100.

Worked example: Anu scored 45 out of 60.
1. 45 / 60 = 3/4.
2. 3/4 = 75%. Answer: 75%.

The **whole** is the thing after "of": "what percent of 60 is 45" has whole 60.

### 4. Percent change and the multiplier

`percent change = (new - old) / old x 100`. The base is always the **old**
value.

Worked example: a phone price goes from Rs 800 to Rs 920.
1. Change = 920 - 800 = 120.
2. 120 / 800 = 0.15 = 15%. Answer: a 15% increase.

The **multiplier** is the key fast tool. Increase by r%: multiply by
(1 + r/100). Decrease by r%: multiply by (1 - r/100).

```
+10% -> x 1.10    +25% -> x 1.25    -20% -> x 0.80    -12.5% -> x 0.875 (7/8)
```

Worked example: a Rs 1,200 fan is 15% cheaper in a sale.
1. Multiplier 0.85.
2. 1,200 x 0.85 = 1,020. Answer: Rs 1,020.

**Percent vs percentage points.** A bank rate goes from 8% to 10%. That is a
rise of 2 percentage points, but a 25% rise in the rate (2/8 = 25%). Questions
and news reports mix these up on purpose.

### 5. Going backwards: finding the original

If you know the value AFTER a change, divide by the multiplier.

Worked example: after a 20% discount, a shirt costs Rs 640. Original price?
1. Multiplier for -20% is 0.8.
2. Original = 640 / 0.8 = 800. Answer: Rs 800.
3. Check: 20% of 800 = 160, 800 - 160 = 640.

Trap: adding 20% to 640 gives 768, which is wrong, because the 20% was taken
from 800, not from 640.

### 6. Change of base: "more than" vs "less than"

If A is 25% more than B, is B 25% less than A? No.

Worked example with numbers: let B = 100.
1. A is 25% more: A = 125.
2. B is less than A by 25. The base is now A = 125.
3. 25 / 125 = 20%. So B is 20% less than A.

Formula: if A is r% more than B, then B is `r / (100 + r) x 100` % less than A.
If A is r% less than B, then B is `r / (100 - r) x 100` % more than A.

```
r% more   ->  less by          r% less   ->  more by
10%           9.09% (1/11)     10%           11.11% (1/9)
20%           16.67% (1/6)     20%           25%
25%           20%              25%           33.33%
50%           33.33%           50%           100%
```

### 7. Successive change

Two changes in a row: the second works on the NEW amount.

**Slow safe method:** multiply the multipliers.
**Fast formula:** net change = a + b + ab/100 (put a minus sign on a fall).

Worked example: a salary is raised 20% and then cut 20%.
1. Multipliers: 1.2 x 0.8 = 0.96.
2. 0.96 means a 4% fall.
3. Formula check: 20 + (-20) + (20 x -20)/100 = 0 - 4 = -4%. Answer: a 4% loss.

Worked example: price up 20%, then down 10%.
1. 20 - 10 + (20 x -10)/100 = 10 - 2 = 8. Answer: up 8%.

For three changes, combine the first two, then combine that result with the
third.

### 8. Repeated change: growth and depreciation

The same r% every year for n years: `final = start x (1 + r/100)^n` for
growth, `(1 - r/100)^n` for depreciation (losing value).

Worked example: a town of 50,000 grows 10% a year. After 2 years?
1. 50,000 x 1.1 = 55,000.
2. 55,000 x 1.1 = 60,500. Answer: 60,500.

Worked example: a bike bought for Rs 80,000 loses 20% of its value every year.
Value after 3 years?
1. Multiplier 0.8 each year: 0.8^3 = 0.512.
2. 80,000 x 0.512 = 40,960. Answer: Rs 40,960.

Backwards: if the population is 26,620 now after 3 years of 10% growth, 3
years ago it was 26,620 / 1.331 = 20,000.

### 9. Expenditure = price x consumption

What you spend = price x quantity used. If one goes up and you want to spend
the same, the other must go down.

Worked example: the price of rice rises 25%. By how much must a family cut its
use to keep spending the same?
1. Spend stays fixed, so consumption must be multiplied by 1/1.25 = 0.8.
2. 0.8 means a 20% cut. Answer: 20%.
3. Shortcut: r / (100 + r) x 100 = 25/125 x 100 = 20%. Same change-of-base
   formula as section 6.

If price falls 20%, the family can use 20/80 = 25% more for the same money.

If price rises 20% and the family cuts use by only 10%, spending changes by
1.2 x 0.9 = 1.08, a rise of 8%.

### 10. Election and exam problems

**Elections (two candidates).** The winner's share minus the loser's share,
in percent, equals the winning margin in votes.

Worked example: the winner gets 62% of the valid votes and wins by 6,000.
1. Loser gets 38%. Gap = 62 - 38 = 24%.
2. 24% of valid votes = 6,000, so 1% = 250, and valid votes = 25,000.
   Answer: 25,000.

With invalid votes: 20% of the votes polled are invalid. The winner gets 60%
of the valid votes and wins by 2,400. Total polled?
1. Gap among valid votes = 60 - 40 = 20%. 20% of valid = 2,400, so valid =
   12,000.
2. Valid is 80% of polled, so polled = 12,000 / 0.8 = 15,000. Answer: 15,000.

**Exams.** Passing marks = a percent of the maximum.

Worked example: you need 35% to pass. Kumar scores 210 and fails by 35 marks.
1. Pass mark = 210 + 35 = 245.
2. 245 is 35% of max, so max = 245 / 0.35 = 700. Answer: 700.

Two subjects: 70% pass English, 60% pass Maths, 15% fail both. If 360 pass
both, how many students?
1. Fail English 30%, fail Maths 40%, fail both 15%.
2. Fail at least one = 30 + 40 - 15 = 55%. Pass both = 45%.
3. 45% = 360, so 100% = 800. Answer: 800.

### 11. Traps

- **Wrong base.** Percent change uses the OLD value. "A is what percent less
  than B" uses B.
- **Adding successive percents.** +10% then +10% is 21%, not 20%. +20% then
  -20% is -4%, not 0.
- **Reverse by adding back.** 640 after a 20% discount is from 800, not 768.
- **Percent vs percentage points.** 8% to 10% is 2 points, a 25% rise.
- **Invalid votes.** The percent split is usually of VALID votes; convert to
  votes polled at the end.
- **Counting "fail both" twice** in two-subject problems.

### 12. The 60-second method (exam checklist)

```
1. find the base         old value / the value after "of" or "than"
2. convert              percent -> fraction from the table (12.5% = 1/8)
3. one change           multiplier: x (1 +/- r/100)
4. two changes          a + b + ab/100   (minus sign for a fall)
5. n equal changes      start x multiplier^n
6. know the end value   divide by the multiplier, never add back
7. more/less than       r/(100 + r) or r/(100 - r)
8. price x use          keep spend fixed -> cut = r/(100 + r)
9. check                plug your answer back into the first sentence
```

## Do it
Open the practice set: 12 questions on percent of, percent change, change of
base, successive change, growth and depreciation, price and consumption,
elections and exams, in about 15 minutes. Save answers with
`answer <question-number> <value>`, for example `answer 5 60500`. Numbers only
(no % sign needed), option letters for option questions (`answer 2 d`).

## Check yourself
Take the quiz: bases, multipliers, successive changes and reverse problems.

## Interview angle
In OAs percentages are speed questions: the multiplier and the fraction table
win them. In interviews they come back as business and data sense:
"our sign-ups grew 20% last month and dropped 20% this month, are we back
where we started?" (no, down 4%), "the error rate went from 2% to 3%, how
would you report that?" (1 percentage point, or a 50% relative rise; say
which). In HR rounds a salary negotiation question can hide the same trap: a
30% hike on a lower base is not the same as a 20% hike on a higher one.
Interviewers notice whether you name the base out loud before computing.
