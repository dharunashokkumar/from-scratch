package notesapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"
)

// Healthz is the liveness probe.
func Healthz(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}

// Readiness is the readiness probe.
type Readiness struct {
	ready atomic.Bool
	Check func(ctx context.Context) error
}

// SetReady flips readiness.
func (rd *Readiness) SetReady(v bool) { rd.ready.Store(v) }

// ServeHTTP answers /readyz.
func (rd *Readiness) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !rd.ready.Load() {
		http.Error(w, "not ready: starting", http.StatusServiceUnavailable)
		return
	}
	if rd.Check != nil {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if err := rd.Check(ctx); err != nil {
			http.Error(w, "not ready: "+err.Error(), http.StatusServiceUnavailable)
			return
		}
	}
	fmt.Fprintln(w, "ready")
}

// NewServer wires the service.
func NewServer(logger *slog.Logger, m *Metrics, rd *Readiness) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", Healthz)
	mux.Handle("GET /readyz", rd)
	mux.Handle("GET /metrics", m)
	mux.HandleFunc("GET /notes", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "[]")
	})
	return RequestID(AccessLog(logger)(m.Middleware(mux)))
}
