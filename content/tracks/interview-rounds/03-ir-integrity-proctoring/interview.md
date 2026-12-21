### Q: Before we start: is it okay if I use paper for rough work?
**Mode:** no-ai

This is the candidate's question, and it is the right one to ask at the
start of every No-AI round where the invite did not say. A model way to ask:
"Before we start, may I use a blank sheet of paper for rough work? I'll hold
it up to the camera when I use it, and say when I'm looking down." If the
answer is no, use the shared editor as your scratch space, typing comments
instead of drawing. Either way, the interviewer now knows exactly what your
eyes will do, so a glance down is not a flag.

**Follow-ups:**
- The interviewer says yes. What do you say the first time you look down at the paper?
- The interviewer says no. How do you work out an example without paper?

### Q: You don't remember a library function's exact syntax in a No-AI round. What do you do?
**Mode:** no-ai

I say what I am trying to do and ask whether checking the docs is allowed:
"I want a min-heap with a custom comparator, and I don't remember the exact
template syntax. Can I check cppreference, or should I write it as
pseudo-code?" If docs are not allowed, I write a clear pseudo line, for
example `priority_queue<Order, vector<Order>, ByTime>` with a comment saying
what ByTime must return, and carry on with the logic. Interviewers care far
more about the algorithm than about remembering a template, and a silent tab
switch would be a flag in a proctored editor.

**Follow-ups:**
- They say docs are fine. What exactly do you look up, and how do you show them?
- How would you make the comparator a min-heap instead of a max-heap?

### Q: In an AI-pair round, how do you show which parts of your code the AI wrote?
**Mode:** ai-pair

I narrate as I go and leave a trail. When I ask the assistant for something,
I say what I asked and why ("I'm asking it for the CSV parsing because the
format is boring; I'll write the aggregation myself"). When it answers, I
read the diff out loud, run the tests, and say what I changed ("it ignored
empty lines, I added a check"). If there is a README or a final summary, I
list which functions the AI drafted and what I changed. This is not just
honesty: "explaining choices" and "verifying output" are scored dimensions
in AI-pair rounds, and you cannot score 4 on them if the AI's work and yours
are mixed up.

**Follow-ups:**
- The interviewer points at one line the AI wrote that you do not understand. What do you say?
- Would you use the AI to write the tests too? Why or why not?

### Q: Why have so many companies brought back in-person or proctored rounds?
**Mode:** no-ai

Because unassisted skill became hard to see remotely once AI tools could
answer most standard questions. Gartner reported 6% of candidates admitting
interview fraud in 2Q 2025, and about a third of FAANG interviewers had
caught a cheater (interviewing.io, 2025). So Google, Cisco and McKinsey added
in-person rounds (Axios, 2025-08-12), TCS NQT is in-centre only, IIT test
venues use biometric entry and restricted Wi-Fi (Mint, 2025-11-27), and
Infosys paused tests for 20,000+ applicants over impersonation (People
Matters, 2026-06-09). At the same time other companies allow AI in some
rounds and score how you use it, so a candidate has to be good in both
modes and know which one they are in.

**Follow-ups:**
- What do you think proctoring software can and cannot catch?
- How would you prepare differently for an in-person round than a remote one?

### Q: What would you do if a friend offered to take your online test for you?
**Mode:** no-ai

Say no, plainly. That is impersonation: someone else logged in as you. It is
the most serious integrity case there is; it is why Infosys postponed tests
for more than 20,000 applicants in 2026. Beyond the test itself, it breaks
everything that comes after: the interviews would be about skills I did not
show, an offer can be withdrawn if it comes out later, and the company can
refuse future applications. I would also tell the placement cell, because
the same person is probably making the offer to others.

**Follow-ups:**
- What if the "friend" only wanted to sit beside you and help with aptitude questions?
- How is that different from studying together before the test?
