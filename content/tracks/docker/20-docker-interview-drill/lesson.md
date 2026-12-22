---
id: docker-interview-drill
title: "Docker interview drill: questions, model answers and a timed fix"
track: docker
level: 3
minutes: 60
prerequisites: [docker-multi-stage, docker-image-security, docker-cmd-entrypoint-signals, docker-healthchecks, docker-break-fix]
skills: [docker-interview, image-optimization, non-root-containers, pid1-signals, docker-fundamentals, explaining-tradeoffs]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Docker shows up in nearly every backend, DevOps, SRE and platform interview,
in three shapes: **quick-fire concept questions** ("image vs container?",
"CMD vs ENTRYPOINT?"), **review questions** ("what is wrong with this
Dockerfile?", now often "review what this AI suggested"), and a **hands-on
round** where you share a terminal and fix something under a timer. This
lesson is the rehearsal for all three. It ties the whole track together in one
mental map, gives you the ten most asked questions with model answers
(the interview questions of this lesson are the big question bank), and ends with a classic 25-minute
task: take a slow, fat, root-running, broken image and make it small,
non-root, healthy and reachable, while explaining every step.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The whole of Docker is **shipping goods in steel
containers**. A factory writes a **packing list** (Dockerfile), packs a
**sealed master crate** from it (image), and any port in the world can make
identical copies of the crate and open them (containers). The crates do not
carry their own engine: they all ride on the **same ship** (the host's Linux
kernel). That one picture answers most interview questions.

- Dockerfile = the packing list (instructions, read top to bottom)
- image = the sealed master crate (read-only layers + a label saying how to start it)
- layer = one tray inside the crate, stacked; trays are shared between crates that have the same tray
- container = one opened copy of the crate, with a thin scratch tray on top for changes
- registry = the warehouse where master crates are stored and shipped from
- host kernel = the ship: every container rides on it (a VM would bring its own ship)
- namespaces = the crate's walls (what a container can see); cgroups = its weight limit (what it can use)
- volume = a storage locker in the port, outside the crate: it survives when the crate is scrapped
- bind mount = a hose from the crate straight into one of the ship's own rooms (a host path)
- network / port publishing = the port's roads and the gate number on the dock (`-p 8080:8000`)
- multi-stage build = pack in a big workshop, ship only the finished product
- healthcheck = the inspector knocking on the crate; Compose = the shipping plan for several crates
- Kubernetes = the harbour authority running a whole fleet: placement, restarts, scaling

The classic "X vs Y" pairs, one line each:

```
pair                         one-line answer
---------------------------  -------------------------------------------------------------
image vs container           read-only template vs a running (or stopped) instance of it
VM vs container              own kernel + full OS vs shared host kernel, isolated processes
CMD vs ENTRYPOINT            default args (easy to replace) vs the fixed program to run
RUN vs CMD                   at build time, saved in a layer vs at start time, every container
COPY vs ADD                  copy files vs copy + URL fetch + auto-extract tar (prefer COPY)
volume vs bind mount         Docker-managed storage vs any host path you choose
EXPOSE vs -p                 documentation only vs actually publishes a host port
ARG vs ENV                   build-time only vs build time and in the running container
stop vs kill                 SIGTERM, wait 10 s, then SIGKILL vs SIGKILL (or a signal) at once
Docker vs Kubernetes         run containers on one host vs schedule and heal them on a cluster
```

🎬 **What the drill does, step by step.** Ravi's `shop:1.0` (a Go web
service) and the fixes, with the real numbers from the lab after each round:

```
round  change                                       state after it
-----  -------------------------------------------  -----------------------------------------------
0      start: shop:1.0                              519 MB on disk (99.9 MB content), uid 0
                                                    PID 1 = /bin/sh ./start.sh, app = child
                                                    curl: (56) Connection reset by peer
                                                    probe: "wget: can't connect ... refused"
                                                    docker stop: 10.188 s; context sent 41.95 MB
1      ENV PORT=8081 -> 8080                        app listens on :8080, curl -> "shop 2.0 OK"
                                                    probe now: "wget: server returned error:
                                                    HTTP/1.1 404 Not Found" (/healthz) -> unhealthy
2      probe /healthz -> /health                    (healthy)
3      .dockerignore: testdata/                     context sent: 54 B instead of 41.95 MB
4      multi-stage: golang build -> alpine:3.20     19.4 MB on disk (5.85 MB content)
       COPY --from=build only the binary            no Go toolchain, no source in the image
5      adduser -u 10001, USER 10001                 docker top: uid 10001, log "as uid 10001"
6      CMD ./start.sh -> CMD ["shop"]               PID 1 = shop itself, gets SIGTERM
                                                    docker stop: 0.177 s
7      rebuild shop:2.0, run, verify all six        every check passes: the loop stops here
```

What if you only made it smaller (round 4) and skipped round 6? The image
would look great in `docker images`, but every deploy would still wait 10
seconds per container and then SIGKILL the app mid-request: interviewers
check the boring parts too.

## Learn

### 1. How the three interview shapes are graded

1. **Concept questions (no AI).** Short, precise, with one example. "An image
   is a read-only template made of layers; a container is a running instance
   with a writable layer on top. `docker run nginx:1.27-alpine` twice gives two
   containers from one image." Then stop. Rambling costs points.
2. **Review questions (AI pair).** You get a Dockerfile, compose file or an
   AI's suggestion. Graded on: did you find the serious problems first
   (secrets, root, unpinned tags, broken signals), do you give the fix, and do
   you say **how you would verify it**. Never accept AI output without a check.
3. **Hands-on round.** Graded on method more than speed: gather evidence,
   say the plan, change one thing at a time, verify each requirement with a
   command, summarise before/after numbers.

### 2. The ten most asked questions (short model answers)

1. **Image vs container**: template vs instance (see above). Containers add a
   thin writable layer; deleting the container deletes that layer.
2. **VM vs container**: a VM virtualises hardware and runs its own kernel
   (strong isolation, GBs, boots in seconds to minutes); a container is a
   process isolated with namespaces and limited with cgroups on the **host's**
   kernel (MBs, starts in milliseconds, weaker isolation).
3. **Layers**: every file-changing instruction makes a layer; layers are
   cached and shared. Order lines from rarely to often changing; a change
   rebuilds that layer and everything after it.
4. **CMD vs ENTRYPOINT**: ENTRYPOINT is the program, CMD its default
   arguments. `docker run img x` replaces CMD only. Use the JSON (exec) form
   so the app is PID 1 and receives signals.
5. **Volumes vs bind mounts**: volumes are managed by Docker under
   `/var/lib/docker/volumes` and are the default for data; bind mounts map a
   host path and are good for development and config files.
6. **Networking**: containers on a user-defined bridge network reach each
   other by name through Docker's DNS; `-p HOST:CONTAINER` publishes to the
   outside; the app must listen on 0.0.0.0.
7. **Multi-stage builds**: compile in a big image, copy only the artifact into
   a small runtime image. Smaller, faster to pull, fewer CVEs, no toolchain.
8. **Security**: non-root `USER`, pinned and minimal base images, no secrets
   in layers, scan images, read-only root filesystem, drop capabilities, never
   mount the Docker socket into untrusted containers.
9. **Debugging**: `ps -a`, `logs`, `inspect` (exit code, OOMKilled), shell in
   the image with `--entrypoint sh`, `events`. Exit 137 = SIGKILL (often OOM),
   143 = SIGTERM, 127 = command not found.
10. **Docker vs Kubernetes**: Docker builds and runs containers on one host.
    Kubernetes schedules containers (in pods) across many machines, restarts
    them on liveness failure, routes traffic only to ready pods, scales and
    rolls out. Kubernetes runs images through a runtime such as containerd;
    it no longer talks to the Docker daemon itself (dockershim was removed in
    1.24), but Docker-built images run there unchanged.

### 3. Drill walkthrough: gather evidence first

Before touching anything, one command per complaint (real lab output):

```
$ docker ps --format '{{.Names}} {{.Status}} {{.Ports}}'
shop Up 8 seconds (unhealthy) 0.0.0.0:8080->8080/tcp
$ curl -sS localhost:8080
curl: (56) Recv failure: Connection reset by peer
$ docker logs shop
2026/12/21 14:59:58 shop 2.0 listening on :8081 as uid 0
starting shop...
$ docker top shop -eo uid,pid,comm
UID                 PID                 COMMAND
0                   22123               start.sh
0                   22152               shop
$ time docker stop shop
real    0m10.188s
```

Say it out loud: "The app listens on 8081 but we publish 8080. It runs as
root. PID 1 is a shell script, and the app is its child, so SIGTERM never
reaches the app and Docker kills it after 10 s."

### 4. Why it is fat: read `docker history`

```
$ docker history shop:1.0 --format '{{.Size}}\t{{.CreatedBy}}' | head -6
0B      CMD ["/bin/sh" "-c" "./start.sh"]
0B      HEALTHCHECK &{["CMD-SHELL" "wget -q -O /dev/…
0B      EXPOSE [8080/tcp]
0B      ENV PORT=8081
85.1MB  RUN /bin/sh -c CGO_ENABLED=0 go build -o sho…
42MB    COPY . . # buildkit
```

1. `COPY . .` copied 42 MB: the `testdata/replay-traffic.bin` fixture. The
   build output also said `transferring context: 41.95MB`.
2. The `go build` layer is 85 MB of compiler cache on top of a Go toolchain
   base of hundreds of MB. None of it is needed to **run** a static Go binary.

### 5. The fixed Dockerfile, line by line

```dockerfile
# build stage: Go toolchain (big), never shipped
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY main.go ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/shop .

# runtime stage: small base with busybox wget for the probe
FROM alpine:3.20
RUN adduser -D -H -u 10001 shop
COPY --from=build /out/shop /usr/local/bin/shop
USER 10001
ENV PORT=8080
EXPOSE 8080
HEALTHCHECK --interval=3s --timeout=2s --retries=2 CMD wget -q -O /dev/null http://localhost:8080/health || exit 1
CMD ["shop"]
```

1. `AS build` names the first stage; only the last stage becomes the image.
2. `COPY go.mod` before the source: dependency downloads (when there are
   any) stay cached when only code changes.
3. `CGO_ENABLED=0` makes a static binary that runs on any Linux base, even
   `scratch`. `-ldflags="-s -w"` strips debug symbols (smaller).
4. `alpine:3.20` instead of `scratch` because the probe needs `wget`. With
   scratch you would build a tiny health binary instead.
5. A **numeric** `USER 10001`: Kubernetes' `runAsNonRoot` can verify a number,
   not a name.
6. `CMD ["shop"]` in exec form: the binary is PID 1 and gets SIGTERM directly.
7. `.dockerignore` with `testdata/`, `.git`, `*.md` keeps the context tiny.

### 6. Verify every requirement, then state the numbers

```
$ docker images shop
IMAGE      ID             DISK USAGE   CONTENT SIZE
shop:1.0   9523ea382e0a        519MB         99.9MB
shop:2.0   f9e54861e32b       19.4MB         5.85MB
$ docker ps --format '{{.Names}} {{.Status}} {{.Ports}}'
shop Up 5 seconds (healthy) 0.0.0.0:8080->8080/tcp
$ curl -s localhost:8080
shop 2.0 OK
$ docker top shop -eo uid,pid,comm
UID                 PID                 COMMAND
10001               23757               shop
$ time docker stop shop
real    0m0.177s
```

Closing summary, the way an interviewer wants it: "519 MB to 19 MB on disk,
root to uid 10001, unhealthy to healthy, unreachable to `shop 2.0 OK`, stop
time 10.2 s to 0.18 s, build context 42 MB to 54 bytes."

### 7. Talking while you work

1. Start with a one-sentence plan: "Evidence for each complaint, then fix
   reachability first because customers are affected, then size, user and
   signals."
2. Name trade-offs: "alpine instead of scratch because the health probe needs
   wget"; "distroless would be even smaller but needs a different probe".
3. If you get stuck, say what you are checking. Silence is the most expensive
   thing in a live round.
4. In an AI-pair round, say what you accept, what you reject and why, and how
   you will test it.

## Do it
Open the lab: you have 25 minutes. Read /lab/drill/TICKET.txt and turn
shop:1.0 into shop:2.0: reachable on 8080, healthy, under 30 MB, non-root,
stopping in under 5 seconds, with the test data kept out of the build
context. Practise saying each step out loud.

## Check yourself
Take the quiz: a mixed round over the whole track (image vs container,
layers, CMD vs ENTRYPOINT, volumes, networking, multi-stage, security, exit
codes, Docker vs Kubernetes). Then work through the interview questions, answering each
question aloud before reading the model answer.

## Interview angle
This whole lesson is the interview angle. The habits that score: short
definitions with one concrete example; serious problems first in reviews
(secrets, root, signals, unpinned tags); always say how you verify; in a
hands-on round, evidence before edits, one change at a time, and a final
before/after summary with real numbers.
