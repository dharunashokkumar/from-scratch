#!/usr/bin/env bash
# Static + simulated checks for both Claude Code harnesses.
# Usage: bash docs/harness/verify.sh [repo-root]
# Needs: bash, python3 (+ PyYAML for YAML checks), jq optional. No network.
set -uo pipefail
ROOT="$(cd "${1:-$(dirname "${BASH_SOURCE[0]}")/../..}" && pwd)"
K="$ROOT/learner-kit"
FAIL=0
ok()   { printf '  ok   %s\n' "$*"; }
bad()  { printf '  FAIL %s\n' "$*"; FAIL=$((FAIL+1)); }
step() { printf '\n== %s\n' "$*"; }

step "1. JSON files parse"
for f in "$ROOT/.claude/settings.json" "$K/claude/settings.json" "$ROOT/docs/harness/schemas/skills-map.schema.json"; do
  python3 -I -c 'import json,sys; json.load(open(sys.argv[1]))' "$f" 2>/dev/null && ok "${f#$ROOT/}" || bad "${f#$ROOT/} is not valid JSON"
done
R="$(sed -e 's#{{SERVER_URL}}#https://example.test/mcp#' -e 's#{{TOKEN}}#t0k#' "$K/mcp.json.tmpl")"
printf '%s' "$R" | python3 -I -c 'import json,sys; d=json.load(sys.stdin); s=d["mcpServers"]["fromscratch"]; assert s["type"]=="http" and s["url"] and "Authorization" in s["headers"]' 2>/dev/null \
  && ok "mcp.json.tmpl renders to valid .mcp.json (server key fromscratch, type http)" || bad "mcp.json.tmpl"

step "2. YAML + frontmatter (both harnesses)"
python3 -I - "$ROOT" <<'PY' || FAIL=$((FAIL+1))
import os, re, sys, json
root = sys.argv[1]; k = os.path.join(root, "learner-kit")
try:
    import yaml
except ImportError:
    print("  skip PyYAML not installed"); sys.exit(0)
bad = 0
def fail(m):
    global bad; bad += 1; print("  FAIL", m)
for p in ["manifest.yaml", "learner/skills-map.yaml"]:
    try: yaml.safe_load(open(os.path.join(k, p))); print("  ok  ", "learner-kit/" + p)
    except Exception as e: fail(f"learner-kit/{p}: {e}")
valid_tools = {"Read","Grep","Glob","Write","Edit","Bash","WebFetch","WebSearch","NotebookEdit","Agent","Skill","TodoWrite"}
mcp_ok = {f"mcp__fromscratch__{t}" for t in ["my_state","my_history","record_result","get_lesson","search_lessons","propose_change"]}
def fm(path):
    t = open(path).read()
    m = re.match(r"^---\n(.*?)\n---\n", t, re.S)
    if not m: raise ValueError("no frontmatter")
    return yaml.safe_load(m.group(1)) or {}, t[m.end():]
skill_names = set()
for base in [os.path.join(root, ".claude"), os.path.join(k, "claude")]:
    sk = os.path.join(base, "skills")
    if os.path.isdir(sk):
        for d in os.listdir(sk):
            if os.path.isfile(os.path.join(sk, d, "SKILL.md")): skill_names.add(d)
for base, label in [(os.path.join(root, ".claude"), ".claude"), (os.path.join(k, "claude"), "learner-kit/claude")]:
    for kind in ["commands", "agents", "skills"]:
        d = os.path.join(base, kind)
        if not os.path.isdir(d): continue
        for dirpath, _, files in os.walk(d):
            for f in files:
                if not f.endswith(".md") or (kind == "skills" and f != "SKILL.md"): continue
                p = os.path.join(dirpath, f); rel = os.path.relpath(p, root)
                try: meta, body = fm(p)
                except Exception as e: fail(f"{rel}: {e}"); continue
                if not meta.get("description"): fail(f"{rel}: no description")
                if kind == "agents":
                    if not meta.get("name"): fail(f"{rel}: agent without name")
                    tools = meta.get("tools", "")
                    tools = tools if isinstance(tools, list) else [x.strip() for x in str(tools).split(",") if x.strip()]
                    for t in tools:
                        if t not in valid_tools and t not in mcp_ok: fail(f"{rel}: unknown tool {t}")
                    for s in meta.get("skills") or []:
                        if s not in skill_names: fail(f"{rel}: skill {s} not found")
                if label.startswith("learner") and "mcp__" in body:
                    for t in set(re.findall(r"mcp__fromscratch__\w+", body)):
                        if t not in mcp_ok: fail(f"{rel}: unknown MCP tool {t}")
print(f"  {'ok  ' if not bad else 'FAIL'} frontmatter checked ({bad} problem(s))")
sys.exit(1 if bad else 0)
PY

step "3. Hook scripts: syntax (and shellcheck if installed)"
for f in "$ROOT"/.claude/hooks/*.sh "$K"/claude/hooks/*.sh "$ROOT/docs/harness/verify.sh"; do
  bash -n "$f" && ok "bash -n ${f#$ROOT/}" || bad "bash -n ${f#$ROOT/}"
done
if command -v shellcheck >/dev/null; then
  shellcheck -S warning -x "$ROOT"/.claude/hooks/*.sh "$K"/claude/hooks/*.sh && ok "shellcheck" || bad "shellcheck warnings"
else echo "  skip shellcheck not installed"; fi

step "4. Role walls"
MAGIC="$(find "$K" \( -name CLAUDE.local.md -o -name AGENTS.md -o -name .claude -o \( -name CLAUDE.md ! -path "$K/CLAUDE.md" \) \) 2>/dev/null)"
[ -z "$MAGIC" ] && ok "no auto-loaded names inside learner-kit (besides guard)" || bad "magic files in learner-kit: $MAGIC"
grep -q 'mcp__fromscratch' "$ROOT/.claude/settings.json" && grep -q '"deny"' "$ROOT/.claude/settings.json" && ok "builder denies learner MCP" || bad "builder settings do not deny mcp__fromscratch"
grep -qi 'never tutor\|You never tutor' "$ROOT/CLAUDE.md" && ok "builder CLAUDE.md says never tutor" || bad "builder CLAUDE.md lacks never-tutor rule"
grep -q 'Edit(/.claude/\*\*)' "$K/claude/settings.json" && ok "tutor cannot edit its own harness" || bad "learner settings allow editing .claude"

step "5. Budgets"
n=$(wc -l < "$K/TUTOR.md"); [ "$n" -le 180 ] && ok "TUTOR.md $n lines (<= 180)" || bad "TUTOR.md $n lines (> 180)"
n=$(wc -l < "$ROOT/CLAUDE.md"); [ "$n" -le 200 ] && ok "CLAUDE.md $n lines (<= 200)" || bad "CLAUDE.md $n lines"
n=$(wc -l < "$K/learner/now.md"); [ "$n" -le 40 ] && ok "seed now.md $n lines (<= 40)" || bad "seed now.md too long"

step "6. Learner hook lifecycle (simulated workspace)"
W="$(mktemp -d)"; trap 'rm -rf "$W"' EXIT
cp "$K/TUTOR.md" "$W/CLAUDE.md"; cp -R "$K/claude" "$W/.claude"; cp -R "$K/learner" "$W/learner"; mkdir -p "$W/labs" "$W/mocks"
H="$W/.claude/hooks"; export CLAUDE_PROJECT_DIR="$W"; SID="abcd1234-test"
OUT="$(printf '{"session_id":"%s","source":"startup"}' "$SID" | bash "$H/load-context.sh")"
[ "${#OUT}" -le 6000 ] && ok "snapshot ${#OUT} chars (<= 6000)" || bad "snapshot too big (${#OUT})"
grep -q "This session's note: learner/sessions/" <<<"$OUT" && ok "snapshot names the session note" || bad "no note path in snapshot"
printf '{"session_id":"%s","tool_name":"mcp__fromscratch__record_result","tool_input":{"lesson_id":"l1","kind":"quiz","score":80}}' "$SID" | bash "$H/on-result.sh"
grep -q 'result quiz l1 score=80' "$W/learner/changelog.md" && ok "PostToolUse logs result" || bad "result not logged"
printf '{"session_id":"%s","tool_name":"mcp__fromscratch__record_result","tool_input":{"lesson_id":"l2","kind":"lab","score":40},"error":"offline"}' "$SID" | bash "$H/queue-offline.sh" >/dev/null
[ -s "$W/learner/state/pending.jsonl" ] && ok "failure queued" || bad "failure not queued"
S="$(printf '{"session_id":"%s","stop_hook_active":false}' "$SID" | bash "$H/checkpoint.sh")"
grep -q '"decision":"block"' <<<"$S" && ok "Stop nudges /wrap-up once" || bad "Stop did not nudge"
S2="$(printf '{"session_id":"%s","stop_hook_active":false}' "$SID" | bash "$H/checkpoint.sh")"
[ -z "$S2" ] && ok "Stop nudge is rate-limited" || bad "Stop nudged twice"
S3="$(printf '{"session_id":"%s","stop_hook_active":true}' "$SID" | bash "$H/checkpoint.sh")"
[ -z "$S3" ] && ok "Stop respects stop_hook_active" || bad "Stop ignores stop_hook_active"
printf '{"session_id":"%s","tool_name":"mcp__fromscratch__record_result","tool_input":{"score":40,"kind":"lab","lesson_id":"l2"}}' "$SID" | bash "$H/on-result.sh"
[ ! -s "$W/learner/state/pending.jsonl" ] && ok "successful retry clears the queue" || bad "queue not cleared"
printf '{"round":"nalsd","mode":"no-ai","started":"2026-01-01T00:00:00Z"}' > "$W/learner/state/mock.json"
G="$(printf '{"session_id":"%s","prompt":"x"}' "$SID" | bash "$H/mock-guard.sh")"
grep -q 'No-AI mock active' <<<"$G" && ok "mock guard reminds in No-AI" || bad "mock guard silent"
rm -f "$W/learner/state/mock.json"
J="$(FROMSCRATCH_JOB=j1 bash -c "printf '{\"session_id\":\"%s\",\"stop_hook_active\":false}' $SID | bash '$H/checkpoint.sh'")"
[ -z "$J" ] && ok "job mode never nudges" || bad "job mode nudged"
printf '{"session_id":"%s","reason":"other"}' "$SID" | bash "$H/session-end.sh"
ls "$W"/learner/sessions/*-abcd1234.md >/dev/null 2>&1 && ok "SessionEnd wrote stub note" || bad "no stub note"
[ -f "$W/learner/state/now-stale" ] && ok "now.md marked stale" || bad "now.md not marked stale"
OUT2="$(printf '{"session_id":"eeee5555","source":"startup"}' | bash "$H/load-context.sh")"
grep -q 'now.md is stale' <<<"$OUT2" && ok "next snapshot asks to refresh now.md" || bad "stale flag not shown"

step "7. Builder hooks smoke"
B="$(printf '{"session_id":"b","source":"startup"}' | CLAUDE_PROJECT_DIR="$ROOT" bash "$ROOT/.claude/hooks/session-banner.sh" 2>/dev/null)"
grep -qi 'builder' <<<"$B" && ok "builder banner says BUILDER" || bad "builder banner"
printf '{"tool_name":"Edit","tool_input":{"file_path":"%s/README.md"}}' "$ROOT" | CLAUDE_PROJECT_DIR="$ROOT" bash "$ROOT/.claude/hooks/format-go.sh" >/dev/null && ok "format-go ignores non-Go files" || bad "format-go"

printf '\n%s\n' "$( [ "$FAIL" -eq 0 ] && echo 'ALL CHECKS PASSED' || echo "$FAIL CHECK(S) FAILED")"
exit $(( FAIL > 0 ))
