---
name: lesson-writing
description: Write or edit lesson content under content/tracks/ (lesson.md, especially the required "💡 Understand it simply" section with real-life picture, term mapping, modes table, full step-by-step state trace and what-if line). Use whenever creating, scaffolding, reviewing or fixing a lesson, or accepting a learner proposal that touches lesson text.
---

# Writing lessons (builder side)

The owner wants a **massive library** with **detailed steps** and **detailed,
caveman-simple explanations**. Format rules are in `docs/CONTRACT.md`; the
explanation style is `docs/STYLE-EXPLAIN.md`. This skill turns both into a
checklist. Your own judgment never overrides them.

## Section order (lesson.md body)

```
## Why it matters
## Picture                    ![diagram](diagram.d2)
## 💡 Understand it simply      REQUIRED, see below
## Learn
## Do it                      -> lab.yaml
## Check yourself             -> quiz.yaml
## Interview angle            -> interview.md
```

## "💡 Understand it simply": five required parts

| # | Part | What it must contain |
|---|---|---|
| 1 | heading | exactly `## 💡 Understand it simply` |
| 2 | `🏠 Real-life picture` | ONE everyday analogy (notebook, cupboard, post office, train ticket, kitchen) that covers every moving part; then a mapping list, one line per term: `term = thing in the picture (what it does)` |
| 3 | options table | every mode / flag / variant in an aligned code block: `name   plain meaning   (consequence)` |
| 4 | `🎬 What the program/system does, step by step` | a trace in a code block. Left: the command, line or event. Right: the exact state after it (file contents, variables, memory, packet fields, queue, process table). Show EVERY loop round, including the one where it stops |
| 5 | what-if line | one plain line after the trace: the classic mistake and what it breaks ("Without ios::app in the second open, Ravi and Anu would be erased.") |

Rules:
- Plain short words. Concrete names and numbers (Ravi 85, Anu 92, port 443,
  PID 1234). No "and so on", no "etc.", no skipped steps.
- Longer is fine here: completeness beats brevity in this section only.
  The rest of the lesson stays short.
- The analogy must hold for every term you map. If one term breaks it, pick a
  different picture; don't stretch it.
- The trace must be true: run the code or command (local or in a container)
  and copy the real state. If you could not run it, don't publish the lesson.
- Part 3 may be dropped only if the concept truly has no variants; say so in
  one line instead (the checker warns).
- English only. Emoji only in the three markers (💡 🏠 🎬).

The owner's reference example is in `reference-example.md` next to this file.
Read it before writing your first section in a session; match its depth.

## Patterns for non-code topics

```
networking  trace columns: event              | packet / connection state
            e.g. client sends SYN (seq=100)   | client: SYN-SENT, server: LISTEN
linux       trace columns: command            | file / process / permission state
            e.g. chmod 640 notes.txt          | rw- r-- --- owner=ravi group=dev
dsa         trace columns: step               | array / stack / queue / pointers
            e.g. push 3                       | stack: [5, 3] top=3
db          trace columns: statement          | table rows + lock / txn state
```

## Before you finish

1. `python3 .claude/scripts/content_check.py --changed` must pass (it fails a
   lesson without this section or with missing parts).
2. Ask the `content-reviewer` subagent to read the section against
   `reference-example.md`: does a 15-year-old follow every step?
