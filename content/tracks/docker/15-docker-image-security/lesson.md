---
id: docker-image-security
title: Image security - non-root, small bases, no secrets in layers
track: docker
level: 2
minutes: 45
prerequisites: [docker-multi-stage, docker-images-layers]
skills: [non-root-containers, minimal-base-images, build-secrets, read-only-rootfs, linux-capabilities, image-scanning]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
An image is a file you give away. Everyone who can pull Ravi's `shop` image,
in your company or (by accident) on the internet, can read **every layer** of
it. A password typed into an `ENV` line, or a key file that a later line
"deleted", is still in there. And a container that runs as root with all its
default powers turns one bug in the app into an attacker owning the box. Real
breaches have started exactly like this: AWS keys left in public images, a
web app exploited to write files as root. Security questions are now standard
in DevOps interviews: "how do you harden a container image?" and "how do you
pass a secret to a build?" This lesson gives you the checklist and proves
every point on a real daemon.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** An image is a **stack of transparent plastic
sheets** (layers), like an old overhead projector. Each Dockerfile line lays one
more sheet on top. When you look from above (run a container) you see the
combined picture. Writing on a sheet is permanent. "Deleting" a file in a later
line does not scrape the old sheet; it lays a new sheet with a **white sticker**
over the spot (a whiteout file). From above the spot looks empty, but anyone
who lifts the top sheets (`docker save`) reads what is underneath. The
**label on the box** (image config: ENV, ARG used in RUN, CMD, USER) can be read
by anyone without even opening it (`docker history`, `docker image inspect`).

Running the container is like **hiring a worker** for your shop. Root is a worker
with the master key to the whole building. A safe worker gets their own
badge number (non-root UID), works in a room where the shelves are **glued
shut** (read-only filesystem) with one scratch desk (tmpfs `/tmp`), has every
special permit **taken away** (cap-drop ALL), and is told "you can never be
promoted while on shift" (no-new-privileges).

- layer = one transparent sheet; what you write on it stays forever
- whiteout `.wh.api_key.txt` = the white sticker a later layer puts over a "deleted" file
- `docker history` / `docker image inspect` = reading the label on the box (ENV, commands)
- `docker save` = lifting the sheets one by one (every layer as a tar file)
- BuildKit secret mount = handing the worker a note to read during ONE step, then taking it back (never written on a sheet)
- `USER 10001` = the worker's own badge number instead of the master key (UID 0 = root)
- minimal base (alpine, distroless, scratch) = a box with fewer things inside that can break or be abused
- `--read-only` = shelves glued shut (root filesystem cannot be changed)
- `--tmpfs /tmp` = one scratch desk that is wiped when the container stops (RAM-backed folder)
- `--cap-drop ALL` = take away every special permit (Linux capabilities: bind low ports, change owners, raw network...)
- `--security-opt no-new-privileges` = no promotions (setuid programs like `su` cannot gain power)
- scanner (Trivy, Docker Scout) = an inspector with a list of known-broken parts (CVE database)

Where a secret ends up, depending on how you pass it:

```
how you pass the secret                   visible to whoever pulls the image?     safe?
----------------------------------------  --------------------------------------  -----
ENV DB_PASSWORD=hunter2                   yes: docker history, image inspect     NO
ARG TOKEN + RUN ... $TOKEN                yes: history shows the RUN with value  NO
COPY key.txt + RUN rm key.txt (2 lines)   yes: earlier layer still has the file  NO
COPY + use + rm in ONE RUN? impossible    COPY is always its own layer           NO
RUN --mount=type=secret,id=key ...        no: mounted only during that RUN        YES (build time)
docker run -e / --env-file / mounted file no: lives only in that container       YES (run time)
```

🎬 **What Docker does, step by step.** Anu's `leaky` Dockerfile:
`FROM python:3.12-alpine` / `WORKDIR /app` / `ENV DB_PASSWORD=hunter2-shop` /
`COPY api_key.txt /app/api_key.txt` / `RUN python ... > /app/setup.log` (reads
the key) / `RUN rm /app/api_key.txt` / `COPY app.py .` / `CMD ["python", "app.py"]`.

```
event                                    state after it
---------------------------------------  ----------------------------------------------------
ENV DB_PASSWORD=hunter2-shop             config Env += DB_PASSWORD=hunter2-shop (no layer)
COPY api_key.txt /app/api_key.txt        layer A: app/api_key.txt (24 bytes "sk-live-RAVI...")
RUN python ... > /app/setup.log          layer B: app/setup.log "key loaded, 24 chars"
RUN rm /app/api_key.txt                  layer C: app/.wh.api_key.txt (whiteout, 0 bytes)
COPY app.py .                            layer D: app/app.py
docker run --rm leaky:1.0 ls /app        app.py  setup.log        <- key looks gone
docker history leaky:1.0                 "ENV DB_PASSWORD=hunter2-shop"   <- password leaked
docker save leaky:1.0 | tar -x           blobs/sha256/<A> still lists app/api_key.txt
tar -xOf blobs/sha256/<A> app/api_key.txt  prints sk-live-RAVI-4242-SECRET  <- key leaked

rebuild with RUN --mount=type=secret,    the key is a file /run/secrets/api_key ONLY while
  id=api_key ... (and --secret at build)   that RUN runs; no layer contains it
docker save leaky:2.0 | grep -a sk-live  no match, grep exit 1           <- clean

docker run shop:root      id -u          0 (root)          CapEff 00000000a80425fb
docker run shop:secure    id -u          10001 (app)
docker run --read-only --tmpfs /tmp      touch /app/x -> "Read-only file system"
  --cap-drop ALL --security-opt          touch /tmp/x -> works
  no-new-privileges shop:secure          CapEff 0000000000000000, NoNewPrivs 1
```

What if Anu "fixes" the leak by adding `RUN rm -rf /app/api_key.txt` at the
end and pushes the image to a public repository? The final view looks clean,
but the key is still in layer A, and anyone who pulls the image can extract it
in one minute with `docker save`; the only real fix is to rebuild without it and
**rotate the key**.

## Learn

### 1. Run as a non-root user

By default the process in a container runs as **UID 0 (root)**:

```
$ docker exec shop-root id
uid=0(root) gid=0(root) groups=0(root),0(root),1(bin),2(daemon),3(sys),4(adm),6(disk),10(wheel),...
$ docker image inspect -f 'User=[{{.Config.User}}]' shop:root
User=[]
```

Container root is limited by namespaces and capabilities, but it is still
root: it can change any file in the image, and if the container escapes
(a kernel bug, a mounted Docker socket, `--privileged`) it is root on the host.

Fix it in the Dockerfile:

```dockerfile
FROM python:3.12-alpine
RUN adduser -D -H -u 10001 app      # busybox adduser: -D no password, -H no home
WORKDIR /app
COPY app.py .
USER 10001
EXPOSE 8080
CMD ["python", "app.py"]
```

```
$ docker exec shop-secure id
uid=10001(app) gid=10001(app) groups=10001(app)
$ docker exec shop-secure ps -o pid,user,args
PID   USER     COMMAND
    1 app      python app.py
$ docker exec shop-secure touch /etc/hacked
touch: /etc/hacked: Permission denied
```

1. Use a **numeric** UID in `USER`. Kubernetes' `runAsNonRoot` check can only
   prove "not root" from a number; a name like `app` could map to UID 0.
2. Pick a high UID (10001) so it does not collide with users on the host.
3. On plain Linux a non-root user cannot bind ports below 1024. Newer Docker
   allows it on its own networks, other platforms may not. So let the app listen
   on 8080 and publish `-p 80:8080`; that works everywhere.
4. Files the app must write (uploads, cache) need `COPY --chown=10001:10001`
   or a volume; everything else stays owned by root and read-only to the app.

### 2. Minimal base images

Fewer files in the image means fewer packages with known holes (CVEs), less
for an attacker to use, and faster pulls.

```
base                 typical size   has a shell?   use for
-------------------  -------------  -------------  -----------------------------
ubuntu / debian      30-80 MB+      yes (bash)     when you need apt packages
python:3.12-alpine   ~75 MB         yes (sh)       interpreted apps (our shop)
alpine:3.20          12.2 MB        yes (sh)       small tools, static binaries
distroless           2-20 MB        NO             Java/Python/Go apps, no shell
scratch              0 B (empty)    NO             fully static binaries (Go)
```

A static Go binary needs nothing else, so it can live in `scratch`:

```dockerfile
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY main.go .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /tiny main.go

FROM scratch
COPY --from=build /tiny /tiny
USER 65534:65534
EXPOSE 9090
ENTRYPOINT ["/tiny"]
```

```
$ docker images | grep -E "tiny|shop:secure"
shop:secure    84f2b7712339       74.3MB         18.1MB   U
tiny:1.0       af0c0b77e32b        7.3MB         2.21MB   U
$ curl -s localhost:9090
tiny uid=65534 OK
$ docker exec tiny sh
OCI runtime exec failed: exec failed: unable to start container process: exec: "sh": executable file not found in $PATH
```

No shell means an attacker who gets code execution cannot just run `sh`,
`curl` or `apk`. The price: you cannot `docker exec` in to debug either (use
`docker debug` or an ephemeral debug container instead). UID `65534` is the
conventional `nobody` user; `scratch` has no `/etc/passwd`, so you must use
numbers.

### 3. Secrets never go into layers

Three classic leaks, all visible to anyone who has the image:

1. **ENV / ARG**:

   ```
   $ docker history leaky:1.0
   IMAGE          CREATED                  CREATED BY                                      SIZE
   0b9e6438b0f9   Less than a second ago   CMD ["python" "app.py"]                         0B
   <missing>      Less than a second ago   COPY app.py . # buildkit                        12.3kB
   <missing>      Less than a second ago   RUN /bin/sh -c rm /app/api_key.txt # buildkit   8.19kB
   <missing>      1 second ago             RUN /bin/sh -c python -c "k=open('/app/api_k…   65.5kB
   <missing>      1 second ago             COPY api_key.txt /app/api_key.txt # buildkit    12.3kB
   <missing>      1 second ago             ENV DB_PASSWORD=hunter2-shop                    0B
   ```

   `docker image inspect -f '{{json .Config.Env}}'` prints it too. An `ARG`
   value used in a `RUN` line shows up in that RUN's history line.
2. **A deleted file**: the container view looks clean:

   ```
   $ docker run --rm leaky:1.0 ls /app
   app.py
   setup.log
   ```

   but the layers keep it. `docker save` writes the image as an OCI folder
   (`blobs/sha256/...`, `index.json`, `manifest.json`); each layer blob is a
   tar file:

   ```
   $ docker save leaky:1.0 | tar -x
   $ for b in blobs/sha256/*; do tar -tf "$b" 2>/dev/null | grep -q api_key && { echo "== $b"; tar -tvf "$b"; }; done
   == blobs/sha256/2fc97047c9b4ce040b0c4281fc22b109aeda6de57ab190e0ca0ee808b6e14d7d
   drwxr-xr-x 0/0               0 2026-12-21 14:51 app/
   ---------- 0/0               0 1970-01-01 00:00 app/.wh.api_key.txt
   == blobs/sha256/a31c0a8d596f982f3a8bb0d2ed00f449094f045109fbc29079067a70c93eab9c
   drwxr-xr-x 0/0               0 2026-12-21 14:51 app/
   -rw-r--r-- 0/0              24 2026-12-21 14:51 app/api_key.txt
   ```

   The first blob is the `rm` layer: only a **whiteout** marker. The second is
   the `COPY` layer with the real 24-byte file;
   `tar -xOf blobs/sha256/a31c... app/api_key.txt` prints the key.
3. **Build context**: `COPY . .` without a `.dockerignore` copies `.env`,
   `.git` and `id_rsa` if they sit in the folder.

### 4. BuildKit secret mounts: secrets for build steps

Sometimes a build step really needs a secret (a private package index token).
BuildKit (the default builder) can mount it for **one RUN line only**:

```dockerfile
FROM python:3.12-alpine
WORKDIR /app
RUN --mount=type=secret,id=api_key python -c "k=open('/run/secrets/api_key').read(); print('key loaded,', len(k), 'chars')" > /app/setup.log
COPY app.py .
CMD ["python", "app.py"]
```

```
$ docker build -t leaky:2.0 --secret id=api_key,src=/lab/found-key.txt /lab/leaky
$ docker run --rm leaky:2.0 cat /app/setup.log
key loaded, 24 chars
$ docker run --rm leaky:2.0 ls /run/secrets
ls: /run/secrets: No such file or directory
$ docker save leaky:2.0 | grep -a sk-live-RAVI; echo $?
1
```

1. `--secret id=api_key,src=FILE` hands the file to the builder.
2. `--mount=type=secret,id=api_key` makes it appear at
   `/run/secrets/api_key` (change with `target=`) during that one RUN.
3. It is not in any layer, not in history, and does not affect the build
   cache key. `--secret id=TOKEN,env=TOKEN` reads it from an environment
   variable instead of a file.
4. **Run-time** secrets (database passwords) do not belong in the build at
   all: pass them with `docker run -e`/`--env-file` from a secret store, or
   mount a file (Docker/Compose `secrets:`, Kubernetes Secrets).
5. If a secret was ever pushed in an image: deleting the tag is not enough
   (digests and copies remain). **Rotate the secret**.

### 5. Lock the container down at run time

Even a clean image can be exploited through a bug in the app. Take away what
the app does not need:

```
$ docker run -d --name shop-locked -p 8081:8080 --read-only --tmpfs /tmp \
    --cap-drop ALL --security-opt no-new-privileges shop:secure
$ curl -s localhost:8081
shop uid=10001 OK
$ docker exec shop-locked touch /app/hack.txt
touch: /app/hack.txt: Read-only file system
$ docker exec shop-locked touch /tmp/ok.txt; echo $?
0
$ docker inspect -f 'ro={{.HostConfig.ReadonlyRootfs}} capdrop={{.HostConfig.CapDrop}} secopt={{.HostConfig.SecurityOpt}} tmpfs={{.HostConfig.Tmpfs}}' shop-locked
ro=true capdrop=[ALL] secopt=[no-new-privileges] tmpfs=map[/tmp:]
```

1. `--read-only`: the root filesystem is mounted read-only. An attacker cannot
   drop a web shell into `/app` or change binaries.
2. `--tmpfs /tmp`: a RAM folder for the few paths an app must write
   (temp files, PID files). Add named volumes for real data.
3. `--cap-drop ALL`: Linux splits root's power into ~40 **capabilities**
   (`CAP_NET_BIND_SERVICE`, `CAP_CHOWN`, `CAP_NET_RAW`...). Docker gives a
   default set of 14; drop them all and add back only what is needed
   (`--cap-add NET_BIND_SERVICE`). Compare the effective set of PID 1:

   ```
   shop-root:    CapEff: 00000000a80425fb    NoNewPrivs: 0
   shop-locked:  CapEff: 0000000000000000    NoNewPrivs: 1
   ```

4. `--security-opt no-new-privileges`: a setuid binary (like `su`, `sudo`)
   cannot raise privileges inside the container.
5. Never use `--privileged` or mount `/var/run/docker.sock` into an app
   container: either one is effectively root on the host.

In Compose: `read_only: true`, `tmpfs: [/tmp]`, `cap_drop: [ALL]`,
`security_opt: [no-new-privileges:true]`, `user: "10001"`.

### 6. Image scanning (Trivy, Docker Scout)

A **scanner** reads the package lists inside each layer (apk, dpkg, pip,
Go module info) and matches every package version against databases of known
vulnerabilities (**CVEs**). It needs internet access to download that database,
so the lab does not run one; you need to know the workflow and how to read
the result.

The commands:

```
trivy image shop:secure                       # scan a local image
trivy image --severity HIGH,CRITICAL --exit-code 1 shop:secure   # fail CI on bad findings
docker scout cves shop:secure                 # Docker's own scanner
docker scout recommendations shop:secure      # suggests a better base image
```

The shape of a report (layout only; the IDs and versions here are
placeholders, not real findings):

```
shop:secure (alpine 3.x)
Total: 3 (HIGH: 2, CRITICAL: 1)

Library   Vulnerability    Severity   Installed   Fixed     Title
--------  ---------------  ---------  ----------  --------  -------------------------
libcrypt  CVE-YYYY-NNNNN   CRITICAL   1.2.3-r0    1.2.4-r0  buffer overflow in ...
zlib      CVE-YYYY-NNNNN   HIGH       1.3.0-r0    1.3.1-r0  ...
pip       CVE-YYYY-NNNNN   HIGH       23.0        23.3      ...
```

How to read it:

1. **Library / Installed / Fixed**: which package, which version you have,
   which version fixes it. An empty "Fixed" means no fix exists yet.
2. **Severity**: CRITICAL and HIGH first. Check if the vulnerable code is
   actually reachable in your app; many findings are in tools the app never runs.
3. The fix is usually **rebuild on a newer base** (`python:3.12-alpine` gets
   patched regularly), not hand-patching. Small bases mean short reports.
4. In CI: scan every build, fail on CRITICAL with a fix available, and rescan
   images already in production daily, because new CVEs appear for old images.

### 7. The hardening checklist

1. Pinned, minimal base (alpine, distroless, scratch), rebuilt often.
2. Multi-stage build: compilers stay in the build stage.
3. `USER` with a numeric non-root UID.
4. No secrets in ENV, ARG, COPY, or the build context (`.dockerignore`).
5. Build secrets only through `RUN --mount=type=secret`.
6. Run with `--read-only`, `--tmpfs`, `--cap-drop ALL`,
   `--security-opt no-new-privileges`; never `--privileged`.
7. Scan in CI and on a schedule; deploy by digest (lesson 14).

## Do it
Open the lab: you will make Ravi's image run as UID 10001, dig a "deleted" API
key and a password out of Anu's image, rebuild it with a BuildKit secret mount
so nothing leaks, run the shop with a read-only filesystem and zero
capabilities, and package a Go server into a 2 MB `scratch` image with no shell.

## Check yourself
Take the quiz: why `RUN rm` does not remove a secret, where ENV values are
visible, what `USER 10001` changes, what `--cap-drop ALL` and
`no-new-privileges` do, and how a scanner finds CVEs.

## Interview angle
"How do you harden a Docker image?" is a standard question. Give the checklist
in order: minimal pinned base, multi-stage, non-root numeric USER, no secrets in
layers (explain the layer/whiteout reason), BuildKit secret mounts, read-only
root filesystem, dropped capabilities, no-new-privileges, scanning in CI. The
follow-up is usually "a secret was pushed in an image, what now?": rebuild
without it, remove the images, and above all rotate the secret.
