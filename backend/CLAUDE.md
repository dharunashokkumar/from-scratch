# backend/ (builder)

Go 1.26 service: web pages, JSON API, learner MCP server, evolve API, job queue.

- Layout: `cmd/<binary>/main.go` thin; logic in `internal/<pkg>`. Handlers take
  dependencies through a struct, not globals. `context.Context` first.
- Every handler checks auth and ownership: a learner only ever reads or writes
  their own rows. Tests prove it (one test per handler that another user gets 403/404).
- MCP tools (names fixed in docs/CONTRACT.md): my_state, my_history, record_result,
  get_lesson, search_lessons, propose_change. They must never touch auth,
  secrets, other users' data or deletion. propose_change only inserts into the
  review queue; it never writes to content/ or ui/.
- record_result: validate kind (teach-check|quiz|lab|mock|drill) and score 0-100;
  lesson_id may be a lesson id, `round:<round>`, `topic:<slug>` or `lab:<id>`.
- Migrations: `internal/store/pg/migrations/NNNN_name.sql` (the server applies every file
  there), down script in `migrations/down/` under the same name; never edit an applied one;
  destructive ones need the owner's yes.
- Errors: wrap with `%w`; log with request id; never log tokens or learner notes.
- Tests: `go test ./...`; DB tests skip under `-short`; `-race` for concurrency.
