---
description: Plan and build a platform feature on its own branch (plan, tests, implement, review, PR text)
argument-hint: <what to build, one line>
allowed-tools: Read Grep Glob Bash(git status*) Bash(git diff*) Bash(git switch *) Bash(git checkout -b *) Bash(go build *) Bash(go vet *) Bash(go test *) Bash(gofmt *)
---
Build this feature for from-scratch: **$ARGUMENTS**

You are the BUILDER. Do not tutor. Follow root `CLAUDE.md` and `docs/CONTRACT.md` ownership.

## 1. Clarify (max 3 questions)
Ask only what blocks the design: who uses it (learner, owner, CLI), where it shows (web page,
htmx partial, CLI, MCP tool), and what "done" looks like. If $ARGUMENTS is clear, skip.

## 2. Plan (show before coding, keep it short)
- ASCII picture of the flow, e.g.
  ```
  browser --hx-post--> handler --> service --> store(pgx) --> Postgres
                          |                       ^
                          +--> template partial   +-- migration 0007
  ```
- Files to touch, grouped by folder, with one line each.
- New tables/columns (needs `/migrate`), new routes, new MCP tools, new CLI commands.
- Risks: authz, untrusted input, anything near auth/secrets/deletion (evolve API must never reach those).
- Folders outside the Platform-core/Harness owners in CONTRACT? Write the ask to
  `docs/requests/<workstream>.md` instead of editing.
Wait for the owner's OK on the plan if it adds a table, a public route, or a dependency.

## 3. Branch
`git status` must be clean or the owner agrees to carry changes. Then
`git switch -c feat/<short-kebab-slug>`. Never work on `main`.

## 4. Tests first where practical
- Table-driven tests for the service/store logic and the handler (httptest).
- Store tests that need Postgres: guard with `testing.Short()` and a local DB env var.
- UI: a handler test that renders the template and asserts key text / fragment shape.

## 5. Implement
- Small packages under `backend/internal/<area>/`, `ctx` first, errors wrapped with `%w`,
  stdlib `net/http` routing, no globals. Templates under `ui/` as partials, htmx attrs only.
- Content changes follow CONTRACT; run `/content-check` if `content/` changed.
- Run `go build ./... && go vet ./... && go test ./...` (`-race` for concurrent code).

## 6. Review
Use the `code-reviewer` subagent on the diff (and `ui-tester` if pages changed). Fix blockers
and highs; list anything you chose not to fix and why.

## 7. Hand back
Reply with:
```
Branch: feat/<slug>   Commits: n   Tests: ok (x pkgs)
What changed (3-6 bullets)  |  How to try it (1-3 commands)
PR title + body (paste-ready)
```
Commit locally if the owner wants. **Do not push** and do not open a PR without the owner's yes.
