# Lab env "go:1.26-postgres-17": PostgreSQL 17 (PID 1, trust auth, db "lab")
# plus the Go 1.26 toolchain and the pgx v5 driver in the module cache. Offline
# at lab time. Same image as /mnt/project-files/go-verify/build/go-pg, except
# the module cache is downloaded in a build stage instead of shipped.
FROM golang:1.26 AS mods
ENV GOTOOLCHAIN=local GOFLAGS=-mod=mod
COPY mod /tmp/warm
RUN cd /tmp/warm && go mod download all

FROM postgres:17
COPY --from=golang:1.26 /usr/local/go /usr/local/go
ENV PATH=/usr/local/go/bin:/root/go/bin:$PATH \
    GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=mod CGO_ENABLED=0 GOTELEMETRY=off \
    PGUSER=postgres PGDATABASE=lab \
    DATABASE_URL=postgres://postgres@localhost:5432/lab?sslmode=disable \
    POSTGRES_HOST_AUTH_METHOD=trust POSTGRES_DB=lab
COPY --from=mods /go/pkg/mod /root/go/pkg/mod
COPY mod /tmp/warm
RUN cd /tmp/warm && go build ./... && go build std && go vet ./... && cd / && rm -rf /tmp/warm && mkdir -p /lab
WORKDIR /lab
