#!/usr/bin/env bash
# UserPromptSubmit: while a mock is active, remind the tutor of the mode rules.
# One or two lines only (runs on every prompt).
set -uo pipefail
. "${BASH_SOURCE[0]%/*}/lib.sh"
read_input
M="$ST/mock.json"
[ -f "$M" ] || exit 0
MODE="$(sed -n 's/.*"mode"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$M" | head -n1)"
ROUND="$(sed -n 's/.*"round"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$M" | head -n1)"
START="$(sed -n 's/.*"started"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$M" | head -n1)"
case "$MODE" in
  no-ai)
    echo "[mock-guard] No-AI mock active (${ROUND:-?}, started ${START:-?}): interviewer only; no hints, no code, no fixing their work. Clarify, follow up, keep time, log the transcript." ;;
  ai-pair)
    echo "[mock-guard] AI-pair mock active (${ROUND:-?}, started ${START:-?}): act as a normal coding assistant, never hand over the full solution, and log how they break down, prompt, verify and fix." ;;
esac
exit 0
