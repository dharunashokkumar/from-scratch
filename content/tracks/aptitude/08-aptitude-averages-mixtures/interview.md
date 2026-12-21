### Q: We added a fast cache and our average API response time fell from 200 ms to 120 ms. Does that mean every request got faster?
**Mode:** no-ai

Not necessarily. The average is a weighted average of two groups: cache hits
(very fast) and cache misses (still slow). If 50% of requests now hit a 40 ms
cache and the other 50% still take 200 ms, the average is
0.5 x 40 + 0.5 x 200 = 120 ms, but half the users saw no change at all.

So I would look at the mix (hit rate) and at percentiles (p50, p95, p99), not
only the mean. The same idea as a class average: two sections of different sizes
pull the combined average towards the bigger one.

**Follow-ups:**
- What hit rate would bring the average down to 80 ms, if hits take 40 ms and misses 200 ms? (75%: 0.75 x 40 + 0.25 x 200 = 80.)
- Why can a single very slow request hurt the mean but not the median?

### Q: (Puzzle asked aloud) You drive 60 km to a town at 30 km/h. How fast must you drive the 60 km back so that your average speed for the whole trip is 60 km/h?
**Mode:** no-ai

It is impossible. An average of 60 km/h over 120 km means the whole trip must
take 120 / 60 = 2 hours. The first leg alone at 30 km/h already took 60 / 30 =
2 hours, so the return would need zero time, an infinite speed.

The trap is to say 90 km/h because (30 + 90) / 2 = 60. Average speed is total
distance over total time, and over equal distances it is 2xy / (x + y), which
with x = 30 can never reach 60.

**Follow-ups:**
- What return speed gives a 40 km/h average? (2 x 30 x y / (30 + y) = 40, so y = 60.)
- Which situations make the simple average of speeds correct? (Equal times at each speed, not equal distances.)

### Q: An AI solved this: "A can holds 40 L of milk. 8 L is taken out and replaced with water, three times. How much milk is left?" It answered 16 L. Review it.
**Mode:** ai-pair

The AI's working:

```
Each time 8 L of milk is removed.
Milk left = 40 - 3 x 8 = 16 L
```

The first line is wrong after round 1. From round 2 onwards the 8 L taken out is
a mix of milk and water, so less than 8 L of milk leaves each time.

Correct working:
1. Round 1: milk 40 -> 32 (all 8 L were milk). Water 8.
2. Round 2: the can is 32/40 = 80% milk, so the 8 L removed holds 6.4 L milk.
   Milk 25.6.
3. Round 3: the can is 25.6/40 = 64% milk, so 5.12 L milk leaves. Milk 20.48.
4. Formula: 40 x (1 - 8/40)^3 = 40 x 0.512 = 20.48 L.

A quick check that would have caught it: after three rounds the can has
received 24 L of water, but some of that water was itself taken out again, so
water must be less than 24 L and milk more than 16 L.

**Follow-ups:**
- After how many rounds does milk first fall below half? (Round 4: 40 x 0.8^4 = 16.384.)
- How does the answer change if 8 L is removed but 10 L of water is added each time? (The volume changes, so the simple formula no longer applies; trace it round by round.)

### Q: In an OA you get "find the average of 497, 503, 488, 512, 505". How do you do it in under 20 seconds?
**Mode:** no-ai

Use an assumed base instead of adding the full numbers.
1. Base 500. Differences: -3, +3, -12, +12, +5.
2. They add up to +5. Divided by 5 gives +1.
3. Average = 501.

I would say that I pick a base near the middle so the differences are small, and
that the differences around the true average always add up to zero, which is a
quick check.

**Follow-ups:**
- What base would you pick for 71, 68, 74, 69, 73? (70: differences +1, -2, +4, -1, +3 = +5, average 71.)
- How would you check an answer like 501 in two seconds? (It must lie between the smallest and largest value and near the middle.)
