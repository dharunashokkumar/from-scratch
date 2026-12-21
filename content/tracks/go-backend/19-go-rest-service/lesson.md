---
id: go-rest-service
title: "Anu's notes API end to end: layout, wiring, tests and Docker"
track: go-backend
level: 2
minutes: 60
prerequisites: [go-interfaces, go-testing, go-routing-middleware, go-json-apis, go-database-sql, go-config-shutdown, go-logging-metrics]
skills: [project-layout, dependency-injection, rest-crud, http-status-codes, httptest, graceful-shutdown, multi-stage-docker]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
You have learned the pieces one by one: handlers, routing, middleware, JSON,
the database, shutdown, logs. A real job (and the "build a small service" take
home or live round) asks you to put them together so that the result is easy
to read, easy to test and safe to run. That is mostly about **where code goes**
and **who creates what**. Get the layout and the wiring right and every later
change is small: swapping the in-memory store for PostgreSQL touches one line
in `main.go`. Get it wrong (globals, handlers that open their own database,
logic inside `main`) and nothing can be tested without a real server.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The service is **Anu's small restaurant**. In the
morning the **owner** opens it: hires a waiter, hands the waiter the key to the
pantry, puts a doorman at the door, and unlocks. Guests (HTTP requests) come
in. The **doorman** writes every guest in a logbook on the way out (what they
ordered, how it went, how long it took). A **floor manager** stands behind the
waiter: if the waiter faints mid-order, the manager apologizes to the guest
instead of the whole restaurant burning down. The **waiter** reads the order
form, refuses forms that are torn or empty, and talks to the pantry. The
**pantry** follows a contract: it must have five shelves (create, get, list,
update, delete). Today the pantry is a small fridge in the kitchen (in-memory);
next month it becomes a big warehouse (PostgreSQL). The waiter does not care:
same five shelves. At closing time the owner stops letting new guests in, lets
seated guests finish their meal, then locks up.

- `cmd/notes-api/main.go` = the owner (creates everything, connects it, opens and closes the restaurant)
- `notes.Store` interface = the pantry contract (the five shelves every pantry must have)
- `notes.MemoryStore` = the small fridge (a map plus a mutex; a Postgres store is the warehouse)
- `httpapi.API` = the waiter (turns HTTP into Store calls and Store answers into HTTP)
- `httpapi.New(store, log)` = the owner handing the waiter his tools (dependency injection by constructor)
- `Validate` = refusing a torn order form before going to the pantry (422)
- `Logging` middleware = the doorman with the logbook
- `Recover` middleware = the floor manager who catches a fainting waiter (panic -> 500)
- `Serve` + `Shutdown` = opening the door, and at closing time letting seated guests finish
- `httptest` + a fake store = a rehearsal with a cardboard pantry, no real guests, no real door
- multi-stage Dockerfile = cook in a big kitchen, ship only the meal in a small lunchbox

What the waiter answers (status codes this service uses):

```
situation                                   status  body
------------------------------------------  ------  --------------------------------------
note created                                201     the note + header Location: /notes/1
note read / list read / note replaced       200     the note, or [] / [notes]
note deleted                                204     (empty: 204 must have no body)
broken JSON or an unknown field             400     {"error":"invalid JSON: ..."}
id in the path is not a number              400     {"error":"invalid id"}
note does not exist                         404     {"error":"note not found"}
method not allowed (PATCH /notes/1)         405     from the mux, with an Allow header
JSON fine, but title empty / too long       422     {"error":"invalid note: title is required"}
store failed (database down) or a panic     500     {"error":"internal error"}  (details only in the log)
```

🎬 **What the program does, step by step.** One request travels through every
layer: `POST /notes` with body `{"title":"groceries","body":"milk, rice"}`,
on a fresh server (the store is empty, next ID is 1).

```
layer / Go line                                state after it
---------------------------------------------  -----------------------------------------------------
main: store := notes.NewMemoryStore()          store{next:1, notes:map[]} (map made, not nil)
main: api := httpapi.New(store, log)           api{store: *MemoryStore (as notes.Store), log}
main: h := api.Routes()                        h = Logging(Recover(mux)); mux has 6 patterns
main: httpapi.Serve(ctx, ln, h, log)           listening on :8080, goroutine per connection
-- request arrives on a new goroutine --
Logging: start := time.Now()                   start = T0
Logging: rec := &statusRecorder{w, 200}        rec.status = 200 (default if nobody calls WriteHeader)
Recover: defer func(){ recover() ... }()       panic net armed
mux: match "POST /notes"                       handler = a.createNote  (GET /notes would not match)
createNote -> readInput:
  r.Body = http.MaxBytesReader(w, r.Body, 1MB) body may be at most 1 MB
  dec.DisallowUnknownFields(); dec.Decode(&in) in = Input{Title:"groceries", Body:"milk, rice"}
  notes.Validate(in)                           nil (title not empty, 9 chars <= 100)
createNote: a.store.Create(r.Context(), in)    (interface call -> *MemoryStore.Create)
  s.mu.Lock()                                  this goroutine owns the store
  n := Note{ID: 1, Title, Body, CreatedAt: now} n.ID = 1
  s.notes[1] = n; s.next++                     notes = {1: groceries}, next = 2
  s.mu.Unlock() (deferred)                     store free for other goroutines
createNote: w.Header().Set("Location", ...)    headers: Location: /notes/1
writeJSON(w, 201, n): Content-Type set         headers: Content-Type: application/json
  w.WriteHeader(201)                           rec.status = 201, status line sent
  json.NewEncoder(w).Encode(n)                 body {"id":1,"title":"groceries","body":"milk, rice","created_at":"..."}
Recover: deferred func runs, recover() = nil   no panic, nothing to do
Logging: log.Info("request", ...)              log: method=POST path=/notes status=201 duration_ms=0
-- response is complete, goroutine ends --
-- later: Ctrl+C / docker stop sends SIGTERM --
main: ctx is cancelled (signal.NotifyContext)  Serve wakes up from <-ctx.Done()
Serve: srv.Shutdown(10s timeout)               listener closed: new connections refused
                                               in-flight requests finish, idle conns closed
Serve: <-errCh == http.ErrServerClosed         Serve returns nil
main: log "stopped cleanly"                    process exits with code 0
```

What if the handler had created its own store inside `createNote`
(`store := notes.NewMemoryStore()`)? Every request would get a new, empty
pantry: the POST "works", and the very next GET answers 404.

## Learn

### 1. The project layout

```
notes-api/
├── go.mod                      module example.com/notes-api
├── cmd/notes-api/main.go       package main: config, wiring, start, shutdown. Nothing else.
├── internal/notes/notes.go     domain: Note, Input, Validate, Store interface, MemoryStore
├── internal/httpapi/
│   ├── api.go                  API struct, New, Routes, handlers, JSON helpers
│   ├── middleware.go           Logging, Recover
│   └── server.go               Serve with graceful shutdown
├── migrations/                 SQL files (when the Postgres store arrives)
└── Dockerfile
```

Rules behind it:
1. `cmd/<name>/` holds one `main` package per binary. It stays thin, so there
   is almost nothing in it to test.
2. `internal/` is enforced by the Go compiler: packages under it can be
   imported only by code inside the same module tree. Other modules cannot
   depend on your internals, so you can change them freely.
3. Dependencies point **inward**: `httpapi` imports `notes`; `notes` imports
   nothing of yours and knows nothing about HTTP. Status codes live in
   `httpapi`; validation rules live in `notes`.
4. No `utils`, `common` or `models` dumping grounds: name packages by what they
   provide.

### 2. The domain layer: model, contract, one implementation

```go
type Store interface {
    Create(ctx context.Context, in Input) (Note, error)
    Get(ctx context.Context, id int64) (Note, error)
    List(ctx context.Context) ([]Note, error)
    Update(ctx context.Context, id int64, in Input) (Note, error)
    Delete(ctx context.Context, id int64) error
}

var _ Store = (*MemoryStore)(nil) // compile error if MemoryStore misses a method
```

Every method takes `ctx` first, even in the memory store, because the
PostgreSQL store needs it for timeouts (lesson go-database-sql) and the
interface must fit both. Errors are domain errors: `ErrNotFound`, and
validation errors that wrap `ErrInvalid` (`fmt.Errorf("%w: title is required",
ErrInvalid)`), so the HTTP layer can test them with `errors.Is`.
The `MemoryStore` locks a `sync.Mutex` in every method, because every request
runs on its own goroutine.

### 3. Dependency injection by constructor

"Dependency injection" sounds big; in Go it means: **a component receives
what it needs as constructor arguments instead of creating it or reading a
global.**

```go
type API struct {
    store notes.Store   // an interface: memory, Postgres, or a test fake
    log   *slog.Logger
}

func New(store notes.Store, log *slog.Logger) *API {
    return &API{store: store, log: log}
}
```

`main` is the only place that knows the concrete types:

```go
store := notes.NewMemoryStore()  // later: notes.NewPostgresStore(db)
api := httpapi.New(store, log)
```

What you gain, concretely:
1. Tests pass a fake store that always fails (`brokenStore` in the lab) and
   check that the API answers 500 without leaking the error. No database needed.
2. Switching to PostgreSQL changes one line in `main`, zero lines in handlers.
3. Reading `main` tells you the whole dependency graph.
No framework is needed. C++ comparison: it is passing a reference to an
abstract base class into a constructor instead of the class calling `new
ConcreteDb()` itself.

### 4. A handler, line by line

```go
func (a *API) createNote(w http.ResponseWriter, r *http.Request) {
    in, ok := readInput(w, r)     // 1. decode + validate; writes 400/422 itself
    if !ok {
        return                    // 2. ALWAYS return after writing an error
    }
    n, err := a.store.Create(r.Context(), in) // 3. request context flows down
    if err != nil {
        a.storeError(w, r, err)   // 4. 404 for ErrNotFound, else log + 500
        return
    }
    w.Header().Set("Location", fmt.Sprintf("/notes/%d", n.ID)) // 5. headers BEFORE WriteHeader
    writeJSON(w, http.StatusCreated, n)                         // 6. status, then body
}
```

The helpers keep each handler short and every error response the same shape:
- `readInput`: `http.MaxBytesReader` (1 MB), `DisallowUnknownFields`, decode
  (bad -> 400), `notes.Validate` (bad -> 422). Validation happens **before**
  the store is touched.
- `pathID`: `strconv.ParseInt(r.PathValue("id"), 10, 64)`; not a positive
  number -> 400.
- `storeError`: `errors.Is(err, notes.ErrNotFound)` -> 404; anything else is
  logged with the real error (`a.log.Error("store failed", "err", err)`) and
  the client gets only `{"error":"internal error"}`. A database error can
  contain host names and table names; never send it out.

### 5. Middleware order

```go
return Logging(a.log, Recover(a.log, mux))
```

The outer layer runs first on the way in and last on the way out. Logging is
outside Recover so that a request that panicked is still logged, with status
500. The status recorder starts at 200 because a handler that only calls
`w.Write` never calls `WriteHeader`; `net/http` sends 200 for it.

### 6. Running it: real requests, real logs

The lab's finished service, built and run in the lab image, then called with
curl (headers trimmed to the useful ones):

```
$ curl -i -X POST localhost:8080/notes -d '{"title":"groceries","body":"milk, rice"}'
HTTP/1.1 201 Created
Content-Type: application/json
Location: /notes/1

{"id":1,"title":"groceries","body":"milk, rice","created_at":"2026-12-21T15:34:42.953479181Z"}

$ curl -i localhost:8080/notes/7
HTTP/1.1 404 Not Found
{"error":"note not found"}

$ curl -i -X POST localhost:8080/notes -d '{"title":"  "}'
HTTP/1.1 422 Unprocessable Entity
{"error":"invalid note: title is required"}

$ curl -i -X POST localhost:8080/notes -d '{"title":"x","color":"red"}'
HTTP/1.1 400 Bad Request
{"error":"invalid JSON: json: unknown field \"color\""}

$ curl -i -X PATCH localhost:8080/notes/1
HTTP/1.1 405 Method Not Allowed
Allow: DELETE, GET, HEAD, PUT
```

And the server's stdout, ending with the SIGTERM:

```
{"time":"2026-12-21T15:34:42.439067208Z","level":"INFO","msg":"listening","addr":"127.0.0.1:8080"}
{"time":"2026-12-21T15:34:42.953516768Z","level":"INFO","msg":"request","method":"POST","path":"/notes","status":201,"duration_ms":0}
{"time":"2026-12-21T15:34:42.969142911Z","level":"INFO","msg":"request","method":"GET","path":"/notes/7","status":404,"duration_ms":0}
{"time":"2026-12-21T15:34:42.978998357Z","level":"INFO","msg":"request","method":"POST","path":"/notes","status":422,"duration_ms":0}
{"time":"2026-12-21T15:34:43.001487822Z","level":"INFO","msg":"request","method":"PATCH","path":"/notes/1","status":405,"duration_ms":0}
{"time":"2026-12-21T15:34:43.006585127Z","level":"INFO","msg":"shutting down"}
{"time":"2026-12-21T15:34:43.006681859Z","level":"INFO","msg":"stopped cleanly"}
```

### 7. Graceful shutdown, wired in main

`signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)` gives a context that
is cancelled on Ctrl+C or on `docker stop` / a Kubernetes pod deletion (both
send SIGTERM, then SIGKILL after a grace period, 10 s in Docker and 30 s in
Kubernetes by default). `Serve`:
1. starts `srv.Serve(ln)` in a goroutine that sends its error into a channel
   with a buffer of 1 (so that goroutine can always finish);
2. waits for `ctx.Done()` or for that error (the server died on its own);
3. calls `srv.Shutdown` with a 10 second deadline: close the listener, wait for
   active requests, close idle connections;
4. treats `http.ErrServerClosed` as the normal result and returns nil.
Keep the shutdown deadline shorter than the platform's grace period, or the
process is killed mid-request anyway.

### 8. Testing handlers without a network

`httptest.NewRequest` + `httptest.NewRecorder` call the real `Routes()`
handler as a plain function: no port, no goroutines, milliseconds per test.
A table test covers many bad inputs in a few lines:

```go
tests := []struct {
    name, method, path, body string
    want                     int
}{
    {"broken JSON", "POST", "/notes", `{"title":`, 400},
    {"empty title", "POST", "/notes", `{"title":"  "}`, 422},
    {"PUT bad id", "PUT", "/notes/x", `{"title":"ok"}`, 400},
}
for _, tc := range tests {
    t.Run(tc.name, func(t *testing.T) {
        rec := httptest.NewRecorder()
        h.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
        if rec.Code != tc.want {
            t.Fatalf("got %d, want %d (body %q)", rec.Code, tc.want, rec.Body.String())
        }
    })
}
```

Real output of the finished lab, whole module under the race detector:

```
?   	example.com/notes-api/cmd/notes-api	[no test files]
ok  	example.com/notes-api/internal/httpapi	1.601s
ok  	example.com/notes-api/internal/notes	1.014s
```

Only `Serve` needs a real listener (`net.Listen("tcp", "127.0.0.1:0")`: port 0
means "any free port", so tests never collide).

### 9. Shipping it: a multi-stage Dockerfile

```dockerfile
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download                 # cached layer while go.mod is unchanged
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/notes-api ./cmd/notes-api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/notes-api /notes-api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/notes-api"]
```

Stage 1 has the whole Go toolchain (hundreds of MB). Stage 2 receives only the
binary: `CGO_ENABLED=0` makes it static, so it needs no libc, and the final
image is a few MB with no shell and no package manager to attack. (The lab has
no network, so this image is not built there; the check reads the file.)

With PostgreSQL, the change is small: `main` reads `DATABASE_URL` from the
environment, calls `Open` from lesson go-database-sql, builds
`notes.NewPostgresStore(db)` (same five methods, SQL inside), runs the
migrations, and passes it to `httpapi.New`. Locally you would start both with
a compose file: one `postgres:17` service with a volume and a health check,
one service built from this Dockerfile with `DATABASE_URL=postgres://...@db:5432/notes`
and `depends_on` the healthy database. Handlers and their tests do not change.

## Do it
The lab gives you the skeleton above with TODOs and builds the service piece by
piece: the memory store and validation (under `-race`), POST and GET, list,
PUT and DELETE, bad input and a dead store, logging and recover middleware,
then graceful shutdown and a two-stage Dockerfile.

## Check yourself
The quiz covers what goes in `cmd/` and `internal/`, dependency injection, the
status code for each failure, middleware order, why 204 has no body, and what
`Shutdown` waits for.

## Interview angle
"Build a small CRUD service" is a common live round and take-home. Reviewers
look for: a thin `main`, handlers that depend on an interface, consistent JSON
errors with the right status codes, validation before storage, no internal
errors sent to clients, `ctx` passed down, graceful shutdown, and handler tests
with `httptest`. In an AI-pair round, expect generated code with a global
database, a handler that ignores errors after writing a response, or a missing
`return`: spot it and prove the fix with a test.
