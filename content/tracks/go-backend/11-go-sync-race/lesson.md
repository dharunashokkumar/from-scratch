---
id: go-sync-race
title: Data races, the race detector, mutexes and atomics
track: go-backend
level: 2
minutes: 55
prerequisites: [go-goroutines, go-channels, go-select-context]
skills: [data-races, race-detector, sync-mutex, sync-rwmutex, sync-once, sync-atomic, lock-ordering, shared-state-design]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
An HTTP server runs every request in its own goroutine. The moment two
requests touch the same variable (a hit counter, an in-memory cache, a config
loaded on first use) you have **shared memory**, and without the right tool you get
bugs that pass every test on your laptop and then lose money in production:
counters that are a few percent low, maps that crash the process with "fatal
error: concurrent map writes", balances that are off by one transfer. Go gives you
a superb tool to find these (`go test -race`) and a small kit to fix them
(`sync.Mutex`, `sync.RWMutex`, `sync.Once`, `sync/atomic`). Every backend
interview with Go in it asks about at least one of them.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's shop keeps today's sales count on a
**whiteboard**. A clerk who makes a sale does three things: **look** at the number
(load), **add 1 in their head** (add), **write the new number** over the old one
(store). Two clerks, Anu and Kumar, sell at the same moment: both look and see
41, both think 42, both write 42. Two sales, but the board went up by one. To stop
that, Ravi puts the board in a small room with **one key** (a mutex): you take the
key, do all three steps, give the key back. For the price list that everyone
reads and only Ravi changes, he uses a **reading room**: any number of readers may
be inside together, but Ravi waits until it is empty before he changes a price, and
nobody enters while he writes (RWMutex). The "unlock the shop and switch on the
lights" job must happen **once** per day, whoever arrives first does it and the
others wait at the door (Once). For the visitor count he hangs a **click counter**
at the entrance: one press is one step that nobody can split (atomic). A **security
camera** (the race detector) records anyone who touched the board without the key.

- data race = two goroutines touch the same variable at the same time, at least one writes, with no key between them
- `counter++` = look, add in your head, write back (3 steps, not 1)
- `sync.Mutex` = the one key to the whiteboard room (`Lock` takes it, `Unlock` gives it back)
- `defer mu.Unlock()` = a rule that you always hand the key back, even if you leave early
- `sync.RWMutex` = the reading room (`RLock` for readers together, `Lock` for one writer alone)
- `sync.Once` = the "open the shop" job, done exactly once; late arrivals wait until it is done
- `atomic.Int64` = the click counter at the door (`Add`, `Load`, `Swap`, `CompareAndSwap`)
- `go test -race` = the security camera: it reports every unguarded touch it sees, with both clerks' names
- deadlock (lock order) = Anu holds key 1 and waits for key 2, Kumar holds key 2 and waits for key 1

Which tool, and what it costs:

```
tool                 protects                          cost / catch
-------------------  --------------------------------  --------------------------------------------------
nothing              only data that never changes      any write while others read = data race
sync.Mutex           any group of variables together   one at a time; never copy it; not re-entrant
sync.RWMutex         read-mostly data (cache, config)  many readers OR one writer; slower than Mutex if writes are common
sync.Once            one-time initialisation           Do(f) runs f once; every caller waits until f is done
atomic.Int64 / Bool  ONE number or flag                fastest; useless for "two variables must change together"
channel              hand-off of ownership             one goroutine owns the data; others send it requests
sync.WaitGroup       "all done" before reading results Wait() makes every write before Done() visible
go test -race        finds races that actually happen  2-20x slower, 5-10x memory: use in tests and CI, not prod
```

🎬 **What the program does, step by step.** Two goroutines, G-Anu and G-Kumar,
each run `counter++` once. `counter` starts at 41. Each goroutine has its own
CPU register `r`. First without a lock, in one unlucky but real interleaving:

```
step  goroutine  machine step            G-Anu r  G-Kumar r  counter (memory)
----  ---------  ----------------------  -------  ---------  ----------------
1     G-Anu      load  r = counter        41       -          41
2     G-Kumar    load  r = counter        41       41         41
3     G-Anu      add   r = r + 1          42       41         41
4     G-Kumar    add   r = r + 1          42       42         41
5     G-Anu      store counter = r        42       42         42
6     G-Kumar    store counter = r        42       42         42   <- Kumar overwrote Anu's 42 with his 42
end   2 sales, counter went 41 -> 42: ONE UPDATE LOST
```

The same two goroutines with `mu.Lock(); counter++; mu.Unlock()`:

```
step  goroutine  action                  mutex          G-Anu r  G-Kumar r  counter
----  ---------  ----------------------  -------------  -------  ---------  -------
1     G-Anu      mu.Lock()               held by Anu    -        -          41
2     G-Kumar    mu.Lock()               held by Anu    -        -          41   Kumar BLOCKED (waiting for the key)
3     G-Anu      load  r = counter       held by Anu    41       -          41
4     G-Anu      add   r = r + 1         held by Anu    42       -          41
5     G-Anu      store counter = r       held by Anu    42       -          42
6     G-Anu      mu.Unlock()             free -> Kumar  42       -          42   Kumar wakes up, now holds it
7     G-Kumar    load  r = counter       held by Kumar  -        42         42   sees Anu's write
8     G-Kumar    add   r = r + 1         held by Kumar  -        43         42
9     G-Kumar    store counter = r       held by Kumar  -        43         43
10    G-Kumar    mu.Unlock()             free           -        43         43
end   2 sales, counter went 41 -> 43: correct
```

The lock does two jobs: it makes the three steps one unit, and it guarantees
that what Anu wrote before `Unlock` is what Kumar sees after his `Lock`.

Without the mutex, a real run of 2 goroutines x 100,000 `counter++` printed
`counter = 167017 (want 200000)`, then `171521`, then `200000`: wrong by a
different amount every time, and sometimes "right", which is why races survive
testing.

## Learn

### 1. What exactly is a data race

A **data race** happens when:
1. two goroutines access the same memory location,
2. at least one of the accesses is a write,
3. and nothing orders them (no mutex, channel operation, WaitGroup, Once or
   atomic between them).

`counter++` compiles to a load, an add and a store. Another goroutine can run
between any two of them, on another core, at the same instant.

```go
func main() {
	counter := 0
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 100_000 {
				counter++ // load, add 1, store
			}
		})
	}
	wg.Wait()
	fmt.Println("counter =", counter, "(want 200000)")
}
```

Three real runs, same binary:

```
counter = 167017 (want 200000)
counter = 171521 (want 200000)
counter = 200000 (want 200000)
```

Go's memory model says a program with a data race has no guaranteed meaning
at all: beyond lost updates, a reader can see a half-written slice or string
header and crash. In C++ a data race is "undefined behaviour"; it is the same
idea. "It is only a counter" is not a reason to allow one.

### 2. The race detector: `-race`

Add `-race` to `go run`, `go build` or `go test`. The compiler adds a check to
every memory access, and the runtime remembers which goroutine touched what and
what synchronised them. Program:

```go
var visits int // shared by every goroutine

func countVisits(n int, wg *sync.WaitGroup) {
	defer wg.Done()
	for range n {
		visits++
	}
}

func main() {
	var wg sync.WaitGroup
	wg.Add(2)
	go countVisits(1000, &wg)
	go countVisits(1000, &wg)
	wg.Wait()
	fmt.Println("visits =", visits)
}
```

Real output of `go run -race .` in the lab image:

```
==================
WARNING: DATA RACE
Read at 0x000000622418 by goroutine 8:
  main.countVisits()
      /w/main.go:13 +0x8e
  main.main.gowrap1()
      /w/main.go:20 +0x33

Previous write at 0x000000622418 by goroutine 9:
  main.countVisits()
      /w/main.go:13 +0xa6
  main.main.gowrap2()
      /w/main.go:21 +0x33

Goroutine 8 (running) created at:
  main.main()
      /w/main.go:20 +0xbe

Goroutine 9 (finished) created at:
  main.main()
      /w/main.go:21 +0x124
==================
visits = 2000
Found 1 data race(s)
exit status 66
```

How to read it, top to bottom:
1. `Read at 0x...622418 by goroutine 8`: the **current** access, a read, and the
   stack: `countVisits` at `main.go:13` (the `visits++` line).
2. `Previous write at` the **same address** by goroutine 9, also line 13. Same
   address = same variable. Read + write with nothing between them = race.
3. `Goroutine 8 ... created at main.go:20`: where each goroutine was started
   (the two `go countVisits` lines). That tells you *which* two jobs collided.
4. The answer was even correct this time (2000). The detector reports the race
   anyway, because it checks the ordering, not the result.
5. Exit status 66 and, in `go test -race`, the test is marked FAIL.

Facts to know: it only reports races that **actually happen** during that run
(so run the concurrent code paths, many goroutines, `-count=20`); it costs about
2-20x CPU and 5-10x memory, so it runs in tests and CI, not in production; it
needs cgo (`CGO_ENABLED=1` and a C compiler), which the lab image has.

### 3. sync.Mutex

```go
type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}
```

Running 2 goroutines x 100,000 `Inc()` plus an `atomic.Int64` hit counter
under `go run -race`:

```
mutex counter = 200000 | atomic hits = 200000
exit code: 0
```

Rules:
1. Lock, then `defer Unlock()` on the next line: every `return` and even a
   panic releases it.
2. Keep the locked part short. Never do slow I/O (HTTP calls, DB queries)
   while holding a lock that every request needs.
3. Put the mutex **next to the data it guards**, in the same struct, and use
   **pointer receivers**. A copied struct has a copied mutex, which is a
   different lock; `go vet` reports "passes lock by value".
4. A zero `sync.Mutex` is ready to use; no constructor needed.
5. Go mutexes are **not re-entrant**: calling `Lock` twice in the same goroutine
   blocks forever. If method A holds the lock and calls method B that locks
   too, split B into a locked public method and an unlocked private helper.

C++ comparison: `sync.Mutex` is `std::mutex`, and `defer mu.Unlock()` plays the
role of `std::lock_guard`.

### 4. Maps: Go crashes on purpose, and RWMutex

A Go map is not safe for concurrent writes. The runtime often detects it and
stops the whole program (you cannot `recover` from this):

```go
stock := map[string]int{}
for w := range 4 {
	wg.Go(func() {
		for i := range 10_000 {
			stock[fmt.Sprint("item-", w, "-", i)] = i
		}
	})
}
```

Real output (first lines):

```
fatal error: concurrent map writes

goroutine 10 [running]:
internal/runtime/maps.fatal({0x4c7de5?, 0x484d5d?})
	/usr/local/go/src/runtime/panic.go:1181 +0x18
main.main.func1()
	/w/main.go:14 +0xd2
```

For a cache that is read far more than written, use `sync.RWMutex`:

```go
type Cache struct {
	mu sync.RWMutex
	m  map[string]string
}

func (c *Cache) Get(k string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.m[k]
	return v, ok
}

func (c *Cache) Set(k, v string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[k] = v
}
```

1. `RLock` lets many readers in together.
2. `Lock` waits until every reader has left, then keeps everyone else out.
3. Once a writer is waiting, new readers wait too, so writers do not starve.
4. If writes are frequent, a plain Mutex is often faster: measure.
5. `sync.Map` exists for two special cases (keys written once and read many
   times, or goroutines working on disjoint keys). For a normal cache, map + RWMutex
   is clearer and typed.

### 5. sync.Once: initialise exactly once

```go
var (
	loadOnce sync.Once
	dsn      string
)

func config() string {
	loadOnce.Do(func() {
		fmt.Println("loading config (expensive)...")
		dsn = "postgres://localhost:5432/shop"
	})
	return dsn
}
// main: 5 goroutines call config() at the same time, then main calls it again
```

Real output under `-race` (no race reported):

```
loading config (expensive)...
dsn: postgres://localhost:5432/shop
```

Six calls, one load. Callers that arrive while the first one is still inside `Do`
**wait** until it returns, so nobody sees a half-built value. If the function
panics, `Once` still counts it as done. Go 1.21 added the short forms
`sync.OnceValue(f)` and `sync.OnceValues(f)` that return a function giving the
cached result.

### 6. sync/atomic: one number, one indivisible step

```go
var hits atomic.Int64
hits.Add(1)          // +1 in one step
n := hits.Load()     // read safely
old := hits.Swap(0)  // read AND reset in one step (metrics "per interval")
hits.CompareAndSwap(5, 6) // set to 6 only if it is still 5
```

Atomics are the fastest option and perfect for counters, gauges and on/off
flags (`atomic.Bool`). They protect **one** value. If two values must change
together (a balance and a transaction count, a map and its size), use a mutex:
two atomic operations in a row are not atomic together. The lab's `Reset` shows
the trap: `old := h.Load(); h.Store(0)` loses any hit that lands between the two
calls; `Swap(0)` cannot.

### 7. WaitGroup and channels also synchronise

Everything a goroutine wrote before `wg.Done()` is visible to the goroutine
that returns from `wg.Wait()`. That is why the fan-out in lesson 08 could read
`results` after `Wait` without a lock. In the same way, a value you send on a
channel is safely visible to the receiver. These are "happens-before" edges.

### 8. Share memory by communicating, or lock it?

The Go proverb: "Do not communicate by sharing memory; instead, share memory by
communicating." It means: prefer one goroutine owning the data and others
sending it requests over a channel. In practice both are normal:

| Situation | Better tool |
|---|---|
| a counter, a flag, a gauge | `atomic` |
| a cache, a map of sessions, a struct many requests read | `Mutex` / `RWMutex` |
| handing work or results between goroutines | channel |
| a pipeline of stages, a worker pool | channels |
| one goroutine owns a resource (a connection, a file) and serialises access | channel of requests |
| wait for N goroutines | `WaitGroup` |

Rule of thumb: a mutex guards **state**; a channel moves **data and ownership**.
If the code with channels needs three extra goroutines to protect one map, use
a mutex.

### 9. Deadlock from lock ordering

Each bank account has its own mutex. A transfer locks both accounts:

```go
func transfer(from, to *Account, amt int) {
	from.mu.Lock()
	defer from.mu.Unlock()
	time.Sleep(10 * time.Millisecond) // a slow audit write, makes the timing obvious
	to.mu.Lock()
	defer to.mu.Unlock()
	from.bal -= amt
	to.bal += amt
}
// main: wg.Go(func() { transfer(ravi, anu, 10) }); wg.Go(func() { transfer(anu, ravi, 20) })
```

Real output (trimmed: `...` marks skipped runtime frames):

```
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [sync.WaitGroup.Wait]:
...
goroutine 7 [sync.Mutex.Lock]:
...
main.transfer(0x3cdad554040, 0x3cdad554060, 0xa)
	/w/main.go:19 +0xa7
```

Step by step:
1. Goroutine 7 runs `transfer(ravi, anu)` and locks Ravi.
2. Goroutine 8 runs `transfer(anu, ravi)` and locks Anu.
3. Goroutine 7 wants Anu: held by 8, waits. Goroutine 8 wants Ravi: held by 7, waits.
4. Neither can ever continue. Both stacks show `[sync.Mutex.Lock]` at line 19
   (`to.mu.Lock()`).

The fix is a **global lock order**: always lock the account with the lower ID
first, whatever the direction of the transfer. Then both goroutines try Ravi
(ID 1) first; one waits, the other finishes both locks, and no cycle can form.
Other mutex deadlocks to recognise: locking the same mutex twice in one
goroutine, and returning early without `Unlock` (which `defer` prevents).

## Do it
The lab hands you a file where every type is racy or wrong, and checks every
fix with `go test -race` and many goroutines: a `SafeCounter` with a Mutex, an
in-memory `Cache` with an RWMutex, a `LazyConfig` loaded with `sync.Once` (100
concurrent callers, exactly 1 load, same pointer for all), an atomic
`HitCounter` whose `Reset` must never lose a hit, and a `Transfer` that
deadlocks until you fix its lock order.

## Check yourself
The quiz covers the three conditions of a data race, why `counter++` is not
atomic, reading a race report, Mutex versus RWMutex versus atomic, what Once
guarantees to late callers, why two atomic calls are not one, and lock ordering.

## Interview angle
Expect "is this code safe?" on a snippet with a shared counter or map, "how
does the race detector work and what are its limits?", "mutex or channel?",
and "how would you find a deadlock in production?". A strong answer names the
load-add-store interleaving, runs `go test -race` (and knows it only sees races
that happen), picks the smallest correct tool (atomic for one number, mutex for
state, channels for ownership), keeps critical sections short, and fixes
multi-lock code with a consistent lock order.
