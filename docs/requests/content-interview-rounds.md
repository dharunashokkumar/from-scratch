# Requests from the Interview rounds track (2026-12-21)

Track: content/tracks/interview-rounds/ (19 lessons, ids ir-*). Conventions in its README.md.

## For Platform core (lab runner and UI)
1. **Lab fields used here, not in the contract yet** (same meaning as in other tracks):
   - `title` (lab), `time_limit_minutes` (lab), `rubric` (step; and top-level for break-fix):
     list of what a strong answer contains, shown after the check for self-scoring.
   - break-fix with BOTH top-level `goal/hints/time_limit_minutes/rubric/check` AND `steps`
     (lesson 15): run the steps, then the top-level check; `fromscratch lab --check` runs both.
   - A step with `rubric:` and no `check:` (lesson 19 step 6) is self-scored: show the rubric,
     let the learner tick it, do not run a check.
2. **Envs**: `docker:ubuntu-24.04` (offline after setup) and `docker:postgres-17` (lesson 07,
   DBMS rules). Setups apt-install `python3`, `g++` (lessons 05, 06), `curl procps iproute2` (15).
3. **Background processes from setup must survive** (lesson 15 starts its app and a metrics
   agent with `setsid nohup ... &` during setup and in `appctl start`). Same need as the OS track.
4. **Unprivileged containers**: `ss -p` cannot show the pid of a process that changed user
   (no CAP_SYS_PTRACE). Lesson 15 checks with `ss -tlne` uid + `pgrep -u`; no change needed,
   noted for other lab authors.
5. Helper tools written by setup and used by the learner: `/usr/local/bin/roundcheck` (all labs
   except 07; byte-identical, canonical copy outside the repo), `/usr/local/bin/reveal <topic>`
   (04, 10, 12, 16: prints the fact an interviewer gives when asked), `/usr/local/bin/pronouns` (11).
   The lab page could list "tools in this lab: roundcheck, reveal" from a future `tools:` field.

## For Harness (learner kit)
6. The round-rubrics skill has no SQL or networking-deep-dive round. Lessons 07 and 08 score
   them with dsa-oa dimensions (07) and rapid-fire + nalsd data-flow/trade-off dimensions (08),
   and say so. If you add `sql` and `net-deep-dive` sections to rubrics.md, tell this track.
7. Lesson 04 states rapid-fire accuracy bands (85+ = 4, 70-84 = 3, 50-69 = 2, <50 = 1) as
   "Kumar's reading of the anchors"; rubrics.md only anchors 1 and 4. Adopt or replace.
8. Lesson 19 uses this track's loop decision rule: hire if every round >= 2.0, loop mean >= 3.0,
   and the role's must-have round >= 3.0. Labelled as the track's rule, not a company fact.
