# DBMS / SQL track: authoring and lab conventions

The shared format is in docs/CONTRACT.md and the explanation style in
docs/STYLE-EXPLAIN.md. This file adds the DBMS-track rules. Builder Claude
Code: follow these when you add or edit a DBMS lesson.

## Lessons
- Folder `NN-<id>`, id starts with `dbms-`, order in `track.yaml`.
- Levels: 0 = lessons 01-05, 1 = 06-11, 2 = 12-18, 3 = 19-21.
- Plain English, short sentences, picture first. Explain every new word the first
  time. The owner wants a massive, detailed library: no short notes.
- One running example world across the track so the learner never has to
  re-learn the data: a small shop with customers Ravi, Anu, Kumar, Priya and
  Meena, products, orders and order_items; a bank with accounts for money
  examples; a school with students and marks for the first lessons.
- Every lesson has `## 💡 Understand it simply` right after `## Picture`:
  `🏠 **Real-life picture.**` with a `term = thing in the picture (what it does)`
  list, an options table in a code block, `🎬 **What the database does, step by step.**`
  with a full statement -> state trace in a code block (show the table contents
  or the rows flowing after each step; show every round of a loop or every row
  the engine looks at, including the one where it stops), and a closing
  "What if ..." line with the classic mistake and its effect.
  06-dbms-joins is the reference.
- `## Learn` is detailed and step by step (roughly 900-1500 words): numbered
  `###` subsections, numbered walkthroughs, worked examples with real psql output
  copied from PostgreSQL 17.
- Every lesson has `diagram.d2` (compiles with d2 0.7) embedded as
  `![diagram](diagram.d2)` under `## Picture`. Extra diagrams are `diagram-<name>.d2`.
- `interview.md`: 4-6 questions, at least one `ai-pair` (review an AI's SQL or
  schema), model answers with the real reasoning, follow-ups.
- `quiz.yaml`: 7-10 questions, mixed mcq/short/order, answers spread over the
  option positions.

## Labs (lab.yaml)
Environment `docker:postgres-17`:
```
docker run -d -e POSTGRES_HOST_AUTH_METHOD=trust -e POSTGRES_DB=lab postgres:17 \
  -c shared_preload_libraries=pg_stat_statements -c logging_collector=on -c log_lock_waits=on
```
- Wait for the image's init to finish ("init process complete" in docker logs),
  then `mkdir -p /lab`.
- The learner's shell is **root bash inside the container**, cwd `/lab`, with
  `PGUSER=postgres PGDATABASE=lab`, so typing `psql` opens database `lab` as the
  superuser. Server logs are in `$PGDATA/log/` (logging_collector).
- Never restart the main server: it is PID 1 and the container would stop.
  Use `SELECT pg_reload_conf()` for settings that allow it. A second cluster
  (a replica) may be started with `pg_ctl` on port 5433. Use `pg_basebackup -c fast`,
  or it can wait minutes for a checkpoint.
- `setup:` runs once as root with `bash -e` in `/lab` (umask 022). SQL goes in
  through `psql -v ON_ERROR_STOP=1 <<'SQL' ... SQL`.
- `check:` runs as root with `bash -c` in `/lab`, same env, 60 s timeout. Exit 0 = pass.
  Steps are cumulative.
- **Query answers are saved as views.** A step that asks for a query says
  "save it as view `q_name`" and the learner runs
  `CREATE OR REPLACE VIEW q_name AS <query>;`. The check reads the view and
  compares it with the expected rows written out literally, for example:
  `test "$(psql -tAXc "SELECT string_agg(name||':'||total, ',') FROM q_totals")" = "Anu:3,Ravi:2"`.
  Never put the answer query in the check: the repo is public.
- Concurrency labs (isolation, locking, deadlock) keep the logic in a SQL
  function the learner fixes with `CREATE OR REPLACE FUNCTION`, and the check
  runs two `psql` sessions at once in the background.
- break-fix labs: `setup`, `goal`, `hints` (list, revealed one at a time),
  `time_limit_minutes`, `rubric`, `check`.
- Reference solutions are NOT in the repo (it is public). They live in
  /mnt/project-files/dbms-verify/solutions/<lesson-folder>.yaml
  (`steps:` list for sql labs, `solution:` for break-fix).

## Test
`python3 /mnt/project-files/dbms-verify/run_lab.py content/tracks/dbms/*/` runs
every lab in a fresh container: setup -> check fails -> solution -> check passes.
`python3 .claude/scripts/content_check.py --track dbms` must report zero errors.
