# Brief for Go-backend track lesson writers (shared by all workers)

You write lessons for the Go backend track of the "from-scratch" learning platform.
Repo folder: /mnt/project-files/from-scratch. Your output goes ONLY in
content/tracks/go-backend/NN-<lesson-id>/ for the lessons assigned to you, plus
the reference solutions in /mnt/project-files/go-verify/solutions/NN-<lesson-id>/.

## Read first (in this order)
1. /mnt/project-files/from-scratch/docs/CONTRACT.md (file format)
2. /mnt/project-files/from-scratch/docs/STYLE-EXPLAIN.md (owner's explanation style, REQUIRED)
3. /mnt/project-files/from-scratch/content/tracks/go-backend/README.md (track rules, lab envs, lab rules)
4. /mnt/project-files/from-scratch/content/tracks/go-backend/track.yaml (lesson ids and order)
5. Prose reference (all 5 files): content/tracks/linux/06-linux-permissions/ . Match its depth,
   tone and structure. If content/tracks/go-backend/03-go-slices-maps/lesson.md exists by the time
   you start, read it too: it is the Go reference lesson.
6. Lab reference: content/tracks/go-backend/03-go-slices-maps/lab.yaml and its solution in
   /mnt/project-files/go-verify/solutions/03-go-slices-maps/files/words.go. Copy this pattern exactly
   (setup heredocs -> /var/lib/lab-check copy -> gofmt -w /lab; per-step check restores tests and runs
   only that step's tests with -count=1 -timeout 30s; no `solution:` fields in lab.yaml).

## The owner's words (the learner: CS student, knows some C++, zero Go, aiming at backend/DevOps interviews)
"remember i need a massive library and from detalled steps and detalled cave man explanations"
He gave this as the model for the explanation style:

    💡 Understand it simply
    🏠 Real-life picture A file is a notebook kept in the cupboard — it stays even after you switch off
    the computer (variables vanish).
    ofstream = a pen (write into the notebook). ifstream = reading glasses (read from the notebook).
    fstream = both. open = take the notebook out · close = put it back.
    Modes = how you open the notebook:
    ios::out    tear out all old pages, write fresh      (old content erased)
    ios::app    go to the last page, only ADD at the end (old content kept)
    ...
    🎬 What the program does, step by step
    ofstream fout("student.txt")     open for writing (file empty)
       write "Ravi 85", "Anu 92"     file: Ravi 85 / Anu 92
    ...
    while (fin >> name >> marks)     read one name + one number each round
       round 1: Ravi 85  -> "Ravi scored 85"
       ...
       round 4: nothing left -> loop stops
    Without ios::app in the second open, Ravi and Anu would be erased.

So: long, concrete, zero-knowledge, step by step. Never short notes.

## Each lesson = 5 files
- lesson.md: frontmatter (id, title, track: go-backend, level per README, minutes, prerequisites
  [earlier go-* lesson ids], skills [kebab-case], interview_modes [no-ai, ai-pair]); body sections
  exactly, in this order:
  ## Why it matters / ## Picture (with ![diagram](diagram.d2)) / ## 💡 Understand it simply / ## Learn /
  ## Do it / ## Check yourself / ## Interview angle.
  - "Understand it simply" (~600-1000 words): `🏠 **Real-life picture.**` one everyday analogy that
    maps every moving part; a list `term = thing in the picture (what it does)` (at least 5 lines,
    each line starting with the term, then ` = `); an options/variants table in a code block;
    `🎬 **What the program does, step by step.**` a code-block trace: left column = Go line or event,
    right column = exact state after it (variables, len/cap, maps, goroutines, channel buffer contents,
    locks, request/response, error values). Show EVERY loop round, including the one that stops.
    End the section with ONE "What if ..." / "Without ..." line: the classic mistake and its effect.
  - "Learn" (~900-1500 words): numbered ### subsections, numbered walkthroughs, complete small
    programs, and output you COPIED FROM A REAL RUN in the lab image (never invented). Compare with
    C++ where it helps.
  - "Do it": what the lab builds. "Check yourself": what the quiz covers. "Interview angle": what
    interviewers ask and what a strong answer shows.
- diagram.d2: must compile with `d2 diagram.d2 /tmp/x.svg` if d2 is on PATH (d2 0.7.1). Keep it
  simple (boxes, arrows, a grid or two). Look at content/tracks/linux/06-linux-permissions/diagram.d2.
- lab.yaml: kind go, env go:1.26 (or go:1.26-postgres-17 where told), `title`, `setup`, 4-6
  cumulative steps each with prompt, hint, check. Tests must fail on the stubs and pass on your
  reference solution. Test failure messages should teach. Use -race for concurrency labs.
  Allowed lab.yaml keys ONLY (the backend decodes strictly): id, kind, env, title, setup, steps
  (prompt, hint, check, internet, may_pass_early), goal, check, hints, rubric, time_limit_minutes,
  bugs, needs, io, compile, starter, tests. Never `solution`.
- Reference solution: /mnt/project-files/go-verify/solutions/NN-<lesson-id>/files/<the files the
  learner edits> (and optional solve.sh for terminal-style steps, run with bash -e in /lab).
- quiz.yaml: 7-10 questions, mostly mcq plus at least 1 short and 1 order. Spread mcq answer indices
  over 0-3. Quote any YAML string containing ": ".
- interview.md: 4-6 `### Q:` blocks, each with `**Mode:** no-ai` or `**Mode:** ai-pair`, a model
  answer with the real reasoning, `**Follow-ups:**` list. At least one ai-pair question (here is
  AI-written Go code: what is wrong, the fix, how you prove it with a test or -race).

## Tools in this sandbox
- Docker daemon is running. Lab images: fromscratch/lab-go:dev (env go:1.26) and
  fromscratch/lab-go-pg:dev (env go:1.26-postgres-17). Try code and capture REAL output for the
  Learn sections, e.g.:
    mkdir -p /tmp/<you>/x && cd /tmp/<you>/x && (write go.mod + main.go)
    docker run --rm --network none -v /tmp/<you>/x:/w -w /w fromscratch/lab-go:dev go run .
  For Postgres: docker run -d --name pg-<you> fromscratch/lab-go-pg:dev, wait for
  "init process complete" in docker logs, then docker exec. Remove only containers you started.
  Go 1.27 is also installed on the host, but quote output from the 1.26 image.
- Verify each lab: cd /mnt/project-files/from-scratch/content/tracks/go-backend &&
    python3 -I /mnt/project-files/go-verify/run_lab.py NN-lesson-id
  Iterate until RESULT: PASS for every lab you own.
- Validator: cd /mnt/project-files/from-scratch && python3 .claude/scripts/content_check.py --track go-backend
  Zero errors for your lessons (warnings about lessons not written yet by others are fine).
  Also run: cd /mnt/project-files/from-scratch && go run ./backend/cmd/server validate-content content 2>&1 | grep go-backend
  and fix any error or YAML warning in your files.

## Rules
- English only. Write files only in your assigned lesson folders and their solution folders. Do not
  edit README.md, track.yaml, lesson 03, or other workers' folders. Do not run git. Do not install
  packages on the host.
- Go facts must be right for Go 1.26: per-iteration loop variables (1.22), range over int (1.22),
  ServeMux method+wildcard patterns and r.PathValue (1.22), min/max builtins (1.21), log/slog (1.21),
  testing.B.Loop (1.24), sync.WaitGroup.Go (1.25), errors.Is/As, fmt.Errorf %w, context.WithCancelCause,
  signal.NotifyContext. When unsure, test it in the image.
- Do not call any mcp__hearthbot__ tools. Your final message is your report: per lesson, word counts
  of "Understand it simply" and "Learn", runner result per lab, validator result, and anything you
  could not verify (be honest).
