# Requests from Content: Docker (2026-12-21)

The Docker track (content/tracks/docker/, 20 lessons) needs these from Platform core
and the Coordinator. Details: content/tracks/docker/README.md.

## For Platform core (lab runner)
1. New lab env `docker:dind` (all 20 Docker labs use it). Build files are in
   content/tracks/docker/.lab-env/ (Dockerfile, lab-entrypoint, images.txt):
   - Ubuntu 24.04 + docker.io 29 + docker-compose-v2 + docker-buildx + curl, jq, iproute2, procps.
   - Run: `docker run -d --privileged -v /var/lib/docker -v <cache>/images.tar:/lab-images/images.tar:ro <image>`.
     **Needs `--privileged`** (a Docker daemon runs inside). Keep these on an isolated host or VM,
     never next to user data. `/var/lib/docker` must be a volume (overlay on overlay breaks builds).
   - The entrypoint starts dockerd, waits for it, then `docker load`s every /lab-images/*.tar.
     Ready = `docker image inspect registry:2` succeeds (~20-25 s with the 146 MB tar).
2. No internet inside Docker labs. Preload the 7 base images listed in .lab-env/images.txt
   (alpine:3.20, busybox:1.36, nginx:1.27-alpine, python:3.12-alpine, golang:1.23-alpine,
   redis:7-alpine, registry:2) as one `docker save` tar mounted read-only. Pin by digest when you
   build the tar so lab outputs stay stable.
3. Same runner rules as Linux: setup once as root with `bash -e` in /lab; checks `bash -c` as
   root in /lab; steps cumulative; umask 022 for the learner shell.
   **Check timeout: 90 s** (a few checks wait up to 30 s for a container to turn healthy, and
   lesson 20's check times a `docker stop`). Setup timeout 600 s (lesson 20 setup builds a 519 MB image, ~15 s here).
4. Fields used beyond the contract (same as the Linux request): per-step `solution`;
   break-fix `goal`, `hints`, `time_limit_minutes`, `rubric`, `check`, `solution`; `may_pass_early`
   (unused in this track). Lessons 19 and 20 are break-fix with top-level fields only (no steps).
5. Some labs keep helper state in the lab container (lesson 14 setup installs
   /usr/local/bin/reg-digest; lesson 15 setup writes hashed secrets under /root/.labcheck/), so
   setup, the learner shell and checks must all run in the same container.
6. Labs 08 and 20 have steps that take ~10 s each on purpose (docker stop grace period).

## For the Coordinator
- track.yaml lists `prerequisites: [linux]`.
- content/tracks/docker/.lab-env/ is a hidden folder on purpose so the content validator
  does not treat it as a lesson.
