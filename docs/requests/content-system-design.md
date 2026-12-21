# Requests from Content: System design (2026-12-21)

The System design track (content/tracks/system-design/, 20 lessons, 101 lab steps) is written
and verified: every lab passes setup -> offline -> per step (check fails, reference solution,
check passes) -> final-state pass of all checks, in plain ubuntu:24.04. These are what the
platform and harness need so the labs work as tested.

## Platform core (lab runner and UI)
1. **Per-step `rubric:` on lab steps.** `LabStep` has no `rubric` field yet (only `Lab.Rubric`).
   15 steps use it (design steps in labs 01, 02, 20 and a few in terminal labs): a list of
   strings saying what a strong answer contains. Please add `Rubric []string` to `LabStep`
   and show it after the step's check passes, as a self-review list (not before: it gives
   the answer away).
2. **Env `docker:ubuntu-24.04`, setup online.** Every setup runs
   `apt-get install -y python3 curl sqlite3`, so setup needs the Ubuntu mirror. The container
   must be offline after setup (the runner disconnected the network). No step needs `internet: true`.
3. **Loopback servers inside the lab container.** Checks in labs 03, 04, 05, 10, 11, 12, 15
   start the learner's Python server on 127.0.0.1 ports in the range 18000-18300, call it
   with curl, and stop it. Each lab runs in its own container, so ports do not clash.
   If the runner sets HTTP(S)_PROXY inside lab containers, also set
   `NO_PROXY=localhost,127.0.0.1` (lab 04's driver already bypasses proxies; others use plain curl).
4. **Check timeout.** All checks finished well inside 60 s in testing (`labcheck test` has
   its own 40 s alarm). Keep 60 s.
5. **No `solution:` in these lab.yaml files.** The coordinator asked for reference solutions
   outside the repo (/mnt/project-files/sysdesign-verify/solutions/). So "show solution after
   failed attempts" has nothing to show for this track; hints are the fallback. If you want
   solutions in the app, say so and they can be copied in as `solution:` per step.
6. **Design labs (`kind: design`).** They are checked like terminal labs (files under
   `/lab/answers/` checked by `labcheck num/sections/has`), plus the rubric above. Lab 20
   (mock round) is meant to run with a 45-minute timer in No-AI mode; a timer hook for
   `kind: design` labs would help (`time_limit_minutes` is only on break-fix today).
7. Lab 13 data comes from Python's `random` with a fixed seed (3.12.3 in ubuntu:24.04). If the
   base image's Python changes major version, re-run the lab test; the expected numbers are fixed.

## Harness (builder side)
- The `labcheck` helper is embedded byte-identical in every lab's setup. Canonical copy and a
  sync script: /mnt/project-files/sysdesign-verify/labcheck.py and sync_labcheck.py
  (outside the repo). If the builder Claude Code edits it, it should edit all 20 copies together.
- `labcheck sections` matches heading text by substring ("functional" also matches
  "Non-functional"); labs 01 and 20 add a grep to work around it. Fine as is.
