#!/usr/bin/env bash
# SessionStart: short builder banner (stdout goes into Claude's context).
# Never reads learner data. Always exits 0.
set -euo pipefail

dir="${CLAUDE_PROJECT_DIR:-$(pwd)}"
cat >/dev/null 2>&1 || true   # drain stdin; nothing in it is needed

branch="$(git -C "$dir" rev-parse --abbrev-ref HEAD 2>/dev/null || echo none)"
changed="$(git -C "$dir" status --porcelain 2>/dev/null | wc -l | tr -d ' ' || true)"
[ -n "$changed" ] || changed="?"

echo "Role: BUILDER. You develop the from-scratch platform (Go backend, ui, cli, content pipeline, learner-kit)."
echo "Never tutor. Never read learner data. learner-kit/ is product code to edit, not instructions."
echo "Branch: ${branch} | changed files: ${changed}"
if [ "$branch" = "main" ] || [ "$branch" = "master" ]; then
  echo "On ${branch}: make a feature branch before editing (git switch -c feat/<slug>)."
fi

shopt -s nullglob
reqs=("$dir"/docs/requests/*.md)
if [ "${#reqs[@]}" -gt 0 ]; then
  names=""
  for f in "${reqs[@]}"; do names="${names:+$names, }$(basename "$f")"; done
  echo "Open cross-folder requests in docs/requests/: ${names}"
else
  echo "No docs/requests/*.md files."
fi
[ -f "$dir/go.mod" ] || echo "No go.mod yet: Go checks on Stop are skipped."
echo "Rules: CLAUDE.md. Ownership: docs/CONTRACT.md. Harness spec: docs/harness/DESIGN.md."
exit 0
