### Q: How would you structure a small Go REST service, and why?
**Mode:** no-ai

```
cmd/notes-api/main.go     wiring: config, logger, store, API, Serve, shutdown
internal/notes/           domain: model, validation, Store interface, implementations
internal/httpapi/         HTTP: routes, handlers, middleware, server
migrations/               SQL files
```

The reasoning: `main` is thin because it is the hardest part to test, so it
only creates things and connects them. Dependencies point inward: the HTTP
package imports the domain package, the domain package knows nothing about
HTTP, so status codes and JSON shapes stay in one layer and business rules in
the other. `internal/` is enforced by the compiler, so nobody outside the
module can depend on it. Handlers get their dependencies through a constructor
(`httpapi.New(store, log)`), with the store typed as an interface, so tests
inject fakes and production swaps memory for PostgreSQL in one line. I would
not create layers I do not need yet (no "service" layer for plain CRUD; add one
when a use case touches several stores or needs a transaction across them).

**Follow-ups:**
- When would you add a service layer between handlers and the store? (When logic spans several stores, needs a transaction, or must be reused by a second transport such as gRPC or a queue consumer.)
- What does `internal/` protect you from? (Other modules importing your packages, which would freeze their API.)
- Where do you put the Postgres implementation? (Next to the interface, e.g. internal/notes/postgres.go, or its own package internal/notes/pgstore if it grows.)

### Q: What does dependency injection mean in Go, and how do you do it without a framework?
**Mode:** no-ai

A component receives what it depends on (a store, a logger, a clock, an HTTP
client) as constructor arguments, typed as small interfaces where useful,
instead of creating it itself or reading a package global. `main` builds the
concrete objects and passes them in: `store := notes.NewPostgresStore(db);
api := httpapi.New(store, logger)`. That is all; plain constructors are the
idiomatic Go way, and the dependency graph is readable in `main`. Benefits:
tests inject fakes (a store that always fails, a fake clock), there is no
hidden global state that makes tests interfere with each other, and swapping
an implementation does not touch the users. Keep interfaces small and define
them where they are used (the consumer side) when possible.

**Follow-ups:**
- Why are package-level globals like `var db *sql.DB` a problem? (Hidden coupling, init order, tests cannot run in parallel with different setups.)
- Have you used wire or fx? When are they worth it? (Code generation or runtime DI for very large graphs; for most services plain constructors are clearer.)

### Q: Walk me through what happens, layer by layer, when POST /notes arrives.
**Mode:** no-ai

The server accepts the connection and runs the handler on a goroutine for that
request. Logging middleware records the start time and wraps the
ResponseWriter to capture the status (default 200). Recover middleware defers
a `recover()`. The mux matches the method and path pattern `POST /notes` and
calls `createNote`. The handler limits the body with `MaxBytesReader`, decodes
JSON with `DisallowUnknownFields` (bad JSON -> 400), runs domain validation
(-> 422), then calls `store.Create(r.Context(), in)` through the interface. The
memory store locks its mutex, assigns the next ID, saves the note, unlocks.
Back in the handler: set `Location`, then `writeJSON(w, 201, note)` sets
Content-Type, writes the status, encodes the body. On the way out Recover finds
no panic, and Logging writes one structured line with method, path, status and
duration. If the client disconnects, `r.Context()` is cancelled and a
Postgres store would abort its query.

**Follow-ups:**
- Why must headers be set before WriteHeader? (They are sent with the status line; later changes are ignored.)
- What happens if a handler writes an error and forgets to return? (It continues, may write a second response: "superfluous WriteHeader" in the log and a corrupted body.)

### Q: Here is AI-generated handler code. Review it.
**Mode:** ai-pair

```go
var db *sql.DB

func createNote(w http.ResponseWriter, r *http.Request) {
    var in Input
    json.NewDecoder(r.Body).Decode(&in)
    if in.Title == "" {
        http.Error(w, "title required", 400)
    }
    res, err := db.Exec("INSERT INTO notes (title, body) VALUES ($1, $2)", in.Title, in.Body)
    if err != nil {
        http.Error(w, err.Error(), 500)
        return
    }
    id, _ := res.LastInsertId()
    json.NewEncoder(w).Encode(map[string]any{"id": id})
    w.WriteHeader(201)
}
```

Problems, in order of harm:
1. Missing `return` after the 400: an empty title is still inserted.
2. The decode error is ignored: broken JSON becomes an empty Input.
3. `err.Error()` goes to the client: internal details leak; log it, send a
   generic 500 in the same JSON error shape as other errors.
4. `WriteHeader(201)` after `Encode`: the body write already sent 200, so the
   status is 200 and the log shows "superfluous response.WriteHeader call".
5. `LastInsertId` is not supported by the PostgreSQL driver; use
   `RETURNING id` with `QueryRowContext(...).Scan`. The ignored error hides it.
6. Global `db` and `Exec` without context: untestable without a real
   database and not cancellable. Inject a Store interface, pass `r.Context()`.
7. No body size limit, no unknown-field check, no Content-Type header.
Proof with tests: `httptest` requests for an empty title (expect 422 and the
store not called, using a fake store that records calls), broken JSON (400),
a fake store that fails (500 without the error text), and a happy path that
asserts status 201, the Location header and the JSON body.

**Follow-ups:**
- How do you make sure every handler returns the same error shape? (One writeError helper; tests decode the body as {"error": ...}.)
- Would `go vet` catch any of this? (No. These are logic bugs; tests and review catch them.)

### Q: How do you shut a Go HTTP service down gracefully in Kubernetes?
**Mode:** no-ai

Kubernetes sends SIGTERM, waits `terminationGracePeriodSeconds` (30 s by
default), then SIGKILL. In `main`, `signal.NotifyContext(ctx, os.Interrupt,
syscall.SIGTERM)` turns the signal into a cancelled context. The server
goroutine sees `ctx.Done()` and calls `srv.Shutdown(ctx10s)`: the listener
closes (no new connections), in-flight requests finish, idle keep-alive
connections close, and `Serve` returns `http.ErrServerClosed`, which is the
normal result. Then close other resources in reverse order of creation (stop
background workers, then `db.Close()`), flush logs, exit 0. Details that
matter: the shutdown timeout must be shorter than the grace period; the
readiness probe should start failing first (or add a few seconds of sleep
before Shutdown) so the load balancer stops sending traffic; long-lived
connections (websockets) need their own signal because Shutdown does not wait
for hijacked connections.

**Follow-ups:**
- What is the difference between srv.Close and srv.Shutdown? (Close drops active connections at once; Shutdown waits.)
- Why buffer the channel that carries srv.Serve's error? (If main already returned from the select, an unbuffered send would block that goroutine forever.)
