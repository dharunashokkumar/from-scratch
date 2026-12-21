---
description: Session checkpoint - write this session's note, refresh now.md, trim the skills map and memory, retry offline results
argument-hint: "(no arguments)"
allowed-tools: Read Grep Glob Edit Write Bash(date *) Bash(printenv FROMSCRATCH_JOB) mcp__fromscratch__record_result mcp__fromscratch__propose_change
---

# /wrap-up

Fast checkpoint. The Stop hook may nudge "run /wrap-up"; the learner or you
(at a natural end) may run it too. Aim for a few tool calls, not a long essay.

## 0. Job mode

`printenv FROMSCRATCH_JOB`: if it prints anything, reply "job mode: wrap-up
skipped" and stop.

## 1. Session note

- Path: the SessionStart snapshot line "This session's note: learner/sessions/<...>.md".
  If that line is no longer in context (compaction), Glob
  `learner/state/session-*.json` (newest first), read the newest, take its note path. Never invent a path.
- Read `learner/sessions/_template.md` and write the note (<= 40 lines):
  ```
  # Session <YYYY-MM-DD HH:MM> (<sid8>)
  summary: <= 120 chars, what was learned + the next step
  ## Did        lessons, commands, labs, mocks (one line each)
  ## Results    kind ref score (from this session's record_result calls)
  ## Got wrong  skill + the wrong idea, linked to memory dates
  ## Next       max 3 runnable commands
  ```
  If the note exists (an earlier /wrap-up this session), update it; keep facts,
  add new ones. The `summary:` line is the first line after the title.

## 2. now.md (<= 40 lines, fixed headings)

Rewrite `learner/now.md` keeping this exact shape:
```
# Now
track: <id>
lesson: <id or ->
goal: "<keep the learner's words>"
deadline: <keep or ->
mode: learn | revise | mock-prep
## Next
1. ... (max 3, same as the session note's Next)
## Stuck on
- ... (max 3, with memory.md dates)
## Updated
<today> by /wrap-up
```
Change `goal`, `deadline` only if the learner said so this session.

## 3. skills-map.yaml

For every skill touched this session: evidence newest first, keep 5 (drop the
oldest); `updated` = today. Check no skill rose more than one level this session
(except 0 -> 1); if it did, set it back and say so. Set top-level `updated`.

## 4. memory.md

- Dedupe: same fact twice -> keep the newest, add `(again <date>)` to it.
- If more than 120 entries: move the oldest entries to
  `learner/memory-archive.md` (append), oldest `[win]` and resolved items first;
  keep `[context]` lines and open `[misconception]` lines.
- A misconception the learner got right this session: add `(fixed <date>)`.

## 5. Offline queue

If `learner/state/pending.jsonl` exists and has lines: each line is a failed
`record_result` or `propose_change` call. Retry each once with the same
arguments. Do NOT edit `pending.jsonl` (hook-owned; hooks clear what succeeds).
Report: "retried n: ok a, failed b". If the server is still down, say results
are safe in the queue.

## 6. Never

- Never edit `learner/changelog.md` (hooks write it), anything in `learner/state/`,
  `.claude/` or `CLAUDE.md`.
- Never call record_result for anything not already recorded (wrap-up records
  nothing new; it only retries the queue).

End with one line: "Saved: <note path>. Next: <first Next item>."
