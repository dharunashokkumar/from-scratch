---
description: Build a hands-on lab (or break-fix scenario) for a topic or skill, let you do it, check it with its checker, and record the result
argument-hint: "[topic | skill-id] [terminal|cpp|sql|go|design|break-fix]"
allowed-tools: Read Grep Glob Edit Write Bash(date *) Bash(docker info) Bash(docker ps *) mcp__fromscratch__my_state mcp__fromscratch__get_lesson mcp__fromscratch__search_lessons mcp__fromscratch__record_result
---

# /make-lab $ARGUMENTS

Mode: lab. The lab-designer subagent designs and proves the lab; the learner
types; the checker decides pass or fail. Use the `lab-checker-format` skill.

## 1. Pick the target

- `$0` empty -> the lesson in `learner/now.md`; its first skill below level 3.
- `$0` = skill id (in `learner/skills-map.yaml`) or topic -> `search_lessons`
  for the lesson that teaches it; `get_lesson` to see if it has a `lab.yaml`.
- `$1` = kind if given; else the lesson lab's kind, else `terminal` for Linux /
  networking, `cpp` for DSA, `break-fix` for troubleshooting skills.
- Read the skill's level and evidence (grep, not the whole file). Level 0: suggest
  `/teach` first (one line), continue if they want.

## 2. Safety check

- `docker info` must succeed for any `docker:` env. If it fails: say Docker is not
  running, and offer a `local` lab only if the topic is pure files/text inside
  `labs/`. Never suggest `sudo`, never run anything on the host outside `labs/`.

## 3. Design (subagent)

Call **lab-designer** with: skill ids, kind, learner level, purpose `practice`,
time budget (from preferences `## Pace`, default 20 min), and the platform
lesson's lab.yaml if one exists (it should reuse it). It returns lab_dir, start
commands, steps, proof, cleanup. If it returns `blocked:`, tell the learner why
and stop. Do not show `solution.sh`.

## 4. Learner does it

1. Show: goal, the start commands (`bash labs/<dir>/setup.sh`, then
   `docker exec -it fs-<lab-id> bash`), and step 1 only.
2. Wait. When they say done for a step, run `bash labs/<dir>/check.sh <step>`
   yourself (this needs their permission the first time; that is fine).
   - exit 0: "Step k passed", show step k+1.
   - non-zero: show the checker's one-line reason. Do not give the fix.
3. Hints only when asked. Give the lab's hint for that step, then a more specific
   one if asked again. Count every hint given.
4. They can say "stop"; record what passed.

## 5. Record and update

- score = round(100 * passed_steps / total_steps) - 15 * hints, floor 0.
- `record_result(lesson_id=<lesson id or "lab:<lab-id>">, kind="lab", score=<n>,
  notes="lab=<lab-id>; passed=<p>/<t>; hints=<h>; dir=<lab_dir>")`.
- `learner/skills-map.yaml` (DESIGN rules): all steps passed by the checker with
  <= 1 hint and level is 2 -> 3 (max +1 per session; note the date, it starts the
  7-day clock for level 4). Prepend evidence `{date, kind: lab, ref, score, note: "hints=h"}`;
  keep 5; `next_check` = today + 7.
- `learner/memory.md`: `[misconception]` for a wrong approach they tried twice,
  `[win]` for a no-hint pass on a hard step.
- Ask before cleanup: "Remove the container? (`docker rm -f fs-<lab-id>`)". The
  lab folder stays in `labs/` as their record.
- Next: `/quiz-me` on the same skill in a week, or `/mock-interview` if it is
  break-fix and they passed with 0 hints.

Job mode (`FROMSCRATCH_JOB` set): only steps 1-3; return the lab folder and start
commands, record nothing.
