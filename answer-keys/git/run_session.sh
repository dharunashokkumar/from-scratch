#!/bin/bash
# Usage: bash run_session.sh sessions/NN-<lesson-id>.txt
# Replays the commands a lesson shows, in a throwaway home under /tmp/git-track, and prints
# the real transcript. Dates are fixed, so the commit hashes in the lessons are reproducible.
# Lines starting with % run silently (story setup); # lines are section titles.
set +e
f=$(realpath -e "$1") || exit 2; failed=0; base=${TMPB:-/tmp/git-track}; id=$(basename "$f" .txt)
case $id in ""|.*) echo "bad session name: $1"; exit 2;; esac
rm -rf "$base/$id"; mkdir -p "$base/$id/home/ravi"; export HOME="$base/$id/home/ravi"; ROOT="$base/$id"
export GIT_DISCOVERY_ACROSS_FILESYSTEM=1 GIT_CONFIG_NOSYSTEM=1 LC_ALL=C.UTF-8 TZ=Asia/Kolkata GIT_PAGER=cat PAGER=cat GIT_EDITOR=true
unset $(env | grep -oE "^GIT_(AUTHOR|COMMITTER)_(NAME|EMAIL)|^GIT_(DIR|WORK_TREE|INDEX_FILE|CONFIG_[A-Z0-9_]+)" | grep -v "^GIT_CONFIG_NOSYSTEM$")
T=1796099400
base_cfg(){ git config --global user.name "Ravi Kumar"; git config --global user.email ravi@example.com; git config --global init.defaultBranch main; git config --global core.autocrlf false; git config --global core.fileMode false; git config --global advice.defaultBranchName false; }
as(){ case $1 in anu) export GIT_AUTHOR_NAME="Anu Das" GIT_AUTHOR_EMAIL=anu@example.com GIT_COMMITTER_NAME="Anu Das" GIT_COMMITTER_EMAIL=anu@example.com;; *) unset GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL;; esac; }
tick(){ T=$((T+300)); export GIT_AUTHOR_DATE="$T +0530" GIT_COMMITTER_DATE="$T +0530"; }
shop(){ mkdir -p ~/tea-shop && cd ~/tea-shop && git init -q; }
c(){ tick; git add -A; git commit -q -m "$1"; }
cd ~
while IFS= read -r line || [ -n "$line" ]; do
  [ -z "$line" ] && { echo; continue; }
  case $line in
   '#'*) echo "$line";;
   %*) eval "${line#%}" >"$ROOT/.o" 2>&1 || { failed=1; echo "!! silent failed: $line"; cat "$ROOT/.o"; };;
   *) tick; printf '$ %s\n' "$line"; eval "$line" >"$ROOT/.o" 2>&1; rc=$?; sed -e "s#$ROOT##g" "$ROOT/.o"; [ $rc = 0 ] || echo "[exit $rc]";;
  esac
done < "$f"
exit $failed
