"""Shared helpers for the aptitude lab builder and tests.

Answer normalisation here MUST match the bash in LAB_HASH below.
"""
import hashlib
import re

SALT_PREFIX = "fs-apt"


def normalize(raw: str) -> str:
    v = str(raw).splitlines()[0] if str(raw) else ""
    v = v.lower()
    for ch in " \t\r,()":
        v = v.replace(ch, "")
    v = v.replace("\u20b9", "")  # rupee sign
    v = re.sub(r"^rs\.?", "", v)
    v = re.sub(r"%$", "", v)
    v = re.sub(r"^option", "", v)
    v = re.sub(r"^(-?)0+([0-9])", r"\1\2", v)
    if re.fullmatch(r"-?[0-9]*\.[0-9]+", v):
        v = re.sub(r"0+$", "", v)
        v = re.sub(r"\.$", "", v)
        v = re.sub(r"^(-?)\.", r"\g<1>0.", v)
    return v


def salt(lab_id: str) -> str:
    return f"{SALT_PREFIX}:{lab_id}"


def qhash(lab_id: str, n: int, raw: str) -> str:
    s = f"{salt(lab_id)}|{n:02d}|{normalize(raw)}"
    return hashlib.sha256(s.encode()).hexdigest()[:16]


# Bash helpers installed by every lab's setup. __SALT__ is replaced.
ANSWER_SH = r'''#!/bin/bash
# usage: answer <question-number> <your answer>    e.g.  answer 3 240
if [ $# -lt 2 ]; then echo "usage: answer <question-number> <your answer>   e.g. answer 3 240"; exit 1; fi
n=$(printf '%02d' "$((10#$1))") || exit 1
shift
mkdir -p /lab/answers
printf '%s\n' "$*" > /lab/answers/q$n
echo "saved Q$n: $*"
'''

LAB_HASH_SH = r'''#!/bin/bash
# Prints a salted fingerprint of the saved answer (used by the checks).
n=$(printf '%02d' "$((10#$1))") || exit 1
f=/lab/answers/q$n
if [ ! -s "$f" ]; then echo none; exit 0; fi
v=$(head -n1 "$f" | tr 'A-Z' 'a-z' | tr -d ' \t\r,()')
v=$(printf '%s' "$v" | sed -E -e 's/\xe2\x82\xb9//g' -e 's/^rs\.?//' -e 's/%$//' -e 's/^option//' -e 's/^(-?)0+([0-9])/\1\2/')
if printf '%s' "$v" | grep -Eq '^-?[0-9]*\.[0-9]+$'; then
  v=$(printf '%s' "$v" | sed -E -e 's/0+$//' -e 's/\.$//' -e 's/^(-?)\./\10./')
fi
printf '%s' "__SALT__|$n|$v" | sha256sum | cut -c1-16
'''
