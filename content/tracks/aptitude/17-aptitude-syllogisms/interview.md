### Q: "All managers are engineers. Some engineers are artists. So some managers are artists." Is that right? Explain aloud.
**Mode:** no-ai

Not necessarily. Draw managers as a circle inside engineers. The statement
"some engineers are artists" only puts at least one artist inside the
engineers circle; it does not say where. The artists could all be engineers
who are not managers. That one picture obeys both statements and has no
manager who is an artist, so the conclusion is not forced.

What I can say for sure is "some engineers are managers" (turning the first
statement around). And between "some managers are artists" and "no manager is
an artist", exactly one is true, so as a pair they are "either-or".

**Follow-ups:**
- What extra statement would make the conclusion follow? (For example "All engineers are artists", or "Some managers are artists" given directly.)
- How is this like testing code? (One counter-example kills a claim; passing one example proves nothing.)

### Q: An AI solved this. Find the mistake. Statements: Some trains are buses. No bus is a car. Conclusions: I. Some trains are not cars. II. No train is a car.
**Mode:** ai-pair

AI's answer:

```
1. Trains overlap buses. Buses and cars are apart.
2. So trains and cars are also apart.
3. I follows and II follows. Answer: both follow.
```

Step 2 is the mistake. Only the part of trains that overlaps buses is surely
away from cars. The rest of the trains circle is free and may overlap cars
without breaking "No bus is a car". So II (No train is a car) is not certain.
I follows because the trains that are buses are definitely not cars (Some + No
= Some A are not C). Correct answer: only I follows.

How I would check the AI: draw one picture where trains also touch cars
outside the buses circle. Both statements still hold, and II is false in that
picture, so II cannot be a definite conclusion.

**Follow-ups:**
- Would "Some trains being cars is a possibility" follow? (Yes, the drawing above shows it.)
- Why is "only I" not "either I or II"? (I already follows, and the pair is not Some/No about the same terms.)

### Q: When is the answer "either I or II follows"? Give the exact test.
**Mode:** no-ai

Three checks, all needed:
1. Neither conclusion follows on its own.
2. Both are about the same two terms.
3. They are true opposites: "Some A are B" with "No A is B", or "All A are B"
   with "Some A are not B" (same subject).

Then in every legal drawing exactly one of them is true, so "one of them" is
guaranteed. If one of the two already follows on its own, the answer is "only
that one", not either-or.

**Follow-ups:**
- Are "All A are B" and "No A is B" an either-or pair? (No: both are false when A is partly inside B.)
- Are "Some A are B" and "Some A are not B" a pair? (No: both can be true together.)

### Q: How do you handle "...is a possibility" conclusions differently from plain ones?
**Mode:** no-ai

A plain conclusion has to be true in every drawing that fits the statements.
A possibility needs only one such drawing. So I first look for a definite fact
that forbids it (for example "No A is B" kills "Some A being B is a
possibility"); if nothing forbids it, I draw one picture where it is true and
check every statement still holds. If yes, it follows.

**Follow-ups:**
- Statements: All A are B. Can "All B being A" be a possibility? (Yes, if nothing puts a B outside A: draw A and B as the same circle.)
- Statements: Only a few A are B. Can "All A being B" be a possibility? (No: some A are surely not B.)
