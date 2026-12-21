### Q: Design and implement a rate limiter for our API.
**Mode:** no-ai

Clarify first: per API key or global, the limit (say 2 requests/second with
bursts of 3), one process or many replicas, what to return when limited (429
with `Retry-After`). Options: fixed window (simple, but allows 2x the limit
around window edges), sliding log (exact, O(n) memory per key), sliding window
counter, **token bucket** (O(1) per key, allows controlled bursts). I pick the
token bucket:

```go
type TokenBucket struct {
    mu     sync.Mutex
    rate   float64 // tokens per second
    burst  float64
    tokens float64
    last   time.Time
    clock  Clock // interface{ Now() time.Time }, faked in tests
}

func (b *TokenBucket) Allow() bool {
    b.mu.Lock()
    defer b.mu.Unlock()
    now := b.clock.Now()
    if elapsed := now.Sub(b.last).Seconds(); elapsed > 0 {
        b.tokens = min(b.burst, b.tokens+elapsed*b.rate)
    }
    b.last = now
    if b.tokens >= 1 {
        b.tokens--
        return true
    }
    return false
}
```

Then I trace it out loud with a fake clock (3 calls at t=0 pass, the 4th is
refused, after 0.5 s one more passes, after an hour only 3 pass because of the
cap), and test it with a table test plus 100 goroutines under `-race`. Per key:
a `map[string]*TokenBucket` behind a mutex, with eviction of idle keys so the
map does not grow forever. Many replicas: per-process buckets let N times the
limit through, so either keep the state in Redis (an atomic Lua script doing
the same arithmetic, with a TTL per key) or enforce at the gateway; decide
whether to fail open or closed when Redis is down. `golang.org/x/time/rate`
is the production-grade single-process implementation.

**Follow-ups:**
- Why inject a clock? (Deterministic tests: no sleeps, no flakes.)
- How do you stop the per-key map from growing forever? (Store last-seen time and sweep idle keys periodically, or use an LRU of buckets.)
- What headers would you return? (429, Retry-After, and optionally RateLimit-Limit/Remaining.)

### Q: What does this print, and why?
**Mode:** no-ai

```go
func main() {
    for i := range 3 {
        go func() { fmt.Println(i) }()
    }
}
```

Most likely nothing, sometimes some of the numbers: `main` returns right after
starting the goroutines, and when `main` returns the program exits without
waiting for other goroutines. There is no ordering guarantee either. With
Go 1.22+ semantics each goroutine captures its own `i`, so if they do run they
print 0, 1 and 2 in any order (with a classic `for i := 0; i < 3; i++` loop
before Go 1.22, all of them shared one `i` and could all print 3). Fix:

```go
var wg sync.WaitGroup
for i := range 3 {
    wg.Go(func() { fmt.Println(i) })
}
wg.Wait()
```

That prints 0, 1, 2 in some order. If the order matters, collect results in a
slice by index, or send them through a channel and sort, rather than
expecting goroutines to run in start order.

**Follow-ups:**
- Would `time.Sleep(time.Second)` at the end be a fix? (It usually works but is not synchronization; it is a race with the scheduler.)
- What does `sync.WaitGroup.Go` do? (Go 1.25+: Add(1), starts the goroutine, and calls Done when it returns.)

### Q: My function appends to a slice parameter, but the caller does not see the new element. Why?
**Mode:** no-ai

A slice is passed by value: the function gets a copy of the header (pointer,
length, capacity). `append` returns a new header with a bigger length (and,
if capacity ran out, a pointer to a new array). The function updates its own
copy; the caller's header still has the old length, so even if the element
was written into the shared array, the caller's slice does not include it.
Fixes: return the slice (`s = add(s, x)`, the idiom used by `append` itself),
or pass a pointer `*[]T` when a mutating API is really needed. The flip side
is aliasing: changing `s[0]` inside the function **is** visible to the caller,
because both headers point at the same array.

**Follow-ups:**
- When do two slices stop sharing an array? (When an append exceeds capacity and copies, or after an explicit copy.)
- How do you force append to copy? (Full slice expression `s[:len(s):len(s)]`, or `slices.Clone`.)

### Q: Implement a bounded worker pool that stops on the first error or on cancellation.
**Mode:** no-ai

The shape: N worker goroutines read job indexes from an unbuffered channel and
write `results[i]` (so the output keeps input order with no lock, because each
index is written by one goroutine). `context.WithCancelCause` wraps the
caller's context; a worker that gets an error calls `cancel(err)` and keeps
draining the channel so the feeder can never block. The feeder loop sends the
next index in a `select` with `case <-ctx.Done():` so it stops early. Then
`close(jobs)`, `wg.Wait()`, and `return nil, context.Cause(ctx)` if it is set
(the first job error, or the caller's `DeadlineExceeded`). Properties to state:
at most N calls run at once, every goroutine has exited when the function
returns (no leak), the job function receives the derived context so it can
stop its own work. `golang.org/x/sync/errgroup` with `SetLimit(n)` is the
library version of the same pattern.

**Follow-ups:**
- Why must workers keep receiving after an error? (Otherwise the feeder's send could block forever if no worker is receiving; the select on ctx.Done helps, but draining keeps it simple.)
- How do you test the bound? (An atomic counter of in-flight calls with a peak; assert peak == N.)
- How do you test for leaks? (Compare runtime.NumGoroutine before and after, or goleak.)

### Q: An AI assistant wrote this LRU cache. Review it.
**Mode:** ai-pair

```go
type LRU struct {
    cap   int
    ll    *list.List
    items map[string]*list.Element
}

func (c *LRU) Get(k string) (int, bool) {
    if e, ok := c.items[k]; ok {
        return e.Value.(*entry).val, true
    }
    return 0, false
}

func (c *LRU) Put(k string, v int) {
    c.items[k] = c.ll.PushFront(&entry{k, v})
    if c.ll.Len() > c.cap {
        c.ll.Remove(c.ll.Back())
    }
}
```

Bugs:
1. `Get` does not `MoveToFront`, so it is really "least recently inserted":
   a hot key is evicted.
2. `Put` on an existing key pushes a second element; the old one stays in the
   list, wastes capacity, and later evicts the wrong thing. Update in place and
   move to front instead.
3. Eviction removes the list element but not the map entry: the map grows
   forever (a memory leak) and `Get` returns evicted values through the stale
   element.
4. Not safe for concurrent use (even `Get` mutates the list once fixed): add a
   mutex if it is shared by handlers.
Proof: a test with capacity 2: Put a, Put b, Get a, Put c, then assert b is
gone, a is present and `Keys()` is `[c a]`; a test that `Put(a)` twice keeps
`Len() == 1`; a test that after many evictions `len(c.items) == c.cap`; and a
parallel test under `-race`. I would ask the assistant to write those tests
first and show me them failing before the fix.

**Follow-ups:**
- Why a doubly linked list and not a slice? (Removing from the middle and moving to front are O(1) with list elements; a slice is O(n).)
- How would you add a TTL? (Store an expiry in the entry; check on Get; optionally sweep the back of the list.)

### Q: How do you stop a goroutine in Go?
**Mode:** no-ai

You cannot kill a goroutine from outside; it must return by itself, so every
goroutine needs a stop path that you design up front. The common ones: the
goroutine ranges over a channel and the owner closes it; it selects on
`<-ctx.Done()` in its loop and the owner cancels the context; it sends exactly
one result on a channel with a buffer of 1 so the send never blocks if nobody
is listening any more. The owner then waits for it (`sync.WaitGroup`,
`errgroup`, or a done channel) before returning, so nothing outlives its
parent. Leaked goroutines show up as a growing `runtime.NumGoroutine()` and as
many identical stacks in `/debug/pprof/goroutine`.

**Follow-ups:**
- Why is `context` passed as the first argument instead of stored in a struct? (It belongs to one call or request; storing it hides its lifetime.)
- What happens on a send to a closed channel, and on a receive from one? (Send panics; receive returns the zero value and ok=false immediately.)
