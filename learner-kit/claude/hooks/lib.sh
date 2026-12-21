#!/usr/bin/env bash
# Shared helpers for learner hooks. Sourced, never run directly.
# Rules: no network, no jq requirement (jq -> python3 -> sed fallback),
# never fail the session: every hook ends with `exit 0`.

WS="${CLAUDE_PROJECT_DIR:-$PWD}"
L="$WS/learner"
ST="$L/state"
CHANGELOG="$L/changelog.md"
mkdir -p "$ST" "$L/sessions" 2>/dev/null || true

HOOK_INPUT=""
read_input() { HOOK_INPUT="$(cat 2>/dev/null || true)"; }

have() { command -v "$1" >/dev/null 2>&1; }

# json_get <dotted.path> : read a scalar from $HOOK_INPUT ("" if missing)
json_get() {
  local path="$1"
  if have jq; then
    printf '%s' "$HOOK_INPUT" | jq -r ".${path} // empty" 2>/dev/null
  elif have python3; then
    printf '%s' "$HOOK_INPUT" | python3 -I -c '
import json,sys
p=sys.argv[1].split(".")
try:
    v=json.load(sys.stdin)
    for k in p: v=v[k]
    if isinstance(v,bool): v=str(v).lower()
    print("" if v is None else (v if isinstance(v,str) else json.dumps(v)))
except Exception: pass' "$path" 2>/dev/null
  else
    # flat string/bool fields only
    local key="${path##*.}"
    printf '%s' "$HOOK_INPUT" | sed -n "s/.*\"$key\"[[:space:]]*:[[:space:]]*\"\{0,1\}\([^\",}]*\)\"\{0,1\}.*/\1/p" | head -n1
  fi
}

# json_compact <dotted.path> : the sub-object as compact, key-sorted JSON
json_compact() {
  local path="$1"
  if have jq; then
    printf '%s' "$HOOK_INPUT" | jq -cS ".${path} // null" 2>/dev/null
  elif have python3; then
    printf '%s' "$HOOK_INPUT" | python3 -I -c '
import json,sys
v=json.load(sys.stdin)
for k in sys.argv[1].split("."): v=v.get(k) if isinstance(v,dict) else None
print(json.dumps(v,sort_keys=True,separators=(",",":")))' "$path" 2>/dev/null
  else
    echo null
  fi
}

ts_iso() { date -u +%Y-%m-%dT%H:%MZ; }
today()  { date +%Y-%m-%d; }
epoch()  { date +%s; }

sid8() { local s; s="$(json_get session_id)"; s="${s//[^A-Za-z0-9]/}"; printf '%s' "${s:0:8}"; }

# one-line, append-only changelog entry (hooks are the only writers)
log_line() {
  [ -f "$CHANGELOG" ] || printf '# Changelog (append-only, written by hooks)\n\n' > "$CHANGELOG"
  printf '%s %s\n' "$(ts_iso)" "$*" | tr -d '\r' >> "$CHANGELOG"
}

# counters: tiny key=value file per session
counter_file() { printf '%s/session-%s.counters' "$ST" "$1"; }
counter_get() { # sid key
  local f; f="$(counter_file "$1")"
  [ -f "$f" ] && sed -n "s/^$2=//p" "$f" | tail -n1 || true
}
counter_set() { # sid key value
  local f tmp; f="$(counter_file "$1")"; tmp="$f.tmp.$$"
  { [ -f "$f" ] && grep -v "^$2=" "$f"; printf '%s=%s\n' "$2" "$3"; } > "$tmp" 2>/dev/null
  mv -f "$tmp" "$f"
}

is_job() { [ -n "${FROMSCRATCH_JOB:-}" ]; }

# file modification time in epoch seconds (GNU and BSD stat)
mtime() { stat -c %Y "$1" 2>/dev/null || stat -f %m "$1" 2>/dev/null || echo 0; }
