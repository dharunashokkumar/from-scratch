### Q: Tell me about a time something you were responsible for failed.
**Mode:** no-ai

Pick a real failure that you owned, and tell it in STAR in under three
minutes. "In February our college tech fest opened registration at 10 a.m.
on one 1 GB VM with Postgres; about 1,200 students tried in ten minutes. I
owned the backend. At 10:02 pages failed; the log said 'too many
connections', because the app opened one connection per request and
Postgres allows 100. I put up a static 'reopens at 10:45' page so people
stopped refreshing, set a pool of 20 behind PgBouncer, load-tested with 500
simulated users on a copy, and reopened at 10:42. We were down 40 minutes;
1,180 registered by noon, and the next fest took 3,100 with no downtime.
Since then nothing I launch goes out without a load test at twice the
expected users." Then stop.

**Follow-ups:**
- Why not just make the VM bigger?
- Whose fault was it?
- What did the students see during those 40 minutes?

### Q: Tell me about a time you disagreed with a teammate.
**Mode:** no-ai

Choose a disagreement about work, not about a person, where you listened
and the outcome can be measured. Show the other side fairly: say what they
wanted and why it was reasonable. Then what you proposed, how you decided
(a trial, a measurement, asking the user), and the result. End with what
you do differently now ("I ask what the other person needs before I argue
for a tool"). Avoid stories where you were simply right and they were
simply wrong: the interviewer is checking how you will treat them.

**Follow-ups:**
- What if they had still said no?
- What did you give up in the compromise?
- Would you make the same call today?

### Q: Tell me about an outage or incident you handled, and the postmortem.
**Mode:** no-ai

For SRE roles this is the most important story. Order it the way incidents
run: how you found out, how you scoped the impact (who, how many, since
when), how you mitigated first (rollback, static page, restart), then how
you found the cause, and how you told people. Then the postmortem: causes
as systems and decisions, not people ("no disk alert, no log rotation"), the
action items with an owner, and one metric that shows it worked ("downtime
per incident fell from about 3 hours to under 5 minutes"). If your only
incidents are from a homelab or a college project, use them; size matters
less than the way you handled it.

**Follow-ups:**
- How did you know it was fixed?
- What alert would have caught it earlier?
- What did you do to make sure it does not happen again?

### Q: What is your biggest weakness?
**Mode:** no-ai

Give a real, small weakness, the evidence you noticed it, and what you
already do about it. "I used to build the pleasant part of a project first
and the risky part last. Before a club contest I left the sandbox to the
end and found a file-access hole the night before, so we moved the contest
by a week. Now I list the riskiest part on day one and build it first; on my
last two projects that's what I did." Avoid fake weaknesses ("I work too
hard"): they score low on specificity and cost trust.

**Follow-ups:**
- How would your teammates describe that weakness?
- What would happen if it came back during a deadline here?

### Q: How would you use an AI assistant while preparing your behavioural stories?
**Mode:** ai-pair

Only as an interviewer and a checker, never as an author. I would paste
one STAR draft and ask it to fire follow-ups one at a time: "what exactly
did you type?", "how did you measure that?", "what did the other person
say?". I answer out loud before reading the next one. I can also ask it to
mark sentences in Action that say "we" instead of "I", or results with no
number. I would not let it add or polish events: the round is always No-AI,
and an invented detail collapses the moment the interviewer asks a second
follow-up. On this site that practice is `/mock-interview behavioral no-ai`,
where Claude asks and scores but writes none of my stories.

**Follow-ups:**
- The assistant says your story would sound better with a bigger number. What do you do?
- How do you keep your story bank up to date?
