### Q: 20 people meet at a hackathon and each pair shakes hands once. How many handshakes? Walk me through it.
**Mode:** no-ai

A handshake is a pair of people, and Ravi shaking Anu's hand is the same
handshake as Anu shaking Ravi's, so order does not matter: it is 20C2.

1. Ordered way first: the first person in a pair can be any of 20, the second
   any of the other 19: 20 x 19 = 380.
2. Every handshake was counted twice (Ravi-Anu and Anu-Ravi), so divide by 2:
   380 / 2 = 190.
3. Check with a small case: 3 people (Ravi, Anu, Kumar) give 3C2 = 3 handshakes:
   Ravi-Anu, Ravi-Kumar, Anu-Kumar. Correct.

In general n people give n(n-1)/2 handshakes.

**Follow-ups:**
- Where have you seen n(n-1)/2 in code? (A nested loop `for i in range(n): for j in range(i+1, n)` compares every pair once, so it does n(n-1)/2 comparisons: O(n^2).)
- If each person instead sends a message to every other person, how many messages? (Order matters now: 20 x 19 = 380.)

### Q: An AI was asked "In how many ways can the letters of ATTEND be arranged so that the two Ts are always together?" Check its answer.
**Mode:** ai-pair

The AI wrote:

```
Tie the two Ts into one bundle [TT].
Units: [TT], A, E, N, D = 5 units -> 5! = 120
Inside the bundle the 2 letters can be arranged in 2! = 2 ways
Total = 120 x 2 = 240
```

The bundle step and the 5! are right. The mistake is the inside arrangement:
the two letters in the bundle are both T. Swapping T and T makes no new word,
so there is only 1 arrangement inside, not 2! = 2. The AI applied the bundle
rule for different items to identical items.

Correct answer: 5! x 1 = **120**.

Check another way: all arrangements of ATTEND = 6! / 2! = 360. Arrangements
with the Ts together = 120, so with the Ts apart = 240. The AI's 240 is
actually the "Ts apart" count, which is a nice sign that something was doubled.

**Follow-ups:**
- What would the answer be if the word were ATBEND (B instead of the second T) and A and B must be together? (5! x 2! = 240: now the inside order matters.)
- How would you ask the AI to show its work so this mistake becomes visible? (Ask it to list the arrangements inside the bundle; it would have to write TT and TT, the same word twice.)

### Q: How many subsets does a set of n items have? Explain why without a formula sheet.
**Mode:** no-ai

Build a subset item by item. For each item there are exactly 2 choices: put it
in or leave it out. The choices are independent, so by the AND rule the total
is 2 x 2 x ... x 2 (n times) = 2^n.

That count includes the empty subset (everything left out). If the question
says "at least one item", subtract it: 2^n - 1. Example: 6 different fruits,
choose at least one to put in a bowl: 2^6 - 1 = 63.

It also matches the nCr view: 6C0 + 6C1 + ... + 6C6 = 1 + 6 + 15 + 20 + 15 + 6 + 1 = 64 = 2^6.

**Follow-ups:**
- Why does a brute-force "try every subset" algorithm stop being practical around n = 40? (2^40 is about 10^12 subsets.)
- How many subsets of size exactly 2? (nC2.)

### Q: Estimate how many 8-character passwords exist if each character is a lowercase letter, an uppercase letter or a digit.
**Mode:** no-ai

1. Characters available: 26 + 26 + 10 = 62.
2. Order matters (abc1 and 1abc are different passwords) and characters may
   repeat, so every one of the 8 positions has 62 choices: 62^8.
3. Estimate: 62^2 is about 3844, roughly 4 x 10^3. 62^8 = (62^2)^4, about
   (4 x 10^3)^4 = 256 x 10^12, roughly 2.5 x 10^14. The exact value is
   218,340,105,584,896, about 2.2 x 10^14, so the estimate is in the right
   range.

This is not nPr (repeats are allowed) and not nCr (order matters). Saying that
out loud is what the interviewer is checking.

**Follow-ups:**
- How does adding one more character change the count? (Multiplies it by 62.)
- If the policy forces at least one digit, how would you count it? (All 62^8 minus those with no digit, 52^8.)
