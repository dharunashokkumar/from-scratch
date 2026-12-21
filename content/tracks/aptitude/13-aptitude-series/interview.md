### Q: What comes next: 1, 11, 21, 1211, ? Think aloud.
**Mode:** no-ai

Say each test you try, and why you drop it:

1. Differences: 10, 10, 1190. Not a pattern.
2. Ratios: 11, about 1.9, about 57.7. Not a pattern.
3. The digits are only 1 and 2, which is unusual for arithmetic. Try reading
   the previous term aloud:
   - "1" is "one 1" -> 11.
   - "11" is "two 1s" -> 21.
   - "21" is "one 2, one 1" -> 1211.
   - "1211" is "one 1, one 2, two 1s" -> **111221**.
4. Check: the rule produced every given term, so it is trustworthy.

This is the look-and-say series. The point is not knowing it; it is showing
that when arithmetic tests fail, you change the kind of rule you look for and
still check it on every term.

**Follow-ups:**
- What comes after 111221? (Three 1s, two 2s, one 1 -> 312211.)
- How would you write a function that produces the next term? (Walk the string, count runs of the same digit, append count then digit.)

### Q: An AI answered "3, 12, 5, 10, 7, 8, 9, ?" with 11. Is that right?
**Mode:** ai-pair

The AI wrote:

```
The series alternates.
Odd places: 3, 5, 7, 9 -> +2 each
Even places: 12, 10, 8 -> -2 each
Next number: 9 + 2 = 11
```

The split into two series is right, and both rules are right. The mistake is
the last line: the AI continued the wrong series. Count the places: 3 (1st),
12 (2nd), 5 (3rd), 10 (4th), 7 (5th), 8 (6th), 9 (7th). The missing term is
the **8th**, an even place, so it continues 12, 10, 8: 8 - 2 = **6**.

The habit that catches this: before answering an alternating series, write the
place number of the missing term.

**Follow-ups:**
- What would the 9th term be? (Odd place: 9 + 2 = 11, which is the AI's answer one step too early.)
- How would you prompt an AI to avoid this? (Ask it to number the positions and state which sub-series the missing term belongs to.)

### Q: Find the next number: 2, 12, 36, 80, 150, ? Explain each step.
**Mode:** no-ai

1. Differences: 10, 24, 44, 70. Not constant.
2. Second differences: 14, 20, 26. Third differences: 6, 6. Steady, so a cubic
   rule; next second difference 32, next difference 70 + 32 = 102, next term
   150 + 102 = 252.
3. Second view to confirm: compare with cubes 1, 8, 27, 64, 125. The terms are
   1 + 1, 8 + 4, 27 + 9, 64 + 16, 125 + 25: n^3 + n^2. Next: 216 + 36 = **252**.
4. Both methods give 252, so I am confident.

**Follow-ups:**
- Why do third differences become constant for a cube-based series? (Each round of differences lowers the power by one, like a derivative.)
- Is there a faster way in an OA? (Notice 150 = 125 + 25 and test n^3 + n^2 directly.)

### Q: In a 90-question OA you hit a series you cannot crack in a minute. What do you do?
**Mode:** no-ai

1. Give each series one pass of the fixed tests (differences, second
   differences, ratios, multiply-add, squares and cubes, primes, alternating).
   That takes about 45-60 seconds.
2. If nothing fits, use the options: plug each option in and see which one makes
   a clean pattern. This often finds the rule backwards.
3. Still stuck: mark it, pick the most likely option if there is no negative
   marking (leave it blank if there is), and move on. One hard series is worth
   the same marks as an easy percentage question.
4. Come back at the end with fresh eyes if time is left.

The interviewer is checking that you manage time by marks per minute and do not
sink five minutes into one question.

**Follow-ups:**
- How does negative marking change your plan? (Guess only when you can rule out at least two options.)
- How do you practise to get faster? (Timed sets of 10, and a written list of the patterns you missed.)
