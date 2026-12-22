# Brief for Docker-track lesson writers (shared by all workers)

You write lessons for the Docker track of the "from-scratch" learning platform.
Repo folder: /mnt/project-files/from-scratch. Your output goes ONLY in
content/tracks/docker/NN-<lesson-id>/ for the lessons assigned to you.

## Read first (in this order)
1. /mnt/project-files/from-scratch/docs/CONTRACT.md (file format)
2. /mnt/project-files/from-scratch/docs/STYLE-EXPLAIN.md (owner's explanation style, REQUIRED)
3. /mnt/project-files/from-scratch/content/tracks/docker/README.md (track rules, lab env)
4. /mnt/project-files/from-scratch/content/tracks/docker/track.yaml (lesson ids and order)
5. The reference lesson, all 5 files: content/tracks/docker/06-docker-dockerfile-basics/
   Match its depth, tone and structure. Also look at content/tracks/linux/06-linux-permissions/lesson.md.

## The owner's words (the learner, a CS student aiming at backend/DevOps interviews)
"remember i need a massive library and from detalled steps and detalled cave man explanations"
So: long, concrete, zero-knowledge, step by step. Never short notes.

## Each lesson = 5 files
- lesson.md: frontmatter (id, title, track: docker, level, minutes, prerequisites [earlier docker lesson ids,
  or linux-* ids], skills [kebab-case], interview_modes [no-ai, ai-pair]); sections exactly:
  ## Why it matters / ## Picture (with ![diagram](diagram.d2)) / ## 💡 Understand it simply / ## Learn /
  ## Do it / ## Check yourself / ## Interview angle.
  - "Understand it simply" (~600-900 words): 🏠 **Real-life picture.** one everyday analogy mapping every
    moving part; a list `term = thing in the picture (what it does)`; an options/modes table in a code
    block; 🎬 **What ... does, step by step.** a code-block trace: left = command/event, right = exact
    state after it (containers, layers, files, ports, PIDs, memory), EVERY round incl. the one that stops;
    end with ONE "What if ..." / "Without ..." line showing the classic mistake and its effect.
  - "Learn" (~900-1400 words): numbered ### subsections, numbered walkthroughs, worked examples whose
    output you COPIED FROM A REAL RUN in the lab env (never invented). Name things concretely
    (Ravi's shop app, Anu's notes API, shop:1.0, ports 8080/5000/6379).
- diagram.d2: must compile with `d2 <file> /tmp/x.svg` (d2 0.7.1 is installed). Look at 06's diagram.
- lab.yaml: kind terminal (or break-fix where assigned), env: docker:dind, 4-6 cumulative steps, each with
  prompt, hint, check, solution. Checks: bash, exit 0 = pass, look at daemon state (docker inspect/ps/
  image inspect, curl localhost:PORT with a short retry loop), files, logs. Never shell history. Never
  /sys/fs/cgroup (cgroup version differs: here it is v1). Labs have NO internet: only the preloaded images
  alpine:3.20 busybox:1.36 nginx:1.27-alpine python:3.12-alpine golang:1.23-alpine redis:7-alpine registry:2;
  no apt/apk/pip/go get in lab Dockerfiles (Python/Go stdlib only). App files are written by setup.
  Check must FAIL before the solution and PASS after it (else mark may_pass_early: true, rarely).
- quiz.yaml: 7-9 questions, mostly mcq plus 1 short and 1 order. Spread mcq answer indices over 0-3
  (do not put most answers at index 1).
- interview.md: 4-6 `### Q:` blocks, each with `**Mode:** no-ai` or `**Mode:** ai-pair`, a model answer,
  `**Follow-ups:**` list. At least one ai-pair question (review an AI's suggestion: what is wrong, the fix,
  how you verify).

## Tools in this sandbox
- Docker daemon runs here. Lab env image: fromscratch/lab-dind:dev. Start a scratch lab to try commands
  and capture real output:
    docker run -d --privileged --name scratch-<you> -v /var/lib/docker \
      -v /mnt/project-files/docker-verify/images.tar:/lab-images/images.tar:ro fromscratch/lab-dind:dev
    (wait ~25 s for images to load) then: docker exec scratch-<you> bash -c '...'
  Remove your scratch containers when done (docker rm -f -v <name>). Do not touch containers you did not start.
- Verify each lab (setup -> check fails -> solution -> check passes):
    cd /mnt/project-files/from-scratch/content/tracks/docker && python3 -I /mnt/project-files/docker-verify/run_lab.py NN-lesson-id
  Iterate until RESULT: PASS for every lab you own.
- Validator: cd /mnt/project-files/from-scratch && python3 .claude/scripts/content_check.py --track docker
  Zero errors for your lessons (warnings about lessons not written yet by others are fine).

## Rules
- English only. Write files only in your assigned lesson folders. Do not edit README.md, track.yaml,
  lesson 06, or other workers' folders. Do not run git. Do not install packages.
- Do not call any mcp__hearthbot__ tools. Your final message is your report: per lesson, word counts of
  "Understand it simply" and "Learn", runner result per lab, validator result, and anything you could not
  verify (be honest), plus anything the lab runner/platform would need (privileges, timing).
