---
id: aptitude-probability
title: Probability
track: aptitude
level: 2
minutes: 55
prerequisites: [aptitude-permutations-combinations]
skills: [sample-space, coins-dice-cards, balls-from-bags, with-without-replacement, complement-at-least-one, independent-events, odds]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Probability appears in most campus OAs: TCS NQT, Infosys, Wipro, Accenture,
Cognizant and Capgemini usually ask 1-2 questions on coins, dice, cards or
balls from a bag, and AMCAT and eLitmus style tests ask slightly harder ones.
The options are fractions that look alike (5/14, 5/16, 25/64), so one slip in
counting picks the wrong option. Product companies and data or ML roles go
further: expected value, "what is the chance at least one server fails", or
a quick sanity check on an A/B test. It is also a favourite puzzle to ask
aloud, because it shows whether you count carefully.

## Picture
![diagram](diagram.d2)

Every question is the same fraction: **ways you want / all equally likely
ways**. The diagram shows how to pick the counting method and when to use the
"1 minus" shortcut.

## 💡 Understand it simply

🏠 **Real-life picture.** The hostel warden allots rooms by lottery. All the
chits go into a steel box, the box is shaken, and Meena pulls one chit without
looking. Every chit has the same chance. Meena wants a ground-floor room. Meena's
chance is simply: how many chits say "ground floor", out of how many chits are
in the box.

- experiment = shaking the box and pulling one chit (tossing a coin, throwing a die, drawing a card)
- outcome = one chit that could come out
- sample space = all the chits in the box (every possible outcome)
- event = the set of chits Meena would be happy with
- probability = happy chits / all chits, always between 0 (impossible) and 1 (certain)
- with replacement = Meena reads the chit and puts it back before the next pull (the box is the same every time)
- without replacement = Meena keeps the chit (next pull, the box has one chit fewer)
- complement = the chits Meena would NOT be happy with: P(not A) = 1 - P(A)
- independent events = pulls from two different boxes: one result does not change the other's chances
- odds in favour = happy chits : unhappy chits (a ratio, not a fraction of the total)

The rules and cases:

```
case                     plain meaning                           formula / count             example
-----------------------  --------------------------------------  --------------------------  ---------------------------
basic                    want / all (equally likely)             favourable / total          king from a pack = 4/52 = 1/13
coins (n tosses)         each toss doubles the outcomes          total 2^n                   3 coins: 8 outcomes
exactly k heads          choose which tosses are heads           nCk / 2^n                   2 heads in 3: 3/8
dice (2 dice)            6 x 6 ordered pairs                     total 36                    sum 7: 6/36 = 1/6
cards                    52 cards = 4 suits x 13                 count in the deck           red or king: 28/52 = 7/13
bag, without replacing   use combinations                        aCr / nCr                   2 red of 5R3B: 10/28 = 5/14
bag, with replacing      same bag every draw                     multiply same fraction      both red: 5/8 x 5/8 = 25/64
complement               happens = 1 - does not happen           1 - P(none)                 at least one head in 4: 15/16
OR (A or B)              add, remove the overlap                 P(A)+P(B)-P(A and B)        king or heart: 16/52 = 4/13
AND, independent         multiply                                P(A) x P(B)                 two passes: 4/5 x 3/4 = 3/5
AND, dependent           multiply, but update the second         P(A) x P(B after A)         2 aces: 4/52 x 3/51 = 1/221
odds a : b in favour     a good for every b bad                  P = a / (a + b)             2 : 7 -> 2/9
```

🎬 **What you do, step by step.** A bag has 3 red balls (R1, R2, R3) and 2
blue balls (B1, B2). Meena draws one ball, keeps it, then draws a second ball.
What is the probability that both balls are red?

```
step you take                                   what you hold after it
----------------------------------------------  ----------------------------------------------
read: "keeps it"                                WITHOUT replacement: the bag shrinks
bag before draw 1                               R1 R2 R3 B1 B2          (5 balls)
all ordered draws: 5 choices, then 4            5 x 4 = 20 equally likely (first, second) pairs
count the red-red pairs, one round per first ball:
  round 1: first ball R1, bag now R2 R3 B1 B2   second red: R2 or R3 -> 2 good pairs     running 2
  round 2: first ball R2, bag now R1 R3 B1 B2   second red: R1 or R3 -> 2 good pairs     running 4
  round 3: first ball R3, bag now R1 R2 B1 B2   second red: R1 or R2 -> 2 good pairs     running 6
  round 4: first ball B1, bag now R1 R2 R3 B2   first ball is blue -> 0 good pairs       running 6
  round 5: first ball B2, bag now R1 R2 R3 B1   first ball is blue -> 0 good pairs       running 6
  round 6: no first ball left                   listing stops: 6 good out of 20
fraction                                        6 / 20
lowest terms (divide top and bottom by 2)       3/10
fast check, multiply along the draws:
  draw 1 red                                    3 red of 5 -> 3/5     bag left: 2 red, 2 blue
  draw 2 red (after one red is gone)            2 red of 4 -> 2/4
  multiply                                      3/5 x 2/4 = 6/20 = 3/10   (same answer)
combination check                               3C2 / 5C2 = 3 / 10 = 3/10 (same answer)
```

What if you forget that the first red ball was kept out of the bag? You
multiply 3/5 x 3/5 and get 9/25 (the with-replacement answer) instead of 3/10.

## Learn

### 1. What a probability number means

Probability = (number of ways the thing you want can happen) / (number of all
possible ways), when all the ways are **equally likely**. It is always between
0 and 1: 0 means impossible, 1 means certain, 1/2 means "half the time in the
long run". Write the answer as a fraction in lowest terms unless the options
use decimals.

Worked example: a die is thrown. P(an even number)?
1. All outcomes: 1, 2, 3, 4, 5, 6. Total = 6.
2. Wanted: 2, 4, 6. Count = 3.
3. P = 3/6 = **1/2**.

### 2. Coins

A coin has 2 faces: H (head) and T (tail). n tosses (or n coins at once) give
2^n outcomes: 1 coin 2, 2 coins 4, 3 coins 8, 4 coins 16.

Slow safe method for 3 coins: write all 8.

```
HHH  HHT  HTH  HTT  THH  THT  TTH  TTT
```

- Exactly 2 heads: HHT, HTH, THH -> **3/8**.
- At least 2 heads: those 3 plus HHH -> **4/8 = 1/2**.

Fast method: exactly k heads in n tosses = nCk / 2^n (choose which tosses are
the heads). 5 coins, exactly 3 heads: 5C3 / 32 = 10/32 = **5/16**.

### 3. Dice

A die has faces 1 to 6. Two dice give 6 x 6 = 36 ordered pairs. (2, 5) and
(5, 2) are different outcomes: think of one die as red and one as blue.

How many pairs give each sum (memorise the shape: up to 7, then down):

```
sum:    2  3  4  5  6  7  8  9  10  11  12
pairs:  1  2  3  4  5  6  5  4   3   2   1      (total 36)
```

Worked examples:
1. P(sum 8) = 5/36. The pairs: (2,6) (3,5) (4,4) (5,3) (6,2).
2. P(doublet, both dice the same) = 6/36 = **1/6**.
3. P(sum at most 4) = sums 2, 3, 4 = 1 + 2 + 3 = 6 -> **1/6**.
4. P(product is even) = 1 - P(both odd) = 1 - (3/6 x 3/6) = 1 - 1/4 = **3/4**.

### 4. Playing cards, from zero

If you have never played cards, here is everything an OA assumes:

```
A pack (deck) has 52 cards.
4 suits, 13 cards each:   spades and clubs   = BLACK  (26 cards)
                          hearts and diamonds = RED   (26 cards)
13 ranks in every suit:   A (ace), 2, 3, 4, 5, 6, 7, 8, 9, 10, J (jack), Q (queen), K (king)
so: 4 aces, 4 kings, 4 queens, 4 jacks, 4 of every number
face cards = J, Q, K     -> 3 per suit x 4 suits = 12 face cards
```

Some books also call A, K, Q, J "honours" (16 cards). If a question says
"face card", use 12 unless it clearly says otherwise.

Worked examples (one card drawn):
1. P(heart) = 13/52 = **1/4**.
2. P(face card) = 12/52 = **3/13**.
3. P(red king) = 2/52 = **1/26** (king of hearts, king of diamonds).
4. P(black face card) = 6/52 = **3/26**.
5. P(king or heart) = 4 + 13 - 1 = 16 (the king of hearts was counted twice)
   -> 16/52 = **4/13**.

Two cards drawn together (no replacement), P(both aces):
1. Ways to pick 2 aces from 4: 4C2 = 6.
2. Ways to pick any 2 cards from 52: 52C2 = 1326.
3. P = 6/1326 = **1/221**. Check: 4/52 x 3/51 = 12/2652 = 1/221.

### 5. Balls from a bag: with and without replacement

**Without replacement** (balls drawn together, or one by one and kept): count
with combinations. Bag: 6 white, 4 black, draw 3, P(exactly 2 white)?
1. Choose 2 white from 6: 6C2 = 15. Choose 1 black from 4: 4C1 = 4.
2. Favourable: 15 x 4 = 60.
3. All ways: 10C3 = 120.
4. P = 60/120 = **1/2**.

**With replacement** (put back after each draw): every draw sees the same bag,
so multiply the same fractions. Bag 5 red, 3 blue, two draws with
replacement, both red: 5/8 x 5/8 = **25/64**.

### 6. The complement: the "at least one" shortcut

P(at least one) = 1 - P(none). Use it whenever you see "at least one": the
"none" case is a single, easy case.

1. At least one head in 3 tosses: P(no head) = TTT = 1/8 -> 1 - 1/8 = **7/8**.
2. At least one six when a die is thrown 3 times: P(no six) = (5/6)^3 =
   125/216 -> 1 - 125/216 = **91/216**.

The slow method (exactly one + exactly two + exactly three) works but takes 3
times longer and has 3 times the chances of a slip.

### 7. OR: add, then remove the overlap

P(A or B) = P(A) + P(B) - P(A and B). The minus part removes the outcomes that
are in both, which you counted twice. If A and B cannot happen together
(mutually exclusive, like "sum 2" and "sum 12"), the overlap is 0 and you just
add.

Red or king: 26/52 + 4/52 - 2/52 = 28/52 = **7/13**.

### 8. AND: independent and dependent events

**Independent** means one result does not change the other's chances (two
different coins, two different people). Multiply.

Ravi passes an exam with probability 4/5, Anu with 3/4, independently.
1. Both pass: 4/5 x 3/4 = **3/5**.
2. Neither passes: 1/5 x 1/4 = **1/20**.
3. Exactly one passes: (4/5 x 1/4) + (1/5 x 3/4) = 4/20 + 3/20 = **7/20**.
4. Check: 12/20 + 1/20 + 7/20 = 1. The three cases cover everything.

**Dependent** means the first result changes the second (drawing without
replacement). Still multiply, but use the updated numbers for the second step,
as in the trace above (3/5 x 2/4).

### 9. Odds

Odds compare good to bad, not good to total.
- Odds in favour a : b -> P = a / (a + b). Odds 3 : 5 in favour -> **3/8**.
- Odds against a : b -> P(event) = b / (a + b).
- From a probability: P = 2/7 -> 2 good, 5 bad -> odds in favour **2 : 5**,
  odds against 5 : 2.

### 10. Two-stage questions (draw a tree)

Box 1: 2 red, 3 green. Box 2: 4 red, 1 green. A die is thrown: 1 or 2 -> Box 1,
otherwise Box 2. One ball is drawn. P(red)?
1. Route A: Box 1 (2/6 = 1/3) then red (2/5): 1/3 x 2/5 = 2/15.
2. Route B: Box 2 (4/6 = 2/3) then red (4/5): 2/3 x 4/5 = 8/15.
3. Different routes are OR: add. 2/15 + 8/15 = 10/15 = **2/3**.

Rule of the tree: multiply along a branch, add across branches.

### 11. Four OA-level problems, start to finish

**Problem A.** Three coins are tossed. P(at most one head)?
1. Total outcomes: 2^3 = 8.
2. "At most one" = zero heads OR exactly one head.
3. Zero heads: TTT = 1. Exactly one head: 3C1 = 3 (HTT, THT, TTH).
4. P = (1 + 3) / 8 = 4/8 = **1/2**.

**Problem B.** A number is picked at random from 1 to 50. P(it is a multiple
of 3 or of 5)?
1. Multiples of 3 up to 50: 50 / 3 = 16 (3, 6, ..., 48).
2. Multiples of 5: 50 / 5 = 10.
3. Counted twice: multiples of both, that is of 15: 15, 30, 45 = 3.
4. Favourable = 16 + 10 - 3 = 23. P = **23/50**.

**Problem C.** From 4 boys and 3 girls, 2 students are picked at random for a
quiz team. P(one boy and one girl)?
1. All teams: 7C2 = 21.
2. One boy AND one girl: 4C1 x 3C1 = 4 x 3 = 12.
3. P = 12/21 = **4/7**.

**Problem D.** A die is thrown twice. P(the second number is greater than the
first)?
1. All ordered pairs: 36.
2. Equal pairs (1,1) ... (6,6): 6. The other 30 split evenly: in half of them
   the second is bigger, in half the first is bigger (swap the two throws).
3. Second bigger: 30 / 2 = 15. P = 15/36 = **5/12**.
4. The symmetry trick in step 2 replaces listing 15 pairs by hand.

### 12. Traps examiners plant

- **Unordered dice.** Counting (2, 5) and (5, 2) as one outcome gives a total
  of 21 instead of 36. Always 36 for two dice.
- **Adding instead of complementing.** "At least one six in two dice" is not
  1/6 + 1/6 = 1/3; the right answer is 11/36 (the (6,6) case was counted twice).
- **Double counting in OR.** "King or heart" is 16 cards, not 17.
- **Replacement confusion.** Read "put back", "replaced", "together", "one
  after another without replacement" carefully: 25/64 vs 5/14 are both in the
  options.
- **Odds vs probability.** Odds 2 : 7 is 2/9, not 2/7.
- **Not reducing.** 6/20 is right but the option says 3/10. Always reduce.
- **Face card count.** 12 (J, Q, K), not 16, unless the question says honours.

### 13. The 60-second method

1. Name the experiment and count the total: 2^n coins, 36 for two dice, 52
   cards, nCr for a bag.
2. Spot the keywords: "at least one" (use 1 - none), "or" (add minus overlap),
   "and" (multiply), "without replacement" (update the bag).
3. Count the favourable cases with the fastest safe tool: a short list, the
   dice sum table, or nCr.
4. Divide and reduce to lowest terms.
5. Sanity check: the answer is between 0 and 1, and P(event) + P(not event) = 1.

## Do it
Open the practice set: **12 questions, about 16 minutes**. The questions are in
`/lab/questions.txt`. Save each answer as a fraction in lowest terms, for
example `answer 3 5/36`. Option questions take the letter: `answer 5 b`.
Press Check to see which ones pass.

## Check yourself
Take the quiz: 10 questions on coins, dice, cards, bags, the complement rule and
odds.

## Interview angle
In the OA, probability questions are short but the options are close, so
accuracy beats speed: count the total first and reduce every fraction. In
interviews it comes up as a puzzle asked aloud ("two children, at least one is
a boy..."), as a reliability question ("each of 3 servers is up 99% of the
time; what is the chance at least one is up?" = 1 - 0.01^3), or in data roles
as expected value. Interviewers listen for three habits: you name the sample
space, you use the complement for "at least", and you check that all the cases
add up to 1.
