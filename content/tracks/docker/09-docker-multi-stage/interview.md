### Q: What is a multi-stage build and why would you use one?
**Mode:** no-ai

A Dockerfile with several `FROM` lines. Each starts a stage with a fresh
filesystem; only the last stage becomes the image. You compile or bundle in a
"builder" stage that has the SDK, then `COPY --from=builder` only the artifact
into a small runtime stage.

Why:
1. Size: for a Go API I went from 99.9 MB (single stage on `golang:1.23-alpine`)
   to 5.8 MB on `alpine:3.20` and 2.2 MB on `scratch`. Faster pulls, faster
   scale-out, less storage on every node.
2. Security: no compiler, package manager, sources or build secrets in
   production. Fewer CVEs for the scanner, fewer tools for an attacker.
3. One Dockerfile for build and runtime, so CI does not need the toolchain
   installed; everything is pinned in the image.

**Follow-ups:**
- Does the builder stage get pushed? (No, it stays in the local build cache. Only the final image is tagged and pushed.)
- How do you run unit tests in this setup? (A `test` stage built with `--target test` in CI; normal builds skip it.)
- Can you COPY --from an image that is not a stage? (Yes, `COPY --from=nginx:1.27-alpine /etc/nginx/nginx.conf .`.)

### Q: You have a 1.2 GB image for a small service. Walk me through making it smaller.
**Mode:** no-ai

1. Measure first: `docker history img` to find the fat layers, and
   `docker image inspect -f '{{.Size}}'` to track progress.
2. Multi-stage: build in an SDK image, ship only the artifact.
3. Smaller base: `-slim`, `-alpine`, distroless or `scratch` for static
   binaries.
4. `.dockerignore`: keep `.git`, `node_modules`, dumps and test data out of
   the context and out of `COPY . .`.
5. Clean up in the same `RUN` (`--no-cache-dir`, `rm -rf /var/lib/apt/lists/*`):
   deleting in a later layer does not shrink anything.
6. Only production dependencies (`npm ci --omit=dev`, no test extras).

Then verify: same tests pass, the container starts and serves, and size went
down. I would not go to `scratch` if the team needs a shell for debugging and
has no debug-container practice yet.

**Follow-ups:**
- Why might alpine break a Python app with C extensions? (musl vs glibc: wheels may not exist, builds fall back to compiling; slim is often easier.)
- What does `-ldflags="-s -w"` do for Go? (Strips the symbol table and DWARF debug info, smaller binary.)

### Q: Your Go service runs fine in alpine, but in a FROM scratch image it fails to start with "exec /app: no such file or directory". The file is there. What is going on?
**Mode:** no-ai

The binary is dynamically linked (built with cgo on, often on a Debian-based
`golang` image with gcc). At start the kernel reads the binary's ELF header,
which names an interpreter (the C library loader, e.g.
`/lib64/ld-linux-x86-64.so.2`). That loader does not exist in `scratch`, and
the error message names the binary instead of the missing loader.

Fix: build with `CGO_ENABLED=0` (static), or use a base that has the libc
(distroless/base, alpine with musl when built on alpine). Check with `ldd` or
`file` in the builder stage: a static binary shows "not a dynamic executable"
or "statically linked".

Other scratch gotchas to mention: no CA bundle (HTTPS fails with
"x509: certificate signed by unknown authority"), no `/etc/passwd` (use a
numeric USER), no tzdata.

**Follow-ups:**
- How do you add CA certificates? (`COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/`.)
- How do you debug a container with no shell? (Logs, metrics, and a debug container that joins its namespaces: `docker run --pid container:x --network container:x busybox`.)

### Q: An AI assistant produced this Dockerfile for a Go API. Review it.
**Mode:** ai-pair

```dockerfile
FROM golang:1.23 AS build
WORKDIR /src
COPY . .
RUN go build -o app .

FROM scratch
COPY --from=build /src /src
CMD ["/src/app"]
```

The assistant says "multi-stage, so it is minimal".

Problems:
1. `COPY --from=build /src /src` copies the whole source tree (and any
   secrets, `.git`, test data) into the final image. Copy only the binary.
2. `golang:1.23` is Debian-based with gcc, so cgo is on by default and the
   binary is dynamically linked: it will fail in `scratch` with "no such file
   or directory". Set `CGO_ENABLED=0`.
3. `COPY . .` before the build: every code change re-downloads modules. Copy
   `go.mod`/`go.sum`, run `go mod download`, then copy the code.
4. No `.dockerignore`, no non-root user, no CA certificates if the API calls
   HTTPS services.

Fixed:

```dockerfile
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/app .

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/app /app
USER 65534
ENTRYPOINT ["/app"]
```

How I verify: build, `docker image inspect -f '{{.Size}}'` and `docker history`
(one small layer for the binary, no `/src`), run it and curl an endpoint, call
an HTTPS dependency once, and `docker run --rm --entrypoint /bin/sh img` must
fail (no shell shipped).

**Follow-ups:**
- The service needs a writable /tmp in scratch. What do you do? (Mount a tmpfs at run time or create the folder in the builder and copy it with the right owner.)
- How would you keep a way to debug in production? (A separate `--target debug` image based on alpine, or ephemeral debug containers.)
