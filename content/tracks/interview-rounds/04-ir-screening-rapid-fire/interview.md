### Q: Tell me about yourself.
**Mode:** no-ai

Sixty seconds, four parts. "I'm Ravi, a final-year B.Tech CSE student aiming
for SRE work. For a year I've run a Proxmox home server that hosts a public
logo API for Indian companies, about 3,000 requests a day. In March it went
down twice for hours, so I wrote a Python health check that restarts the
service and alerts my phone; downtime fell to under five minutes. I work
mostly in Linux, Docker and SQL, and write tools in Go and Python. I want to
do this on production systems with real on-call, which is why I applied."

What makes it work: one line of identity, one project with numbers, one
problem and the fix, and a link to the job. No class 10 marks, no list of
every course.

**Follow-ups:**
- Which part of that project was hardest, and why?
- What would you change if it had 100 times the traffic?
- How much of that code did you write yourself, and how much came from an AI or a tutorial?

### Q: Why this role, and why us?
**Mode:** no-ai

Name one true thing from the job post and one matching thing from your own
work. "The post says Associate SREs join on-call with a senior buddy and
automate manual work. I've been automating my own server's recovery for a
year, and I want to learn on-call properly, with someone experienced, at a
company that runs managed Postgres for startups, which I use myself."
Avoid "good company, good growth": it says you did not read the post.

**Follow-ups:**
- What do you know about what we run in production?
- Where do you see yourself in two years in this team?
- What is your notice period / when can you join? (for experienced hires; for campus, your joining date)

### Q: Rapid-fire set: which signal does kill -9 send, what does plain kill send, and can a process catch either?
**Mode:** no-ai

kill -9 sends SIGKILL (signal 9); it cannot be caught or ignored, the kernel
ends the process. Plain `kill <pid>` sends SIGTERM (15), which the process can
catch to clean up (close files, finish requests) before it exits. That is why
you try SIGTERM first and SIGKILL only if it does not stop. In a container,
exit code 137 means it was killed by SIGKILL (128 + 9).

**Follow-ups:**
- What happens to a process that ignores SIGTERM in a container when you run docker stop?
- What is a zombie process, and does kill -9 remove it?

### Q: What do you say when you do not know the answer?
**Mode:** no-ai

One calm line that admits it and names where you would check: "I'm not sure
about EXPLAIN ANALYZE; I know EXPLAIN shows the plan. I'd check the Postgres
docs for EXPLAIN before I guess." If you have a partial idea, give it with a
label: "I think it actually runs the query and shows real timings, but I'm
not sure." This costs one question on accuracy and keeps honesty at 4. The
thing never to do is bluff: a wrong answer defended with made-up detail
makes the interviewer doubt every other answer.

**Follow-ups:**
- Fine, take a guess: what would ANALYZE need to do to show real timings?
- How would you check it right now on a test database?

### Q: Your first round is an AI interviewer that gives you a coding task on a small repository with an AI assistant in the editor. How do you handle it?
**Mode:** ai-pair

Treat it as an AI-pair round with a recorder running. I read the task and the
repo myself first and say my plan out loud (or type it), so the plan is mine.
Then I use the assistant for small, checkable asks ("write a test for the
empty-input case", "what does this function return on error?"), never "solve
the task". I run what it gives me, read the diff, and fix or reject anything
wrong, saying why. When the interviewer asks "why this approach?", I explain
every line I accepted, including what the assistant got wrong. That is what
these screens are built to measure: problem breakdown, prompt quality,
verifying output, catching AI bugs and explaining choices. Humans make the
final decision (as reported for HackerRank's Chakra, TechCrunch 2026-10-05),
so the recording of how I worked matters as much as the result.

**Follow-ups:**
- The assistant's fix passes the tests but you do not understand one line. What do you do?
- How would you show that a part of your answer is your own work and not the assistant's?
