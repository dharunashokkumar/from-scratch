### Q: What are go.mod and go.sum, and which of them do you commit?
**Mode:** no-ai

`go.mod` is the module's identity card: the module path (`module
github.com/acme/orders`), the minimum Go version (`go 1.26`), and a `require`
line for every dependency with its exact version. `go.sum` holds a cryptographic
hash of every module version that was downloaded, so the next build (on a
teammate's laptop or in CI) can prove it got the same bytes and not a tampered
copy. Commit **both**. `go mod tidy` adds missing requirements and removes
unused ones; run it before committing. Versions are chosen by "minimal version
selection": Go picks the lowest version that satisfies every `require`, so
builds are repeatable without a lock file.

**Follow-ups:**
- What does `GOPROXY` do? (Where modules are downloaded from; `proxy.golang.org` by default, `off` in an offline build.)
- Where do downloaded modules live on disk? (`$GOPATH/pkg/mod`, read-only, shared by all projects.)
- What is `GOPATH` used for today, now that code can live anywhere? (Module cache and `go install` binaries.)

### Q: How would you build a Go service for an ARM64 server from an x86 laptop?
**Mode:** no-ai

Set the target with environment variables for one command:
`CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o api-arm64 ./cmd/api`.
Go ships a cross-compiler for every target (`go tool dist list` shows 47
pairs), so nothing extra is installed. `CGO_ENABLED=0` matters: with cgo on, Go
would need a C cross-compiler for ARM and would link libc dynamically. I would
verify the output with `go version -m api-arm64` (shows GOOS/GOARCH) or
`file api-arm64`, and run it on the target or under QEMU in CI. For Docker,
`docker buildx build --platform linux/arm64,linux/amd64` with a Dockerfile that
uses `$TARGETOS`/`$TARGETARCH` builds both images.

**Follow-ups:**
- The ARM binary says "Exec format error" on your laptop. Is it broken? (No, wrong CPU for this machine.)
- What changes if the service uses SQLite through cgo? (You need a C cross toolchain, or a pure-Go driver.)

### Q: Why are Docker images for Go services so small, and how do you make one?
**Mode:** no-ai

A Go binary built with `CGO_ENABLED=0` is static: the runtime, the garbage
collector and every package are inside one file and it needs no shared
libraries (`ldd` says "not a dynamic executable"). So the final image needs only
that file, plus CA certificates if it calls HTTPS and timezone data if it uses
time zones. Use a multi-stage Dockerfile: stage 1 `FROM golang:1.26` runs
`go build`, stage 2 `FROM scratch` or `gcr.io/distroless/static` copies only
the binary. The image drops from about 1 GB to about 10 MB, starts fast, and
has no shell or package manager for an attacker to use. `-ldflags="-s -w"`
strips debug symbols to shrink it further (8.0 MB to 5.6 MB for a small HTTP
server).

**Follow-ups:**
- What breaks in a `scratch` image that you might not expect? (No CA certs for HTTPS, no /etc/passwd user, no shell to `docker exec` into.)
- How do you embed the git commit into the binary? (`-ldflags "-X main.version=$(git rev-parse --short HEAD)"`, or read `debug.ReadBuildInfo()` which already holds VCS info.)

### Q: What do `go vet` and `gofmt` do, and where do they belong?
**Mode:** no-ai

`gofmt` rewrites code into the one official layout (tabs, spacing, import
grouping). It never changes behaviour, so teams never argue about style and
diffs stay small. `go vet` is a static checker: it finds code that compiles but
is almost certainly wrong, such as a `Printf("%d", "text")` verb mismatch,
copying a `sync.Mutex`, unreachable code, or a struct tag typo. Both run in CI
on every pull request (`test -z "$(gofmt -l .)"` and `go vet ./...`), usually
next to `go test -race ./...` and a linter like `staticcheck` or
`golangci-lint`. Editors run gofmt on save.

**Follow-ups:**
- Why does Go make an unused variable a compile error instead of a vet warning? (Dead code hides bugs; the language designers chose strictness.)
- What is the difference between `go vet` and `staticcheck`? (vet is conservative and ships with Go; staticcheck has many more checks.)

### Q: An AI assistant wrote this Dockerfile for a Go HTTP API. The container exits at once with "exec /api: no such file or directory". What is wrong?
**Mode:** ai-pair

```dockerfile
FROM golang:1.26 AS build
WORKDIR /src
COPY . .
RUN go build -o /api .

FROM scratch
COPY --from=build /api /api
ENTRYPOINT ["/api"]
```

The file `/api` is there; the confusing error is about its **loader**. In the
`golang` image cgo is enabled by default, and a program that imports `net`
(every HTTP server does) gets linked against glibc dynamically. I checked this
in the Go 1.26 image: `go build` of a tiny `net/http` server gives a binary that
`ldd` shows needing `libc.so.6` and `/lib64/ld-linux-x86-64.so.2`. A `scratch`
image has no `/lib64/ld-linux-x86-64.so.2`, so the kernel cannot start the
program and reports "no such file or directory".

Fix: build a static binary: `RUN CGO_ENABLED=0 go build -o /api .`. Also:
- copy `go.mod`/`go.sum` and run `go mod download` before `COPY . .`, so the
  dependency layer is cached between builds;
- add CA certificates (`COPY --from=build /etc/ssl/certs/ca-certificates.crt
  /etc/ssl/certs/`) if the API calls HTTPS services;
- run as a non-root user (`USER 65534:65534`).

How I prove it: `docker run --rm --entrypoint ldd <build-stage-image> /api`
before and after (dynamic vs "not a dynamic executable"), then start the final
image and `curl localhost:8080/healthz`.

**Follow-ups:**
- Would `FROM alpine` have worked with the original binary? (No: Alpine uses musl, not glibc, so the same loader is missing.)
- Why might the AI's version work on the author's laptop? (They ran the binary on a glibc host, not inside scratch.)
