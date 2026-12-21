# Round rubrics (bulk)

Scale for every cell: 1 not shown/wrong, 2 partial/prompted, 3 solid hire bar,
4 strong + trade-offs + clean follow-up. Anchors below describe 1 and 4; 2 and 3
sit between (3 = the 4 behaviour with small gaps, 2 = the right idea after prompting).
AI-pair rounds add the five AI-pair dimensions from SKILL.md.

---

## dsa-oa

**Format.** Online assessment or live DSA. Default 2 problems in 90 min (TCS NQT
advanced coding 90 min, in-centre, read 2026-12; Flipkart OA 2 h, 2 medium,
graph + trie, Jan 2026 report). Live big-tech style: 1 problem, 45 min, with talk.
Language: C++ (learner's DSA language) unless preferences say otherwise.
**Time plan (90 min).** 0-5 read both; 5-45 problem 1; 45-85 problem 2; 85-90 edge cases.
**Pack.** 2 problems at the learner's level (one easier), each with hidden tests
(sample, edge, overflow, worst-case size) and 2 follow-ups (complexity, variant).

| Dimension | 1 | 4 |
|---|---|---|
| correctness | fails samples | passes all hidden tests incl. edge cases |
| complexity | brute force that times out, cannot state O() | optimal or near, states time/space and why |
| edge cases | none considered | lists empty/one/negative/overflow/duplicates before coding |
| code quality | unreadable, global mess | clear names, small functions, idiomatic C++ (vector, long long, const&) |
| time management | stuck on one problem to the end | attempts both, banks partial credit, stops to test |
| communication (live only) | silent | states approach, checks with interviewer before coding |

Modes: No-AI is the real thing. AI-pair is practice only; tell the learner real OAs ban it.

## machine-coding

**Format.** 90 min build in person (Flipkart SDE-2, Jan 2026 report): an in-memory
system (e.g. Buy-Now-Pay-Later, parking lot, splitwise, rate limiter, LRU cache
service) with a written spec, then a review of your own code + a live extension.
**Time plan.** 0-10 clarify + model entities; 10-70 build core flows; 70-80 demo/run;
80-90 review questions; extension (+15 min) if time.
**Pack.** spec with 4-6 must-have operations, 2 nice-to-have, 1 hidden extension
(e.g. "add a late fee", "support multiple currencies"), review questions on SOLID/LLD.

| Dimension | 1 | 4 |
|---|---|---|
| working demo | does not run | all must-haves run from a driver/main with sample data |
| modelling / LLD | one god class | clear entities, interfaces, single responsibility |
| extensibility | extension needs a rewrite | extension lands in minutes in the right place |
| code quality | duplication, magic values | readable, consistent naming, no dead code |
| validation / edge cases | crashes on bad input | validates input, clear errors, handles concurrency question if asked |
| review defence | cannot explain choices | explains trade-offs, admits and fixes weak spots |

Modes: No-AI = Flipkart in-person reality. AI-pair = Meta/Canva-style practice.

## bug-squash

**Format.** 45-60 min. Existing repo with failing tests; find and fix (Stripe
bug squash on real OSS repos like requests/Mako, 2025-2026 reports; Meta AI round
starts with debugging, Oct 2025; PostHog bans AI in debugging, read 2026-12).
**Pack.** small multi-file repo (Go, Python or C++), 1 real bug + 1 red herring,
failing test(s), hidden root cause + fix; follow-up: "write a test that would have caught it".

| Dimension | 1 | 4 |
|---|---|---|
| reproduce first | edits code before running tests | runs tests, reads failure, reproduces minimally |
| navigating code | lost in the repo | finds entry points fast (grep, call chain, tests as docs) |
| hypothesis-driven | random edits | states a hypothesis, checks it with a print/debugger/test |
| fix quality | patches the symptom | minimal fix at the root, no collateral change |
| verification | does not rerun | full test suite green + new regression test |
| narration | silent | explains what and why as they go |

## integration

**Format.** 45-60 min. Add a feature to a cloned repo from a written spec, calling
internal + external APIs (Stripe integration round, 2025-2026 reports).
**Pack.** spec doc (endpoint, payload, errors), stub API (local mock server in the
lab folder), repo conventions to respect; hidden traps: pagination, 429/5xx, auth header, idempotency.

| Dimension | 1 | 4 |
|---|---|---|
| reading the spec | misses requirements | lists requirements, asks about gaps |
| fits the codebase | own style, new patterns | follows existing structure, config, error style |
| API handling | happy path only | errors, retries with backoff, timeouts, pagination, idempotency |
| incremental progress | big bang at the end | small working steps, runs each |
| testing | none | tests against the mock incl. an error case |
| communication | silent | says trade-offs (sync vs async, retry limits) |

## code-review

**Format.** 30-45 min. Review a PR diff (or AI-generated code) as a teammate.
Matches the shift toward review/comprehension (Pragmatic Engineer Dec 2024;
Google comprehension pilot 2H 2026).
**Pack.** 80-200 line diff with planted issues: 1 correctness bug, 1 security issue
(injection, secret, missing authz), 1 performance/ops issue (N+1, unbounded loop,
no timeout), 2 nits; hidden list of all planted issues.

| Dimension | 1 | 4 |
|---|---|---|
| correctness bugs | misses the bug | finds it, shows the failing input |
| security | misses it | finds it, explains the attack, suggests the fix |
| performance / ops | misses it | finds it, estimates impact, suggests limit/timeout/index |
| prioritisation | nits and blockers mixed | blocking vs non-blocking clearly marked |
| tone and fixes | "this is wrong" | constructive, concrete suggestion or test per comment |

## break-fix

**Format.** 45-60 min live troubleshooting of a broken Linux/Docker/K8s box
(Google SRE troubleshooting round; techinterview.org 2026-07-18; Razorpay
high-latency troubleshooting, small sample). Run as a lab in a container.
**Pack.** a break-fix lab (platform lab the learner has not done, or one from
lab-designer), the hidden root cause, the expected command path, follow-ups
("how would you prevent it?", "what alert would have caught it?").
Rule: scope blast radius before root cause.

| Dimension | 1 | 4 |
|---|---|---|
| scope first | jumps to a theory | reproduces from the user side, states who/what/since when |
| evidence | guesses | uses ss/ps/top/df/journalctl/strace/logs; reads output aloud |
| hypothesis loop | one fixed idea | forms, tests and drops hypotheses quickly |
| safe mitigation | reboots / kills everything | smallest safe change, tells before doing it |
| verification | assumes fixed | re-runs the user-side check + checker passes |
| root cause + prevention | none | explains cause, proposes guardrail (systemd unit, health check, alert) |

Caps: fix without evidence -> evidence max 2. Destructive action without saying
so -> safe mitigation max 1.

## incident

**Format.** 30-45 min scenario, talked through (no box), interviewer feeds
dashboards/log lines as the learner asks. Inside SRE troubleshooting loops.
**Order enforced:** confirm alert -> scope impact -> mitigate fastest (rollback,
traffic shift, flag) -> investigate -> communicate.
**Pack.** alert text, a timeline of events revealed on request (deploy at T-10,
error rate graph, one region), the "fastest mitigation" available, comms checkpoints.

| Dimension | 1 | 4 |
|---|---|---|
| confirm alert | trusts it blindly or ignores it | checks it is real (dashboards, user reports) in < 2 min |
| scope impact | never asks | users, regions, % errors, since when, revenue path |
| mitigation | debugs root cause while users hurt | picks fastest safe lever (rollback/shift/flag) early |
| investigation | random | correlates with recent change, narrows by layer |
| communication | none | status update at start + intervals, roles (IC, comms), ETA honesty |
| follow-up | none | blameless postmortem items with owners and metrics |

Cap: investigating while a known rollback exists and users hurt -> mitigation max 2.

## nalsd

**Format.** 60 min infra/system design with real numbers (Google NALSD, every SRE
candidate). Also used for platform/backend design rounds.
**Time plan.** 0-10 requirements + SLOs; 10-25 estimates; 25-45 design;
45-55 failure modes; 55-60 change management / wrap.
**Pack.** a prompt (e.g. "log ingestion for 50k servers", "image thumbnailing at
2k rps", "URL shortener for India campus traffic"), hidden reference numbers,
3 failure follow-ups (zone loss, dependency slow, 10x spike).

| Dimension | 1 | 4 |
|---|---|---|
| requirements + SLOs | jumps to boxes | asks scale, latency, durability; states SLOs |
| estimation | no numbers | QPS, storage, bandwidth, machines; sane rounding, shows math |
| design | vague boxes | clear data flow, right storage, why each part |
| provisioning | ignores capacity | machines/disks/network per zone with headroom |
| reliability | single points of failure | failure domains, retries/timeouts placement, graceful degradation |
| operations | none | rollout, monitoring, alerting, capacity reviews |
| trade-offs | one option | compares 2 options with cost/latency/complexity |

## scripting

**Format.** 30-45 min practical coding: log parsing, small CLI, automation that
removes toil (SRE/DevOps coding round; Razorpay Python log parsing, small sample).
Language: learner's choice (bash/awk, Python, Go).
**Pack.** a sample log file (200-2000 lines with malformed lines), a task
("top 5 IPs by 5xx in the last hour", "p95 latency per endpoint"), hidden
expected output, follow-ups (10 GB file, streaming, run every minute).

| Dimension | 1 | 4 |
|---|---|---|
| correctness | wrong output | exact expected output on sample + edge lines |
| robustness | crashes on bad lines | skips/counts malformed lines, handles empty input |
| scale | loads all in memory without thinking | streams, states memory/time for 10 GB |
| tool choice | wrong tool, fights it | right tool, says why (awk vs Python vs Go) |
| readability + errors | one-liner nobody can read | readable, exit codes, usage message |
| testing | never runs it | runs on sample, checks an edge case |

## defend-project

**Format.** 30-45 min. Learner explains a real project (their own); interviewer
digs (Google "Googleyness" technical talk on past work; PostHog 1 h technical
talk; AI screeners score projects/commits, India IT 2025-2026 second-hand).
Always No-AI.
**Pack.** 8-10 probing questions built from the learner's project (ask them to
name it; read its README if it is in the workspace), escalating: what/why ->
architecture -> one decision -> failure modes -> scale 10x -> what you would redo.

| Dimension | 1 | 4 |
|---|---|---|
| problem + why | unclear what it does | one-sentence problem, who uses it, why it matters |
| architecture | cannot draw it | draws it, data flow, each part's job |
| decisions | "the tutorial did it" | names alternatives considered and why rejected |
| depth on probes | collapses at 2nd follow-up | handles failure modes, scaling, security probes |
| ownership + honesty | cannot separate own work from AI/teammates | clear what they built, what AI wrote, limits admitted |
| results | none | numbers: users, latency, cost, uptime |

## behavioral

**Format.** 30-45 min, 3-4 stories (STAR), incident retrospective story for SRE
(techinterview.org 2026-07-18; GitLab behavioral/scenario STAR, read 2026-12;
Amazon Leadership Principles). Always No-AI.
**Pack.** 4 prompts (conflict, failure, ownership, incident/postmortem), each with
2 follow-ups ("what would you do differently?", "what did you measure?").

| Dimension | 1 | 4 |
|---|---|---|
| structure | rambling | Situation, Task, Action, Result in < 3 min |
| specificity | "we usually..." | one real event, names, dates, numbers |
| ownership | blames others or says "we" only | clear "I did", owns mistakes |
| blameless framing | blames a person | systems view, multi-factor causes |
| impact | none | measurable result |
| learning | none | concrete change they made after |

## rapid-fire

**Format.** 15-20 min, 12-20 short questions (recruiter/phone screen depth: SLI/SLO,
toil, postmortem; Linux, networking, Docker, K8s, DSA basics per track). Always No-AI.
**Pack.** questions drawn from the learner's current tracks: half at their level,
a quarter one level up, a quarter from level <= 2 skills; one probe per answer.

| Dimension | 1 | 4 |
|---|---|---|
| accuracy | most wrong | >= 85% right |
| depth on probe | collapses | goes one layer deeper correctly |
| honesty | bluffs | says "not sure, I would check X" |
| concision | long and vague | 1-3 sentence answers |

Per-question score (0/1) also goes into notes, grouped by skill id, so skills
can move up or down individually.
