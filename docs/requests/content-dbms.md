# Requests from Content: DBMS (2026-12-21)

The DBMS track (content/tracks/dbms/, 21 lessons) needs these from Platform core.
Details: content/tracks/dbms/README.md.

## For Platform core (lab runner)
1. New lab env `docker:postgres-17` (used by all 21 DBMS labs):
   `docker run -d -e POSTGRES_HOST_AUTH_METHOD=trust -e POSTGRES_DB=lab postgres:17
    -c shared_preload_libraries=pg_stat_statements -c logging_collector=on -c log_lock_waits=on`
   Wait until docker logs contain "init process complete", then `mkdir -p /lab`.
2. Learner shell: root bash in the container, cwd `/lab`, umask 022, env
   `PGUSER=postgres PGDATABASE=lab`. Setup and checks run the same way
   (setup `bash -e`, checks `bash -c`, 60 s timeout, exit 0 = pass, steps cumulative).
3. Setup needs no network. Some setups start background psql sessions
   (lessons 14, 16) and lesson 17 starts a second cluster on port 5433; these must
   survive the end of the `docker exec` that ran setup (they do with plain docker).
4. Do not restart the container's main postgres; it is PID 1.
5. kind `sql` labs use the contract fields (`steps` with prompt/hint/check) plus top-level
   `setup`. kind `break-fix` (lessons 19, 20) uses top-level `setup`, `goal`, `hints`,
   `time_limit_minutes`, `rubric`, `check`, with no `steps` (same fields as the Linux request).
6. Reference solutions are kept outside the public repo in
   /mnt/project-files/dbms-verify/solutions/ with the runner run_lab.py
   (setup -> check fails -> solution -> check passes). Reuse it in CI if useful.
7. Timing-sensitive checks: lesson 14 step 2 (two job claims < 1.7 s) and lesson 19
   (queries < 25 ms). Run DBMS labs on a host that is not heavily overloaded.
