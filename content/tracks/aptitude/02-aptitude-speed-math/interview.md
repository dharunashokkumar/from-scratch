### Q: Without a calculator, roughly how many requests a day is 350 requests per second? Talk me through it.
**Mode:** no-ai

1. Seconds in a day: 60 x 60 x 24 = 86,400. I round it to about 90,000 (or
   use 100,000 for a very rough first answer).
2. 350 x 90,000 = 35 x 9 x 100,000 = 315 x 100,000 = 31.5 million.
3. I rounded 86,400 up by about 4%, so the true value is a bit lower: about
   30 million. Exact: 350 x 86,400 = 30,240,000.
4. Sanity check: 100 per second is about 8.6 million a day, and 350 is 3.5
   times that, about 30 million. Two methods agree.

What the interviewer wants to hear: which numbers I rounded, in which
direction, and how big the error might be.

**Follow-ups:**
- If each request writes 2 KB, how much data is that a day? (About 30 million x 2 KB = 60 GB.)
- What if the traffic peaks at 5 times the average? (Plan capacity for about 1,750 requests per second.)

### Q: An AI assistant multiplied 104 x 97 for you and wrote this. Check it.
**Mode:** ai-pair

The AI wrote:

> "Base 100. Deviations are +4 and -3. Cross-add: 104 - 3 = 101, so 10100.
> Multiply the deviations: 4 x 3 = 12. Add: 10100 + 12 = 10112."

The method is right but it dropped a sign. The deviations are +4 and -3, so
their product is (+4)(-3) = -12, and the result is 10100 - 12 = 10088.

How I catch it in 5 seconds without redoing the work: digit sums. 104 -> 5,
97 -> 7, 5 x 7 = 35 -> 8. The AI's 10112 -> 5, which does not match 8, so it
is wrong. 10088 -> 17 -> 8 matches. A second quick check: the last digit of
104 x 97 must be the last digit of 4 x 7 = 28, which is 8. 10112 ends in 2.

**Follow-ups:**
- When can the digit-sum check fail to catch a wrong answer? (A swap of two digits, or an error that is a multiple of 9.)
- How would you multiply 1004 x 997? (Base 1000: 1001 x 1000 - 12 = 1000988.)

### Q: How did you get faster at arithmetic for aptitude tests?
**Mode:** no-ai

A good answer is concrete: "I learned tables to 20, squares to 30, cubes to 15
and the fraction-percent table by heart, about ten minutes a day for two
weeks. Then I practised five shortcuts (x25 as /4, x99, x11, squares ending in
5, near-base) on timed sets of 20 sums and tracked my time. I went from about
4 minutes to under 2 minutes a set. I also made it a habit to check every
answer with a digit sum or the last digit before clicking."

**Follow-ups:**
- Why does the digit-sum check work? (A number and its digit sum leave the same remainder when divided by 9, because 10 leaves remainder 1; remainders multiply.)
- Which shortcut do you use most? (The fraction table: almost every percentage question becomes a simple fraction.)

### Q: Evaluate 48 / 6 x 2 + 3^2 - [12 - (8 - 2)] aloud.
**Mode:** no-ai

Brackets from the inside: 8 - 2 = 6, then 12 - 6 = 6. Power: 3^2 = 9. Then
divide and multiply left to right: 48 / 6 = 8, 8 x 2 = 16. Then add and
subtract left to right: 16 + 9 = 25, 25 - 6 = 19. The answer is 19. The trap is
doing 6 x 2 first (because "D comes before M" is misread as a priority), which
gives 48 / 12 = 4 and a final answer of 7.

**Follow-ups:**
- How does a programming language handle 48 / 6 * 2? (Same rule: equal precedence, left to right, so 16. In integer division languages, watch for truncation.)
- What does "of" mean in BODMAS? (Multiply, done before ordinary division.)
