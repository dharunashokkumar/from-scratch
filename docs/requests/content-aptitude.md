# Requests from Content: Aptitude

For: Platform core (lab runner, lab page, quiz). Written 2026-12-21.

## What the aptitude labs are today (works with the current schema)
Every aptitude lab is a practice set: `kind: terminal`, `env: docker:ubuntu-24.04`,
one step per question. Setup writes `/lab/questions.txt` and installs two helpers:
`answer <n> <value>` (saves `/lab/answers/qNN`) and `lab-hash <n>` (salted SHA-256
of the normalised answer). Each step's `check` compares that hash, so the public
repo holds no answers. Labs 01-21 have 12 questions each; the mock OA (22) has 30.
`time_limit_minutes` is set on every lab (12-16 min; mock 40).
The labs are generated from answer specs kept outside the repo (aptitude-verify kit);
see content/tracks/aptitude/README.md. No new fields were needed for v0.

## Requests (in priority order)
1. **A practice-set view for terminal labs whose setup creates `/lab/questions.txt`
   and an `answer` helper** (or a new lab kind, e.g. `kind: practice`): show each step
   as a question card with an answer box (and option buttons when the prompt lists
   `(a) ... (d)`) that runs `answer <n> <value>` and then the step's check. A full
   container for typing numbers is heavy; the checks would not need to change.
   Prompts always end with one of: `Answer with the option letter: answer N <letter>`,
   `Answer with the number only, no units: answer N <number>`,
   `Answer with <format>: answer N <your answer>`.
2. **Enforce `time_limit_minutes`** on a lab: visible countdown, auto-submit at zero,
   record time taken per question in `record_result` notes (OA practice is about pace).
3. **Section timers for the mock OA (lesson 22).** Each step prompt starts with a
   line like `[Section A: Quant (10 Qs, 14 min)]`. Wanted: a lab-level field, e.g.
   ```yaml
   sections:
     - {name: "Section A: Quant", steps: [1, 10], minutes: 14}
     - {name: "Section B: Logical reasoning", steps: [11, 20], minutes: 14}
     - {name: "Section C: Verbal", steps: [21, 26], minutes: 6}
     - {name: "Section D: Data interpretation", steps: [27, 30], minutes: 6}
   ```
   Sections lock when their timer ends and cannot be reopened (as in TCS NQT).
4. **Negative marking for scoring**, e.g. lab-level `marking: {correct: 1, wrong: -0.25, blank: 0}`.
   Score = sum over steps; a step with no saved answer (`lab-hash` prints `none`) is blank.
   Show the score, the accuracy (correct / attempted) and attempts per section.
5. **"No-AI" mode for these labs** (from the research doc's round simulator): no
   Explain-deeper button and no hints while the timer runs; hints and Explain
   deeper unlock after submit.
6. **Show worked solutions after submit.** Solutions live outside the repo today.
   If you want them in-product without exposing answers in the public repo, they
   could be served from a private store keyed by lab id and question number; the
   kit has them for all 282 questions.

## Quiz note
Quiz `order` questions were rewritten so only one order is defensible. No new quiz
fields are needed.
