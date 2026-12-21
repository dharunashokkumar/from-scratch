---
id: go-config-shutdown
title: Config from the environment, server timeouts and graceful shutdown
track: go-backend
level: 2
minutes: 50
prerequisites: [go-errors, go-select-context, go-http-server]
skills: [go-config-env, go-flag-package, go-http-server-timeouts, go-signal-handling, go-graceful-shutdown, twelve-factor-config]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Anu's notes API will not run on her laptop forever. It will run in a
container, started by Kubernetes or systemd, with its settings passed in as
environment variables, and it will be **stopped** many times a day: every
deploy, every scale-down, every node drain. If the service reads a wrong
setting silently, or dies in the middle of a request when it gets `SIGTERM`,
users see errors on every deploy. If the server has no timeouts, one slow
client can hold connections forever. "How does your service shut down?" and
"what timeouts do you set on http.Server?" are standard backend and SRE
interview questions, and the answers are short once you have built it.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Anu's notes API is a **small restaurant inside a
mall**. Before opening, the manager reads the **instruction card** pinned on
the kitchen wall (address of the counter, how many tables, how long to wait).
Missing lines mean "use the standard value". If the card has nonsense on it
("tables: abc"), the manager **does not open at all** and phones the owner,
instead of guessing. Waiters have **rules about waiting** for slow customers.
At closing time the **mall speaker** announces "closing in 30 seconds". A good
manager then **locks the front door** (no new customers), lets the people
already eating **finish their meal**, and only then switches off the lights. If
someone is still eating when the time is up, the manager leaves anyway. If the
manager ignores the speaker, the mall simply **cuts the power** at 30 seconds.

- environment variables = the instruction card on the wall (`NOTES_ADDR=127.0.0.1:8080`)
- default = the standard value used when a line is missing
- `os.LookupEnv` = reading the card AND knowing whether a line is there at all
- `LoadConfig` + validation = the manager checks the card before opening (fail fast)
- `ReadHeaderTimeout` = how long a waiter waits for a customer to finish saying the order
- `ReadTimeout` / `WriteTimeout` = max time to take the whole order / to serve the plate
- `IdleTimeout` = how long a table stays reserved for a customer who just sits there (keep-alive)
- SIGTERM = the mall speaker: "please close now" (can be heard and handled)
- SIGKILL = the power is cut: no handler runs, everything stops at once
- `signal.NotifyContext` = the manager listening to the speaker; ctx is "done" when it speaks
- `srv.Shutdown(ctx)` = lock the door, wait for seated customers, then close
- shutdown deadline (`context.WithTimeout`) = "I wait at most 10 seconds for the last table"
- `srv.Close()` = throw everybody out right now (requests are cut)

The settings and signals:

```
setting / event          plain meaning                                   if missing / ignored
-----------------------  ----------------------------------------------  -----------------------------------
NOTES_ADDR unset         use default "127.0.0.1:8080"                    fine
NOTES_ADDR="" (set)      someone set it to nothing: a mistake            refuse to start, name the variable
NOTES_MAX_NOTES=abc      not a number                                    refuse to start (exit 1)
ReadHeaderTimeout        max time to receive the request headers         slowloris clients hold sockets forever
ReadTimeout              max time to receive headers + body              slow uploads tie up the server
WriteTimeout             max time from end of headers to end of reply   stuck handler/client holds the conn
IdleTimeout              keep-alive connection waits for next request   idle conns pile up (uses ReadTimeout)
SIGINT  (Ctrl+C)         "please stop" from a terminal                   default: die at once
SIGTERM (kill, k8s)      "please stop" from kill/docker/systemd/k8s      default: die at once, mid-request
SIGKILL (kill -9)        cannot be caught or handled                     process is gone, no cleanup
srv.Shutdown(ctx)        close listener, wait for active requests        graceful
srv.Close()              close listener AND every connection now         abrupt: clients get EOF
```

🎬 **What the program does, step by step.** `notesd` starts with
`NOTES_ADDR=127.0.0.1:8080` and nothing else set. A client calls `GET /slow`
(it takes 1 s). 300 ms later Kubernetes deletes the pod: it sends `SIGTERM`.
(Real run in Learn section 8.)

```
line / event                                       state after it
-------------------------------------------------  ------------------------------------------------------
ctx, stop := signal.NotifyContext(..., SIGINT,     ctx not done; SIGINT/SIGTERM now go to ctx, not "die"
    SIGTERM)
cfg, err := LoadConfig(os.LookupEnv)
   round 1: NOTES_ADDR       set "127.0.0.1:8080"  cfg.Addr = "127.0.0.1:8080"
   round 2: NOTES_READ_TIMEOUT        not set      cfg.ReadTimeout = 5s (default)
   round 3: NOTES_READ_HEADER_TIMEOUT not set      cfg.ReadHeaderTimeout = 2s
   round 4: NOTES_WRITE_TIMEOUT       not set      cfg.WriteTimeout = 10s
   round 5: NOTES_IDLE_TIMEOUT        not set      cfg.IdleTimeout = 60s
   round 6: NOTES_SHUTDOWN_TIMEOUT    not set      cfg.ShutdownTimeout = 10s
   round 7: NOTES_MAX_NOTES           not set      cfg.MaxNotes = 1000
   round 8: NOTES_DEBUG               not set      cfg.Debug = false
   no variables left                               errs is empty -> errors.Join(errs...) = nil, err = nil
ln, _ := net.Listen("tcp", cfg.Addr)               port 8080 open, listener accepting
ready <- ln.Addr().String()                        main prints "listening on 127.0.0.1:8080"
go srv.Serve(ln)                                   goroutines: main (waiting in select), Serve
t=0ms     GET /slow arrives                        connection #1 ACTIVE, handler sleeping 1s
t=300ms   SIGTERM arrives                          ctx is done (cause: "terminated signal received")
select: case <-ctx.Done()                          Run stops waiting, starts the shutdown
sctx = WithTimeout(Background(), 10s)              new deadline: t=10300ms (NOT the dead ctx)
srv.Shutdown(sctx)                                 listener CLOSED: new clients get "connection refused"
                                                   Serve returns http.ErrServerClosed right away
   Shutdown check: conn #1 active? yes             wait, check again a bit later
   t=1000ms handler writes "done"                  client gets 200 "done"; conn #1 becomes idle
   Shutdown check: conn #1 idle -> close it        no connections left
Shutdown returns nil (before the deadline)         Run returns nil
main prints "shutdown complete", returns 0         process exits with code 0; k8s sees a clean stop
```

What if you call `srv.Shutdown(ctx)` with the ctx that the signal already
cancelled? Shutdown sees a dead context, gives up at once and returns
`context canceled`, so the `/slow` request is cut off on every single deploy.

## Learn

### 1. Reading environment variables
`os.Getenv` returns `""` both when a variable is missing and when it is set to
nothing. `os.LookupEnv` also tells you **whether it is set**. Everything comes
in as a string, so you parse it: `strconv.Atoi`, `strconv.ParseBool`,
`time.ParseDuration`.

```go
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	v1 := os.Getenv("NOTES_ADDR")
	v2, ok := os.LookupEnv("NOTES_ADDR")
	fmt.Printf("Getenv=%q  LookupEnv=%q ok=%v\n", v1, v2, ok)

	n, err := strconv.Atoi(os.Getenv("NOTES_MAX_NOTES"))
	fmt.Println("Atoi:", n, err)

	d, err := time.ParseDuration(os.Getenv("NOTES_READ_TIMEOUT"))
	fmt.Println("ParseDuration:", d, err)

	b, err := strconv.ParseBool(os.Getenv("NOTES_DEBUG"))
	fmt.Println("ParseBool:", b, err)
}
```

Real output with `NOTES_ADDR= NOTES_MAX_NOTES=abc NOTES_READ_TIMEOUT=5 NOTES_DEBUG=yes`:

```
Getenv=""  LookupEnv="" ok=true
Atoi: 0 strconv.Atoi: parsing "abc": invalid syntax
ParseDuration: 0s time: missing unit in duration "5"
ParseBool: false strconv.ParseBool: parsing "yes": invalid syntax
```

And with `NOTES_MAX_NOTES=50 NOTES_READ_TIMEOUT=2s NOTES_DEBUG=true` (NOTES_ADDR not set):

```
Getenv=""  LookupEnv="" ok=false
Atoi: 50 <nil>
ParseDuration: 2s <nil>
ParseBool: true <nil>
```

Notice: a bare `5` is not a duration (`5s`, `250ms`, `1m` are), and
`ParseBool` accepts `1 t T TRUE true True 0 f F FALSE false False`, not `yes`.

### 2. One LoadConfig, validated at startup
The **12-factor** idea: the same build runs everywhere; only the environment
changes (dev, staging, prod). So:
1. Read all config **once**, in `main`, into one `Config` struct. Never call
   `os.Getenv` deep inside handlers.
2. Pass the lookup function in: `LoadConfig(lookup func(string) (string, bool))`.
   In `main` you pass `os.LookupEnv`; tests pass a fake map. No real
   environment is touched in tests.
3. Start from defaults, override what is set, and **collect every problem**
   (`errors.Join`), each one naming the variable.
4. **Fail fast**: if there is any error, print it and exit with code 1
   before opening a port. A service that starts with a wrong setting fails
   later, at 3 am, in a confusing way.

Real output of the lab's finished `notesd` with two bad values:

```
$ NOTES_MAX_NOTES=abc NOTES_READ_TIMEOUT=5 ./notesd
config: NOTES_READ_TIMEOUT: "5" is not a positive duration like 5s or 250ms
NOTES_MAX_NOTES: "abc" is not a whole number above 0
exit code 1
```

Secrets (database passwords, API keys) also come in through the environment or
mounted files, never from the repo, and you never print them in logs.

### 3. The flag package
Command-line flags are the other common input, mostly for CLI tools:

```go
package main

import (
	"flag"
	"fmt"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	maxNotes := flag.Int("max-notes", 1000, "maximum notes per user")
	timeout := flag.Duration("shutdown-timeout", 10*time.Second, "how long to wait for requests on shutdown")
	flag.Parse()
	fmt.Println("addr:", *addr, "| max-notes:", *maxNotes, "| shutdown-timeout:", *timeout)
	fmt.Println("other args:", flag.Args())
}
```

Real output:

```
$ ./notesd -addr :9090 -shutdown-timeout 30s extra
addr: :9090 | max-notes: 1000 | shutdown-timeout: 30s
other args: [extra]
$ ./notesd -max-notes=abc
invalid value "abc" for flag -max-notes: parse error
exit code 2
```

`flag.String` returns a **pointer**, filled in by `flag.Parse()`. Bad values
print usage and exit with code 2; `-h` prints the usage text. Services in
containers usually prefer environment variables, because Kubernetes and
systemd set those easily; a common pattern is "flag if given, else env, else
default".

### 4. http.Server timeouts
`http.ListenAndServe(":8080", mux)` uses a server with **no timeouts at all**.
Build the server yourself:

```go
srv := &http.Server{
	Addr:              cfg.Addr,
	Handler:           h,
	ReadHeaderTimeout: 2 * time.Second,  // headers must arrive within 2s
	ReadTimeout:       5 * time.Second,  // headers + body within 5s
	WriteTimeout:      10 * time.Second, // the whole reply within 10s
	IdleTimeout:       60 * time.Second, // keep-alive wait for the next request
}
```

Step by step what each one stops:
1. **ReadHeaderTimeout**: a "slowloris" client sends half a request and then
   one byte every few seconds, holding a connection (and a goroutine) forever.
   Thousands of them exhaust the server. The lab has a test that plays this client.
2. **ReadTimeout**: the same for a slow request body (uploads).
3. **WriteTimeout**: counts from the end of the request headers to the end of
   the response. Keep it longer than your slowest handler, or long reports get
   cut off.
4. **IdleTimeout**: how long a kept-alive connection may sit with no request.
   If it is zero, `ReadTimeout` is used; if both are zero, idle connections
   stay open forever.

### 5. Signals: how a service is asked to stop
| Who stops it | What it sends |
|---|---|
| Ctrl+C in a terminal | SIGINT |
| `kill <pid>`, `docker stop`, `systemctl stop` | SIGTERM |
| Kubernetes deleting a pod | SIGTERM, then SIGKILL after `terminationGracePeriodSeconds` (default 30s) |
| `docker stop` after its timeout (default 10s), systemd after `TimeoutStopSec` (default 90s), `kill -9` | SIGKILL |

By default Go dies at once on SIGINT and SIGTERM, in the middle of whatever it
was doing. `signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)` changes
that: the signal now **cancels a context** instead of killing the process.
SIGKILL can never be caught, so your graceful shutdown must finish inside the
grace period: keep `ShutdownTimeout` below it (10s < 30s).

### 6. Graceful shutdown with srv.Shutdown
This program starts a server, starts a slow request, and sends itself SIGTERM
200 ms later:

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var start = time.Now()

func say(format string, args ...any) {
	fmt.Printf("[%4dms] %s\n", time.Since(start).Milliseconds(), fmt.Sprintf(format, args...))
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		say("handler: /slow started")
		time.Sleep(500 * time.Millisecond)
		io.WriteString(w, "done")
		say("handler: /slow finished")
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 2 * time.Second}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	say("listening on %s", ln.Addr())

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()

	go func() { // a client
		resp, err := http.Get("http://" + ln.Addr().String() + "/slow")
		if err != nil {
			say("client: error %v", err)
			return
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		say("client: got %d %q", resp.StatusCode, b)
	}()
	go func() { // kubernetes sends SIGTERM while the request runs
		time.Sleep(200 * time.Millisecond)
		say("sending SIGTERM to myself")
		syscall.Kill(os.Getpid(), syscall.SIGTERM)
	}()

	<-ctx.Done()
	say("ctx done: %v", context.Cause(ctx))
	sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := srv.Shutdown(sctx)
	say("Shutdown returned: %v", err)
	serr := <-errc
	say("Serve returned: %v (is ErrServerClosed: %v)", serr, errors.Is(serr, http.ErrServerClosed))
	_, derr := net.Dial("tcp", ln.Addr().String())
	say("new connection after shutdown: %v", derr)
	time.Sleep(50 * time.Millisecond)
	say("exit 0")
}
```

Real output, exit code 0:

```
[   0ms] listening on 127.0.0.1:43623
[   1ms] handler: /slow started
[ 201ms] sending SIGTERM to myself
[ 201ms] ctx done: terminated signal received
[ 501ms] handler: /slow finished
[ 501ms] client: got 200 "done"
[ 738ms] Shutdown returned: <nil>
[ 738ms] Serve returned: http: Server closed (is ErrServerClosed: true)
[ 739ms] new connection after shutdown: dial tcp 127.0.0.1:43623: connect: connection refused
[ 789ms] exit 0
```

Read it in order:
1. The signal did not kill the process: it only made `ctx` done (201 ms).
2. `Shutdown` closed the listener at once (new connections are refused) and
   waited: the in-flight request finished and the client got its 200 (501 ms).
3. `Shutdown` checks the connections on a timer that slows down to about every
   500 ms, so it returned a little after the request ended (738 ms). Fine.
4. `Serve` returns `http.ErrServerClosed` as soon as Shutdown starts. That is
   the normal "I was told to stop" value, not a failure: test for it with
   `errors.Is` and return nil.

### 7. When a request will not finish: the deadline
Same program, but the handler sleeps 3 s and the shutdown deadline is 1 s, and
after a failed Shutdown we call `srv.Close()` and exit 1. Real output:

```
[   0ms] listening on 127.0.0.1:41103
[   1ms] handler: /slow started
[ 200ms] sending SIGTERM to myself
[ 201ms] ctx done: terminated signal received
[1201ms] Shutdown returned: context deadline exceeded (DeadlineExceeded: true)
[1201ms] Close: open connections cut
[1201ms] client: error Get "http://127.0.0.1:41103/slow": EOF
[1252ms] exit 1
exit code 1
```

`Shutdown` returns the context's error (`context.DeadlineExceeded`) when time
runs out. `srv.Close()` then cuts the remaining connections; the client sees
`EOF`. Better to stop yourself at 1 s, with a log line saying why, than to be
SIGKILLed by Kubernetes with no log at all.

### 8. The whole thing: notesd
In the lab, `Run(ctx, cfg, h, ready)` does sections 4, 6 and 7, and
`cmd/notesd/main.go` wires it with `signal.NotifyContext` and
`LoadConfig(os.LookupEnv)`. Real run of the finished lab:

```
$ NOTES_ADDR=127.0.0.1:8080 ./notesd &
listening on 127.0.0.1:8080
$ curl -s localhost:8080/slow &   (takes 1s)
$ kill -TERM notesd
done
shutdown complete
notesd exit code 0
$ curl -s localhost:8080/healthz
curl exit code 7
```

`done` is the slow request finishing after SIGTERM, then the process exits 0.
The last curl fails with exit code 7 ("could not connect"): the port is closed.
One detail in `main`: `os.Exit` skips deferred calls, so the lab's `main` calls
a `run() int` function that does the work with defers, and `main` only does
`os.Exit(run())`.

## Do it
The lab builds the startup and shutdown skeleton of Anu's notes API:
`LoadConfig` with defaults, parsing and joined errors that name each bad
variable; `NewServer` with all four timeouts (a test plays a slowloris
client); `Run` that serves on `127.0.0.1:0`, shuts down gracefully when its
context is cancelled, lets an in-flight request finish and gives up with
`context.DeadlineExceeded` after `ShutdownTimeout`; and a real `notesd` binary
that the check stops with `kill -TERM` in the middle of a request.

## Check yourself
The quiz covers `Getenv` vs `LookupEnv`, duration parsing, what each server
timeout protects against, which signals can be caught, why Shutdown needs a
fresh context, what `http.ErrServerClosed` means and how the shutdown timeout
relates to Kubernetes' grace period.

## Interview angle
Expect "how does your Go service shut down in Kubernetes?" and "what happens
to in-flight requests during a deploy?". A strong answer gives the sequence
(SIGTERM -> context cancelled -> readiness fails -> Shutdown closes the
listener -> in-flight requests finish -> close DB pools -> exit 0, all inside
the grace period, SIGKILL otherwise), names the four server timeouts and the
slowloris problem, and treats config as validated input that fails fast. AI
pair rounds often show generated code with `http.ListenAndServe` and no
timeouts, `log.Fatal` on `ErrServerClosed`, or `Shutdown(ctx)` with the already
cancelled context.
