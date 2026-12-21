### Q: Our sign-ups grew 20% last month and fell 20% this month. Are we back where we started?
**Mode:** no-ai

No, we are 4% lower. The two changes have different bases. Take 1,000
sign-ups: up 20% gives 1,200; down 20% of 1,200 is 240, which leaves 960. With
multipliers: 1.2 x 0.8 = 0.96. With the successive formula: 20 - 20 +
(20 x -20)/100 = -4%. The fall was counted on a bigger number than the rise,
so it removed more sign-ups than the rise added.

**Follow-ups:**
- What growth next month gets us back to 1,000? (1000/960 = 1.0417, about 4.17%.)
- Does the order matter (down 20% first, then up 20%)? (No, multiplication does not care about order: still 0.96.)

### Q: An AI assistant solved this problem. Check its answer.
**Mode:** ai-pair

Problem: "The price of rice rises 25%. By what percent must a family reduce its
consumption so that its spending on rice does not change?"

The AI wrote:

> "Spending = price x consumption. The price went up by 25%, so to cancel it
> the consumption must go down by the same 25%. Answer: 25%."

The mistake: a 25% rise and a 25% cut do not cancel, because the cut is taken
from a different base. Check the AI's answer: 1.25 x 0.75 = 0.9375, so the
family would actually spend 6.25% LESS, not the same.

Correct working: spending fixed means consumption x 1.25 must equal the old
consumption, so consumption must be multiplied by 1/1.25 = 0.8, a 20% cut.
Formula: r/(100 + r) x 100 = 25/125 x 100 = 20%. Check: 1.25 x 0.8 = 1.

How I would say it: "the AI assumed equal percent changes cancel. They do not,
because the base changes. Multiply the multipliers to check any claim like
this in one line."

**Follow-ups:**
- If the price falls 20%, by how much can consumption rise for the same spend? (20/80 = 25%.)
- Where else does this base trap show up? (Discounts and markups, "A is x% more than B", growth then decline in metrics.)

### Q: The error rate of our API went from 2% to 3%. How would you report that change?
**Mode:** no-ai

I would give both numbers and name them so nobody misreads it: "the error
rate rose by 1 percentage point, from 2% to 3%, which is a 50% relative
increase in errors." Saying only "errors went up 1%" is misleading (it sounds
tiny), and saying only "errors went up 50%" without the base sounds alarming.
I would also add the absolute count: at 10 million requests a day, that is
200,000 vs 300,000 failed requests, 100,000 more failures a day.

**Follow-ups:**
- When is the relative number more useful? (When comparing changes across services with very different baselines.)
- How would you check the change is real and not noise? (Compare with normal daily variation, look at the time it started, correlate with deploys.)

### Q: Roughly how many years does it take for prices to double at 6% inflation? Estimate aloud.
**Mode:** no-ai

Use the rule of 72: doubling time is about 72 / rate = 72 / 6 = 12 years. It
comes from compound growth: start x 1.06^n = 2 x start. Check: 1.06^12 is
about 2.01, so 12 years is right. The rule is good for rates between about 2%
and 15%. A simple-interest guess (100 / 6 = 16.7 years) overestimates because
it ignores growth on growth.

**Follow-ups:**
- At 9%? (About 8 years.)
- If a salary grows 10% a year, how many times bigger is it after 3 years? (1.1^3 = 1.331, about a third more, not 30%.)
