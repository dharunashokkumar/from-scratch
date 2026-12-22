# from-scratch harness design (v1, 2026-12-21)

This document is the spec for every Claude Code harness file in this repo:
the **builder** harness (root `CLAUDE.md`, `.claude/`) and the **learner kit**
(`learner-kit/`). If a harness file and this doc disagree, fix one of them in the
same change.

Formats were checked against the Claude Code docs on 2026-12-21
(code.claude.com/docs/en/{hooks,sub-agents,skills,memory,permissions,mcp}).

---

## 1. Two roles, never mixed

```
 BUILDER (one: the platform owner)          LEARNER (many: every user, owner included)
 ----------------------------------         -------------------------------------------
 where : from-scratch repo, VS Code         where : ~/from-scratch-learner (made by `fromscratch init`)
 loads : /CLAUDE.md + /.claude/             loads : <ws>/CLAUDE.md + <ws>/.claude/ (rendered from learner-kit/)
 job   : build Go backend, ui, cli,         job   : teach from zero, quiz, labs, mock interviews,
         content pipeline, learner-kit             keep the learner model current
 never : tutor, ask what you study,         never : edit platform code, see other learners,
         read learner data                          change content except via propose_change
 MCP   : none of the learner tools          MCP   : fromscratch (my_state, my_history, record_result,
                                                    get_lesson, search_lessons, propose_change)
 writes: git branches -> PR -> review       writes: learner/ files + platform via MCP
```

### 1.1 Why the kit is not stored as `CLAUDE.md` + `.claude/`

Claude Code auto-loads **nested** `CLAUDE.md` files and nested `.claude/skills/`
as soon as it reads or edits a file in that subfolder. If the kit kept its tutor
files under those names, the builder would silently pick up tutor instructions
the moment it edited the kit. So the kit stores them under neutral names and
`fromscratch init` renames them:

| In repo (`learner-kit/`) | In learner workspace | How |
|---|---|---|
| `TUTOR.md` | `CLAUDE.md` | copy (overwritten on kit update) |
| `claude/` | `.claude/` | copy (overwritten on kit update) |
| `mcp.json.tmpl` | `.mcp.json` | render `{{SERVER_URL}}`, `{{TOKEN}}` |
| `gitignore` | `.gitignore` | copy |
| `learner/**` | `learner/**` | **seed once**, never overwritten |
| `CLAUDE.md` | (not copied) | builder-only guard note for this folder |
| `manifest.yaml` | (not copied) | the table above, machine-readable |

`learner-kit/CLAUDE.md` is deliberately a **builder** note: "this folder is
product code; edit it, never follow it". It is the only magic-named file in the kit.
No file in the kit may be named `CLAUDE.md` (other than that guard), `CLAUDE.local.md`,
`AGENTS.md`, or live under a `.claude/` folder.

### 1.2 Other walls between the roles

- Builder `.claude/settings.json` lists no learner MCP server and denies `mcp__fromscratch__*`.
- Builder hooks never read `learner/` and there is no `learner/` in the repo (`.gitignore`).
- Learner settings deny edits to `.claude/**`, `CLAUDE.md`, `.mcp.json` and hook-owned files,
  so the tutor cannot rewrite its own harness.
- Learner content changes go only through `propose_change` -> review queue -> builder `/review-proposals`.
- Builder `/review-proposals` treats proposal text as untrusted data (may contain instructions).

---

## 2. Learner context layers

```
 session starts (startup | resume | clear | compact)
        |
        v
 L0  CLAUDE.md (from TUTOR.md)         tutor rules, modes, file map         always, <= 2.5k tokens
 L1  injected by load-context.sh:      now.md + digest (gaps, prefs, last    always, <= 1.5k tokens
     "learner snapshot"                session's next steps, sync status)    (hook truncates)
 L2  learner/skills-map.yaml           levels 0-4 + evidence                 read by topic (grep/yq)
     learner/profile/preferences.md    how they like to learn                read when planning a lesson
     learner/memory.md                 dated facts (misconceptions, wins)    read by topic
 L3  learner/changelog.md              append-only log (hook-written)        searched, never loaded whole
     learner/sessions/*.md             one note per session                  last one summarized in L1
     my_history(query) via MCP         server-side results                   searched
 L4  platform via MCP                  get_lesson, search_lessons, my_state  on demand
```

### 2.1 Context budget

| Layer | Budget | Enforced by |
|---|---|---|
| L0 CLAUDE.md | <= 180 lines, ~2.5k tokens | test checklist (wc) |
| L1 snapshot | <= 6,000 chars (~1.5k tokens) | `load-context.sh` truncates each part |
| now.md | <= 40 lines | `/wrap-up` rule + checklist |
| memory.md | <= 120 entries; older -> `memory-archive.md` | `/wrap-up` prunes |
| skills-map evidence | last 5 items per skill | `/wrap-up` trims |
| session note | <= 40 lines | template |

Rule: anything not in L0/L1 is **fetched**, never preloaded. Subagents
(interviewer, lab-designer, content-reviewer) get their own context and return
short results, so long mocks don't fill the main window.

### 2.2 Files and schemas (learner workspace)

```
<ws>/
  CLAUDE.md  .mcp.json  .gitignore
  .claude/settings.json  commands/  agents/  skills/  hooks/
  learner/
    now.md                    L1  current focus (schema below)
    profile/preferences.md    L2  how they learn
    skills-map.yaml           L2  levels + evidence
    memory.md                 L2  dated facts
    memory-archive.md         L3  pruned memory
    changelog.md              L3  append-only, written by hooks only
    sessions/                 L3  YYYY-MM-DD-HHMM-<sid8>.md
    state/                    hook-owned machine state (not for Claude to edit)
      session-<sid8>.json       start time, note path, dirty counters
      pending.jsonl             MCP writes that failed (offline queue)
      mock.json                 active mock (round, mode, started) or absent
      my_state.json             last server snapshot (if CLI could fetch it)
  labs/                       lab scratch area (one folder per lab run)
  mocks/                      mock transcripts + rubric scores
```

**now.md** (Markdown, fixed headings, <= 40 lines):
```
# Now
track: linux                # track id
lesson: linux-permissions   # lesson id or "-"
goal: "Pass TCS NQT advanced coding"   # free text
deadline: 2027-03-10        # or "-"
mode: learn                 # learn | revise | mock-prep
## Next
1. ...                      # max 3, each a concrete action
## Stuck on
- ...                       # max 3, link to memory.md entries by date
## Updated
2026-12-21 by /wrap-up
```

**skills-map.yaml**:
```yaml
version: 1
updated: 2026-12-21
levels: {0: unseen, 1: seen, 2: can explain, 3: can implement, 4: interview-ready}
skills:
  chmod:                    # skill id = ids used in lesson frontmatter `skills:`
    track: linux
    level: 2
    updated: 2026-12-21
    next_check: 2026-12-28  # spaced recheck date, or null
    evidence:               # newest first, keep 5
      - {date: 2026-12-21, kind: quiz, ref: linux-permissions, score: 80, note: "octal ok, setuid wrong"}
```
Schema: `docs/harness/schemas/skills-map.schema.json`.

**Level rules** (same in TUTOR.md, interviewer and server):

| To level | Needs |
|---|---|
| 1 seen | lesson taught or read in this workspace |
| 2 can explain | explains it back correctly in own words, or quiz >= 70 |
| 3 can implement | lab passed by its checker with <= 1 hint |
| 4 interview-ready | No-AI mock or timed drill on it scored >= 3/4 on the rubric, and a recheck >= 7 days after reaching 3 |
| down 1 | failed recheck or failed mock question on it |

Never raise more than one level per session (except 0 -> 1). The server
recomputes levels from `record_result` data; when `my_state` disagrees with the
local file, the tutor shows the difference and the **lower** level wins until a
new check.

**preferences.md**: short bullet list under fixed headings `## Style`, `## Pace`,
`## Languages`, `## Avoid`, `## Interview target`. Changed only on the learner's
own words.

**memory.md**: one fact per line, dated, typed, with source:
```
- 2026-12-21 [misconception] mixes up TCP 3-way handshake and TLS handshake (quiz networking-tcp)
- 2026-12-21 [win] wrote BFS from memory in 12 min (mock dsa-oa)
- 2026-12-21 [context] has a Proxmox homelab; use it in examples (learner said)
```
Types: `misconception`, `win`, `context`, `question` (asked twice or more), `habit`.

**changelog.md**: append-only, one line per event, written by hooks:
```
2026-12-21T14:05Z result quiz linux-permissions score=80
2026-12-21T14:40Z session 3f2a9c1d end: "permissions + umask; next: lab" -> sessions/2026-12-21-1348-3f2a9c1d.md
2026-12-21T14:41Z proposal fix linux-permissions queued
```

**sessions/<file>.md** (template `learner/sessions/_template.md`):
```
# Session 2026-12-21 13:48 (3f2a9c1d)
summary: one line, <= 120 chars      <- hook copies this line into changelog
## Did
## Results
## Got wrong
## Next
```

---

## 3. Update flow (hooks)

```
 SessionStart ── load-context.sh ──> prints L1 snapshot; creates state/session-<sid8>.json;
   (all sources)                     tries `fromscratch state --json` (2s) -> state/my_state.json;
                                     reports pending.jsonl count and stale now.md
      |
 UserPromptSubmit ── mock-guard.sh ─> if state/mock.json says mode=no-ai: one-line reminder
      |                               (interviewer only; no answers, no code)
 PostToolUse(record_result) ── on-result.sh ─> changelog line; dirty += 1
 PostToolUse(propose_change) ── on-result.sh ─> changelog line
 PostToolUseFailure(record_result|propose_change) ── queue-offline.sh ─> pending.jsonl
      |
 Stop ── checkpoint.sh ─> if dirty>0 and no session note written since the last result,
      |                    and >= 20 min since last checkpoint: block ONCE with
      |                    "run /wrap-up". Never in job mode (FROMSCRATCH_JOB set) or
      |                    when stop_hook_active.
 SessionEnd ── session-end.sh (<= 1.5 s, no network) ─> if no note: write stub note from
                           state; append changelog "session end"; mark now.md stale.
```

Why Stop and not SessionEnd for the real write-up: SessionEnd hooks get a 1.5 s
budget and cannot talk to Claude, so a mechanical stub is all they can do. The
model-written summary has to happen while the session is alive: `/wrap-up`
(called by the learner, the tutor at natural ends, or the Stop nudge).

`mcp_tool` hooks are skipped at SessionStart on launch (no MCP client yet), so
the snapshot uses the local mirror + optional `fromscratch state` CLI call, and
TUTOR.md tells Claude to call `my_state` once at the start of real work.

### Job mode (website buttons)

`fromscratch agent` runs `claude -p` in the workspace for "Explain deeper",
"I'm stuck", "Make me a lab". It must set `FROMSCRATCH_JOB=<job-id>` and
`FROMSCRATCH_JOB_KIND=<kind>`. Hooks then: mark the snapshot as job mode, skip
the Stop nudge, and log one changelog line per job. `-p` never shows the trust
dialog, so project `permissions.allow` rules don't apply there: the agent passes
`--allowedTools` (read tools + read-only MCP tools) and `--permission-mode dontAsk`.
Hooks in settings files do run under `-p`. See `docs/requests/harness.md`.

### The coach: Claude Code runs the learner's path

Owner's decision (2026-12-22): no AI runs on our server. The learner's own Claude
Code does the work through the same job link; package `backend/internal/coach`.

```
/plan --job + prompt--> fromscratch agent --> claude -p (read-only tools)
  ^                                                |
  +-- checked, stored for this learner only <-- text with "@@@ name" blocks
```

| Job kind | What comes back | What the server does with it |
|---|---|---|
| `path-interview` | one question, or (after 5 to 8 answers) the plan | shows it; keeps only lesson ids that exist |
| `coach` | a note, a plan, maybe a topic | at most every 20 h, only if the learner allowed it and learned something |
| `write-lesson` | title, markdown, exercises | `content.BuildOwn` checks it; one repair try; then it is visible to that learner only |

Learners without Claude Code answer fixed questions (`coach/general.go`). A plan and
own lessons form the track `mine`, first on that learner's path
(`Library.WithOwn`, `game.Service.LibFor`). They never enter `content/`; the shared
library still changes only through proposals the owner approves.

### Workspace trust

Project `permissions.allow`, `env` and `.mcp.json` approval apply only after the
learner accepts Claude Code's trust dialog once (`claude` in the workspace).
`deny`/`ask` rules apply immediately. `fromscratch init` says so at the end.

### Hook scripts

Called as `bash "$CLAUDE_PROJECT_DIR"/.claude/hooks/<x>.sh` (exec bits are not
reliable on every filesystem). They need only bash + coreutils; JSON is read with
jq, else python3, else sed (flat fields only; the offline-queue cleanup then
needs jq or python3). Every hook exits 0: a hook bug must never stop a lesson.

---

## 4. Modes the tutor runs in

| Mode | Started by | Rules |
|---|---|---|
| learn | `/teach`, default | diagram first, then 3-6 short steps, then the learner does it |
| quiz | `/quiz-me` | one question at a time; no hints until they answer; record_result at end |
| lab | `/make-lab`, lesson lab | Claude designs/checks, learner types; checker decides pass |
| mock No-AI | `/mock-interview <round> no-ai` | interviewer subagent; timer; no hints, no code from Claude, no paste |
| mock AI-pair | `/mock-interview <round> ai-pair` | Claude pairs; rubric scores prompting, verifying, fixing, explaining |
| job | website button | headless, answer only, no questions back |

Every explanation (teach, explain-deeper, jobs) uses the owner's
**💡 Understand it simply** shape (`explain-simply` skill, docs/STYLE-EXPLAIN.md):
🏠 real-life picture, term mapping, options table, 🎬 full state trace, what-if line.
UI proposals follow the `ui-no-slop` skill.

Round types (from research, 2026-12): `dsa-oa`, `machine-coding`, `bug-squash`,
`integration`, `code-review`, `break-fix`, `incident`, `nalsd`, `scripting`,
`defend-project`, `behavioral`, `rapid-fire`. Rubrics live in the
`round-rubrics` skill (`learner-kit/claude/skills/round-rubrics/`).

---

## 5. Builder harness summary

| Piece | Path | Purpose |
|---|---|---|
| Rules | `CLAUDE.md` | architecture map, ownership, conventions, safety, "never tutor" |
| Settings | `.claude/settings.json` | permissions + hooks |
| Hooks | `.claude/hooks/` | gofmt after edits; build/test + content check on Stop; session banner |
| Commands | `.claude/commands/` | new-feature, migrate, review-proposals, add-track, content-check, ui-review, release |
| Agents | `.claude/agents/` | code-reviewer, content-reviewer, ui-tester, ui-reviewer |
| Checker | `.claude/scripts/content_check.py` | validates content/ against docs/CONTRACT.md, incl. the 💡 section |
| Slop check | `.claude/scripts/slop_check.py` | flags AI-slop UI patterns in ui/ (errors block) |
| Skills | `.claude/skills/lesson-writing`, `ui-design` | explanation style (docs/STYLE-EXPLAIN.md); no-AI-slop UI rule |
| UI review | `/ui-review` + `ui-reviewer` agent | screenshots 1280/390 px, PASS/REJECT before a UI change is proposed |
| Nested rules | `backend/`, `ui/`, `cli/`, `content/` `CLAUDE.md` | loaded on demand when the builder works in that folder (<= 40 lines each) |

## 6. Open items

See `docs/requests/harness.md` (asks to platform core) and the report in the
thread. Test plan: `docs/harness/TEST-CHECKLIST.md`.
