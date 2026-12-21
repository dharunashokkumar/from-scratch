---
name: round-rubrics
description: Scoring rubrics, formats and company styles for the 12 mock interview round types (dsa-oa, machine-coding, bug-squash, integration, code-review, break-fix, incident, nalsd, scripting, defend-project, behavioral, rapid-fire) in No-AI and AI-pair modes. Use when preparing or scoring a mock interview or a timed drill.
user-invocable: false
---

# Round rubrics

Per-round details (length, dimensions with 1-4 anchors, mode notes) are in
`rubrics.md` beside this file. Read only the section for the round you need
(`grep -n "^## <round>" rubrics.md`, then read that section).

Source: `research/interview-trends-2026.md` (compiled 2026-12-21). Every company
claim below has a date. *Unverified* / *small sample* = treat as indicative only;
say so if the learner asks "is this really how X interviews?".

## Scale (every dimension)

| Score | Meaning | Evidence looks like |
|---|---|---|
| 1 | Not shown or wrong | missing, incorrect, or only after the interviewer gave it away |
| 2 | Partial | right idea, needed prompting, or gaps an interviewer would flag |
| 3 | Solid (hire bar) | correct and unprompted, small gaps only |
| 4 | Strong | correct, unprompted, explains trade-offs, handles the follow-up cleanly |

Rules:
- Every score cites evidence: a short quote or a timestamp from the transcript.
  No quote, no score above 1.
- Score what happened, not what they "probably know".
- A dimension the round never tested is `n/a`, not 1.

## Overall and record_result score

```
overall  = mean of scored dimensions (1.0-4.0, one decimal)
score    = round((overall - 1) / 3 * 100)        # 0-100 for record_result
verdict  = overall >= 3.0 and no dimension at 1  -> "pass (hire bar)"
           overall >= 2.5                        -> "borderline"
           else                                  -> "not yet"
```

Level effects (DESIGN level rules):
- Level 4 (interview-ready) for a skill needs: a **No-AI** mock or timed drill
  where the questions on that skill scored >= 3, AND the skill reached level 3
  at least 7 days earlier (`skills-map` evidence dates). AI-pair mocks never raise to 4.
- Any mock question on a skill scored 1 -> that skill goes down 1 level.
- Never more than one level up per session.

## Modes

**No-AI** (default; OAs, TCS NQT in-centre, Amazon, PostHog debugging, most onsites):
- Interviewer gives no hints, no code, no corrections until the end.
- Learner types everything; no paste. A large block that appears at once is
  logged as an integrity flag in the transcript and the round notes.
- Only clarifying answers about the problem statement (as a real interviewer would).
- Timer runs; time checks at the plan's checkpoints.

**AI-pair** (Meta AI-enabled, Google code-comprehension pilot, Canva, HackerRank Chakra):
- Claude acts as the candidate's AI assistant: it answers what is asked, at the
  quality of a good coding assistant, and does not volunteer the full solution.
- Claude plants nothing on purpose, but scores whether the learner checks what it gave.
- Extra dimensions are added to the round's own dimensions:

| AI-pair dimension | 1 | 4 |
|---|---|---|
| problem breakdown | pastes the whole task into the AI | splits the task, decides the plan, then delegates parts |
| prompt quality | vague ("fix it") | context + constraints + small, checkable asks |
| verifying output | accepts output unread | runs tests, reads diffs, checks edge cases before accepting |
| catching AI bugs | ships AI bugs | spots and fixes wrong or risky AI output, says why |
| explaining choices | cannot explain the code they accepted | owns every line, explains trade-offs, says what the AI got wrong |

Heavy reliance without understanding is scored down (Google pilot feedback,
Northeastern careers, 2026-05-13).

## Company styles (pass as `style`)

| style | What to simulate | Source date / confidence |
|---|---|---|
| generic | the round as in rubrics.md | - |
| google-sre | NALSD with real numbers (every SRE candidate) + separate troubleshooting round; one round in person | Google paper 2018; techinterview.org 2026-07-18; Axios 2025-08-12 |
| google-ai | "code comprehension": existing codebase, find bugs, improve performance, Gemini allowed, scored on AI fluency | pilot, select US teams, 2H 2026 (BI via Entrepreneur 2026-05-08) |
| meta-ai | 60 min, CoderPad, multi-file project: debug first, then add a feature; AI optional | pilot since Oct 2025 (CoderPad 2025-10-30). Rollout to backend/ops 2026 *unverified* |
| amazon | No-AI only (GenAI may disqualify); Leadership Principles behavioral | ITPro/BI 2025-03-14 |
| stripe | bug squash (real OSS repo, failing tests) and integration (feature from written spec, call APIs) | candidate reports 2025-2026 (Aced) *small sample* |
| canva | AI-assisted coding; larger ambiguous problem (e.g. airport takeoff/landing scheduler); clarify requirements, catch AI bugs | Canva eng blog 2025-06-11 |
| posthog | technical talk on past work; build with AI allowed but defend it; debugging with AI **banned** | PostHog handbook, read 2026-12 |
| gitlab-sre | 90 min technical interview, format varies; Linux, CI/CD, scripting, observability, on-call | GitLab handbook, read 2026-12 |
| hackerrank-ai | AI interviewer (Chakra): task on a real repo, AI assistant in canvas, "why this approach?" follow-ups | GA Oct 2026 (TechCrunch 2026-10-05); cheating-flag numbers are vendor claims |
| flipkart | OA 2 h (2 medium: graph + trie) -> machine coding 90 min in person (e.g. Buy-Now-Pay-Later in memory) -> LLD review of your own code + live extension | one candidate report, Jan 2026 *small sample* |
| tcs-nqt | In-centre, advanced coding 90 min (Digital/Prime band); then skill interview. No AI possible | tcs.com, read 2026-12 (2026 tests from 10 Mar 2026) |
| razorpay-devops | K8s, Linux, Docker, AWS, high-latency troubleshooting, Python log parsing, IaC, alerting, CI/CD design | Dataford 2026-08-01, 4-5 reports *small sample* |
| india-it-ai-screen | AI first-round screen (Wipro/Infosys/HCLTech style): explain projects, quick fundamentals | FACE Prep 2026-08-12 citing ET 2025-06 *second-hand* |

Default mode per round: No-AI. Rounds where AI-pair is realistic: machine-coding,
bug-squash, integration, code-review, scripting, nalsd, dsa-oa (practice only;
real OAs are No-AI). behavioral, defend-project and rapid-fire are always No-AI.

## Fixed orders the rubric enforces

- **Incident:** confirm alert -> scope impact -> mitigate fastest (rollback,
  traffic shift, feature flag) -> investigate -> communicate. Investigating root
  cause while users still hurt and a rollback exists caps "mitigation" at 2.
- **Break-fix:** scope the blast radius (who/what is affected, since when) before
  chasing root cause. Jumping to a fix without evidence caps "evidence" at 2.

## Output format for a scored round

```
| Dimension | Score | Evidence |
|---|---|---|
| ... | 3 | "quote" (12:40) |
Overall: 2.8 / 4  -> score 60  -> borderline
Weak spots: 1) ... 2) ... 3) ...
Drills: /quiz-me <topic>, /make-lab <skill>, /mock-interview <round> no-ai
Level changes: <skill>: 3 -> 2 (question 2 scored 1)
```
