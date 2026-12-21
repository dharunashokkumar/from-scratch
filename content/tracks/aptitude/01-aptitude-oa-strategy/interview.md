### Q: How do you manage your time in a 90-question online assessment?
**Mode:** no-ai

I start with a budget, not with question 1. If it is 90 questions in 90
minutes I know I have about 60 seconds each, and I keep a few minutes at the
end. Then I use two passes:

1. A 10-second look at every question: do it now if it is short and I see the
   method, mark it if it is long, skip it if I have never seen the topic.
2. Pass 1: solve all the "do now" questions. This banks the easy marks.
3. Pass 2: come back to the marked ones, shortest first.
4. Last minute: guess where expected value is positive and check that every
   answer is saved.

I also check the clock at the halfway point. If I have done fewer than half
the questions at half time, I mark faster. The reason this works is that every
question is worth one mark, so a hard question only costs more, it does not pay
more.

**Follow-ups:**
- What if the sections have their own timers? (Do the budget per section; a closed section cannot be reopened, so never leave easy marks behind in it.)
- How did you practise this? (Timed mixed sets, a log of which topics went to "mark", and fixing those topics first.)

### Q: The test has +1 for right and -0.25 for wrong. Should you guess?
**Mode:** no-ai

Work out the expected value. With 4 options and no idea, P(right) = 1/4, so
EV = 1/4 - 3/4 x 0.25 = 1/16, about +0.06 marks. Tiny but positive. If I can
remove one option, EV = 1/3 - 2/3 x 0.25 = 1/6. If I can remove two, EV =
1/2 - 1/2 x 0.25 = 3/8. So I guess whenever I have removed at least one
option, and I only blind-guess when there is nothing better to do with the
time. If the penalty were 1/3, a blind guess would be exactly 0, so I would
guess only after elimination.

**Follow-ups:**
- When would you not guess even with a positive EV? (When a sectional cut-off is already safe and one more wrong answer could matter in a tie-break, or when penalties grow with the number of wrong answers.)
- What penalty makes guessing break even with 5 options? (1/(5-1) = 1/4.)

### Q: An AI tool gave this advice for a test with +1 / -1/3 marking and 4 options. Check it.
**Mode:** ai-pair

The AI wrote:

> "A blind guess has a 25% chance of +1 and a 75% chance of -1/3, so the
> expected value is 0.25 - 0.33 = -0.08. Never guess on this test. Even if you
> can eliminate one option, the penalty is still bigger than the reward, so
> leave every unsure question blank."

Two mistakes:
1. It subtracted the whole penalty instead of the penalty times the chance of
   being wrong. Correct: EV = 1/4 x 1 - 3/4 x 1/3 = 1/4 - 1/4 = 0. A blind
   guess breaks even; it is not negative.
2. Its conclusion about elimination is wrong. With one option removed:
   EV = 1/3 - 2/3 x 1/3 = 1/9, which is positive. With two removed:
   1/2 - 1/2 x 1/3 = 1/3. So guessing after elimination is clearly worth it.

How I would say it in the interview: "the AI compared the reward with the full
penalty without weighting by probability. Weighted properly, blind guessing is
neutral and elimination makes it positive, so my rule is: guess only after I
remove at least one option."

**Follow-ups:**
- How would you check an AI's probability claim quickly? (Write P(right) x reward - P(wrong) x penalty with fractions and compute it; try the extreme case of 2 options left.)
- What is the expected gain from 3 such guesses with 1, 0 and 2 options removed? (1/9 + 0 + 1/3 = 4/9.)

### Q: Tell me about a time you had to perform under time pressure.
**Mode:** no-ai

Use a short story with a method and a number. Example answer: "In my practice
OAs I kept running out of time in quant. I logged every test and saw I was
losing 4-5 minutes on one or two long data questions early in the section. I
switched to a two-pass method with a strict 90-second limit and a halfway
check. In three weeks my attempts went from about 18 to 25 out of 30 with
accuracy above 85%. The lesson I took: under pressure, first decide what NOT
to spend time on."

**Follow-ups:**
- How did you measure that it was working? (Attempts, accuracy and time per topic, tracked per mock.)
- What would you do differently in a real work deadline? (Same idea: list tasks, do the ones that unblock others, timebox the rest, say early what will slip.)
