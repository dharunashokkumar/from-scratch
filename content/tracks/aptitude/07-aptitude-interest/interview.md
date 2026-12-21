### Q: Explain compound interest to a friend who has never studied it, and why it beats simple interest.
**Mode:** no-ai

Think of a fixed deposit as renting your money to the bank. With simple interest
the bank pays the rent out to you every year, so the deposit stays the same and
the rent is the same every year. With compound interest the rent is put back
into the deposit, so next year you earn rent on the rent as well.

Rs 10,000 at 10% for 3 years:
- Simple: 1000 + 1000 + 1000 = 3000.
- Compound: 1000 + 1100 + 1210 = 3310.

The extra 310 is the rent earned on earlier rent. In year 1 the two are equal,
and the gap grows every year, which is why long-term savings are about time.

**Follow-ups:**
- Is CI ever smaller than SI for the same P, R and T? (No. Equal for 1 year with yearly compounding, larger after.)
- What changes if the bank compounds monthly? (Slightly more interest: the rent is added back sooner.)

### Q: Roughly how long does money take to double at 9% per year? How would you get the exact value?
**Mode:** no-ai

Quick estimate with the rule of 72: 72 / 9 = 8 years. I would say clearly that it
is an approximation that works well for rates around 6-12%.

Exact: solve 1.09^n = 2, so n = log 2 / log 1.09, about 8.04 years. Without a
calculator I can also check by multiplying: 1.09^4 is about 1.41, and 1.41^2 is
about 1.99, so 8 years is very close.

**Follow-ups:**
- At what rate would money double in 6 years? (About 12% by the rule of 72.)
- Why is it 72 and not 70 or 69? (72 divides nicely by many numbers; 69.3 is closer for continuous compounding, 72 fits typical yearly rates better.)

### Q: An AI assistant computed the compound interest on Rs 8,000 at 10% per annum, compounded half-yearly, for 1.5 years, as Rs 2,648. Review its work.
**Mode:** ai-pair

The AI's working:

```
A = 8000 x (1 + 10/100)^3 = 8000 x 1.331 = 10648
CI = 10648 - 8000 = 2648
```

It correctly found 3 periods (1.5 years = 3 half-years) but kept the yearly rate
of 10%. Half-yearly compounding means 5% per half-year.

Correct working:
1. Rate per period = 10 / 2 = 5%. Periods = 1.5 x 2 = 3.
2. A = 8000 x 1.05^3 = 8000 x 1.157625 = 9261.
3. CI = 9261 - 8000 = Rs 1,261.

A quick sanity check would have caught it: simple interest for 1.5 years at 10%
is only 1200, and compound interest should be just a little above SI, not more
than double it.

**Follow-ups:**
- What would the answer be with yearly compounding for 1.5 years? (Usually: one full year at 10%, then half a year at 5% on 8800, giving 9240, CI 1240.)
- Write the general rule the AI should have followed. (Rate R/k and periods k x n for k compoundings a year.)

### Q: A bank offers a loan at 12% per annum compounded monthly. Another offers 12.5% compounded yearly. Which is cheaper for the borrower?
**Mode:** no-ai

Compare effective annual rates, not the headline numbers.
1. Monthly: 1% a month for 12 months. 1.01^12 is about 1.1268, so about 12.68% a year.
2. Yearly: 12.5% a year exactly.
3. 12.5% is lower, so the yearly offer is cheaper, even though "12%" sounds lower.

I would mention that banks print the effective rate (often called APR or annual
effective rate) for exactly this reason, and that fees also change the real cost.

**Follow-ups:**
- Estimate 1.01^12 without a calculator. (1 + 12 x 0.01 + 66 x 0.0001 = 1.1266, close enough.)
- For a fixed deposit, which offer would you pick as a saver? (The one with the higher effective rate.)
