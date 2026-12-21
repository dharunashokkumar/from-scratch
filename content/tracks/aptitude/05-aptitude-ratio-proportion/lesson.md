---
id: aptitude-ratio-proportion
title: Ratio and proportion
track: aptitude
level: 1
minutes: 50
prerequisites: [aptitude-percentages]
skills: [ratio-simplify, divide-in-ratio, combine-ratios, proportion, coins-problems, ages-problems, partnership, variation]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Ratio is the hidden tool behind a large part of quant. Pure ratio questions
(dividing an amount, combining ratios, coins, ages, partnership) usually take
2-3 questions in a quant section of TCS NQT, Infosys, Accenture, Wipro,
Cognizant, Capgemini, AMCAT and eLitmus-style tests. Then ratio thinking
quietly solves mixtures and alligation, time and work, speed and distance,
and data interpretation ("the ratio of sales in 2024 to 2025").

The core move is always the same: turn a sentence into **parts**, find what
**one part** is worth, then multiply. Once that move is automatic, most of
these questions take under a minute.

## Picture
![diagram](diagram.d2)

The diagram follows one ratio question through the "parts" method: write the
ratio, make shared terms match, add the parts, find one part, then each share.

## 💡 Understand it simply

🏠 **Real-life picture.** A tea stall makes masala chai with a recipe card:
3 cups of milk for every 1 cup of water. Whether the stall makes 4 cups or 400,
the taste stays the same as long as the recipe is kept. Three friends run the
stall together, and at the end of the year they split the earnings by how much
money each put in and for how many months it stayed in.

- ratio = the recipe card (milk : water = 3 : 1)
- part = one cup in the recipe (3 : 1 has 4 parts in all)
- scaling = cooking for more people with the same recipe (3:1 = 6:2 = 300:100)
- dividing in a ratio = pouring a total of 20 cups as 3 milk for each 1 water (15 milk, 5 water)
- combining ratios = two recipe cards that share an ingredient (milk:water and water:sugar)
- proportion = two pots that taste exactly the same (3:1 = 12:4)
- partnership share = money each friend put in x months it stayed in
- direct variation = more customers, more milk needed (both rise together)
- inverse variation = more helpers, fewer minutes to serve the queue (one rises, the other falls)

The tools in one place:

```
tool                     plain meaning                                  example
-----------------------  ---------------------------------------------  ---------------------------------------
a : b                    a/b; same as ka : kb                           12 : 18 = 2 : 3 (divide by HCF 6)
divide N in a : b        one part = N / (a + b)                         1800 in 4:5 -> 200 a part -> 800, 1000
combine a:b and b:c      make the shared term equal (LCM)               2:3 and 4:5 -> 8:12 and 12:15 -> 8:12:15
proportion a:b = c:d     ad = bc (product of ends = product of middles)  3:5 = 12:d -> d = 20
mean proportional        x with a:x = x:b -> x = square root of ab      9 and 25 -> 15
third proportional       a:b = b:x -> x = b^2 / a                       4 and 6 -> 9
add x to both            (a + x) : (b + x) changes the ratio            3:5, +10 each -> 5:7 means x = 5
coins                    value ratio = count ratio x coin value          counts 2:3:4 of Re1, 50p, 25p
ages                     the DIFFERENCE between two ages never changes  same gap now, before, later
partnership              share ratio = capital x months                 40000x12 : 60000x8 = 1 : 1
direct variation         y / x stays fixed                               8 cost 280 -> 13 cost 455
inverse variation        x x y stays fixed                               12 men 15 days -> 20 men 9 days
```

🎬 **What you do, step by step.** Ravi, Anu and Kumar run the stall. Ravi
puts in Rs 40,000 for the full 12 months. Anu joins after 4 months with Rs
60,000. Kumar joins after 6 months with Rs 50,000. The year's profit is Rs
42,000. Who gets what?

```
step                                          numbers you hold after it
--------------------------------------------  ----------------------------------------------
months each person's money stayed in           Ravi 12, Anu 12 - 4 = 8, Kumar 12 - 6 = 6
Ravi: capital x months                         40,000 x 12 = 4,80,000
Anu: capital x months                          60,000 x 8  = 4,80,000
Kumar: capital x months                        50,000 x 6  = 3,00,000
ratio                                          4,80,000 : 4,80,000 : 3,00,000
simplify (divide all by 60,000)                8 : 8 : 5
total parts                                    8 + 8 + 5 = 21
one part                                       42,000 / 21 = Rs 2,000
Ravi's share                                   8 x 2,000 = Rs 16,000
Anu's share                                    8 x 2,000 = Rs 16,000
Kumar's share                                  5 x 2,000 = Rs 10,000
check: shares add up to the profit             16,000 + 16,000 + 10,000 = 42,000  (done)
```

What if you forget the months and split only by money (40 : 60 : 50 = 4:6:5)?
You give Anu Rs 16,800 and Kumar Rs 14,000, paying the late joiners for months
their money was not in the stall.

## Learn

### 1. What a ratio is

A ratio compares two amounts of the same kind: "Ravi has Rs 40 and Anu has Rs
60" gives Ravi : Anu = 40 : 60. A ratio is a fraction in disguise:
40 : 60 = 40/60 = 2/3.

1. Both sides must be in the **same unit**. 50 paise : Rs 2 is 50 : 200 = 1 : 4,
   not 50 : 2.
2. You may multiply or divide both sides by the same number: 40 : 60 = 4 : 6 =
   2 : 3. Divide by the HCF to reach the simplest form.
3. A ratio says nothing about the actual amounts until you know one part.
   "Boys : girls = 2 : 3" could be 20 and 30, or 200 and 300.

**Comparing two ratios:** cross-multiply. Which is bigger, 3 : 5 or 4 : 7?
3 x 7 = 21 and 4 x 5 = 20. 21 > 20, so 3 : 5 is bigger.

### 2. Dividing an amount in a ratio

**Slow safe method (parts):**

Worked example: divide Rs 2,400 among Ravi, Anu and Kumar in 3 : 4 : 5.
1. Total parts = 3 + 4 + 5 = 12.
2. One part = 2,400 / 12 = 200.
3. Ravi = 3 x 200 = 600, Anu = 4 x 200 = 800, Kumar = 5 x 200 = 1,000.
4. Check: 600 + 800 + 1,000 = 2,400. Answer: 600, 800, 1,000.

**Fast shortcut:** a person's share = their parts / total parts x amount. Anu's
share = 4/12 x 2,400 = 800, in one line.

If the question gives the DIFFERENCE instead of the total ("Kumar gets Rs 400
more than Ravi"), the difference in parts is 5 - 3 = 2 parts = 400, so one part
= 200. Same method, different starting fact.

### 3. Combining ratios

When two ratios share a term, make that term equal in both.

Worked example: a : b = 2 : 3 and b : c = 4 : 5. Find a : b : c.
1. The shared term is b: 3 in the first, 4 in the second.
2. LCM(3, 4) = 12. Scale the first by 4: 8 : 12. Scale the second by 3: 12 : 15.
3. Now b matches: a : b : c = 8 : 12 : 15. Answer: 8 : 12 : 15.

Fast way for a chain: a : b : c = (2 x 4) : (3 x 4) : (3 x 5), that is,
multiply across in a "Z" pattern. Same answer.

For a : c directly: a/c = (a/b) x (b/c) = 2/3 x 4/5 = 8/15.

### 4. Proportion

Four numbers are **in proportion** when a : b = c : d. Then
**a x d = b x c** (product of the outer terms = product of the inner terms).

1. **Fourth proportional** to a, b, c: d = bc / a. For 3, 5, 12: d = 5 x 12 / 3 = 20.
2. **Third proportional** to a and b: a : b = b : x, so x = b^2 / a. For 4
   and 6: x = 36 / 4 = 9.
3. **Mean proportional** of a and b: a : x = x : b, so x = square root of ab.
   For 4 and 16: square root of 64 = 8.

### 5. Ratios that change: adding or removing the same amount

Worked example: two numbers are in the ratio 4 : 7. If 6 is subtracted from
each, the ratio becomes 1 : 2. Find the numbers.
1. Let the numbers be 4x and 7x.
2. (4x - 6) / (7x - 6) = 1/2.
3. Cross-multiply: 2(4x - 6) = 7x - 6, so 8x - 12 = 7x - 6, so x = 6.
4. Numbers: 24 and 42. Check: 18 : 36 = 1 : 2. Answer: 24 and 42.

**Fast OA shortcut: test the options.** If the options are pairs of numbers,
check which pair is in 4 : 7 AND becomes 1 : 2 after removing 6. Often faster
than algebra.

### 6. Coins in a bag

The trap: a ratio of **counts** is not a ratio of **values**.

Worked example: a bag has Re 1, 50 paise and 25 paise coins in the count ratio
5 : 6 : 8. The total value is Rs 210. How many of each?
1. Take one "set": 5 one-rupee coins, 6 fifty-paise coins, 8 twenty-five-paise
   coins.
2. Value of one set: 5 x 1 + 6 x 0.5 + 8 x 0.25 = 5 + 3 + 2 = Rs 10.
3. Number of sets = 210 / 10 = 21.
4. Coins: 5 x 21 = 105, 6 x 21 = 126, 8 x 21 = 168.
5. Check: 105 + 63 + 42 = 210. Answer: 105, 126, 168.

### 7. Ages

Key fact: **the difference between two people's ages never changes.** Everyone
gets one year older each year.

Worked example: the ratio of Anu's age to Meena's age is 5 : 7. Four years ago
it was 3 : 5. Find their present ages.
1. Present ages 5x and 7x.
2. Four years ago: (5x - 4) / (7x - 4) = 3/5.
3. 5(5x - 4) = 3(7x - 4), so 25x - 20 = 21x - 12, so 4x = 8, x = 2.
4. Anu 10, Meena 14. Check: four years ago 6 and 10, and 6 : 10 = 3 : 5.
   Answer: 10 and 14.

**Fast shortcut using the difference:** now the gap is 7 - 5 = 2 parts; four
years ago it was 5 - 3 = 2 parts. Same number of parts in the gap, so the parts
are the same size. Then 5 parts now and 3 parts four years ago differ by 2 parts
= 4 years, so one part = 2. Anu = 5 x 2 = 10. (When the gaps do not have the
same number of parts, scale one ratio until they do.)

### 8. Partnership

Profit is shared in the ratio of **capital x time** (the "money-months").

Worked example: Priya starts a business with Rs 30,000. After 4 months Priya adds
Rs 10,000 more. Meena invests Rs 50,000 for the whole year. The profit is Rs
52,000. What is each share?
1. Priya: 30,000 x 4 + 40,000 x 8 = 1,20,000 + 3,20,000 = 4,40,000.
2. Meena: 50,000 x 12 = 6,00,000.
3. Ratio 4,40,000 : 6,00,000 = 44 : 60 = 11 : 15. Total 26 parts.
4. One part = 52,000 / 26 = 2,000.
5. Priya 22,000, Meena 30,000. Answer: Rs 22,000 and Rs 30,000.

If the money stays in for the same time for everyone, time cancels and you
split by capital alone. If one partner also gets a salary for running the
business, pay the salary first and split what is left.

### 9. Variation

**Direct variation**: y = kx. When x doubles, y doubles. y1 / x1 = y2 / x2.

Worked example: 8 notebooks cost Rs 280. What do 13 cost?
1. Cost of one = 280 / 8 = 35.
2. 13 x 35 = 455. Answer: Rs 455.

**Inverse variation**: x x y = k. When one doubles, the other halves.

Worked example: food for 6 people lasts 10 days. How long for 15 people?
1. Person-days of food = 6 x 10 = 60.
2. 60 / 15 = 4 days. Answer: 4 days.

**Joint variation**: if x varies directly as y and inversely as z, then
x = k y / z. Find k from one set of values, then use it.

### 10. Traps

- **Units not matched.** Convert paise and rupees, months and years first.
- **Splitting by capital only** when partners joined at different times.
- **Count ratio used as value ratio** in coin questions.
- **Adding the same number to both terms keeps the ratio.** It does not:
  3 : 5 becomes 4 : 6 = 2 : 3 after adding 1.
- **Combining ratios without matching the shared term.** 2:3 and 4:5 do not
  give 2:3:5 or 2:4:5.
- **Ages: subtracting years from only one person.** Both get older or younger
  together.
- **Direct vs inverse mix-up.** More workers means FEWER days (inverse), but
  more items means MORE cost (direct).

### 11. The 60-second method (exam checklist)

```
1. units             make both sides the same unit
2. write parts       a : b (: c); combine chains by matching the shared term (LCM)
3. find one part     total / sum of parts, or difference / difference of parts
4. multiply          each share = its parts x one part
5. special cases     coins -> value of one set | ages -> gap stays fixed |
                     partnership -> capital x months | variation -> y/x or x*y fixed
6. options           if options are number pairs, test them against the ratio
7. check             shares add to the total; ratio of your answers is the given ratio
```

## Do it
Open the practice set: 12 questions on dividing in a ratio, combining ratios,
proportionals, coins, ages, partnership and variation, in about 15 minutes.
Save answers with `answer <question-number> <value>`, for example
`answer 1 1000`. Numbers only, option letters for option questions
(`answer 9 a`).

## Check yourself
Take the quiz: combining ratios, partnership shares, ages and direct vs inverse
variation.

## Interview angle
In OAs, ratio questions reward the parts method and testing options. In
interviews ratio thinking turns up as quick reasoning aloud: "two servers
handle traffic 3 : 2, total 10,000 requests a second, how many each?", "if 4
machines process a batch in 6 hours, how long with 6 machines?" (inverse: 4
hours, assuming the work splits evenly; saying that assumption out loud is what
interviewers listen for). In HR or managerial rounds the partnership idea shows
up as fair splitting: credit or cost shared by contribution and time.
Interviewers notice whether you state which quantity stays fixed (the total,
the gap, the product) before calculating.
