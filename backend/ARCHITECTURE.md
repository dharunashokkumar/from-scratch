# from-scratch platform core: architecture (v0)

Read docs/CONTRACT.md first (content format, MCP tool names, ownership).

## Layout (platform core owns everything here)

```
go.mod                          module github.com/dharunashokkumar/from-scratch (Go 1.26)
backend/
  cmd/server/                   fromscratch-server: serve | migrate | validate-content [dir] | create-token
  protocol/                     PUBLIC wire types shared with cli/ (endpoints, device flow, agent WS, LabSpec)
  internal/
    config/                     env config (FS_*)
    content/                    loader, validator, markdown + D2 render, interview.md parser, quiz scoring
      testdata/tracks/          fixture library (linux x2, dsa x1) used by all tests
    store/                      domain types + Store interface (store.go)
      pg/                       Postgres impl (pgx/v5), migrations embedded (pg/migrations/NNNN_name.sql, downs in down/)
      mem/                      in-memory fake (unit tests)
      storetest/                one conformance suite run against pg and mem
    practice/                   timed browser practice sets: rules + scoring, attempts kept through store
    learn/                      learning rules: view/quiz/lab/interview -> progress + skills
    auth/                       argon2id, sessions, API tokens, device-code, middleware (iface.go = contract)
    jobs/                       queue hub + agent WebSocket + SSE fan-out (iface.go = contract)
    api/                        /api/* JSON + /healthz
    mcpserver/                  /mcp remote MCP server (official go-sdk, streamable HTTP)
    web/                        page handlers (html/template + htmx)
ui/                             package ui: embed.go, templates/*.html, static/{app.css,htmx.min.js,sse.js}
cli/
  cmd/fromscratch/              fromscratch: login | logout | whoami | init [dir] | agent | lab <lesson-id>
  internal/                     client, config (~/.config/fromscratch/config.json), agent, lab runner, init
deploy/                         Dockerfile, docker-compose.yml, fromscratch.service, env.example
.github/workflows/ci.yml        go vet, go test, go build (+ Postgres service for pg tests)
Makefile                        build test run migrate validate-content fmt lint
```

## Fixed contracts (do not change signatures without the platform-core lead)
- `backend/internal/content/model.go`  types + Load/Validate/ScoreQuiz signatures
- `backend/internal/store/store.go`    Store interface + types
- `backend/internal/auth/iface.go`     Authenticator interface, UserFrom/WithUser
- `backend/internal/jobs/iface.go`     Hub interface, Event
- `backend/internal/{web,api,mcpserver}/deps.go`  Deps + constructor signatures
- `backend/protocol/protocol.go`       wire types and endpoint paths
- `backend/internal/learn/learn.go`    learning rules

## Rules for every implementer
- go.mod already has: pgx/v5, x/crypto, yaml.v3, goldmark, coder/websocket, modelcontextprotocol/go-sdk.
  Do not run `go mod tidy`. If you truly need another module, run it serialised:
  `flock /home/user/fs/.gomod.lock go get <module>@<version>` and say so in your report.
- Only write in your assigned folders. Never touch content/, learner-kit/, .claude/, docs/.
- No git commands.
- Stdlib first (net/http ServeMux with Go 1.22+ patterns, log/slog, html/template, embed).
- English only. No React/Tailwind/Node.
- Every package gets tests. `go vet ./...` and `go test ./yourpkg/...` must pass.
  Other packages may not compile while you work; test only your own packages.
- Secrets: only hashes in the DB (SHA-256 hex of raw tokens; argon2id PHC for passwords).
