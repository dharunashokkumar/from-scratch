### Q: I sell two phones at Rs 9,600 each. On one I make 20% profit, on the other 20% loss. Did I gain, lose, or break even? Talk me through it.
**Mode:** no-ai

Most people say "break even", but it is a loss.

1. The phone sold at 20% profit cost 9600 / 1.2 = Rs 8,000.
2. The phone sold at 20% loss cost 9600 / 0.8 = Rs 12,000.
3. Total cost 20,000, total sales 19,200, so I lost Rs 800.
4. 800 / 20,000 = 4% loss.

Why: the 20% loss is taken on the dearer phone and the 20% gain on the cheaper
one, so the loss in rupees is bigger. The quick rule is x*x/100 = 4% loss, and
it holds only when the two selling prices are equal and the two percents are
equal.

**Follow-ups:**
- What if the two cost prices were equal instead of the selling prices? (Then the 20% gain and the 20% loss cancel exactly: no profit, no loss.)
- Same SPs, 10% profit and 10% loss: what is the loss? (1%.)

### Q: A store advertises "Flat 20% off + extra 10% off". A friend says that is 30% off. Is it?
**Mode:** no-ai

No, it is 28%. The extra 10% is taken from the already reduced price.

On a Rs 1,000 shirt: after 20% off you pay 800; 10% of 800 is 80, so you pay 720.
You saved 280 out of 1,000, which is 28%. The formula for two discounts a and b
is a + b - ab/100 = 20 + 10 - 2 = 28.

Stores word it this way because "20% + 10%" sounds like 30 in a shopper's head
while costing them only 28.

**Follow-ups:**
- Which order is better for the customer, 10% then 20% or 20% then 10%? (Same: multiplication does not care about order, 0.9 x 0.8 = 0.8 x 0.9.)
- What single discount equals three discounts of 10% each? (27.1%.)

### Q: An AI tool solved this: "Meena sells a watch for Rs 1,440 at a 10% loss. At what price should Meena sell it to gain 15%?" Its answer is Rs 1,821.60. Check it.
**Mode:** ai-pair

The AI's working:

```
CP = 1440 + 10% of 1440 = 1440 + 144 = 1584
SP for 15% gain = 1584 x 1.15 = 1821.60
```

The second line is fine; the first line is wrong. The 10% loss is 10% of the
**cost price**, not of the selling price. "10% of 1440" uses the wrong base.

Correct working:
1. A 10% loss means SP = 0.9 x CP.
2. CP = 1440 / 0.9 = 1600. Check: 10% of 1600 is 160, 1600 - 160 = 1440.
3. SP for 15% gain = 1600 x 1.15 = Rs 1,840.

How I would say it in an AI-pair round: "The method is right but it took the
percent on the selling price. Going backwards from SP you divide by the
multiplier, you do not add the percent of the later number. I checked by going
forward from 1600 and it gives back 1440."

**Follow-ups:**
- Give a quick test that would have caught the AI's mistake. (Go forward: 1584 x 0.9 = 1425.6, not 1440.)
- If the question had said "a loss of 10% on the selling price", what would the CP be? (Loss = 144, CP = 1584; then the AI's first line would be right.)

### Q: You are pricing a product. The festival sale will give 25% off the marked price, and you still want 20% profit. How high above cost do you mark it?
**Mode:** no-ai

1. I want SP = 1.2 x CP.
2. After the sale SP = 0.75 x MP.
3. So 0.75 x MP = 1.2 x CP, and MP = 1.2 / 0.75 x CP = 1.6 x CP.
4. Mark it 60% above cost. If the cost is Rs 500, the sticker is Rs 800, the sale
   price is Rs 600, and the profit is Rs 100 = 20%.

I would also say out loud that the 25% is on the MP and the 20% is on the CP,
because mixing those two bases is the usual error.

**Follow-ups:**
- If the sale is instead "buy 3, get 1 free", what markup gives 20% profit? (The effective discount is 25%, so again 60%.)
- What if overheads of Rs 50 per item are added? (CP becomes 550, MP 880.)
