#!/bin/bash
# Usage: check_d2.sh <lesson-dir>...   compiles every *.d2 with d2 0.7.1
rc=0
for d in "$@"; do for f in "$d"/*.d2; do
  if ! /root/go/bin/d2 "$f" /tmp/d2-$$.svg >/tmp/d2-$$.log 2>&1; then echo "D2 FAIL $f"; tail -5 /tmp/d2-$$.log; rc=1; else echo "d2 ok $f"; fi
done; done; exit $rc
