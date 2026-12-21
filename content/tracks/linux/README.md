# Linux track: authoring and lab conventions

The shared format is in docs/CONTRACT.md. This file adds the Linux-track rules
that the contract leaves open. Builder Claude Code: follow these when you add or
edit a Linux lesson.

## Lessons
- Folder `NN-<id>`, id starts with `linux-`, order in `track.yaml`.
- Levels: 0 = lessons 01-05, 1 = 06-12, 2 = 13-18, 3 = 19-20.
- Plain English, short sentences, picture first. Explain every new word the first
  time. No videos. The owner wants a massive, detailed library: no short notes.
- Every lesson has `## 💡 Understand it simply` right after `## Picture`
  (docs/STYLE-EXPLAIN.md): `🏠 **Real-life picture.**` with a term-to-picture
  list, an options table in a code block, `🎬 **What ... does, step by step.**`
  with a full command -> state trace in a code block (every round, including the
  one that stops), and a closing "What if ..." line. 06-linux-permissions is the
  reference.
- `## Learn` is detailed and step by step (roughly 700-1300 words): numbered
  `###` subsections, numbered walkthroughs, worked examples with real output.
- Every lesson has `diagram.d2` (compiles with d2 0.7) embedded as
  `![diagram](diagram.d2)` under `## Picture`. Extra diagrams are `diagram-<name>.d2`.

## Labs (lab.yaml)
Lab environments:
| env | What it is |
|---|---|
| `docker:ubuntu-24.04` | Plain `ubuntu:24.04`, `--init`, workdir `/lab`, unprivileged. |
| `docker:ubuntu-24.04-systemd` | Ubuntu 24.04 with systemd as PID 1, run `--privileged --cgroupns=host` (needed for systemd, journald, timers, mounts). Workdir `/lab`. |

Rules:
- The learner's shell runs as **root** in a throwaway container, working directory `/lab`.
  Lessons that need a normal user create one in `setup`.
- `setup:` (optional for terminal labs, required for break-fix) runs once as root with
  `bash -e` in `/lab` before the learner starts. It installs packages with apt
  (the base image is minimal: no ps, ip, curl, sudo, man).
- `check:` runs as root with `bash -c` in `/lab`, 60 s timeout. Exit 0 = pass.
  Checks look at files, processes, ports and units, never at shell history or the
  learner's current directory.
- Steps are cumulative: the container keeps its state between steps.
- Every check must still pass in the FINAL state: `fromscratch lab --check` runs all
  checks once, after the learner has done every step. If a later step changes what
  an earlier check looks at, accept both states, or have setup save the original
  facts under /var/lib/lab-check/ (lessons 10, 17).
- The container goes offline after setup. A step that needs the internet (apt,
  downloads) sets `internet: true` (lesson 11).
- Extra fields (not in the contract yet, requested in docs/requests/content-linux.md):
  - `solution:` per step (and top-level for break-fix): a reference fix. Shown after
    failed attempts and used by the test runner.
  - break-fix: `goal`, `hints` (list, revealed one at a time), `time_limit_minutes`,
    `rubric` (what an interviewer scores), `check`, `solution`.
  - `may_pass_early: true` on a step whose check can pass before the learner acts.
- quiz `order` questions: `answer` is the list of option indices in the right order.

## Test
Every lab passes this loop in Docker: setup -> check fails -> solution -> check passes.
