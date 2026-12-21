#!/usr/bin/env bash
# PostToolUseFailure (record_result | propose_change): keep the call so
# /wrap-up can retry it. Interrupts are not queued.
set -uo pipefail
. "${BASH_SOURCE[0]%/*}/lib.sh"
read_input
TOOL="$(json_get tool_name)"
[ "$(json_get is_interrupt)" = "true" ] && exit 0
case "$TOOL" in *__record_result|*__propose_change) ;; *) exit 0 ;; esac
IN="$(json_compact tool_input)"
ERR="$(json_get error | head -c 200 | tr '\n"\\' '   ')"
printf '{"ts":"%s","tool":"%s","input":%s,"error":"%s"}\n' "$(ts_iso)" "$TOOL" "${IN:-null}" "$ERR" >> "$ST/pending.jsonl"
log_line "queued ${TOOL##*__} (offline: ${ERR:0:60})"
printf '%s\n' '{"hookSpecificOutput":{"hookEventName":"PostToolUseFailure","additionalContext":"The platform call failed and was saved to learner/state/pending.jsonl. /wrap-up retries it. Carry on with the lesson; do not retry now."}}'
exit 0
