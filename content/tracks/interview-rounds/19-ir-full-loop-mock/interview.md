### Q: You have five rounds today. How do you manage your energy across the day?
**Mode:** no-ai

"I treat the breaks as part of the loop. After each round I take a few
minutes to drink water and walk, and I do not replay the last round in my
head: it is scored, it is done. I eat a light lunch. I start each round with
the same opening: restate the problem, ask the clarifying questions, say my
plan. That routine carries me when I am tired. If I notice I am slowing down,
I say so and slow down deliberately rather than skip checks." In mock loops,
the scores in rounds 4-6 show whether this works.

**Follow-ups:**
- The round before this went badly. How do you start this one?
- What do you do if you blank completely in the middle of a round?

### Q: Which of your interview rounds is the weakest, and what are you doing about it?
**Mode:** no-ai

Name the round, the evidence and the drill. "In my last full mock loop my
incident round was the lowest card, 2.7: I read the deploy diff for nine
minutes while a rollback existed, which caps mitigation at 2. For two weeks I
drilled the fixed order (confirm, scope, mitigate, investigate, communicate)
and I say 'is there a rollback?' out loud at minute two. My rerun scored 3.3
with mitigation at 3." Concrete, measured and honest; it also shows you know
how incidents should be run.

**Follow-ups:**
- Why is rolling back first right even if you are sure you know the bug?
- What would you put in the postmortem for that mock incident?

### Q: How do you think a hiring committee combines six interviewers' feedback?
**Mode:** no-ai

Each interviewer writes a card on their own, with scores and evidence, before
seeing the others, so nobody anchors on the first opinion. Then they read
each other's cards and argue from quotes, not impressions. A typical shape is
three questions: did any round show a serious gap, is the candidate at the bar
on average, and are they strong in what this team needs most. Different
companies weigh these differently; the point for a candidate is that one weak
round can be survived but a weak must-have round usually cannot.

**Follow-ups:**
- Why should interviewers write their card before the debrief?
- What makes a debrief argument strong?

### Q: The loop has one AI-allowed round. How do you plan your preparation for the day?
**Mode:** ai-pair

I prepare that round twice: once No-AI so I know I can do it alone, once
AI-pair to practise the five things it adds (breakdown, prompts, verifying,
catching AI bugs, explaining). In the loop itself I keep the same structure
as in No-AI rounds: I read the task, run the tests and say my plan before I
prompt anything, so the plan is clearly mine. The other rounds stay No-AI, so
in my mock loop I put exactly one AI-pair round in the same place as the real
loop, never more.

**Follow-ups:**
- What would make you stop using the assistant halfway through the round?
- The assistant writes a faster solution than yours. Do you keep it? How do you explain it?

### Q: You failed an onsite last month. What did you learn from it?
**Mode:** no-ai

A short STAR answer with a measured change. "Situation: an SRE onsite, five
rounds. Task: I wanted to know which round cost me the offer. Action: I asked
the recruiter for feedback, got 'troubleshooting was below the bar', then ran
my own mock loop with the same rounds and scored it with evidence. My
break-fix card was 2.5: I restarted a service before reading any log. I
drilled scope-first for three weeks. Result: my break-fix reruns now score
3.2, and I start every one with a user-side check and 'since when?'."

**Follow-ups:**
- How do you know your self-scoring is honest?
- What would you do if the recruiter gave no feedback?
