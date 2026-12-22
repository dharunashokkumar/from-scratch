# OS track writer brief (read all of this first)

Repo: /mnt/project-files/from-scratch (shared, many writers). You write ONLY inside
content/tracks/os/<your lesson folders>. Never touch other folders, never run git there,
never edit track.yaml (it is done). Reference solutions and scratch go in
/mnt/project-files/os-verify/solutions/<NN-lesson-id>/ (outside the repo). Do not call any
mcp__hearthbot__ tool.

## Read first (in this order)
1. docs/CONTRACT.md            exact file format. Must follow.
2. docs/STYLE-EXPLAIN.md       REQUIRED "## 💡 Understand it simply" section (owner's rule).
3. content/tracks/linux/README.md  lab conventions we reuse (envs, setup/check/solution,
   may_pass_early, break-fix fields, quiz order answers).
4. Reference lessons, read every file in them:
   - content/tracks/linux/10-linux-processes-signals/  (terminal lab, best model of the style)
   - content/tracks/linux/06-linux-permissions/         (style reference)
   - content/tracks/dsa/08-dsa-recursion/               (cpp lab: starter main.cpp with TODOs, io, tests)
5. /mnt/project-files/research/interview-trends-2026.md sections 1, 2 and 4 (interview formats:
   No-AI vs AI-pair rounds, India campus placements, product companies).

## The owner's wish (his words): "a massive library", "detailed steps", "detailed cave man
explanations". Audience knows NOTHING and must reach interview-ready. So:
- Plain short English sentences, explain every new word the first time, concrete names and
  numbers (P1 arrives at 0 needs 5 ms; process Ravi PID 4021). No hand-waving, no skipped steps.
- "## 💡 Understand it simply": `🏠 **Real-life picture.**` one everyday analogy (Indian everyday
  life is welcome: railway ticket counter, hostel mess queue, bank token, library register),
  then a `term = thing in the picture (what it does)` list mapping EVERY term; then an options /
  variants table in a code block (name, plain meaning, consequence); then
  `🎬 **What the system does, step by step.**` a code-block trace, left column = event/line/command,
  right column = exact state after it (queues, registers, page table, memory frames, counters).
  Show EVERY round including the one where it stops. End with one "What if ..." line showing the
  classic mistake and its effect. Longer is fine here.
- "## Learn": detailed, 900-1500 words, numbered `###` subsections, numbered walkthroughs,
  worked examples with real output or full hand-worked numbers. For algorithm lessons
  (scheduling, Banker's, page replacement, fits, address translation) include full worked
  traces/tables like a university exam answer, with the formulas (waiting time = turnaround -
  burst, etc.) and a "Common mistakes" list and a short cheat sheet.
- Body sections in this exact order: ## Why it matters, ## Picture, ## 💡 Understand it simply,
  ## Learn, ## Do it, ## Check yourself, ## Interview angle.
- No em dashes (use commas, colons, or brackets). No hype words (seamless, unlock, elevate,
  supercharge, cutting-edge, game-changer, effortless). No emoji except the three markers
  💡 🏠 🎬. English only.
- Accuracy matters more than anything: this is interview prep. Use standard textbook
  definitions (Galvin "Operating System Concepts" conventions) and say where real Linux differs
  (for example Linux CFS/EEVDF instead of textbook priority scheduling, Linux threads are tasks).
  Linux kernel 6.x facts. If unsure, say less, not wrong.

## Files per lesson folder NN-<id>/
- lesson.md: frontmatter id, title, track: os, level, minutes, prerequisites (ONLY ids that
  exist: os-* ids from track.yaml, or existing linux-*/dsa-* ids from content/tracks), skills
  (kebab-case skill ids), interview_modes: [no-ai, ai-pair].
  Levels: 01-04 = 0, 05-11 and 13-14 = 1, 12 and 15-19 = 2, 20 = 2.
- diagram.d2 (required, embedded as ![diagram](diagram.d2) under ## Picture), plus extra
  diagram-<name>.d2 where it helps. Must compile: /mnt/project-files/os-verify/check_d2.sh <dir>
  Keep D2 simple (shapes, connections, labels, sql_table / grid if needed). Diagrams must match
  the text exactly (same names and numbers).
- lab.yaml (see below), quiz.yaml (6-10 questions, mix mcq/short/order, spread correct mcq
  answer positions across indices 0-3, every question has explain), interview.md (5-6 `### Q:`
  each with `**Mode:** no-ai` or `**Mode:** ai-pair`, a strong model answer, `**Follow-ups:**`
  list with short answers in brackets. At least 1-2 ai-pair questions: e.g. "Here is code an AI
  wrote, find the bug" or "use AI to draft X, what do you verify". Include the classic
  Indian-placement questions for the topic.)

## Labs
Pick what fits the topic:
- kind: terminal, env: docker:ubuntu-24.04 (plain ubuntu:24.04 --init, unprivileged, root
  shell, workdir /lab, base image minimal: install tools in setup with
  `apt-get update -qq && apt-get install -y -qq --no-install-recommends <pkgs> >/dev/null`).
  Steps: prompt, hint, check (exit 0 = pass, looks at files/processes, never shell history),
  solution. Steps are cumulative. Answer files like /lab/answer.txt are fine for "find X" steps.
- env docker:ubuntu-24.04-systemd = privileged (--privileged --cgroupns=host). Use only when
  needed (mounts, unshare, cgroups).
- kind: break-fix where natural (setup breaks something, goal, hints list, time_limit_minutes,
  rubric, check, solution).
- kind: cpp, env: cpp:g++-14, compile: "g++ -std=c++20 -O2 -Wall -pthread -o main main.cpp",
  starter: main.cpp (compiles, has clear TODOs, fails at least one test), title, steps (prompt +
  hint, no check), io (exact input/output spec), tests: at least 6 {name, input, expected},
  deterministic output (threads: print only after join; fork: parent prints after waitpid, call
  fflush/std::flush before fork). Write a full reference solution at
  /mnt/project-files/os-verify/solutions/<NN-lesson-id>/solution.cpp.
A lesson may have a cpp lab OR a terminal lab (one lab.yaml). Make labs substantial: 5-8
terminal steps, or 2-4 TODO functions with 6-10 tests including edge cases.

## Verify (all must pass before you finish)
- python3 -I /mnt/project-files/os-verify/run_terminal.py <lesson-dir>   (terminal / break-fix;
  docker is running; each step's check must FAIL before its solution, PASS after, unless the
  step sets may_pass_early: true)
- python3 -I /mnt/project-files/os-verify/run_cpp.py <lesson-dir> <solution.cpp>  (cpp)
- /mnt/project-files/os-verify/check_d2.sh <lesson-dir>
- cd /mnt/project-files/from-scratch && python3 .claude/scripts/content_check.py --track os
  (fix every error and warning in YOUR lessons; ignore lessons owned by others)

## Report back (final message, short)
Per lesson: id, lab kind and steps/tests count, quiz count, interview count, verify results.
Then any facts you were unsure of, and anything a platform would need (special lab needs).
