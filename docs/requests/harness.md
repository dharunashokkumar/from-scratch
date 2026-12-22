# Requests from the Harness workstream (2026-12-21)

## For the coordinator

1. **.gitignore (repo root)**: add
   ```
   .claude/.state/
   .claude/settings.local.json
   learner/
   ```
   (`.claude/.state/` holds builder hook fingerprints and /ui-review screenshots.)
2. **Exec bits**: the shared folder drops `chmod +x`, so every hook is called as
   `bash <script>`. Optional: `git update-index --chmod=+x .claude/hooks/*.sh learner-kit/claude/hooks/*.sh docs/harness/verify.sh`.
3. (done 2026-12-22) **Nested CLAUDE.md files**: texts in `docs/harness/nested/` (backend, ui, cli,
   content). Place each at `<folder>/CLAUDE.md` with the folder owner's OK.
4. **CI** (`.github/`, platform core): run `bash docs/harness/verify.sh`,
   `python3 .claude/scripts/content_check.py` and
   `python3 .claude/scripts/slop_check.py` on every PR.
5. **Content tracks**: the checker now fails lessons without
   `## 💡 Understand it simply`. On 2026-12-21 14:20Z that was 54 lessons
   (18 each in linux, dsa, networking); the content workstreams need to add it.

## For platform core (cli/, backend/)

### `fromscratch` CLI
| Need | Why |
|---|---|
| `init` renders `learner-kit/` per `learner-kit/manifest.yaml` (renames, render `{{SERVER_URL}}`/`{{TOKEN}}` JSON-escaped, `.mcp.json` mode 0600, seed-once for `learner/`, mkdirs) and writes `.claude/settings.local.json` = `{"enabledMcpjsonServers":["fromscratch"]}` | the kit stores `TUTOR.md`/`claude/` so the builder never auto-loads tutor files |
| `init` ends by telling the learner to run `claude` once in the workspace and accept the **trust dialog** | project allow rules, env and `.mcp.json` approval only apply after trust |
| `update-kit`: overwrite `mode: copy` files only; keep `learner/`, `.mcp.json`, `settings.local.json` | learner data is theirs |
| `state --json` (<= 2 s, exit non-zero on failure) | the SessionStart hook caches it to `learner/state/my_state.json` |
| `agent` runs jobs as `claude -p` **in the workspace** with env `FROMSCRATCH_JOB=<id>`, `FROMSCRATCH_JOB_KIND=<explain-deeper|stuck|make-lab>`, plus `--allowedTools "Read Grep Glob mcp__fromscratch__get_lesson mcp__fromscratch__search_lessons mcp__fromscratch__my_state mcp__fromscratch__my_history"` and `--permission-mode dontAsk` | `-p` never shows the trust dialog, so project `permissions.allow` is ignored there; hooks still run and use these env vars to skip the Stop nudge and log the job |
| prompt for jobs: "Explain deeper on <lesson-id>: <question>" etc.; the answer is the `💡 Understand it simply` block (explain-simply skill) | owner's style rule |
| `admin proposals list|show|accept|reject` (or an admin endpoint) | builder `/review-proposals` |

### MCP server (key `fromscratch`, streamable HTTP, `Authorization: Bearer <token>`)
- `record_result.kind` in `teach-check | quiz | lab | mock | drill`; `score` 0-100;
  `lesson_id` may be a lesson id or `round:<round>`, `topic:<slug>`, `lab:<id>`.
  Idempotency: the learner kit may retry a call that failed offline; accept an
  optional client key or treat identical (lesson_id, kind, score, notes) within
  10 minutes as one.
- `my_state` returns `{now:{track,lesson,goal,deadline}, skills:{<id>:{level,updated,evidence_count}}, pending_proposals}`;
  levels computed by the rules in `docs/harness/DESIGN.md` section 2.2.
- `propose_change.kind` in `lesson | fix | lab | quiz | diagram | ui | feature`;
  `ui`/`feature` content is plain text (problem / change / acceptance test).
- Server-side token scope: one learner's data only. No tool deletes anything.

### Makefile
- `run` target (local server + local Postgres 17) for `ui-tester` and `/ui-review`.
