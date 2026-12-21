### Q: What is a data race in Go, and how do you find and fix one?
**Mode:** no-ai

A data race is two goroutines accessing the same memory at the same time, at
least one of them writing, with nothing that orders the accesses (no mutex,
channel operation or atomic). The Go memory model gives racy programs no
guarantees: you get lost updates (`counter++` is read, add, write), torn
values, or for maps a `fatal error: concurrent map writes` that kills the
process and cannot be recovered. To find one: run tests with `-race`
(`go test -race ./...`), with tests that really run things in parallel (many
goroutines calling the handler). The report shows the two conflicting
accesses with full stacks and where each goroutine was created. Fixes: guard
the data with a `sync.Mutex` (or `RWMutex`) at every access including reads;
use `sync/atomic` for single counters; or confine the data to one goroutine and
send it messages. Then run `-race` with `-count` > 1 in CI.

**Follow-ups:**
- Why might the race detector miss a race? (It reports only races that happen during the run; untested paths stay invisible.)
- Is reading a map from many goroutines with no writers a race? (No, concurrent reads are fine; any concurrent write makes it a race.)
- When would you use sync.Map? (Mostly-read caches or keys written once by one goroutine and read by many; otherwise a plain map plus mutex is clearer.)

### Q: Memory and goroutine count grow all day on a Go service. How do you investigate?
**Mode:** no-ai

1. Confirm it is goroutines: the `go_goroutines` metric (or
   `runtime.NumGoroutine()`) rises steadily and never returns to its baseline.
2. Take a goroutine profile from the live process:
   `curl localhost:6060/debug/pprof/goroutine?debug=1` (net/http/pprof on an
   internal port) groups goroutines by identical stack with a count. Two
   samples a few minutes apart show which group grows.
3. Read the growing group's state and top frame: `[chan send]`,
   `[chan receive]`, `[select]`, `[sync.Mutex.Lock]` or an I/O wait, and the
   file:line in your code.
4. Typical causes: a worker sending its result on an unbuffered channel after
   the caller timed out; a goroutine ranging over a channel that is never
   closed; a `time.Ticker` loop with no stop path; an HTTP response body never
   closed (connection goroutines pile up); a request without a timeout to a
   slow dependency.
5. Fix by giving every goroutine a way to stop (context, close, buffered result
   channel), and add a test that compares `runtime.NumGoroutine()` before and
   after, or uses `goleak`.

**Follow-ups:**
- Why can't Go just kill the leaked goroutines? (There is no API to stop a goroutine from outside; it must return by itself.)
- How is a goroutine leak different from a heap leak? (Each stuck goroutine also pins its stack and everything it references, so it shows up as both.)

### Q: This handler panics only on the first request after a deploy. Here is the trace. What is wrong?
**Mode:** no-ai

```
panic: assignment to entry in nil map
goroutine 23 [running]:
example.com/orders.(*Cache).Put(...)
	/lab/orders.go:40
example.com/orders.(*Server).createOrder(...)
	/lab/orders.go:112
```

The reason line says a map is nil at the moment of a write. The first frame in
our code is `Cache.Put` at line 40, `c.items[o.ID] = o`, so `c.items` was never
created. The cache is built with `&Cache{}` (or `new(Cache)`) instead of a
constructor that does `make(map[string]Order)`. It shows up "only after
deploy" because a fresh process has an empty cache: reads of a nil map succeed
(they act like an empty map), and the first write panics. Fix: a `NewCache()`
that makes the map, used everywhere, or lazy init inside `Put` under the lock.
Prove it with a test that calls `NewCache().Put(...)` and then `Get`.

**Follow-ups:**
- Why did the recover middleware keep the server alive here, but not for "concurrent map writes"? (A nil map write is a panic; concurrent map writes is a fatal runtime error.)
- How would you prevent this class of bug in review? (Types with maps or channels get a constructor; flag struct literals of them outside it.)

### Q: An AI assistant proposes these fixes. Would you accept them?
**Mode:** ai-pair

The AI was shown the failing tests of the lab service and suggested:

```go
// "fix" 1: the race
func (s *Server) count(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        time.Sleep(time.Millisecond) // let other requests finish first
        s.hits[r.URL.Path]++
        next.ServeHTTP(w, r)
    })
}

// "fix" 2: the leak
func (s *Server) PriceWithTimeout(ctx context.Context, item string) (int, error) {
    return s.lookupPrice(item), nil // no goroutine, no leak
}
```

Neither is acceptable.
1. The sleep does not create any ordering between goroutines; it only makes
   the race rarer, so tests pass more often and the bug ships. The race
   detector still reports it. Correct fix: a mutex around `hits` in `count`
   and in `Hits`, or atomic counters.
2. Removing the goroutine removes the leak by removing the feature: the call
   now ignores the deadline and blocks the handler for the full 200 ms of the
   slow pricing service, so `GET /price` never returns 504 any more and slow
   dependencies tie up handlers. Correct fix: keep the timeout and use
   `make(chan int, 1)` (or have the sender select on `ctx.Done()`).
How to prove it: `go test -race -count=5 ./...` (the sleep version still
reports DATA RACE), a test that the price endpoint answers 504 within about
50 ms when the lookup takes 200 ms, and the goroutine-count test.

**Follow-ups:**
- What would you ask the AI to produce instead? (A test first that reproduces the bug, then the minimal fix, then the -race run output.)
- Is `recover()` around the map write a fix for the nil map? (No: it hides the panic and silently drops every order.)

### Q: How do you make sure these bugs do not come back?
**Mode:** no-ai

Process and tooling, not heroics: `go test -race ./...` on every pull request,
with concurrency tests that really run in parallel and `-count=2` or more on
the packages that use goroutines; a goroutine-leak check in tests (goleak or
NumGoroutine before and after); constructors for every type with maps or
channels; a review rule that every `go` statement has a visible stop path;
`go vet` and staticcheck in CI; production metrics for goroutine count and heap
with alerts on steady growth; `net/http/pprof` on an internal port so a dump is
available during an incident; and a short postmortem that turns each incident
into a regression test.

**Follow-ups:**
- Why not run production binaries with -race? (Several times more CPU and memory; some teams run a canary with it.)
- What would you put on the service dashboard for this? (Goroutines, heap in use, GC pauses, request latency percentiles, error rate.)
