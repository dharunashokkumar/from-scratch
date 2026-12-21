# System design track: authoring and lab conventions

The shared format is in docs/CONTRACT.md and the explanation style in
docs/STYLE-EXPLAIN.md. This file adds the rules for this track. Builder Claude
Code: follow these when you add or edit a system design lesson.

## Who it is for
A learner who finished Linux, Networking, DBMS and Docker and has never done a
system design round. Goal: backend / DevOps / SRE interviews at Indian product
companies and big tech (including Google-style NALSD rounds with real numbers).

## Lessons
- Folder `NN-<id>`, id starts with `sd-`, order in `track.yaml`.
- Levels: 0 = lessons 01-03, 1 = 04-08, 2 = 09-14, 3 = 15-20.
- Plain English, short sentences, picture first. Explain every new word the first
  time. No videos. The owner wants a massive, detailed library: no short notes.
- Every lesson has `## 💡 Understand it simply` right after `## Picture`
  (docs/STYLE-EXPLAIN.md): `🏠 **Real-life picture.**` with a term-to-picture list
  (`- term = thing in the picture (what it does)`), an options table in a code
  block, `🎬 **What the system does, step by step.**` with a full trace of one
  request or data flow in a code block (left: the event, right: the exact state
  after it: cache contents, queue, counters, replica versions...; every round,
  including the one where it stops), and a closing "What if ..." line.
  06-sd-caching is the reference lesson.
- `## Learn` is long and step by step (roughly 1200-2000 words): numbered `###`
  subsections, numbered walkthroughs, worked examples with real numbers, and the
  trade-off table an interviewer expects. Use the same cast across the track:
  Ravi's food-delivery app **TiffinBox** (Bengaluru, 2 million users), Anu's
  notes API, Kumar on the SRE team. Indian context where it helps (UPI, IPL
  traffic spikes, Diwali sales), but the numbers must be real-world plausible.
- Every number you state as a fact (latency, limits, defaults) must be correct;
  label estimates as estimates.
- Every lesson has `diagram.d2` (compiles with d2 0.7) embedded as
  `![diagram](diagram.d2)` under `## Picture`. Extra diagrams are `diagram-<name>.d2`.
- `interview.md` has at least one `ai-pair` question: review or fix an AI-made
  design or code (catch the flaw, say how you verified it), next to the `no-ai` ones.
- Quiz: 6-8 questions, mixed types, MCQ correct answers spread over positions 0-3.

## Labs (lab.yaml)
All labs use `env: docker:ubuntu-24.04` (plain `ubuntu:24.04`, `--init`, root,
workdir `/lab`, offline after setup). Two kinds:

| kind | What the learner does | How it is checked |
|---|---|---|
| `terminal` | Writes small Python 3 (stdlib only) pieces: a cache, a limiter, a ring, a server | Hidden tests in `/var/lib/lab-check/` run with `labcheck test` |
| `design` | Writes estimates and design notes into files under `/lab/answers/` | `labcheck num` (number within a tolerance), `labcheck sections`, `labcheck has`, plus a `rubric` list per step for self-scoring |

Rules:
- `setup:` starts with the standard preamble: apt-installs `python3 curl sqlite3`
  (setup is online; the container goes offline after it), creates
  `/var/lib/lab-check` and `/lab/tests`, and writes the `labcheck` helper to
  `/usr/local/bin/labcheck` with a `<<'LABCHECK'` heredoc. The helper text must be
  byte-identical in every lab (the canonical copy and a sync script live outside
  the repo in /mnt/project-files/sysdesign-verify/).
- Setup writes starter files into `/lab` (functions that raise
  `NotImplementedError`), hidden tests into `/var/lib/lab-check/`, and a visible
  copy of the same tests into `/lab/tests/` so the learner can run
  `labcheck test tests/test_x.py step1` before asking for a check.
- Code under test uses an injected clock (`now=` argument or a `clock` callable)
  and never really sleeps, so tests are fast and deterministic.
- `check:` runs as root with `bash -c` in `/lab`, 60 s timeout. Exit 0 = pass.
  Checks read files and run hidden tests; a check that needs a server starts the
  learner's code itself on a private port (18000-18300) and stops it again. Longer
  server checks live in a driver script `/var/lib/lab-check/check_*.sh` (or a Python test
  that starts the server), with a visible copy in `/lab/tests/`.
- Rules like "the minutes add up to 45" may use a short `python3 -c` check.
- Steps are cumulative and every check must still pass in the FINAL state
  (`fromscratch lab --check` runs them all at the end). Later steps add new
  functions; they never change what an earlier test expects.
- Every step has a `hint:`. Design steps also have `rubric:` (list of what a strong
  answer contains; requested in docs/requests/content-system-design.md).
- Reference solutions are NOT in the repo. They live in
  /mnt/project-files/sysdesign-verify/solutions/<lesson-folder>.yaml.

## Test
Every lab passes this loop in Docker (run_lab.py in sysdesign-verify): setup ->
offline -> for each step: check fails -> reference solution -> check passes ->
final-state pass where every check runs again.
