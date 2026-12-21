# syntax=docker/dockerfile:1
# from-scratch server image. Build context is the repo root:
#   docker build -f deploy/Dockerfile --build-arg VERSION=$(git describe --always --dirty) -t fromscratch .
#
# Go 1.27 builds the go 1.26 module fine, and d2 v0.12 needs go >= 1.27.4.
ARG GO_VERSION=1.27

# ---- d2 (diagram renderer, called by the server to turn .d2 into SVG) ----
FROM golang:${GO_VERSION}-bookworm AS d2
ARG D2_VERSION=v0.12.0
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOBIN=/out go install -trimpath -ldflags "-s -w" github.com/d2lang/d2@${D2_VERSION}
# If d2 ever fails to build, comment the RUN above, the COPY --from=d2 below,
# and unset FS_D2_PATH: the server then serves diagrams without SVG.

# ---- Go binaries ----
FROM golang:${GO_VERSION}-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY backend/ backend/
COPY cli/ cli/
COPY ui/ ui/
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/fromscratch-server ./backend/cmd/server && \
    CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/fromscratch ./cli/cmd/fromscratch

# ---- runtime ----
FROM debian:bookworm-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates wget \
 && rm -rf /var/lib/apt/lists/* \
 && useradd --system --uid 10001 --user-group --home-dir /app --no-create-home --shell /usr/sbin/nologin fromscratch
COPY --from=build /out/fromscratch-server /out/fromscratch /usr/local/bin/
COPY --from=d2 /out/d2 /usr/local/bin/d2
COPY content/ /app/content/
COPY ui/ /app/ui/
WORKDIR /app
ENV FS_ADDR=:8080 \
    FS_CONTENT_DIR=/app/content \
    FS_UI_DIR=/app/ui \
    FS_D2_PATH=/usr/local/bin/d2
USER fromscratch
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1
ENTRYPOINT ["fromscratch-server"]
CMD ["serve"]
