#!/usr/bin/env bash
# SessionStart (startup|resume|clear|compact|fork): print the L1 learner snapshot.
# Plain stdout is added to Claude's context. Hard cap: 6000 chars.
set -uo pipefail
. "${BASH_SOURCE[0]%/*}/lib.sh"
read_input

SOURCE="$(json_get source)"; SOURCE="${SOURCE:-startup}"
SID="$(sid8)"; [ -n "$SID" ] || SID="nosid000"
SESSION_JSON="$ST/session-$SID.json"

# 1. session state (keep the note path across resume/compact/clear)
if [ ! -f "$SESSION_JSON" ]; then
  NOTE="learner/sessions/$(date +%Y-%m-%d-%H%M)-$SID.md"
  printf '{"sid":"%s","started":"%s","note":"%s","source":"%s","job":"%s"}\n' \
    "$SID" "$(ts_iso)" "$NOTE" "$SOURCE" "${FROMSCRATCH_JOB:-}" > "$SESSION_JSON"
  counter_set "$SID" dirty 0
  counter_set "$SID" last_result 0
  counter_set "$SID" last_nudge 0
  counter_set "$SID" started "$(epoch)"
else
  NOTE="$(sed -n 's/.*"note":"\([^"]*\)".*/\1/p' "$SESSION_JSON" | head -n1)"
fi

# 2. optional server snapshot through the CLI (2-3 s max, never blocks the session)
SYNC="server snapshot: not fetched (fromscratch CLI not found); call my_state once"
if have fromscratch && [ "$SOURCE" = "startup" ]; then
  TO=""; have timeout && TO="timeout 3"
  if $TO fromscratch state --json > "$ST/my_state.json.tmp" 2>/dev/null && [ -s "$ST/my_state.json.tmp" ]; then
    mv -f "$ST/my_state.json.tmp" "$ST/my_state.json"
    SYNC="server snapshot: refreshed to learner/state/my_state.json"
  else
    rm -f "$ST/my_state.json.tmp"
    SYNC="server snapshot: fetch failed (offline?); call my_state when online"
  fi
fi
PENDING=0; [ -s "$ST/pending.jsonl" ] && PENDING="$(grep -c . "$ST/pending.jsonl" 2>/dev/null || echo 0)"

section() { printf '\n### %s\n' "$1"; }
cap() { head -c "$1"; }

{
  printf '## Learner snapshot (from-scratch, L1)\n'
  printf 'date: %s | session: %s | start: %s\n' "$(today)" "$SID" "$SOURCE"
  printf "This session's note: %s\n" "$NOTE"
  if is_job; then
    printf 'JOB MODE: id=%s kind=%s. Headless request from the website: answer it in the format it asks for, no /wrap-up.\n' \
      "${FROMSCRATCH_JOB}" "${FROMSCRATCH_JOB_KIND:-unknown}"
  fi

  section "now.md"
  if [ -f "$L/now.md" ]; then head -n 40 "$L/now.md" | cap 2200
  else echo "(missing: ask the learner for track, goal and deadline, then write learner/now.md)"; fi

  TRACK="$( [ -f "$L/now.md" ] && sed -n 's/^track:[[:space:]]*\([A-Za-z0-9_-]*\).*/\1/p' "$L/now.md" | head -n1 )"
  section "Gaps (level <= 2 on ${TRACK:-all tracks}, and due rechecks)"
  if [ -f "$L/skills-map.yaml" ]; then
    awk -v track="${TRACK:-}" -v today="$(today)" '
      function flush() {
        if (id != "") {
          due = (nc != "" && nc != "null" && nc <= today)
          if ((lvl != "" && lvl <= 2 && (track == "" || tr == track)) || due)
            printf "- %s: level %s%s%s\n", id, lvl, (tr != "" ? " (" tr ")" : ""), (due ? ", recheck due " nc : "")
        }
        id=""; lvl=""; tr=""; nc=""
      }
      /^skills:/ { insk=1; next }
      insk && /^[^ #]/ { flush(); insk=0 }
      insk && /^  [A-Za-z0-9_.-]+:[[:space:]]*$/ { flush(); id=$1; sub(/:$/,"",id); next }
      insk && /^    level:/ { lvl=$2 }
      insk && /^    track:/ { tr=$2 }
      insk && /^    next_check:/ { nc=$2 }
      END { flush() }' "$L/skills-map.yaml" | head -n 8
    echo "(full map: learner/skills-map.yaml; read entries by skill id when needed)"
  else
    echo "(no skills map yet)"
  fi

  section "Preferences"
  if [ -f "$L/profile/preferences.md" ]; then
    P="$(grep -E '^[[:space:]]*- ' "$L/profile/preferences.md" | grep -v -- '- (' | head -n 12 | cap 900)"
    if [ -n "$P" ]; then printf '%s\n' "$P"; else echo "(none recorded yet: ask how they like to learn, then fill learner/profile/preferences.md)"; fi
  else echo "(none recorded yet)"; fi

  section "Last session"
  LAST=""
  for f in "$L"/sessions/[0-9][0-9][0-9][0-9]-*.md; do
    [ -f "$f" ] || continue
    case "$f" in *"-$SID.md") continue ;; esac
    LAST="${f##*/}"   # glob expands in sorted order, so the last one wins
  done
  if [ -n "$LAST" ]; then
    printf 'file: learner/sessions/%s\n' "$LAST"
    grep -m1 '^summary:' "$L/sessions/$LAST" || true
    awk '/^## Next/{f=1;next} /^## /{f=0} f && NF' "$L/sessions/$LAST" | head -n 4
  else echo "(first session)"; fi

  section "Sync and housekeeping"
  echo "$SYNC"
  [ "$PENDING" != "0" ] && echo "offline queue: $PENDING MCP call(s) in learner/state/pending.jsonl; /wrap-up retries them"
  if [ -f "$ST/now-stale" ]; then echo "now.md is stale (last session ended without /wrap-up): refresh it early"; fi
  if [ -f "$L/now.md" ]; then
    AGE=$(( ( $(epoch) - $(mtime "$L/now.md") ) / 86400 ))
    [ "$AGE" -ge 7 ] && echo "now.md not updated for $AGE days: confirm the goal before teaching"
  fi

  if [ -f "$ST/mock.json" ]; then
    section "Active mock"
    head -c 300 "$ST/mock.json"; echo
    echo "A mock was in progress. Ask: resume or abandon (see /mock-interview)."
  fi
  if [ "$SOURCE" = "compact" ]; then
    echo; echo "Context was compacted. Re-read the active mock transcript in mocks/ if a mock is running."
  fi
} | head -c 6000

exit 0
