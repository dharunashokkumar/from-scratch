# Go backend track: authoring and lab conventions

The shared format is in docs/CONTRACT.md and the explanation style in
docs/STYLE-EXPLAIN.md. This file adds the Go-track rules. Builder Claude Code:
follow these when you add or edit a Go lesson.

## Who it is for
A CS student who knows some C++ (loops, functions, vectors, classes) and has
never written Go. Go is his main project language. Goal: backend / DevOps / SRE
interviews, not frontend. He has done (or is doing) the Linux track.

## Lessons
- Folder `NN-<id>`, id starts with `go-`, order in `track.yaml`.
- Levels: 0 = lessons 01-04, 1 = 05-12, 2 = 13-19, 3 = 20-21.
- Plain English, short sentences, picture first. Explain every new word the
  first time. No videos. The owner wants a massive, detailed library: no short notes.
- Compare with C++ where it helps ("a Go slice is like a `std::vector` view: ..."),
  but never require C++ to follow the lesson.
- Every lesson has `## 💡 Understand it simply` right after `## Picture`
  (docs/STYLE-EXPLAIN.md): `🏠 **Real-life picture.**` with a term-to-picture
  list (`term = thing in the picture (what it does)`), an options/variants table
  in a code block, `🎬 **What the program does, step by step.**` with a full
  line -> state trace in a code block (variables, slice len/cap and backing
  array, map contents, goroutines and channel buffers, HTTP request/response,
  every loop round including the one that stops), and a closing "What if ..."
  line with the classic mistake and its effect. 03-go-slices-maps is the reference.
- `## Learn` is detailed and step by step (roughly 900-1500 words): numbered
  `###` subsections, numbered walkthroughs, complete small programs, and output
  copied from a real run in the lab env (Go 1.26), never invented.
- One running world: Ravi's shop (orders, products), Anu's notes API (the
  service built across lessons 13-19), people Ravi, Anu, Kumar, Priya, Meena.
  Ports 8080 (API) and 5432 (Postgres).
- Every lesson has `diagram.d2` (compiles with d2 0.7) embedded as
  `![diagram](diagram.d2)` under `## Picture`. Extra diagrams: `diagram-<name>.d2`.
- `interview.md`: 4-6 questions, at least one `ai-pair` (review AI-written Go:
  what is wrong, the fix, how you prove it). `quiz.yaml`: 7-10 questions, mixed
  mcq/short/order, answers spread over option positions; quote every string that
  contains `: `.

## Labs (lab.yaml)
Every lab is `kind: go` (lesson 20 is `kind: break-fix`). The learner writes Go
in `/lab` and `go test` checks it.

| env | What it is |
|---|---|
| `go:1.26` | `golang:1.26` (Debian) with gcc for `-race`, workdir `/lab`, root shell, **no network**, `GOPROXY=off GOFLAGS=-mod=mod GOTOOLCHAIN=local CGO_ENABLED=1`, build cache pre-warmed for std and `-race`. |
| `go:1.26-postgres-17` | `postgres:17` (PID 1, trust auth, database `lab`) plus Go 1.26 and the pgx v5.7.6 driver in the module cache. `CGO_ENABLED=0`, no network, env `DATABASE_URL=postgres://postgres@localhost:5432/lab?sslmode=disable`, `PGUSER=postgres PGDATABASE=lab`. Start like the DBMS env and wait for "init process complete". |

Build files for both images: /mnt/project-files/go-verify/build/ (outside the repo).

Rules:
- `setup:` (bash -e, cwd `/lab`) writes the whole starter module with heredocs:
  `go.mod`, starter files with `// TODO` stubs that **compile** and return zero
  values, and the test files. It copies every `*_test.go` to `/var/lib/lab-check/`
  and ends with `gofmt -w /lab` (so you may indent Go with 4 spaces in YAML).
- Each step's `check:` first restores the pristine tests, then runs only that
  step's tests:
  `cp /var/lib/lab-check/*_test.go /lab/ && go test -count=1 -timeout 30s -run '^(TestA|TestB)$' .`
  So a learner cannot pass by editing a test, and checks pass in the final state
  (`fromscratch lab --check` runs every check once at the end).
- Steps are cumulative and each step owns its own test names. Stubs make every
  step's test fail before the learner acts.
- Test failure messages must teach: say what was expected and the likely mistake.
- No network: stdlib only (plus pgx in the Postgres env). Servers are tested with
  `net/http/httptest`, never a fixed port.
- Concurrency checks run with `-race`; leak checks count goroutines with
  `runtime.NumGoroutine()` after a short settle.
- **No reference solutions in the repo** (it is public): no `solution:` fields.
  They live in /mnt/project-files/go-verify/solutions/<lesson-folder>/
  (`files/` copied over `/lab`, optional `solve.sh`).
- quiz `order` questions: `answer` is the list of option indices in the right order.

## Test
`python3 -I /mnt/project-files/go-verify/run_lab.py NN-<lesson>` (from this
folder): setup -> every check fails -> reference solution -> every check passes
-> tamper test (tests replaced with junk, checks must still pass because they
restore the pristine copies). Every lab must print `RESULT: PASS`.
