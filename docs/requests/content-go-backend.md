# Requests from Content: Go backend (2026-12-21)

The Go backend track (content/tracks/go-backend/, 21 lessons) needs these from
Platform core. Details: content/tracks/go-backend/README.md.

## For Platform core (lab runner)
1. Two new lab envs (build files outside the repo in /mnt/project-files/go-verify/build/):
   - `go:1.26` -> image built from `golang:1.26` (build/go/Dockerfile): env
     `GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=mod CGO_ENABLED=1 GOTELEMETRY=off`,
     build cache pre-warmed for std and `-race`, workdir `/lab`, root shell.
     Run with `--network none` (loopback must work: labs 17 and 19 listen on 127.0.0.1:0).
   - `go:1.26-postgres-17` -> image built `FROM postgres:17` with Go 1.26 copied in and the
     pgx v5.7.6 module cache baked in (build/go-pg/Dockerfile). Postgres is PID 1, trust auth,
     db `lab`; env `DATABASE_URL=postgres://postgres@localhost:5432/lab?sslmode=disable`,
     `PGUSER=postgres PGDATABASE=lab`. Wait for "init process complete" like the DBMS env.
     Used by lesson 16 only.
2. kind `go` labs: top-level `title` and `setup`, plus `steps` of `{prompt, hint, check}`,
   same execution rules as terminal labs (setup `bash -e` in /lab once; checks `bash -c` in
   /lab, 60 s timeout, exit 0 = pass, steps cumulative, every check must pass in the final
   state). Setup writes the starter module and keeps pristine `*_test.go` copies in
   `/var/lib/lab-check/`; each check restores them before `go test`. Lesson 20 is
   `kind: break-fix` with `setup, goal, hints, rubric, time_limit_minutes, bugs, check`.
3. The lab page should offer an editor for the files in /lab (the learner edits `.go` files),
   not only a terminal. The terminal stays for `go test -v`, `go run`, `curl`.
4. Slowest check: lesson 12 step 5 (~19 s, runs short fuzz sessions); the rest are under 7 s
   on this host. Keep the 60 s limit.
5. No `solution:` fields in the repo. Reference solutions and the runner are in
   /mnt/project-files/go-verify/ (`run_lab.py`: setup -> every check fails -> solution ->
   every check passes -> tamper test). Reuse it in CI if useful; the solutions must stay
   out of the public repo.
