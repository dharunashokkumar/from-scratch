#!/usr/bin/env bash
# PostToolUse (record_result | propose_change): append a changelog line,
# mark the session dirty, and drop the same call from the offline queue.
set -uo pipefail
. "${BASH_SOURCE[0]%/*}/lib.sh"
read_input
TOOL="$(json_get tool_name)"
SID="$(sid8)"; [ -n "$SID" ] || SID="nosid000"
case "$TOOL" in
  *__record_result)
    KIND="$(json_get tool_input.kind)"; LID="$(json_get tool_input.lesson_id)"; SCORE="$(json_get tool_input.score)"
    log_line "result ${KIND:-?} ${LID:-?} score=${SCORE:-?}${FROMSCRATCH_JOB:+ job=$FROMSCRATCH_JOB}"
    D="$(counter_get "$SID" dirty)"; counter_set "$SID" dirty $(( ${D:-0} + 1 ))
    counter_set "$SID" last_result "$(epoch)"
    ;;
  *__propose_change)
    KIND="$(json_get tool_input.kind)"; TGT="$(json_get tool_input.target)"
    log_line "proposal ${KIND:-?} ${TGT:-?} sent"
    ;;
  *) exit 0 ;;
esac
# remove a matching queued copy (retry succeeded)
Q="$ST/pending.jsonl"
if [ -s "$Q" ]; then
  IN="$(json_compact tool_input)"
  if have jq; then
    jq -c --argjson want "$IN" --arg tool "$TOOL" 'select((.input == $want and .tool == $tool) | not)' "$Q" > "$Q.tmp" 2>/dev/null \
      && mv -f "$Q.tmp" "$Q" || rm -f "$Q.tmp"
  elif have python3; then
    python3 -I - "$Q" "$TOOL" "$IN" <<'PY' 2>/dev/null || true
import json,sys
q,tool,want=sys.argv[1],sys.argv[2],json.loads(sys.argv[3])
keep=[]
for line in open(q):
    try:
        r=json.loads(line)
        if r.get("tool")==tool and r.get("input")==want: continue
    except Exception: pass
    keep.append(line)
open(q,"w").writelines(keep)
PY
  fi
  [ -s "$Q" ] || rm -f "$Q"
fi
exit 0
