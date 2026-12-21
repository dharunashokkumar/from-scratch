### Q: What is http.Handler, and how do HandlerFunc and ServeMux relate to it?
**Mode:** no-ai

`http.Handler` is an interface with one method, `ServeHTTP(http.ResponseWriter,
*http.Request)`. Everything in `net/http` that answers requests is a Handler:
- `http.HandlerFunc` is a function type whose `ServeHTTP` calls the function,
  so any `func(w, r)` can be converted into a Handler. `mux.HandleFunc(p, f)`
  is `mux.Handle(p, http.HandlerFunc(f))`.
- `http.ServeMux` is a Handler too: its `ServeHTTP` matches `r.URL.Path`
  against registered patterns and calls the chosen handler. That is why the
  mux can be passed to `ListenAndServe`, wrapped by middleware, or tested with
  `mux.ServeHTTP(rec, req)`.
A struct handler is useful when the handler needs dependencies (a DB pool, a
logger): put them in fields instead of globals.

**Follow-ups:**
- Why is a one-method interface such a good design here? (Anything can be a handler, and middleware is just a Handler that wraps a Handler.)
- What does passing nil to ListenAndServe do, and why avoid it? (Uses the global DefaultServeMux, which any imported package can register routes on, including net/http/pprof.)

### Q: How does a Go HTTP server handle many requests at once? What does that mean for your code?
**Mode:** no-ai

The server's accept loop starts a new goroutine for each connection, and the
handler runs inside it. Goroutines are cheap (a few KB of stack), so thousands
of slow requests do not block each other. The consequence is that handlers
run concurrently: a shared `map` or counter written by handlers is a data race
and can crash with "concurrent map writes". Protect shared state with a
`sync.Mutex`/`RWMutex` or atomics, keep per-request data in local variables
or the request context, and run tests with `-race`, ideally with a test that
fires concurrent requests at `httptest.NewServer`.

**Follow-ups:**
- What limits the number of concurrent requests then? (Memory, file descriptors, downstream pools like the DB; you can add a semaphore middleware or MaxConns at the load balancer.)
- What timeouts should a production http.Server set? (ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout; the zero-value server has none, which allows slowloris attacks.)

### Q: Explain the rules for writing a response with http.ResponseWriter.
**Mode:** no-ai

Order is headers, status, body:
1. `w.Header().Set` only edits a header map.
2. `w.WriteHeader(code)` sends the status line and the headers. Only the first
   call counts; a second one is ignored and logged as "superfluous".
3. `w.Write` sends body bytes. If WriteHeader was not called, the first Write
   calls `WriteHeader(200)`. If Content-Type is unset, Go sniffs it from the
   first 512 bytes.
So any header set after the first Write or WriteHeader is lost, and you cannot
change the status after writing body bytes. `http.Error` writes a text error
but does not return from your function.

**Follow-ups:**
- How would a logging middleware learn the status code? (Wrap the ResponseWriter in a struct that records the code in WriteHeader and assumes 200 on the first Write: next lesson.)
- What happens if a handler panics after writing half the body? (net/http recovers the panic per connection, logs it, and closes the connection; the client sees a truncated response.)

### Q: An AI assistant wrote this handler for Anu's notes API. Review it.
**Mode:** ai-pair

```go
var hits = map[string]int{}

func hello(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "method not allowed", 405)
	}
	name := r.URL.Query()["name"][0]
	hits[name]++
	w.Write([]byte("hello, " + name))
	w.Header().Set("Content-Type", "text/plain")
}
```

Problems:
1. No `return` after `http.Error`: a POST gets the 405 text and then the
   greeting appended. Also no `Allow` header on the 405.
2. `r.URL.Query()["name"][0]` panics with index out of range when `name` is
   missing. Use `.Get("name")` and a default.
3. `hits` is a global map written by every request goroutine at once: a data
   race that can crash the process with "concurrent map writes". Guard it with
   a mutex (inside a struct handler, not a global).
4. The header is set after `Write`, so it is ignored.

Fix: return after the error with `w.Header().Set("Allow", "GET")` first, use
`Get` with a fallback, move `hits` into `type helloHandler struct { mu
sync.Mutex; hits map[string]int }`, and set headers before writing. Prove it
with a table test using `httptest.NewRecorder` (POST returns exactly
`method not allowed\n`, missing name returns 200) and a test that fires 50
concurrent requests at `httptest.NewServer` under `go test -race`; the
original version fails that test with a race report.

**Follow-ups:**
- Why might the race not show up in a quick manual curl test? (Races need overlapping requests; the detector only sees code paths that actually run concurrently.)
- How would you make hits observable without exposing the map? (A method that copies under the lock, or a /metrics endpoint: lesson 18.)

### Q: How do you test HTTP handlers in Go?
**Mode:** no-ai

Two levels from `net/http/httptest`:
- Unit: `httptest.NewRequest` + `httptest.NewRecorder`, call the handler (or
  `mux.ServeHTTP`) directly, assert `rec.Code`, headers and `rec.Body`. No
  sockets, very fast, great for table tests over many inputs.
- Integration: `httptest.NewServer(handler)` gives a real server on a random
  localhost port; use a normal `http.Client` against `srv.URL`. This covers
  real parsing, routing, middleware, keep-alive and concurrency.
Never bind a fixed port in tests, close the server with `defer srv.Close()`,
and close response bodies.

**Follow-ups:**
- When is NewRecorder not enough? (Behaviour that depends on the real connection: streaming, timeouts, http.Flusher/Hijacker, client redirects.)
- How do you test a handler that calls another HTTP service? (Point it at an httptest.NewServer that fakes that service.)
