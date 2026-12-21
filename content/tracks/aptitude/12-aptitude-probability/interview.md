### Q: A family has two children and you are told at least one of them is a boy. What is the probability that both are boys?
**Mode:** no-ai

Assume each child is equally likely to be a boy (B) or a girl (G), independently.

1. Sample space for two children, written in birth order: BB, BG, GB, GG. Four
   equally likely outcomes.
2. "At least one boy" removes GG. Three outcomes left: BB, BG, GB, still equally
   likely.
3. Both boys: only BB. P = **1/3**.

The common wrong answer is 1/2, which comes from thinking "the other child is a
boy or a girl". That ignores that BG and GB are two different outcomes.

**Follow-ups:**
- What if you are told the OLDER child is a boy? (Outcomes BB, BG: P = 1/2. The information is different, so the answer changes.)
- How would you check your answer quickly? (Simulate: list or code 1000 random families, keep those with at least one boy, count BB.)

### Q: An AI says the probability of getting at least one six in 4 throws of a die is 4 x 1/6 = 2/3. Is it right?
**Mode:** ai-pair

The AI wrote:

```
P(six on one throw) = 1/6
4 throws, so P(at least one six) = 1/6 + 1/6 + 1/6 + 1/6 = 4/6 = 2/3
```

The mistake: adding works only for events that cannot happen together. "Six on
throw 1" and "six on throw 2" can both happen, so adding counts those outcomes
twice (or more). A quick way to see it is wrong: with 6 throws the same method
gives 6/6 = 1 (certain), and with 7 throws more than 1, which is impossible.

Correct method, the complement:
1. P(no six on one throw) = 5/6.
2. P(no six in 4 independent throws) = (5/6)^4 = 625/1296.
3. P(at least one six) = 1 - 625/1296 = **671/1296**, about 0.518.

So it is just over a half, not two thirds.

**Follow-ups:**
- How many throws do you need before the chance of at least one six passes 1/2? (4: (5/6)^3 is about 0.579, so 3 throws give about 0.42; 4 throws give about 0.52.)
- When IS adding correct? (For mutually exclusive events, like "exactly one six" in throw 1 only vs throw 2 only, counted carefully.)

### Q: We run 3 independent servers, each up 99% of the time. What is the chance that at least one is up? That all three are up?
**Mode:** no-ai

1. At least one up: the only bad case is all three down. Each is down with
   probability 0.01, independently: 0.01 x 0.01 x 0.01 = 0.000001. So at least
   one up = 1 - 0.000001 = **0.999999** (99.9999%).
2. All three up: 0.99 x 0.99 x 0.99 = 0.970299, about **97%**.

The interesting point to say aloud: redundancy (any one is enough) makes the
system far more available, but a chain where all three are needed (a request
passes through 3 services in a row) is LESS available than any one service.

I would also say the assumption out loud: independence. Servers in the same
rack or region often fail together, so the real number is worse than 99.9999%.

**Follow-ups:**
- What availability does a chain of 5 services at 99.9% each have? (0.999^5, about 99.5%.)
- How would you make failures closer to independent? (Different racks, zones or regions; no shared single point of failure.)

### Q: A game: you throw a die; on a six you win Rs 10, otherwise you pay Rs 3. Would you play? Explain with numbers.
**Mode:** no-ai

Use expected value: the average result per game over many games.

1. Win Rs 10 with probability 1/6: contributes 10 x 1/6 = 10/6.
2. Lose Rs 3 with probability 5/6: contributes -3 x 5/6 = -15/6.
3. Expected value = (10 - 15) / 6 = -5/6, about **-Rs 0.83 per game**.

On average you lose about 83 paise every game, so over 60 games you expect to
be about Rs 50 down. I would not play. The game becomes fair if the prize is
Rs 15 (15/6 - 15/6 = 0).

**Follow-ups:**
- Why can someone still win money playing it a few times? (Expected value is a long-run average; short runs vary.)
- Where does expected value show up in engineering? (Average latency with a cache hit rate, expected cost of retries, capacity planning.)
