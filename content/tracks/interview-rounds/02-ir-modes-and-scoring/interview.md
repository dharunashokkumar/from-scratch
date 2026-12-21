### Q: This round allows the AI assistant. Walk me through how you will use it.
**Mode:** ai-pair

"First I read the task and run the tests myself, so I know what is failing
and why. I say my plan out loud. Then I give the assistant small, checkable
asks with context: the file, the line, the spec, the constraint, and what I
want back (a diff, values for some inputs). I read every diff and run the
tests before I keep anything. I look for the classic AI mistakes: a symptom
patch, a wrong boundary, a test whose expected value is miscalculated. If I
keep a line, I can explain it. At the end I will tell you what the assistant
got wrong." This hits all five AI-pair dimensions: breakdown, prompts,
verification, catching bugs, explaining.

**Follow-ups:**
- The assistant's patch passes all tests. Why might you still reject it?
- How would you show which parts of the solution are your own thinking?
- When would you stop using the assistant in a round?

### Q: The AI's fix changes a config value and all tests go green. What do you do?
**Mode:** ai-pair

I ask whether it fixed the cause or moved the symptom. I read the spec or
README for that value; if the old value was right, the patch is a symptom
fix that will break real cases (in the TiffinBox example, moving the minimum
order from 19900 to 19899 paise gave a coupon to orders below Rs 199). I
revert it, find the code that misbehaves at the boundary, fix that, and add
boundary tests at min-1, min and min+1. Green tests only prove what the tests
check.

**Follow-ups:**
- What test would have caught the AI's config change?
- How do you explain to the interviewer that you initially accepted it?

### Q: How do you think out loud without slowing down?
**Mode:** no-ai

One sentence before each action, one after each result: "Running the full
suite first." "One failure: expected 17910, got 19900." "My hypothesis: line
42 is a strict greater-than; I'll check with a print." It costs seconds and
creates the evidence the interviewer needs: no quote, no score above 1. I
don't narrate my typing; I narrate decisions and results. If I go quiet to
read code, I say "give me a minute to read this function".

**Follow-ups:**
- What do you do when you are stuck and have nothing to say?
- Is it okay to ask the interviewer a question in a No-AI round? Which kind?

### Q: You scored your own mock and got 3.4. The kit says borderline. Why?
**Mode:** no-ai

Because one dimension is at 1. The verdict rule needs overall >= 3.0 AND no
dimension at 1 for a pass; with a 1 and overall >= 2.5 it is borderline. A 1
means the behaviour was missing, wrong, or only appeared after the
interviewer gave it away. That one gap is what a real debrief would argue
about, so it is the first thing to drill, even though the average looks good.

**Follow-ups:**
- Which dimension was it, and what drill fixes it?
- Why is a dimension not tested marked n/a instead of 1?

### Q: What is the difference between an AI interviewer and an AI-pair round?
**Mode:** no-ai

An AI interviewer is the judge: software asks the questions, records and
scores you, and a human makes the final call (HackerRank's Chakra, generally
available October 2026, TechCrunch 2026-10-05). An AI-pair round is a human
or AI interviewer watching you use an AI assistant as a tool, and scoring
how you break the task down, prompt, verify, catch its bugs and explain. In
the first, you talk to the AI as to a person; in the second, you direct it as
a junior teammate whose work you must check.

**Follow-ups:**
- Some AI interviewers also give you an assistant in the canvas. How does that change your approach?
- Which companies ban AI in interviews, and what happens if you use it anyway?
