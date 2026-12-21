---
id: aptitude-averages-mixtures
title: Averages, alligation and mixtures
track: aptitude
level: 1
minutes: 45
prerequisites: [aptitude-ratio-proportion]
skills: [average, weighted-average, average-change, average-speed, alligation, repeated-replacement]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Averages are in every OA's quantitative section: TCS NQT, Infosys, Accenture,
Wipro, Cognizant, Capgemini and AMCAT/eLitmus style tests usually give 1-3
questions on averages, and mixtures or alligation add another one in many
papers. Averages also sit under data interpretation ("average sales per
quarter") and under time-speed-distance ("average speed"). These are some of the
fastest marks in the paper once you stop adding long lists and start working
with **totals** and **differences from a base**.

## Picture
![diagram](diagram.d2)

The diagram shows the one idea behind this whole lesson: average = total /
count, and every question type (joining, replacing, weights, mixtures) is just
a change to the total or the count.

## 💡 Understand it simply

🏠 **Real-life picture.** Five hostel friends go for dinner. Each one paid a
different part of the bill at the counter. Back in the room they pour all the
money "into one pot" in their heads and split it equally, so everyone has paid
the same share. That equal share is the average.

- values = what each friend paid (Ravi 120, Anu 80, ...)
- total (sum) = the whole pot (everything poured together)
- count = how many friends share the pot
- average = the equal share each friend would pay (total / count)
- a new friend joins = one more person and one more payment in the pot (count + 1, total + their amount)
- a friend is replaced = same count, the pot changes by (new amount - old amount)
- weighted average = two tables merge their pots; the bigger table pulls the share towards its own value
- alligation = a see-saw: the mixed price sits between the cheap and the dear price, closer to the heavier side
- replacement = the mess milk jug: take out a cup of the mix, pour in a cup of water, again and again

Formulas and shortcuts:

```
name                       plain meaning                               example
-------------------------  ------------------------------------------  -------------------------------------
average                    total / count                               500 / 5 = 100
total from average         total = average x count                     5 people, avg 100 -> 500
consecutive or AP numbers  average = (first + last) / 2 = middle one   12,15,18,21,24 -> 18
assumed mean               base + average of differences from base     47,52,49,55,57 base 50 -> 50 + 2 = 52
one joins                  joiner = new avg + old count x rise          teacher: 16 + 30 x 1 = 46
one replaced               new - old = count x change in average        8 x 2.5 = 20 -> 60 + 20 = 80
weighted average           (n1 x a1 + n2 x a2) / (n1 + n2)             40@70, 60@80 -> 76
average speed (same dist)  2xy / (x + y), never (x + y) / 2            40 and 60 -> 48
alligation                 cheap : dear = (dear - mean) : (mean - cheap)  30, 45, mean 40 -> 5:10 = 1:2
repeated replacement       left = start x (1 - x/V)^k                  40 L, 8 L out, 3 times -> 20.48 L
```

🎬 **What you do, step by step.** Kumar plays cricket for the hostel team.
Kumar's scores in five innings are 45, 30, 60, 25 and 40. How many runs must Kumar make
in the sixth innings to raise the average to 45?

```
step you take                             numbers you hold after it
----------------------------------------  ---------------------------------------------
innings 1: scores 45                      total 45,  innings 1, average 45 / 1 = 45
innings 2: scores 30                      total 75,  innings 2, average 75 / 2 = 37.5
innings 3: scores 60                      total 135, innings 3, average 135 / 3 = 45
innings 4: scores 25                      total 160, innings 4, average 160 / 4 = 40
innings 5: scores 40                      total 200, innings 5, average 200 / 5 = 40
no more innings played -> stop adding     current total 200, current average 40
target: average 45 after 6 innings        total needed = 45 x 6 = 270
runs needed in innings 6                  270 - 200 = 70
check                                     (200 + 70) / 6 = 270 / 6 = 45
shortcut check                            target 45 + (5 old innings x 5 rise) = 45 + 25 = 70
answer                                    70 runs
```

What if you think "Kumar wants an average of 45, so Kumar needs 45 in the next
innings"? Kumar's average would stay at (200 + 45) / 6 = 40.83; the new innings must
also lift each of the 5 old innings by 5 runs, which is 25 runs more.

## Learn

### 1. Average is a fair share

Average = total / count. Always move to the **total** first; averages cannot be
added, totals can.

Worked example: five friends paid Rs 120, 80, 150, 90 and 60 for dinner.
1. Total = 120 + 80 + 150 + 90 + 60 = 500.
2. Count = 5. Average = 500 / 5 = 100.
3. Settling up: Ravi paid 120, so Ravi gets back 20; Anu paid 80, so Anu pays 20
   more; the differences from 100 always add up to 0 (+20 -20 +50 -10 -40 = 0).

That last line is the key idea of the next shortcut.

### 2. The assumed-mean shortcut (no long addition)

Pick a round base close to the numbers, average the differences, add back.

Worked example: average of 47, 52, 49, 55, 57.
1. Base 50. Differences: -3, +2, -1, +5, +7.
2. Sum of differences = +10. Average difference = 10 / 5 = 2.
3. Average = 50 + 2 = 52.

For evenly spaced numbers (an arithmetic progression) the average is simply the
middle number, or (first + last) / 2. 12, 15, 18, 21, 24 has average 18. The
average of 1 to n is (n + 1) / 2, so the average of 1 to 99 is 50.

### 3. Someone joins, leaves, or is replaced

Work with totals, or use the "everyone shares the change" shortcut.

**Joins.** The average age of 30 students is 15. With the teacher it becomes 16.
1. Slow: old total 30 x 15 = 450; new total 31 x 16 = 496; teacher = 46.
2. Fast: the teacher brings the new average (16) plus 1 year for each of the
   30 students: 16 + 30 x 1 = 46.

**Leaves.** The average age of 10 people is 30. One leaves and the average falls
to 29.
1. Old total 300. New total 9 x 29 = 261.
2. The person who left was 300 - 261 = 39.
3. Fast: 30 + 9 x 1 = 39 (the leaver took away 1 year from each of the 9 left,
   plus the old average).

**Replaced.** The average weight of 8 people rises by 2.5 kg when a new person
replaces one who weighs 60 kg.
1. The total rose by 8 x 2.5 = 20 kg.
2. New person = 60 + 20 = 80 kg.

Count matters: in "replaced" the count does not change, in "joins" and "leaves"
it does. Read which one it is.

### 4. Cricket averages

A batting average is runs / innings (ignoring not-outs at this level).

Worked example: a batsman averages 32 after 10 innings. How many runs in the
11th innings raise the average to 34?
1. Old total = 320. New total needed = 11 x 34 = 374.
2. Runs needed = 54.
3. Fast: 34 + 10 x 2 = 54.

### 5. Weighted average

When groups of different sizes are combined, the bigger group pulls harder.

Worked example: section A has 40 students with average 70; section B has 60
students with average 80. Combined average?
1. Totals: 40 x 70 = 2800 and 60 x 80 = 4800.
2. Combined = 7600 / 100 = 76.
3. Sense check: 76 is closer to 80 because B is bigger. The simple average 75 is
   the planted wrong option.

Fast method: start at 70 and move 60 / 100 of the gap towards 80: 70 + 0.6 x 10 = 76.

### 6. Average speed

Average speed = total distance / total time. For two equal distances at speeds
x and y it is 2xy / (x + y).

Worked example: Anu rides to college at 40 km/h and back at 60 km/h.
1. Take a distance that both divide, say 120 km each way.
2. Times: 120 / 40 = 3 h and 120 / 60 = 2 h. Total 240 km in 5 h.
3. Average speed = 48 km/h. Formula: 2 x 40 x 60 / 100 = 48.

It is not 50: Anu spends more time at the slower speed. Different distances?
Never use the formula; add distances and add times.

### 7. Alligation: the see-saw rule

Alligation finds the **ratio** in which two things at different prices (or
strengths) must be mixed to get a given middle price.

```
   cheap (c)            dear (d)
        \                /
         \  mean (m)    /
          \            /
   d - m       :      m - c      <- parts of cheap : parts of dear
```

Worked example: rice at Rs 30/kg and Rs 45/kg is mixed to sell at a cost of
Rs 40/kg. In what ratio?
1. cheap : dear = (45 - 40) : (40 - 30) = 5 : 10 = 1 : 2.
2. Check: 1 kg at 30 + 2 kg at 45 = 30 + 90 = 120 for 3 kg = 40 per kg.

Water is just an ingredient that costs Rs 0. Milk at Rs 60/L mixed with water to
make a mix worth Rs 50/L: water : milk = (60 - 50) : (50 - 0) = 10 : 50 = 1 : 5.

The mean must lie between the two prices; if a question's numbers make it lie
outside, you have swapped something.

### 8. Mixtures and concentrations

Track the **amount of the thing that does not change**.

Worked example: 20 L of solution is 25% acid. How much water must be added to
make it 20% acid?
1. Acid = 25% of 20 = 5 L. Adding water does not change this.
2. 5 L must be 20% of the new total, so the new total is 25 L.
3. Water to add = 25 - 20 = 5 L.

Worked example (two ratios): vessel 1 has milk : water = 3 : 1, vessel 2 has
5 : 3. Equal quantities are mixed. New ratio?
1. Milk fraction: 3/4 and 5/8. Water fraction: 1/4 and 3/8.
2. Equal quantities, so add: milk 3/4 + 5/8 = 11/8; water 1/4 + 3/8 = 5/8.
3. Ratio 11 : 5.

Mixing with a profit: tea at Rs 200/kg and Rs 300/kg is mixed 3 : 2 and sold at
Rs 264/kg. Cost of the mix = (3 x 200 + 2 x 300) / 5 = 240. Profit =
24 / 240 = 10%.

### 9. Repeated replacement (the milk jug)

A can holds 40 L of milk. 8 L is taken out and replaced with water. This is done
3 times. How much milk is left?

```
round   before: milk / water     8 L taken out (same mix)      after adding 8 L water
1       40 / 0                   takes 8 milk, 0 water          32 / 8
2       32 / 8                   takes 6.4 milk, 1.6 water      25.6 / 14.4
3       25.6 / 14.4              takes 5.12 milk, 2.88 water    20.48 / 19.52
stop: 3 rounds done              milk left 20.48 L
```

Each round keeps (40 - 8) / 40 = 4/5 of the milk, so milk left =
40 x (4/5)^3 = 40 x 64/125 = 20.48 L. The formula: left = start x (1 - x/V)^k.
The trap answer is 40 - 3 x 8 = 16 L, which pretends every cup taken out was
pure milk.

### 10. Averages that move with time (ages)

Every year, every person gets one year older, so an average age rises by exactly
1 per year while the group stays the same.

Worked example: two years ago the average age of a committee of 6 members was 40.
Today a new member joins, and today's average is still 40. How old is the new member?
1. Two years ago the total was 6 x 40 = 240.
2. Today the same 6 people are 2 years older each: 240 + 6 x 2 = 252.
3. With the new member there are 7 people and the average is 40, so the total is
   7 x 40 = 280.
4. New member = 280 - 252 = 28 years.
5. Sense check: the group's own average today is 42; the newcomer is younger than
   42, which is why the average drops back to 40.

### 11. A wrongly copied value

Worked example: the average marks of 20 students were worked out as 56. Later it
was found that one student's 52 had been copied as 72. What is the correct average?
1. Wrong total = 20 x 56 = 1120.
2. The total was 20 too high (72 - 52), so the right total is 1100.
3. Correct average = 1100 / 20 = 55.
4. Fast: the error of 20 is shared by 20 students, so the average falls by
   20 / 20 = 1: 56 - 1 = 55.

The same "share the error" idea works for any number: a total that is 30 too
high among 15 values makes the average 2 too high.

### 12. Traps

1. Adding or averaging two averages without weights (75 instead of 76).
2. Average speed as (x + y) / 2 (50 instead of 48).
3. Forgetting that "joins" changes the count to n + 1.
4. In replacement-of-a-person questions, using n + 1 when the count is unchanged.
5. Cricket target: answering the target average itself instead of the runs.
6. Alligation ratio written the wrong way round (dear : cheap).
7. Repeated replacement: subtracting the same amount each round.
8. "Average of first 6 and last 6 of 11 numbers": the 6th number is counted
   twice; that is exactly how you find it (6 x 49 + 6 x 52 - 11 x 50 = 56).

### 13. The 60-second method

1. Turn every average into a total (average x count) before anything else.
2. Ask what changed: the total, the count, or both.
3. For long lists, use an assumed base and the differences.
4. For groups of different sizes, weight by size; sense-check which side it leans.
5. Speed over equal distances: 2xy / (x + y). Otherwise total distance / total time.
6. Two prices and a mean price: alligation for the ratio.
7. Remove-and-replace: multiply by (1 - x/V) once per round.

## Do it
Open the practice set: 12 questions, about 15 minutes. Read them in
`/lab/questions.txt` and save each answer with `answer <question-number> <answer>`,
for example `answer 1 18`. Give numbers without units; for option questions
give the letter, like `answer 7 a`.

## Check yourself
Take the quiz: totals versus averages, joining and replacing, weighted average,
average speed, alligation and repeated replacement.

## Interview angle
In the OA these are quick total-and-count questions. In interviews averages
show up as data sense: "our average response time went down after we added a
fast server, did every request get faster?" (no, the weighted mix changed), or
"average speed for a round trip at 40 and 60" asked aloud to see if you fall for
50. Interviewers notice whether you go to totals first, whether you sense-check
which way a weighted average leans, and whether you can explain the milk-jug
formula instead of reciting it.
