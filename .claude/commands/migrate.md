---
description: Add a numbered Postgres migration (up + down) with matching Go changes, tested on a local DB only
argument-hint: <schema change, e.g. add proposals.reviewed_at>
allowed-tools: Read Grep Glob Bash(git status*) Bash(git diff*) Bash(go build *) Bash(go vet *) Bash(go test *)
---
Schema change: **$ARGUMENTS**

## Rules (no exceptions)
- Migrations live in `backend/migrations/`, numbered, each with an **up** and a **down**.
  Follow the naming and tool already used there (look first: e.g. `0007_add_x.up.sql` /
  `0007_add_x.down.sql`, goose, or tern). If the folder is empty, use
  `NNNN_<snake_name>.up.sql` + `.down.sql` and say so in the PR.
- **Never edit a migration that may already be applied** (anything merged to main). Add a new one.
- **Destructive** = DROP TABLE/COLUMN, narrowing a type, NOT NULL on existing data without a
  default, deleting or rewriting rows, renaming used columns. Stop and get the owner's explicit
  yes, naming exactly what data could be lost. Prefer expand -> migrate -> contract in steps.
- Learner data and auth tables: no deletes, no changes to auth/session/token tables through
  anything the evolve API can trigger.
- Run only against a **local** database (docker compose / local Postgres 17 from the Makefile).
  Never against prod or the homelab CT. `psql` and `docker` ask for permission: say what for.

## Steps
1. Read the current schema: latest migrations, sqlc queries or `backend/internal/**/store*.go`.
2. Write the up migration. Keep it safe on a live table:
   `ADD COLUMN ... NULL` or with a constant default, `CREATE INDEX CONCURRENTLY` (own migration,
   no transaction) for big tables, `IF NOT EXISTS` only where the tool expects it.
3. Write the down migration so it really reverses the up (test it).
4. Update Go: queries, structs, store methods, sqlc output if sqlc is used (`make generate` or
   whatever the Makefile has), handlers, and tests.
5. Test locally: up -> app tests -> down -> up again (proves down works and up is repeatable).
   `go test ./...` with the local DB env var set; `-short` skips DB tests.
6. Ask the `code-reviewer` subagent to check the migration and Go diff.

## Report
```
Migration: NNNN_<name>  (up: ..., down: ...)   Destructive: no | YES (owner said yes: <quote>)
Go changes: <files>     Local test: up/down/up ok, go test ok
Deploy note: runs in the blue-green deploy before switch; rollback = down NNNN
```
No push, no prod run. The deploy pipeline applies migrations after the owner approves.
