---
description: Recap this session, today, this week or a date - what you did, results, progress bars per track, and the next 3 steps
argument-hint: "[today | week | YYYY-MM-DD]  (default: this session)"
allowed-tools: Read Grep Glob Bash(date *) mcp__fromscratch__my_state
---

# /recap $ARGUMENTS

Read-only. Search, do not load whole files: `learner/changelog.md` and
`learner/sessions/` can be long.

## 1. Range

- empty -> this session: the conversation so far + this session's note if it
  exists (path from the SessionStart snapshot line "This session's note: ...").
- `today` -> date prefix `date +%F`.
- `week` -> the last 7 date prefixes (`date -d "-N day" +%F`, N = 0..6).
- `YYYY-MM-DD` -> that date only.

## 2. Gather (grep only)

- Results: `grep -E "^<date>" learner/changelog.md` for each date in range
  (lines like `... result quiz linux-permissions score=80`).
- Sessions: Glob `learner/sessions/<date>-*.md`; for each,
  `grep -m1 "^summary:"` and the `## Got wrong` lines (`grep -A3 "^## Got wrong"`).
- Mocks: Glob `mocks/<date>-*.md`; `grep -A2 "^Overall"` in each.
- Progress: `learner/skills-map.yaml` (this one you may read whole if < 400 lines;
  else grep `track:` and `level:` pairs). Optionally `my_state` for the server's
  view (lower level wins if they differ; mention it).

## 3. Output

```
Recap: <range>
Did:      <3-6 bullets, newest first, from summaries>
Results:  <kind  ref  score> table (max 10 rows; "+N more" if longer)
Got wrong: <max 3, with skill ids>

Progress (level sum / max per track)
linux       [#########-----------]  45%  L4 0 | L3 3 | L2 6 | L1 4 | L0 7
dsa         [####----------------]  20%  ...
networking  [--------------------]   0%  ...

Next:
1. <concrete command, e.g. /quiz-me gaps>
2. ...
3. ...
```

Bar: 20 chars, filled = round(20 * sum(levels) / (4 * skills on track)).
Only tracks that appear in skills-map.

Next 3 steps, in this order of priority: an overdue recheck (`next_check <
today`), the first item of `## Next` in `learner/now.md`, a lab or mock for a
skill at level 2-3. Each is a runnable command.

## 4. Do not

- Do not edit any file. Offer `/wrap-up` if this session has unrecorded work,
  and `/review-gaps` if Got wrong is long.
