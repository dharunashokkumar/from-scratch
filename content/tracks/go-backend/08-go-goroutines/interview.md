### Q: What is a goroutine, and how is it different from an OS thread?
**Mode:** no-ai

A goroutine is a function running independently, managed by the Go runtime
instead of the kernel. It starts with a small stack (about 2 KB) that grows and
shrinks as needed, so creating one costs about as much as a function call and
a small allocation. An OS thread reserves a large stack (often 8 MB of address
space on Linux) and every create, switch and destroy goes through the kernel.

The runtime multiplexes many goroutines onto a few threads with the G-M-P
model: G is a goroutine, M an OS thread, P a processor slot with a run queue.
There are GOMAXPROCS Ps. When a goroutine blocks on a channel, a lock, a sleep
or network I/O, the scheduler parks it and runs another G on the same thread,
so threads do not sit idle. Idle Ps steal work from busy ones, and long-running
goroutines are preempted. That is why a Go server can hold one goroutine per
connection for tens of thousands of connections.

**Follow-ups:**
- What does GOMAXPROCS control, and what is its default in a container? (Number of Ps; CPU count, and since Go 1.25 the cgroup CPU limit.)
- Is concurrency the same as parallelism? (No: with GOMAXPROCS=1 goroutines still interleave, but only one runs at a time.)
- What happens to a blocking syscall (not network) in terms of M and P? (The M blocks in the kernel; the runtime hands its P to another M so other goroutines keep running.)

### Q: This program prints nothing from the goroutines. Why, and how do you fix it?
**Mode:** no-ai

```go
func main() {
    for _, o := range []string{"A", "B", "C"} {
        go fmt.Println("packed", o)
    }
}
```

`go` does not wait. main finishes the loop in microseconds and returns, and
when main returns the program exits and kills every goroutine. The fix is to
wait for the work, not to sleep:

```go
var wg sync.WaitGroup
for _, o := range []string{"A", "B", "C"} {
    wg.Go(func() { fmt.Println("packed", o) }) // Go 1.25+
}
wg.Wait()
```

Before Go 1.25: `wg.Add(1)` before `go`, `defer wg.Done()` inside. Mention why
`time.Sleep` is wrong: it is a guess that is either too short (work lost) or too
long (latency wasted), and it hides the real lifetime of the goroutines.

**Follow-ups:**
- Why must Add be called before `go` and not inside the goroutine?
- The output order is A, C, B. Is that a bug? (No: goroutines finish in any order; if order matters, write into results[i].)

### Q: Explain the loop variable capture bug and what Go 1.22 changed.
**Mode:** no-ai

Before Go 1.22, a `for` loop declared its variable once for the whole loop.
A closure started inside the loop (`go func() { use(i) }()`) captured that
single variable by reference. The goroutines usually ran after the loop
finished, so they all saw the final value (3, 3, 3), or a mix, with a data race
on top. The old fix was `i := i` inside the loop or passing `i` as an argument.

Since Go 1.22 each iteration has its own copy of the loop variables, for both
three-clause loops and `range` loops. It is decided per module by the `go`
line in go.mod, so a module that still says `go 1.21` keeps the old behaviour
even with a new compiler, and `go vet` warns "loop variable i captured by func
literal" there. I can show it by flipping the go.mod line and running the same
program: `[3 3 3]` versus `[2 0 1]`.

**Follow-ups:**
- Does the change make the closure safe from races in general? (No: it fixes the loop variable only; shared slices and maps still need sync.)
- Why did taking `&v` of a range variable cause similar bugs? (Same single variable: every pointer pointed to it.)

### Q: How do you run 1000 slow calls concurrently without overloading the database?
**Mode:** no-ai

Bound the concurrency. Options:
1. A semaphore: `sem := make(chan struct{}, 20)`; each goroutine sends a token
   before the call and receives it back after. At most 20 calls run at once.
2. A worker pool: start 20 goroutines that range over one jobs channel (next
   lesson).
3. `errgroup.Group` with `SetLimit(20)` from golang.org/x/sync, which also
   collects the first error and works with a context.

Results go into a pre-sized slice by index, so order is kept and there is no
race. I would pick the limit from the database's connection pool size and
measure latency at a few limits rather than guess.

**Follow-ups:**
- Where do you acquire the semaphore: before `go` or inside the goroutine? (Before `go` also bounds the number of goroutines alive; inside bounds only the calls.)
- What happens if one call hangs forever? (Its slot is never returned; add a context timeout.)

### Q: An AI assistant wrote this to fetch prices concurrently. Review it.
**Mode:** ai-pair

```go
func FetchPrices(ids []int) []Price {
    var prices []Price
    var wg sync.WaitGroup
    for _, id := range ids {
        go func() {
            wg.Add(1)
            defer wg.Done()
            p, _ := fetchPrice(id)
            prices = append(prices, p)
        }()
    }
    wg.Wait()
    return prices
}
```

Problems:
1. `wg.Add(1)` is inside the goroutine. `wg.Wait()` can run before any
   goroutine has called Add, see 0, and return an empty or partial slice.
2. `prices = append(prices, p)` from many goroutines is a data race: results
   are lost or the slice header is corrupted. `go test -race` reports it.
3. The order of results no longer matches `ids`.
4. The error from `fetchPrice` is thrown away.
5. Concurrency is unbounded: 10,000 ids means 10,000 calls at once.

Fix: pre-size and index, Add before go (or `wg.Go`), keep errors, add a limit.

```go
func FetchPrices(ids []int) ([]Price, error) {
    prices := make([]Price, len(ids))
    errs := make([]error, len(ids))
    sem := make(chan struct{}, 16)
    var wg sync.WaitGroup
    for i, id := range ids {
        wg.Go(func() {
            sem <- struct{}{}
            defer func() { <-sem }()
            prices[i], errs[i] = fetchPrice(id)
        })
    }
    wg.Wait()
    return prices, errors.Join(errs...)
}
```

How I prove it: a test with a fake `fetchPrice` that sleeps and counts calls
in flight with an atomic, run under `go test -race -count=20`; assert order,
`max in flight <= 16`, and that a failing id comes back as an error.

**Follow-ups:**
- Under Go 1.21 semantics, what extra bug would this code have? (Every goroutine sees the same `id`.)
- How would you stop all calls early on the first error? (errgroup.WithContext, or a context you cancel.)
