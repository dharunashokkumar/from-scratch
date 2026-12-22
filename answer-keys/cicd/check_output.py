#!/usr/bin/env python3
"""Usage: python3 check_output.py [NN ...]
Replays sessions/NN-*.txt and checks that every line of every code block with a "$ " command in the
matching lesson.md is really in the transcript (a line "..." may stand for cut output). Also prints word counts."""
import glob, os, re, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__))
TRACK = os.path.join(HERE, "..", "..", "content", "tracks", "cicd")
bad = 0
for s in sorted(glob.glob(os.path.join(HERE, "sessions", "*.txt"))):
    name = os.path.basename(s)[:-4]
    md = os.path.join(TRACK, name, "lesson.md")
    if (sys.argv[1:] and name[:2] not in sys.argv[1:]) or not os.path.exists(md):
        continue
    out = subprocess.run(["bash", os.path.join(HERE, "run_session.sh"), s], capture_output=True, text=True).stdout
    have = {l.rstrip() for l in out.split("\n")}
    if "!! silent failed" in out:
        print(name, "a silent session line failed"); bad += 1
    text = open(md, encoding="utf-8").read()
    n = 0
    for block in re.findall(r"^```[a-z]*\n(.*?)^```", text, re.M | re.S):
        if not re.search(r"^\$ ", block, re.M):
            continue
        for l in block.split("\n"):
            l = l.rstrip()
            if l and l != "..." and l not in have:
                print(f"{name}: not in transcript: {l}"); bad += 1
            n += 1
    body = text.split("---", 2)[2]
    learn = re.search(r"^## Learn\n(.*?)^## Do it", body, re.M | re.S).group(1)
    prose = re.sub(r"^```.*?^```", "", learn, flags=re.M | re.S)
    ch = [len(c.split()) for c in re.split(r"^### ", prose, flags=re.M)[1:]]  # words outside code blocks
    warn = "" if 1300 <= len(body.split()) <= 1850 and 5 <= len(ch) <= 8 and all(75 <= c <= 185 for c in ch) else "  <-- size"
    print(f"{name}: {n} lines checked, body {len(body.split())} words, chunks {ch}{warn}")
sys.exit(1 if bad else 0)
