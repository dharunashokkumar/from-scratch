---
id: ir-bug-squash-integration
title: Bug squash and integration rounds - fix a real repo with failing tests, then build a feature from a spec against an API
track: interview-rounds
level: 2
minutes: 90
prerequisites: [ir-machine-coding, dsa-bug-squash]
skills: [round-reproduce-first, round-hypothesis-debugging, round-regression-test, round-spec-reading, round-api-retries-idempotency, round-fit-the-codebase]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Your first months at a job are not spent writing algorithms on a blank page.
They are spent in code someone else wrote: a test goes red and you find out
why, or a ticket says "call the payments team's API and add this feature".
Two interview rounds copy that work directly. In **bug squash** you get an
existing repo with failing tests and must find and fix the real bugs without
breaking anything (and without "fixing" the scary-looking code that is
actually fine). In **integration** you get a written spec and an API, and
must add a feature that survives what real APIs do: pages, rate limits,
errors, and retries that must not charge or refund twice. More companies run
these rounds now because they are hard to fake and close to the job, and
they are where careful, methodical people beat fast typists.

## Picture
![diagram](diagram.d2)

Left: the bug-squash loop (reproduce, read the failure, hypothesis, smallest
check, fix at the root, rerun everything, add a regression test). Right: the
integration request path with its decision for every response (success,
retry after waiting, give up), and the idempotency key that makes a retried
POST safe.

## 💡 Understand it simply

🏠 **Real-life picture.** A **trial day at a scooter garage**. In the
morning a customer's scooter fails the inspection checklist (the failing
tests). A good mechanic first rides it to hear the noise themselves, reads
which checklist lines failed, guesses one cause at a time and checks it, and
tightens the one loose part instead of repainting the scooter. There is also
an ugly rust spot that looks bad but is only paint: touch it and you make
things worse. In the afternoon the boss says: "fit the new horn from this
manual, and order spare parts from the supplier's phone line". The line is
sometimes busy ("call back in 3 minutes"), sometimes drops mid-call. Every
order carries the same slip number when you call back, so the supplier never
ships it twice.

- failing tests = the inspection checklist lines that failed
- reproduce = riding the scooter yourself before opening anything (run the tests first)
- hypothesis = "I think it is the chain because the noise comes when pedalling"; then you check that one thing
- root cause = the loose part; a symptom patch = repainting over the noise
- red herring = the rust spot: looks wrong, is fine; changing it adds a bug
- regression test = a new checklist line that would have caught this fault
- spec = the manufacturer's manual for the new part
- API = the supplier's order line
- pagination = the supplier reads the catalogue to you 50 items per call ("call again for the next page")
- 429 Too Many Requests = "line busy, call back in N seconds" (Retry-After)
- 5xx = the call dropped or the shop had a problem: try again a little later each time (backoff)
- idempotency key = the order slip number: a repeated order with the same number is not shipped twice
- fits the codebase = wiring the horn the way this garage wires everything else

The round variants you may meet, and what each one rewards:

```
variant                                   what you get                                  what it rewards most
----------------------------------------  --------------------------------------------  -----------------------------------------
bug squash on a real repo (Stripe-style,  a cloned open-source or company repo,         reproduce first, navigate fast, fix at the
candidate reports)                        failing tests, 45-60 min                      root, full suite green + regression test
debug, then add a feature (Meta AI-        a multi-file project in CoderPad, 60 min,     reading code fast, then extending it in
enabled round, pilot Oct 2025)            AI optional                                   the same style; checking AI output
debugging with AI banned (PostHog,        a bug to find, no AI                          your own hypothesis loop, out loud
handbook read 2026-12)
integration (Stripe-style, candidate      a repo + a written spec + an API (or a        reading the spec, retries/pagination/
reports)                                  fake), 45-60 min                              idempotency, small steps, tests
```

How an integration client treats each answer from an API:

```
response                          meaning                                   action
--------------------------------  ----------------------------------------  ---------------------------------------------
200 / 201                         done (200 on a repeated key: "already     use the body; stop
                                  done, here is the original")
429 Too Many Requests             slow down                                 wait Retry-After seconds, retry the SAME request
500 / 502 / 503 / 504             server or gateway trouble, maybe brief    wait 0.5, 1, 2, 4 s (backoff), retry, max 5 tries
400 / 401 / 403 / 404 / 409 / 422  your request is wrong; retrying will not   raise an error now; never retry
                                  change the answer
5th attempt fails                 the problem is not brief                  raise with the last status; do not wait again
```

🎬 **What happens in the round, step by step.** Anu's 45-minute bug squash
at Kaveri Cloud, No-AI. Repo: `quota/`, a small Python service that limits
API calls per customer (4 files, 22 tests). Two tests fail:
`test_refill_after_one_second` and `test_customers_are_independent`. Kumar
watches her shared screen. Right column: the state after each event
(failing tests | notes on the scorecard | time left).

```
[mm:ss] what happened                                      state after it (failing | notes | time left)
-------------------------------------------------------    -----------------------------------------------------
[00:00] Kumar: "CI is red on main. Fix it, talk me         2 failing (given) | - | 45
        through it."
[00:40] Anu opens bucket.py first, sees "# TODO: not       edited before running anything: reproduce-first 1 |
        thread safe?" above take(), adds a threading.Lock  42
[03:00] runs the tests: still 2 failing (same ones)        2 failing | the lock changed nothing | 42
[03:30] Kumar: "What do the failures say?"                 prompted to read output | 41
[04:00] Anu reads: refill test expects 5 tokens after 1 s, 2 failing | first look at the evidence | 41
        gets 0
[06:00] opens bucket.py refill(): tokens += elapsed //     -
        self.interval * self.rate
[08:00] Anu: "Maybe time.time() is wrong in the test."     no hypothesis written down, random reading | 37
        Reads the test's fake clock for 5 minutes
[13:00] Anu: "The fake clock is fine." Back to refill()    13 minutes, no check run | 32
[15:00] prints elapsed, interval inside refill: elapsed    first real check: good move | 30
        0.999999 (floating point), // gives 0
[17:00] changes // to /                                    1 failing | fix at the root for this one | 28
[18:00] runs only that test: passes                        verification partial: did not run the suite | 27
[19:00] Kumar: "And the other test?"                       -
[20:00] reads test_customers_are_independent: customer B   1 failing | - | 25
        starts with A's tokens
[23:00] greps for "buckets": registry.py has
        def get(cid, buckets={}): ...                      (the root cause is right there) | 22
[25:00] Anu: "Maybe the registry needs a lock too" (the    hypothesis-driven 2: the TODO is steering her | 20
        TODO again); adds a lock in registry.py
[29:00] runs the test: still failing                       1 failing | 16
[31:00] Kumar: "What is shared between the customers?"     a strong hint | 14
[31:30] Anu: "Oh, the default dict is created once."       found after the hint: navigating 2 | 13
        Changes it to buckets=None
[33:00] runs the full suite: 22 of 22 pass                 0 failing | verification ok | 12
[34:00] Kumar: "Anything else you changed?"                -
[34:30] Anu: "Two locks. I'll keep them, they don't hurt"  fix quality 2: unneeded changes left in | 10
[36:00] Kumar: "Write a test that would have caught the    -
        default-argument bug."
[40:00] Anu writes a test with two registries; runs it:    regression test ok, but not checked against the old
        passes                                             code | 5
[44:00] Kumar: "Thanks." Round ends.                       FINAL: reproduce 1, navigating 2, hypothesis 2, fix
                                                           quality 2, verification 3, narration 3 -> 2.2
                                                           -> not yet
```

What if Anu had run the suite at 00:30, read both assertion messages aloud
("expected 5, got 0"; "B starts with 3 tokens"), and written one hypothesis
per failure before opening any file? The TODO would have stayed a TODO,
both root causes would likely have been found in the first 20 minutes, and
there would have been time to show that her regression test fails on the
old code: the same knowledge, scored near 3.

## Learn

### 1. Where you meet this round

These are the "real code" rounds that companies added next to classic DSA:

- **Stripe** (onsite, from candidate reports in 2025-2026 collected by an
  Aced/Exponent guide; a small sample): a **bug squash** round, debugging a
  real open-source repo with failing tests (requests and Mako are named), and
  an **integration** round, adding a feature to a cloned repo from a written
  spec, calling internal and external APIs.
- **Meta's AI-enabled coding round**, piloted in October 2025 in CoderPad:
  60 minutes on a multi-file project that **starts with debugging** and then
  adds a feature; AI use is optional (CoderPad blog, 2025-10-30). A guide
  says rollout to back-end and ops roles is likely in 2026; that is an
  *unverified* forecast.
- **PostHog** allows AI in its build day but **bans AI in the debugging
  session** (PostHog handbook, read 2026-12).
- **Google** is piloting a "code comprehension" round for some early and
  mid-career SWE teams in the US: analyse an existing codebase, find bugs,
  improve performance, with Gemini allowed (Business Insider via
  Entrepreneur, 2026-05-08).
- **HackerRank's AI interviewer (Chakra)**, generally available since October
  2026, sets a task on a real repo with an AI assistant in the canvas and
  asks "why this approach?" follow-ups (TechCrunch, 2026-10-05).

The direction is clear: from "solve an algorithm" toward "work in an
existing codebase: debug, extend, review, explain" (Pragmatic Engineer,
December 2024). In India this shows up as "debug this service" and "add this
API" rounds at product startups, and in the LLD review of your own code at
Flipkart-style loops.

### 2. What it tests and how it is scored

**Bug squash** (the learner kit's rubric):

| Dimension | 1 looks like | 4 looks like |
|---|---|---|
| reproduce first | edits code before running the tests | runs the tests, reads the failure, reproduces minimally |
| navigating code | lost in the repo | finds entry points fast (grep, call chain, tests as docs) |
| hypothesis-driven | random edits | states a hypothesis, checks it with a print, debugger or test |
| fix quality | patches the symptom | minimal fix at the root, no collateral change |
| verification | does not rerun | full suite green + a new regression test |
| narration | silent | explains what and why as they go |

**Integration**:

| Dimension | 1 looks like | 4 looks like |
|---|---|---|
| reading the spec | misses requirements | lists requirements, asks about gaps |
| fits the codebase | own style, new patterns | follows existing structure, config, error style |
| API handling | happy path only | errors, retries with backoff, timeouts, pagination, idempotency |
| incremental progress | big bang at the end | small working steps, runs each |
| testing | none | tests against the mock, including an error case |
| communication | silent | says the trade-offs (sync vs async, retry limits) |

Scale: 1 not shown or wrong, 2 partial or prompted, 3 solid (hire bar), 4
strong. Overall is the mean; pass needs >= 3.0 with no dimension at 1;
borderline >= 2.5.

What the anchors mean in practice:
- **Editing before running is reproduce-first 1**, even if the edit was
  harmless. Run the tests in the first two minutes, every time.
- **Collateral changes cost fix quality.** A lock "just in case", a renamed
  variable, the red herring "cleaned up": each is a change the reviewer must
  now check.
- **A regression test only counts if it fails on the old code.** Say it and
  show it: put the bug back for a minute and run the test.
- **Retrying a POST without an idempotency key is an API-handling bug**, not
  a style choice: a lost reply plus a retry can refund a customer twice.

### 3. How the round runs, minute by minute

**Bug squash (45-60 minutes):**

```
00-02   run the whole suite; read every failing assertion aloud; note the baseline (N failing)
02-08   map the repo: README rules, file list, where each failing test enters the code (grep)
08-35   per failure: hypothesis -> smallest check (a print, a single test, a REPL line) -> fix at the root
        -> rerun the WHOLE suite after each fix
35-45   regression test for the subtlest bug; prove it fails on the old code
45-60   follow-ups: "how would you prevent this class of bug?" (lint rule, review checklist, types)
```

**Integration (45-60 minutes):**

```
00-08   read the spec; list requirements as a checklist; ask about gaps (auth? page size? what is retryable?)
08-15   read the repo's conventions: where clients live, error classes, config, how tests fake I/O
15-30   the happy path for one call, run against the fake; then pagination
30-40   errors and retries: 429 with Retry-After, 5xx with backoff, others raise; a cap on attempts
40-50   the write path: validation before any request, idempotency key reused on retries
50-60   a test per error case; say the trade-offs (retry limits, timeouts, sync vs a queue)
```

**Two worked examples of the retry rules.** Waits with backoff 0.5 s,
doubling, at most 5 attempts: if every attempt returns 503, the client tries
at t = 0, waits 0.5, tries, waits 1, tries, waits 2, tries, waits 4, tries
the 5th time and raises. Total waiting: 0.5 + 1 + 2 + 4 = 7.5 s, and no wait
after the last try. A lost reply: the server creates refund rf_9 and the
connection drops (the client sees 502); the client retries with the same
Idempotency-Key; the server finds the key and answers 200 with rf_9. One
refund, not two.

### 4. In No-AI mode

Bug squash is often No-AI (PostHog bans AI there outright), and most
integration rounds outside AI pilots are too. Habits that score:
- **Run, read, say.** Run the suite, then read the first failing assertion
  aloud with both values: "expected 56700, got 63000".
- **Let the tests be the docs.** A failing test tells you the entry point and
  the expected behaviour; grep from its function name into the code.
- **One hypothesis at a time, written down**: "I think refill() uses
  integer division; if so, 0.999 s of elapsed time gives 0 new tokens". Then
  check that exact prediction with one print or one test.
- **Distrust comments.** A TODO or FIXME is an opinion from the past, not
  evidence. Check it like any other hypothesis before you act on it.
- **For integration, use the fake.** Never wait for real seconds: pass a
  sleep function you control, so tests run instantly and you can assert the
  waits.

### 5. In AI-pair mode

These are the rounds where AI-pair is most realistic (Meta's AI-enabled
round, Google's comprehension pilot, HackerRank's AI interviewer), and the
ones where it is easiest to fail with AI: an assistant happily "fixes"
symptoms and writes retry loops that look right. Run `/mock-interview
bug-squash ai-pair` and `/mock-interview integration ai-pair` after a No-AI
attempt. What scores:
- **You reproduce and form the hypothesis; the assistant helps you check
  it.** "Explain what this default argument does across calls" is a good ask;
  "fix the failing tests" is problem breakdown 1.
- **You diff everything it proposes** and reject collateral edits, especially
  to code that only looks wrong (an assistant will often "simplify" careful,
  odd-looking code and remove exactly the care the original author put in).
- **For integration, you check the retry logic line by line**: Is the key
  created once, outside the loop? Is there a sleep after the last attempt?
  Does 401 get retried? Does 429 read Retry-After? These are the usual AI
  slips.
- **You can explain every accepted line**, and you say what the assistant got
  wrong. Heavy reliance without understanding is scored down (Google pilot
  feedback reported by Northeastern careers, 2026-05-13).

### 6. Common failure patterns

1. **Editing before running.** Costs: reproduce-first 1. Fix: the suite in
   the first two minutes, read every failure aloud.
2. **Chasing the red herring.** Looks like: "fixing" a FIXME or TODO that
   was not causing any failure. Costs: time and fix quality, sometimes a new
   bug (careful money code "simplified" into floats, where 0.1 + 0.2 is not
   0.3). Fix: only change code a failing test or a hypothesis points to.
3. **Fixing one test at a time without rerunning the suite.** Looks like:
   "that test passes now" while another broke. Costs: verification. Fix: the
   whole suite after every fix; it takes seconds.
4. **Symptom patches.** Looks like: changing the test's expected value, or
   adding `if count == 5` special cases. Costs: fix quality 1. Fix: find the
   rule in the README or spec and make the code say it.
5. **A regression test that never failed.** Costs: verification 3 at best.
   Fix: put the bug back for a minute, watch the test go red, remove it again.
6. **Happy-path integration.** Looks like: one page fetched, no error
   handling. Costs: API handling 1. Fix: a checklist from the spec
   (pagination, 429, 5xx, other 4xx, attempts cap, idempotency) and one test
   per item.
7. **Retrying everything.** Looks like: a loop that retries 401 and 422.
   Costs: API handling; it hammers the API and hides real errors. Fix: retry
   only what can get better by waiting (429, 5xx).
8. **New key per attempt.** Looks like: `uuid4()` inside the retry loop.
   Costs: the whole point of idempotency; double refunds after a lost reply.
   Fix: create the key once per logical operation.

### 7. A full worked round

Ravi's integration round at Kaveri Cloud, 45 minutes, No-AI. Repo: the
billing service (`billing/`, about 15 files). Spec from Priya: "Add
sync_invoices(since): fetch every invoice since a date from the Ledger API
(GET /v2/invoices, cursor pagination, 100 per page) and store each with the
repo's existing `store.upsert_invoice()`. Respect 429 and 5xx as described;
never store an invoice twice." Kumar interviews; a fake Ledger API is in
`tests/fakes.py`.

```
[00:00] I: The spec is in SPEC.md. The fake API is in tests/fakes.py. Go.
[00:30] C: Reading it fully first. Requirements as I read them: 1) GET /v2/invoices?since=
           &limit=100, then &cursor=; 2) bearer auth from config; 3) store each with
           upsert_invoice; 4) 429 -> wait Retry-After; 5xx -> backoff; 5) other 4xx -> fail;
           6) never store twice. Gaps: max attempts? a timeout per request? and does "never
           store twice" mean the same invoice can appear on two pages?
[02:30] I: 5 attempts. 10 s timeout. And yes: if invoices are created while you page, one
           can show up again on the next page.
[03:00] C: Then upsert by invoice id handles it, as long as upsert really is "insert or
           update". Let me check the repo before I write anything.
[03:20] C: (ls; reads clients/payments.py, errors.py, config.py, tests/test_payments.py)
           The existing PaymentsClient takes a transport and a sleep in __init__, raises
           BillingAPIError(status), and reads the token from config.LEDGER_TOKEN. Tests pass a
           FakeTransport and a list.append as sleep. I'll follow exactly that.
[06:00] C: And store.upsert_invoice does INSERT ... ON CONFLICT (id) DO UPDATE. Good:
           duplicates across pages are safe.
[08:00] C: Step 1, one page only, no retries: LedgerClient.list_invoices_page(since, cursor).
           (writes it; runs a quick test with the fake: 100 invoices back)
[13:00] C: Step 2, sync_invoices loops on next_cursor and upserts. Fake with 250 invoices:
           3 pages, 250 upserts.
[17:00] C: Step 3, the retry helper, like payments.py has. Order inside the loop: success
           returns; 400/401/403/404 raise at once; last attempt raises; 429 sleeps
           Retry-After; 5xx sleeps 0.5 * 2^(attempt-1).
[24:00] C: Tests: a 429 with Retry-After 2 on page 2 -> waits [2]; three 503s -> waits [0.5,
           1, 2]; five 500s -> raises after 5 calls with waits [0.5, 1, 2, 4]; a 401 -> one
           call, no wait. All pass.
[27:00] I: The fake can return the same invoice on two pages. Show me.
[27:20] C: (adds a test: fake.duplicate("inv_101") on page 2) -> 250 distinct stored, 251
           upserts. The second one is an update, not a new row.
[30:00] I: What happens if the sync dies on page 2 of 3?
[30:20] C: Page 1 is stored, nothing is lost or doubled, and a rerun starts from the date
           again: safe because of the upsert, but it refetches page 1. If syncs get big I'd
           save the last cursor or the newest invoice date after each page and resume from it.
[32:00] I: Would you run this inside the HTTP request that triggers it?
[32:20] C: No. Worst case is 5 attempts with 7.5 s of waits per page, plus 10 s timeouts:
           minutes for a big sync. I'd put it on the existing job queue the repo uses for
           emails, return 202 with a job id, and let the job report progress.
[34:00] I: Your helper retries a 409?
[34:10] C: No: 409 is a conflict about my request; waiting won't change it. Only 429 and
           500/502/503/504. I'll add a test that 409 raises after one call. (adds it, passes)
[37:00] C: Full suite: 61 tests, all green, including the old payments tests.
[38:00] I: Anything you'd do with more time?
[38:10] C: A metric for sync duration and retries per run, and an alert if a sync fails
           twice in a row. And I'd ask the Ledger team whether an updated_since filter exists,
           so a rerun doesn't refetch everything.
```

The state at key moments: requirements listed and three gaps asked by
02:30; the repo's client pattern found and copied by 06:00; one page working
at 08:00, all pages at 13:00, retries tested at 24:00; the duplicate and the
partial-failure follow-ups handled with the existing upsert; full suite green
at 37:00.

| Dimension | Score | Evidence |
|---|---|---|
| reading the spec | 4 | six requirements listed, three gaps asked (00:30) |
| fits the codebase | 4 | same transport/sleep injection, BillingAPIError, config token as PaymentsClient (03:20) |
| API handling | 4 | pagination, 429/5xx/other 4xx, attempt cap, duplicates via upsert (17:00, 27:20, 34:10) |
| incremental progress | 4 | one page -> all pages -> retries, each run against the fake (08:00-24:00) |
| testing | 4 | a test per error case plus the duplicate case; full suite green (24:00, 37:00) |
| communication | 3 | sync vs job queue with a worst-case number (32:20); quiet during 17:00-24:00 |

Overall (4 + 4 + 4 + 4 + 4 + 3) / 6 = 3.8 / 4 -> score 94 -> pass. Weak
spot: narrate while writing the retry loop; it is the part interviewers most
want to hear reasoned out loud.

### 8. How to prepare

These rounds draw on debugging habits and on API and reliability knowledge:
- [Bug squash: debug an existing C++ codebase](/lessons/dsa-bug-squash): the same loop in the DSA track
- [Machine coding: LRU cache and rate limiter](/lessons/dsa-machine-coding) for reading and extending class-based code
- [API design](/lessons/sd-api-design) for pagination, status codes and idempotency
- [Reliability: SLOs, timeouts, retries and circuit breakers](/lessons/sd-reliability) for backoff, attempt caps and timeouts
- [Rate limiting](/lessons/sd-rate-limiting) for what 429 means on the other side
- [Queues and async processing](/lessons/sd-queues-async) for "should this run in the request?"
- [HTTP/1.1 from the wire up](/lessons/net-http1) for status codes and headers
- [Transactions and ACID - all or nothing](/lessons/dbms-transactions-acid) and
  [Changing data - INSERT, UPDATE, DELETE and upsert](/lessons/dbms-insert-update-delete) for "never store twice"
- [Your first HTTP server: net/http, handlers and httptest](/lessons/go-http-server) for faking an API in tests

Practice routine:
1. Clone a small open-source library you use, break one function on purpose
   (or ask a friend to), and fix it from the failing tests with a timer.
   Always: suite first, hypothesis written, whole suite after the fix, a
   regression test shown failing on the old code.
2. Write one API client from a spec every two weeks (any public API's docs
   will do), with a fake transport, injected sleep and one test per error.
3. Run `/mock-interview bug-squash no-ai` (try the `posthog` style, AI
   banned) and `/mock-interview integration no-ai` (try `stripe`), then each
   again in `ai-pair` to practise checking an assistant's fixes and retry
   loops.

## Do it
Open the lab: the CampusCart shop repo has a red CI. Record the failing
tests before touching code, fix three planted bugs (and leave the red herring
alone), prove your regression test fails on the original code, then build a
Refunds API client from a written spec: pagination, 429 and 5xx retries with
backoff through an injected sleep, and an idempotency key that makes a lost
reply safe.

## Check yourself
Take the quiz: what to do in the first two minutes, red herrings, what a
regression test must prove, which statuses to retry, backoff math and
idempotency keys.

## Interview angle
Both rounds reward the same temperament: evidence before edits, small steps,
and the whole suite green after each one. Read failures aloud, leave code
that is not broken alone, retry only what waiting can fix, and never send a
second "create" without the first one's key.
