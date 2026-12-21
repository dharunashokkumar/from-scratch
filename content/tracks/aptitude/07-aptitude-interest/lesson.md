---
id: aptitude-interest
title: Simple and compound interest
track: aptitude
level: 1
minutes: 45
prerequisites: [aptitude-percentages]
skills: [simple-interest, compound-interest, compounding-periods, ci-si-difference, effective-rate, instalments]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Interest questions appear in almost every campus OA: TCS NQT numerical ability,
Infosys, Accenture cognitive, Wipro, Cognizant, Capgemini and AMCAT/eLitmus
style tests usually have 1-2 questions on simple interest (SI) or compound
interest (CI), and the "difference between CI and SI" question is a favourite
because it has a 20-second shortcut. Outside the exam, this is the maths of
your education loan, a fixed deposit, an EMI and a credit card bill, so
interviewers for fintech and banking-tech roles like to ask it aloud too.

## Picture
![diagram](diagram.d2)

The diagram puts SI and CI side by side for the same deposit, year by year, and
lists the shortcuts you reach for in each case.

## 💡 Understand it simply

🏠 **Real-life picture.** Priya puts Rs 10,000 in a bank fixed deposit. The bank
uses Priya's money and pays Priya "rent" for it every year. There are two kinds of
deposit at the counter.

- principal (P) = the money Priya hands over at the start (the amount that earns rent)
- rate (R% per annum) = the rent per Rs 100 per year (10% means Rs 10 on every Rs 100)
- time (T or n) = how many years the money stays in the bank
- interest = the rent the bank pays (money Priya earns)
- amount (A) = principal + interest (what Priya gets back at the end)
- simple interest = the rent is paid out to Priya each year and the deposit stays 10,000 (rent on the first amount only)
- compound interest = the rent is put back into the deposit, so next year's rent is on a bigger amount (rent on rent)
- compounding period = how often the bank adds the rent back (yearly, half-yearly, quarterly)

Formulas and shortcuts:

```
name                       formula                                 example (P = 10,000, R = 10%)
-------------------------  --------------------------------------  -----------------------------------
simple interest            SI = P x R x T / 100                    3 years: 10000 x 10 x 3 / 100 = 3000
amount (SI)                A = P + SI                              13000
compound amount, yearly    A = P x (1 + R/100)^n                   3 years: 10000 x 1.1^3 = 13310
compound interest          CI = A - P                              3310
half-yearly                rate R/2 per period, 2n periods         1 year: 10000 x 1.05^2 = 11025
quarterly                  rate R/4 per period, 4n periods         1 year: 10000 x 1.025^4 = 11038.13
CI - SI for 2 years        P x (R/100)^2                           10000 x 0.01 = 100
CI - SI for 3 years        P x (R/100)^2 x (3 + R/100)             10000 x 0.01 x 3.1 = 310
SI doubling time           100 / R years                           10% -> 10 years
CI doubling (rule of 72)   about 72 / R years (estimate only)      10% -> about 7.2 years (true: 7.27)
CI pattern                 doubles in t -> 4x in 2t -> 8x in 3t    2x in 5 years -> 8x in 15 years
```

🎬 **What you do, step by step.** Priya deposits Rs 10,000 at 10% per annum for
3 years. Find the SI, the CI (compounded yearly) and the difference.

```
step you take                          simple interest (SI)                 compound interest (CI)
-------------------------------------  -----------------------------------  ------------------------------------
start                                  deposit 10000                        deposit 10000
year 1: rent = 10% of the deposit      rent 1000, paid out; deposit 10000   rent 1000, added; deposit 11000
                                       total SI so far 1000                 total CI so far 1000
year 2: rent = 10% of the deposit      rent 1000 (still on 10000)           rent 1100 (on 11000); deposit 12100
                                       total SI so far 2000                 total CI so far 2100
year 3: rent = 10% of the deposit      rent 1000 (still on 10000)           rent 1210 (on 12100); deposit 13310
                                       total SI so far 3000                 total CI so far 3310
3 years done -> stop                   SI = 3000, amount 13000              CI = 3310, amount 13310
difference                             CI - SI = 3310 - 3000 = 310
check with formulas                    SI: 10000 x 10 x 3 / 100 = 3000      CI: 10000 x 1.1^3 - 10000 = 3310
check the shortcut                     10000 x (10/100)^2 x (3 + 0.1) = 100 x 3.1 = 310
```

What if the bank compounds half-yearly and you forget to halve the rate? You
would compute 10000 x 1.1^6 = 17,715.61 and claim CI of 7,715.61, more than
double the truth; the right half-yearly amount is 10000 x 1.05^6 = 13,400.96.

## Learn

### 1. Words you need

1. **Principal (P)**: the money lent or deposited at the start.
2. **Rate (R)**: percent per year ("per annum", written p.a.) unless the
   question says otherwise.
3. **Time (T)**: in years. Convert months: 6 months = 1/2 year, 9 months = 3/4
   year, 73 days = 73/365 = 1/5 year.
4. **Interest**: the extra money. **Amount**: principal + interest.

### 2. Simple interest: rent on the first amount only

SI = P x R x T / 100. The interest is the same every year.

Worked example (find SI): Ravi deposits Rs 6,000 at 8% p.a. for 3 years.
1. One year's interest = 8% of 6000 = 480.
2. Three years = 3 x 480 = 1440.
3. Amount = 6000 + 1440 = 7440.

The same formula has four letters, so you can find any one of them.

Worked example (find the rate): Rs 5,000 earns Rs 900 SI in 3 years.
1. Interest per year = 900 / 3 = 300.
2. 300 out of 5000 = 6%.
3. Formula check: R = 100 x SI / (P x T) = 90000 / 15000 = 6.

Worked example (find the time): Rs 2,000 at 5% earns Rs 500. Each year gives
100, so it takes 500 / 100 = 5 years.

Worked example (find the principal from the amount): a sum amounts to Rs 7,280
in 4 years at 10% SI.
1. In 4 years at 10%, the amount is 100% + 40% = 140% of P.
2. P = 7280 / 1.4 = 5200.

The trap: taking 40% of 7280 and subtracting it (giving 4368). Interest is on P,
not on the amount.

### 3. Two amounts given (very common)

"A sum at SI amounts to Rs 6,600 in 2 years and Rs 7,200 in 4 years. Find the
rate."
1. Between year 2 and year 4 the amount grew by 7200 - 6600 = 600.
2. That is 2 years of interest, so one year's interest = 300.
3. Go back 2 years from 6600: P = 6600 - 2 x 300 = 6000.
4. Rate = 300 / 6000 = 5%.

### 4. Doubling and tripling under SI

A sum doubles when the interest equals P, so R x T = 100.
- Doubles in T = 100 / R years. At 12.5% it doubles in 8 years.
- Triples when interest = 2P, so R x T = 200.
- "A sum doubles in 8 years at SI. In how many years will it become 4 times?"
  It needs interest 3P, so 3 x 8 = 24 years (not 16; SI grows in a straight line).

### 5. Compound interest: rent on rent

Each year's interest is added to the deposit, and the next year's interest is on
the bigger number. So A = P x (1 + R/100)^n.

Worked example: Rs 5,000 at 10% for 2 years.
1. Year 1: 10% of 5000 = 500, deposit 5500.
2. Year 2: 10% of 5500 = 550, deposit 6050.
3. CI = 6050 - 5000 = 1050. (Formula: 5000 x 1.21 = 6050.)

Fast tip: memorise the multipliers you see most.

```
1.1^2 = 1.21     1.1^3 = 1.331     1.05^2 = 1.1025     1.2^2 = 1.44
1.05^3 = 1.157625                  1.2^3 = 1.728       1.25^2 = 1.5625
```

Different rates in different years: multiply each year's multiplier. Rs 10,000
at 10% in year 1 and 20% in year 2: 10000 x 1.1 x 1.2 = 13200.

Reverse: "a sum becomes 1.21 times itself in 2 years at CI; find the rate". 1.21 =
1.1^2, so R = 10%.

### 6. Half-yearly and quarterly compounding

When the bank adds interest more often, cut the rate and multiply the periods.

1. Half-yearly: rate R/2 per period, periods = 2 x years.
2. Quarterly: rate R/4 per period, periods = 4 x years.

Worked example: Rs 8,000 at 10% p.a. compounded half-yearly for 1 year.
1. Rate per half-year = 5%, periods = 2.
2. A = 8000 x 1.05^2 = 8000 x 1.1025 = 8820.
3. CI = 820. (Yearly compounding would give only 800.)

Worked example: Rs 16,000 at 20% p.a. compounded quarterly for 6 months.
1. Rate per quarter = 5%, periods = 2 (6 months = 2 quarters).
2. A = 16000 x 1.1025 = 17640, CI = 1640.

### 7. Effective annual rate

"20% p.a. compounded half-yearly" really grows money by 1.1 x 1.1 = 1.21 in a
year, which is the same as 21% compounded yearly. That 21% is the **effective
rate**. For 12% compounded quarterly: 1.03^4 = 1.1255 (to 4 places), about 12.55%.
Use it to compare two loan offers.

### 8. The CI - SI difference shortcut

For the same P and R:
- 2 years: CI - SI = P x (R/100)^2. The difference is just "interest on the first
  year's interest".
- 3 years: CI - SI = P x (R/100)^2 x (3 + R/100).

Worked example: CI - SI on Rs 12,000 at 5% for 2 years = 12000 x 0.0025 = 30.

Worked example (reverse): the difference for 2 years at 10% is Rs 45. Find P.
1. 45 = P x 0.01.
2. P = 4500.

Worked example (3 years): P = 10,000, R = 10%: 10000 x 0.01 x 3.1 = 310 (the
same 310 as the trace above).

### 9. Doubling under CI and the rule of 72

Under CI money grows by multiplying, so the pattern is powers:
- If a sum doubles in 5 years, it becomes 4 times in 10 years and 8 times in 15.
- If it becomes 3 times in 4 years, it becomes 9 times in 8 years.

The **rule of 72** says money at R% compound doubles in about 72 / R years. At 8%,
about 9 years (true value about 9.01). It is an **estimate** for talking and
checking, never an exact answer. In an OA, use it only to eliminate options that
are far off.

### 10. Finding the rate or the time under CI

Under CI you cannot divide by the years. Compare the amount with P and look for
a known power.

Worked example (rate): Rs 6,250 becomes Rs 7,840 in 2 years at CI. Find the rate.
1. 7840 / 6250 = 1.2544.
2. Which number squared gives 1.2544? 1.12 x 1.12 = 1.2544.
3. Rate = 12%.

Worked example (time): Rs 8,000 at 5% CI becomes Rs 9,261. How many years?
1. 9261 / 8000 = 1.157625.
2. That is 1.05^3 (from the table in section 5).
3. Time = 3 years.

Worked example (two amounts, CI): a sum becomes Rs 12,100 after 2 years and
Rs 13,310 after 3 years at CI. Rate and sum?
1. In one year 12100 grew to 13310, so the rate is 1210 / 12100 = 10%.
2. P = 12100 / 1.21 = 10000.
Compare with the SI version in section 3, where you divided the growth by the
number of years. Under CI each year's growth is a percent of the year before.

### 11. A sum split into parts at SI

Worked example: Anu lends Rs 10,000 in two parts, one at 8% and one at 10% SI.
After 1 year the total interest is Rs 920. How much was lent at 8%?
1. Slow: let x be at 8%. Then 0.08x + 0.10(10000 - x) = 920, so 1000 - 0.02x = 920,
   0.02x = 80 and x = 4000.
2. Fast (alligation from the averages lesson): the average rate is 920 / 10000 =
   9.2%. Parts at 8% : 10% = (10 - 9.2) : (9.2 - 8) = 0.8 : 1.2 = 2 : 3.
   So 2/5 of 10000 = 4000 at 8%.
3. Check: 320 + 600 = 920.

### 12. Instalments (the basic case)

A loan is paid back in equal yearly instalments. Each instalment pays this
year's interest and part of the loan.

Worked example: Kumar borrows Rs 4,200 at 10% CI and repays it in two equal
yearly instalments. Find each instalment x.
1. Each instalment, brought back to today, is worth x / 1.1 and x / 1.21.
2. 4200 = x / 1.1 + x / 1.21.
3. Multiply by 1.21: 5082 = 1.1x + x = 2.1x, so x = 2420.
4. Check year by year: after year 1 Kumar owes 4200 x 1.1 = 4620, pays 2420,
   owes 2200. After year 2 Kumar owes 2200 x 1.1 = 2420, pays 2420, owes 0.

### 13. Traps

1. Forgetting to halve the rate (or quarter it) for half-yearly (quarterly)
   compounding, or forgetting to double the periods.
2. Answering with the amount when the question asks for the interest, or the
   other way round. Read the last line twice.
3. Months left as months: 9 months is 3/4 of a year, not 9.
4. Using SI's straight-line thinking on CI ("doubles in 5 years, so 4 times in
   10 years" is right for CI but "4 times in 15 years" is right for SI).
5. Using the 2-year difference formula for 3 years.
6. Treating the rule of 72 as exact.
7. "Rs 100 more interest" questions: the difference is on the interest, not the
   amount, though for the same P they are equal.

### 14. The 60-second method

1. Label P, R, T and which one is asked. Convert months to years.
2. SI or CI? If CI, how often? Fix rate per period and number of periods.
3. SI: one year's interest first, then multiply by years.
4. CI: build the multiplier (1.1, 1.21, 1.331, 1.1025) and multiply once.
5. CI - SI for 2 or 3 years: use the shortcut, no full calculation.
6. Check: CI must be a little more than SI for the same P, R, T (more than 1
   year). If your CI is huge, you forgot to cut the rate.

## Do it
Open the practice set: 12 questions, about 15 minutes. Read them in
`/lab/questions.txt` and save each answer with `answer <question-number> <answer>`,
for example `answer 4 1050`. Give numbers without units or percent signs (a rate
of 12.5% is `12.5`); for option questions give the letter, like `answer 7 c`.

## Check yourself
Take the quiz: SI versus CI, compounding periods, the CI - SI shortcut and the
doubling patterns.

## Interview angle
In the OA, interest questions are short and formula-driven; speed comes from
knowing 1.1^2, 1.1^3 and 1.05^2 by heart and the CI - SI shortcut. In interviews
the topic comes up as estimation ("roughly how long does money take to double at
8%?", where the rule of 72 is welcome as long as you call it an estimate) and as
"explain compounding to a non-technical person". Interviewers notice whether you
say clearly what is compounded and how often, and whether you check that CI is
only a little above SI.
