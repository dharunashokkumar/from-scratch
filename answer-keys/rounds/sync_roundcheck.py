#!/usr/bin/env python3
"""Replace the body of every  cat > /usr/local/bin/roundcheck <<'ROUNDCHECK' ... ROUNDCHECK  heredoc
in the given lab.yaml files (or lesson dirs) with the canonical roundcheck.py, keeping indentation.
Usage: python3 sync_roundcheck.py LESSON_DIR_or_lab.yaml ..."""
import os, re, sys
HERE = os.path.dirname(os.path.abspath(__file__))
CANON = open(os.path.join(HERE, "roundcheck.py")).read().rstrip("\n").split("\n")
for p in sys.argv[1:]:
    f = p if p.endswith(".yaml") else os.path.join(p, "lab.yaml")
    t = open(f).read()
    pat = re.compile(r"^([ \t]*)(cat > /usr/local/bin/roundcheck <<'ROUNDCHECK'\n)(.*?)^\1ROUNDCHECK$", re.S | re.M)
    m = pat.search(t)
    if not m:
        print("no ROUNDCHECK heredoc in", f); continue
    ind = m.group(1)
    body = "\n".join((ind + l) if l else "" for l in CANON) + "\n"
    t = t[:m.start(3)] + body + t[m.end(3):]
    open(f, "w").write(t)
    print("synced", f)
