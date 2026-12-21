---
description: Screenshot changed pages (desktop + mobile), run the AI-slop checker, and get a PASS/REJECT from the ui-reviewer subagent before any UI change is proposed or merged
argument-hint: "[page paths, e.g. /lessons/linux-permissions /dashboard]  (default: pages for changed ui/ files)"
allowed-tools: Read Grep Glob Bash(git status*) Bash(git diff*) Bash(python3 .claude/scripts/*) Bash(curl *) Bash(mkdir -p .claude/.state/*)
---

# /ui-review $ARGUMENTS

Standing rule: no AI slop (`ui-design` skill, `docs/requests/ui-design.md`).

1. **What changed**: `git status --porcelain ui/ backend/` and `git diff --stat`.
   Map changed templates/handlers to page paths (read the router). Add
   `$ARGUMENTS` paths. If nothing under ui/ changed and no paths were given, say so and stop.
2. **Linter**: `python3 .claude/scripts/slop_check.py --changed`. Errors must be
   fixed before screenshots are worth taking.
3. **Server**: if the app is not running on localhost, start it the way
   `ui-tester` does (Makefile `run` target, else `go run ./backend/cmd/...`) in the
   background, wait for `curl -fsS localhost:<port>/healthz` (or `/`). Use a local
   DB only. Stop what you started at the end.
4. **Screenshots** to `.claude/.state/shots/<page-slug>-{desktop,mobile}.png`:
   use the first browser found: `chromium`, `chromium-browser`, `google-chrome`,
   `google-chrome-stable`, or macOS `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`:
   ```
   <browser> --headless=new --disable-gpu --hide-scrollbars \
     --window-size=1280,900 --screenshot=<file> http://localhost:<port><path>
   <browser> ... --window-size=390,844 ...
   ```
   Ask before running a browser command (it is not pre-approved). If none is
   installed, ask the owner whether to install one or to paste screenshots; do
   not install anything yourself.
5. **Review**: call the `ui-reviewer` subagent with the screenshot paths, the
   changed files and the linter output.
6. **Report**:
   ```
   page          desktop  mobile  verdict  top fix
   /lessons/...  ok       ok      PASS     -
   ```
   On REJECT: fix, then run `/ui-review` again. A UI change is not proposed,
   committed for review or merged while any page is REJECT.
