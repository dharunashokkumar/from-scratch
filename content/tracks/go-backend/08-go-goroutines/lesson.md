---
id: go-goroutines
title: Goroutines and sync.WaitGroup
track: go-backend
level: 1
minutes: 45
prerequisites: [go-slices-maps, go-errors, go-packages]
skills: [goroutines, waitgroup, go-scheduler, gomaxprocs, loop-variable-capture, semaphore-pattern, goroutine-leaks]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A backend spends most of its time **waiting**: for the database, for another
service, for the disk. If Ravi's shop API checks stock, price and delivery
one after another, and each call takes 100ms, the customer waits 300ms. If it
asks all three at the same time, the customer waits about 100ms. Go makes
"do these at the same time" a one-word change: `go`. Every Go HTTP server
already runs each request in its own goroutine, so you are using goroutines
from your first `net/http` program, whether you know it or not. Interviewers
for backend roles always ask about them, and the classic bugs (the program
exits too early, the loop variable, the leak) are exactly what they probe.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi runs a shop. Orders come in and each one must
be packed. Ravi (the **main goroutine**) can pack them himself, one by one, or
he can write each order on a **task slip** and hand it to a helper. Handing
out a slip takes a second; the helper then packs while Ravi does other things.
The shop has only a few **packing tables**, and each table needs a **worker
standing at it**. A **manager** keeps moving slips onto free tables. On the wall
hangs a **tally board**: Ravi writes +1 for every slip he hands out, each helper
crosses off one when done, and Ravi waits at the door until the board says 0.
When Ravi **locks the shop and goes home**, every helper is sent home too, even
in the middle of a box.

- goroutine = a task slip being worked on (a function running on its own)
- `go f()` = hand a slip to a helper and walk away at once (does not wait)
- main goroutine = Ravi himself (when he leaves, the shop closes)
- G = the task slip (goroutine: its code, its own small stack, where it is)
- M = a worker person (an OS thread, the thing the CPU really runs)
- P = a packing table (a slot to run Go code; there are GOMAXPROCS of them)
- scheduler = the manager who puts slips on free tables and swaps out a slip that is waiting
- `sync.WaitGroup` = the tally board on the wall
- `wg.Add(1)` = write +1 on the board (before handing out the slip)
- `wg.Done()` = a helper crosses off one (always, even if packing failed)
- `wg.Wait()` = Ravi stands at the door until the board shows 0
- semaphore channel = a bowl with N tokens: no token, no packing

What you can do, and what happens:

```
go f()                    start f in a new goroutine, do NOT wait     (caller keeps going)
f()                       plain call: wait until f returns            (no concurrency)
wg.Add(n)                 board += n                                  (call BEFORE `go`)
wg.Done()                 board -= 1                                  (use defer, never skip)
wg.Wait()                 block until board == 0                      (board < 0 = panic)
wg.Go(f)                  Add(1) + go + defer Done, in one call       (Go 1.25+)
runtime.GOMAXPROCS(0)     how many tables (P) exist                   (default: CPU count)
runtime.NumGoroutine()    how many slips are alive right now          (leak check)
main returns              shop closes: ALL goroutines killed          (no cleanup, no wait)
sem := make(chan struct{}, 2)  a bowl with 2 tokens                    (at most 2 at once)
```

🎬 **What the program does, step by step.** Ravi packs orders A, B and C.
`pack` sleeps 100ms (the packing), then returns `"packed A"` and so on.
GOMAXPROCS is 4, so there are 4 tables.

```go
results := make([]string, 3)
var wg sync.WaitGroup
for i, o := range []string{"A", "B", "C"} {
    wg.Add(1)
    go func() {
        defer wg.Done()
        results[i] = pack(o)
    }()
}
wg.Wait()
fmt.Println(results)
```

```
time   line / event                         state after it
-----  -----------------------------------  ----------------------------------------------------
0ms    results := make([]string, 3)         results ["" "" ""]   goroutines: main(running)
0ms    var wg sync.WaitGroup                board 0
0ms    round 1: i=0, o="A"                  (new i and o for this round, Go 1.22+)
0ms      wg.Add(1)                          board 1
0ms      go func(){...}()                   G1 created: runnable, holds i=0 o="A"; main keeps going
0ms    round 2: i=1, o="B"
0ms      wg.Add(1)                          board 2
0ms      go func(){...}()                   G2 created: runnable (i=1 o="B")
0ms    round 3: i=2, o="C"
0ms      wg.Add(1)                          board 3
0ms      go func(){...}()                   G3 created: runnable (i=2 o="C")
0ms    round 4: no more orders              loop ends
0ms    wg.Wait()                            board 3 > 0: main BLOCKED (waiting on wg)
0ms    scheduler puts G1, G2, G3 on tables  G1 running -> sleeping(100ms), same for G2, G3
                                            main blocked, G1 sleeping, G2 sleeping, G3 sleeping
100ms  G2 wakes: results[1] = "packed B"    results ["" "packed B" ""]
100ms  G2 defer wg.Done()                   board 2   G2 done
100ms  G3 wakes: results[2] = "packed C"    results ["" "packed B" "packed C"]
100ms  G3 defer wg.Done()                   board 1   G3 done
100ms  G1 wakes: results[0] = "packed A"    results ["packed A" "packed B" "packed C"]
100ms  G1 defer wg.Done()                   board 0   G1 done
100ms  board hit 0: main runnable           main running again
100ms  fmt.Println(results)                 prints [packed A packed B packed C]
100ms  main returns                         program exits (no goroutines left anyway)
```

The helpers finished in the order B, C, A (any order is possible), yet the
output is in order A, B, C, because each goroutine writes only its own slot
`results[i]`. Total time: about 100ms instead of 300ms.

Without `wg.Wait()`, main reaches `fmt.Println` at 0ms, prints `[  ]` (three
empty strings), returns, and the three helpers are killed in the middle of
packing: nothing is ever packed.

## Learn

### 1. Your first goroutine (and why it printed nothing)

Put `go` in front of a function call and Go runs that call in a new
goroutine. The caller does not wait for it.

```go
package main

import "fmt"

func sayHi(name string) {
	fmt.Println("hi from", name)
}

func main() {
	go sayHi("Ravi")
	fmt.Println("main is done")
}
```

Real output (Go 1.26):

```
main is done
```

Step by step:
1. `go sayHi("Ravi")` creates a goroutine. It is *runnable*, not running yet.
2. main goes straight on and prints `main is done`.
3. main returns. **When main returns, the program ends** and every other
   goroutine is killed, finished or not. `sayHi` never got to print.

Never "fix" this with `time.Sleep`. A sleep is a guess: too short and work is
lost, too long and you waste time. Wait for the work itself.

### 2. Waiting properly: sync.WaitGroup

A `WaitGroup` is a counter with three methods:
1. `wg.Add(n)` before you start n goroutines (counter += n).
2. `defer wg.Done()` as the first line inside each goroutine (counter -= 1
   when it returns, even after a panic or an early `return`).
3. `wg.Wait()` blocks until the counter is 0.

```go
func pack(order string) {
	time.Sleep(100 * time.Millisecond) // pretend packing takes 100ms
	fmt.Println("packed", order)
}

func main() {
	start := time.Now()
	var wg sync.WaitGroup
	for _, o := range []string{"order-1", "order-2", "order-3"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pack(o)
		}()
	}
	wg.Wait()
	fmt.Println("all packed in", time.Since(start).Round(10*time.Millisecond))
}
```

Real output:

```
packed order-2
packed order-3
packed order-1
all packed in 100ms
```

Three jobs of 100ms each took 100ms in total, and they finished in a random
order. Run it again and the order may change. Two rules that catch beginners:
- Call `Add` **before** the `go` statement, in the parent. If the goroutine
  calls `Add` itself, `Wait` may run first, see 0, and return too early.
- Pass a WaitGroup by pointer (`*sync.WaitGroup`) if you hand it to a named
  function. A copy is a different counter, and `go vet` warns about it.

### 3. The short form: wg.Go (Go 1.25+)

Go 1.25 added `wg.Go(f)`: it does `Add(1)`, starts `f` in a goroutine, and
calls `Done` when `f` returns. You cannot forget either half.

```go
results := make([]int, 5)
var wg sync.WaitGroup
for i := range 5 {
	wg.Go(func() {
		results[i] = i * i
	})
}
wg.Wait()
fmt.Println(results)
```

Real output: `[0 1 4 9 16]`. Use `wg.Go` in new code; you will still read
`Add`/`Done` everywhere in older code and in interviews.

### 4. Goroutine vs OS thread vs C++ std::thread, and the scheduler

| | C++ `std::thread` / OS thread | Go goroutine |
|---|---|---|
| Who manages it | the operating system kernel | the Go runtime (scheduler) |
| Start cost | a system call, ~1-8 MB stack reserved | a function call, ~2 KB stack that grows |
| How many | hundreds to a few thousand | hundreds of thousands are fine |
| Must join? | yes, or `std::terminate` | no join; you wait with WaitGroup or channels |
| Return value | through `std::future` / shared state | through a slice slot, a channel, or a struct |

The scheduler is the **G-M-P** model:
1. **G** is a goroutine: its code, its stack and where it stopped.
2. **M** is an OS thread (machine). Only an M can execute instructions.
3. **P** is a processor slot. An M must hold a P to run Go code. There are
   `GOMAXPROCS` Ps, by default the number of CPUs the process may use.
4. Each P has a queue of runnable Gs. Its M takes the next G and runs it.
5. When a G blocks (channel, lock, sleep, network wait), the scheduler parks
   it and runs another G on the same M. No OS thread sits idle.
6. A P with an empty queue *steals* half the queue of a busy P.
7. A G that runs too long without blocking is preempted (about every 10ms),
   so one busy loop cannot hog a P.

```go
fmt.Println("CPUs:", runtime.NumCPU(), "GOMAXPROCS:", runtime.GOMAXPROCS(0))
```

Real output in the lab container: `CPUs: 4 GOMAXPROCS: 4`. Started with the
environment variable `GOMAXPROCS=1`: `CPUs: 4 GOMAXPROCS: 1`. With one P your
goroutines still take turns (concurrency), but only one runs at any instant
(no parallelism). Since Go 1.25 the default also respects a container's CPU
limit, so a pod limited to 2 CPUs gets GOMAXPROCS 2.

### 5. Closures and the loop variable (the Go 1.22 change)

A `func() {...}` written inside a loop is a **closure**: it uses variables
from the surrounding code by reference, not by copy. Before Go 1.22 a `for`
loop had **one** variable `i` for the whole loop. Every goroutine captured that
same `i`, and by the time they ran, the loop had finished and `i` was 3.
Since Go 1.22, every round gets a **new** `i`.

The rule follows the `go` line in `go.mod`, so you can see both behaviours
with the same program and the same Go 1.26 compiler:

```go
for i := 0; i < 3; i++ {
	wg.Add(1)
	go func() {
		defer wg.Done()
		mu.Lock()
		seen = append(seen, i)
		mu.Unlock()
	}()
}
```

Real output with `go 1.21` in go.mod:

```
goroutines saw: [3 3 3]
```

`go vet` on that module: `main.go:17:24: loop variable i captured by func literal`.

Real output with `go 1.26` in go.mod:

```
goroutines saw: [2 0 1]
```

The old fix, which you will meet in older code and interview questions, was
`i := i` as the first line in the loop, or passing it in: `go func(i int) {...}(i)`.
In Go 1.22+ neither is needed.

### 6. Collect results in order, and limit how many run

The pattern from the lab: make the result slice first, give each goroutine
its own index. Different goroutines writing different elements of a slice is
safe; many goroutines doing `results = append(results, r)` is a data race.

```go
func fetch(url string) string {
	time.Sleep(100 * time.Millisecond) // a slow network call
	return "body of " + url
}
// in main: urls has 6 entries
bodies := make([]string, len(urls))
for i, u := range urls {
	wg.Go(func() { bodies[i] = fetch(u) })
}
wg.Wait()

sem := make(chan struct{}, 2) // at most 2 at a time
for i, u := range urls {
	wg.Go(func() {
		sem <- struct{}{}        // take a slot (blocks if 2 are taken)
		defer func() { <-sem }() // give the slot back
		bodies[i] = fetch(u)
	})
}
wg.Wait()
```

Real output for 6 URLs:

```
serial:      600ms
all at once: 100ms body of /a ... body of /f
2 at a time: 300ms
```

The buffered channel is a **semaphore**: its capacity is the number of
tokens. Sending puts a token in and blocks when the channel is full. Two at a
time means 6/2 = 3 waves of 100ms. You will meet channels properly in the next
lesson; here they are just a bowl of tokens.

### 7. Cheap, but not free; and your first leak

```go
for range 100_000 {
	wg.Go(func() { <-stop }) // each one waits until we close stop
}
```

Real output:

```
goroutines at start: 1
goroutines now: 100001
stack memory: 195 MB for 100000 goroutines (~2 KB each)
goroutines after close+Wait: 1
```

100,000 goroutines cost about 195 MB of stacks. Cheap compared with threads,
but a goroutine that never ends keeps its memory forever. That is a
**goroutine leak**: a goroutine blocked on something that will never happen.

```go
func lookupPrice(item string) (int, bool) {
	ch := make(chan int) // unbuffered
	go func() {
		time.Sleep(50 * time.Millisecond) // slow service
		ch <- 120                          // blocks forever if nobody receives
	}()
	select {
	case p := <-ch:
		return p, true
	case <-time.After(10 * time.Millisecond):
		return 0, false
	}
}
```

Real output after calling it in batches of 100:

```
after 100 calls: 101 goroutines alive
after 200 calls: 201 goroutines alive
after 300 calls: 301 goroutines alive
```

Every timed-out call leaves one goroutine stuck on `ch <- 120` forever. A
server that does this on every request slowly runs out of memory. The fix
(`make(chan int, 1)`, so the late send succeeds and the goroutine exits)
comes in the channels and context lessons. For now, the habit: before you
write `go`, answer **"how and when does this goroutine end?"**

### 8. Checklist before you type `go`
1. Who waits for it? (WaitGroup, channel, or `errgroup` later.)
2. Where does its result go? (Its own slice slot, or a channel.)
3. How does it stop? (Work done, channel closed, or ctx cancelled.)
4. How many can exist at once? (Unbounded fan-out can overload a database.)
5. Does it touch shared data? (Then you need the sync lesson, and `-race`.)

## Do it
The lab builds a fetch fan-out on a fake slow `Fetcher`: a serial baseline, a
one-goroutine-per-URL `FetchAll` that keeps results in order (the test measures
that it is several times faster than serial), a `FetchLimited` that never runs
more than N at once using a buffered-channel semaphore, and a `Start` function
that returns immediately and leaves no goroutine behind. Every check runs with
`-race`.

## Check yourself
The quiz covers what happens when main returns, WaitGroup rules (Add before
go, Done with defer), what G, M and P are, GOMAXPROCS, the pre-1.22 loop
variable bug, collecting results by index, and spotting a goroutine leak.

## Interview angle
Expect "goroutine vs thread", "what is GOMAXPROCS", and a code snippet with a
loop starting goroutines: does it print what you expect, does main wait, is
there a race on a shared slice? A strong answer names the G-M-P model in one
sentence, uses WaitGroup (or `wg.Go`) correctly, explains why Go 1.22 changed
loop variables, and always says how each goroutine ends and how many can run
at once (bounded concurrency), because unbounded fan-out and leaks are what
take real services down.
