---
id: go-bug-squash
title: "Bug squash: a data race, a goroutine leak and a nil map"
track: go-backend
level: 3
minutes: 60
prerequisites: [go-goroutines, go-channels, go-select-context, go-sync-race, go-testing, go-rest-service]
skills: [race-detector, goroutine-leaks, nil-map-panic, stack-traces, pprof-goroutine, debugging]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Three bugs cause a large share of real Go backend incidents: a **data race**
on shared state ("fatal error: concurrent map writes" at 3 a.m.), a
**goroutine leak** (memory climbs all day, a restart "fixes" it, it comes
back), and a **nil map write** (a panic on the first request after a deploy).
None of them is found by the compiler, and two of them hide in normal tests.
What separates a junior from a strong backend engineer is not avoiding every
bug, it is the method: reproduce, read the evidence the Go runtime gives you
(stack traces, race reports, goroutine dumps), make the smallest fix, and prove
it with a test. SRE-style interviews now include exactly this kind of
break-fix round.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's shop has three problems.
**One:** the staff keep a tally of customers on a **whiteboard**. Two staff see
"46", both rub it out and both write "47" at the same moment: one customer
vanished from the count. Sometimes they bump into each other so hard the
board falls over (the crash). **Two:** a delivery boy is told "hand this parcel
to the customer **in person**". The customer got tired of waiting and left. The
boy stands at the door holding the parcel **forever**; every hour there are
more boys standing at doors, and the shop runs out of staff. **Three:** the
shop plan says "a cupboard for orders", but nobody ever **built** it. The first
person who tries to put an order inside walks into the wall.

To find out what happened, you have three kinds of evidence:
- the **accident report** after someone walked into the wall (a panic stack trace)
- the **CCTV replay** showing two people writing on the same board cell (the race detector report)
- a **roll call** where every worker says what they are doing right now (a goroutine dump)

The terms, mapped:

- data race = two staff writing the same whiteboard cell with no turn-taking (two goroutines, same memory, at least one write, no sync)
- `sync.Mutex` = a marker pen there is only one of: whoever holds it may write, others wait
- `go test -race` = the CCTV system: it watches every memory access while tests run and reports conflicting ones
- goroutine leak = a delivery boy waiting forever at a door nobody will open (a goroutine blocked forever)
- unbuffered channel send `ch <- v` = hand over in person: blocks until someone receives
- `make(chan int, 1)` = a mailbox at the door: drop the parcel, walk away
- nil map = the cupboard on the plan that was never built (`var m map[string]int` or a struct field never `make`d)
- panic stack trace = the accident report, newest call first, with file:line for each step
- goroutine dump (SIGQUIT, `/debug/pprof/goroutine`) = the roll call with each worker's state (`[chan send]`, `[select]`, `[running]`)

The three bugs side by side:

```
bug              symptom in production                   how it shows itself              fix
---------------  --------------------------------------  -------------------------------  ------------------------------
nil map write    panic on first write, 500 or crash      "assignment to entry in nil      make the map in the constructor
                 right after deploy                      map" + stack trace
data race        wrong counts; sometimes "fatal error:   only with -race (or by luck):    guard with sync.Mutex / atomic,
                 concurrent map writes" kills process    "WARNING: DATA RACE" report      or give the data one owner
goroutine leak   memory + goroutine count grow all day,  NumGoroutine keeps rising;       buffered channel, or sender
                 never come down                         dump shows many [chan send]      selects on ctx.Done()
```

🎬 **What the program does, step by step.** Three short traces, one per bug,
from the lab's code. The numbers come from real runs in the lab image.

```
BUG 3: the nil map
Go line / event                         state after it
--------------------------------------  ---------------------------------------------------
c := NewCache()                         c = &Cache{mu: unlocked, items: nil}   (never made!)
c.Put(Order{ID: "o1", Item: "pen"})     c.mu locked
   c.items["o1"] = o                    write into a nil map -> runtime panics
                                        "panic: assignment to entry in nil map"
                                        stack: Cache.Put orders.go:40 <- TestCachePutGet orders_test.go:17
fix: NewCache returns &Cache{items: make(map[string]Order)} -> items = map[] (empty, writable)

BUG 1: the race on s.hits (50 requests at once, 2 of them shown in detail)
s.hits["/stats"]++ is really three steps: READ old value, ADD 1, WRITE new value
G12: READ  hits["/stats"]               G12 holds 45
G15: READ  hits["/stats"]               G15 holds 45   (G12 has not written yet)
G12: WRITE 45+1                         hits["/stats"] = 46
G15: WRITE 45+1                         hits["/stats"] = 46   <- one request lost
... 50 goroutines later                 real run: Hits("/stats") = 46, want 50
with -race                              "WARNING: DATA RACE  Read at ... by goroutine 15 ...
                                         Previous write at ... by goroutine 12" (orders.go:80)
without -race, sometimes                "fatal error: concurrent map writes" (process dies)
fix: s.mu.Lock(); s.hits[path]++; s.mu.Unlock()  -> every READ-ADD-WRITE happens alone

BUG 2: the leak (PriceWithTimeout, deadline 10ms, slow lookup 30ms, 3 calls)
start                                   goroutines = 1 (main)
call 1: ch := make(chan int)            ch: unbuffered, no receiver yet
        go func(){ ch <- price }()      goroutines = 2 (worker 1 sleeping 30ms)
        select: ctx.Done() at 10ms      returns 0, "context deadline exceeded"; nobody reads ch now
call 2: same                            goroutines = 3 (worker 2 sleeping)
call 3: same                            goroutines = 4 (worker 3 sleeping)
t = 30ms+: worker 1 wakes, ch <- 100    no receiver, ever -> blocked forever in [chan send]
           workers 2 and 3 the same     3 goroutines stuck forever
after 100ms                             real run: "after 100ms: 4 goroutines" (should be 1)
fix: ch := make(chan int, 1)            worker's send drops the value in the buffer and returns;
                                        worker exits; the channel is garbage collected
```

What if you "fix" the race by running tests without `-race`? They pass 9 times
out of 10, the bug ships, and the race detector you skipped is the only tool
that would have pointed at line 80.

## Learn

### 1. A method, not luck

1. **Reproduce** with the fastest loop you have: one failing test, run with
   `go test -race -count=1 -run TestName ./...`. `-count=1` disables the test
   cache so you really re-run.
2. **Read the first error from the top.** Later failures are often caused by
   the first one (a panic stops the whole test binary).
3. **Find the first frame in your own code** in the stack: that is where to
   look, not inside `runtime` or `testing`.
4. **Explain the cause in one sentence** before you edit ("the map is never
   made", "two goroutines write `hits` without a lock").
5. **Smallest correct fix**, then **prove** it: the test that failed passes,
   the whole suite passes under `-race`, twice (`-count=2`), because flaky
   concurrency bugs often pass once.

### 2. Reading a panic stack trace

The lab's first run prints (real output):

```
--- FAIL: TestCachePutGet (0.00s)
panic: assignment to entry in nil map [recovered, repanicked]

goroutine 23 [running]:
testing.tRunner.func1.2({0x7d12a0, 0xaa0f10})
	/usr/local/go/src/testing/testing.go:1974 +0x419
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1977 +0x67f
panic({0x7d12a0?, 0xaa0f10?})
	/usr/local/go/src/runtime/panic.go:860 +0x13a
example.com/orders.(*Cache).Put(0xc000092330, {{0x81ed2b, 0x2}, {0x81ee6e, 0x3}, 0x2})
	/lab/orders.go:40 +0xcc
example.com/orders.TestCachePutGet(0xc0000e0488)
	/lab/orders_test.go:17 +0xc5
```

Step by step:
1. Line 2 is the **reason**: `assignment to entry in nil map`. Other common
   ones: `invalid memory address or nil pointer dereference`, `index out of
   range [3] with length 3`, `send on closed channel`.
2. `goroutine 23 [running]` is the goroutine that panicked.
3. The frames go from **newest to oldest**. Skip the `testing` and `runtime`
   frames on top. The first frame in your package is
   `(*Cache).Put ... /lab/orders.go:40`: the write `c.items[o.ID] = o`.
4. The next frame says who called it: the test, at line 17.
5. The hex numbers are argument words and offsets; you rarely need them.
Now ask: why is `items` nil there? Because `NewCache` returns `&Cache{}` and
the zero value of a map is nil.

### 3. The nil map rule

A nil map can be **read** (it behaves as empty) but not **written**. Real
output of a tiny program:

```go
var nm map[string]int
fmt.Println(nm["x"], len(nm), nm == nil)
```
```
0 0 true
```

So code that only reads in tests passes, and the first write in production
panics. Fixes, best first:
1. Make every map in the constructor: `&Cache{items: make(map[string]Order)}`.
   Every type with a map field gets a `NewX` function, and callers use it.
2. If the zero value must be usable (like `sync.Mutex` is), make the map
   lazily in the method, under the lock: `if c.items == nil { c.items = ... }`.
C++ comparison: `std::map` is always constructed; a Go map variable is closer
to a null pointer to a hash table until `make` runs.

### 4. Data races and the race detector

A **data race**: two goroutines access the same memory, at least one writes,
and nothing orders them (no mutex, no channel, no atomic). In Go a data race is
a bug, full stop: the result can be a wrong number, a torn value, or a crashed
runtime. HTTP handlers make this easy to write, because **every request runs
on its own goroutine** and any field of a shared `Server` struct is shared.

Without `-race`, the lab's middleware sometimes crashes the whole process
(real output, call arguments trimmed):

```
fatal error: concurrent map writes

goroutine 19 [running]:
internal/runtime/maps.fatal({0x6bbadb?, 0x130?})
	/usr/local/go/src/runtime/panic.go:1181 +0x18
example.com/orders.(*Server).Routes.(*Server).count.func5(...)
	/lab/orders.go:80 +0x4f
```

`fatal error` is not a panic: `recover` cannot catch it. With `-race`, the
report names both sides (real output, trimmed):

```
WARNING: DATA RACE
Read at 0x00c0000a56b0 by goroutine 15:
  runtime.mapaccess1_faststr()
  example.com/orders.(*Server).Routes.(*Server).count.func5()
      /lab/orders.go:80 +0xc4

Previous write at 0x00c0000a56b0 by goroutine 12:
  runtime.mapassign_faststr()
  example.com/orders.(*Server).Routes.(*Server).count.func5()
      /lab/orders.go:80 +0xf6

Goroutine 15 (running) created at:
  sync.(*WaitGroup).Go()
      /usr/local/go/src/sync/waitgroup.go:238 +0x72
```

and at the end of the test:

```
--- FAIL: TestConcurrentRequests (0.00s)
    orders_test.go:54: Hits(/stats) = 46 after 50 requests, want 50
    testing.go:1712: race detected during execution of test
```

How to read it: the two blocks are the two conflicting accesses (here both on
line 80, `s.hits[r.URL.Path]++`), with full stacks; the "created at" blocks say
where each goroutine was started. Facts about the detector:
- it only reports races that **actually happen** during the run, so tests
  must exercise concurrency (50 parallel requests here);
- it makes programs several times slower and bigger in memory, so you use it
  in tests and CI, not usually in production;
- on Linux it needs cgo (`CGO_ENABLED=1`), which the lab image has.

Fixes: a `sync.Mutex` next to the map, locked in **every** access including
the reader (`Hits`); `sync/atomic` counters for plain numbers; or one goroutine
that owns the map and receives updates over a channel. Do not lock the whole
handler: hold the lock only around the shared data.

### 5. Goroutine leaks

A goroutine is cheap (a few KB of stack) but never free, and Go has no way to
kill one from outside: it must return by itself. A leak is a goroutine blocked
forever: sending on a channel nobody reads, receiving from a channel nobody
closes, or waiting on a lock nobody unlocks. Real output of the leak program
from the trace:

```
start: 1 goroutines
call 1: err=context deadline exceeded goroutines=2
call 2: err=context deadline exceeded goroutines=3
call 3: err=context deadline exceeded goroutines=4
after 100ms: 4 goroutines
```

To see **where** they are stuck, ask the runtime for a goroutine profile. In
code, `pprof.Lookup("goroutine").WriteTo(os.Stdout, 1)` prints (real output):

```
goroutine profile: total 4
3 @ 0x47f9ae 0x414fdc 0x414bd7 0x4de8f6 0x486041
#	0x4de8f5	main.price.func1+0x35	/tmp/leak/main.go:16
```

"3 goroutines with the same stack, at line 16" (the `ch <- 100`). On a live
service, three ways to get the same view:
1. import `net/http/pprof` on an internal admin port and open
   `/debug/pprof/goroutine?debug=1` (grouped) or `?debug=2` (every goroutine
   with its state);
2. send `SIGQUIT` (`kill -QUIT <pid>`, or Ctrl+\ in a terminal): the process
   prints every goroutine and exits. Real output, trimmed:
   ```
   SIGQUIT: quit
   PC=0x487b81 m=0 sigcode=0
   ...
   goroutine 1 gp=0x372bca4c81e0 m=nil [sleep]:
   ```
   followed, further down, by the three stuck workers, each shown as
   `goroutine 19 gp=... m=nil [chan send]:` with its stack;
3. in a test, compare `runtime.NumGoroutine()` before and after, with a short
   sleep to let finished goroutines exit (what the lab does). The library
   `go.uber.org/goleak` automates this check.

In the lab the failing test prints its own dump (real output, one of 20 stuck
goroutines):

```
goroutine 79 [chan send]:
example.com/orders.(*Server).PriceWithTimeout.func1()
	/lab/orders.go:90 +0x78
created by example.com/orders.(*Server).PriceWithTimeout in goroutine 68
	/lab/orders.go:89 +0x153
```

Fix: `make(chan int, 1)`. There is exactly one send, so a buffer of one means
the send never blocks, the worker returns, and the unread channel is garbage
collected. The other correct fix is to make the sender give up too:
`select { case ch <- p: case <-ctx.Done(): }`. A rule that prevents most leaks:
**whoever starts a goroutine must know how it stops.**

### 6. Prevent the next one

1. Run `go test -race ./...` in CI on every change, and `-count=2` or more on
   concurrency-heavy packages.
2. Constructors make maps and channels; reviewers flag `&T{}` for types with
   map fields.
3. Every goroutine gets a stop path: a context, a closed channel, or a
   buffered result channel.
4. Export `runtime.NumGoroutine()` as a metric and alert on steady growth.
5. Keep `net/http/pprof` on an internal port so a dump is one curl away during
   an incident.

## Do it
The lab gives you Ravi's order service with exactly these three bugs and tests
that expose them. Run `go test -race -count=1 ./...`, read each piece of
evidence (panic stack, race report, goroutine dump), fix `orders.go` with the
smallest change, and get a clean run. Budget: 30 minutes.

## Check yourself
The quiz asks you to read stack traces and race reports, to tell a panic from
a fatal error, to name the goroutine state of a leak, and to pick the right fix
for each bug.

## Interview angle
Debugging rounds give you a broken service and watch your method. Say what you
are doing: reproduce, read the first error, find your frame, name the cause,
fix, prove with `-race` twice. Typical questions: "what is a data race and how
do you find one?", "how do you find a goroutine leak in production?", "why does
this code panic only after deploy?". In an AI-pair round, the AI may suggest
`recover()` around the map write or a `time.Sleep` to "fix" the race: explain
why neither fixes anything.
