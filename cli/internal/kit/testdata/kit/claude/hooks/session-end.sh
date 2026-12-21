#!/usr/bin/env bash
# SessionEnd: must finish fast (budget set to 3 s in settings), no network.
# Writes a stub note if the session recorded results but never ran /wrap-up.
set -uo pipefail
. "${BASH_SOURCE[0]%/*}/lib.sh"
read_input
SID="$(sid8)"; [ -n "$SID" ] || exit 0
SJ="$ST/session-$SID.json"; [ -f "$SJ" ] || exit 0
is_job && { rm -f "$(counter_file "$SID")" "$SJ"; exit 0; }

NOTE="$(sed -n 's/.*"note":"\([^"]*\)".*/\1/p' "$SJ" | head -n1)"
STARTED="$(sed -n 's/.*"started":"\([^"]*\)".*/\1/p' "$SJ" | head -n1)"
DIRTY="$(counter_get "$SID" dirty)"; DIRTY="${DIRTY:-0}"
REASON="$(json_get reason)"

if [ -n "$NOTE" ] && [ -f "$WS/$NOTE" ]; then
  SUM="$(grep -m1 '^summary:' "$WS/$NOTE" | cut -c10- | head -c 120)"
  log_line "session $SID end (${REASON:-?}): \"${SUM:-no summary}\" -> $NOTE"
  rm -f "$ST/now-stale"
elif [ "$DIRTY" -gt 0 ] 2>/dev/null && [ -n "$NOTE" ]; then
  {
    printf '# Session %s (%s)\n' "${STARTED:-?}" "$SID"
    printf 'summary: (auto) ended without /wrap-up; %s result(s) recorded\n\n' "$DIRTY"
    printf '## Did\n- not written (session ended before /wrap-up)\n\n## Results\n'
    awk -v s="${STARTED:-0}" '$1 >= s && $2 == "result"' "$CHANGELOG" 2>/dev/null | cut -d' ' -f2- | sed 's/^/- /' | head -n 20
    printf '\n## Got wrong\n- unknown\n\n## Next\n- refresh now.md at the start of the next session\n'
  } > "$WS/$NOTE"
  touch "$ST/now-stale"
  log_line "session $SID end (${REASON:-?}, no wrap-up): stub -> $NOTE"
else
  # nothing recorded: leave no trace beyond state cleanup
  rm -f "$SJ"
fi
rm -f "$(counter_file "$SID")"
# prune old session state (> 30 days)
find "$ST" -maxdepth 1 -name 'session-*.json' -mtime +30 -delete 2>/dev/null || true
exit 0
