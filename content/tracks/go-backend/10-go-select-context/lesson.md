---
id: go-select-context
title: select, timeouts and context.Context
track: go-backend
level: 2
minutes: 55
prerequisites: [go-goroutines, go-channels]
skills: [select, timeouts, context, context-cancellation, context-deadline, context-values, cancel-propagation, retry-backoff]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every real backend call can be slow: a database under load, a payment
provider having a bad day, a user who closed the browser tab. If your handler
waits forever, its goroutine, its database connection and its memory wait
forever too, and under load the whole service falls over. Go's answer has two
parts. `select` lets one goroutine wait on several channels at once ("the
answer OR the timeout, whichever comes first"). `context.Context` carries a
**deadline** and a **cancel signal** down through every function and goroutine
that works on one request, so when the request is over, everything stops. Every
`net/http` handler, `database/sql` query and gRPC call in Go takes a context, and
"how do you add a timeout to this?" is one of the most common backend interview
questions.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A customer at Ravi's counter says: "I can wait **100
milliseconds**, not more." Ravi starts a **kitchen timer** set to 100ms and hands a
**whistle** on a string to his helper, who passes a whistle of their own down to the
supplier they call. All the whistles are tied to Ravi's: when Ravi's timer rings
(or Ravi blows his whistle by hand), **every whistle down the line blows at once**,
and each person who hears it drops what they are doing and goes home. A helper
can tie a shorter timer onto their own whistle, but blowing a helper's whistle
never blows Ravi's. Meanwhile Ravi stands at **two doors**: one where the answer
will arrive and one where the timer rings. He walks through **whichever door opens
first** (that is `select`).

- `select` = standing at several doors and taking the first one that opens
- `case v := <-ch:` = one door (a channel that may deliver a value)
- `default:` = "if no door is open right now, do not wait at all"
- `time.After(d)` = a kitchen timer that rings once after d (a channel that receives once)
- `context.Context` = the whistle on a string, passed to every helper (first parameter, named ctx)
- `context.Background()` = Ravi's own whistle at the top: never blows by itself
- `context.WithCancel(parent)` = a new whistle tied to the parent, plus a hand to blow it (`cancel`)
- `context.WithTimeout(parent, d)` = the same, with a kitchen timer that blows it after d
- `context.WithDeadline(parent, t)` = the same, with an alarm clock set to a time of day t
- `ctx.Done()` = the sound of the whistle (a channel that is closed when it blows)
- `ctx.Err()` = the note on why it blew: nil, `context.Canceled` or `context.DeadlineExceeded`
- `cancel()` = blow it by hand; also switches the timer off (always `defer cancel()`)
- `context.WithValue(parent, k, v)` = a sticky note on the order (request ID), read with `ctx.Value(k)`

The variants:

```
context.Background()             root; never cancelled, no deadline        (main, tests, server start-up)
context.TODO()                   same as Background, means "not decided yet" (placeholder)
WithCancel(parent)               cancelled when cancel() runs OR parent is   (stop workers on shutdown)
WithTimeout(parent, 100ms)       ... OR 100ms pass                           (Err: DeadlineExceeded)
WithDeadline(parent, t)          ... OR the clock reaches t                  (same as above, absolute time)
WithCancelCause(parent)          cancel(err) records WHY; read context.Cause(ctx)
WithValue(parent, key, v)        carries one request-scoped value            (never for optional params)
r.Context()                      an HTTP request's ctx: cancelled when the client goes away

select with default              never blocks: try once, else do the default
select without default           blocks until one case is ready; several ready = random pick
```

🎬 **What the program does, step by step.** A handler with a 100ms budget calls
a price service that needs 300ms. The call runs in its own goroutine so the
handler can stop waiting at the deadline.

```go
func priceService(ctx context.Context) (int, error) {   // the slow dependency
    t := time.NewTimer(300 * time.Millisecond)
    defer t.Stop()
    select {
    case <-t.C:        return 120, nil
    case <-ctx.Done(): return 0, ctx.Err()
    }
}

func handle(parent context.Context) (int, error) {
    ctx, cancel := context.WithTimeout(parent, 100*time.Millisecond)
    defer cancel()
    ch := make(chan answer, 1)
    go func() { p, err := priceService(ctx); ch <- answer{p, err} }()
    select {
    case a := <-ch:    return a.price, a.err
    case <-ctx.Done(): return 0, ctx.Err()
    }
}
```

```
time   event                                   state after it
-----  --------------------------------------  ------------------------------------------------------------
0ms    handle(Background)                      goroutines: main(running)
0ms    WithTimeout(parent, 100ms)              ctx: deadline=100ms, Done open, Err=nil; runtime timer @100ms
0ms    ch := make(chan answer, 1)              ch: [] cap 1
0ms    go func(){...}()                        G-dep created (runnable)
0ms    main: select (ch, ctx.Done())           neither ready -> main BLOCKED in select
0ms    G-dep: NewTimer(300ms)                  timer t @300ms
0ms    G-dep: select (t.C, ctx.Done())         neither ready -> G-dep BLOCKED in select
                                               main blocked, G-dep blocked, 2 timers pending (100ms, 300ms)
100ms  ctx's timer fires                       ctx: Done CLOSED, Err = context.DeadlineExceeded
100ms  main wakes: case <-ctx.Done()           main running (ch is still empty here)
100ms  G-dep wakes: case <-ctx.Done()          G-dep returns (0, DeadlineExceeded); defer t.Stop(): 300ms timer removed
100ms  G-dep: ch <- answer{0, DeadlineExceeded} ch: [answer] (buffer 1: send does not block), G-dep DONE
100ms  main: return 0, ctx.Err()               err = "context deadline exceeded"
100ms  defer cancel()                          ctx resources released (already done: no-op)
100ms  main prints                             price: 0 err: context deadline exceeded after 100ms
120ms  runtime.NumGoroutine()                  1 (only main: nothing leaked)
300ms  (nothing happens)                       the 300ms timer was stopped; the work was abandoned
```

Real output of that program: `price: 0 err: context deadline exceeded after 100ms`
and `goroutines left: 1`. If main and G-dep had both been ready in the same
instant, `select` picks one at random; here both paths give the same error.

Without `ctx.Done()` in the dependency's select (a plain `time.Sleep(300ms)`),
the handler still answers at 100ms, but G-dep keeps running until 300ms for
nothing; and if `ch` were unbuffered, G-dep would then block on `ch <-` forever:
one leaked goroutine per timed-out request.

## Learn

### 1. select: wait on several channels at once

`select` looks like `switch`, but each `case` is a send or a receive. It
blocks until one case can proceed, then runs only that case. With `default`, it
never blocks.

```go
func main() {
	orders := make(chan string, 1)

	// 1. default: non-blocking try
	select {
	case o := <-orders:
		fmt.Println("got", o)
	default:
		fmt.Println("no order waiting, doing other work")
	}

	// 2. two cases ready over time: whichever is ready first wins
	go func() {
		time.Sleep(30 * time.Millisecond)
		orders <- "order-7"
	}()
	select {
	case o := <-orders:
		fmt.Println("got", o)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("timed out")
	}

	// 3. timeout wins
	start := time.Now()
	select {
	case o := <-orders:
		fmt.Println("got", o)
	case <-time.After(50 * time.Millisecond):
		fmt.Println("timed out after", time.Since(start).Round(10*time.Millisecond))
	}
}
```

Real output:

```
no order waiting, doing other work
got order-7
timed out after 50ms
```

Rules worth saying in an interview:
1. If several cases are ready, Go picks one **at random** (so no case starves).
   Do not rely on the order you wrote them in.
2. `select {}` with no cases blocks forever.
3. A case on a **nil** channel is never ready. Setting a channel variable to nil
   switches its case off, the standard trick when merging two channels and one
   closes.
4. A send can be a case too: `case out <- v:`. That is how a producer stays
   cancellable while waiting for a slow reader (lab step 4).

### 2. Timers: time.After, time.NewTimer, time.Ticker

- `time.After(d)` returns a channel that receives once after d. Fine in a
  one-off select. Since Go 1.23 an unused timer is garbage collected, so the
  old warning "time.After in a loop leaks" no longer holds, but a `NewTimer`
  you `Stop` still says clearly that the wait is over.
- `t := time.NewTimer(d); defer t.Stop()` when you want to cancel the wait.
- `tk := time.NewTicker(d); defer tk.Stop()` delivers on `tk.C` every d. Used
  for polling, heartbeats, metrics flushes.

### 3. context.Context: the four functions you will use daily

A `Context` is an interface with four methods: `Deadline()`, `Done()`, `Err()`,
`Value(key)`. You never implement it; you derive new contexts from a parent:

1. `context.Background()`: the root, in `main`, in tests, at server start.
2. `ctx, cancel := context.WithCancel(parent)`: cancel by hand.
3. `ctx, cancel := context.WithTimeout(parent, 100*time.Millisecond)`: cancelled
   automatically after 100ms (or earlier by `cancel()` or by the parent).
4. `ctx, cancel := context.WithDeadline(parent, t)`: same with a clock time.

A derived context is done when its parent is done, but cancelling a child never
touches the parent. The earliest deadline on the path always wins: a child
cannot extend its parent's deadline.

```go
func priceService(ctx context.Context, item string) (int, error) {
	select {
	case <-time.After(300 * time.Millisecond):
		return 120, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func main() {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	dl, _ := ctx.Deadline()
	fmt.Println("deadline in:", time.Until(dl).Round(10*time.Millisecond))

	price, err := priceService(ctx, "pen")
	fmt.Println("price:", price, "err:", err)
	fmt.Println("took:", time.Since(start).Round(10*time.Millisecond))
	fmt.Println("is DeadlineExceeded:", errors.Is(err, context.DeadlineExceeded))

	ctx2, cancel2 := context.WithCancel(context.Background())
	cancel2()
	_, err = priceService(ctx2, "pen")
	fmt.Println("after cancel:", err, "| is Canceled:", errors.Is(err, context.Canceled))
}
```

Real output:

```
deadline in: 100ms
price: 0 err: context deadline exceeded
took: 100ms
is DeadlineExceeded: true
after cancel: context canceled | is Canceled: true
```

Check errors with `errors.Is(err, context.DeadlineExceeded)` (timed out) or
`errors.Is(err, context.Canceled)` (someone gave up), not with `==`, because
libraries wrap them (`fmt.Errorf("query: %w", err)`). An HTTP server usually maps
DeadlineExceeded to 504 and Canceled to "client went away, log quietly".

### 4. Always call cancel

`WithCancel`, `WithTimeout` and `WithDeadline` return a `cancel` function. Call
it when the work is done, usually with `defer cancel()` on the very next line.
It frees the timer and unlinks the child from its parent; skipping it keeps
those alive until the parent ends. `go vet` checks this:

```go
ctx, _ := context.WithTimeout(context.Background(), time.Second)
```

Real `go vet` output:

```
main.go:10:7: the cancel function returned by context.WithTimeout should be called, not discarded, to avoid a context leak
```

Calling `cancel` twice, or after the deadline, is safe.

### 5. Pass ctx down, first parameter

The convention, followed by the whole standard library:
1. `ctx context.Context` is the **first** parameter, named `ctx`:
   `func GetOrder(ctx context.Context, id int) (Order, error)`.
2. Do not store a ctx in a struct field; pass it to each call.
3. Never pass nil; use `context.Background()` (or `context.TODO()` while you refactor).
4. Every blocking step checks it: `select` with `<-ctx.Done()`, or pass it to the
   library (`db.QueryContext(ctx, ...)`, `http.NewRequestWithContext(ctx, ...)`).
5. A long loop checks `ctx.Err()` at the top of each round.

### 6. Cancellation travels down a tree

Contexts form a tree. Cancelling a node cancels its whole subtree.
`WithCancelCause` lets you say **why**, and `context.Cause(ctx)` reads it anywhere
below:

```go
func worker(ctx context.Context, name string, wg *sync.WaitGroup) {
	defer wg.Done()
	<-ctx.Done()
	fmt.Printf("%-8s stopped: %v\n", name, context.Cause(ctx))
}

func main() {
	root, cancelRoot := context.WithCancelCause(context.Background())
	order, cancelOrder := context.WithCancel(root)
	defer cancelOrder()
	payment, cancelPayment := context.WithTimeout(order, time.Hour)
	defer cancelPayment()

	var wg sync.WaitGroup
	wg.Add(3)
	go worker(order, "order", &wg)
	go worker(payment, "payment", &wg)
	go worker(root, "root", &wg)

	time.Sleep(20 * time.Millisecond)
	cancelRoot(errors.New("client closed the connection"))
	wg.Wait()

	fmt.Println("payment.Err():", payment.Err())
}
```

Real output:

```
payment  stopped: client closed the connection
root     stopped: client closed the connection
order    stopped: client closed the connection
payment.Err(): context canceled
```

One call at the root stopped three goroutines two levels deep. `Err()` still
says plain `context canceled`; the cause is the extra detail for logs.

### 7. HTTP requests already carry a context

On the server, `r.Context()` is cancelled when the client disconnects or the
server shuts down. On the client, `http.NewRequestWithContext` makes the request
obey a deadline:

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	select {
	case <-time.After(300 * time.Millisecond):
		fmt.Fprintln(w, "report ready")
	case <-r.Context().Done():
		fmt.Println("server: client gave up:", r.Context().Err())
	}
}))
defer srv.Close()

ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
defer cancel()
req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/report", nil)
resp, err := http.DefaultClient.Do(req)
```

Real output:

```
server: client gave up: context canceled
client: Get "http://127.0.0.1:40749/report": context deadline exceeded
```

The client hit its own deadline (DeadlineExceeded); the server saw only that
the connection went away (Canceled). Pass `r.Context()` into every database
query and outgoing call in a handler, and abandoned requests stop costing you.

### 8. WithValue, sparingly

```go
type ctxKey string

const requestIDKey ctxKey = "request-id"

func handle(ctx context.Context) {
	id, ok := ctx.Value(requestIDKey).(string)
	fmt.Println("request id:", id, ok)
	fmt.Println("missing key:", ctx.Value(ctxKey("user")))
}
```

Real output (after `context.WithValue(context.Background(), requestIDKey, "req-42")`):

```
request id: req-42 true
missing key: <nil>
```

Use it only for request-scoped data that crosses API boundaries (request ID,
trace ID, the authenticated user). Use your own unexported key type so packages
cannot collide. Never use it for optional parameters or dependencies like a
database handle: those belong in function arguments or struct fields, where
the compiler can check them.

### 9. Retry with backoff that respects ctx

Lab step 5 in one picture: try, wait `base`, try, wait `2*base`, try... and
every wait is a `select` between the timer and `ctx.Done()`, so a request that
is cancelled during a 4-second backoff returns at once instead of after 4
seconds. Return an error that wraps `ctx.Err()` with `%w` so callers can still
`errors.Is` it.

## Do it
The lab builds a small client for a slow dependency: `Fetch` that respects
cancellation, `FirstResponse` that asks several replicas and cancels the losers,
a `WithTimeout` wrapper that returns `context.DeadlineExceeded` even when the
wrapped function ignores its ctx, a ticker-driven `Counter` worker that stops on
cancel without leaking (checked with `runtime.NumGoroutine()`), and a `Retry` with
exponential backoff that stops when ctx is done. Every check runs with `-race`.

## Check yourself
The quiz covers select rules (random choice, default, nil cases), Canceled
versus DeadlineExceeded, why `defer cancel()`, how cancellation flows through a
context tree, ctx as the first parameter, WithValue do's and don'ts, and the
buffered-channel trick that prevents a leak after a timeout.

## Interview angle
Expect "how would you add a timeout to this call?", "what happens to the
goroutine after the timeout?", "difference between context.Canceled and
DeadlineExceeded", and "what should go in context values?". A strong answer
threads ctx from the HTTP request to every downstream call, uses `select` with
`ctx.Done()` at every blocking point, always `defer cancel()`, explains that
cancellation is cooperative (code must check), and proves no goroutine is left
behind with a goroutine-count or goleak test.
