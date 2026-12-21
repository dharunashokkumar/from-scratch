### Q: How many zeros does 100! end with? Explain why, not just the number.
**Mode:** no-ai

A zero at the end comes from a factor of 10, and 10 = 2 x 5. In 1 x 2 x ... x
100 there are far more 2s (every even number) than 5s, so the number of zeros
equals the number of 5s in the product.

1. Every multiple of 5 gives one 5: 100 / 5 = 20.
2. Every multiple of 25 gives a second 5: 100 / 25 = 4.
3. Multiples of 125 would give a third, but 100 / 125 = 0, so stop.
4. Total: 20 + 4 = 24 zeros.

The common wrong answer is 20, which forgets that 25, 50, 75 and 100 each
carry two 5s.

**Follow-ups:**
- Write it as code. (`count = 0; while n: n //= 5; count += n` - O(log n).)
- How many zeros does 1000! end with? (200 + 40 + 8 + 1 = 249.)

### Q: What is the last digit of 7^2026? Say it aloud.
**Mode:** no-ai

Only the last digit matters, and the last digits of powers of 7 go 7, 9, 3, 1
and then repeat, so the cycle length is 4. 2026 divided by 4 is 506 with
leftover 2, so I take the second place in the cycle: 9. Quick check with a
small case: 7^2 = 49 ends in 9, and 7^6 = 117649 also ends in 9, which fits
"leftover 2 gives 9".

**Follow-ups:**
- What if the leftover were 0? (The last place of the cycle: 1.)
- What is the last digit of 7^2026 + 3^2026? (9 + 9 = 18, so 8.)

### Q: An AI wrote this solution for "remainder when 3^50 is divided by 7". Find the problem.
**Mode:** ai-pair

The AI wrote:

> "Powers of 3 repeat when divided by 7. 50 divided by 7 leaves 1, so 3^50
> behaves like 3^1. The remainder is 3."

The mistake: it divided the power by the divisor (7) instead of by the length
of the cycle of remainders. The remainders of 3^1 to 3^6 by 7 are 3, 2, 6, 4,
5, 1, so the cycle length is 6, not 7. 50 = 6 x 8 + 2, so 3^50 behaves like
3^2 = 9, and 9 leaves remainder 2. The answer is 2.

How I would verify in the interview: 3^6 leaves 1, so 3^48 = (3^6)^8 leaves
1, and 3^50 = 3^48 x 9 leaves 9 mod 7 = 2. Or one line of code:
`pow(3, 50, 7)` returns 2.

**Follow-ups:**
- Is the cycle length always the divisor minus 1? (No. For a prime divisor p, it divides p - 1: 2 mod 7 has a cycle of 3.)
- How does `pow(a, b, m)` work fast? (Square-and-multiply: O(log b) steps, keeping every value mod m.)

### Q: Three friends jog round a track: Ravi takes 6 minutes a lap, Anu 8 and Kumar 12. They start together. When do all three meet at the start again, and how many laps has each done?
**Mode:** no-ai

"Meet again at the start" means a time that is a multiple of all three lap
times, the smallest such: LCM(6, 8, 12). 6 = 2 x 3, 8 = 2^3, 12 = 2^2 x 3, so
LCM = 2^3 x 3 = 24 minutes. Laps: Ravi 24/6 = 4, Anu 24/8 = 3, Kumar 24/12 = 2.
Check: each count is a whole number, so all three are at the start.

**Follow-ups:**
- When do Ravi and Anu meet at the start for the first time? (LCM(6, 8) = 24 too.)
- What changes if they run in opposite directions and you want ANY meeting point? (That becomes a relative-speed problem, covered in the time, speed and distance lesson.)
