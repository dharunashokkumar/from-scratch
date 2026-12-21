### Q: How do you manage your time in a 90-question, 90-minute online assessment?
**Mode:** no-ai

I start by reading the instructions screen: section timers, whether I can go
back, and the marking. I write each section's finish time on my rough sheet.
Inside a section I make two passes: in the first I answer everything I can
finish within about two minutes and mark the rest with a one-line note; in
the second I return to the marked ones, most promising first. In the last 30
seconds of a section I decide on blanks: with no negative marking I fill every
one; with negative marking I guess only where I have ruled out at least one
option. After the test I score myself and write an error log, so the next
attempt fixes the real cause (misreads, concept gaps or time).

**Follow-ups:**
- What if one section is much harder than you expected? (Keep the same pace rule; a hard section is hard for everyone, and the easy questions in it still count one mark each.)
- How do you avoid entering the wrong option after solving on paper? (Say the option letter aloud in your head when you click, and check the marked list at the end.)

### Q: An AI wrote a guessing strategy for a test with +1 / -0.25 marking. Find the mistake.
**Mode:** ai-pair

AI's strategy:

```
Guessing is worth it whenever the expected value is positive.
Blind guess, 4 options: 0.25 x 1 - 0.75 x 0.25 = +0.0625, positive.
Blind guess, 5 options: 0.2 x 1 - 0.8 x 0.25 = +0.04, positive.
So always guess blindly on every question you skip.
```

The 5-option line is an arithmetic slip: 0.8 x 0.25 = 0.2, so the expected
value is 0.2 - 0.2 = 0, not +0.04. A blind guess on a 5-option question
(syllogisms, data sufficiency) is exactly break-even, so it adds risk and no
expected gain. The 4-option result (+0.0625) is right but tiny. The better
rule: guess when you have ruled out at least one option (4 options with one
ruled out gives p = 1/3 and EV = +0.167; with two ruled out, +0.375), and
otherwise use the time on a question you can actually solve. I checked by
recomputing each line and by the break-even condition p > 0.2.

**Follow-ups:**
- At what accuracy does guessing break even under -1/3 marking with 4 options? (p - (1 - p)/3 > 0 gives p > 1/4, so a blind guess is exactly break-even.)
- Why might you still skip a positive-EV guess? (Time: 20 seconds spent eliminating may earn more on another question.)

### Q: Tell me about a time you were under time pressure and how you handled it.
**Mode:** no-ai

A good answer is a short story with numbers. For example: "In my first full
mock OA I attempted only 24 of 30 questions because I spent six minutes on one
time-and-work problem. I started a rule: two minutes, then mark and move, with
a one-line note for the second pass. I also kept an error log and found that
half my mistakes were misreads, so I began underlining words like 'not' and
'at least'. In the next mock I attempted all 30 and my accuracy went from 75%
to 90%." The interviewer is listening for a rule you set, how you measured
it, and the result.

**Follow-ups:**
- What would you do differently next time?
- How does this habit carry over to work? (Time-boxing a debugging session, then escalating with notes instead of staying stuck.)

### Q: You scored 15 out of 30 in a mock. Walk me through what you do next.
**Mode:** no-ai

First I split the score: correct, wrong and skipped per section, plus accuracy
and attempt rate, because "15" alone hides the cause. Say I had 18 right and
12 wrong: accuracy is 60%, so wrong answers cost me 3 marks and a lot of time.
Then I write an error-log row for every wrong, skipped and slow question,
tagging it concept gap, method slip, misread, time or guess. I count the tags,
fix the top two (rereading those lessons and redoing their practice sets), and
take another full mock a week later to compare the same numbers.

**Follow-ups:**
- What if the log shows mostly "time" errors? (Practise the skip rule and speed drills, not more theory.)
- Why compare accuracy and not only the score? (A rising score with falling accuracy means you are guessing more, which will hurt on a test with stricter marking.)
