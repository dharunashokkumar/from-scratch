# cli/ (builder)

`fromscratch` CLI and the local agent daemon (Go). Spec for what the harness
needs: `docs/requests/harness.md`; kit layout: `learner-kit/manifest.yaml`.

- `init` renders learner-kit per manifest.yaml: TUTOR.md -> CLAUDE.md,
  claude/ -> .claude/, mcp.json.tmpl -> .mcp.json (mode 0600, JSON-escaped values),
  learner/ seeded only where files don't exist. Never overwrite learner/ data.
- `update-kit` re-copies only `mode: copy` files and keeps learner/ and
  `.claude/settings.local.json`.
- `state --json` prints the my_state payload in <= 2 s or exits non-zero (the
  SessionStart hook calls it with a 3 s timeout).
- `agent` runs `claude -p` in the workspace with FROMSCRATCH_JOB and
  FROMSCRATCH_JOB_KIND set (hooks depend on them).
- Tokens live in the OS keychain or `~/.config/fromscratch/` (0600), never in logs.
- The CLI never edits content/ or the platform; it only talks to the API.
