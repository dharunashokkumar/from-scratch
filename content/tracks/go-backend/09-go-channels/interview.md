### Q: Buffered vs unbuffered channels: what is the difference and when would you use each?
**Mode:** no-ai

An unbuffered channel (`make(chan T)`) has no storage: a send completes only
when a receiver takes the value, so it is a synchronisation point (a
handshake). After `ch <- v` returns, the sender knows the receiver has the
value. A buffered channel (`make(chan T, n)`) holds up to n values: a sender
waits only when it is full and a receiver only when it is empty, so it
decouples bursts between producer and consumer.

Use unbuffered when you want the hand-off guarantee or a simple "done" signal.
Use a buffer when you know how many values will be sent and want senders never
to block (for example a result channel with `len(workers)` slots so a goroutine
can always finish even if the reader left), as a semaphore, or to smooth bursts.
A buffer is not a fix for a deadlock: it only delays it until the buffer fills.

**Follow-ups:**
- What do len(ch) and cap(ch) return, and why is len(ch) almost useless for decisions? (It is stale the moment you read it.)
- How big should a buffer be? (Usually 0, 1 or a known count; a large arbitrary buffer hides back-pressure problems.)

### Q: List what happens for send, receive and close on a nil, an open and a closed channel.
**Mode:** no-ai

- Nil channel: send blocks forever, receive blocks forever, close panics.
- Open channel: send waits for space (or a receiver), receive waits for a value,
  close is fine.
- Closed channel: send panics ("send on closed channel"); receive returns any
  buffered values, then the zero value immediately with ok=false; a second close
  panics ("close of closed channel").

Consequences: only the sender closes, exactly once; receivers use `v, ok := <-ch`
or `range` to detect the end; a nil channel is a handy way to disable a case in
a `select`; and a goroutine waiting on a nil channel by mistake is a leak.

**Follow-ups:**
- With several senders, how do you close safely? (A WaitGroup over the senders and one closer goroutine, or signal senders to stop with a separate done channel/context.)
- How do you check whether a channel is closed without receiving? (You cannot; design so you do not need to.)

### Q: Write a worker pool that processes jobs with N workers and returns results in input order.
**Mode:** no-ai

```go
func Pool(jobs []int, workers int, f func(int) int) []int {
    out := make([]int, len(jobs))
    idx := make(chan int)
    var wg sync.WaitGroup
    for range workers {
        wg.Go(func() {
            for i := range idx {
                out[i] = f(jobs[i])
            }
        })
    }
    for i := range jobs {
        idx <- i
    }
    close(idx)
    wg.Wait()
    return out
}
```

Points to say out loud: the job is the index, so each worker writes only
`out[i]` (no race, order kept); `close(idx)` ends every worker's range loop;
`wg.Wait()` guarantees all writes are done before we read `out` (WaitGroup
gives the happens-before edge); exactly N goroutines exist, which bounds load
on whatever f calls. For errors, carry `struct{ i int; v int; err error }`
on a results channel or keep an `errs []error` slice indexed the same way.

**Follow-ups:**
- How would you stop all workers early on the first error? (A context passed to f and checked in the loop; errgroup.WithContext.)
- What if the producer is slow and jobs come from a stream? (Keep the same shape; the consumer ranges over a results channel closed by a wg.Wait goroutine.)

### Q: A service hangs but Go never prints "all goroutines are asleep". How do you find the stuck goroutine?
**Mode:** no-ai

The runtime only reports a deadlock when every goroutine is blocked. A server
always has live goroutines (the listener, timers), so a partial hang is silent.
Steps:
1. Get a goroutine dump: `kill -QUIT <pid>` prints every goroutine's stack, or
   `curl localhost:6060/debug/pprof/goroutine?debug=2` if net/http/pprof is on.
2. Look at the states in brackets: `[chan send]`, `[chan receive]`,
   `[chan receive (nil chan)]`, `[sync.Mutex.Lock]`, `[select]`, with how many
   minutes they have been waiting.
3. Group identical stacks: hundreds of goroutines stuck on the same send line
   is a leak; two goroutines each holding what the other wants is a deadlock.
4. Read the code at that line: who was supposed to receive, or close?
5. Reproduce in a test with a timeout guard and `runtime.NumGoroutine()` checks
   (or the goleak package) so it cannot come back.

**Follow-ups:**
- Why does `go test` with `-timeout` help? (On timeout it panics and prints all goroutine stacks.)
- What metric would have shown this before users noticed? (`go_goroutines` from the Prometheus client climbing without bound.)

### Q: An AI assistant wrote this to collect the even numbers using a goroutine. It hangs. Review it.
**Mode:** ai-pair

```go
func CollectEvens(nums []int) []int {
    ch := make(chan int)
    go func() {
        for _, n := range nums {
            if n%2 == 0 {
                ch <- n
            }
        }
    }()
    var out []int
    for v := range ch {
        out = append(out, v)
    }
    return out
}
```

The sender never closes `ch`. The `range` loop receives 2, 4, 6 and then waits
for a fourth value or a close that never comes. In a small `main` Go reports
"all goroutines are asleep - deadlock!" with `goroutine 1 [chan receive]`; inside
a server it would just hang the request forever.

Fix: the sender closes when it is done, with defer so every exit path closes:

```go
go func() {
    defer close(ch)
    for _, n := range nums { if n%2 == 0 { ch <- n } }
}()
```

I would also say the goroutine buys nothing here (a plain loop is simpler and
faster), but if the producer were slow I/O, this shape is right.

Proof: a test that calls it inside a goroutine and fails if it does not finish
within 2 seconds, run with `-race`:

```go
done := make(chan []int)
go func() { done <- CollectEvens([]int{1, 2, 3, 4, 5, 6}) }()
select {
case got := <-done: // compare with [2 4 6]
case <-time.After(2 * time.Second):
    t.Fatal("CollectEvens hangs: is the channel closed by the sender?")
}
```

**Follow-ups:**
- What if the AI "fixed" it by making the channel buffered? (Still hangs: range still waits for a close.)
- What if the caller stops reading early (returns after the first even)? (The sender blocks forever: a leak; pass a context or a done channel.)
