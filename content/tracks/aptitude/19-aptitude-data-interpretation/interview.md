### Q: Our monthly cloud bill went from Rs 40,000 to Rs 52,000. Talk me through whether that is a big change.
**Mode:** no-ai

First the size: the rise is Rs 12,000 on a base of Rs 40,000, so 12/40 = 30%.
That is a large jump for one month. Then I would ask what it is a percent of
and what is normal: if the bill usually moves 2-5% a month, 30% needs an
explanation. Next I would split the total the way a pie chart does: compute,
storage, network, and compare each slice's share this month with last month.
A slice whose share jumped (say network from 10% to 20% of the bill) is the
likely cause. Finally I would separate absolute and percent: a small service
that doubled may matter less than a big one that grew 15%.

**Follow-ups:**
- The network share went from 10% to 20%. By what percent did the network cost itself grow? (From 4,000 to 10,400, a 160% rise: the share doubled and the total grew too.)
- How would you present this to a manager in one line? ("Bill up 30%, mostly network egress, which went from 4k to 10.4k.")

### Q: An AI answered this DI question. Find the mistake. "Output: Jan 120, Feb 150, Mar 135, Apr 180, May 162, Jun 213. Which month had the highest percent increase over the previous month?"
**Mode:** ai-pair

AI's answer:

```
Increases: Feb +30, Apr +45, Jun +51. Mar and May fell.
Percent increases: Feb 30/150 = 20%, Apr 45/180 = 25%, Jun 51/213 = 23.9%.
Highest: April.
```

The final answer (April) happens to be right, but every percent is computed on
the wrong base. The AI divided by the NEW month's value. Percent change is
change / OLD value: Feb 30/120 = 25%, Apr 45/135 = 33.3%, Jun 51/162 = 31.5%.
With the wrong base the gaps shrink and, on other data, the order can flip.
For example 50 -> 65 (30%) against 200 -> 250 (25%): on the wrong base they
become 23.1% and 20%, still the same order here, but a question that asks for
the value of the percent (25 vs 20) would be marked wrong. I would fix the
base and re-check the ranking.

**Follow-ups:**
- When is "the biggest jump in units" the same as "the biggest percent rise"? (When the bases are equal.)
- A quick way to compare 45/135 and 51/162 without dividing? (Compare each to one third: 45 is exactly one third of 135; 51 is less than one third of 162.)

### Q: How do you manage time on a DI set of five questions in an OA?
**Mode:** no-ai

I give the set about five minutes. The first 30 seconds go on reading the
title, units, total and the series names, and glancing at all five questions,
because several usually reuse the same sums. Then I do the quickest questions
first (a single percent or a share), reuse totals I already have, and look at
the options before any long division: if they are far apart I round to
friendly numbers. If one question needs a long sum and the clock is past five
minutes, I mark my best estimate (if there is no negative marking) or skip it
and move to the next set.

**Follow-ups:**
- When should you not approximate? (When two options are within a few percent of each other.)
- What do you do if the chart's units are "in thousands" and the options are in rupees? (Convert once at the end.)

### Q: A pie chart shows Rent at 90 degrees of a Rs 48,000 budget. A friend says Rent is Rs 43,200. What went wrong?
**Mode:** no-ai

The friend treated 90 degrees as 90%: 90% of 48,000 is 43,200. A pie is 360
degrees, so 90 degrees is 90/360 = one quarter = 25%, and 25% of 48,000 is
Rs 12,000. I always convert an angle to a percent first (angle / 360 x 100) or
use the angle directly as a fraction of 360.

**Follow-ups:**
- What angle is a 15% slice? (15 x 3.6 = 54 degrees.)
- Two slices of 72 and 108 degrees: what is their ratio and their combined share? (2 : 3, and 180/360 = 50%.)
