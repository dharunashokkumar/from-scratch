---
id: aptitude-profit-loss
title: Profit, loss and discount
track: aptitude
level: 1
minutes: 45
prerequisites: [aptitude-percentages]
skills: [profit-loss-percent, cp-from-sp, discount-markup, successive-discount, false-weights, buy-get-offers]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Profit and loss is the most "shop-like" topic in every quantitative section.
TCS NQT numerical ability, Infosys, Accenture cognitive, Wipro, Cognizant,
Capgemini and AMCAT/eLitmus style tests usually have 1-3 questions on it, and
it hides inside data interpretation sets too ("what was the profit percent in
2023?"). Each question should take about a minute. They are easy marks once
you know one rule: **profit and loss percent are on the cost price, discount
percent is on the marked price.** Almost every wrong option in these questions
is built by breaking that rule.

## Picture
![diagram](diagram.d2)

The diagram shows the three prices of one item in a line: cost price at the
bottom, marked price at the top, selling price in between, and which price each
percent is measured from.

## 💡 Understand it simply

🏠 **Real-life picture.** Kumar runs a kirana shop. Kumar buys a pressure cooker
from the wholesaler, sticks a price tag on it, and when a customer bargains,
gives a little off the tag. At night Kumar counts what the shop earned on that cooker.

- CP (cost price) = what Kumar paid the wholesaler (Kumar's own money that went out)
- MP (marked price, list price) = the number written on the sticker (a wish, not money yet)
- discount = the cut Kumar gives off the sticker (always measured from the sticker)
- SP (selling price) = the money the customer actually puts in Kumar's hand
- profit = SP - CP when the customer paid more than Kumar spent (money gained)
- loss = CP - SP when the customer paid less than Kumar spent (money lost)
- profit % and loss % = the gain or loss compared with Kumar's own money (the CP)
- markup = how far above the CP Kumar writes the sticker (measured from the CP)

Formulas and shortcuts:

```
name                      plain meaning                          example
------------------------  -------------------------------------  -----------------------------------
profit                    SP - CP                                CP 800, SP 900 -> profit 100
profit %                  profit / CP x 100   (on CP, always)    100 / 800 x 100 = 12.5%
loss %                    loss / CP x 100     (on CP, always)    CP 500, SP 450 -> 50/500 = 10%
SP from CP                SP = CP x (100 + p%) / 100             CP 800, 25% profit -> 1000
CP from SP                CP = SP x 100 / (100 + p%)             SP 1080, 20% profit -> 900
discount %                discount / MP x 100 (on MP, always)    MP 1000, SP 900 -> 10%
markup then discount      SP = CP x (1 + m) x (1 - d)            +50%, -20% -> 1.5 x 0.8 = 1.2
two discounts a%, b%      single = a + b - ab/100                20%, 10% -> 28% (not 30%)
same SP, x% up, x% down   always a LOSS of x*x/100 %             20% and 20% -> 4% loss
false weight              gain % = (true - false)/false x 100    900 g for 1 kg -> 100/900 = 11.11%
buy n get m free          discount % = m / (n + m) x 100         buy 3 get 1 -> 1/4 = 25%
```

🎬 **What you do, step by step.** Kumar buys a cooker for Rs 800. Kumar writes
the sticker 50% above that cost. A customer bargains and gets two discounts one
after the other: 20% off, then a further 10% off. What is Kumar's profit percent?

```
step you take                               numbers you hold after it
------------------------------------------  ---------------------------------------------
write down the cost                         CP = 800
markup 50% (measured from CP)               50% of 800 = 400  -> MP = 800 + 400 = 1200
discount round 1: 20% off the sticker       20% of 1200 = 240 -> price now 1200 - 240 = 960
discount round 2: 10% off the NEW price     10% of 960 = 96   -> price now 960 - 96 = 864
no more discounts -> stop                   SP = 864
profit = SP - CP                            864 - 800 = 64
profit % = profit / CP x 100                64 / 800 x 100 = 8
check with multipliers                      800 x 1.5 x 0.8 x 0.9 = 864   (same SP)
check the single discount                   20 + 10 - (20 x 10)/100 = 28% -> 1200 x 0.72 = 864
answer                                      profit 8%
```

What if you simply add the two discounts to 30%? You get SP = 1200 x 0.7 = 840,
profit 40 and "5% profit", which is exactly the wrong option the examiner put
in the list; the second discount is taken from 960, not from 1200.

## Learn

### 1. The five words, in Kumar's shop

Before any formula, fix the five words.

1. **CP**: the cost price, money that went out of Kumar's pocket for the item.
   If Kumar also paid transport or repair, that is added to the CP ("overheads").
2. **MP**: the marked price on the sticker. Nobody has paid it yet.
3. **Discount**: the amount cut from the MP.
4. **SP**: the selling price, money that came in. SP = MP - discount.
5. **Profit or loss**: SP minus CP. Positive is profit, negative is loss.

The order on a number line is always the same in a normal shop:
`CP <= SP <= MP` when there is profit. In a loss, SP falls below CP.

### 2. Profit percent and loss percent are always on CP

Profit percent answers: "for every Rs 100 of my own money, how much did I gain?"
So the base is the CP.

Worked example: Anu buys a bag for Rs 450 and sells it for Rs 540.
1. Profit = 540 - 450 = 90.
2. Profit % = 90 / 450 x 100 = 20%.
3. Answer: 20% profit.

Worked example (loss): Ravi buys a cycle for Rs 2,500 and sells it for Rs 2,200.
1. Loss = 2500 - 2200 = 300.
2. Loss % = 300 / 2500 x 100 = 12%.

**Fast OA shortcut: the multiplier.** A 20% profit means SP = 1.2 x CP. A 12%
loss means SP = 0.88 x CP. Thinking in multipliers turns every question into
one multiplication or one division.

### 3. Going backwards: finding CP when you know SP

This is where most people lose marks.

Worked example: Meena sells a watch for Rs 1,440 at a loss of 10%. What is the CP?
1. A 10% loss means SP = 0.9 x CP.
2. So CP = 1440 / 0.9 = 1600.
3. Check: 10% of 1600 is 160, and 1600 - 160 = 1440. Correct.
4. Answer: Rs 1,600.

The wrong way: "10% of 1440 is 144, so CP = 1440 + 144 = 1584." That takes the
percent from the SP. The examiner always lists 1584 as an option.

Follow-up: at what price should Meena sell to gain 15%? SP = 1600 x 1.15 =
Rs 1,840. Always find the CP first, then go forward.

### 4. Marked price and discount: discount is on MP

Worked example: a shirt is marked Rs 1,200 and sold at 15% discount.
1. Discount = 15% of 1200 = 180.
2. SP = 1200 - 180 = 1020. (Fast: 1200 x 0.85 = 1020.)

Going backwards from SP to MP works the same way as CP from SP:
if a 25% discount leaves SP = 600, then MP = 600 / 0.75 = 800.

### 5. Markup, then discount (the most common OA question)

Shopkeepers mark the sticker high so that after a discount they still make a profit.

Worked example: Priya marks goods 40% above CP and then gives a 10% discount.
What is Priya's profit percent?
1. Take CP = 100 (any number works; 100 makes percent free).
2. MP = 140.
3. Discount 10% of 140 = 14, so SP = 126.
4. Profit = 26 on a CP of 100, so 26%.
5. Fast: 1.4 x 0.9 = 1.26, so 26%.

Reverse version: "How much above CP must a trader mark goods so that after a 20%
discount the trader still makes 20% profit?"
1. Want SP = 1.2 x CP.
2. SP = 0.8 x MP, so 0.8 x MP = 1.2 x CP.
3. MP = 1.5 x CP, so mark 50% above CP.
4. If CP = 600, the sticker says 900.

### 6. Successive discounts: never add them

"20% off, then an extra 10% off" is **not** 30%. The second discount is taken
from the already-reduced price.

Slow safe method: on Rs 100, after 20% you hold 80; 10% of 80 is 8, so you hold
72. The total discount is 28%.

Fast formula for two discounts a% and b%: single discount = a + b - ab/100.
- 20 and 10: 20 + 10 - 2 = 28%.
- 25 and 20: 25 + 20 - 5 = 40%.
- Three discounts: combine two, then combine the result with the third.
  10, 10, 10: first 10 + 10 - 1 = 19; then 19 + 10 - 1.9 = 27.1%.

The same formula with a plus and a minus handles "price up a%, then down b%":
net change = a - b - ab/100. Up 20, down 20 gives 20 - 20 - 4 = -4, a 4% fall.

### 7. Same SP, one at x% profit, one at x% loss

Worked example: Kumar sells two phones at Rs 9,600 each. On one Kumar gains 20%,
on the other Kumar loses 20%. Overall?
1. Phone 1: SP = 1.2 x CP, so CP = 9600 / 1.2 = 8000.
2. Phone 2: SP = 0.8 x CP, so CP = 9600 / 0.8 = 12000.
3. Total CP = 20000. Total SP = 19200.
4. Loss = 800. Loss % = 800 / 20000 x 100 = 4%.
5. Shortcut: x*x/100 = 20 x 20 / 100 = 4% loss.

Why it is always a loss: the loss happens on the dearer phone (CP 12000) and the
profit on the cheaper one (CP 8000), so the same 20% hurts more than it helps.
The shortcut works only when **both SPs are equal and both percents are equal**.
"No profit no loss" is the planted wrong option.

### 8. False weights and dishonest dealers

A trader claims to sell at cost price but gives only 900 g when calling it 1 kg.
1. The customer pays for 1000 g.
2. The trader spent money on only 900 g.
3. Gain = 100 g on 900 g, so gain % = 100 / 900 x 100 = 11.11% (the base is
   what the trader actually gave, the false weight).

When the trader also sells above cost, multiply the two effects.
Worked example: Ravi sells rice at 10% above cost and also uses an 880 g weight
for 1 kg.
1. For each "kg" sold Ravi receives 1.1 x (cost of 1000 g).
2. Ravi spends the cost of 880 g only.
3. Gain multiplier = 1.1 x 1000 / 880 = 1.25.
4. Gain = 25%.

### 9. Buy n, get m free

"Buy 3, get 1 free" means you pay for 3 and take home 4.
1. You pay for 3 out of 4 items, so you get 1 out of 4 free.
2. Effective discount = 1 / 4 = 25%.
3. General rule: discount % = m / (n + m) x 100. Buy 4 get 1 is 1/5 = 20%.

A related shape: "the CP of 15 articles equals the SP of 12 articles". Say each
article costs Rs 1, so 15 articles cost 15; that money comes back from selling
12, so each sells at 15/12 = 1.25. Profit = 25%. Shortcut: (15 - 12) / 12 x 100.
The base is the number **sold** (12), not 15.

### 10. A two-condition word problem

Worked example: Anu sells a lamp at 20% profit. Had Anu bought it 10% cheaper and
sold it for Rs 60 less, Anu would have gained 25%. Find the CP.
1. Let CP = x. Actual SP = 1.2x.
2. New CP = 0.9x. New SP = 1.2x - 60.
3. New SP is 25% above new CP: 1.2x - 60 = 1.25 x 0.9x = 1.125x.
4. 1.2x - 1.125x = 60, so 0.075x = 60 and x = 800.
5. Check: SP 960; new CP 720, new SP 900, 900 / 720 = 1.25. Correct.
6. Answer: Rs 800.

### 11. Three more OA-style problems, slow and fast

**Overheads.** Priya buys an old scooter for Rs 18,000, spends Rs 2,000 on
repairs, and sells it for Rs 22,500. Profit percent?
1. True CP = 18000 + 2000 = 20000 (repairs are part of the cost).
2. Profit = 22500 - 20000 = 2500.
3. Profit % = 2500 / 20000 x 100 = 12.5%.
4. Trap option: 4500 / 18000 = 25%, which ignores the repair bill.

**Discount plus a free item.** A shop marks a shirt Rs 800, gives 10% off, and
also throws in one shirt free for every 3 bought. Ravi buys 3. What single
discount on the marked price did Ravi really get?
1. Slow: Ravi pays for 3 shirts at 720 each = 2160 and takes home 4 shirts worth
   4 x 800 = 3200 at marked price.
2. Ravi paid 2160 / 3200 = 0.675 of the marked value, so the discount is 32.5%.
3. Fast: the free offer is 1/4 = 25% and the cash discount is 10%, two discounts
   in a row: 25 + 10 - 2.5 = 32.5%.

**Finding the marked price from a profit target, slow and fast.** CP = Rs 1,500;
the trader wants 12% profit after a 20% discount.
1. Slow: wanted SP = 1500 + 12% of 1500 = 1680. After 20% off, 80% of MP = 1680.
   MP = 1680 / 0.8 = 2100.
2. Fast: MP = CP x 1.12 / 0.8 = 1500 x 1.4 = 2100.

### 12. Traps

1. Taking profit % or loss % on the SP instead of the CP.
2. Taking discount on the CP instead of the MP.
3. Adding successive discounts (20 + 10 = 30) instead of 28.
4. Answering "no profit no loss" for equal SPs at x% up and x% down.
5. False weights: dividing by 1000 instead of by the false weight.
6. "CP of 15 = SP of 12": dividing by 15 instead of 12.
7. Reading "profit of 20% on SP" as if it were on CP. If the question really
   says "on SP", follow it: profit = 0.2 x SP, so CP = 0.8 x SP.
8. Forgetting overheads: repair and transport are part of the CP.

### 13. The 60-second method

1. Write CP, MP, SP as three boxes. Fill what the question gives.
2. Set the unknown base to 100 if no rupee value is given.
3. Turn every percent into a multiplier: +20% is x1.2, -15% is x0.85.
4. Chain the multipliers in the order things happen (markup, then each discount).
5. Going backwards? Divide, never subtract a percent of the later number.
6. Profit % = (final multiplier - 1) x 100, measured on CP.
7. Before choosing, ask: "is my base the CP for profit and the MP for discount?"
   and look for the planted option made by breaking that rule.

## Do it
Open the practice set: 12 questions, about 15 minutes. Read them in
`/lab/questions.txt` and save each answer with `answer <question-number> <answer>`,
for example `answer 3 1020`. Give numbers without units or percent signs; for
option questions give the letter, like `answer 4 b`. Press Check to see which
ones are right.

## Check yourself
Take the quiz: the base of each percent, finding CP from SP, successive
discounts, and the equal-SP trap.

## Interview angle
In the OA these are one-minute questions. In interviews they come back in two
ways: as a puzzle asked aloud ("I sell two phones at the same price, one at 20%
profit and one at 20% loss; did I gain?") and as a business-sense check ("a
store gives 20% plus 10% off; is that 30%?"). Interviewers notice whether you
name the base of each percent before calculating, whether you sanity-check with
CP = 100, and whether you can explain why the equal-SP case is always a loss.
