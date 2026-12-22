#!/bin/bash
# Usage: bash run_session.sh sessions/NN-<lesson-id>.txt
# Replays the commands a lesson shows, in a throwaway home under /tmp/cicd-track, and prints the real
# transcript. Dates are fixed, so commit hashes are reproducible.
#   % command      runs silently (story setup)
#   %file PATH     writes the following lines, up to %end, into PATH (%exe PATH: also makes it executable)
#   # text         section title
# Everything else is a shown command. $? of the command before is kept.
set +e
f=$(realpath -e "$1") || exit 2; failed=0; base=${TMPB:-/tmp/cicd-track}; id=$(basename "$f" .txt)
case $id in ""|.*) echo "bad session name: $1"; exit 2;; esac
rm -rf "$base/$id"; mkdir -p "$base/$id/home/ravi"; export HOME="$base/$id/home/ravi"; ROOT="$base/$id"
export GIT_DISCOVERY_ACROSS_FILESYSTEM=1 GIT_CONFIG_NOSYSTEM=1 LC_ALL=C.UTF-8 TZ=Asia/Kolkata GIT_PAGER=cat PAGER=cat GIT_EDITOR=true PYTHONDONTWRITEBYTECODE=1
unset MAKELEVEL MAKEFLAGS $(env | grep -oE "^GIT_(AUTHOR|COMMITTER)_(NAME|EMAIL)|^GIT_(DIR|WORK_TREE|INDEX_FILE|CONFIG_[A-Z0-9_]+)" | grep -v "^GIT_CONFIG_NOSYSTEM$")
T=1796099400; rc=0; pids=()
git config --global user.name "Ravi Kumar"; git config --global user.email ravi@example.com
git config --global init.defaultBranch main; git config --global advice.detachedHead false
tick(){ T=$((T+300)); export GIT_AUTHOR_DATE="$T +0530" GIT_COMMITTER_DATE="$T +0530"; }
c(){ tick; git add -A; git commit -q -m "$1"; }
bg(){ "$@" >/dev/null 2>&1 </dev/null & pids+=($!); }
trap '[ ${#pids[@]} = 0 ] || kill "${pids[@]}" 2>/dev/null' EXIT
cd ~
while IFS= read -r line || [ -n "$line" ]; do
  case $line in
   '') echo;;
   '#'*) echo "$line";;
   '%file '*|'%exe '*) p=$(eval "echo ${line#* }"); mkdir -p "$(dirname "$p")"; : > "$p"
      while IFS= read -r l && [ "$l" != "%end" ]; do printf '%s\n' "$l" >> "$p"; done
      case $line in '%exe '*) chmod +x "$p";; esac;;
   %*) eval "${line#%}" >"$ROOT/.o" 2>&1 || { failed=1; echo "!! silent failed: $line"; cat "$ROOT/.o"; };;
   *) tick; printf '$ %s\n' "$line"; (exit $rc); eval "$line" >"$ROOT/.o" 2>&1; rc=$?; sed -e "s#$ROOT##g" "$ROOT/.o";;
  esac
done < "$f"
exit $failed
