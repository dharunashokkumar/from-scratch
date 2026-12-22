# Handoff (2026-12-22)

The Claude Duet build sessions stop here. From now on the repo is worked on by hand (with your local Claude Code in VS Code). This file says what exists, what was checked, and what is still open.

## What is in the repo

- **Platform:** Go backend + Postgres + htmx UI (`backend/`, `ui/`), the `fromscratch` CLI (`cli/`: `login` with device code, `init` learner workspace, `agent` for "Explain deeper" via local `claude -p`), lab runner with envs incl. docker:dind, go, go-pg, cloud-sim (offline AWS via moto), k3s.
- **Builder harness:** `CLAUDE.md`, `.claude/` (commands /new-feature, /migrate, /ui-review, /release, /add-track, /content-check, /review-proposals; read-only reviewer agents; hooks). Pushing to main from the harness is blocked. Design: `docs/harness/DESIGN.md`.
- **Learner kit:** `learner-kit/` (tutor files under different names so the builder never loads them): /teach, /explain-deeper, /quiz-me, /mock-interview, /review-gaps, /wrap-up.
- **Content:** 12 tracks, about 245 lessons, in `content/tracks/`: linux, dsa (C++), networking, os, dbms, docker, system-design, go-backend, cloud, aptitude, kubernetes, interview-rounds. Format rules: `docs/CONTRACT.md`. Explanation style (required "Understand it simply" section): `docs/STYLE-EXPLAIN.md`. UI rules and the no-AI-slop research: `docs/requests/ui-design.md`.

## What was checked

- Every track's validator: 0 errors, and every `.d2` file compiles. Every lab passed against its answer key when written (DBMS on real PostgreSQL 17, Kubernetes on real k3s, Cloud on the offline AWS sim).
- All 19 Go test packages pass with `-race` on a real Postgres 17. Slop checker finds nothing.
- `make run` builds the image and starts healthy. A 59-check browser run (Chromium) passes against it and against a local server: register, quiz, error notices, device login, `init`, `agent`, live tutor output, a practice set that survives a server restart, and 12 pages at 1280 and 390 px. The agent ran a stand-in for `claude`, not the real one.
- Aptitude answers are stored as hashes. Lab answer keys are in `answer-keys/` (one folder per track), added on purpose so you have everything.

## Closed on 2026-12-22

| Item | Branch |
|---|---|
| CI was red on every push: `answer-keys/` broke `./...`, a test race, and `.gitignore` had swallowed `learner-kit/learner/`, so `fromscratch init` failed | `fix/green-ci` |
| Practice attempts live in Postgres (migration 0002) | `feat/persist-practice` |
| Real htmx 2.0.11 + SSE extension | `feat/htmx` |
| DSA 20 no longer prints the lab answers | `content/dsa-20-dp` |
| UI: diagram fonts blocked by the CSP, header, favicon, and the defects from the first design review | `fix/ui-rendering` |
| Nested `CLAUDE.md` files, migration paths, optional lab fields in CONTRACT.md | `docs/handoff-complete` (contains all of the above) |

The seed files in `learner-kit/learner/` were never committed, so they were rebuilt from `docs/harness/DESIGN.md` 2.2. Read them once.

## Still open (needs you)

1. **Live harness test:** needs a real Claude login. Run `docs/harness/TEST-CHECKLIST.md` on your machine.
2. **Deploy:** set `FS_SECRET` (`openssl rand -hex 32`) and the DB settings (`deploy/env.example`). Migration 0002 runs by itself on start and only adds a table.
3. **More DSA lessons print lab answers:** 08, 10, 12, 13, 14, 15 and 17 show the full body of at least one function the lab asks for (12 shows all six). Decide per lesson: remove it like in 20, or change the lab function.
4. **Wide diagrams:** half of the 323 diagrams are wider than 1,900 px, so they scroll sideways, most of all on phones. `direction: down` in the `.d2` file fixes one at a time.
5. **Small things:** 21 lessons still say "the quiz in quiz.yaml", which means nothing on the website.

## Where to start

`make` targets are in the `Makefile`. Read `CLAUDE.md` first; it is the builder's rulebook.
