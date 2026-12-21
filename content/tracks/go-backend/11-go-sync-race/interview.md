### Q: What is a data race, and why is "it is only a counter" not a good excuse?
**Mode:** no-ai

A data race is two goroutines accessing the same memory location
concurrently, with at least one write, and no synchronisation (mutex, channel
operation, atomic, WaitGroup, Once) ordering them. `counter++` is a load, an
add and a store; two goroutines can both load 41 and both store 42, so updates
are lost, by a different amount on every run.

It is not only about wrong numbers. Go's memory model gives a racy program no
guaranteed behaviour: the compiler may keep a value in a register so a loop
never sees another goroutine's write, and a reader can see a torn multi-word
value like a slice or string header or an interface, which can crash. Racy code
also passes tests by luck and fails under production load. So: every shared
write is synchronised, and CI runs `go test -race`.

**Follow-ups:**
- Is reading a bool flag that another goroutine sets a race? (Yes; use atomic.Bool or a channel.)
- Can a data race happen with GOMAXPROCS=1? (Yes; preemption can switch goroutines between the load and the store.)

### Q: How does the race detector work, what does it cost, and what can it miss?
**Mode:** no-ai

`-race` instruments every memory access at compile time and links a runtime
(ThreadSanitizer) that tracks, per memory location, which goroutines accessed
it and the happens-before relation created by locks, channels, atomics and
WaitGroups. If two accesses are not ordered and one is a write, it prints both
stacks and where each goroutine was created, and `go test` fails.

Cost: roughly 2-20x CPU and 5-10x memory, and it needs cgo. So it runs in tests
and CI (sometimes in a canary), not across production.

It has no false positives in practice, but it only sees races that happen
during that execution. Code paths not run concurrently in tests are not
checked. So tests should start many goroutines on the shared paths, and run with
`-count` above 1.

**Follow-ups:**
- The detector reported a race in a test helper, not in your code. Does it still matter? (Yes; fix it, or the real race may hide behind it.)
- What exit code does a racy program return under -race? (66 by default.)

### Q: Mutex, RWMutex, atomic or channel: how do you choose?
**Mode:** no-ai

- One number or flag (hit counter, "shutting down"): `atomic.Int64` / `atomic.Bool`.
  Fastest, but it guards one value only.
- Several fields that must stay consistent, or a map: `sync.Mutex`. If reads
  dominate heavily and the critical section is not tiny, `sync.RWMutex`;
  measure, because RWMutex has more overhead under write-heavy load.
- One-time lazy initialisation: `sync.Once` / `sync.OnceValue`.
- Moving work or ownership between goroutines (pipelines, worker pools, a single
  owner goroutine for a connection): channels.

The Go proverb "share memory by communicating" is a design preference, not a
ban on mutexes; the standard library uses mutexes everywhere for state. A mutex
guards state, a channel transfers ownership. Keep critical sections short and
never hold a lock across I/O.

**Follow-ups:**
- When would you use sync.Map? (Append-only caches or disjoint keys per goroutine; otherwise a map + mutex is clearer.)
- Why must a struct containing a mutex not be copied, and how do you catch it? (A copy is a separate lock; go vet copylocks.)

### Q: Two goroutines deadlocked on mutexes in production. How do you find and fix it?
**Mode:** no-ai

Find it: a goroutine dump (`kill -QUIT`, or `/debug/pprof/goroutine?debug=2`)
shows goroutines in state `[sync.Mutex.Lock]` for many minutes. Look at what
each holds (the frames above show which function took which lock) and what it
waits for. A classic pair: A holds account 1 waiting for account 2, B holds 2
waiting for 1. If every goroutine is stuck, the runtime prints "all goroutines are
asleep - deadlock!" itself; in a server it usually just hangs.

Fix: a global lock order (lock the lower ID first), or take one coarser lock,
or restructure so no goroutine holds two locks at once. Also check for locking a
non-re-entrant mutex twice in one call chain and early returns without Unlock
(`defer` fixes those). Prove it with a stress test running both directions from
many goroutines with a timeout guard, under `-race`.

**Follow-ups:**
- Why is "TryLock and retry" usually a poor fix? (Livelock and hidden contention; fix the order instead.)
- How do database transactions avoid the same problem? (They detect deadlock cycles and abort one transaction; apps still lock rows in a consistent order.)

### Q: An AI assistant wrote this page-view counter for an HTTP handler. Review it.
**Mode:** ai-pair

```go
type Stats struct {
    views map[string]int
}

func (s Stats) Record(path string) {
    s.views[path]++
}

func (s Stats) Snapshot() map[string]int {
    return s.views
}
```

Problems:
1. Every request runs in its own goroutine, so `s.views[path]++` is a concurrent
   map write: a data race, and the runtime may kill the process with "fatal
   error: concurrent map writes".
2. Value receivers: even after adding a mutex field, each call would lock a
   *copy* of the mutex, which protects nothing. `go vet` reports "passes lock by
   value".
3. `Snapshot` returns the live map; the caller then reads it while handlers
   write it: another race. Return a copy made under the lock.
4. There is no constructor, so a zero `Stats` has a nil map and the first
   `Record` panics.

Fixed:

```go
type Stats struct {
    mu    sync.Mutex
    views map[string]int
}

func NewStats() *Stats { return &Stats{views: make(map[string]int)} }

func (s *Stats) Record(path string) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.views[path]++
}

func (s *Stats) Snapshot() map[string]int {
    s.mu.Lock()
    defer s.mu.Unlock()
    return maps.Clone(s.views)
}
```

Proof: a test that starts 50 goroutines calling Record on a few paths while
another goroutine calls Snapshot in a loop, then checks the totals, run with
`go test -race -count=10`. The original fails with a DATA RACE report pointing
at `s.views[path]++` (or crashes); the fix passes with exact totals.

**Follow-ups:**
- Would atomic counters work here? (Only with a fixed set of paths known up front, e.g. a map of *atomic.Int64 built at start.)
- How would you expose this as a Prometheus metric instead? (A CounterVec with a path label, with a bounded set of label values.)
