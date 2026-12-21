### Q: What is the difference between an image and a container?
**Mode:** no-ai

An **image** is a read-only template: a stack of filesystem layers plus
config (default command, env, user, exposed ports, health check). A
**container** is an instance of an image: Docker adds a thin **writable
layer** on top, creates namespaces and cgroups, and starts the configured
process. One image can back many containers; `docker run nginx:1.27-alpine`
twice gives two containers that share the same image layers on disk. Writes
go to each container's own layer (copy-on-write), which disappears with
`docker rm`.

**Follow-ups:**
- What is copy-on-write? (A file from a lower layer is copied up into the writable layer only when the container modifies it.)
- Where should data that must survive go? (A volume, not the writable layer.)

### Q: How is a container different from a virtual machine?
**Mode:** no-ai

| | VM | Container |
|---|---|---|
| Kernel | its own guest kernel on virtual hardware (hypervisor) | the host's kernel, shared |
| Isolation | strong (hardware virtualisation) | process-level: namespaces + cgroups (+ seccomp, capabilities) |
| Size / start | GBs, seconds to minutes | MBs, milliseconds |
| Runs | any OS | Linux containers need a Linux kernel (Docker Desktop runs a small VM on Mac/Windows) |

Containers are for packaging and density; VMs for strong isolation or other
kernels. They combine: cloud Kubernetes nodes are VMs running containers.

**Follow-ups:**
- Can a container use a different kernel version than the host? (No; `uname -r` inside shows the host kernel.)
- What gives stronger isolation without full VMs? (gVisor, Kata Containers, Firecracker microVMs.)

### Q: Explain image layers and the build cache. How do you make builds fast?
**Mode:** no-ai

Each instruction that changes files (`RUN`, `COPY`, `ADD`) creates a layer.
BuildKit reuses a cached layer when the instruction and its inputs (for COPY,
the file checksums) are unchanged; the first changed step and **every step
after it** are rebuilt. So:
1. Put rarely changing steps first: base image, system packages, dependency
   manifests (`go.mod`, `requirements.txt`) and their install step.
2. Copy the frequently changing source last.
3. Use `.dockerignore` so `.git`, test data and local builds neither bust the
   cache nor bloat the context (the drill: 41.95 MB of context down to 54 B).
4. Use cache mounts (`RUN --mount=type=cache,target=/root/.cache/go-build`)
   for compiler and package caches.

**Follow-ups:**
- Why does `RUN apt-get update` in its own line cause stale packages? (It is cached forever; combine update and install in one RUN.)
- Does deleting a file in a later layer shrink the image? (No, the earlier layer still contains it.)

### Q: CMD vs ENTRYPOINT, shell form vs exec form, and why PID 1 matters.
**Mode:** no-ai

- `ENTRYPOINT` is the fixed program; `CMD` is its default arguments (or the
  whole default command if there is no ENTRYPOINT). `docker run img args`
  replaces CMD; `--entrypoint` replaces ENTRYPOINT.
- **Exec form** `CMD ["shop"]` runs the program directly as PID 1. **Shell
  form** `CMD ./start.sh` runs `/bin/sh -c "./start.sh"`, so a shell is PID 1.
- PID 1 in a container gets `docker stop`'s SIGTERM, and the kernel does not
  apply default signal actions to PID 1, so a process must handle SIGTERM
  itself. A shell that does not forward it means a 10 s wait and SIGKILL (exit
  137), dropping in-flight requests. Fixes: exec form, `exec` in wrapper
  scripts, `--init` (tini) to forward signals and reap zombies, `STOPSIGNAL`
  if the app expects another signal.

**Follow-ups:**
- What is a zombie process and who reaps it in a container? (A finished child not yet waited for; PID 1 must reap, which is why tini/--init exists.)

### Q: Volumes vs bind mounts vs tmpfs: when do you use which?
**Mode:** no-ai

1. **Named volume** (`-v pgdata:/var/lib/postgresql/data`): managed by Docker
   in `/var/lib/docker/volumes`, survives container removal, works the same on
   every host, can use volume drivers. Default for databases and app data.
2. **Bind mount** (`-v /srv/shop/config:/app/config:ro`): any host path,
   exactly as on the host (ownership, permissions). Good for config files and
   live code in development. Tied to the host's layout; permission issues
   between host uid and container uid are common.
3. **tmpfs** (`--tmpfs /tmp`): in memory, gone on stop. For scratch data and
   secrets that must not hit disk.

**Follow-ups:**
- A non-root container cannot write to its bind mount. Why? (The host directory is owned by another uid; fix ownership on the host, or run with a matching `--user`.)
- What happens to an anonymous volume on `docker rm`? (It stays unless you pass `-v`; it piles up as dangling volumes.)

### Q: How does container networking work in Docker?
**Mode:** no-ai

- Each container gets its own network namespace with its own `eth0` and
  loopback. On the default **bridge** driver, containers are attached to a
  Linux bridge with private IPs, and outbound traffic is NATed through the host.
- On a **user-defined network** (and every Compose project), Docker's
  embedded DNS (127.0.0.11) resolves container and service names, so `web`
  reaches `cache:6379`. The legacy default bridge has no name resolution.
- **Publishing** `-p 8080:8000` maps a host port to a container port
  (iptables/nftables rules plus docker-proxy). `EXPOSE` only documents.
- The app must listen on `0.0.0.0` inside the container; `127.0.0.1` is the
  container's private loopback.
- Other drivers: `host` (no isolation), `none`, `macvlan`, `overlay` (multi-host).

**Follow-ups:**
- How do you restrict a published port to the local machine? (`-p 127.0.0.1:8080:8000`.)
- Two containers need to talk but neither should be public. What do you do? (Same user-defined network, no `-p` on the backend.)

### Q: How do you make an image small, and why does it matter?
**Mode:** no-ai

Why: faster pulls and deploys and autoscaling, less disk, fewer packages means
fewer CVEs and a smaller attack surface.

How:
1. Multi-stage builds: compile in a full image, copy only the artifact.
2. Small runtime bases: `alpine`, `-slim`, distroless, or `scratch` for static
   binaries (`CGO_ENABLED=0` for Go).
3. `.dockerignore` for `.git`, tests, local builds.
4. Clean package caches in the same `RUN` (`--no-cache-dir`, `rm -rf
   /var/lib/apt/lists/*`) or use cache mounts.
5. No debug tools or compilers in the final stage.

In the drill: `shop:1.0` 519 MB on disk (99.9 MB content) became `shop:2.0`
19.4 MB (5.85 MB) just with multi-stage, alpine and `.dockerignore`.

**Follow-ups:**
- When is alpine a bad choice? (musl libc differences can break or slow some native code, e.g. certain Python wheels; then use -slim or distroless.)

### Q: What are the most important container security practices?
**Mode:** no-ai

1. Run as a **non-root** user (numeric `USER 10001`), and drop capabilities
   (`--cap-drop ALL`, add back only what is needed).
2. Minimal, **pinned** base images (tag plus digest), rebuilt regularly, and
   scanned (Trivy, Docker Scout, Grype) in CI.
3. **No secrets in images** (ENV, ARG, COPY all persist); inject at run time or
   use BuildKit secret mounts at build time.
4. Read-only root filesystem (`--read-only` + tmpfs where writes are needed),
   `--security-opt no-new-privileges`.
5. Never mount `/var/run/docker.sock` into untrusted containers and avoid
   `--privileged`: both equal root on the host.
6. Resource limits (memory, pids) so one container cannot take down the host.
7. Sign and verify images (cosign / Notary) for supply-chain trust.

**Follow-ups:**
- Why is root in a container dangerous if it is "isolated"? (Same uid 0 as the host kernel sees it; a kernel or runtime escape, a privileged flag or a mounted socket turns it into host root. User namespaces / rootless Docker reduce this.)

### Q: A container keeps crashing. What is your debugging process?
**Mode:** no-ai

1. `docker ps -a`: state, restart count.
2. `docker logs --tail 50` (it includes earlier runs of the same container).
3. `docker inspect -f '{{.State.ExitCode}} {{.State.Error}} {{.State.OOMKilled}}'`:
   1 app error, 126 not executable, 127 not found, 137 SIGKILL (OOM if
   OOMKilled=true), 139 segfault, 143 SIGTERM.
4. `docker run --rm -it --entrypoint sh <image>` to inspect files and run the
   command by hand (exec does not work on a dead container).
5. `docker events --since 30m` for the timeline; `docker stats` for memory.
6. Fix the cause, verify from the user's side, and do not use restart
   policies as a fix.

**Follow-ups:**
- The image has no shell. Now what? (`docker cp` files out, a `:debug` image variant, or a helper container sharing its PID/network namespaces.)

### Q: Docker vs Kubernetes: what is the difference and how do they relate?
**Mode:** no-ai

Docker builds images and runs containers on **one host** (Compose for
multi-container apps on that host). Kubernetes is an **orchestrator** for a
cluster: it schedules pods onto nodes by resource requests, restarts
containers on liveness failures, sends traffic only to ready pods, scales,
does rolling updates and rollbacks, and manages config, secrets and storage
declaratively. Kubernetes runs containers through a CRI runtime such as
containerd or CRI-O; the dockershim that let it drive the Docker daemon was
removed in 1.24, but images built with Docker are standard OCI images and run
unchanged. Mapping: `-m`/`--cpus` become limits, `--cpu-shares` relates to
requests, `HEALTHCHECK` becomes liveness/readiness probes, Compose services
become Deployments + Services.

**Follow-ups:**
- When is Compose enough? (Single host, small team, dev and CI environments, simple apps without high-availability needs.)

### Q: An AI assistant generated this Dockerfile for a Go service. Review it.
**Mode:** ai-pair

```dockerfile
FROM golang:latest
COPY . .
RUN go build -o app .
ENV API_KEY=sk-live-123
EXPOSE 8080
CMD ./app
```

The AI said: "Production ready: it builds and runs your service on 8080."

Problems, most serious first:
1. `ENV API_KEY=sk-live-123`: a live secret baked into the image config,
   readable via `docker inspect` / `docker history` by anyone who pulls it.
   Rotate the key now; inject at run time.
2. Runs as **root** (no USER).
3. `golang:latest`: unpinned and about 800 MB+ with the toolchain in
   production. Use multi-stage with a pinned builder and a small runtime.
4. Shell-form `CMD ./app`: a shell may be PID 1, so SIGTERM handling is
   fragile; use `CMD ["/app"]`.
5. `COPY . .` with no WORKDIR and no `.dockerignore`: copies `.git`, local
   env files, test data into `/`.
6. No HEALTHCHECK, no `CGO_ENABLED=0` (binary may not run on a minimal base).

Fixed:
```dockerfile
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/app .

FROM alpine:3.20
RUN adduser -D -H -u 10001 app
COPY --from=build /out/app /usr/local/bin/app
USER 10001
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s CMD wget -q -O /dev/null http://localhost:8080/health || exit 1
CMD ["app"]
```

How I verify: `docker history` and `docker inspect` show no key; image size
in `docker images`; `docker top` shows uid 10001; `docker ps` shows healthy;
`time docker stop` is well under a second; a scanner shows no critical CVEs.

**Follow-ups:**
- The key was pushed to a public registry an hour ago. What now? (Rotate/revoke it first, then rebuild; deleting the tag does not remove copies already pulled.)

### Q: An AI assistant says "to make docker stop fast, add --stop-timeout 1". Review it.
**Mode:** ai-pair

It makes the **symptom** go away but not the cause. `--stop-timeout 1` (or
`docker stop -t 1`) only shortens the wait before SIGKILL. The app still never
receives SIGTERM, so it is still killed mid-request, just sooner: open
connections drop, buffers are not flushed, transactions are cut.

The real causes and fixes:
1. PID 1 is a shell (shell-form CMD or a wrapper script without `exec`):
   switch to exec form `CMD ["shop"]` or end the script with `exec ./shop`.
2. The app has no SIGTERM handler: add graceful shutdown (stop accepting,
   finish in-flight requests, exit 0).
3. Need a real init (zombie reaping, signal forwarding): `--init` or tini as
   ENTRYPOINT.

How I verify: `docker exec <c> ps -o pid,args` shows the app as PID 1;
`time docker stop <c>` returns in well under a second; the exit code is 0 or
143, not 137; a request in flight during the stop completes.

**Follow-ups:**
- In Kubernetes, which setting is the equivalent of the stop timeout? (`terminationGracePeriodSeconds`, default 30 s, plus an optional preStop hook.)

### Q: An AI assistant wrote this compose file for Anu's notes API. Review it.
**Mode:** ai-pair

```yaml
services:
  notes:
    image: notes:latest
    privileged: true
    network_mode: host
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
    environment:
      DB_PASSWORD: hunter2
    depends_on: [db]
  db:
    image: postgres
    ports: ["5432:5432"]
```

The AI said: "privileged and the socket avoid permission errors, host
networking avoids port issues."

Problems:
1. `privileged: true` plus the Docker socket: the notes container is
   effectively **root on the host**. Any bug in notes is a host compromise.
   Remove both; fix the actual permission error.
2. `DB_PASSWORD` in plain text in the file (and in git): use a secrets file or
   `secrets:` / an env file kept out of git, and rotate it.
3. `network_mode: host` drops isolation and service-name DNS (notes cannot
   reach `db` by name the normal way). Use the default project network.
4. Postgres published on `5432:5432` to every interface: the database is
   reachable from outside. Do not publish it at all.
5. `notes:latest` and `postgres` unpinned: deploys are not reproducible.
6. `depends_on: [db]` only waits for start; Postgres needs a healthcheck
   (`pg_isready`) and `condition: service_healthy`, plus a volume for its data.

How I verify: `docker compose config`, `docker compose up -d --wait`,
`docker compose ps` (no 5432 on the host), `docker inspect` shows
Privileged=false and no socket mount, the app works through its own port.

**Follow-ups:**
- What could someone do with the Docker socket? (`docker run -v /:/host --privileged ...` and own the host.)

### Q: An AI tutor explained containers like this. What is wrong?
**Mode:** ai-pair

The AI said: "A container is a lightweight VM with its own small kernel.
EXPOSE opens the port to the internet. Data written inside a container is
saved in the image, and Kubernetes needs Docker installed on every node."

Corrections:
1. No own kernel: containers share the host kernel; isolation comes from
   namespaces and cgroups. That is exactly why they start in milliseconds.
2. `EXPOSE` is documentation only; publishing needs `-p` (and the app must
   listen on 0.0.0.0).
3. Writes go to the container's writable layer and are lost on `docker rm`;
   they never change the image (unless you `docker commit`, which is bad
   practice). Persistent data belongs in volumes.
4. Kubernetes nodes need a CRI runtime (containerd, CRI-O), not Docker; it
   runs Docker-built OCI images fine.

How I would check each claim myself: `uname -r` inside and outside a
container (same kernel); run an image with only EXPOSE and `curl` the port
(fails); write a file, `docker rm`, run again (gone); `kubectl get nodes -o
wide` shows the container runtime.

**Follow-ups:**
- Why is "it is just a process" the most useful mental model? (It explains signals, PID 1, limits, ps on the host showing container processes, and the shared-kernel security trade-off.)

### Q: Live task: "You have 25 minutes. This image is slow, fat, runs as root and is broken. Fix it." How do you run the 25 minutes?
**Mode:** no-ai

1. Minutes 0-5, **evidence**: `docker ps` (health, ports), `curl -v`,
   `docker logs`, `docker inspect` health log, `docker images`, `docker
   history`, `docker top -eo uid,pid,comm`, `time docker stop`. Say each
   finding aloud.
2. Minutes 5-10, **users first**: fix reachability and the health check
   (port mismatch, probe path), rebuild, verify with curl.
3. Minutes 10-20, **harden**: `.dockerignore`, multi-stage with a static
   binary and a small base, numeric non-root USER, exec-form CMD.
4. Minutes 20-25, **prove it**: re-run every evidence command and give the
   before/after numbers (size, uid, health, stop time, context size).
5. If time runs short, say what you would do next and why, in priority order.

**Follow-ups:**
- What would you add with more time? (Pin the base by digest, scan in CI, read-only root filesystem, drop capabilities, CI smoke test with --wait, graceful shutdown in the app.)
