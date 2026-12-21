# Lab env "go:1.26": Go toolchain, offline, race detector ready.
FROM golang:1.26
ENV GOTOOLCHAIN=local \
    GOPROXY=off \
    GOFLAGS=-mod=mod \
    CGO_ENABLED=1 \
    GOTELEMETRY=off
# Warm the build cache so the first `go test` / `go test -race` in a lab is fast.
RUN go build std && go build -race std && mkdir -p /tmp/warm && cd /tmp/warm \
 && printf 'module warm\n\ngo 1.26\n' > go.mod \
 && printf 'package warm\nimport ("net/http";"encoding/json";"sync";"context";"log/slog";"testing")\nvar _ = http.StatusOK\nvar _ = json.Marshal\nvar _ sync.Mutex\nvar _ = context.Background\nvar _ = slog.Info\nvar _ testing.T\n' > w.go \
 && printf 'package warm\nimport "testing"\nfunc TestW(t *testing.T){}\n' > w_test.go \
 && go test ./... && go test -race ./... && go vet ./... && cd / && rm -rf /tmp/warm
WORKDIR /lab
CMD ["sleep", "infinity"]
