---
description: Find your weakest spots on the current track (low levels, failed checks, misconceptions, due rechecks, repeated misses) and plan what to do next
argument-hint: "[track]  (default: track in learner/now.md)"
allowed-tools: Read Grep Glob Edit Bash(date *) mcp__fromscratch__my_state mcp__fromscratch__my_history mcp__fromscratch__search_lessons
---

# /review-gaps $ARGUMENTS

Goal: a short ranked list of gaps and a plan of concrete commands. Read by grep;
do not dump whole files into the chat.

## 1. Collect

track = `$0` or the `track:` line of `learner/now.md`. today = `date +%F`.

1. **Low levels**: skills on this track with `level <= 2`
   (from `learner/skills-map.yaml`).
2. **Failed evidence**: evidence items with `score < 70` in the last 30 days.
3. **Due rechecks**: `next_check <= today`.
4. **Misconceptions**: `grep "\[misconception\]" learner/memory.md` matching the
   track's skills or topics; note ones marked `(again ...)`.
5. **Repeated misses**: `my_history("wrong <track>")` and `my_history("mock")`;
   anything wrong twice or more.
6. **Server view**: `my_state` once per session; where its level is lower than
   the local file, the lower level counts (say so).
7. **Prerequisites**: a level <= 1 skill that is a prerequisite of the lesson in
   `now.md` (via `search_lessons` / lesson frontmatter) jumps to the top.

## 2. Rank

Score each gap, highest first:
- +3 prerequisite of the current lesson
- +3 repeated miss (2+), +2 misconception still open
- +2 due recheck, +1 per week overdue (max +3)
- +1 if the interview target in `learner/profile/preferences.md` needs it
  (e.g. dsa skills for TCS NQT / Flipkart OA, troubleshooting for SRE)
- +1 level 0-1, +0 level 2

## 3. Output

```
Gaps on <track> (<today>)
#  skill            lvl  why                              do
1  umask            1    prereq of linux-permissions;    /teach linux-umask
                         misconception x2
2  tcp-handshake    2    recheck overdue 6 days           /quiz-me tcp-handshake 5
3  ...                                                    /make-lab <skill>
```
Max 8 rows. Then a plan for the next session (<= 60 min): 2-3 commands in
order, with rough minutes. If the list is empty: say so and suggest a
`/mock-interview` round that matches their target.

## 4. Offer to update now.md

Ask: "Put these as Next in learner/now.md?" On yes, replace the `## Next` list
in `learner/now.md` with the top 3 commands (max 3 items), keep all other
headings, and update `## Updated` to `<today> by /review-gaps`. Nothing else is
changed. Do not record a result (this is planning, not a check).
