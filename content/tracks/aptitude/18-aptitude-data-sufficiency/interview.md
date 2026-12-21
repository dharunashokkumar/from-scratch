### Q: Walk me through how you solve a data sufficiency question without solving it fully.
**Mode:** no-ai

I first read the question and decide whether it asks for a value or a yes/no,
and I note any hidden facts such as "positive integer" or "all different".
Then I test statement I alone: does it leave exactly one value, or one fixed
yes/no? That cuts the options to (a)/(c) or to (b)/(d)/(e). Next I test
statement II alone, starting from the question again and forgetting I. Only if
I still have two letters do I combine them. At no point do I finish the
arithmetic: once I can see that one value is forced, I stop. If I suspect
"not sufficient", I try to find two cases that both fit but give different
answers, because one counter-example settles it.

**Follow-ups:**
- Why must II be tested without I? (Otherwise II "borrows" I's information and you tick (b) or (c) when the truth is (d).)
- Is a sure "no" sufficient for a yes/no question? (Yes: the question has one fixed answer.)

### Q: An AI solved this. Find the mistake. "x is a real number. What is x? I: x squared - 5x + 6 = 0. II: x > 2.5."
**Mode:** ai-pair

AI's answer:

```
I: x squared - 5x + 6 = 0 gives x = 2 or x = 3. Two values, not sufficient.
II: x > 2.5 allows many values, not sufficient.
Together: x = 3 only. Answer (d).
I is a quadratic, so it is never sufficient on its own.
```

The answer (d) is right for this question, but the last line is a wrong rule.
A quadratic can be sufficient alone: x squared - 6x + 9 = 0 is (x - 3) squared
= 0, which gives the single value x = 3. The real test is always "how many
values survive", not "what kind of equation is it". Factor (or check the
discriminant) before deciding. Here (x - 2)(x - 3) = 0 gives two roots, II
removes 2, so (d) stands.

**Follow-ups:**
- When is a quadratic alone sufficient for a yes/no question? (When both roots give the same answer, e.g. "Is x positive?" with roots 2 and 3.)
- What if II were "x is even"? (Then II together with I gives x = 2, still (d).)

### Q: Your manager asks: "Do we have enough information to know why last night's deploy failed?" How is that like data sufficiency?
**Mode:** no-ai

It is the same question: not "what is the cause" but "is the cause pinned
down". I would list the possible causes (the candidate list), then check each
piece of evidence alone: the deploy log may rule out a build failure but leave
a config error and a database timeout both possible. The metrics may rule out
the timeout. If the two together leave one cause, we have enough; if two
causes still fit, I would say exactly which extra piece of information (for
example the config diff) would separate them, instead of guessing.

**Follow-ups:**
- What is the "counter-example" habit in debugging? (Finding one case where your theory and the evidence disagree.)
- How do you avoid using knowledge you assumed rather than evidence you have? (Write the evidence down and test each cause against it, like testing each statement alone.)

### Q: Ages of Priya and Meena are 3 : 4. "In 5 years the ratio will be 4 : 5." Is that alone enough to find Meena's age? Explain aloud.
**Mode:** no-ai

Yes. Call the ages 3k and 4k. In five years they are 3k + 5 and 4k + 5, and
(3k + 5) / (4k + 5) = 4 / 5. Cross-multiplying gives 15k + 25 = 16k + 20, so
k = 5. One value of k means one age for Meena (20), so it is sufficient. The
key point is that the second ratio is a different equation in the same single
unknown k, so it fixes k. A ratio repeated with no time shift would not.

**Follow-ups:**
- What if the statement said "the ratio is still 3 : 4 in 5 years"? (Then (3k + 5)/(4k + 5) = 3/4 gives 12k + 20 = 12k + 15, which is impossible: the ratio of two different ages always changes when both grow by the same amount. Real papers avoid such contradictions.)
- Why does a ratio alone never fix a value? (Any multiple k fits.)
