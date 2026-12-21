#!/usr/bin/env bash
# Stop: build/vet/test Go and check content when the working tree changed since
# the last green check. Failure => {"decision":"block"} so Claude fixes or explains.
# Same failing tree is reported once, not on every turn. Always exits 0.
set -euo pipefail

command -v jq >/dev/null 2>&1 || exit 0
dir="${CLAUDE_PROJECT_DIR:-$(pwd)}"
input="$(cat || true)"
active="$(printf '%s' "$input" | jq -r '.stop_hook_active // false' 2>/dev/null || echo false)"
[ "$active" = "true" ] && exit 0

cd "$dir" || exit 0
state="$dir/.claude/.state"
mkdir -p "$state" 2>/dev/null || exit 0
[ -f "$state/.gitignore" ] || printf '*\n' >"$state/.gitignore" 2>/dev/null || true

sha() { if command -v sha1sum >/dev/null 2>&1; then sha1sum | cut -d' ' -f1; else shasum | cut -d' ' -f1; fi; }

if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  if git rev-parse --verify -q HEAD >/dev/null 2>&1; then
    diff="$(git diff HEAD 2>/dev/null || true)"
    names="$(git diff HEAD --name-only 2>/dev/null || true)"
  else
    diff="$(git diff 2>/dev/null; git diff --cached 2>/dev/null || true)"
    names="$(git diff --name-only 2>/dev/null; git diff --cached --name-only 2>/dev/null || true)"
  fi
  untracked="$(git ls-files --others --exclude-standard 2>/dev/null | grep -v '^\.claude/\.state/' || true)"
  untracked_hash=""
  if [ -n "$untracked" ]; then
    untracked_hash="$(printf '%s\n' "$untracked" | git hash-object --stdin-paths 2>/dev/null || true)"
  fi
  fp="$(printf '%s\n--\n%s\n--\n%s\n' "$diff" "$untracked" "$untracked_hash" | sha)"
  changed="$(printf '%s\n%s\n' "$names" "$untracked" | sed '/^$/d' | sort -u)"
else
  # Not a git checkout: fingerprint by file size + mtime, treat everything as changed.
  changed="$(find backend cli ui content go.mod go.sum -type f 2>/dev/null | sort || true)"
  fp="$(find backend cli ui content go.mod go.sum -type f -printf '%P %s %T@\n' 2>/dev/null | sort | sha || true)"
fi

[ -n "$changed" ] || { printf '%s\n' "$fp" >"$state/last-check"; exit 0; }
[ -f "$state/last-check" ] && [ "$(cat "$state/last-check")" = "$fp" ] && exit 0
[ -f "$state/last-fail" ] && [ "$(cat "$state/last-fail")" = "$fp" ] && exit 0

to() { # to <seconds> cmd...: run with a timeout when one is available
  local s="$1"; shift
  if command -v timeout >/dev/null 2>&1; then timeout "$s" "$@"
  elif command -v gtimeout >/dev/null 2>&1; then gtimeout "$s" "$@"
  else "$@"; fi
}

fail=""
if [ -f go.mod ] && command -v go >/dev/null 2>&1 \
   && grep -Eq '(\.go$|^go\.(mod|sum)$)' <<<"$changed"; then
  if ! out="$(to 240 bash -c 'set -e
      echo "== go build ./..."; go build ./...
      echo "== go vet ./...";   go vet ./...
      echo "== go test -short ./..."; go test -short ./...' 2>&1)"; then
    fail="$(printf '%s\n' "$out" | grep -v '^ok ' | head -n 40)"
  fi
fi
if [ -z "$fail" ] && command -v python3 >/dev/null 2>&1 \
   && [ -f .claude/scripts/content_check.py ] \
   && grep -q '^content/' <<<"$changed"; then
  if ! out="$(to 50 python3 .claude/scripts/content_check.py --changed 2>&1)"; then
    fail="== content check
$(printf '%s\n' "$out" | grep -v ': warning: ' | head -n 40)"
  fi
fi

if [ -z "$fail" ] && command -v python3 >/dev/null 2>&1 \
   && [ -f .claude/scripts/slop_check.py ] \
   && grep -q '^ui/' <<<"$changed"; then
  if ! out="$(to 30 python3 .claude/scripts/slop_check.py --changed 2>&1)"; then
    fail="== AI-slop check (ui-design skill)
$(printf '%s\n' "$out" | grep -v ': warn: ' | head -n 30)"
  fi
fi

if [ -n "$fail" ]; then
  printf '%s\n' "$fp" >"$state/last-fail"
  jq -n --arg r "Stop checks failed (this tree is reported once):
${fail}
Fix it, or tell the owner why not." '{decision: "block", reason: $r}'
  exit 0
fi
printf '%s\n' "$fp" >"$state/last-check"
rm -f "$state/last-fail"
exit 0
