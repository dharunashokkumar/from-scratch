---
id: aptitude-data-interpretation
title: Data interpretation
track: aptitude
level: 2
minutes: 50
prerequisites: [aptitude-percentages, aptitude-ratio-proportion, aptitude-averages-mixtures]
skills: [table-reading, percent-change, share-and-central-angle, chart-approximation]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Data interpretation (DI) gives you a table or a chart and 3-5 questions on it.
It appears in TCS NQT numerical ability, Infosys and Accenture quantitative
sections, Capgemini, Cognizant, AMCAT, eLitmus and almost every bank-style
paper. A paper usually has one or two DI sets, so DI can be 4-8 questions,
often the biggest single block of quant marks. Time is tight: about 1 minute
per question, and the data must be read once, not five times.

DI uses nothing new. It is percentages, ratios and averages from the earlier
lessons, applied to real-looking numbers. What it tests is **reading
carefully** and **calculating smartly**: picking the right base, using
friendly fractions, and approximating when the options are far apart. Those
are the same skills you use when you read a Grafana dashboard or a monthly
cloud bill at work.

## Picture
![diagram](diagram.d2)

Every DI question is one of a few question types (change, share, ratio,
average, comparison). Find the type, take the right numbers from the chart,
and use the matching formula.

## 💡 Understand it simply

🏠 **Real-life picture.** Kumar runs a kirana shop. At the end of every month
Kumar writes the month's sales in a notebook. The notebook page is a **table**.
If Kumar's nephew draws each month as a standing block of height = sales, that is
a **bar chart**. If the nephew joins the tops of the blocks with a line to see the
ups and downs, that is a **line graph**. If Kumar cuts one month's total like a
round pizza into slices for rice, oil, sugar and soap, that is a **pie chart**.
The bank manager then asks questions about the notebook: "how much did sales
grow?", "what part was rice?", "what is your average month?"

- table = the notebook page (rows and columns of exact numbers)
- bar chart = blocks whose height shows the number (read the height on the scale)
- line graph = dots joined by a line (best for "rose or fell, and by how much")
- pie chart = the whole pizza is the total; each slice is a share (percent or degrees)
- base (old value) = the number you compare from (last month, the first year, the total)
- percent change = how much it moved, compared with the base (change / base x 100)
- share = one slice compared with the whole pizza (part / total x 100)
- central angle = the slice's angle in the pie (share x 360 / 100)
- average = the total spread equally over the months (sum / count)
- approximation = rounding to friendly numbers when the options are far apart

The formulas you need, all in one place:

```
question type             formula                              example (Kumar's shop)
------------------------  -----------------------------------  ----------------------------------------
percent change            (new - old) / old x 100              40 -> 50: 10/40 x 100 = 25% rise
A is what % of B          A / B x 100                          45 of 60: 75%
A is what % more than B   (A - B) / B x 100                    60 vs 45: 15/45 = 33.3% more
share of the total        part / total x 100                   rice 18 of 72 total: 25%
amount from a share       share% x total / 100                 30% of 48,000 = 14,400
central angle             share% x 360 / 100  (1% = 3.6 deg)   25% -> 90 degrees
share from an angle       angle / 360 x 100                    54 degrees -> 15%
ratio                     A : B, cancel the common factor      1650 : 1350 = 11 : 9
average                   sum / count                          273 / 5 = 54.6
average rise per year     (last - first) / number of gaps      40 -> 78 over 4 gaps: 9.5 per month
friendly fractions        1/8 = 12.5%  1/6 = 16.7%  1/3 = 33.3% 3/8 = 37.5%  5/6 = 83.3%
```

🎬 **What you do, step by step.** Kumar's shop sales (Rs thousand): Jan 40,
Feb 50, Mar 45, Apr 60, May 78. Questions: (1) Which month had the biggest
percent rise over the month before? (2) What is the average monthly sale?
(3) What share of the five-month total came in May?

```
step you take                             what you hold after it
----------------------------------------  -----------------------------------------------------
read the table, note units                values: 40, 50, 45, 60, 78   unit: Rs thousand
Q1: percent rise, month by month          base = the EARLIER month every time
  round 1: Feb vs Jan   (50-40)/40        +10 on 40  = +25%       best so far: Feb 25%
  round 2: Mar vs Feb   (45-50)/50        -5 on 50   = -10%       best so far: Feb 25%
  round 3: Apr vs Mar   (60-45)/45        +15 on 45  = +33.3%     best so far: Apr 33.3%
  round 4: May vs Apr   (78-60)/60        +18 on 60  = +30%       best so far: Apr 33.3%
  round 5: no month after May             list ends -> stop
  answer Q1                               April (33.3%)
Q2: average, running total                start: 0
  add Jan 40                              running total 40
  add Feb 50                              running total 90
  add Mar 45                              running total 135
  add Apr 60                              running total 195
  add May 78                              running total 273
  nothing left -> divide by count 5       273 / 5 = 54.6   -> Rs 54,600 per month
Q3: May's share of the total              part 78, total 273
  78 / 273 = 0.2857...                    about 28.6% (a little under 2/7)
  check with fractions                    273 / 78 = 3.5, so share = 1 / 3.5 = 2/7 = 28.6%
answers                                   Q1 April, Q2 54.6 (Rs thousand), Q3 about 28.6%
```

What if you compare the plain rise in rupees instead of the percent rise? May
has the biggest jump (+18 thousand), so you would answer "May", but on a base
of 60 that is only 30%, less than April's 15 on a base of 45 (33.3%).

## Learn

### 1. The four ways data is shown

1. **Table**: rows and columns of exact numbers. No reading error, but many
   numbers: read only the rows the question names.
2. **Bar chart**: one bar per item; read its height on the scale. Grouped
   bars show two series side by side (Brand P and Brand Q per year).
3. **Line graph**: dots joined by lines, usually over time. Steepest upward
   line = biggest absolute rise (not always the biggest percent rise).
4. **Pie chart**: the whole circle is 100% (or 360 degrees). Slices are
   shares. The total is written beside the chart.

In this course and in many online tests, charts are given as small tables,
like this:

```
Month    Jan   Feb   Mar   Apr
Output   120   150   135   180
```

### 2. Read before you calculate (30 seconds well spent)

1. **Units**: "in thousands", "in Rs lakh", "in tonnes". Your answer must use
   the unit the question asks for.
2. **What is the total?** Pie charts give it; tables may need a sum.
3. **Base years and gaps**: is the data every year or every two years?
4. **Which series?** Brand P or Brand Q, income or expense.
5. Circle the two or three numbers each question needs before you start.

### 3. Percent change and "what percent of"

**Worked example 1.** Brand P sold 240 laptops in 2021 and 300 in 2022. By
what percent did sales rise?

1. Change = 300 - 240 = 60.
2. Base = the old value, 240.
3. 60 / 240 = 1/4 = 25%.
4. Answer: 25%.

**Worked example 2.** Brand Q sold 336 and Brand P sold 420 in 2025. Q's sales
are what percent of P's?

1. "A is what percent of B" = A / B x 100.
2. 336 / 420: both divide by 84, giving 4/5.
3. 4/5 = 80%. Answer: 80%.

Shortcut: cancel before you divide. 336/420 looks hard; 4/5 does not.

### 4. Shares and pie charts

**Worked example 3.** Meena's family spends Rs 48,000 a month: Rent 25%, Food
30%, Education 15%, Transport 10%, Savings 20%.

(a) Food spending?
1. 10% of 48,000 = 4,800.
2. 30% = 3 x 4,800 = 14,400. Answer: Rs 14,400.

(b) Central angle of Rent?
1. 100% = 360 degrees, so 1% = 3.6 degrees.
2. 25 x 3.6 = 90 degrees. Answer: 90.

(c) Food exceeds Education by how much?
1. Subtract shares first: 30% - 15% = 15%.
2. 15% of 48,000 = 7,200. Answer: Rs 7,200. (One multiplication instead of
   two.)

If a pie is given in **degrees**, turn a slice into a percent with
angle / 360 x 100: 54 degrees is 15%, 72 degrees is 20%, 18 degrees is 5%.

### 5. Ratios and averages from a table

**Worked example 4.** Laptop sales:

```
Year     Brand P   Brand Q
2021       240       160
2022       300       220
2023       360       270
2024       330       364
2025       420       336
```

(a) Ratio of P's total to Q's total?
1. P: 240 + 300 + 360 + 330 + 420 = 1650.
2. Q: 160 + 220 + 270 + 364 + 336 = 1350.
3. 1650 : 1350. Divide by 150: 11 : 9. Answer: 11 : 9.

(b) Q's average per year?
1. 1350 / 5 = 270. Answer: 270.

(c) Fast check for an average: pick a guess (say 270) and add the
differences: -110, -50, 0, +94, +66 = 0. They cancel, so 270 is right. This
"assumed mean" trick is faster than adding big numbers.

### 6. Line graphs: rise, fall and the biggest change

**Worked example 5.** Factory output (tonnes): Jan 120, Feb 150, Mar 135, Apr
180, May 162, Jun 213. Which month had the biggest percent rise?

1. Feb: +30 on 120 = 25%.
2. Mar: -15 on 150 = -10% (a fall; skip it).
3. Apr: +45 on 135 = 33.3% (45/135 = 1/3).
4. May: -18 on 180 = -10%.
5. Jun: +51 on 162 = 31.5% (a bit less than 1/3, since 1/3 of 162 is 54).
6. Answer: April. Notice June had the biggest jump in tonnes (+51) but not
   the biggest percent.

Quick test without dividing: compare each rise with one third of the base.
April's rise equals one third of its base; June's rise is below one third of
its base. So April wins.

### 7. Bar charts with two series

A grouped bar chart puts two bars for each year side by side. Written as a
table it looks like the laptop table above. Questions love to mix the two
series.

**Worked example 6.** Using the laptop data: in how many years did Brand Q
sell more than 75% of what Brand P sold?

1. Make the rule simple: Q > 0.75 x P, so compute 3/4 of each P value.
2. 2021: 3/4 of 240 = 180. Q = 160. No.
3. 2022: 3/4 of 300 = 225. Q = 220. No (close, but below).
4. 2023: 3/4 of 360 = 270. Q = 270. Equal, not more. No.
5. 2024: 3/4 of 330 = 247.5. Q = 364. Yes.
6. 2025: 3/4 of 420 = 315. Q = 336. Yes.
7. Answer: 2 years. ("More than" excludes the year where it is exactly 75%.)

**Worked example 7.** What was the combined sale of both brands in 2024, and
what share of it was Brand P's?

1. Combined = 330 + 364 = 694.
2. P's share = 330 / 694. This is just under one half (half of 694 is 347).
3. 330 / 694 = 47.6% (approximately). If the options are 40%, 47.6%, 52% and
   55%, you can pick 47.6% from "just under half" without dividing.

### 8. Growth over several years

1. **Total growth**: (last - first) / first x 100. P from 240 (2021) to 420
   (2025): 180 / 240 = 75%.
2. **Average yearly rise in units**: (last - first) / number of gaps.
   (420 - 240) / 4 = 45 laptops per year.
3. **Do not** divide 75% by 4 and call it "the yearly percent growth": the
   percent grows on a changing base. OA questions that want the yearly
   percent growth will say "compound" or give options that make the simple
   answer obviously wrong.

### 9. Next-step questions (a change applied to the data)

**Worked example 8.** Meena's family total rises by 10% next month and
Savings stay at 20% of the total. New savings?

1. New total = 48,000 x 1.1 = 52,800.
2. 20% of 52,800 = 10,560.
3. Shortcut: savings also rise by 10% (same share of a 10% bigger total):
   9,600 x 1.1 = 10,560. Answer: Rs 10,560.

### 10. Approximation: when and how

1. Look at the options first. If they are far apart (for example 18%, 25%,
   33%, 40%), round freely.
2. Round to friendly numbers: 162 -> 160, 213 -> 210, 48,000 -> 50,000
   (then correct a little).
3. Use the fraction table: 0.125 = 1/8, 0.1667 = 1/6, 0.375 = 3/8.
4. If two options are close (31% and 33%), do not round: compute exactly.

**Worked example 9.** 213 is about what percent more than 120?

1. 213 - 120 = 93.
2. 93 / 120 = 0.775 (half of 120 is 60, three quarters is 90, a bit more).
3. Answer: 77.5% (so "about 78%" if the options are rounded).

### 11. Traps

- **Wrong base**: dividing by the new value (60/300 = 20% instead of
  60/240 = 25%).
- **Percent points vs percent**: a share going from 20% to 25% rose by 5
  percentage points, but by 25% of itself.
- **Absolute vs percent**: the biggest jump in units is not always the
  biggest percent rise.
- **Units**: answering 14.4 when the question wants rupees (14,400).
- **Negative changes**: a fall can never be the "highest increase".
- **Totals across series**: "total sales in 2024" means P + Q, not just P.
- **Pie in degrees** treated as percent (90 degrees is 25%, not 90%).
- **Rounding too early**: round once, at the end, unless the options are far
  apart.

### 12. The DI set method (about 5 minutes for 4-5 questions)

1. (30 s) Read the title, units, total and series. Skim all questions.
2. (20 s each) Mark the numbers each question needs.
3. (40-60 s each) Pick the formula from the table; cancel before dividing;
   use friendly fractions.
4. Look at the options before calculating precisely: if far apart,
   approximate.
5. Reuse your work: a column total from question 1 often serves question 3.
6. Skip a question that needs a long sum if another in the same set is quick;
   come back if time remains.

## Do it
Open the practice set: 12 questions on three data sets (a sales table, a pie
chart of spending and a line graph of factory output), suggested time 16
minutes. Answer with plain numbers (no units, no % sign), for example
`answer 1 25` or `answer 2 37.5`, and option letters where options are given.

## Check yourself
Take the quiz: percent change with the right base, pie angles, ratios,
averages and the absolute-vs-percent trap.

## Interview angle
In the OA, DI is fast arithmetic on a chart. In interviews the same skill
appears as "look at this dashboard, what changed?" or "our cloud bill went
from 40,000 to 52,000; is that a big jump?" Interviewers notice whether you
state the base ("a 30% rise over last month"), separate absolute and percent
changes, and sanity-check with rounding ("about one third more"). Saying the
approximate answer first and then the exact one is a strong habit for
estimates in system design rounds too.
