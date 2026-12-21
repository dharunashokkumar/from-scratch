---
id: docker-multi-stage
title: Multi-stage builds and small images
track: docker
level: 2
minutes: 35
prerequisites: [docker-build-cache, docker-cmd-entrypoint-signals]
skills: [multi-stage-build, copy-from, build-target, static-go-binary, scratch-image, image-size]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
To **build** a Go API you need a compiler, the standard library sources, a
module cache and a shell: about 370 MB. To **run** it you need one 5 MB file.
If the image you ship contains the whole workshop, every deploy pulls 100 MB
more than needed, every node stores it, and every tool inside it (compiler,
shell, package manager) is something an attacker can use and a scanner will
flag. Multi-stage builds fix this with a few extra lines, and "how would you
make this image smaller?" or "what is a multi-stage build?" is one of the most
common Docker interview questions for backend and DevOps roles.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **furniture factory and a delivery
truck**. In the factory (the build stage) there are saws, glue, paint, wood
scraps and sawdust everywhere. Out of it comes one finished chair. You do not
put the whole factory on the truck: you **carry only the chair** out of the
door and put it on a small, clean truck (the final stage). The customer gets a
chair, not a saw. And if you want, you can still visit the factory later
(`--target builder`) to see how the chair was made.

- stage = one room in the building, each starting with its own `FROM`
- build stage (`AS builder`) = the factory with all the tools (compiler, SDK)
- final stage = the delivery truck (the only stage that becomes your image)
- `COPY --from=builder /out/notes ...` = carry exactly one finished item from the factory to the truck
- artifact = the finished chair (the compiled binary, built static files)
- `--target builder` = stop at the factory and give me that room as an image
- `scratch` = an empty truck: no floor, no seats, nothing (zero bytes, no shell)
- `alpine:3.20` = a small truck with a toolbox (8 MB, has `sh`, `ls`, a package manager)
- static binary (`CGO_ENABLED=0`) = a chair that needs no extra parts at the customer's house (no shared C libraries)

Why not just sweep the factory floor at the end (`RUN rm -rf /usr/local/go`
in a one-stage build)? Because of lesson 07: every layer is a photo that stays
in the image. Deleting the compiler in a later line only hides it; the 78 MB
photo of it still ships. A new `FROM` is a brand-new, empty truck, so nothing
from the factory is in it unless you carry it there with `COPY --from`. The
truck also does not care how messy the factory was: you can install test
tools, download modules and keep caches in the builder without paying for any
of it in production.

Choices for the final stage:

```
final FROM          size (this lab)  has a shell?  good for                     catch
------------------  ---------------  ------------  ---------------------------  -------------------------------
golang:1.23-alpine  ~100 MB (single  yes + go      nothing: ships the factory   huge, compiler inside = risk
  (no multi-stage)  stage image)     compiler
alpine:3.20         5.8 MB           yes (sh)      most apps; easy debugging    small attack surface left
distroless/static   ~2-3 MB          no            static binaries, prod        debug with ephemeral tools
scratch             2.2 MB           no            fully static Go/Rust binary  no shell, no CA certs, no
                                                                                /etc/passwd, no timezone data
(sizes = compressed image size from docker image inspect -f '{{.Size}}')
```

🎬 **What `docker build -t notes:1.0 .` does, step by step.** Anu's `notes`
API is one `main.go` (stdlib only) plus `go.mod`. The Dockerfile has two
stages:

```
event                                         state after it
--------------------------------------------  ----------------------------------------------
FROM golang:1.23-alpine AS builder            stage "builder": Alpine + Go 1.23 toolchain
                                              (/usr/local/go, 78 MB compressed)
WORKDIR /src                                  builder: empty /src
COPY go.mod ./                                builder: /src/go.mod
RUN go mod download                           builder: module cache (empty: stdlib only)
COPY main.go ./                               builder: /src/main.go
RUN CGO_ENABLED=0 go build -ldflags="-s -w"   builder: /out/notes (5,075,096 bytes, static)
    -o /out/notes .                           took 9.5 s; builder still holds go, sources

FROM alpine:3.20                              stage 2 starts EMPTY of builder files:
                                              only Alpine (3.6 MB compressed), no go, no /src
COPY --from=builder /out/notes                stage 2: /usr/local/bin/notes (5.1 MB layer)
     /usr/local/bin/notes
EXPOSE 5000 / USER 65534 / CMD ["notes"]      config only, no files
end of Dockerfile                             image notes:1.0 = the LAST stage only
                                              2 layers, 5,844,329 bytes
                                              the builder stage is kept as build cache,
                                              NOT part of the image you push

docker run -d -p 5000:5000 notes:1.0          PID 1 = notes, user nobody
curl localhost:5000                           "notes API up"
docker run --rm notes:1.0 sh -c 'which go'    "no go here": the compiler never left the factory
```

Without the second `FROM`, the image is the factory itself: `notes:single`
measured 99,876,383 bytes (17 times bigger) and ships the Go compiler to
production.

## Learn

### 1. The problem: build tools are not run tools

Anu's first Dockerfile does everything in one stage:

```dockerfile
FROM golang:1.23-alpine
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /usr/local/bin/notes .
EXPOSE 5000
CMD ["notes"]
```

It works, but the image is the whole Go SDK plus the source code plus the
binary:

```
$ docker images notes
IMAGE          ID             DISK USAGE   CONTENT SIZE
notes:single   8432c9c2956e        477MB         99.9MB
$ docker run --rm notes:single sh -c 'which go; go version'
/usr/local/go/bin/go
go version go1.23.12 linux/amd64
```

`DISK USAGE` is the unpacked size on the node, `CONTENT SIZE` is what gets
pulled over the network (compressed). Either way, 99 % of it is never used at
run time.

### 2. A multi-stage Dockerfile

A Dockerfile can have several `FROM` lines. Each `FROM` starts a new
**stage** with a fresh filesystem. Only the **last** stage becomes the image;
earlier stages are scratch space you can copy from.

```dockerfile
# ---- stage 1: build ----
FROM golang:1.23-alpine AS builder
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/notes .

# ---- stage 2: run ----
FROM alpine:3.20
COPY --from=builder /out/notes /usr/local/bin/notes
EXPOSE 5000
USER 65534
CMD ["notes"]
```

Line by line:

1. `AS builder` gives the stage a name. Without it you would write
   `--from=0` (stage number), which breaks when someone adds a stage.
2. `COPY go.mod` then `go mod download` then `COPY main.go`: the cache order
   from lesson 07, so a code change does not re-download modules.
3. `CGO_ENABLED=0` makes a **static** binary: everything it needs is inside the
   file, no shared C library is loaded at start. `-ldflags="-s -w"` strips
   debug symbols (smaller file).
4. The second `FROM alpine:3.20` starts clean. Nothing from the builder is
   there: not `/src`, not `/usr/local/go`.
5. `COPY --from=builder <path in builder> <path here>` carries only the
   binary over.
6. `USER 65534` (the `nobody` user) because a binary needs no root.

### 3. Build it and measure

```
$ docker build -t notes:1.0 .
#5  [builder 1/6] FROM docker.io/library/golang:1.23-alpine@sha256:383395b7...
#7  [stage-1 1/2] FROM docker.io/library/alpine:3.20@sha256:d9e853e8...
#9  [builder 3/6] COPY go.mod ./
#10 [builder 4/6] RUN go mod download
#11 [builder 5/6] COPY main.go ./
#12 [builder 6/6] RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/notes .
#12 DONE 9.5s
#13 [stage-1 2/2] COPY --from=builder /out/notes /usr/local/bin/notes
```

The step names show the stages: `builder 1/6 ... 6/6` and `stage-1 1/2 ...
2/2` (the unnamed last stage). BuildKit works out which stages depend on
which and can prepare independent stages in parallel (here the alpine stage
was ready long before Go finished compiling).

Compare sizes with a format string (bytes, compressed content):

```
$ docker image inspect -f '{{.Size}} {{len .RootFS.Layers}}' \
    golang:1.23-alpine notes:single notes:1.0 alpine:3.20
78165804 5
99876383 8
5844329 2
3641182 1
```

`notes:1.0` = Alpine (3.6 MB) + one 5.1 MB layer with the binary. `docker
history notes:1.0` shows exactly that, and nothing from the builder:

```
CREATED BY                                      SIZE
CMD ["notes"]                                   0B
USER 65534                                      0B
EXPOSE [5000/tcp]                               0B
COPY /out/notes /usr/local/bin/notes # build…   5.1MB
CMD ["/bin/sh"]                                 0B
ADD alpine-minirootfs-3.20.10-x86_64.tar.gz …   8.47MB
```

Run it:

```
$ docker run -d --name notes -p 5000:5000 notes:1.0
$ curl localhost:5000
notes API up
$ docker run --rm notes:1.0 sh -c 'which go || echo no go here'
no go here
$ docker run --rm notes:1.0 id
uid=65534(nobody) gid=65534(nobody) groups=65534(nobody)
```

### 4. --target: build only up to one stage

`docker build --target builder -t notes:builder .` stops after the `builder`
stage and tags it. Useful to debug a failing compile, to run unit tests in a
stage that has the toolchain, or to produce a "dev" image:

```
$ docker run --rm notes:builder sh -c 'ls -l /out; go version'
-rwxr-xr-x    1 root     root       5075096 Dec 21 14:46 notes
go version go1.23.12 linux/amd64
```

A common pattern is a `test` stage (`FROM builder AS test` + `RUN go test
./...`) that CI builds with `--target test`, and a normal build that skips it,
because BuildKit only builds the stages the target depends on.

### 5. Going smaller: FROM scratch

`scratch` is a special empty base: no files at all. A static Go binary is
happy there:

```dockerfile
FROM scratch
COPY --from=builder /out/notes /notes
USER 65534
ENTRYPOINT ["/notes"]
```

```
$ docker image inspect -f '{{.Size}} {{len .RootFS.Layers}}' notes:scratch
2213364 1
$ docker exec notes-scratch sh
OCI runtime exec failed: exec failed: unable to start container process: exec: "sh": executable file not found in $PATH
```

2.2 MB, one layer, and no shell to break into. The price:

1. No `sh`, `ls`, `curl`: debug from outside (`docker logs`, a debug
   container sharing its namespaces, lesson 16).
2. No CA certificates: HTTPS calls fail unless you
   `COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/`.
3. No `/etc/passwd`: use a numeric `USER 65534`, not a name.
4. No timezone data: embed it (`import _ "time/tzdata"`) or copy
   `/usr/share/zoneinfo`.

### 6. Why the binary must be static

With cgo on, a Go binary is linked against the C library of the build image
and needs its loader at start. Copied into `scratch`, the kernel cannot find
that loader and the start fails with a confusing `exec /notes: no such file or
directory` (the file exists; its loader does not). `CGO_ENABLED=0` avoids it.
In `golang:1.23-alpine` there is no C compiler, so `go env CGO_ENABLED` prints
`0` already and `CGO_ENABLED=1 go build` fails with `cgo: C compiler "gcc" not
found`. Write `CGO_ENABLED=0` anyway: it documents the intent and keeps the
build static if someone switches to a Debian-based Go image.

### 7. Same idea, other languages

1. Python: build wheels in a `python:3.12` stage, copy the virtualenv into a
   `python:3.12-slim` stage.
2. Node/React: `npm ci && npm run build` in a node stage, copy `dist/` into
   `nginx:1.27-alpine`.
3. Java: compile with a JDK image, run the jar on a JRE image.

Rule: the final stage gets only what the process needs at run time.

## Do it
Open the lab: you will build Anu's notes API in one stage and record its size,
rewrite it as a two-stage build with `golang:1.23-alpine` and `alpine:3.20`,
prove the final image has no Go toolchain and serves on port 5000, build just
the builder stage with `--target`, and ship a `FROM scratch` version under
5 MB.

## Check yourself
Take the quiz: which stage becomes the image, what `COPY --from` and
`--target` do, why `CGO_ENABLED=0` matters for scratch, and what you lose
without a shell.

## Interview angle
Expect "how would you reduce this 1 GB image?" (multi-stage, slim base,
`.dockerignore`, combine RUN lines, no build tools in the final stage) and
"what is in a scratch image?" (nothing). Back it with numbers: "99.9 MB to
5.8 MB, and the compiler is no longer in production". Mention the trade-off:
smaller and safer, but harder to debug, so keep a builder or debug target.
