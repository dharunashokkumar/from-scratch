---
description: Scaffold a new content track (track.yaml + first lesson with all 5 files) following docs/CONTRACT.md
argument-hint: <track-id> "<title>"
allowed-tools: Read Grep Glob Bash(python3 .claude/scripts/*) Bash(d2 *)
---
New track: **$ARGUMENTS**

## 0. Ownership check first
`docs/CONTRACT.md` gives each existing track folder an owner workstream (linux, dsa, networking...).
Only scaffold a track that **has no owner yet**, or when the owner of this repo says so in this
session. Otherwise write the request to `docs/requests/harness.md` and stop.
Also stop if `content/tracks/<track-id>/` already exists.

## 1. Plan (show it, 10 lines max)
- Track id (kebab-case), title, one-paragraph summary, prerequisite tracks.
- Lesson list in order: 8-25 lesson ids, prefixed with a short track tag (`k8s-pods`, `net-dns`),
  from zero knowledge to interview-ready, ending with a break-fix / incident or mock-style lesson.
- Which interview modes apply (no-ai, ai-pair).

## 2. Write `content/tracks/<id>/track.yaml`
```yaml
id: <id>
title: <title>
summary: >-
  ...
order: [<id>-first-lesson, ...]
prerequisites: []
```

## 3. First lesson `content/tracks/<id>/01-<lesson-id>/`
Write the **diagram first**, then the text that explains it.
1. `diagram.d2`: the one picture that carries the idea. Check it compiles: `d2 diagram.d2 /tmp/x.svg`
   (skip if d2 is not installed).
2. `lesson.md`: frontmatter `id, title, track, level (0 for a first lesson), minutes,
   prerequisites: [], skills: [...], interview_modes: [...]`, then exactly these sections:
   `## Why it matters`, `## Picture` (with `![diagram](diagram.d2)`), `## 💡 Understand it simply`
   (required; follow the `lesson-writing` skill and its reference example), `## Learn` (plain English,
   zero knowledge), `## Do it`, `## Check yourself`, `## Interview angle`.
3. `lab.yaml`: `id: <lesson-id>-lab`, `kind` (terminal|cpp|sql|go|design|break-fix), `env`,
   `steps` with `prompt`, `hint`, `check` (shell, exit 0 = pass). cpp: `starter` + `tests`.
4. `quiz.yaml`: 5-8 questions, `type` mcq|short|order, `q`, `options`, `answer`, `explain`.
5. `interview.md`: 3-6 `### Q:` blocks, each with `**Mode:**`, a model answer, `**Follow-ups:**` list.

English only. No secrets, no real personal data.

## 4. Check
`python3 .claude/scripts/content_check.py --track <id>` must show 0 errors (warnings for planned
lessons without folders are expected). Then ask the `content-reviewer` subagent on the new lesson.

## 5. Report
Tree of files created, check result, reviewer verdict, and the request line for CONTRACT.md
ownership (`content/tracks/<id>/ | Content: <name>`) for the coordinator to add.
