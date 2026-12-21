# Docker track: authoring and lab conventions

The shared format is in docs/CONTRACT.md and the explanation style in
docs/STYLE-EXPLAIN.md. This file adds the Docker-track rules. Builder Claude
Code: follow these when you add or edit a Docker lesson.

## Who it is for
A learner who finished the Linux track (shell, files, permissions, processes,
signals, systemd, networking commands) and knows nothing about containers.
Goal: backend / DevOps / SRE interviews, not frontend.

## Lessons
- Folder `NN-<id>`, id starts with `docker-`, order in `track.yaml`.
- Levels: 0 = lessons 01-03, 1 = 04-07 and 10-11, 2 = 08-09 and 12-18, 3 = 19-20.
- Plain English, short sentences, picture first. Explain every new word the
  first time. No videos. The owner wants a massive, detailed library: no short notes.
- Every lesson has `## 💡 Understand it simply` right after `## Picture`
  (docs/STYLE-EXPLAIN.md): `🏠 **Real-life picture.**` with a term-to-picture
  list (`term = thing in the picture (what it does)`), an options table in a
  code block, `🎬 **What ... does, step by step.**` with a full command -> state
  trace in a code block (every round, including the one that stops), and a
  closing "What if ..." line. 06-docker-dockerfile-basics is the reference.
- `## Learn` is detailed and step by step (roughly 800-1400 words): numbered
  `###` subsections, numbered walkthroughs, worked examples with real output
  (copied from a real run in the lab env, not invented).
- Every lesson has `diagram.d2` (compiles with d2 0.7) embedded as
  `![diagram](diagram.d2)` under `## Picture`.
- Use the real names: Ravi's `shop` app, Anu's `notes` API, image `shop:1.0`,
  ports 8080/5432/6379. Concrete numbers beat "some value".
- Commands are for Docker Engine 29 and Compose v2 (`docker compose`, never
  `docker-compose`). BuildKit is the default builder.

## Labs (lab.yaml)
All Docker labs use one env:

| env | What it is |
|---|---|
| `docker:dind` | Ubuntu 24.04 + docker.io 29 + Compose v2 + buildx, with its **own Docker daemon inside** (Docker-in-Docker). Run `--privileged` with a volume on `/var/lib/docker`. Workdir `/lab`. Build files: `.lab-env/`. |

Rules:
- No internet inside the lab. The base images in `.lab-env/images.txt` are
  preloaded (alpine:3.20, busybox:1.36, nginx:1.27-alpine, python:3.12-alpine,
  golang:1.23-alpine, redis:7-alpine, registry:2). Dockerfiles in labs must not
  run apt/apk/pip/go get; use what the base image already has (Python stdlib,
  Go stdlib, busybox httpd, nginx). Registry labs push to `localhost:5000`
  (a `registry:2` container the learner starts).
- The learner's shell runs as **root** in a throwaway container, cwd `/lab`.
- `setup:` (optional for terminal labs, required for break-fix) runs once as
  root with `bash -e` in `/lab`. It writes app files and may build/start
  containers.
- `check:` runs as root with `bash -c` in `/lab`, 90 s timeout. Exit 0 = pass.
  Checks look at the daemon (`docker inspect`, `docker ps`, `docker image
  inspect`, `curl localhost:PORT`), files, and outputs. They never look at shell
  history. They must not depend on the cgroup version (v1 or v2): read limits
  with `docker inspect`, not from `/sys/fs/cgroup`.
- Steps are cumulative: the container keeps its state between steps.
- Every step has a `solution:` (reference fix, shown after failed attempts and
  used by the test runner). Break-fix labs also have `goal`, `hints` (list,
  revealed one at a time), `time_limit_minutes`, `rubric`, `check`, `solution`.
- `may_pass_early: true` marks a step whose check can pass before the learner acts.
- quiz `order` questions: `answer` is the list of option indices in the right order.

## Test
Every lab passes this loop in the lab env: setup -> check fails -> solution ->
check passes (break-fix: top-level check fails after setup, passes after the
solution). The reference runner lives outside the repo
(/mnt/project-files/docker-verify/run_lab.py).
