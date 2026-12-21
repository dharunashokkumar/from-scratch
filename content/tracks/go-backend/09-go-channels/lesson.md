---
id: go-channels
title: Channels, pipelines and worker pools
track: go-backend
level: 1
minutes: 50
prerequisites: [go-goroutines]
skills: [channels, buffered-channels, channel-close, range-over-channel, directional-channels, deadlock, pipeline-pattern, worker-pool, fan-in]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Goroutines are useless if they cannot hand work and results to each other.
A **channel** is Go's built-in pipe for that: one goroutine sends a value, another
receives it, and the two wait for each other at exactly the right moment, with
no lock in sight. Job queues, worker pools, streaming pipelines, "stop now"
signals and the timeouts of the next lesson are all built from channels.
Interviewers love them because three rules (who blocks, who closes, what a nil
channel does) explain most real concurrency bugs: deadlocks, panics on a closed
channel, and goroutines stuck forever.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** In Ravi's shop, orders travel from the front counter
to the packers through a **shelf between two rooms**. An **unbuffered** channel is
a shelf with **zero slots**: Ravi must put the order straight into a packer's
hands, so whoever arrives first waits for the other (a handshake). A **buffered**
channel is a shelf with, say, **5 slots**: Ravi can drop up to 5 orders and walk
away; he waits only when the shelf is full, and a packer waits only when it is
empty. At closing time Ravi hangs a **"NO MORE ORDERS" sign** on the shelf
(close). Packers still take every order left on the shelf; after that, the sign
tells them to go home. If **everybody** in the shop is waiting for something that
nobody can ever do, the night guard shouts "all goroutines are asleep -
deadlock!" and shuts the shop.

- channel = the shelf between two rooms (a typed queue: `chan string` carries strings)
- `ch <- v` (send) = put an order on the shelf (waits if there is no free slot)
- `v := <-ch` (receive) = take the oldest order off the shelf (waits if empty)
- buffer / capacity = number of slots on the shelf (`make(chan T, 5)`: 5 slots)
- unbuffered = a shelf with 0 slots: hand to hand, both must be there
- `close(ch)` = hang the "NO MORE ORDERS" sign (only the sender side does this)
- `v, ok := <-ch` = take an order AND look at the sign (`ok == false`: closed and empty)
- `for v := range ch` = keep taking orders until the shelf is empty AND the sign is up
- nil channel = a shelf that does not exist (wait there forever)
- `chan<- T` / `<-chan T` = a door you may only push through / only take from

The rules, all in one table:

```
operation          nil channel      open, unbuffered         open, buffered (cap n)       closed
-----------------  ---------------  -----------------------  ---------------------------  ------------------------------
ch <- v  (send)    blocks forever   waits for a receiver     waits only if n items held   PANIC: send on closed channel
v := <-ch (recv)   blocks forever   waits for a sender       waits only if buffer empty   leftovers first, then zero value
v, ok := <-ch      blocks forever   ok = true                ok = true                    ok = false once empty
close(ch)          PANIC            fine (sender does it)    fine (buffer is kept)        PANIC: close of closed channel
for v := range ch  blocks forever   one value per round      one value per round          ends after the last leftover
len(ch), cap(ch)   0, 0             0, 0                     items now, n                 items left, n
```

🎬 **What the program does, step by step.** A worker pool: 3 packers (workers),
5 orders (jobs A to E). Packing takes 10ms. This is one real schedule; the
exact interleaving changes from run to run, the end result does not.

```go
func worker(id int, jobs <-chan string, results chan<- string, wg *sync.WaitGroup) {
    defer wg.Done()
    for order := range jobs {
        time.Sleep(10 * time.Millisecond)
        results <- fmt.Sprintf("worker %d packed %s", id, order)
    }
}
// main:
jobs := make(chan string, 5); results := make(chan string, 5); var wg sync.WaitGroup
for id := 1; id <= 3; id++ { wg.Add(1); go worker(id, jobs, results, &wg) }
for _, o := range []string{"A", "B", "C", "D", "E"} { jobs <- o }
close(jobs)
go func() { wg.Wait(); close(results) }()
for r := range results { fmt.Println(r) }
fmt.Println("all orders packed")
```

```
time  event                                  jobs (cap 5)         results (cap 5)  wg  goroutines
----  -------------------------------------  -------------------  ---------------  --  ---------------------------------------
0ms   make both channels                     []                   []               0   main running
0ms   start W1, W2, W3 (Add 1 each)          []                   []               3   W1 W2 W3 runnable (not running yet)
0ms   jobs <- "A"                            [A]                  []               3   slot free: main does not wait
0ms   jobs <- "B" ... jobs <- "E"            [A B C D E] FULL     []               3   a 6th send would block main
0ms   close(jobs)                            [A B C D E] CLOSED   []               3   leftovers stay on the shelf
0ms   go closer: wg.Wait()                   [A B C D E] CLOSED   []               3   closer blocked on wg
0ms   main: range results                    [A B C D E] CLOSED   []               3   main blocked: results empty
0ms   W1 range jobs -> "A"                   [B C D E] CLOSED     []               3   W1 sleeping (packing A)
0ms   W2 range jobs -> "B"                   [C D E] CLOSED       []               3   W2 sleeping (packing B)
0ms   W3 range jobs -> "C"                   [D E] CLOSED         []               3   W3 sleeping (packing C)
10ms  W1 results <- "worker 1 packed A"      [D E] CLOSED         [w1-A]           3   main wakes, takes it, prints line 1
10ms  W3 results <- "worker 3 packed C"      [D E] CLOSED         [w3-C]           3   main prints line 2
10ms  W3 range jobs -> "D"                   [E] CLOSED           []               3   W3 packing D
10ms  W1 range jobs -> "E"                   [] CLOSED            []               3   W1 packing E
10ms  W2 results <- "worker 2 packed B"      [] CLOSED            [w2-B]           3   main prints line 3
10ms  W2 range jobs: empty AND closed        [] CLOSED            []               2   W2 loop ends, Done, W2 exits
20ms  W3 results <- "worker 3 packed D"      [] CLOSED            [w3-D]           2   main prints line 4
20ms  W3 range jobs: empty AND closed        [] CLOSED            []               1   W3 exits
20ms  W1 results <- "worker 1 packed E"      [] CLOSED            [w1-E]           1   main prints line 5
20ms  W1 range jobs: empty AND closed        [] CLOSED            []               0   W1 exits
20ms  closer: wg hit 0 -> close(results)     [] CLOSED            [] CLOSED        0   closer exits
20ms  main range results: empty AND closed   [] CLOSED            [] CLOSED        0   loop ends
20ms  print "all orders packed", return      -                    -                -   only main was left
```

Two closes make this work: `close(jobs)` ends the workers' loops, and
`close(results)` (after `wg.Wait()`) ends main's loop.

Without `close(jobs)`, the three workers wait forever on an empty shelf,
`wg.Wait()` never returns, `results` is never closed, main waits forever too,
and Go stops the program with "fatal error: all goroutines are asleep - deadlock!".

## Learn

### 1. Make, send, receive, close

A channel has a type (`chan string` carries strings) and is made with `make`.
The optional second number is the buffer size.

```go
func main() {
	ch := make(chan string, 2) // buffered: room for 2
	ch <- "order-1"
	ch <- "order-2"
	fmt.Println("len:", len(ch), "cap:", cap(ch))
	close(ch)

	v, ok := <-ch
	fmt.Printf("got %q ok=%v\n", v, ok)
	v, ok = <-ch
	fmt.Printf("got %q ok=%v\n", v, ok)
	v, ok = <-ch // closed AND empty
	fmt.Printf("got %q ok=%v\n", v, ok)
}
```

Real output:

```
len: 2 cap: 2
got "order-1" ok=true
got "order-2" ok=true
got "" ok=false
```

Step by step:
1. Two sends fit in the buffer, so main never waits.
2. `close` does not throw the buffer away. Receivers still get `order-1` and `order-2`.
3. The third receive finds the channel closed and empty: it returns at once with
   the zero value `""` and `ok == false`. That `ok` is how you tell "a real empty
   string was sent" from "no more values".

A channel is like a C++ thread-safe queue (a `std::queue` plus a
`std::mutex` and a `std::condition_variable`), built into the language, with
"closed" as an extra state.

### 2. Blocking, and the deadlock message

On an **unbuffered** channel a send waits until a receiver takes the value. If
the only goroutine sends and nobody can ever receive:

```go
func main() {
	ch := make(chan int) // unbuffered: a send waits for a receiver
	ch <- 42             // nobody is receiving: main blocks here forever
	fmt.Println(<-ch)
}
```

Real output:

```
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [chan send]:
main.main()
	/w/main.go:7 +0x36
exit status 2
```

Read it like this:
1. "all goroutines are asleep": every goroutine is blocked, none can ever wake.
2. `goroutine 1 [chan send]`: goroutine 1 (main) is stuck *sending*.
3. `main.go:7`: the exact line.

Go only detects this when **every** goroutine is stuck. If one other goroutine
is still alive (an HTTP server, a timer), a stuck goroutine just hangs quietly.
That is why leaks are harder to find than deadlocks.

### 3. Range, and who closes

`for v := range ch` receives until the channel is closed and drained. Forget
the close and the loop never ends:

```go
func main() {
	ch := make(chan int)
	go func() {
		for i := 1; i <= 3; i++ {
			ch <- i
		}
		// forgot close(ch)
	}()
	for v := range ch {
		fmt.Println("got", v)
	}
	fmt.Println("never printed")
}
```

Real output:

```
got 1
got 2
got 3
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [chan receive]:
main.main()
	/w/main.go:13 +0xe5
exit status 2
```

The rule: **the sender closes**, because only the sender knows when there is
nothing more to send. Write `defer close(out)` as the first line of the sending
goroutine. Receivers never close: a send on a closed channel panics.

```go
ch := make(chan int, 1)
close(ch)
ch <- 1 // send on a closed channel
```

Real output: `panic: send on closed channel`. With several senders, none of
them may close on its own; a separate goroutine waits for all of them (a
WaitGroup) and closes once, as in the merge below. Closing is not required for
garbage collection; close only to tell receivers "no more values".

### 4. Directional channel types

A function that should only send takes `chan<- T`; one that should only receive
takes `<-chan T`. A normal `chan T` converts to either automatically. The
compiler then catches mistakes:

```go
func produce(out chan<- int) {
	out <- 1
	x := <-out // receive from a send-only channel
	_ = x
}
```

Real output of `go build`:

```
./main.go:5:9: invalid operation: cannot receive from send-only channel chan<- int out (variable of type chan<- int)
```

Return `<-chan T` from a generator so callers cannot send into it or close it.

### 5. Nil channels block forever

`var ch chan int` is nil (no `make`). Sending to it or receiving from it blocks
forever and closing it panics. That sounds useless, but in the next lesson you
will set a channel variable to nil inside a `select` loop to switch that case
off once its input is closed. A nil channel returned by mistake from a
function shows up as a goroutine stuck in `[chan receive (nil chan)]`.

### 6. Pattern: generator and pipeline

A **generator** is a function that returns a channel and fills it from its own
goroutine. A **pipeline** chains stages: each stage receives from the one
before and sends to the one after.

```go
func gen(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

func main() {
	for v := range square(gen(2, 3, 4)) {
		fmt.Println(v)
	}
}
```

Real output:

```
4
9
16
```

The close travels down the pipe: `gen` closes, so `square`'s range ends, so
`square` closes, so main's range ends. Each stage holds only one value at a
time, so a pipeline can stream a million numbers in tiny memory.

### 7. Pattern: worker pool

The trace above is the real run. Its output:

```
worker 1 packed A
worker 3 packed C
worker 2 packed B
worker 3 packed D
worker 1 packed E
all orders packed
```

The shape to memorise:
1. A jobs channel and a results channel.
2. N workers, each `for job := range jobs { results <- do(job) }`, with `defer wg.Done()`.
3. The producer sends every job, then `close(jobs)`.
4. One extra goroutine: `wg.Wait(); close(results)`.
5. The consumer ranges over results.

N workers is how you bound concurrency (like the semaphore from the last
lesson). If you need results in input order, send the **index** as the job and
write into `out[i]`, as in the lab.

### 8. Pattern: fan-in (merge)

Fan-in joins many channels into one: one forwarding goroutine per input, and
one closer that waits for all of them.

```go
func merge(ins ...<-chan string) <-chan string {
	out := make(chan string)
	var wg sync.WaitGroup
	for _, in := range ins {
		wg.Go(func() {
			for v := range in {
				out <- v
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
```

With three sources (web 2 orders, app 2, phone 1), real output:

```
app-order-1
app-order-2
web-order-1
web-order-2
phone-order-1
all sources closed
```

Values from one source keep their order; sources mix in any order. Do not call
`wg.Wait()` inside `merge` before returning: nobody would be reading `out` yet,
the forwarders would block on their first send, and `Wait` would never return.

### 9. Channel or something else?

| Need | Use |
|---|---|
| hand data from one goroutine to another | channel |
| "stop now" signal to many goroutines | close a channel, or a context (next lesson) |
| wait for N goroutines to finish | `sync.WaitGroup` |
| many goroutines update one counter or map | mutex or atomic (lesson 11) |
| bound how many run at once | buffered channel semaphore or a worker pool |

## Do it
The lab builds a 3-stage pipeline (`Gen -> Square -> Sum`), a `Pool` with
exactly N workers that keeps results in input order and leaves no goroutine
behind, a fan-in `Merge` that closes its output only after every input is done,
and fixes a real deadlock in `CollectEvens` (a range loop waiting for a close
that never comes). All checks run with `-race` and a timeout guard.

## Check yourself
The quiz covers the blocking table (unbuffered, buffered, nil, closed), the
`v, ok` form, who closes and why, the deadlock message, directional types, and
the steps of the worker pool and fan-in patterns.

## Interview angle
Classic questions: "buffered vs unbuffered", "what happens when you send on a
closed channel / receive from one / close a nil one", "who should close a
channel", and "write a worker pool". A strong answer states the rules exactly
(the table above), always says which goroutine closes each channel and when,
counts goroutines so none can block forever, and knows that Go only reports a
deadlock when every goroutine is stuck, so partial hangs need a goroutine dump
(`SIGQUIT` or `/debug/pprof/goroutine`) to find.
