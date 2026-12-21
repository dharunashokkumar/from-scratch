### Q: Write a logging middleware for net/http that logs method, path, status and duration.
**Mode:** no-ai

```go
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

func Logging(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)
			if rec.status == 0 {
				rec.status = http.StatusOK
			}
			logger.Info("request", "method", r.Method, "path", r.URL.Path,
				"status", rec.status, "duration", time.Since(start))
		})
	}
}
```

Points to say out loud: the outer function runs once at startup, the inner
closure per request; ResponseWriter cannot report the status, so wrap it;
a bare Write means 200; only the first WriteHeader counts; log after
`next` returns. Put this middleware outside recover and auth so it sees their
500s and 401s.

**Follow-ups:**
- Your wrapper hides http.Flusher. How do you fix streaming responses? (Add `Unwrap() http.ResponseWriter` so http.NewResponseController can reach the real writer, or implement Flush and forward it.)
- Why log r.URL.Path and not r.URL.String() or the full request? (Query strings and headers can hold tokens and personal data.)

### Q: Explain middleware order. Where do logging, recover and auth go, and why?
**Mode:** no-ai

Middleware wraps like an onion: `Chain(h, A, B, C)` is `A(B(C(h)))`, so the
request goes in through A, B, C and the response comes out through C, B, A.
Logging goes outside recover so a panic converted to 500 is still logged;
recover goes outside auth and the handler so any panic below it becomes a
clean 500; auth sits close to the handler so cheap rejections happen before
expensive work. Request ID goes first of all, so every log line, including
logging's own, carries it. A common bug is a Chain loop that wraps first to
last, which silently reverses the order; a test with tagging middleware that
appends "A in"/"A out" to a slice proves the order.

**Follow-ups:**
- Where would a rate limiter go relative to auth? (Often before auth for per-IP limits to protect the auth path itself, after auth for per-user limits.)
- Why might you register some middleware per route instead of globally? (Auth not needed on /healthz; body-size limits differ for uploads.)

### Q: What did Go 1.22 change in http.ServeMux, and do you still need a router library?
**Mode:** no-ai

Patterns can carry a method (`"POST /notes"`), a host, and wildcards:
`{id}` for one segment, `{path...}` for the rest, `{$}` for an exact end.
Values come from `r.PathValue("id")`. The most specific pattern wins
regardless of registration order, overlapping patterns where neither is more
specific panic at registration, a path that matches with the wrong method
gets an automatic 405 with an `Allow` header, and `GET` also serves `HEAD`.
For most JSON APIs that removes the need for gorilla/mux or chi. You might
still pick chi for route groups, per-group middleware and regex constraints,
but it is a convenience, not a necessity.

**Follow-ups:**
- Is PathValue typed? (No, always a string: parse and validate it, return 400 on junk.)
- What happens with GODEBUG=httpmuxgo121=1? (The old pre-1.22 matching rules come back, for migration.)

### Q: An AI assistant wrote this auth middleware for Anu's notes API. Review it.
**Mode:** ai-pair

```go
func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")[7:]
		if token != os.Getenv("API_TOKEN") {
			http.Error(w, "forbidden", http.StatusForbidden)
		}
		log.Printf("auth ok for token %s", token)
		next.ServeHTTP(w, r)
	})
}
```

Problems:
1. `[7:]` panics with "slice bounds out of range" when the header is shorter
   than 7 bytes (or missing). Use `strings.CutPrefix(h, "Bearer ")` and check
   the bool.
2. No `return` after `http.Error`: the request continues to the handler, so
   auth does nothing at all.
3. If `API_TOKEN` is unset, `""` equals `""` from a header "Bearer " and
   everyone gets in. Read config once at startup and refuse to start without it.
4. `!=` on secrets leaks timing; use `subtle.ConstantTimeCompare`.
5. Wrong status: missing or bad credentials are 401 with
   `WWW-Authenticate: Bearer`, not 403.
6. It logs the token: secrets in logs end up in log storage that many people
   can read.

Fix: `func RequireToken(token string) Middleware` with CutPrefix, constant-time
compare, 401 + header + `return`, no token in logs. Prove it with a table test
over `""`, `"Bearer"`, `"Basic x"`, `"Bearer wrong"`, `"Bearer right"`, a
counter showing the inner handler ran only for the good token, and a test that
the log buffer does not contain the token.

**Follow-ups:**
- How would you support several valid tokens or key rotation? (Compare against each in constant time, or hash tokens and look them up.)
- Where should the authenticated user be stored for handlers? (In the request context via r.WithContext, with an unexported key type.)

### Q: How do you make sure a panic in one handler does not take down the API?
**Mode:** no-ai

Add a recover middleware: a deferred function calls `recover()`, logs the
value (and stack with `debug.Stack()`), and writes a 500 if nothing was
written yet. Without it net/http still recovers per connection, but the
client gets an empty reply and the log format is not yours. Limits:
`recover` only covers the goroutine it runs in, so goroutines started from
handlers need their own defer-recover; `http.ErrAbortHandler` should be
re-panicked because it is the intended way to abort a response; and a panic
after the headers were sent cannot change the status any more.

**Follow-ups:**
- Should you recover in background workers too? (Yes, per goroutine, and report it; or let the process crash and restart if state may be corrupt.)
- How do you test the recover middleware? (A handler that panics, httptest.NewRecorder, assert 500 and a log line.)
