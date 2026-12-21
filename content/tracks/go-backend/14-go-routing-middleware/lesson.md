---
id: go-routing-middleware
title: "Routing with Go 1.22 patterns, and middleware as an onion"
track: go-backend
level: 2
minutes: 50
prerequisites: [go-http-server]
skills: [servemux-patterns, path-values, middleware, response-writer-wrapping, panic-recovery, bearer-auth]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A real API has dozens of routes like `GET /notes/{id}` and `POST /notes`,
and every one of them needs the same extra jobs: log the request, catch
panics, check the token, add a request ID, stop slow requests. You do not copy
that code into every handler. You write it once as **middleware**, a handler
that wraps another handler. Since Go 1.22 the standard `ServeMux` also
understands methods and `{id}` wildcards, so most Go services no longer need a
third-party router. Interviewers love middleware because it tests closures,
interfaces and order of execution in one small piece of code.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Anu's notes API is a **hotel**. Guests (requests)
arrive at the **reception desk**, which reads the **room card** ("GET, room
`/notes/7`") and points them to the right **room** (handler). But before a
guest reaches any room, they pass through **security doors** in a corridor:
first the **logbook clerk** (writes down who came in and, on the way out, how
it went), then the **first-aid post** (if anything inside explodes, they turn
it into a calm "sorry, 500"), then the **key-card guard** (no valid card, no
entry: 401). Guests walk in through every door and walk **back out through
the same doors in reverse order**. That corridor is an **onion**: layers
around the room.

- `ServeMux` = the reception desk (matches method + path to a room)
- pattern `"GET /notes/{id}"` = a room sign with a blank for the room number
- `r.PathValue("id")` = reading the number the guest wrote in the blank ("7", always a string)
- `{$}` = "exactly this address, nothing after it"
- middleware `func(http.Handler) http.Handler` = a security door you install in front of a room
- `next.ServeHTTP(w, r)` = opening the door and letting the guest walk on
- returning without calling `next` = stopping the guest at this door (401, 429, ...)
- code after `next.ServeHTTP` = what the door does when the guest walks back out
- `statusRecorder` = a clerk who reads the guest's exit stamp (status code) as they leave
- `recover()` = the first-aid post: catches a panic before it reaches the street
- `Chain(h, A, B, C)` = installing doors so A is nearest the street, C nearest the room

Which pattern wins, and what each one matches:

```
pattern                  matches                         does not match         note
-----------------------  ------------------------------  ---------------------  --------------------------------
"GET /notes/{id}"        GET /notes/7, HEAD /notes/7     /notes, /notes/7/x     {id} = exactly one segment
"GET /notes/latest"      GET /notes/latest               /notes/7               more specific: beats {id}
"POST /notes"            POST /notes                     GET /notes             wrong method -> 405 + Allow
"GET /files/{path...}"   /files/a/b/c.txt                /other                 {path...} = rest of the path
"/static/"               /static/, /static/css/x.css     /staticx               trailing slash = whole subtree
"GET /{$}"               GET /                           /about                 {$} = exact end, no subtree
"/"                      every path nothing else took    (nothing)              catch-all
two patterns, neither    -> panic at registration        (never at runtime)     "conflicts with pattern ..."
more specific
```

🎬 **What the program does, step by step.** The app is
`Chain(mux, Logging, Recover, Auth)`. Three guests arrive.

```
event / Go line                                state after it
---------------------------------------------  -------------------------------------------------------
app := Chain(mux, Logging, Recover, Auth)      app = Logging(Recover(Auth(mux)))    (Logging outermost)

Guest 1: GET /notes/7, Bearer anu-secret
Logging: rec := &statusRecorder{w}             rec.Status=0, start time saved
Logging: next.ServeHTTP(rec, r)                -> enters Recover
Recover: defer func(){ recover() }()           first-aid armed
Recover: next.ServeHTTP                        -> enters Auth
Auth: token == "anu-secret" ? yes              -> calls next: mux
mux: match "GET /notes/{id}"                   r.PathValue("id") = "7"
handler: fmt.Fprintf(rec, "note 7\n")          rec.Status=200 (implicit), client got 200 "note 7\n"
Auth returns                                   (walks back out)
Recover: deferred recover() == nil             nothing to do
Logging: logs "GET /notes/7 200"               log: GET /notes/7 200

Guest 2: GET /notes/7, no token
Logging -> Recover -> Auth                     same way in
Auth: token == "anu-secret" ? no               w.Header WWW-Authenticate: Bearer; http.Error 401; return
                                               mux and handler NEVER run
Recover: recover() == nil                      nothing to do
Logging: rec.Status = 401                      log: GET /notes/7 401

Guest 3: GET /boom, Bearer anu-secret
Logging -> Recover -> Auth -> mux -> handler   handler does notes["x"] = "y" on a nil map
runtime: panic("assignment to entry in nil     the panic climbs up the stack: handler, mux, Auth ...
  map")
Recover: deferred recover() catches it         v = runtime error; http.Error(rec, "internal server
                                               error", 500)   -> rec.Status=500
Logging: rec.Status = 500                      log: GET /boom 500
server                                         still running; the next guest is served normally
```

What if you write `Chain(mux, Recover, Logging, Auth)` instead? The panic
flies straight through Logging (Logging's "after" code never runs), Recover
catches it outside, and your log has **no line at all** for the request that
crashed: the one you most needed.

## Learn

### 1. Method and wildcard patterns (Go 1.22+)

Before Go 1.22 a pattern was only a path. Now it can be
`[METHOD ][HOST]/PATH`, and the path can contain wildcards:

```go
mux.HandleFunc("GET /{$}", home)                 // only "/"
mux.HandleFunc("GET /notes", listNotes)
mux.HandleFunc("POST /notes", createNote)
mux.HandleFunc("GET /notes/{id}", getNote)
mux.HandleFunc("GET /notes/latest", latestNote)
mux.HandleFunc("GET /files/{path...}", serveFile) // rest of the path
mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))
```

Inside a handler, `r.PathValue("id")` returns the matched segment as a
**string**. It is your job to turn it into a number and reject junk:

```go
id, err := strconv.Atoi(r.PathValue("id"))
if err != nil {
	http.Error(w, "invalid id", http.StatusBadRequest)
	return
}
```

Real run of these routes with curl (status in brackets):

```
$ curl localhost:8080/
notes api home
[200]
$ curl localhost:8080/about
404 page not found
[404]
$ curl localhost:8080/notes/1
note 1: buy milk
[200]
$ curl localhost:8080/notes/9
note 9 not found
[404]
$ curl localhost:8080/notes/latest
latest note (the more specific pattern wins)
[200]
$ curl localhost:8080/notes/1/extra
404 page not found
[404]
$ curl localhost:8080/files/a/b/c.txt
path = "a/b/c.txt"
[200]
$ curl localhost:8080/static/css/site.css
static file "css/site.css"
[200]
```

Step by step through the surprising ones:
1. `/about` is 404 because the root was registered as `GET /{$}`. A plain
   `"/"` would have matched it (and everything else).
2. `/notes/latest` matched both `/notes/{id}` and `/notes/latest`. The
   literal one is **more specific** (it matches fewer paths), so it wins. The
   order you register them in does not matter.
3. `/notes/1/extra` is 404: `{id}` matches exactly one segment.
4. `http.StripPrefix` removed `/static/` so the inner handler saw `css/site.css`.

### 2. Free 405s, and HEAD for free

When a path matches but the method does not, the mux answers 405 itself and
lists the allowed methods (real run):

```
$ curl -i -X DELETE localhost:8080/notes/1
HTTP/1.1 405 Method Not Allowed
Allow: GET, HEAD
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Mon, 21 Dec 2026 15:32:36 GMT
Content-Length: 19

Method Not Allowed
$ curl -i -X DELETE localhost:8080/notes
HTTP/1.1 405 Method Not Allowed
Allow: GET, HEAD, POST
...
```

A `GET` pattern also matches `HEAD` (same headers, no body). So the
`OnlyMethod` helper you wrote in lesson 13 is no longer needed.

### 3. Conflicts are caught at startup

If two patterns overlap and neither is more specific, Go refuses to guess.
`HandleFunc` panics when the program starts (real output):

```
panic: pattern "GET /{kind}/7" (registered at /w/main.go:9) conflicts with pattern "GET /notes/{id}" (registered at /w/main.go:8):
	GET /{kind}/7 and GET /notes/{id} both match some paths, like "/notes/7".
	But neither is more specific than the other.
	GET /{kind}/7 matches "/kind/7", but GET /notes/{id} doesn't.
	GET /notes/{id} matches "/notes/id", but GET /{kind}/7 doesn't.
```

This is a good thing: a routing mistake crashes the deploy in CI, not a
customer request at 3 a.m. Fix it by renaming one of the routes.

### 4. Middleware is a function that wraps a handler

The shape to memorise:

```go
type Middleware func(http.Handler) http.Handler

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// BEFORE: runs on the way in
		next.ServeHTTP(w, r) // hand over to the next layer
		// AFTER: runs on the way out
	})
}
```

1. `Logging` is called **once**, at startup, with the next handler.
2. It returns a **new** handler (a closure that remembers `next`).
3. That closure runs **for every request**.
4. Not calling `next.ServeHTTP` stops the request at this layer. This is how
   auth, rate limits and request-size checks reject requests.

Middleware that needs settings (a logger, a token) is a function that
**returns** a Middleware: `func RequireToken(token string) Middleware`.

### 5. Order: the onion

`Chain(h, A, B, C)` should mean `A(B(C(h)))`: A is the outermost layer. To
build that you wrap from the **last** middleware to the first:

```go
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
```

A real run of `Chain(mux, Logging, Recover, Auth)` with print statements in
each layer, using `httptest`:

```
GET /notes/7 token="anu-secret"
  logging: in
  auth: in
  handler: runs, writes the note
  auth: out
  logging: out -> GET /notes/7 200 (0s)
  client gets: 200 "note 7\n"

GET /notes/7 token=""
  logging: in
  auth: in
  auth: no valid token -> 401, handler never runs
  logging: out -> GET /notes/7 401 (0s)
  client gets: 401 "unauthorized\n"

GET /boom token="anu-secret"
  logging: in
  auth: in
  recover: caught panic "assignment to entry in nil map" -> 500
  logging: out -> GET /boom 500 (0s)
  client gets: 500 "internal server error\n"
```

(Recover printed nothing on the way in; its work is all in a `defer`.)
A good default order, outside to inside: **request ID, logging, recover,
CORS, auth, timeout, rate limit, handler**. Logging is outside recover and
auth so it records their 500s and 401s.

### 6. Capturing the status: wrap the ResponseWriter

`http.ResponseWriter` has no "what status did I send?" method. So logging
middleware passes the handler a wrapper that remembers it:

```go
type statusRecorder struct {
	http.ResponseWriter // embedded: Header() and everything else pass through
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}
```

Embedding means the struct "inherits" `Header()` and `Write()`; you only
override what you need. Two details the lab checks: a handler that only calls
`Write` never calls `WriteHeader`, so `Write` must also mark 200; and only the
**first** status counts. One catch: the wrapper hides optional interfaces like
`http.Flusher`. Since Go 1.20 add an `Unwrap() http.ResponseWriter` method so
`http.NewResponseController` can still reach the real writer.

### 7. Recover, auth, request ID, CORS, timeouts

1. **Recover**: `defer func() { if v := recover(); v != nil { ... 500 ... } }()`.
   `net/http` already recovers per connection, but it just logs and drops the
   connection: the client sees an empty reply. Real run without a Recover
   middleware: `curl -i localhost:8080/boom` printed nothing and exited with
   code 52 ("empty reply from server"), and the server log said
   `http: panic serving 127.0.0.1:51348: assignment to entry in nil map`
   followed by a goroutine stack. Your middleware returns a clean 500 and logs
   it your way. `recover` only catches panics in the **same
   goroutine**: a panic inside a `go func()` started by a handler still kills
   the whole process.
2. **Bearer auth**: read `Authorization: Bearer <token>` with
   `strings.CutPrefix`, compare with `crypto/subtle.ConstantTimeCompare` (a
   normal `==` returns faster on the first wrong byte, which leaks timing), and
   answer 401 with `WWW-Authenticate: Bearer`. 401 means "who are you?"; 403
   means "I know you, and the answer is no".
3. **Request ID**: take `X-Request-ID` from the request or generate one, set it
   on the response, and store it in the request context with
   `r.WithContext(context.WithValue(...))` so handlers and logs can use it
   (lesson 18 builds this).
4. **CORS**: a browser on another origin needs `Access-Control-Allow-Origin`
   and must get an answer to its `OPTIONS` preflight. That is a middleware too;
   only add it if browsers call your API directly.
5. **Timeouts**: `http.TimeoutHandler(h, d, msg)` answers 503 if `h` is not
   done in time and cancels the request context. Real run with a handler that
   needs 2 seconds and a 100 ms limit:

```
handler: context cancelled: context deadline exceeded
status=503 body="request took too long\n" after 110ms
```

The handler noticed because it watched `r.Context().Done()`. A handler that
ignores the context keeps running in the background even though the client
already got its 503.

## Do it
Open the lab. You build `NewRouter` with `GET /{$}`, `GET /notes/{id}`,
`GET /notes/latest` and `POST /notes`, then a `statusRecorder` and `Logging`
middleware, a `Recover` middleware that turns panics into 500s, a
`RequireToken` bearer-auth middleware, and a `Chain` helper. An order test
proves `Chain(h, A, B, C)` gives `A in, B in, C in, handler, C out, B out, A
out`, and the full stack is hit by 20 concurrent requests under `-race`.

## Check yourself
The quiz covers which pattern wins, what `{$}` and `{path...}` do, the
automatic 405 and `Allow` header, the onion order of `Chain`, why logging sits
outside recover, and what `recover` cannot catch.

## Interview angle
"Write a logging middleware that logs the status code" is a classic live
exercise: it checks closures, the `func(http.Handler) http.Handler` shape and
the ResponseWriter wrapper. Strong answers explain the onion order with a
concrete trace, put logging outside recover, mention that `recover` does not
cross goroutines, use constant-time token comparison, and know that Go 1.22
`ServeMux` handles methods, wildcards and 405s without a framework.
