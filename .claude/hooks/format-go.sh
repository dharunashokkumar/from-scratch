#!/usr/bin/env bash
# PostToolUse (Edit|Write): gofmt edited .go files; flag magic files in learner-kit/.
# Always exits 0; feedback to Claude is a {"decision":"block"} JSON on stdout.
set -euo pipefail

command -v jq >/dev/null 2>&1 || exit 0
dir="${CLAUDE_PROJECT_DIR:-$(pwd)}"
input="$(cat || true)"
file="$(printf '%s' "$input" | jq -r '.tool_input.file_path // empty' 2>/dev/null || true)"
[ -n "$file" ] || exit 0

# Path relative to the project root (for learner-kit checks).
relpath="$file"
case "$file" in
  "$dir"/*) relpath="${file#"$dir"/}" ;;
esac
base="$(basename "$file")"

case "$relpath" in
  learner-kit/*)
    bad=""
    case "$relpath" in
      learner-kit/.claude/*|learner-kit/*/.claude/*) bad="it is inside a .claude/ folder" ;;
    esac
    if [ -z "$bad" ] && [ "$relpath" != "learner-kit/CLAUDE.md" ]; then
      case "$base" in
        CLAUDE.md|CLAUDE.local.md|AGENTS.md) bad="it is named ${base}" ;;
      esac
    fi
    if [ -n "$bad" ]; then
      reason="${relpath}: ${bad}. Claude Code auto-loads nested CLAUDE.md/AGENTS.md files and .claude/ folders, so tutor text stored like this leaks into the BUILDER session. Move it to the neutral name (learner-kit/TUTOR.md, learner-kit/claude/...) and delete this file; fromscratch init renames it in the learner workspace (docs/harness/DESIGN.md 1.1)."
      jq -n --arg r "$reason" '{decision: "block", reason: $r}'
      exit 0
    fi
    ;;
esac

case "$file" in
  *.go)
    if command -v gofmt >/dev/null 2>&1 && [ -f "$file" ]; then
      if ! out="$(gofmt -w "$file" 2>&1)"; then
        reason="gofmt failed on ${relpath}: $(printf '%s' "$out" | head -n 20)"
        jq -n --arg r "$reason" '{decision: "block", reason: $r}'
      fi
    fi
    ;;
esac
exit 0
