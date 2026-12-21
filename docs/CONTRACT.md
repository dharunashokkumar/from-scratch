# from-scratch build contract (v0, 2026-12-21)

Shared rules for every parallel workstream. Change this file only through the coordinator.

## Ownership (one writer per folder)
| Folder | Owner workstream |
|---|---|
| backend/, ui/, cli/, go.mod, go.sum, Makefile, deploy/, .github/ | Platform core |
| CLAUDE.md (root), .claude/, learner-kit/, docs/harness/ | Harness |
| content/tracks/linux/ | Content: Linux |
| content/tracks/dsa/ | Content: DSA (C++) |
| content/tracks/networking/ | Content: Networking |
| docs/CONTRACT.md, README.md | Coordinator |

Need a change in someone else's folder? Write it to docs/requests/<your-workstream>.md and say so in your report.

## Stack
Go 1.26 (module `github.com/dharunashokkumar/from-scratch`), Postgres 17, Go html/template + htmx, D2 for diagrams (rendered to SVG at build; Mermaid allowed), no React/Tailwind/Node frontend. Python only for helper scripts.

## Content format
```
content/tracks/<track>/track.yaml
  id, title, summary, order: [lesson-id, ...], prerequisites: [track-id]
content/tracks/<track>/<NN-lesson-id>/
  lesson.md        YAML frontmatter + body
  diagram.d2       at least one; more as diagram-<name>.d2
  lab.yaml         hands-on steps + checker
  quiz.yaml        questions
  interview.md     interview questions + model answers
```

lesson.md frontmatter:
```yaml
id: linux-permissions          # unique across all tracks, kebab-case
title: File permissions
track: linux
level: 0                       # 0 zero-knowledge ... 3 advanced
minutes: 20
prerequisites: [linux-files]
skills: [chmod, chown, umask]  # skill ids for the learner skills map
interview_modes: [no-ai, ai-pair]
```
Body sections in this order: `## Why it matters`, `## Picture` (embed `![diagram](diagram.d2)`), `## 💡 Understand it simply` (REQUIRED, see docs/STYLE-EXPLAIN.md: real-life picture, term mapping, modes table, step-by-step state trace, what-if line), `## Learn` (short, plain English, assume zero knowledge), `## Do it` (points to lab), `## Check yourself` (points to quiz), `## Interview angle`.

lab.yaml:
```yaml
id: linux-permissions-lab
kind: terminal | cpp | sql | go | design | break-fix
env: docker:ubuntu-24.04        # or local, cpp:g++-14, sqlite
steps:
  - prompt: "Create file notes.txt and make it readable only by you"
    hint: "chmod with octal"
    check: "test $(stat -c %a notes.txt) = 600"   # shell exit 0 = pass
```
For `cpp` labs: `starter: main.cpp`, `tests:` list of `{input, expected}`.
For `break-fix` labs: `setup:` script that breaks something, `goal:`, `check:`.

quiz.yaml:
```yaml
questions:
  - type: mcq | short | order
    q: "..."
    options: [..]        # mcq
    answer: 2            # index, or text for short
    explain: "..."
```

interview.md: `### Q:` headings, each followed by `**Mode:** no-ai|ai-pair`, a model answer, and `**Follow-ups:**` list.

## Learner data (backend owns schema)
Skill levels 0-4: unseen, seen, can explain, can implement, interview-ready.

## Platform MCP tools (learner role) - names fixed
my_state, my_history(query), record_result(lesson_id, kind, score, notes), get_lesson(id), search_lessons(q), propose_change(kind, target, diff_or_content, reason).

## Rules
- English only in content and UI.
- No secrets in repo. No pushes: the coordinator pushes after the user's yes.
- Write files only in your own folders, directly in /mnt/project-files/from-scratch/. Do not run git commands in this shared folder (one checkout, many writers); the coordinator commits. For scratch builds, copy to your own temp dir.
