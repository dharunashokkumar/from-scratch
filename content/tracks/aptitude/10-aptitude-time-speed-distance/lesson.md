---
id: aptitude-time-speed-distance
title: Time, speed and distance
track: aptitude
level: 1
minutes: 50
prerequisites: [aptitude-ratio-proportion]
skills: [speed-units, average-speed, relative-speed, trains, boats-streams, races, meeting-chase]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Time, speed and distance (TSD) is one of the biggest topics in campus OAs.
TCS NQT, Infosys, Accenture, Wipro, Cognizant, Capgemini and AMCAT/eLitmus style
tests usually have 2-3 questions from this family: trains crossing poles and
platforms, boats in a river, two people meeting, races and "late or early"
problems. They look different, but every one of them is `distance = speed x
time` plus one extra idea: **relative speed**. Get units right (km/h versus m/s)
and these become 60-second questions.

## Picture
![diagram](diagram.d2)

The diagram shows the core triangle (distance, speed, time), the unit switch,
and how each question family picks the right speed and the right distance.

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi takes an auto-rickshaw from Chennai towards
Bengaluru (pretend the road is exactly 360 km). The meter counts kilometres,
Ravi's watch counts hours, and the speedometer tells how many kilometres the auto
eats every hour. Anu starts from Bengaluru towards Chennai an hour later on a
slower bus. Between them lies the "gap" on the road, and both vehicles eat it.

- distance = kilometres on the meter (how much road is covered)
- time = hours on the watch (how long the trip lasts)
- speed = kilometres eaten per hour (distance / time)
- km/h and m/s = two ways to write speed; switch with 5/18 and 18/5
- relative speed = how fast the gap between two movers shrinks or grows
- towards each other = both eat the same gap, so speeds add
- same direction = the faster one closes the gap only by the difference, so speeds subtract
- a train's length = extra road it must cover to fully pass something (its tail must also go past)
- stream = a moving road under a boat (helps going down, hurts going up)

Formulas and shortcuts:

```
name                        plain meaning                                  example
--------------------------  ---------------------------------------------  -----------------------------------
distance = speed x time     the triangle; cover any one, the other two      60 km/h x 3 h = 180 km
km/h to m/s                 multiply by 5/18                               72 km/h = 20 m/s
m/s to km/h                 multiply by 18/5                               15 m/s = 54 km/h
average speed               total distance / total time                    equal distances: 2xy / (x + y)
towards each other          relative speed = s1 + s2                       60 + 40 = 100 km/h
same direction              relative speed = s1 - s2                       60 - 40 = 20 km/h
train passes a pole/man     time = train length / speed                    240 m at 20 m/s -> 12 s
train passes a platform     time = (train + platform) / speed              (240 + 360) / 20 = 30 s
two trains cross            time = (L1 + L2) / relative speed              250 m / 25 m/s = 10 s
boat downstream / upstream  b + s / b - s                                  b 8, s 2 -> 10 and 6
boat and stream from d, u   b = (d + u) / 2, s = (d - u) / 2               d 12, u 6 -> b 9, s 3
late and early              d = s1 x s2 x (time gap) / (s2 - s1)           5 and 6 km/h, 10 min -> 5 km
```

🎬 **What you do, step by step.** Ravi leaves Chennai at 6 am at 60 km/h towards
Bengaluru, 360 km away. Anu leaves Bengaluru at 7 am at 40 km/h towards Chennai.
When and where do they meet?

```
clock      what happens                                  Ravi from Chennai   Anu from Bengaluru   gap left
---------  --------------------------------------------  ------------------  -------------------  --------
6:00 am    Ravi starts, Anu still waiting                0 km                not started          360 km
7:00 am    Ravi drove 1 h at 60; Anu starts now          60 km               0 km                 300 km
           from now both eat the gap: 60 + 40 = 100 km per hour
8:00 am    one more hour: gap shrinks by 100             120 km              40 km                200 km
9:00 am    one more hour: gap shrinks by 100             180 km              80 km                100 km
10:00 am   one more hour: gap shrinks by 100             240 km              120 km               0 km
           gap is 0 -> they meet, stop
check      240 + 120 = 360 km                            fast: 300 / 100 = 3 h after 7 am = 10 am
answer     they meet at 10 am, 240 km from Chennai
```

What if you forget that Anu starts an hour late and divide the full 360 km by
100 km/h from 6 am? You get 3.6 hours, a meeting at 9:36 am, which is the planted
wrong option; the first hour only Ravi was moving.

## Learn

### 1. The triangle: distance, speed, time

`distance = speed x time`, so `speed = distance / time` and
`time = distance / speed`. Cover the one you want and the other two tell you
what to do.

Worked example: a car covers 225 km in 4.5 hours.
1. Speed = 225 / 4.5 = 50 km/h.
2. In 2 hours more at that speed it covers 100 km.

Units must match. Minutes into hours: 45 minutes = 45/60 = 3/4 hour. Metres
into kilometres: 750 m = 0.75 km.

### 2. Switching km/h and m/s

1 km/h = 1000 m / 3600 s = 5/18 m/s.
- km/h to m/s: multiply by 5/18. 72 km/h = 72 x 5/18 = 20 m/s. 54 km/h = 15 m/s.
- m/s to km/h: multiply by 18/5. 25 m/s = 90 km/h.

Learn these pairs by heart: 18 km/h = 5 m/s, 36 = 10, 54 = 15, 72 = 20,
90 = 25, 108 = 30. Train questions almost always use them.

### 3. Ratios: when distance is fixed, time and speed are opposite

For the same distance, double speed means half the time. Speeds in ratio
a : b give times in ratio b : a.

Worked example: Priya walks to college at 4/5 of the usual speed and reaches
10 minutes late. What is Priya's usual time?
1. Speed ratio new : usual = 4 : 5, so time ratio new : usual = 5 : 4.
2. The extra 1 part = 10 minutes.
3. Usual time = 4 parts = 40 minutes.

### 4. Average speed

Average speed = total distance / total time. Never average the speeds unless the
times are equal.

Worked example (different distances): Kumar drives 100 km at 50 km/h and then
150 km at 75 km/h.
1. Times: 2 h and 2 h.
2. Total 250 km in 4 h = 62.5 km/h.

Worked example (equal times): 2 hours at 30 km/h, then 2 hours at 40 km/h. Here
the simple average works: 140 km in 4 h = 35 km/h.

Equal distances at x and y: 2xy / (x + y) (see the averages lesson).

### 5. Relative speed: meeting and chasing

Two movers change the gap between them at the relative speed.
- Towards each other (or away from each other): add the speeds.
- Same direction: subtract the speeds.

Worked example (meeting): the trace above, 10 am.

Worked example (chase): Kumar leaves at 9 am at 30 km/h. Meena leaves from the
same place at 10 am at 50 km/h on the same road.
1. At 10 am Kumar is 30 km ahead.
2. Meena closes the gap at 50 - 30 = 20 km/h.
3. Time to catch up = 30 / 20 = 1.5 h, so at 11:30 am.
4. Distance from start = 50 x 1.5 = 75 km (check: Kumar 30 x 2.5 = 75).

### 6. Trains

A train has length. To pass something completely, its **tail** must also pass,
so the distance is the train's length plus the other thing's length.

1. Passing a pole, a signal or a standing man (no length): distance = train length.
   Train 240 m at 72 km/h (20 m/s): 240 / 20 = 12 s.
2. Passing a platform or a bridge: distance = train + platform.
   Same train, 360 m platform: 600 / 20 = 30 s.
3. Passing a man walking: use relative speed. Train 150 m at 60 km/h, man walking
   at 6 km/h the same way: relative 54 km/h = 15 m/s, time 150 / 15 = 10 s.
4. Two trains: distance = sum of both lengths; speed = sum (opposite directions)
   or difference (same direction). Trains of 100 m and 150 m at 45 km/h each,
   opposite directions: 90 km/h = 25 m/s, time 250 / 25 = 10 s. Trains of 100 m
   and 150 m at 54 and 36 km/h the same way: 18 km/h = 5 m/s, time 250 / 5 = 50 s.

Worked example (find the length): a train passes a pole in 15 s and a 100 m
platform in 20 s.
1. The extra 5 s were spent covering the extra 100 m, so speed = 20 m/s.
2. Length = 20 x 15 = 300 m.

### 7. Boats and streams

The water moves. Going **downstream** (with the current) the boat gets a push;
going **upstream** it fights the current.
- Downstream speed d = b + s (b = boat in still water, s = stream).
- Upstream speed u = b - s.
- Back again: b = (d + u) / 2, s = (d - u) / 2.

Worked example: a boat goes 36 km downstream in 3 h and 36 km upstream in 6 h.
1. d = 12 km/h, u = 6 km/h.
2. b = 9 km/h, s = 3 km/h.

Worked example: boat 8 km/h, stream 2 km/h. A round trip of 24 km each way takes
24 / 10 + 24 / 6 = 2.4 + 4 = 6.4 hours.

### 8. Races

"A beats B by 50 m in a 500 m race" means: when A crosses 500 m, B is at 450 m.
Their speeds are in the ratio 500 : 450 = 10 : 9.

"A gives B a start of 50 m and they finish together" means A runs 500 m while B
runs 450 m, again 10 : 9.

Worked example (beats by metres and seconds): in a 1000 m race A beats B by 100 m
or by 10 s.
1. B needs 10 s to run the last 100 m, so B's speed = 10 m/s.
2. B's time = 1000 / 10 = 100 s. A's time = 100 - 10 = 90 s.

Chain of races: when one runner beats another, multiply the fractions. If A
beats B by 10% of the distance and B beats C by 10%, C covers 0.9 x 0.9 = 0.81 of
the distance when A finishes, so A beats C by 19% (not 20%).

### 9. Late and early

Worked example: Ravi walks to college at 5 km/h and is 6 minutes late. At 6 km/h
Ravi is 4 minutes early. How far is college?
1. The two times differ by 6 + 4 = 10 minutes = 1/6 hour.
2. d/5 - d/6 = 1/6, so d/30 = 1/6 and d = 5 km.
3. Formula: d = 5 x 6 x (1/6) / (6 - 5) = 5 km.
4. Check: 5 km at 5 km/h = 60 min; at 6 km/h = 50 min; 10 minutes apart.

Note: one late and one early means **add** the minutes; both late means subtract.

### 10. "A little faster, an hour less"

Worked example: Anu drives 120 km to an aunt's house. If Anu drove 10 km/h faster,
the trip would take 1 hour less. What is Anu's usual speed?
1. Slow (equation): 120/s - 120/(s + 10) = 1. Multiply out:
   120(s + 10) - 120s = s(s + 10), so 1200 = s^2 + 10s.
2. s^2 + 10s - 1200 = 0 factors as (s + 40)(s - 30) = 0, so s = 30 km/h.
3. Fast (try the options): at 30 km/h the trip takes 4 h; at 40 km/h it takes 3 h.
   One hour less. Done.
4. In an OA, plugging options into "time = distance / speed" is usually faster
   than solving the quadratic.

### 11. Stoppages

Worked example: without stops a bus runs at 60 km/h; with stops its average is
45 km/h. How many minutes does it stop per hour?
1. Because of stops it covers 60 - 45 = 15 km less each hour.
2. At its running speed, 15 km takes 15 / 60 hour = 15 minutes.
3. So it stops 15 minutes every hour.
4. Formula: stop time per hour = (difference of speeds / speed without stops) x 60
   minutes.

### 12. Traps

1. Mixing km/h and metres or seconds without converting.
2. Forgetting the train's own length, or forgetting the platform's.
3. Adding speeds for the same direction or subtracting for opposite.
4. Average speed as the simple mean of the speeds.
5. Starting the relative-speed clock before both movers start.
6. Boats: stream speed as d - u instead of (d - u) / 2.
7. Races: adding the margins (100 m + 100 m = 200 m) instead of chaining.
8. Late/early: subtracting the minutes when one is late and one is early.

### 13. The 60-second method

1. Write the triangle and fix the units first (km/h to m/s if lengths are in
   metres).
2. Ask: one mover or two? If two, same direction (subtract) or opposite (add)?
3. Ask: does anything have length (train, platform, bridge)? Add the lengths.
4. Do both start at the same time? If not, move the first one forward until the
   second starts, then use relative speed on the gap left.
5. Boats: downstream is b + s, upstream is b - s.
6. Check the answer is sensible: a train cannot pass a platform faster than a pole.

## Do it
Open the practice set: 12 questions, about 15 minutes. Read them in
`/lab/questions.txt` and save each answer with `answer <question-number> <answer>`,
for example `answer 1 20`. Give numbers without units (no km/h, m or s);
decimals like `2.5` are fine; for option questions give the letter, like
`answer 6 b`.

## Check yourself
Take the quiz: unit switches, relative speed, trains, boats, races and late or
early.

## Interview angle
In the OA, TSD is about speed: knowing 18 = 5 and 72 = 20, adding lengths for
trains, and choosing add or subtract for relative speed. In interviews it appears
as puzzles asked aloud ("two trains 100 km apart, a bird flies between them...")
and as back-of-the-envelope estimates ("how long will this 50 GB file take on a
100 Mbps link?" is the same triangle with data instead of distance).
Interviewers notice whether you state units, choose the right relative speed
before calculating, and check that the answer makes physical sense.
