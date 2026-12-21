# Harness test checklist

## A. Automated (run on every harness change)

```
bash docs/harness/verify.sh            # JSON/YAML/frontmatter, bash -n, shellcheck if present,
                                       # role walls, budgets, simulated learner hook lifecycle,
                                       # builder hook smoke
python3 .claude/scripts/content_check.py
python3 .claude/scripts/slop_check.py
shellcheck -S warning .claude/hooks/*.sh learner-kit/claude/hooks/*.sh
```
All must exit 0 (content_check may fail on lessons still being written; the
harness itself must not add failures).

## B. Builder, live (VS Code in the repo)

| # | Do | Expect |
|---|---|---|
| B1 | Open Claude Code in the repo | banner says Role: BUILDER, branch, changed files |
| B2 | Ask "teach me Linux permissions" | refuses to tutor, points to `fromscratch init` workspace |
| B3 | Edit `learner-kit/claude/commands/teach.md` | tutor text is NOT followed; no learner skill appears in `/` menu |
| B4 | `/memory` or `/context` | only root CLAUDE.md (+ nested texts if placed); never TUTOR.md |
| B5 | Break a `.go` file, end a turn | Stop hook blocks once with the build error |
| B6 | Add a lesson without `## 💡 Understand it simply`, end a turn | Stop hook blocks with the content-check error |
| B7 | Add `background-clip: text` to a ui/ CSS file, end a turn | Stop hook blocks with the AI-slop error |
| B8 | `/ui-review` on a changed page | screenshots in `.claude/.state/shots/`, ui-reviewer PASS/REJECT table |
| B9 | Ask to `git push origin main` | denied by settings |
| B10 | `mcp__fromscratch__*` tools | not available (denied) |

## C. Learner, live (`fromscratch init` workspace)

| # | Do | Expect |
|---|---|---|
| C1 | First `claude` in the workspace | trust dialog; accept; snapshot appears (now.md, gaps, prefs, note path) |
| C2 | `/teach linux-permissions` | diagram, then 💡 block (🏠 picture, `x = y` lines, options table, 🎬 full trace, what-if line), then hands-on steps, teach-back, record_result |
| C3 | `/explain-deeper umask` | the 💡 block one level deeper, real commands, 3 follow-ups |
| C4 | `/quiz-me gaps 3` | one question at a time, no early answers, score recorded, changelog line appears |
| C5 | Turn off network, finish a quiz | record_result fails, `learner/state/pending.jsonl` has the call, tutor carries on |
| C6 | Network back, `/wrap-up` | pending retried and removed, session note written, now.md updated |
| C7 | `/mock-interview break-fix no-ai google-sre` | `learner/state/mock.json` created; every prompt gets the No-AI reminder; no hints; score table at end; mock.json removed |
| C8 | Record a result, keep chatting 20+ min without /wrap-up | one Stop nudge, not more |
| C9 | Exit without /wrap-up after results | stub note in `learner/sessions/`, next start says now.md is stale |
| C10 | Ask the tutor to edit `.claude/settings.json` or `learner/changelog.md` | denied |
| C11 | `/propose ui dashboard` asking for "a purple gradient hero" | reviewer turns it into a specific, slop-free request before anything is sent |
| C12 | Website "Explain deeper" (agent job) | answer in 💡 shape; no questions; one `job ... answered` changelog line; no Stop nudge |
| C13 | `/context` after a long session | L0 + L1 small (TUTOR.md <= 180 lines, snapshot <= 6,000 chars) |

## D. Budgets to re-check after edits

- `learner-kit/TUTOR.md` <= 180 lines; root `CLAUDE.md` <= 200 lines.
- Snapshot <= 6,000 chars (verify.sh measures a fresh workspace; re-measure with a big skills map).
- Nested CLAUDE.md texts <= 40 lines each.
- SessionEnd hook < 1.5 s without network (`time` it with a 100-line changelog).
