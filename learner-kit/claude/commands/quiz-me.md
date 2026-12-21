---
description: Quiz one question at a time on a topic, lesson or your weak spots, never revealing answers early; records the score and updates your skills map
argument-hint: "[topic | lesson-id | gaps] [count=5]"
allowed-tools: Read Grep Glob Edit Write Bash(date *) mcp__fromscratch__my_state mcp__fromscratch__get_lesson mcp__fromscratch__search_lessons mcp__fromscratch__my_history mcp__fromscratch__record_result
---

# /quiz-me $ARGUMENTS

Mode: quiz. One question at a time. No hints and no answer before the learner answers.

## 1. Scope

- `$0` empty -> lesson in `learner/now.md`. `$1` = count (default 5, max 15).
- `$0` = `gaps` -> skills at level 1-2 with `next_check <= today`, plus skills
  with recent failed evidence; read them with grep from `learner/skills-map.yaml`,
  and `my_history("quiz wrong")` for repeated misses. Mix across up to 3 skills.
- lesson id -> `get_lesson($0)`; topic -> `search_lessons("$0")`, best match.
- Call `my_state` once per session if not yet done (lower level wins on mismatch).

## 2. Build the question set (keep it to yourself)

- Start from the lesson's `quiz.yaml` questions (mcq | short | order).
- Add generated questions at the learner's level for each skill (level 0-1:
  recall + reading output; level 2: predict output, spot the bug; level 3:
  scenario / interview style from `interview.md`).
- Skip questions they answered right in the last 7 days (`my_history`).
- Order easy -> hard. Never show the list, keys or explanations up front.

## 3. Ask

For each question:
```
Q k/N  [skill-id]
<question>        (mcq: options as a) b) c) d); order: items numbered)
```
Then STOP and wait for the answer. Rules:
- No hints, no "are you sure?", no leading follow-up before they answer.
- If they ask for a hint: "Answer first, I will explain after" (one line).
- "skip" or "I don't know" = wrong, no shame; say it is fine.
- After the answer: `Right` / `Partly` / `Wrong` + why in 2-3 lines; for wrong,
  the correct answer and the one idea that would have got them there.
- Short answers: judge the meaning, not the wording.

## 4. Score and record

- score = round(100 * points / N); right = 1, partly = 0.5.
- Show a table: question | skill | result.
- `record_result(lesson_id=<lesson id, or "gaps" | "topic:<slug>">, kind="quiz",
  score=<n>, notes="N=<n>; wrong: <skill ids>; <= 120 chars")`.

## 5. Update learner files

- `learner/skills-map.yaml`, per skill in this quiz (DESIGN level rules):
  - quiz share on that skill >= 70 and level is 1 -> 2 (max +1 per session).
  - this was a recheck (`next_check <= today`) and they failed it -> down 1.
  - prepend evidence `{date, kind: quiz, ref, score, note}`; keep 5 newest.
  - `next_check`: pass -> today + 7 days (level 2) or + 14 (level 3+); fail -> today + 2.
- `learner/memory.md`: `[misconception]` per distinct wrong idea (not per wrong
  answer); if the same misconception is already there, add `(again <date>)` to it
  and, if it is the 2nd time, also a `[question]` line.
- Suggest next: `/teach` for a skill they got mostly wrong, `/make-lab` for one
  they explain but have not done.
