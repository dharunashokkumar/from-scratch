### Q: Walk me through what happens when Kubernetes stops a pod running your Go service. How do you make sure no request is lost?
**Mode:** no-ai

1. The pod is marked Terminating. In parallel, the kubelet sends SIGTERM to
   the container's main process, and the endpoints controller removes the pod
   from the Service's endpoints so new traffic stops arriving (this takes a
   moment to reach every node and load balancer).
2. In Go, `signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)` turns the
   signal into a cancelled context instead of an instant death.
3. Many teams first fail the readiness probe and sleep a few seconds (or use a
   `preStop` hook) so the endpoint removal has spread before the listener closes.
4. Then `srv.Shutdown(sctx)` with a fresh context, e.g. 10 s: it closes the
   listener, lets in-flight requests finish, and closes idle keep-alive
   connections.
5. After Shutdown: flush logs and metrics, close the database pool, return
   from `main` with exit code 0.
6. If all this is not done within `terminationGracePeriodSeconds` (default 30 s),
   the kubelet sends SIGKILL and everything stops mid-way. So the app's own
   shutdown timeout must be shorter than the grace period.

**Follow-ups:**
- What about long-lived connections like WebSockets? (Shutdown does not wait for hijacked connections; track them yourself and use srv.RegisterOnShutdown to tell them to close.)
- Why must the process be PID 1-aware in a container? (If a shell script is PID 1 and does not forward SIGTERM, Go never sees it; use exec in the entrypoint or a tiny init.)

### Q: Which timeouts do you set on http.Server, and what does each protect against?
**Mode:** no-ai

`http.ListenAndServe` uses a server with no timeouts, so I always build
`&http.Server{...}`:
- `ReadHeaderTimeout` (a few seconds): stops slowloris clients that send
  headers byte by byte and hold a goroutine and a socket forever.
- `ReadTimeout`: total time to read headers and body; bounds slow uploads.
- `WriteTimeout`: from the end of the request headers to the end of the
  response; must be longer than the slowest legitimate handler.
- `IdleTimeout`: how long a keep-alive connection may wait for its next
  request (falls back to ReadTimeout if zero).

On top I bound work per request with `context.WithTimeout` from
`r.Context()` for database calls, and `http.MaxBytesReader` for bodies. For
streaming endpoints that legitimately run long I use
`http.NewResponseController(w).SetWriteDeadline` per handler instead of a huge
global WriteTimeout.

**Follow-ups:**
- What does a client see when WriteTimeout fires? (Usually a reset or truncated response, not a nice 503; that is why per-request contexts are better for business timeouts.)
- Does http.Client need timeouts too? (Yes: the default client has none; set Timeout or use request contexts.)

### Q: How do you handle configuration in a Go service?
**Mode:** no-ai

Twelve-factor style: the same binary everywhere, settings from the environment
(or flags for CLI tools), secrets from env or mounted files, never from the
repo. I read everything once at startup into a typed `Config` struct with a
`LoadConfig(lookup)` function that takes `os.LookupEnv` as a parameter, applies
defaults, parses each value (`strconv.Atoi`, `time.ParseDuration`,
`strconv.ParseBool`), validates ranges, and collects every problem with
`errors.Join`, each error naming the variable. If anything is wrong the
process prints the errors and exits 1 before opening a port, which shows up
immediately in `kubectl logs` and as a CrashLoopBackOff, rather than as odd
behaviour later. The rest of the code receives `cfg` values, never reads
`os.Getenv` itself, which keeps tests independent of the real environment.

**Follow-ups:**
- Getenv vs LookupEnv? (LookupEnv tells "set to empty" apart from "not set".)
- How do you log config at startup safely? (Log the effective values with secrets redacted, so you can see what the process actually used.)

### Q: This AI-generated main is supposed to shut down gracefully. What is wrong, and how would you prove the fix?
**Mode:** ai-pair

```go
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /slow", slowHandler)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		if err := http.ListenAndServe(":8080", mux); err != nil {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	srv := &http.Server{Addr: ":8080", Handler: mux}
	srv.Shutdown(ctx)
	log.Println("bye")
}
```

Bugs:
1. Only `os.Interrupt` is caught. Kubernetes, Docker and systemd send
   SIGTERM, which still kills the process instantly. Add `syscall.SIGTERM`.
2. `Shutdown` is called on a NEW `http.Server` that never served anything; the
   real server from `ListenAndServe` keeps running until the process exits,
   which cuts its requests. Create one `srv` and call `srv.Serve`/
   `srv.ListenAndServe` and `srv.Shutdown` on the same value.
3. `srv.Shutdown(ctx)` uses the already cancelled context, so it returns at
   once with `context canceled`. Use
   `context.WithTimeout(context.Background(), 10*time.Second)`.
4. `log.Fatal(err)` on `http.ErrServerClosed` would exit with status 1 on
   every normal shutdown (and skip deferred calls). Ignore `ErrServerClosed`.
5. The Shutdown error is ignored, and there are no server timeouts at all.

Proof: a test that starts the real `Run` on `127.0.0.1:0`, begins a request
to a handler that sleeps 500 ms, cancels the context in the middle, and
asserts the request still gets 200 and `Run` returns nil only after it;
plus a test with a stuck handler expecting `errors.Is(err, context.DeadlineExceeded)`.
Run both with `-race`. For the signal part, an end-to-end check: build the
binary, start a slow request, `kill -TERM` it, and assert exit code 0 and a
complete response, which is exactly what the lab's last step does.

**Follow-ups:**
- Why is os.Exit (or log.Fatal) dangerous in this path? (Deferred calls such as stop(), DB Close and log flushing do not run.)
- How would you also drain a background worker goroutine? (Give it the same ctx, and wait for it with a WaitGroup or done channel after Shutdown, all under the same deadline.)

### Q: What is the difference between srv.Shutdown and srv.Close, and when do you use Close?
**Mode:** no-ai

`Shutdown(ctx)` is graceful: it closes all listeners so no new connections
arrive, closes idle connections, and waits (polling) until active connections
become idle, or until `ctx` is done, in which case it returns `ctx.Err()`.
`Close()` closes listeners and every connection immediately; in-flight
requests are cut and clients see EOF or a reset. After either one, `Serve`
returns `http.ErrServerClosed`.

I call Shutdown first and Close only as the fallback when Shutdown's deadline
passes, so the process stops on its own terms (with a log line saying it gave
up waiting) instead of being SIGKILLed. In tests, `httptest.Server.Close` is
the common case, since there is nothing to drain.

**Follow-ups:**
- Can you reuse a server after Shutdown? (No: once shut down, ListenAndServe and Serve return ErrServerClosed; create a new http.Server.)
- What should a handler do with r.Context() during shutdown? (Shutdown does not cancel request contexts; long handlers should watch their own deadlines, or you can derive them from a server-wide context via BaseContext.)
