### Q: You get a repo with a red CI and 40 minutes. Walk me through your first five minutes.
**Mode:** no-ai

I run the whole suite before I open any file and note the baseline: which
tests fail and the assertion in each ("expected 56700, got 63000"). I read
the README for the business rules, because a failing test plus a rule tells
me what the code should do. Then for each failure I grep from the test's
function into the code to find the entry point, and I write one hypothesis
per failure with a prediction I can check in one step. I do not touch
anything a failing test does not point to, including scary TODOs. After
every fix I rerun the whole suite, not just that test.

**Follow-ups:**
- A test passes alone and fails in the full run. What kinds of bugs do that?
- How do you decide which failure to start with?

### Q: Two tests fail and one comment says "FIXME: this is over-engineered". Do you fix it?
**Mode:** no-ai

Not unless a failing test or a hypothesis points there. A FIXME is someone's
opinion, and odd-looking code is often careful code: exact decimal money,
a defensive copy, a lock for a real race. I would check the claim: write the
"simpler" version in a REPL and run it on the edge inputs (for money,
something like 0.29 or 1.005). If the simple version is wrong, I leave the
code alone and maybe improve the comment to say why it is that way. Changing
it in a bug squash is a collateral change the reviewer must now check.

**Follow-ups:**
- What does a mutable default argument do in Python, and how would a test catch it?
- When would you raise the FIXME with the team instead of ignoring it?

### Q: Implement a client for a paginated API with rate limits. What do you handle?
**Mode:** no-ai

Pagination: keep requesting with the cursor until it is null, and collect in
order. Auth header on every request. 429: wait the Retry-After seconds and
retry the same request. 5xx: exponential backoff (0.5, 1, 2, 4 s), at most 5
attempts, then raise with the last status and no extra wait. Other 4xx: raise
at once. A timeout per request. For writes, validation before any call and an
idempotency key created once and reused on every retry. I inject the
transport and the sleep so tests can fake the API and assert the waits
without waiting. Then one test per case.

**Follow-ups:**
- Why should each page get its own attempt budget?
- Where would you add jitter, and why?

### Q: The spec says "never refund twice". The network drops the reply to your POST. What happens in your code?
**Mode:** no-ai

My client sees a 502 (or a timeout) and retries, with the same
Idempotency-Key it generated before the first attempt. The server already
created the refund under that key, so it answers 200 with the original
refund instead of creating another. My code treats 200 and 201 both as
success and returns the refund. If I had generated a new key per attempt, or
sent no key, the retry would create a second refund: real money lost. I
would also log the key with the order id so support can trace it.

**Follow-ups:**
- How long should the server remember a key?
- What if two different orders are sent with the same key by mistake?

### Q: In an AI-allowed debugging round, how do you use the assistant without losing points?
**Mode:** ai-pair

I reproduce and read the failures myself, and I state the hypothesis. Then I
use the assistant to check it faster: "explain what this default argument
does across calls", "write a test that creates two Inventory objects and
asserts the second has no holds". I read every diff it proposes and reject
changes that no failing test points to, especially "simplifications" of
odd-looking code. For an integration task I check its retry loop line by
line: key created once, no sleep after the last attempt, 401 not retried, 429
reading Retry-After. I say what it got wrong. Some companies (PostHog) ban AI
in debugging entirely, so I practise the same loop No-AI too.

**Follow-ups:**
- The assistant's fix makes the failing test pass by changing the test. What do you say?
- How do you show the interviewer that you understood a fix the assistant suggested?
