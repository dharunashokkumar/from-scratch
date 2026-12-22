# Handoff (2026-12-22)

The Claude Duet build sessions stop here. From now on the repo is worked on by hand (with your local Claude Code in VS Code). This file says what exists, what was checked, and what is still open.

## What is in the repo

- **Platform:** Go backend + Postgres + htmx UI (`backend/`, `ui/`), the `fromscratch` CLI (`cli/`: `login` with device code, `init` learner workspace, `agent` for "Explain deeper" via local `claude -p`), lab runner with envs incl. docker:dind, go, go-pg, cloud-sim (offline AWS via moto), k3s.
- **Builder harness:** `CLAUDE.md`, `.claude/` (commands /new-feature, /migrate, /ui-review, /release, /add-track, /content-check, /review-proposals; read-only reviewer agents; hooks). Pushing to main from the harness is blocked. Design: `docs/harness/DESIGN.md`.
- **Learner kit:** `learner-kit/` (tutor files under different names so the builder never loads them): /teach, /explain-deeper, /quiz-me, /mock-interview, /review-gaps, /wrap-up.
- **Content:** 12 tracks, about 245 lessons, in `content/tracks/`: linux, dsa (C++), networking, os, dbms, docker, system-design, go-backend, cloud, aptitude, kubernetes, interview-rounds. Format rules: `docs/CONTRACT.md`. Explanation style (required "Understand it simply" section): `docs/STYLE-EXPLAIN.md`. UI rules and the no-AI-slop research: `docs/requests/ui-design.md`.

## What was checked

- Every track's validator: 0 errors. Every lab passed against its answer key when written (DBMS on real PostgreSQL 17, Kubernetes on real k3s, Cloud on the offline AWS sim).
- All 18 Go test packages pass on a real Postgres. Slop checker finds nothing.
- Aptitude answers are stored as hashes. Lab answer keys are NOT in this repo (they stayed in the build workspace and are not part of the handoff).

## Not checked / still open

1. **Live harness test:** needs a real Claude login. Run `docs/harness/TEST-CHECKLIST.md` on your machine.
2. **UI screenshots + fresh-eyes design review:** never ran (no headless browser was allowed). Run `/ui-review` locally.
3. **DSA lesson 20 (DP):** the Learn part shows full code for all four lab functions, so learners can copy the answers. Suggested fix: keep only the idea and the dry run.
4. **Aptitude practice attempts** are lost when the server restarts (kept in memory). Persist them in Postgres.
5. **htmx:** `ui/static` has a stub `app.js`; drop in the real htmx file.
6. **Nested CLAUDE.md files:** texts are in `docs/harness/nested/` but not placed into their folders yet.
7. **Docker image:** the last build step and `make run` were not verified end to end.
8. **Deploy:** set `FS_SECRET` (and the DB settings) when you deploy.
9. **README** still says Kubernetes, Cloud, Go backend, Aptitude and Interview rounds are "on the way"; they are written now.

## Where to start

`make` targets are in the `Makefile`. Read `CLAUDE.md` first; it is the builder's rulebook.
