#!/usr/bin/env python3
"""Validate practice.yaml files (docs/requests/platform-v2.md section 3).
Usage: python .claude/scripts/practice_check.py [track ...] [--require]
--require: a lesson without practice.yaml is an error. Exit 1 on any error."""
import glob, os, re, sys
try:
    import yaml
except ImportError:
    sys.exit("practice check: needs PyYAML (python3-yaml)")

sys.stdout.reconfigure(encoding="utf-8")
ROOT = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", ".."))
TYPES = {"mcq", "truefalse", "fill", "order", "match", "output"}
isint = lambda v: isinstance(v, int) and not isinstance(v, bool)
norm = lambda s: re.sub(r"\s+", " ", re.sub(r"^\d+[.)]\s*", "", s.strip().strip("#").strip())).replace("`", "").replace("*", "").lower()


def chunks(md):
    out, fence, learn = [], False, False
    for ln in md.split("\n"):
        if ln.lstrip().startswith(("```", "~~~")):
            fence = not fence
        elif not fence and ln.startswith("## "):
            learn = ln[3:].strip() == "Learn"
        elif not fence and learn and ln.startswith("### "):
            out.append(norm(ln[4:]))
    return out


def check(d):
    errs, f = [], os.path.join(d, "practice.yaml")
    try:
        ex = yaml.safe_load(open(f, encoding="utf-8"))["exercises"]
    except Exception as e:
        return [f"cannot read: {e}"]
    heads = chunks(open(os.path.join(d, "lesson.md"), encoding="utf-8").read())
    quiz = yaml.safe_load(open(os.path.join(d, "quiz.yaml"), encoding="utf-8"))["questions"]
    seen = {norm(q["q"]) for q in quiz}
    if not 5 <= len(ex) <= 10:
        errs.append(f"{len(ex)} exercises, want 5 to 10")
    if len({e.get("type") for e in ex}) < 3:
        errs.append("want at least 3 different types")
    if not any(e.get("after") == "see" for e in ex):
        errs.append("want at least one with after: see")
    for i, e in enumerate(ex, 1):
        t, a, o = e.get("type"), e.get("answer"), e.get("options")
        bad = lambda m: errs.append(f"exercise {i}: {m}")
        if t not in TYPES:
            bad(f"unknown type {t!r}"); continue
        if e.get("after") != "see" and norm(str(e.get("after", ""))) not in heads:
            bad(f"after {e.get('after')!r} is not a ### heading in Learn")
        for k in ("q", "explain"):
            if not isinstance(e.get(k), str) or not e[k].strip():
                bad(f"{k} missing")
        if norm(str(e.get("q", ""))) in seen and t != "output":
            bad("same question as quiz.yaml or an earlier exercise")
        seen.add(norm(str(e.get("q", ""))))
        if t == "truefalse":
            if not isinstance(a, bool): bad("answer must be true or false")
            continue
        if t == "match":
            p = e.get("pairs")
            if not isinstance(p, list) or not 3 <= len(p) <= 5 or any(not isinstance(x, list) or len(x) != 2 or not all(isinstance(y, str) for y in x) for x in p):
                bad("pairs: 3 to 5 lists of two strings (quote numbers)")
            elif len({x[0] for x in p}) < len(p) or len({x[1] for x in p}) < len(p):
                bad("pairs must be unique on both sides")
            continue
        if not isinstance(o, list) or not 2 <= len(o) <= 6 or not all(isinstance(x, str) for x in o) or len(set(o)) < len(o):
            bad("options: 2 to 6 different strings (quote numbers)"); continue
        if t == "order":
            if not isinstance(a, list) or not all(map(isint, a)) or sorted(a) != list(range(len(o))): bad("answer must list every option index once")
            elif a == sorted(a): bad("options are already in the right order, shuffle them")
        elif not isint(a) or not 0 <= a < len(o):
            bad("answer must be an option index")
        if t == "fill" and str(e.get("q", "")).count("___") != 1: bad("q needs exactly one ___")
        if t == "output" and not (isinstance(e.get("code"), str) and e["code"].strip()): bad("code missing")
    pos = [e["answer"] for e in ex if isint(e.get("answer"))]
    if len(pos) >= 4 and len(set(pos)) == 1:
        errs.append("every answer is at the same position")
    return errs


def main():
    tracks = [a for a in sys.argv[1:] if not a.startswith("--")] or ["*"]
    n = bad = 0
    for t in tracks:
        if not os.path.exists(os.path.join(ROOT, "content", "tracks", t if t != "*" else "")):
            print(f"no track {t!r}"); bad += 1
        for d in sorted(glob.glob(os.path.join(ROOT, "content", "tracks", t, "*", ""))):
            rel = os.path.relpath(d, ROOT).replace("\\", "/")
            if not os.path.exists(os.path.join(d, "practice.yaml")):
                if "--require" in sys.argv:
                    print(f"{rel}: practice.yaml missing"); bad += 1
                continue
            n += 1
            for m in check(d):
                print(f"{rel}/practice.yaml: {m}"); bad += 1
    print(f"practice check: {n} file(s), {bad} error(s)")
    return 1 if bad else 0


sys.exit(main())
