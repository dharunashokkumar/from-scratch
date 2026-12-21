---
id: go-interview-drill
title: "The Go interview round: concepts, live coding and predict-the-output"
track: go-backend
level: 3
minutes: 75
prerequisites: [go-slices-maps, go-interfaces, go-errors, go-channels, go-select-context, go-sync-race, go-testing, go-bug-squash]
skills: [go-interview, think-aloud, rate-limiter, lru-cache, worker-pool, predict-output, go-internals]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A Go backend interview today usually has three kinds of rounds. A **no-AI live
coding** round: a shared editor, no assistant, often no running code, 45-60
minutes for one or two problems like a rate limiter, an LRU cache or a worker
pool. An **AI-pair** round: you may use an assistant, and you are judged on
how you steer it, check its output and catch its bugs. And **concept rounds**:
"what does this print?", "slices vs arrays", "why is this map access a crash?",
"design a rate limiter for our API". Knowing Go is not enough to pass: you must
think out loud in a clear order and give short, correct answers to the classic
questions. This lesson is the drill for all of it, with the model answers.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A live coding round is a **driving test**. The
examiner sits next to you. Driving perfectly in silence earns less than
driving well while saying "mirror, signal, checking the blind spot, turning".
Before you start you **ask where to go** (the destination, the roads you may
not take). You **trace the route on the map** with a finger before driving.
You first take the **safe, slow road**, then mention the shortcut. At the end
you **check the mirrors** (tests, edge cases). In the AI-pair version, the
examiner lets you use **GPS**: it is fast, but it sometimes says "turn left"
into a one-way street, and the test is whether you notice.

- clarify = ask the destination (inputs, limits, per-user or global, one process or many)
- examples = trace the route on the map (a tiny input, worked by hand)
- brute force first = the slow, safe road (correct first, then fast)
- optimize = the shortcut, with its cost said out loud (O(n) -> O(1), memory used)
- think aloud = "mirror, signal, turning": say the next step before you type it
- edge cases = potholes (empty input, zero capacity, duplicate key, time going backwards)
- tests = checking the mirrors (table tests, -race, a fake clock)
- AI-pair round = GPS: you read every instruction, you own every line
- predict-the-output = the examiner points at a junction: "what happens if you turn here?"

The rounds and how to play each:

```
round                  what they test                       how to play it
---------------------  -----------------------------------  ----------------------------------------------
no-AI live coding      correct code, structure, speed,       clarify -> example -> plan -> code -> trace ->
                       talking while you think               test; say complexity
AI-pair coding         judgment: prompts, review, tests      small prompts, read every line, run tests + -race,
                                                             explain the bugs you caught
predict the output     slices, maps, defer, closures,        trace state line by line on paper (len/cap,
                       nil interfaces, channels              defer stack, captured variables)
concurrency questions  goroutines, channels vs mutex,        name the shared data, who owns it, how every
                       context, races, leaks                 goroutine stops
system-ish design      rate limiter, cache, queue, worker    requirements -> algorithm -> data structures
                       pool, at service scale                -> concurrency -> many servers -> failure modes
debugging              reading panics, race reports,         reproduce -> first error -> your frame ->
                       goroutine dumps                       smallest fix -> prove with -race
```

🎬 **What the candidate does, step by step.** "Design and code a rate limiter
for our API." A strong answer, minute by minute, then the bucket's state for
every call while the candidate traces it out loud (rate 2 tokens per second,
burst 3, the same numbers as the lab test).

```
minute / what the candidate says                         state of the answer
-------------------------------------------------------  ----------------------------------------------
0  "Per client or global? How many requests per second?  requirements: per API key, 2 req/s, bursts of 3
    One process or many replicas?"                       allowed, one process first, many later
2  "Options: fixed window, sliding log, token bucket.    choice: token bucket, O(1) time and memory
    Token bucket handles bursts and is O(1)."            per key
4  "State: tokens float64, last time.Time, rate,         type TokenBucket struct {mu; rate; burst;
    burst, a mutex, and a Clock so I can test time."     tokens; last; clock}
7  writes NewTokenBucket and Allow                       tokens start at burst (full bucket)
10 "Let me trace it with a fake clock."                  (trace below)

fake clock   call        refill (elapsed x rate, max 3)   tokens before -> after   result
-----------  ----------  -------------------------------  -----------------------  -------
t = 0.00s    Allow #1    0                                3   -> 2                 true
t = 0.00s    Allow #2    0                                2   -> 1                 true
t = 0.00s    Allow #3    0                                1   -> 0                 true
t = 0.00s    Allow #4    0                                0   -> 0                 false (need 1)
t = 0.50s    Allow #5    0.5s x 2 = +1.0                  1.0 -> 0.0               true
t = 0.50s    Allow #6    0                                0.0 -> 0.0               false
t = 0.75s    Allow #7    0.25s x 2 = +0.5                 0.5 -> 0.5               false (keep the half!)
t = 1.00s    Allow #8    0.25s x 2 = +0.5                 1.0 -> 0.0               true
t = 1h       Allow #9    7200 tokens, capped at 3         3   -> 2                 true
t = 1h       Allow #10   0                                2   -> 1                 true
t = 1h       Allow #11   0                                1   -> 0                 true
t = 1h       Allow #12   0                                0   -> 0                 false: the burst stops here

13 "Concurrency: Allow reads and writes tokens, so the   whole Allow under b.mu; test with 100
    whole method holds the mutex."                       goroutines and -race: exactly 3 true
15 "Many replicas: per-process buckets let N x the        next step: shared state in Redis (a Lua
    limit through. Shared store, or limit at the          script doing the same math atomically) or
    gateway. If Redis is down: fail open or closed?"      the API gateway; decide fail-open vs closed
18 "Tests: table test with the fake clock, a -race        tests named; edge cases: rate 0, burst 0,
    test, and a test that time going backwards does       clock jumping backwards (skip refill if
    not add tokens."                                      elapsed < 0)
```

What if you start typing at minute 0 without asking "per client or global?"?
You build a correct global limiter, the interviewer says "it was per API key",
and twenty of your forty-five minutes are gone.

## Learn

Model answers to the questions that come up again and again. Each output block
is copied from a real run in the lab image (Go 1.26).

### 1. Slice internals
A slice is a small struct: **pointer to a backing array, length, capacity**.
Copying a slice copies those three words, not the elements, so two slices can
share one array. `append` writes in place when `len < cap`, and allocates a new,
bigger array when it is full.

```go
a := make([]int, 3, 4)
b := append(a, 1)
c := append(a, 2)
fmt.Println(a, b, c)
fmt.Println(len(b), cap(b))
d := append(c, 3)
d[0] = 9
fmt.Println(a[0], c[0], d[0], len(d), cap(d) >= 5)
```
Real output:

```
[0 0 0] [0 0 0 2] [0 0 0 2]
4 4
0 0 9 5 true
```

`b` and `c` share `a`'s array, so the second append overwrote the first. `c`
was full (len 4, cap 4), so `append(c, 3)` copied to a new array; `d[0] = 9`
does not touch `a` or `c`. Interview line: "append may or may not alias; if
you need an independent slice, copy, or use a full slice expression
`a[:len(a):len(a)]`."

### 2. Maps: no order, not safe for concurrent writes
Iteration order is deliberately random. Concurrent writes (or a write during a
read) are a bug the runtime may catch with `fatal error: concurrent map writes`,
which cannot be recovered (lesson go-bug-squash). Guard with a mutex, use
`sync.Map` for read-mostly caches, or give the map one owner goroutine. A map
value is not addressable: `m["ravi"].Score = 99` does not compile; read, change
the copy, write it back, or store pointers.

### 3. Goroutine vs OS thread
A goroutine is a function scheduled by the Go runtime onto a small number of
OS threads (the M:N scheduler: G goroutines, M threads, P processors =
`GOMAXPROCS`). It starts with a small stack (a few KB) that grows as needed;
an OS thread reserves about 1-8 MB and costs a kernel context switch. Real run,
100 000 goroutines all blocked on one channel:

```
goroutines: 100001
GOMAXPROCS (OS threads running Go code at once): 4
stack memory for 100000 goroutines: 195 MB (about 2 KB each)
after close: 1
```

A blocked goroutine (channel, mutex, network I/O) costs no thread: the
scheduler parks it and runs another. Since Go 1.14 long-running loops are also
preempted asynchronously.

### 4. Channels or a mutex?
"Share memory by communicating" is a guideline, not a law.
- **Mutex** when several goroutines touch one piece of state (a counter, a
  cache, a map): short critical section, simple to read.
- **Channel** when you **hand off** data or ownership, or signal events: a
  pipeline stage, a job queue, "done", a result from a worker.
Rules of thumb: the sender closes, never the receiver; a nil channel blocks
forever (useful to switch off a `select` case); closing twice or sending on a
closed channel panics.

### 5. context
`context.Context` carries a **deadline, a cancellation signal and
request-scoped values** down the call tree. Contexts form a tree: cancelling a
parent cancels all children. Every blocking call in a request path takes `ctx`
as the first argument (`QueryContext`, `NewRequestWithContext`) and every loop
that waits uses `select` with `case <-ctx.Done():`. Always `defer cancel()`
after `WithTimeout`/`WithCancel`. `context.WithCancelCause` + `context.Cause`
record *why* it was cancelled (the lab's worker pool returns the first job error
this way). Do not store contexts in structs; do not pass `nil`.

### 6. Errors: wrapping, Is and As
```go
var ErrNotFound = errors.New("note not found")

func getNote(id int) error { return fmt.Errorf("get note %d: %w", id, ErrNotFound) }

err := fmt.Errorf("handler: %w", getNote(7))
fmt.Println(err)
fmt.Println(errors.Is(err, ErrNotFound))
fmt.Println(err == ErrNotFound)
_, err = os.Open("/nope.txt")
var pe *fs.PathError
if errors.As(err, &pe) {
    fmt.Println("op:", pe.Op, "path:", pe.Path, "err:", pe.Err)
}
fmt.Println(errors.Is(err, fs.ErrNotExist))
```
```
handler: get note 7: note not found
true
false
op: open path: /nope.txt err: no such file or directory
true
```

`%w` keeps the chain; `errors.Is` walks it looking for a value, `errors.As`
looking for a type. `==` only compares the outermost error. Add context at each
layer ("get note 7: ..."), handle an error once (log it **or** return it).

### 7. The nil interface trap
An interface value is a pair **(dynamic type, value)**. It is nil only when
both are nil. Returning a nil `*MyErr` as `error` gives `(*MyErr, nil)`, which
is not nil:

```go
type MyErr struct{}

func (*MyErr) Error() string { return "boom" }

func find(fail bool) error {
    var e *MyErr
    if fail {
        e = &MyErr{}
    }
    return e // BUG: a typed nil pointer becomes a non-nil error
}

err := find(false)
fmt.Println(err == nil)
fmt.Printf("%T\n", err)
var e2 error
fmt.Println(e2 == nil)
fmt.Printf("%v\n", e2)
```
```
false
*main.MyErr
true
<nil>
```

`find(false)` "succeeded", yet the caller's `if err != nil` fires: the
interface holds type `*main.MyErr` with a nil value. A plain `var e2 error` is
(nil, nil), so it is nil. Fix: return a literal `nil` on the success path,
never a typed nil pointer.

### 8. defer: LIFO, arguments evaluated at once
`defer` pushes a call on a per-function stack; calls run last-in first-out when
the function returns. The **arguments are evaluated when the defer line runs**.
A deferred closure can change **named** results after `return` set them.

```go
func f() (n int) {
    defer func() { n *= 2 }()
    n = 3
    return n + 1
}

func main() {
    for i := range 3 {
        defer fmt.Println("defer", i)
    }
    x := 1
    defer fmt.Println("x at defer time:", x)
    x = 2
    fmt.Println("f() =", f())
}
```
```
f() = 8
x at defer time: 1
defer 2
defer 1
defer 0
```

`f` sets `n = 3`, `return n + 1` sets `n = 4`, the deferred `n *= 2` makes it
8. `x` was 1 when its defer line ran. The loop's defers come out in reverse.

### 9. Closures and loop variables
Since Go 1.22 each loop iteration has its **own** copy of the loop variable, so
closures created in a loop see 0, 10, 20, not 30, 30, 30:

```go
var fs []func() int
for i := 0; i < 3; i++ {
    fs = append(fs, func() int { return i * 10 })
}
var out []int
for _, f := range fs {
    out = append(out, f())
}
fmt.Println(out)

next := func() func() int {
    c := 0
    return func() int { c++; return c }
}()
next()
next()
fmt.Println(next())

total := 0
add := func(n int) { total += n }
add(5)
add(7)
fmt.Println(total)
```
```
[0 10 20]
3
12
```

A closure captures variables, not values: the counter closure keeps its `c`
alive between calls (1, 2, then prints 3), and `add` changes the outer `total`
(5 + 7 = 12). In Go 1.21 and older the first line would have been `[30 30 30]`.

### 10. Garbage collector basics
Go's GC is a **concurrent, tri-color mark-and-sweep** collector, non-moving and
non-generational. Most marking runs alongside your goroutines; stop-the-world
pauses are short (usually well under a millisecond). Go 1.26 turns on the
"Green Tea" collector by default, which scans memory page by page for better
CPU cache use; the model you explain stays the same. `GOGC=100` (default)
starts a cycle when the heap has grown 100% since the last live heap;
`GOMEMLIMIT` sets a soft memory ceiling (useful in containers). One real
`GODEBUG=gctrace=1` line from a program that allocates and drops 1 MB buffers:

```
gc 9 @0.013s 9%: 0.033+0.14+0.005 ms clock, 0.13+0.051/0.067/0.016+0.021 ms cpu, 9->9->9 MB, 9 MB goal, 0 MB stacks, 0 MB globals, 4 P
```

Cycle 9, 9% of CPU in GC so far, the wall-clock phases in milliseconds, heap
9 MB at start and end with 9 MB live, goal 9 MB, 4 Ps. Less allocation is the
best GC tuning: reuse buffers, preallocate slices, avoid needless pointers.

### 11. Escape analysis
The compiler decides whether a value can live on the goroutine's **stack**
(free when the function returns) or must **escape to the heap** (GC work).
Returning a pointer to a local is fine in Go (unlike C++: no dangling
pointer), it just moves the value to the heap. See the compiler's decisions:

```
$ go build -gcflags=-m ./esc
esc/main.go:7:6: can inline onStack
esc/main.go:12:6: can inline escapes
esc/main.go:13:2: moved to heap: n
esc/main.go:18:21: ~r0 escapes to heap
```

(Output trimmed to the lines about our two functions.) `onStack` keeps its
`Note` on the stack; `escapes` returns `&n`, so `n` is "moved to heap".
Interview line: "values passed to `fmt.Println` or stored in interfaces often
escape; I measure with `-gcflags=-m` and benchmarks before optimizing."

### 12. The three classic coding tasks, in one breath each
1. **Token-bucket rate limiter**: tokens, last time, rate, burst, mutex,
   injectable clock; refill on each call, `min(burst, tokens + elapsed*rate)`.
2. **LRU cache**: `map[key]*list.Element` + `container/list`; Get =
   find + `MoveToFront`; Put = update or `PushFront`, then if over capacity
   remove `Back()` **and** its map entry. Both O(1).
3. **Bounded worker pool**: N goroutines ranging over a jobs channel, results
   written by index, `WithCancelCause` for the first error, the feeder
   `select`s on `ctx.Done()`, `close(jobs)` then `wg.Wait()`. No goroutine
   outlives the call.

## Do it
The lab is a timed drill: about 15 minutes each for a token-bucket limiter
with a fake clock (under `-race`), an O(1) LRU cache (the test times it), a
bounded worker pool with cancellation and a leak check, then six "what does
this print?" programs whose output you write into `answers.txt` before running
them. Finish by running the whole drill twice under the race detector.

## Check yourself
The quiz mixes predict-the-output questions (slices, defer, closures, nil
interfaces, channels) with the classic concept questions (goroutines vs
threads, channels vs mutexes, context, error wrapping, GC, escape analysis).

## Interview angle
Say your plan before you code, trace a small example with real numbers, name
the complexity, and finish with tests and `-race`. Keep concept answers to
three or four sentences plus one example, then stop and let them ask the
follow-up. In an AI-pair round, write the tests or the trace yourself, give
the assistant small tasks, and read every line it returns: interviewers watch
whether you catch its race, its leak or its nil-interface bug.
