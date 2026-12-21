### Q: How would you add observability to a Go HTTP service from scratch?
**Mode:** no-ai

1. **Structured logs** with `log/slog` and a JSON handler to stdout; a
   `service` attribute on every line; one access-log line per request (method,
   route, status, bytes, duration, request ID) from middleware; ERROR only for
   real failures.
2. **Request IDs**: accept a valid incoming `X-Request-ID` or generate one,
   return it in the response, put it in the context, include it in every log
   line and pass it on to downstream calls.
3. **Metrics** (RED): a request counter labelled by method, route pattern and
   status code; a latency histogram; an in-flight gauge; plus runtime metrics.
   Expose `/metrics` for Prometheus, keep label cardinality low.
4. **Health**: `/healthz` (liveness, no dependencies) and `/readyz`
   (readiness, checks critical dependencies with a short timeout, false during
   startup and shutdown).
5. **Profiling**: `net/http/pprof` on a private port for CPU, heap and
   goroutine profiles.
6. Then alerts on symptoms: error ratio and p99 latency over SLO, not CPU.

**Follow-ups:**
- How do you correlate a slow request across three services? (Propagate the request or trace ID; distributed tracing with OpenTelemetry spans.)
- Why label by route pattern instead of the raw path? (/notes/1, /notes/2 ... would each be a new series.)

### Q: What is the difference between liveness and readiness probes, and what goes wrong if you mix them up?
**Mode:** no-ai

Liveness answers "is this process broken beyond self-repair?"; failing it
makes Kubernetes kill and restart the container. Readiness answers "should
this instance get traffic now?"; failing it removes the pod from the Service
endpoints without restarting it. Liveness should check almost nothing (can the
HTTP server answer?). Readiness can check the DB pool, required config and
whether the app is draining for shutdown. If liveness checks the database, a
DB blip restarts every pod at the same moment: cold caches, a thundering herd
of reconnects, and a small incident turns into a full outage. If there is no
readiness probe, pods get traffic before they are warmed up and during
shutdown, producing 502s on every deploy.

**Follow-ups:**
- What is a startup probe for? (Slow-starting apps: it holds off liveness until the first success.)
- How does readiness interact with graceful shutdown? (Flip ready to false on SIGTERM, wait for the load balancer to notice, then Shutdown the server.)

### Q: Explain counters, gauges and histograms, and how you would get p99 latency.
**Mode:** no-ai

A counter only goes up (requests, errors, bytes sent); you query its rate.
A gauge is a current value that goes up and down (in-flight requests, queue
depth, memory). A histogram counts observations into cumulative buckets (`le`
labels) plus a sum and count; from the buckets Prometheus estimates
quantiles: `histogram_quantile(0.99, sum by (le)
(rate(http_request_duration_seconds_bucket[5m])))`. Buckets must be chosen to
bracket your SLO (for example 50 ms, 100 ms, 250 ms, 500 ms, 1 s), because
the estimate is only as fine as the buckets. Averages hide tail latency: a
service with 99 fast requests and one 10-second request has a fine average and
an angry user.

**Follow-ups:**
- Why are histograms better than client-side summaries in a fleet of pods? (Histogram buckets can be summed across instances; precomputed quantiles cannot.)
- How do you count errors? (A label on the request counter, status class 5xx; error ratio = 5xx rate / total rate.)

### Q: An AI assistant wrote this metrics and logging middleware for Anu's notes API. Review it.
**Mode:** ai-pair

```go
var counts = map[string]int{}

func Observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		counts[r.URL.String()]++
		slog.Info(fmt.Sprintf("handled %s %s auth=%s in %v",
			r.Method, r.URL.String(), r.Header.Get("Authorization"), time.Since(start)))
	})
}

func metrics(w http.ResponseWriter, r *http.Request) {
	for k, v := range counts {
		fmt.Fprintf(w, "requests{url=%s} %d\n", k, v)
	}
}
```

Problems:
1. `counts` is a plain map written by concurrent handler goroutines: a data
   race that can crash with "concurrent map writes", and `metrics` reads it
   while others write.
2. Keyed by the full URL: every note ID and query string becomes a new series
   (cardinality explosion), and query strings may contain tokens.
3. It never captures the status code, so it cannot count errors (no RED).
4. It logs the `Authorization` header: a credential leak into log storage.
5. `fmt.Sprintf` inside `slog.Info` throws away structure; nothing can be
   queried by status or path.
6. The `/metrics` output is not valid Prometheus format: label values must be
   quoted, there are no `# TYPE` lines, and map order is random.

Fix: wrap `w` in a status recorder; count with atomics (or a mutex-guarded
map of `*atomic.Uint64`) keyed by status code and route pattern; log with
`logger.LogAttrs(ctx, level, "request", slog.String("method", ...),
slog.String("path", r.URL.Path), slog.Int("status", ...),
slog.Int64("duration_ms", ...))` and no headers; render `/metrics` with HELP and
TYPE lines, quoted labels and sorted keys. Prove it: `go test -race` with 100
concurrent requests through `httptest.NewServer` (the original fails), a test
that sends `Authorization: Bearer secret` and asserts the log buffer does not
contain "secret", and a regex test that every `/metrics` line is a valid sample.

**Follow-ups:**
- How would you get the route pattern instead of the path in Go 1.22+? (r.Pattern is set by ServeMux after routing, readable in middleware after next returns.)
- Would you write the exposition format by hand in production? (Usually not: use prometheus/client_golang; by hand is fine to learn it or in a dependency-free tool.)

### Q: Production memory keeps growing in your Go service. How do you investigate?
**Mode:** no-ai

1. Confirm with metrics: process RSS and `go_memstats_heap_inuse_bytes`
   over time, and `go_goroutines` (a goroutine leak often looks like a memory
   leak).
2. Take two heap profiles some minutes apart from the private pprof port:
   `go tool pprof -base old.pb.gz new.pb.gz` shows what grew.
3. Check `/debug/pprof/goroutine?debug=1` for thousands of goroutines stuck in
   the same place (a channel send nobody receives, a missing context cancel,
   an unclosed response body).
4. Look at the top allocators with `-sample_index=inuse_space` vs
   `alloc_space`.
5. Fix, then prove it with a test that counts goroutines or a benchmark, and
   watch the metric after deploy.

**Follow-ups:**
- What is the difference between inuse_space and alloc_space? (Memory held now vs total allocated since start; the second finds GC pressure.)
- What does GOMEMLIMIT do? (Gives the GC a soft memory limit so it collects harder before the container is OOM-killed.)
