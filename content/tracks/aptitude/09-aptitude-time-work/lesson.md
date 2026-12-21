---
id: aptitude-time-work
title: Time and work, pipes and cisterns
track: aptitude
level: 1
minutes: 45
prerequisites: [aptitude-ratio-proportion, aptitude-number-system]
skills: [work-rate, lcm-units-method, combined-work, efficiency-ratio, man-days, work-wages, pipes-cisterns]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Time and work (with its twin, pipes and cisterns) is a fixed item in campus OAs.
TCS NQT, Infosys, Accenture, Wipro, Cognizant, Capgemini and AMCAT/eLitmus style
tests usually have 1-3 questions on it, often dressed as "A and B together",
"one person leaves midway" or "a leak in the tank". It is also the maths behind
engineering estimates you will make at work ("two people take a week each, how
long together?"). With one method, the **LCM (total units) method**, every
version becomes whole-number addition and division.

## Picture
![diagram](diagram.d2)

The diagram shows the LCM method: turn days into a total number of units, give
each worker a units-per-day rate, then add, subtract and divide.

## 💡 Understand it simply

🏠 **Real-life picture.** The hostel wall must be painted. Think of the wall as a
fixed number of **tiles**. Ravi alone would paint the whole wall in 12 days; Anu
alone in 18 days. Choose the number of tiles that both 12 and 18 divide (their
LCM, 36), and the puzzle turns into counting tiles.

- work = the whole wall (fixed number of tiles, here 36)
- time alone = days one person takes for the whole wall (Ravi 12, Anu 18)
- rate (efficiency) = tiles a person paints per day (Ravi 36 / 12 = 3, Anu 36 / 18 = 2)
- working together = their tiles per day add (3 + 2 = 5 tiles a day)
- someone leaves = from that day only the others' tiles count
- man-days = people x days (x hours) needed for a job; more people means fewer days
- wages = money shared in proportion to tiles painted, not days present
- inlet pipe = a painter (adds water to the tank), outlet pipe or leak = someone scraping paint off (takes water out)

Formulas and shortcuts:

```
name                       plain meaning                                  example
-------------------------  ---------------------------------------------  ----------------------------------
work = rate x time         tiles = tiles per day x days                   3 tiles/day x 12 days = 36
LCM units                  total work = LCM of the "alone" times          12 and 18 -> 36 tiles
rate                       total / time alone                             36 / 12 = 3
two together               ab / (a + b) days                              12 x 18 / 30 = 7.2 days
together, one known        other's rate = together rate - known rate      A+B 12 days, A 20 -> B 30 days
efficiency ratio           time ratio is the inverse of efficiency ratio   A twice as fast -> half the time
man-days                   M1 x D1 x H1 / W1 = M2 x D2 x H2 / W2           12 men x 18 days = 8 men x 27 days
wages                      split in the ratio of work done                rates 3:2 -> pay 3:2
pipes                      inlet +rate, outlet or leak -rate              fill 10 h, empty 15 h -> 30 h
```

🎬 **What you do, step by step.** Ravi can paint the wall in 12 days, Anu in 18
days. They start together. After 4 days Ravi leaves, and Anu finishes alone.
How many days does the whole job take?

```
step you take                          numbers you hold after it
-------------------------------------  -----------------------------------------------
total work = LCM(12, 18)               wall = 36 tiles
rates                                  Ravi 36/12 = 3 a day, Anu 36/18 = 2 a day
together rate                          3 + 2 = 5 tiles a day
day 1  (Ravi + Anu, +5)                done 5,  left 31
day 2  (Ravi + Anu, +5)                done 10, left 26
day 3  (Ravi + Anu, +5)                done 15, left 21
day 4  (Ravi + Anu, +5)                done 20, left 16   <- Ravi leaves now
day 5  (Anu alone, +2)                 done 22, left 14
day 6  (Anu alone, +2)                 done 24, left 12
day 7  (Anu alone, +2)                 done 26, left 10
day 8  (Anu alone, +2)                 done 28, left 8
day 9  (Anu alone, +2)                 done 30, left 6
day 10 (Anu alone, +2)                 done 32, left 4
day 11 (Anu alone, +2)                 done 34, left 2
day 12 (Anu alone, +2)                 done 36, left 0   -> wall finished, stop
fast check                             4 days x 5 = 20; (36 - 20) / 2 = 8 more; 4 + 8 = 12
answer                                 12 days
```

What if you think "after Ravi leaves, Anu needs the full 18 days"? You would
answer 4 + 18 = 22 days, but only 16 of the 36 tiles were left, which takes Anu
8 days, not 18.

## Learn

### 1. The one idea: work = rate x time

Work, rate and time are tied together like distance, speed and time:
`work = rate x time`. If Ravi paints a whole wall in 12 days, Ravi paints 1/12
of it each day. That "part of the job per day" is Ravi's **rate** (also called
efficiency).

Two ways to handle the fractions:
1. **Fraction method**: rates 1/12 and 1/18, add them: 1/12 + 1/18 = 3/36 + 2/36
   = 5/36. Together they need 36/5 = 7.2 days.
2. **LCM (units) method**: call the job 36 units (LCM of 12 and 18). Rates 3 and
   2 a day, together 5 a day, so 36 / 5 = 7.2 days.

Both give the same answer. The LCM method avoids fractions, so it is faster and
safer under time pressure. Use it by default.

### 2. Two or three people together

Worked example: A alone takes 10 days, B alone 15 days. Together?
1. LCM(10, 15) = 30 units.
2. A does 3 a day, B does 2 a day. Together 5 a day.
3. 30 / 5 = 6 days.
4. Shortcut for two people: ab / (a + b) = 150 / 25 = 6.

Worked example (three people): A 6 days, B 8 days, C 12 days.
1. LCM(6, 8, 12) = 24 units.
2. Rates 4, 3, 2. Together 9 a day.
3. 24 / 9 = 8/3 days = 2 and 2/3 days.

### 3. Together time known, one person's time known

Worked example: A and B together take 12 days; A alone takes 20 days. B alone?
1. LCM(12, 20) = 60 units.
2. Together 5 a day, A 3 a day, so B does 2 a day.
3. B alone = 60 / 2 = 30 days.

Worked example (pairs): A + B take 12 days, B + C 15 days, C + A 20 days.
1. LCM = 60. Pair rates: 5, 4, 3.
2. Add all pairs: 2(A + B + C) = 12, so A + B + C = 6 a day. All three together
   need 60 / 6 = 10 days.
3. A = 6 - (B + C) = 6 - 4 = 2, so A alone 30 days. B = 6 - 3 = 3, 20 days.
   C = 6 - 5 = 1, 60 days.

### 4. People leaving or joining midway

Count units done in each phase, then what is left.

Worked example (leaves after some days): this is the trace above, 12 days.

Worked example (leaves before the end): A can finish in 10 days, B in 15 days.
They start together, but B leaves 5 days before the work is finished. How long
does the work take?
1. LCM 30. A 3 a day, B 2 a day.
2. Let the total be T days. A works all T days, B works T - 5 days.
3. 3T + 2(T - 5) = 30, so 5T - 10 = 30 and T = 8.
4. Check: A does 24, B does 2 x 3 = 6. Total 30.

### 5. Efficiency ratios

"A is twice as efficient as B" means A's rate is 2 and B's rate is 1. Time is the
**inverse**: A takes half of B's time.

Worked example: A is 50% more efficient than B. B alone takes 15 days. How long
does A take, and both together?
1. Rates A : B = 1.5 : 1 = 3 : 2.
2. B's rate is 2, and B takes 15 days, so the job is 30 units.
3. A alone = 30 / 3 = 10 days. Together = 30 / 5 = 6 days.

### 6. Man-days (M1 D1 H1 / W1 = M2 D2 H2 / W2)

More people finish faster; more work takes longer. The quantity
**people x days x hours per day / work** stays the same for the same kind of job.

Worked example: 12 men can finish a job in 18 days. How long would 8 men take?
1. Total effort = 12 x 18 = 216 man-days.
2. 216 / 8 = 27 days.

Worked example (all four): 15 workers build 3 km of road in 20 days working 8
hours a day. How many workers are needed to build 4 km in 16 days working 10
hours a day?
1. Left side: 15 x 20 x 8 / 3 = 800.
2. Right side: M x 16 x 10 / 4 = 40M.
3. 40M = 800, so M = 20 workers.

### 7. Wages: pay for work, not for presence

Money is shared in the ratio of work done.

Worked example: A and B can finish a job in 8 days together. With C's help they
finish in 6 days. They are paid Rs 2,400 in all. What is C's share?
1. LCM(8, 6) = 24 units. A + B do 3 a day; A + B + C do 4 a day; so C does 1 a day.
2. In 6 days C does 6 of the 24 units, which is 1/4 of the work.
3. C's share = 2400 / 4 = Rs 600.

### 8. Pipes and cisterns

A tank is a job. A pipe that fills is a worker with a + rate. A pipe that empties,
or a leak, is a worker with a - rate.

Worked example: pipe A fills a tank in 20 minutes, pipe B in 30 minutes, and pipe
C empties it in 15 minutes. All three are opened together on an empty tank.
1. LCM(20, 30, 15) = 60 units.
2. A +3, B +2, C -4. Net +1 a minute.
3. Time = 60 minutes.

Worked example (leak): a tap fills a tank in 4 hours. Because of a leak it takes
5 hours. How long would the leak take to empty a full tank?
1. LCM(4, 5) = 20 units.
2. Tap +5, tap with leak +4, so the leak is -1.
3. Leak empties 20 units in 20 hours.

### 9. Working on alternate days

Worked example: Ravi (12 days alone) and Anu (18 days alone) paint the wall on
alternate days, Ravi first. How long does it take?
1. LCM 36 tiles. Ravi 3 a day, Anu 2 a day.
2. One 2-day cycle (Ravi then Anu) paints 5 tiles.
3. 7 full cycles = 14 days paint 35 tiles. 1 tile is left.
4. Day 15 is Ravi's day. Ravi needs only 1 of the 3 tiles, so 1/3 of the day.
5. Total = 14 and 1/3 days.

The trap is to say 36 / 5 = 7.2 cycles = 14.4 days. That pretends the last part
is shared, but on day 15 only Ravi works, and Ravi is faster than the average of
the two. Always finish the last stretch with whoever's turn it is.

### 10. Only part of the job is given

"A does 2/5 of a job in 8 days" means the whole job takes A 8 / (2/5) = 20 days.

Worked example: Kumar finishes 2/5 of a job in 8 days. Then Meena joins, and
together they finish the rest in 6 days. How long would Meena take alone?
1. Kumar alone: 20 days. Call the job 20 units; Kumar does 1 a day.
2. In 8 days Kumar did 8 units; 12 are left.
3. Together they did 12 units in 6 days, so 2 a day.
4. Meena does 2 - 1 = 1 a day, so Meena alone needs 20 days.
5. Check: 8 days x 1 + 6 days x 2 = 20 units.

### 11. Traps

1. Adding the days (12 + 18) or averaging them instead of adding the rates.
2. In "together 12 days, A 20 days", subtracting days (20 - 12 = 8) instead of
   rates.
3. Efficiency and time swapped: "A is twice as efficient" means A takes half the
   time, not double.
4. Forgetting the "work" part of man-days when the job size changes.
5. Splitting wages equally because "they worked the same number of days".
6. Leak or outlet added instead of subtracted.
7. "Leaves 5 days before the end": that person worked T - 5 days, not 5 days.
8. When a tank is already partly full, the units left to fill are fewer.

### 12. The 60-second method

1. Write each "alone" time. Take their LCM as the total units.
2. Turn every person or pipe into a units-per-hour or per-day rate (negative for
   outlets and leaks).
3. Split the timeline into phases (all together, then someone leaves). Units in
   each phase = rate x time.
4. Units left / rate of those still working = time for the last phase.
5. For people x days x hours questions, use M1 D1 H1 / W1 = M2 D2 H2 / W2.
6. Wages and shares: in the ratio of units done.
7. Check: the together time must be less than the fastest person's alone time.

## Do it
Open the practice set: 12 questions, about 15 minutes. Read them in
`/lab/questions.txt` and save each answer with `answer <question-number> <answer>`,
for example `answer 1 6`. Give numbers without units (days, hours); for option
questions give the letter, like `answer 4 a`.

## Check yourself
Take the quiz: rates and the LCM method, together and alone, efficiency, man-days,
wages and pipes.

## Interview angle
In the OA these are 60-90 second questions where the LCM method saves you from
fraction errors. In interviews the same idea appears as estimation: "one engineer
takes 10 days for this migration and another takes 15; if they pair, when is it
done?" A strong answer says the rates add, gives 6 days, and then adds real-world
sense: coordination overhead means two people rarely reach the full combined
rate. Interviewers notice whether you add rates (not days) and whether you
sense-check that the combined time is below the fastest person's time.
