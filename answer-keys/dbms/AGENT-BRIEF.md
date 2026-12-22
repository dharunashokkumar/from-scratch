# Brief: write DBMS / SQL lessons for the from-scratch learning platform

You are writing part of the DBMS/SQL track of "from-scratch", a free learning and
interview-prep site for people who start from zero and aim at backend / DevOps /
cloud interviews. The site owner's rule: a MASSIVE library with DETAILED step-by-step
explanations and DETAILED "caveman" explanations. Short notes are a failure.

## Read these first (all under /mnt/project-files/from-scratch/)
1. docs/CONTRACT.md - file format of a lesson (frontmatter, section order, lab/quiz/interview format).
2. docs/STYLE-EXPLAIN.md - the required "## 💡 Understand it simply" section, with the owner's own example.
3. content/tracks/dbms/README.md - DBMS-track rules (data world, lab env, views for answers, levels).
4. content/tracks/dbms/track.yaml - the 21 lesson ids in order (use them for prerequisites).
5. content/tracks/dbms/06-dbms-joins/ - the finished REFERENCE lesson. Match its depth, tone,
   structure and file shapes exactly: lesson.md, lab.yaml, quiz.yaml, interview.md, diagram.d2,
   and its reference solution /mnt/project-files/dbms-verify/solutions/06-dbms-joins.yaml.
6. content/tracks/linux/06-linux-permissions/lesson.md - another finished lesson in the same style.

## What you write (only these paths; touch nothing else in the repo)
- content/tracks/dbms/<NN-lesson-id>/ for each lesson assigned to you:
  lesson.md, diagram.d2 (more diagrams allowed as diagram-<name>.d2, embedded in lesson.md),
  lab.yaml, quiz.yaml, interview.md.
- /mnt/project-files/dbms-verify/solutions/<NN-lesson-id>.yaml - reference solution
  (`steps:` list, one bash string per lab step, for sql labs; `solution:` for break-fix).
  Solutions must NOT go in the repo: the repo is public.
- Do not run git. Do not edit track.yaml, README.md, other lessons, or anything outside your folders.
- Do not call any mcp__hearthbot__ tool. Your final message is a report to the session that started you.

## lesson.md requirements
- Frontmatter: id, title, track: dbms, level (README: 01-05 -> 0, 06-11 -> 1, 12-18 -> 2,
  19-21 -> 3), minutes, prerequisites (lesson ids from track.yaml, earlier lessons only; lesson 01 has []),
  skills (kebab-case), interview_modes: [no-ai, ai-pair].
- Sections exactly in this order: `## Why it matters`, `## Picture` (with `![diagram](diagram.d2)`),
  `## 💡 Understand it simply`, `## Learn`, `## Do it`, `## Check yourself`, `## Interview angle`.
- Understand it simply (aim 500-900 words): `🏠 **Real-life picture.**` one everyday analogy
  (shop registers, library cards, bank passbook, railway reservation chart, school marks register...)
  that maps every moving part, then a list of `term = thing in the picture (what it does)` lines;
  an options/variants table in a code block (name, plain meaning, consequence);
  `🎬 **What the database does, step by step.**` with a trace in a code block: left column the
  statement or event, right column the exact state after it (table contents, rows flowing, locks held,
  versions of a row, pages visited). Show EVERY round / every row the engine looks at, including
  the round where it stops. End the section with one "What if ..." line: the classic mistake and its effect.
- Learn (aim 900-1500 words): numbered `### 1. ...` subsections, numbered walkthroughs, worked
  examples with REAL psql output copied from PostgreSQL 17 (run it, do not invent output).
  Explain every new word the first time. Short plain sentences. Concrete names and numbers
  (Ravi, Anu, Kumar, Priya, Meena; order 101; balance 500).
- Do it / Check yourself / Interview angle: short paragraphs like the reference.
- English only. Never guess anyone's gender: no he/she for Ravi, Anu etc.; use the name or "they".
- No emoji anywhere except the required 💡 🏠 🎬 markers.

## Labs (lab.yaml) - kind: sql (or break-fix where assigned), env: docker:postgres-17
- The learner is root bash inside a postgres:17 container, cwd /lab, PGUSER=postgres
  PGDATABASE=lab, so `psql` opens the lab database as superuser. Server logs: $PGDATA/log/.
  pg_stat_statements is preloaded (CREATE EXTENSION pg_stat_statements works). Never restart the
  main server (PID 1). A second cluster on port 5433 started with pg_ctl as user postgres works
  (tested: pg_basebackup -h 127.0.0.1 -R -X stream, then pg_ctl -o "-p 5433" start).
- `setup:` bash -e as root in /lab; feed SQL with `psql -v ON_ERROR_STOP=1 -q <<'SQL' ... SQL`.
- 5-7 steps per sql lab, from easy to interview level. Each step: prompt (precise: say the exact
  view/table/column names the checker reads), hint (concrete), check (bash, exit 0 = pass, 60 s max).
- Query answers: the learner saves them as views: `CREATE OR REPLACE VIEW q_name AS ...;`.
  Checks compare literal expected rows, order-independent where order is not the point, e.g.
  `test "$(psql -tAXc "SELECT string_agg(name||':'||n, ',' ORDER BY name) FROM q_counts")" = "Anu:1,Ravi:2"`.
  NEVER put the answer query inside a check.
- DDL/DML steps: check the resulting state (catalog queries on information_schema / pg_indexes /
  pg_constraint, row values, that a bad insert now fails, EXPLAIN output contains "Index Scan", etc.).
- Concurrency (isolation, locks, deadlocks): put the logic in a SQL/plpgsql function created in
  setup; the learner fixes it with CREATE OR REPLACE FUNCTION; the check runs two psql sessions in
  the background (`psql ... & psql ... & wait`), using pg_sleep to force the bad interleaving, and
  must be deterministic and finish well under 60 s.
- Every check must FAIL right after setup and PASS after your solution. Verify with the runner.
- break-fix labs: top-level `setup`, `goal`, `hints` (list), `time_limit_minutes`, `rubric` (list),
  `check`; solution file has `solution:`.
- Extra lab fields the platform does not support yet: list them in your final report (do not edit
  docs/requests yourself).

## quiz.yaml and interview.md
- quiz: 8-10 questions, mix of mcq / short / order (order answer = list of option indices),
  spread correct mcq answers over positions 0-3, every question has `explain`.
- interview: 5-6 `### Q:` blocks, each with `**Mode:** no-ai` or `**Mode:** ai-pair`, a strong model
  answer (the real reasoning, SQL where useful), and `**Follow-ups:**` list. At least one ai-pair
  question that reviews an AI's SQL, schema or advice and finds the real problems.

## Diagrams
- d2 is at ~/go/bin/d2 (v0.7.1). Compile every .d2: `~/go/bin/d2 file.d2 /tmp/x.svg`.
- Do not use d2 reserved words as keys (left, right, top, width, height, label, shape, style, near,
  direction, icon, class, link, tooltip...). Prefix keys (k_left). `shape: sql_table` is nice for tables.

## Tools and verification (all must pass before you report)
- Docker daemon is running. Image postgres:17 is pulled. For experiments start your own container
  with a unique name, e.g.
  `docker run -d --name exp-<yourname> -e POSTGRES_HOST_AUTH_METHOD=trust -e POSTGRES_DB=lab postgres:17`
  then `docker exec -i -e PGUSER=postgres -e PGDATABASE=lab exp-<yourname> psql`. Remove only your own containers.
- Lab runner: `python3 /mnt/project-files/dbms-verify/run_lab.py <lesson dirs...>` -> PASS for each.
- Validator: `cd /mnt/project-files/from-scratch && python3 .claude/scripts/content_check.py --track dbms`
  -> zero errors for your lessons (warnings about lessons other people have not written yet are fine;
  fix every other warning in your files).
- Compile every diagram with d2.
- Word counts: Understand it simply >= 450 words, Learn >= 900 words (check with a quick script).

## Final report (your last message)
Per lesson: folder name, Learn/Understand word counts, lab steps, runner PASS/FAIL, validator result,
d2 compile result, and anything unverified or any platform field you needed. Keep it short.
