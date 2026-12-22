package notesapi

import (
	"fmt"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
)

// Metrics counts requests by status code.
type Metrics struct {
	mu       sync.Mutex
	byCode   map[int]*atomic.Uint64
	inFlight atomic.Int64
}

// NewMetrics returns empty metrics.
func NewMetrics() *Metrics {
	return &Metrics{byCode: map[int]*atomic.Uint64{}}
}

// Inc adds one to code's counter.
func (m *Metrics) Inc(code int) {
	m.mu.Lock()
	c, ok := m.byCode[code]
	if !ok {
		c = new(atomic.Uint64)
		m.byCode[code] = c
	}
	m.mu.Unlock()
	c.Add(1)
}

// Count returns code's counter.
func (m *Metrics) Count(code int) uint64 {
	m.mu.Lock()
	c, ok := m.byCode[code]
	m.mu.Unlock()
	if !ok {
		return 0
	}
	return c.Load()
}

// InFlight returns requests in flight.
func (m *Metrics) InFlight() int64 {
	return m.inFlight.Load()
}

// Middleware counts requests.
func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.inFlight.Add(1)
		defer m.inFlight.Add(-1)
		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		m.Inc(rec.Code())
	})
}

// ServeHTTP renders Prometheus text format.
func (m *Metrics) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	codes := make([]int, 0, len(m.byCode))
	values := make(map[int]uint64, len(m.byCode))
	for code, c := range m.byCode {
		codes = append(codes, code)
		values[code] = c.Load()
	}
	m.mu.Unlock()
	slices.Sort(codes)

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	fmt.Fprintln(w, "# HELP http_requests_total Total HTTP requests by status code.")
	fmt.Fprintln(w, "# TYPE http_requests_total counter")
	for _, code := range codes {
		fmt.Fprintf(w, "http_requests_total{code=\"%d\"} %d\n", code, values[code])
	}
	fmt.Fprintln(w, "# HELP http_requests_in_flight HTTP requests being served right now.")
	fmt.Fprintln(w, "# TYPE http_requests_in_flight gauge")
	fmt.Fprintf(w, "http_requests_in_flight %d\n", m.inFlight.Load())
}
