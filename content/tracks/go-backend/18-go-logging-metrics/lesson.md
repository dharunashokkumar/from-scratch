---
id: go-logging-metrics
title: "Logs, metrics and health checks: log/slog, /metrics, pprof, /healthz and /readyz"
track: go-backend
level: 2
minutes: 55
prerequisites: [go-routing-middleware, go-sync-race]
skills: [log-slog, structured-logging, request-id, prometheus-metrics, red-method, pprof, health-checks]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
When Anu's notes API is slow at 2 a.m., you cannot attach a debugger to
production. You have three windows into the running process: **logs** (what
happened to each request), **metrics** (how many, how fast, how many failed,
over time) and **profiles** (where the CPU and memory go). Kubernetes and load
balancers also ask your service two questions all day: "are you alive?"
(`/healthz`) and "may I send you traffic?" (`/readyz`). Every SRE and backend
interview touches these, and every on-call shift depends on them.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Anu's API is a **hospital ward**.
- The **logbook** at the nurses' desk gets **one line per patient visit**:
  time, patient number, what was done, how it went. A good logbook uses the
  **same columns every time** so anyone can search it (structured logs), not
  free-form stories.
- Every patient gets a **wristband number** at the door (request ID); every
  logbook line and every lab sample carries it, so you can follow one patient
  through the whole hospital.
- On the wall is a **scoreboard** with **tally counters** (patients seen, by
  outcome), a **people-in-the-room display** that goes up and down, and a
  **wait-time chart** sorted into boxes (under 5 minutes, under 1 hour, ...).
  The inspector (Prometheus) walks past every 15 seconds and copies the board.
- Two questions from the hospital manager: "is the ward's light on?" (alive)
  and "can it take new patients right now?" (ready). A ward can be alive but
  full: then you stop sending patients, you do not demolish the ward.

- log line = one line in the logbook (one event)
- `slog` attribute `"status", 404` = one column in the logbook
- log level (DEBUG < INFO < WARN < ERROR) = how serious the line is; the desk can ignore the low ones
- request ID = the wristband number (ties together every line about one request)
- counter = a tally clicker that only goes up (requests served)
- gauge = the people-in-the-room display (goes up and down: requests in flight)
- histogram = the wait-time chart with boxes ("buckets": <= 5 ms, <= 50 ms, ...)
- `/metrics` = the scoreboard on the wall, in a format the inspector can read
- Prometheus = the inspector who copies the board every 15 s (it PULLS)
- `/healthz` (liveness) = "is the light on?" no -> restart the process
- `/readyz` (readiness) = "can you take patients?" no -> stop sending traffic, do not restart
- pprof = an X-ray of the running program (where CPU time and memory go)

Kinds of signal, and what each answers:

```
signal          example                                     answers                        cost
--------------  ------------------------------------------  -----------------------------  -------------------
log line        {"msg":"request","path":"/notes/7",          what happened to THIS request  per request, big
                 "status":404,"request_id":"bf7c..."}
counter         http_requests_total{code="404"} 17           how many, ever (rate = /sec)   tiny, fixed
gauge           http_requests_in_flight 3                    how many right now             tiny, fixed
histogram       http_request_duration_seconds_bucket{...}    how slow (p50, p99)            one counter/bucket
profile         /debug/pprof/profile?seconds=30              which FUNCTIONS burn CPU/RAM   on demand only
liveness        GET /healthz -> 200 "ok"                     restart me?                    must be cheap
readiness       GET /readyz -> 503 "not ready: db down"      send me traffic?               may check deps

RED method for every service: Rate (requests/sec), Errors (5xx/sec), Duration (latency histogram)
```

🎬 **What the program does, step by step.** The server is
`RequestID(AccessLog(logger)(m.Middleware(mux)))`. It starts, becomes ready
two seconds later, and gets three requests.

```
event / Go line                              state after it
-------------------------------------------  ------------------------------------------------------------
logger := NewLogger(os.Stdout, Info)         JSON handler, level INFO, every line gets service=notes-api
m := NewMetrics()                            byCode = {}            inFlight = 0
rd := &Readiness{}                           ready = false
logger.Info("listening", "addr", ":8080")    stdout: {"level":"INFO","msg":"listening","service":"notes-api",
                                                      "addr":":8080",...}
Kubelet: GET /healthz                        RequestID: no header -> id "91393d..." -> ctx, response header
                                             AccessLog: start timer, wrap w
                                             Metrics: inFlight 0 -> 1
                                             Healthz writes "ok\n" (200)
                                             Metrics: inFlight 1 -> 0, byCode {200: 1}
                                             AccessLog: status 200 < 500 -> INFO line, request_id 91393d...
Kubelet: GET /readyz                         Readiness: ready == false -> 503 "not ready: starting"
                                             byCode {200: 1, 503: 1}; log line level ERROR (status >= 500)
                                             Kubernetes keeps this pod OUT of the Service (no traffic)
after 2 s: rd.SetReady(true)                 ready = true; stdout: {"msg":"ready",...}
Kubelet: GET /readyz                         Check == nil -> 200 "ready"; byCode {200: 2, 503: 1}
                                             pod is now added to the Service: traffic starts
Anu: GET /notes, X-Request-ID: anu-test-1    validID("anu-test-1") = true -> id kept, echoed in response
                                             handler -> "[]\n" 200; byCode {200: 3, 503: 1}
                                             log: {"path":"/notes","status":200,"request_id":"anu-test-1",..}
Prometheus: GET /metrics                     Metrics: inFlight 0 -> 1 (this request itself)
                                             ServeHTTP: lock, copy {200:3, 503:1}, unlock, sort codes
                                             body: http_requests_total{code="200"} 3
                                                   http_requests_total{code="503"} 1
                                                   http_requests_in_flight 1
                                             then byCode {200: 4, 503: 1}, inFlight 1 -> 0
```

What if `/healthz` also pinged the database? A short database outage would
make every pod fail liveness, Kubernetes would **restart all of them at once**,
and a 30-second blip becomes a full outage while every pod reconnects.

## Learn

### 1. From `log` to `log/slog`

The classic `log` package prints a timestamp and a string. `log/slog`
(Go 1.21) prints **structured** records: a message plus key-value
attributes, as text or JSON. Real run:

```go
log.Println("server started on port", 8080)
log.Printf("GET /notes/7 -> 404 in %dms", 3)
slog.Info("server started", "port", 8080)

text := slog.New(slog.NewTextHandler(os.Stdout, nil))
text.Info("server started", "port", 8080, "env", "dev")

js := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
js.Info("server started", "port", 8080, "env", "dev")
js.Debug("config loaded", "db_pool", 10)
js.Warn("slow request", "path", "/notes", "duration_ms", 812)
js.Error("db query failed", "err", context.DeadlineExceeded, "query", "list_notes")
```

```
2026/12/21 15:41:53 server started on port 8080
2026/12/21 15:41:53 GET /notes/7 -> 404 in 3ms
2026/12/21 15:41:53 INFO server started port=8080
time=2026-12-21T15:41:53.329Z level=INFO msg="server started" port=8080 env=dev
{"time":"2026-12-21T15:41:53.329401534Z","level":"INFO","msg":"server started","port":8080,"env":"dev"}
{"time":"2026-12-21T15:41:53.329405698Z","level":"DEBUG","msg":"config loaded","db_pool":10}
{"time":"2026-12-21T15:41:53.329408722Z","level":"WARN","msg":"slow request","path":"/notes","duration_ms":812}
{"time":"2026-12-21T15:41:53.329412647Z","level":"ERROR","msg":"db query failed","err":"context deadline exceeded","query":"list_notes"}
```

Why it matters: "find every 404 on /notes/7 in the last hour" is a query on
the `status` and `path` fields, not a regex over sentences. Log systems (Loki,
Elasticsearch, CloudWatch) index JSON fields. Use the **text** handler on your
laptop, **JSON** in production.

### 2. Levels, `With` and groups

1. **Levels**: `Debug` < `Info` < `Warn` < `Error`. The handler drops records
   below `HandlerOptions.Level`. A logger at `LevelWarn` printed only
   `{"level":"WARN","msg":"only warnings and errors pass"}`; its `Info` call
   printed nothing.
2. **`With`** returns a child logger that adds attributes to every line. Real
   run of `js.With("service", "notes-api", "request_id", "7f3a9c")`:
   ```
   {"time":"2026-12-21T15:41:53.329450633Z","level":"INFO","msg":"request","service":"notes-api","request_id":"7f3a9c","method":"GET","status":200}
   ```
3. **Groups** nest attributes: `WithGroup("user").Info("login", "id", 42,
   "name", "Anu")` gave `"user":{"id":42,"name":"Anu"}`.
4. **Typed attributes** like `slog.String("method", "GET")`,
   `slog.Int("status", 200)` and `logger.LogAttrs(ctx, level, msg, attrs...)`
   avoid allocations on hot paths and catch type mistakes.
5. A **missing value** is a bug: `logger.Info("odd args", "port")` printed
   `{"msg":"odd args","!BADKEY":"port"}`, and `go vet` warned
   `call to slog.Logger.Info missing a final value`. Run `go vet` in CI.

### 3. One access log line per request, with a request ID

Put two middlewares (lesson 14) in front of everything:

1. **RequestID**: keep a valid incoming `X-Request-ID` (a load balancer or the
   calling service may have set one) or generate 16 random hex characters;
   echo it in the response; store it in the context with
   `context.WithValue(r.Context(), requestIDKey{}, id)` and call
   `next.ServeHTTP(w, r.WithContext(ctx))`. The unexported key type means no
   other package can collide with your key.
2. **AccessLog**: start a timer, wrap `w` in the status recorder, call next,
   then log one line with method, path, status, bytes, `duration_ms` and the
   request ID. Level `ERROR` for 5xx.

RequestID must be **outside** AccessLog, or the log line cannot see the id.
Real output of the finished lab server:

```
{"time":"2026-12-21T15:46:06.857509Z","level":"INFO","msg":"request","service":"notes-api","method":"GET","path":"/notes","status":200,"bytes":3,"duration_ms":0,"request_id":"anu-test-1"}
{"time":"2026-12-21T15:46:06.864968355Z","level":"INFO","msg":"request","service":"notes-api","method":"GET","path":"/notes/7","status":404,"bytes":19,"duration_ms":0,"request_id":"bf7c0d67c71e0229"}
{"time":"2026-12-21T15:46:06.874568628Z","level":"INFO","msg":"request","service":"notes-api","method":"GET","path":"/notes","status":200,"bytes":3,"duration_ms":0,"request_id":"edf769e7c5e6596d"}
```

The third request was sent with `Authorization: Bearer secret-token-123` and
`?token=abc`. Neither appears, because the middleware logs `r.URL.Path`
only and never headers.

### 4. What NOT to log

Logs are copied to many places and read by many people, and they live for
months. Never log: passwords, tokens, API keys, session cookies, the
`Authorization` header, full request bodies, card numbers, or personal data
you do not need. Query strings often carry tokens (`?token=...`), so log the
path. Also validate incoming IDs before logging them: the lab's `validID`
rejects newlines so a client cannot inject fake log lines. And keep levels
honest: a busy service logging every cache hit at `INFO` costs real money in
log storage.

### 5. Metrics: counters, gauges, histograms, and RED

Logs tell stories about single requests; metrics are cheap numbers over time.

1. **Counter**: only goes up (`http_requests_total`). Prometheus computes the
   per-second rate with `rate(http_requests_total[5m])`. A restart resets it to
   0, and `rate` handles that.
2. **Gauge**: goes up and down (`http_requests_in_flight`, queue length, memory).
3. **Histogram**: counts observations into buckets so you can estimate p50 /
   p99 latency. Averages hide the slow 1% of users; percentiles do not.

The **RED method** says every request-driven service needs at least **R**ate,
**E**rrors and **D**uration. With labels by status code you get Rate and
Errors from one counter. Keep label values from a small fixed set: never put a
user ID or a full URL with IDs in a label, or you create millions of series
(a "cardinality explosion").

### 6. `/metrics` by hand, in Prometheus text format

The format is plain text: optional `# HELP` and `# TYPE` lines, then
`name{label="value"} number`, one sample per line. The official client
library (`prometheus/client_golang`) writes it for you, but the format is so
simple that the lab writes it with `fmt.Fprintf` and atomic counters. Real
output from the lab server:

```
$ curl -s localhost:8080/metrics
# HELP http_requests_total Total HTTP requests by status code.
# TYPE http_requests_total counter
http_requests_total{code="200"} 4
http_requests_total{code="404"} 1
http_requests_total{code="503"} 1
# HELP http_requests_in_flight HTTP requests being served right now.
# TYPE http_requests_in_flight gauge
http_requests_in_flight 1
```

`in_flight` is 1 because the `/metrics` request itself was being served. A
histogram adds cumulative buckets with an `le` ("less or equal") label, a sum
and a count. A real run of a tiny hand-made histogram after requests of 3, 4,
20, 40, 120, 800 and 2500 ms:

```
# TYPE http_request_duration_seconds histogram
http_request_duration_seconds_bucket{le="0.005"} 2
http_request_duration_seconds_bucket{le="0.05"} 4
http_request_duration_seconds_bucket{le="0.25"} 5
http_request_duration_seconds_bucket{le="1"} 6
http_request_duration_seconds_bucket{le="+Inf"} 7
http_request_duration_seconds_sum 3.487
http_request_duration_seconds_count 7
```

Read it step by step: 2 requests took at most 5 ms; 4 (the same 2 plus 2
more) at most 50 ms; all 7 at most +Inf. Buckets are **cumulative**.

Concurrency rule: handlers run in parallel (lesson 13), so counters must be
`sync/atomic` types or sit behind a mutex. And never write to the
`ResponseWriter` while holding the metrics lock: a slow client would freeze
every request that wants to count itself.

### 7. expvar and pprof: built-in debug endpoints

1. **expvar**: `expvar.NewInt("notes_created")` publishes a variable at
   `/debug/vars` as JSON, together with `cmdline` and `memstats`. Real run:
   `"notes_created": 3`.
2. **pprof**: `import _ "net/http/pprof"` registers `/debug/pprof/` on
   `http.DefaultServeMux`. The index lists `allocs`, `block`, `cmdline`,
   `goroutine`, `heap`, `mutex`, `profile`, `symbol`, `threadcreate` and
   `trace`. Grab a 30-second CPU profile with
   `go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30`, or a
   heap snapshot. Real start of `go tool pprof -top` on a heap profile:
   ```
   Type: inuse_space
   Showing nodes accounting for 1569.68kB, 100% of 1569.68kB total
         flat  flat%   sum%        cum   cum%
     544.67kB 34.70% 34.70%   544.67kB 34.70%  net.open
        513kB 32.68% 67.38%      513kB 32.68%  runtime.mallocgc
   ```
3. Both register on the **default** mux. Serve that mux on a separate,
   private address (`localhost:6060`) and your API on your own mux. In the
   real run, `localhost:8080/debug/pprof/` returned 404 because the API used
   its own mux. Never expose pprof to the internet: it leaks internals and a
   profile request costs CPU.

### 8. Liveness vs readiness

1. **Liveness** (`/healthz`): "is this process stuck?" Return 200 if the
   process can answer at all. Check nothing external. Failing it makes the
   orchestrator **restart** the container.
2. **Readiness** (`/readyz`): "should traffic come here right now?" Return 503
   while starting (before the DB pool is ready), while a critical dependency is
   down, and while **shutting down** (lesson 17 flips it to false first so the
   load balancer drains you). Failing it only takes the instance **out of
   rotation**. Give dependency checks a short timeout.

Real run against the lab server right after start, and two seconds later:

```
$ curl -s -w " [%{http_code}]" localhost:8080/healthz
ok
 [200]
$ curl -s -w " [%{http_code}]" localhost:8080/readyz
not ready: starting
 [503]
$ curl -s -w " [%{http_code}]" localhost:8080/readyz
ready
 [200]
```

## Do it
Open the lab. You build a JSON `slog` logger with a fixed `service` field, a
`RequestID` middleware that keeps safe incoming IDs and stores the id in the
context, an `AccessLog` middleware that logs method, path, status, bytes,
duration and request ID (and never the token the test sends), request counters
by status code with atomics under `-race`, a hand-written Prometheus `/metrics`
endpoint, and `/healthz` vs `/readyz` wired into one server.

## Check yourself
The quiz covers structured vs plain logs, levels, what must never be logged,
counter vs gauge vs histogram, the RED method, reading Prometheus text format,
label cardinality, where pprof should be served, and liveness vs readiness.

## Interview angle
SRE and backend interviews ask "how would you know your service is unhealthy?"
and "what is the difference between liveness and readiness?". A strong answer
names RED metrics (rate, errors, duration histogram with p99), structured logs
with a request ID to correlate a single request, alerts on symptoms (error
rate, latency) not causes, low-cardinality labels, no secrets in logs, pprof on
a private port, and a liveness check that never depends on the database.
