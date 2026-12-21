#!/usr/bin/env bash
# Stop: if results were recorded since the session note was last saved, block
# ONCE (rate-limited to every 20 min) and ask for /wrap-up. Never in job mode,
# never during an active mock, never when already continuing from a stop hook.
set -uo pipefail
. "${BASH_SOURCE[0]%/*}/lib.sh"
read_input
[ "$(json_get stop_hook_active)" = "true" ] && exit 0
SID="$(sid8)"; [ -n "$SID" ] || exit 0

if is_job; then
  if [ "$(counter_get "$SID" job_logged)" != "1" ]; then
    log_line "job ${FROMSCRATCH_JOB} ${FROMSCRATCH_JOB_KIND:-?} answered"
    counter_set "$SID" job_logged 1
  fi
  exit 0
fi

[ -f "$ST/mock.json" ] && exit 0
DIRTY="$(counter_get "$SID" dirty)"; [ "${DIRTY:-0}" -gt 0 ] 2>/dev/null || exit 0

NOTE="$(sed -n 's/.*"note":"\([^"]*\)".*/\1/p' "$ST/session-$SID.json" 2>/dev/null | head -n1)"
[ -n "$NOTE" ] || exit 0
LAST_RESULT="$(counter_get "$SID" last_result)"; LAST_RESULT="${LAST_RESULT:-0}"
if [ -f "$WS/$NOTE" ] && [ "$(mtime "$WS/$NOTE")" -ge "$LAST_RESULT" ]; then exit 0; fi

NOW="$(epoch)"; LAST_NUDGE="$(counter_get "$SID" last_nudge)"; LAST_NUDGE="${LAST_NUDGE:-0}"
[ $(( NOW - LAST_NUDGE )) -lt 1200 ] && exit 0
counter_set "$SID" last_nudge "$NOW"

printf '{"decision":"block","reason":"Checkpoint: %s result(s) recorded this session are not in a session note yet. If the learner is at a pause, run the /wrap-up steps now, briefly (note: %s). If you are mid-lesson, add one line saying you will save at the next pause and stop."}\n' "$DIRTY" "$NOTE"
exit 0
