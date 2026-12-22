# Handoff (2026-12-22)

What exists, how it runs, and what is still open. Rules for working on it: `CLAUDE.md`.

## Live

https://learn.dharun.dev, open sign-up. `/healthz` shows the running version. Releases are built with
`deploy/package.sh vX.Y.Z` and installed blue-green with a health check and an automatic way back; the
scripts for the server are in the homelab repo (`pve/learn/`).

```
learner's browser ----> server (Go + Postgres) <---- learner's own Claude Code
  map, parts, XP,         lessons, results,           fromscratch agent: interview, plan,
  streak, review          own plan per learner        own lessons, daily look (read-only)
```

No AI runs on the server and nothing is paid by it.

## In the repo

- **Platform:** `backend/`, `ui/` (learning map, small parts with exercises, XP, streak, review, no leaderboard).
- **Claude Code as coach:** `backend/internal/coach`, page `/plan`; design in `docs/harness/DESIGN.md`.
  Learners without Claude Code answer three fixed questions instead.
- **CLI:** `cli/`: `login`, `init`, `agent`, `state`, `admin`.
- **Content:** `content/tracks/`, paths in `content/paths.yaml`. Format: `docs/CONTRACT.md`,
  `docs/STYLE-EXPLAIN.md`, exercises: `docs/requests/platform-v2.md` section 3.
- **Answer keys:** `answer-keys/`, one folder per track.

## Still open

1. **Exercises:** tracks without `practice.yaml` still learn from cards and the quiz only: dsa, go-backend,
   interview-rounds, kubernetes, networking, os, system-design, a few lessons in aptitude and dbms.
   List them: `python3 .claude/scripts/practice_check.py <track> --require`.
2. **DSA lessons that print lab answers:** 08, 10, 12, 13, 14, 15, 17. Decide per lesson: take the function
   out like in 20, or change what the lab asks for.
3. **Never tried with real accounts:** the connector from claude.ai, and the whole coach chain with a real
   Claude Code reading a learner's progress. `docs/harness/TEST-CHECKLIST.md`.
4. **Reminders** are shown on the site only. E-mail needs a mail service.
