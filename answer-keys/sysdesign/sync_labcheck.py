#!/usr/bin/env python3
"""Rewrite the embedded labcheck helper in every system-design lab.yaml from ../labcheck.py.
Usage: python3 sync_labcheck.py TRACK_DIR | LESSON_DIR [LESSON_DIR ...]"""
import os, re, sys
HERE = os.path.dirname(os.path.abspath(__file__))
canon = open(os.path.join(HERE, "labcheck.py")).read().strip().splitlines()
paths = []
for a in sys.argv[1:]:
    if os.path.isfile(os.path.join(a, "lab.yaml")):
        paths.append(os.path.join(a, "lab.yaml"))
    else:
        paths += [os.path.join(a, d, "lab.yaml") for d in sorted(os.listdir(a))]
for p in paths:
    d = os.path.basename(os.path.dirname(p))
    if not os.path.isfile(p):
        continue
    txt = open(p).read()
    m = re.search(r"^( *)cat > /usr/local/bin/labcheck <<'LABCHECK'\n(.*?)^\1LABCHECK$", txt, re.S | re.M)
    if not m:
        print("no labcheck block:", p); continue
    ind = m.group(1)
    body = "\n".join((ind + l) if l else "" for l in canon) + "\n"
    new = txt[:m.start(2)] + body + txt[m.end(2):]
    if new != txt:
        open(p, "w").write(new); print("synced", d)
