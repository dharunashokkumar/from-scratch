---
id: go-http-server
title: "Your first HTTP server: net/http, handlers and httptest"
track: go-backend
level: 2
minutes: 45
prerequisites: [go-interfaces, go-goroutines, go-testing]
skills: [net-http, http-handler, servemux, response-writer, query-params, httptest]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Almost every backend job is "a program that answers HTTP requests". In Go you
do not need a framework for that: the standard library package `net/http`
already gives you a production-grade server. Docker's API, Kubernetes'
API server and Prometheus all answer HTTP with this same package. In this
lesson you start **Anu's notes API**, the service you will grow through
lessons 13 to 19, and you learn the three ideas everything else is built on:
the **Handler**, the **ServeMux** (router) and the **ResponseWriter** rules.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Your server is a **restaurant**. Guests (clients
like `curl` or a browser) walk in through the **front door** and hand over an
**order slip**. A **host** at the door reads the slip and sends it to the
right **cook**. Every guest gets their **own waiter**, so ten guests are served
at the same time. The cook puts the answer on a **tray**: first the **labels**
(what is on the tray), then the **stamp** ("OK" or "sorry, we don't have
that"), then the **food**. Once the tray has left the kitchen, nobody can
change the labels or the stamp any more.

- `http.ListenAndServe(":8080", mux)` = opening the front door on door number 8080 (listen + accept forever)
- request (`*http.Request`) = the order slip (method, path, query, headers, body)
- `http.ServeMux` = the host at the door (reads the path, picks the cook)
- handler (`http.Handler`) = a cook (any value with a `ServeHTTP(w, r)` method)
- `http.HandlerFunc` = a plain function wearing a cook's apron (a func that counts as a Handler)
- goroutine per request = one waiter per guest (guests never wait for each other)
- `http.ResponseWriter` = the tray (headers, then status, then body)
- `w.Header().Set` = writing a label on the tray (only works before it leaves)
- `w.WriteHeader(code)` = stamping the tray (once only)
- `w.Write(body)` = putting food on the tray (sends the stamp too if you forgot it: 200)
- `httptest.NewRecorder` = a practice tray in cooking school (nothing leaves the building)

What a cook can put on the tray, and what happens:

```
what you call                     effect                                     classic mistake
--------------------------------  -----------------------------------------  ----------------------------------
w.Header().Set("K", "v")          adds a label, nothing is sent yet          calling it AFTER Write: ignored
w.WriteHeader(201)                sends status line + all labels NOW         calling it twice: 2nd is ignored,
                                                                             log "superfluous WriteHeader"
w.Write([]byte("hi"))             sends 200 + labels (if not sent), then     expecting to change status after it
                                  the body bytes
http.Error(w, "msg", 404)         sets text/plain + nosniff, 404, "msg\n"    forgetting `return` after it
nothing at all                    client still gets 200 with empty body      thinking "no write" means "no reply"
```

🎬 **What the program does, step by step.** Anu's server has two routes:
`/healthz` (Health) and `/hello` (Hello, GET only). Ravi and Priya send
requests at the same moment.

```
event / Go line                             state after it
------------------------------------------  ----------------------------------------------------------
mux := http.NewServeMux()                   mux routes: {}
mux.HandleFunc("/healthz", health)          mux routes: {"/healthz": health}
mux.HandleFunc("/hello", hello)             mux routes: {"/healthz": health, "/hello": hello}
http.ListenAndServe(":8080", mux)           socket LISTENING on :8080, main goroutine loops on Accept()
Ravi connects (TCP)                         Accept() returns conn #1 -> new goroutine G1 for it
Priya connects (TCP)                        Accept() returns conn #2 -> new goroutine G2 for it
G1 reads bytes:                             r.Method="GET" r.URL.Path="/hello"
  "GET /hello?name=Ravi HTTP/1.1\r\n"       r.URL.RawQuery="name=Ravi"
  "Host: localhost:8080\r\n\r\n"            r.Host="localhost:8080" (taken out of r.Header)
G2 reads bytes:                             r.Method="POST" r.URL.Path="/hello"
  "POST /hello HTTP/1.1\r\n..."
G1: mux.ServeHTTP -> match "/hello"         hello(w1, r1) runs
G2: mux.ServeHTTP -> match "/hello"         hello(w2, r2) runs (at the same time as G1)
G1: r.Method != GET ? no                    goes on
G1: name := r.URL.Query().Get("name")       name = "Ravi"
G1: fmt.Fprintf(w1, "hello, %s\n", name)    first Write -> status 200 + headers go out, then body
                                            w1 sent: "HTTP/1.1 200 OK" / Content-Type: text/plain;
                                            charset=utf-8 (sniffed) / Content-Length: 12 / "hello, Ravi\n"
G2: r.Method != GET ? yes ("POST")          goes into the if
G2: w2.Header().Set("Allow", "GET")         w2 labels: {Allow: GET}   (nothing sent yet)
G2: http.Error(w2, "method not allowed",    w2 sent: "HTTP/1.1 405 Method Not Allowed" / Allow: GET /
               405)                         Content-Type: text/plain; charset=utf-8 / nosniff /
                                            "method not allowed\n"
G2: return                                  handler ends; hello is NOT run further
G1, G2 handlers return                      net/http flushes; connections stay open for the next
                                            request (keep-alive) or close
Kumar: GET /nope                            mux finds no pattern -> built-in NotFound:
                                            "404 page not found\n"
main goroutine                              still blocked in Accept(), waiting for the next guest
```

Without the `return` after `http.Error`, G2 would fall through, read the name,
and append "hello, stranger" to the 405 body: two answers on one tray.

## Learn

### 1. What an HTTP server really does

An HTTP server is a loop with five jobs:

1. **Listen**: ask the OS for a TCP socket on a port (8080).
2. **Accept**: wait until a client connects; get one connection.
3. **Read** the request: text lines like `GET /hello?name=Anu HTTP/1.1`,
   then headers, then an empty line, then (maybe) a body.
4. **Run a handler**: your code decides the answer.
5. **Write** the response: a status line (`HTTP/1.1 200 OK`), headers, an
   empty line, the body.

`net/http` does 1, 2, 3 and the framing of 5. You only write step 4. Here is
what `curl -v` shows on the wire for one request to Anu's server (real run):

```
> GET /hello?name=Ravi%20Kumar HTTP/1.1
> Host: localhost:8080
> User-Agent: curl/8.14.1
> Accept: */*
>
< HTTP/1.1 200 OK
< Date: Mon, 21 Dec 2026 15:27:39 GMT
< Content-Length: 18
< Content-Type: text/plain; charset=utf-8
<
hello, Ravi Kumar
```

Lines with `>` went from curl to the server; lines with `<` came back.

### 2. The smallest real server

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "ok")
}

func hello(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "stranger"
	}
	fmt.Fprintf(w, "hello, %s\n", name)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", health)
	mux.HandleFunc("/hello", hello)
	log.Println("notes API listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

Walk through it:
1. `http.NewServeMux()` makes an empty router.
2. `HandleFunc(pattern, func)` says "requests for this path go to this function".
3. `http.ListenAndServe(":8080", mux)` listens on port 8080 and **never
   returns** unless it fails (port busy, for example). That is why it sits
   inside `log.Fatal`: if it returns, there is an error worth crashing on.
4. Each handler gets two things: `w` (where you write the answer) and `r`
   (the parsed request).

Real output with `curl -i` (`-i` prints the status line and headers too):

```
$ curl -i localhost:8080/healthz
HTTP/1.1 200 OK
Content-Type: text/plain; charset=utf-8
Date: Mon, 21 Dec 2026 15:27:39 GMT
Content-Length: 3

ok
$ curl -i -X POST localhost:8080/hello
HTTP/1.1 405 Method Not Allowed
Allow: GET
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Mon, 21 Dec 2026 15:27:39 GMT
Content-Length: 19

method not allowed
$ curl -i localhost:8080/nope
HTTP/1.1 404 Not Found
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Mon, 21 Dec 2026 15:27:39 GMT
Content-Length: 19

404 page not found
```

`Date` and `Content-Length` were added by `net/http` for you. The 404 came
from the mux itself: no pattern matched `/nope`.

### 3. Handler, HandlerFunc and ServeMux: one interface

The whole package rests on a one-method interface:

```go
type Handler interface {
	ServeHTTP(ResponseWriter, *Request)
}
```

Anything with that method is a handler. There are two ways to make one:

1. **A type with a method** (good when the handler needs data, like a database):
   ```go
   type Greeter struct{ Greeting string }

   func (g Greeter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
   	fmt.Fprintf(w, "%s, %s\n", g.Greeting, r.URL.Query().Get("name"))
   }
   // mux.Handle("/greet", Greeter{Greeting: "welcome"})
   ```
   `curl -s "localhost:8080/greet?name=Anu"` printed `welcome, Anu`.
2. **A plain function**: `http.HandlerFunc` is a function type that has a
   `ServeHTTP` method which just calls the function. `mux.HandleFunc(p, f)` is
   shorthand for `mux.Handle(p, http.HandlerFunc(f))`.

The `ServeMux` is itself a Handler: its `ServeHTTP` looks at `r.URL.Path`,
picks the best pattern and calls that pattern's handler. That is why you can
pass `mux` to `ListenAndServe`, and why you can test the whole router with
`mux.ServeHTTP(rec, req)`. In C++ terms, `Handler` is an abstract class with
one pure virtual function, except Go never makes you write "implements".

Pattern rules for now (lesson 14 adds methods and `{id}` wildcards):
- `/healthz` matches exactly that path.
- A pattern ending in `/` (like `/static/`) matches everything under it.
- `/` therefore matches **every** path nothing else matched: it is the
  catch-all. Register your own `/` handler to replace the built-in 404.
- Passing `nil` to `ListenAndServe` uses a global `http.DefaultServeMux`
  (what `http.HandleFunc` registers into). Prefer your own mux: any imported
  package can add routes to the global one.

### 4. Reading the request

A real run of a handler that prints what the server parsed, called with
`curl -H "X-Team: backend" "localhost:8080/inspect?name=Anu&tag=go&tag=http"`:

```
Method:      GET
Path:        /inspect
RawQuery:    name=Anu&tag=go&tag=http
name:        "Anu"
tags:        ["go" "http"]
missing:     ""
Proto:       HTTP/1.1
Host:        localhost:8080
User-Agent:  curl/8.14.1
X-Team:      backend
```

1. `r.Method` is the verb: compare with constants `http.MethodGet`, `http.MethodPost`.
2. `r.URL.Path` is the path, already decoded.
3. `r.URL.Query()` parses the query string into `url.Values` (a
   `map[string][]string`). `.Get("name")` gives the first value or `""`;
   `["tag"]` gives all of them. A missing key and an empty value both give
   `""`, so treat both the same.
4. `r.Header.Get("x-team")` found `X-Team`: header names are case-insensitive.
5. `r.Body` is a stream for POST data (lesson 15 decodes JSON from it).

### 5. The ResponseWriter rules (the source of many bugs)

The order is always **headers, then status, then body**, and the first two
can only happen once:

1. `w.Header().Set(...)` only changes a map in memory.
2. `w.WriteHeader(code)` sends the status line **and** the headers.
3. `w.Write(b)` sends the body. If you never called `WriteHeader`, the first
   `Write` calls `WriteHeader(200)` for you. If you never set `Content-Type`,
   Go sniffs the first 512 bytes and picks one.

Here is a handler that does it backwards (real run):

```go
func bad(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "created")          // body first: Go sends 200 + headers NOW
	w.Header().Set("X-Note-Count", "3") // too late, ignored
	w.WriteHeader(http.StatusCreated)   // too late, logged as superfluous
}
```

```
$ curl -i localhost:8080/bad
HTTP/1.1 200 OK
Date: Mon, 21 Dec 2026 15:27:49 GMT
Content-Length: 8
Content-Type: text/plain; charset=utf-8

created
```

The server log printed:
`http: superfluous response.WriteHeader call from main.bad (main.go:28)`.
The client got 200, not 201, and no `X-Note-Count`. The fixed order
(`Set`, `WriteHeader(201)`, `Fprintln`) returned `HTTP/1.1 201 Created` with
`X-Note-Count: 3`.

`http.Error(w, msg, code)` is a helper: it sets `Content-Type: text/plain`,
`X-Content-Type-Options: nosniff`, writes the code and `msg + "\n"`. It does
**not** stop your function: always `return` right after it.

### 6. One goroutine per request

`net/http` starts a new goroutine for every connection, so a slow request
never blocks a fast one. A handler that sleeps one second, hit by three curls
at once (real run):

```
slept 1s
slept 1s
slept 1s
total: 1.0151259899139404
```

Three requests, one second total, not three. The flip side: **your handlers
run at the same time**. Any shared map or counter needs a mutex or an atomic
(lesson 11), and `go test -race` is how you check.

### 7. Testing without a network: httptest

Two tools, both in `net/http/httptest`:

1. `httptest.NewRecorder()` is a fake `ResponseWriter`. You call the handler
   like a normal function, then read `rec.Code`, `rec.Header()`, `rec.Body`.
   Fast, no sockets. `httptest.NewRequest(method, url, body)` builds the `r`.
2. `httptest.NewServer(handler)` starts a **real** server on
   `127.0.0.1:<random port>` and gives you `srv.URL`. Use it to test the
   full stack: routing, real HTTP parsing, real clients. Always
   `defer srv.Close()`.

```go
func TestGoodWithRecorder(t *testing.T) {
	req := httptest.NewRequest("GET", "/good", nil)
	rec := httptest.NewRecorder()
	good(rec, req)
	t.Logf("status=%d header=%q body=%q", rec.Code, rec.Header().Get("X-Note-Count"), rec.Body.String())
}
```

Real `go test -v` output (with a second test using `NewServer`):

```
=== RUN   TestGoodWithRecorder
    main_test.go:15: status=201 header="3" body="created\n"
--- PASS: TestGoodWithRecorder (0.00s)
=== RUN   TestGreetWithServer
    main_test.go:27: server URL: http://127.0.0.1:46745
    main_test.go:34: status=200 OK body="welcome, Kumar\n"
--- PASS: TestGreetWithServer (0.00s)
PASS
ok  	example.com/notesapi	0.005s
```

Never test a server on a fixed port like 8080: two test runs would fight
over it, and CI machines may already use it.

## Do it
Open the lab. You build the first piece of Anu's notes API: a `/healthz`
handler, a `/hello?name=` handler, an `OnlyMethod` wrapper that answers 405
with an `Allow` header, a custom 404 catch-all that must set its header in the
right order, and a struct handler. The last test starts a real server with
`httptest.NewServer` and fires 20 requests at once under the race detector.

## Check yourself
The quiz covers the five jobs of a server, what `/` matches in a ServeMux,
the headers-status-body order, what a handler that writes nothing returns,
`Query().Get` on a missing key, and when to use `NewRecorder` vs `NewServer`.

## Interview angle
Interviewers ask "how does a Go HTTP server handle concurrent requests?"
(one goroutine per connection, so shared state needs locks) and "what is
`http.Handler`?" (a one-method interface; HandlerFunc adapts functions; the
mux is a handler too). A strong answer also knows the ResponseWriter order,
the missing-`return` bug after `http.Error`, and tests handlers with
`httptest` instead of a running server on a fixed port.
