### Q: Here is a 120-line PR. You have 30 minutes. Walk me through how you review it.
**Mode:** no-ai

First the description: what it claims to do, who runs it, how often, as which
user, on how much data. Then I trace every function with one real input, and
then the edges: empty, one item, a very large input, a value with a quote in
it, a slow or dead network. I look first where generated code usually fails:
loop boundaries, SQL or shell commands built from strings, calls that leave
the process without a timeout or a retry limit, and missing error branches.
For each finding I ask "can this hurt a user, the data or the system?": yes
means blocking. Then I write comments as line, what, why (the failing input
or the attack), fix, and a test to add, put nits last and marked optional,
and give a verdict with the reason: request changes if there is one blocker.

**Follow-ups:**
- You only have 10 minutes left and have found nothing. What do you do?
- How do you decide whether a performance issue is blocking?
- What do you write when you are not sure something is a bug?

### Q: This function builds its query with an f-string. Why is that a blocker, and what do you write in the comment?
**Mode:** no-ai

Because the values become part of the SQL text, so the database cannot tell
data from commands. With restaurant_id = `R7' OR '1'='1` the WHERE clause is
always true and the report returns every restaurant's refunds; a real name
like `Annapoorna's` crashes it. The comment: "line 26 (security): the values
are pasted into the SQL. Attack: `R7' OR '1'='1` returns all restaurants'
refunds. Fix: `conn.execute("... WHERE restaurant_id = ? AND day = ?",
(restaurant_id, day))` so sqlite3 sends the values separately. Test: an
injection string returns no rows." Escaping quotes by hand is not the fix:
placeholders are.

**Follow-ups:**
- Can you use a placeholder for a table name? What do you do then?
- What is the same bug in a shell command, and its fix?
- Where else in a web service does this pattern show up?

### Q: The author replies "the AI wrote it and my manual test passed". How do you respond?
**Mode:** no-ai

About the code, not about who wrote it: once it is in our repo it is our
code. I explain why the manual run could not show the bug (it had more than
one refund, so skipping the first one looked plausible), and I give the
failing input. Then I ask for the test, not an argument: "could you add this
test with one refund? It fails on the current code." If it helps, I offer to
pair on it. I keep the blocker; I do not soften it to a nit to be nice.

**Follow-ups:**
- What if the author is senior to you?
- When would you approve with comments instead of requesting changes?

### Q: You may use an AI assistant in this review. Show me how you use it, and how you check it.
**Mode:** ai-pair

I read the PR alone for the first five minutes and write my own suspicions,
so I have a plan before I prompt. Then I ask small, checkable questions tied
to lines: "which branch runs when today equals expires_on?", "can order_id
come from the request?", "write a pytest that calls refunds_for with an
injection string". I run every test it writes and read every diff it
suggests. When it reports a bug, I ask for the input that triggers it; if it
cannot give one, I drop the claim. The comments are in my words, and I can
explain every line I suggest. I would never paste the whole PR with "any
bugs?" and post the list.

**Follow-ups:**
- The assistant flags a race condition you cannot see. What do you do?
- It suggests a fix that passes the tests but changes behaviour elsewhere. How would you notice?
- Which dimension of the AI-pair rubric is hardest for you, and why?

### Q: A network call in this PR has no timeout. How do you explain the impact so it is clearly a blocker?
**Mode:** no-ai

With a number and a picture of the night it breaks. Here: the nightly job
calls the rates service once per restaurant, 4,000 times in a row, at 01:00,
and the rates service restarts between 01:00 and 01:20. Without a timeout one
call can hang forever, and `while True` retries forever, so the job never
finishes and the next night's run starts on top of it. The fix is a timeout
of a few seconds on every call, at most three attempts with backoff, then a
clear error for that restaurant, so one bad dependency fails one report, not
the whole job.

**Follow-ups:**
- What timeout value would you pick, and how?
- Should the job stop on the first failed restaurant or carry on?
