### Q: How do you add a timeout to a call to a slow dependency?
**Mode:** no-ai

Derive a context with a deadline and pass it down:

```go
ctx, cancel := context.WithTimeout(r.Context(), 200*time.Millisecond)
defer cancel()
price, err := priceClient.Get(ctx, itemID)
if errors.Is(err, context.DeadlineExceeded) { /* 504 or a fallback */ }
```

Key points: derive from the request's context, not Background, so a client
disconnect also cancels; `defer cancel()` always; the callee must honour ctx
(pass it to `http.NewRequestWithContext`, `db.QueryContext`, or `select` on
`ctx.Done()` at each blocking point). If the callee does not take a ctx, run it
in a goroutine that sends on a channel with buffer 1 and `select` on that channel
and `ctx.Done()`; the work is abandoned but the goroutine can still finish and exit.
Pick the timeout from the dependency's latency SLO, and leave room for retries
inside the caller's own budget.

**Follow-ups:**
- What is the difference between context.Canceled and context.DeadlineExceeded, and how do you map them to HTTP status codes?
- Why must the result channel be buffered in the goroutine version?
- How does http.Client.Timeout differ from a context deadline? (Client-wide vs per request; both cancel the request.)

### Q: Explain how cancellation propagates through a tree of contexts and goroutines.
**Mode:** no-ai

Every derived context (`WithCancel`, `WithTimeout`, `WithDeadline`,
`WithCancelCause`, `WithValue`) keeps a link to its parent. When a context is
cancelled, its `Done()` channel is closed and the runtime cancels every child
below it; children never cancel their parents. Closing a channel wakes every
goroutine that is receiving from it, so one `cancel()` at the root of a request
stops the DB query goroutine, the fan-out to three services, and their retries,
all at once.

It is cooperative: a goroutine that never looks at `ctx.Done()` or `ctx.Err()`
keeps running. So every loop checks `ctx.Err()` per round and every blocking
wait is a `select` with a `<-ctx.Done()` case. `WithCancelCause` plus
`context.Cause(ctx)` records why it was cancelled, which is great in logs;
`ctx.Err()` still returns the plain sentinel.

**Follow-ups:**
- What happens when the earlier deadline is on the parent and a later one on the child?
- How would you stop a whole errgroup on the first error? (errgroup.WithContext cancels the shared ctx.)

### Q: What belongs in context.WithValue and what does not?
**Mode:** no-ai

Request-scoped values that must cross API boundaries without changing every
signature: request ID, trace/span IDs, the authenticated principal, a deadline
budget header. Use an unexported key type (`type ctxKey struct{}`) so other
packages cannot collide, and give typed accessor functions
(`RequestID(ctx) string`).

Not: dependencies (db pool, logger config, clients), optional parameters,
anything a function needs to work correctly. Values are untyped
(`any`), invisible in signatures, and a lookup walks up the chain, so hidden
dependencies through ctx make code hard to read and test.

**Follow-ups:**
- Why is a string key like "user" a bad idea?
- Where would you attach the request ID: middleware or handler? (Middleware, once, for every request.)

### Q: Implement "first response wins" across three replicas and make sure nothing leaks.
**Mode:** no-ai

```go
func FirstResponse(ctx context.Context, backends []Backend) (string, error) {
    ctx, cancel := context.WithCancel(ctx)
    defer cancel()                                  // tells the losers to stop
    type answer struct { body string; err error }
    ch := make(chan answer, len(backends))          // nobody ever blocks on send
    for _, b := range backends {
        go func() { body, err := b(ctx); ch <- answer{body, err} }()
    }
    var errs []error
    for range backends {
        select {
        case a := <-ch:
            if a.err == nil { return a.body, nil }
            errs = append(errs, a.err)
        case <-ctx.Done():
            return "", ctx.Err()
        }
    }
    return "", errors.Join(errs...)
}
```

Why it does not leak: the channel has room for every answer, so losers can
always send and exit, and `defer cancel()` makes them stop working early. A
failed replica is not a winner. I would test it with a fast and two slow fake
backends that count how many saw `context.Canceled`, assert the fast body comes
back quickly, and assert `runtime.NumGoroutine()` returns to the baseline,
under `-race`.

**Follow-ups:**
- This is "hedging". What load does it put on the backends, and how would you reduce it? (Send the second request only after a short delay, e.g. the p95 latency.)
- How do you report all errors when every replica fails? (errors.Join.)

### Q: An AI assistant wrote this timeout wrapper. Review it.
**Mode:** ai-pair

```go
func WithTimeout(d time.Duration, f func() (string, error)) (string, error) {
    ctx, _ := context.WithTimeout(context.Background(), d)
    ch := make(chan string)
    go func() {
        s, _ := f()
        ch <- s
    }()
    select {
    case s := <-ch:
        return s, nil
    case <-ctx.Done():
        return "", errors.New("timeout")
    }
}
```

Problems:
1. The cancel function is discarded: the timer lives until d even when f was
   fast. `go vet` reports it.
2. It starts from `context.Background()`, so the caller's cancellation
   (client gone, server shutting down) is ignored. Take a `ctx` parameter.
3. `f` gets no ctx, so it cannot stop early; the work keeps running after the
   timeout.
4. `ch` is unbuffered: after a timeout nobody receives, so the goroutine blocks
   on `ch <- s` forever. One leak per timeout.
5. f's error is thrown away, and the timeout error is a new string, so callers
   cannot use `errors.Is(err, context.DeadlineExceeded)`.

Fixed:

```go
func WithTimeout(ctx context.Context, d time.Duration, f func(context.Context) (string, error)) (string, error) {
    ctx, cancel := context.WithTimeout(ctx, d)
    defer cancel()
    type answer struct { s string; err error }
    ch := make(chan answer, 1)
    go func() { s, err := f(ctx); ch <- answer{s, err} }()
    select {
    case a := <-ch:
        return a.s, a.err
    case <-ctx.Done():
        return "", ctx.Err()
    }
}
```

Proof: a test with an f that ignores ctx and sleeps 300ms, `d = 100ms`; assert
it returns in well under 300ms with `errors.Is(err, context.DeadlineExceeded)`,
then sleep past 300ms and assert `runtime.NumGoroutine()` is back to the
baseline. Run with `-race -count=20`. The original code fails the goroutine-count
assertion.

**Follow-ups:**
- If f is a database call, what else must happen for the query to really stop? (Pass ctx to QueryContext so the driver cancels it on the server.)
- When is wrapping a non-cancellable call in a goroutine a bad idea? (Under load, abandoned work piles up; better to make the callee take ctx.)
