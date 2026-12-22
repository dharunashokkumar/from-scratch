---
description: Release checklist - verify, propose a version, and hand off to the deploy pipeline (stops before anything remote)
argument-hint: [vX.Y.Z]
allowed-tools: Read Grep Glob Bash(git status*) Bash(git diff*) Bash(git log*) Bash(git branch*) Bash(go build *) Bash(go vet *) Bash(go test *) Bash(python3 .claude/scripts/*)
---
Prepare release **$ARGUMENTS** (if empty, propose the next version).

Deploy path is fixed: branch -> checks -> preview -> **owner approves** -> blue-green deploy on
the homelab CT (behind Cloudflare Tunnel) -> health check -> auto-rollback on failure.
You never push, tag remotely, or deploy. You prepare and verify, then stop and ask.

## Checklist (stop at the first red item and report it)
1. **Clean tree**: `git status` empty; on the release branch or the branch the owner named,
   not a dirty `main`.
2. **Build + vet**: `go build ./...` and `go vet ./...`.
3. **Tests**: `go test -race ./...` (DB tests need the local DB; say if they were skipped).
4. **Content**: `python3 .claude/scripts/content_check.py` -> 0 errors.
5. **Render**: `ui-tester` subagent -> pass (or the reason it could not run).
6. **Migrations**: list new ones since the last tag (`git log <last-tag>..HEAD -- backend/internal/store/pg/migrations`);
   each has a down; flag destructive ones and whether the owner said yes.
7. **Security pass**: `code-reviewer` subagent on `git diff <last-tag>..HEAD` focused on authz,
   evolve-API scope (never auth/secrets/deletion), secrets, SSRF, path traversal.
8. **Changelog**: draft the entry from `git log --oneline <last-tag>..HEAD`
   (Added / Changed / Fixed / Content / Migrations), grouped, user-facing words.
9. **Version**: propose `vX.Y.Z` (semver: breaking API/MCP/CLI change = minor while 0.x, else patch;
   say why).

## Hand-off (then STOP and ask)
```
Release vX.Y.Z   checks: build ok | vet ok | race ok | content ok | ui ok | review ok
Migrations: n (destructive: none)   Changelog: <draft below>
Next steps for the owner (each needs a yes):
  1. git tag -a vX.Y.Z && git push origin vX.Y.Z      (or the release make target)
  2. deploy pipeline: preview -> approve -> blue-green -> health check (auto-rollback armed)
```
Do not run `git push`, `git tag` on a remote, `make deploy*`, `make release*`, `ssh`, or anything
touching prod or the homelab without the owner's explicit yes for that exact step.
