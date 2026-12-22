#!/usr/bin/env python3
"""Check cpp-basics lessons for real. Usage: verify_lessons.py [NN ...]   (needs g++, d2, python3-yaml)

lesson.md   every ```cpp block with `int main` is compiled and run, in order, in one folder per lesson.
            The next ```text block is its exact output. In the prose between the two:
            "When you type `5 3`" gives the input (several backticks = several lines),
            "does not compile" means g++ must reject it, "will be different" means do not compare.
practice    code of `output` exercises runs and must print options[answer]
quiz        short questions "What does this print?" with code on the next lines run too
lab         solution passes every test, untouched starter compiles and fails at least one
*.d2        compile
"""
import glob, os, re, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
import yaml

HERE = os.path.dirname(os.path.abspath(__file__))
TRACK = os.path.join(HERE, "..", "..", "content", "tracks", "cpp-basics")
STD = ["g++", "-std=c++20", "-Wall", "-Wextra"]
SAN = ["-g", "-fsanitize=address,undefined", "-fno-sanitize-recover=undefined"]
norm = lambda s: "\n".join(l.rstrip() for l in s.replace("\r\n", "\n").rstrip().split("\n"))
HEAD = "#include <bits/stdc++.h>\nusing namespace std;\n"


def build(code, exe, flags):
    src = exe + ".cpp"
    open(src, "w").write(code)
    r = subprocess.run(STD + flags + ["-o", exe, src], capture_output=True, text=True)
    return r.returncode, r.stderr


def run(exe, stdin="", cwd=None):
    try:
        r = subprocess.run([exe], input=stdin, capture_output=True, text=True, timeout=10, cwd=cwd)
        return r.returncode, r.stdout, r.stderr
    except subprocess.TimeoutExpired:
        return -1, "<TIMEOUT>", ""


def blocks(md):
    """yield (lang, body, prose before it)"""
    prose, out, lang, buf = [], [], None, []
    for ln in md.split("\n"):
        if ln.startswith("```"):
            if lang is None:
                lang, buf = ln[3:].strip(), []
            else:
                out.append((lang, "\n".join(buf), "\n".join(prose))); prose, lang = [], None
        elif lang is None:
            prose.append(ln)
        else:
            buf.append(ln)
    out.append(("END", "", "\n".join(prose)))
    return out


def lesson(d):
    name, msgs = os.path.basename(d.rstrip("/")), []
    bad = lambda m: msgs.append(f"FAIL {name}: {m}")
    tmp = tempfile.mkdtemp()
    md = open(os.path.join(d, "lesson.md"), encoding="utf-8").read()
    bl, n = blocks(md), 0
    for i, (lang, body, _) in enumerate(bl[:-1]):
        if lang != "cpp":
            continue
        first = body.strip().split("\n")[0]
        if "int main" not in body:
            msgs.append(f"note {name}: fragment not run: {first}"); continue
        n += 1
        nlang, nbody, prose = bl[i + 1]
        rc, err = build(body, f"{tmp}/ex{n}", SAN)
        if "does not compile" in prose.split("\n\n")[0] + "".join(prose.split("\n\n")[1:2]):
            if rc == 0: bad(f"example {n} compiles but should not")
            continue
        if rc: bad(f"example {n} does not compile\n{err}"); continue
        if err.strip() and "warning" not in prose: bad(f"example {n} has warnings\n{err}")
        m = re.search(r"[Ww]hen you type (.*?)(?:, |:|\n\n)", prose, re.S)
        stdin = "\n".join(re.findall(r"`([^`]*)`", m.group(1))) + "\n" if m else ""
        rc, out, err = run(f"{tmp}/ex{n}", stdin, tmp)
        if rc: bad(f"example {n} exit {rc}\n{err[:800]}")
        if nlang != "text": bad(f"example {n} has no text block with its output ({first})")
        elif "will be different" in prose: msgs.append(f"note {name}: example {n} not compared, real output:\n{out}")
        elif norm(out) != norm(nbody): bad(f"example {n}\n--- lesson\n{nbody}\n--- real\n{out}")
    k = 0
    snippets = []
    pr = os.path.join(d, "practice.yaml")
    pos = []
    if os.path.exists(pr):
        for e in yaml.safe_load(open(pr, encoding="utf-8"))["exercises"]:
            if e["type"] in ("mcq", "fill", "output"): pos.append(e["answer"])
            if e["type"] == "output": snippets.append((e["code"], e["options"][e["answer"]], e["q"]))
    qpos = []
    for q in yaml.safe_load(open(os.path.join(d, "quiz.yaml"), encoding="utf-8"))["questions"]:
        if q["type"] == "mcq": qpos.append(q["answer"])
        t, _, code = q["q"].partition("\n")
        if "print" in t and ";" in code:
            a = q["answer"]
            snippets.append((code, q["options"][a] if q["type"] == "mcq" else str(a), t))
    for code, want, q in snippets:
        k += 1
        src = HEAD + (code if "int main" in code else "int main() {\n" + code + "\n}\n")
        rc, err = build(src, f"{tmp}/sn{k}", SAN)
        if "error" in want.lower() or "compile" in want.lower():
            if rc == 0: bad(f"snippet should not compile: {q}\n{code}")
            continue
        if rc: bad(f"snippet does not compile: {q}\n{err}"); continue
        rc, out, err = run(f"{tmp}/sn{k}", "", tmp)
        if rc: bad(f"snippet exit {rc}: {q}\n{err[:600]}")
        if " ".join(out.split()) != " ".join(want.split()): bad(f"snippet: {q}\n{code}\n--- answer {want!r}\n--- real {out!r}")
    lab = yaml.safe_load(open(os.path.join(d, "lab.yaml"), encoding="utf-8"))
    tests = lab["tests"]
    sol = open(os.path.join(HERE, "solutions", name, "solution.cpp"), encoding="utf-8").read()
    start = open(os.path.join(d, lab["starter"]), encoding="utf-8").read()
    res = {}
    for who, code, flags in (("solution", sol, SAN), ("solution-O2", sol, ["-O2"]), ("starter", start, ["-O2"])):
        rc, err = build(code, f"{tmp}/{who}", flags)
        if rc: bad(f"{who} does not compile\n{err}"); continue
        if err.strip(): msgs.append(f"{'note' if who == 'starter' else 'FAIL'} {name}: {who} warnings\n{err[:700]}")
        f = 0
        for t in tests:
            rc, out, e = run(f"{tmp}/{who}", str(t["input"]), tmp)
            if rc or norm(out) != norm(str(t["expected"])):
                f += 1
                if who != "starter": bad(f"{who} test {t.get('name')}\n--- expected\n{t['expected']}--- got\n{out}{e[:500]}")
        res[who] = f
    if res.get("starter") == 0: bad("starter passes every test")
    for p in sorted(glob.glob(os.path.join(d, "*.d2"))):
        r = subprocess.run(["d2", p, f"{tmp}/{os.path.basename(p)}.svg"], capture_output=True, text=True)
        if r.returncode: bad(f"{os.path.basename(p)}: {r.stderr}")
    learn = md.split("## Learn\n")[1].split("\n## Do it")[0]
    # words outside code blocks per ### chunk
    words = [len(re.sub(r"```.*?```", "", c, flags=re.S).split()) for c in re.split(r"^### ", learn, flags=re.M)[1:]]
    msgs.append(f"done {name}: {n} examples, {len(snippets)} snippets, {len(tests)} tests, starter fails {res.get('starter')}, "
                f"chunks {words}, body {len(md.split('---', 2)[2].split())} words, practice answers {pos}, quiz answers {qpos}")
    return msgs


dirs = sorted(glob.glob(os.path.join(TRACK, "[0-9][0-9]-*", "")))
dirs = [d.rstrip("/") for d in dirs if len(sys.argv) < 2 or os.path.basename(d.rstrip("/"))[:2] in sys.argv[1:]]
dirs = [d for d in dirs if os.path.isdir(os.path.join(HERE, "solutions", os.path.basename(d)))]
fail = 0
with ThreadPoolExecutor(6) as ex:
    for msgs in ex.map(lesson, dirs):
        for m in msgs:
            print(m)
            fail += m.startswith("FAIL")
print(f"verify: {len(dirs)} lesson(s), {fail} failure(s)")
sys.exit(1 if fail else 0)
