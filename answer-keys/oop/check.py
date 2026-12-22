#!/usr/bin/env python3
"""Check the OOP track for real. Needs g++ and d2.
Usage: python3 answer-keys/oop/check.py [NN-lesson-id or part of it ...]

labs       the solution passes every test (also under the address sanitizer), the starter compiles
           and fails at least one test
examples   every ```cpp block with a main() in lesson.md and interview.md compiles; when a ```text
           block follows, it must be the exact output. "// does not compile" must fail to compile,
           "// undefined behaviour" is compiled but not run. Blocks without main() are syntax checked
questions  code with a main() in practice.yaml (type output) and quiz.yaml: the answer is the output
diagrams   every .d2 compiles
size       5 to 8 chunks in Learn, each at least 80 words with its code and at most 185 words of prose
"""
import concurrent.futures, glob, os, re, subprocess, sys, tempfile
import yaml

HERE = os.path.dirname(os.path.abspath(__file__))
TRACK = os.path.join(HERE, "..", "..", "content", "tracks", "oop")
HEAD = "".join(f"#include <{h}>\n" for h in ("iostream", "string", "vector", "memory", "stdexcept", "algorithm", "map", "iomanip")) + "using namespace std;\n"
ASAN = ["-fsanitize=address,undefined", "-fno-sanitize-recover=all"]


def norm(s):
    lines = [x.rstrip() for x in s.split("\n")]
    while lines and not lines[-1]:
        lines.pop()
    return "\n".join(lines)


def build(code, d, name, flags=()):
    src, out = os.path.join(d, name + ".cpp"), os.path.join(d, name)
    open(src, "w").write(code)
    r = subprocess.run(["g++", "-std=c++20", "-O1", "-Wall", *flags, "-o", out, src], capture_output=True, text=True)
    return (out if r.returncode == 0 else None), r.stderr


def run(exe, inp=""):
    try:
        r = subprocess.run([exe], input=inp, capture_output=True, text=True, timeout=10)
        return norm(r.stdout), r.returncode, r.stderr
    except subprocess.TimeoutExpired:
        return "<TIMEOUT>", 1, ""


def lab(d, tmp, say):
    y = yaml.safe_load(open(os.path.join(d, "lab.yaml"), encoding="utf-8"))
    tests = y["tests"]
    if not 4 <= len(tests) <= 8:
        say(f"lab: {len(tests)} tests, want 4 to 8")
    sol = os.path.join(HERE, "solutions", os.path.basename(d), "solution.cpp")
    for flags in ((), ASAN):
        exe, err = build(open(sol).read(), tmp, "sol" + str(len(flags)), ["-Wextra", *flags])
        if err.strip():
            say("solution: compiler says\n" + err[:1500])
        for t in tests if exe else []:
            got, rc, e = run(exe, str(t["input"]))
            if got != norm(t["expected"]) or rc:
                say(f"solution fails test {t['name']!r} rc={rc}\n--- want\n{norm(t['expected'])}\n--- got\n{got}\n{e[:600]}")
    exe, err = build(open(os.path.join(d, y["starter"])).read(), tmp, "starter")
    if not exe:
        say("starter does not compile\n" + err[:1500])
    elif all(run(exe, str(t["input"]))[0] == norm(t["expected"]) for t in tests):
        say("starter already passes every test")
    return len(tests)


def snippet(code, want, where, tmp, name, say, loose=False):
    """want: expected output or None."""
    if "#include" not in code:
        code = HEAD + code
    if "int main" not in code:
        r = subprocess.run(["g++", "-std=c++20", "-fsyntax-only", "-x", "c++", "-"], input=code, capture_output=True, text=True)
        if (r.returncode == 0) == ("does not compile" in code):
            say(f"{where}: fragment, compiles={r.returncode == 0}\n{r.stderr[:600]}")
        return
    ub = "undefined behaviour" in code
    exe, err = build(code, tmp, name, [] if ub else ASAN)
    refuse = "does not compile" in code or bool(loose and want and re.match(r"(Nothing: it|It) does not compile", want))
    if (exe is None) != refuse:
        say(f"{where}: compiles={exe is not None}\n{err[:900]}")
    if exe is None or refuse or ub:
        return
    if err.strip():
        say(f"{where}: compiler warning\n{err[:900]}")
    got, rc, e = run(exe)
    if rc:
        say(f"{where}: exit {rc}\n{got}\n{e[:700]}")
    if want is None:
        say(f"{where}: no ```text output shown. It prints\n{got}")
    elif (got.split() != want.split()) if loose else (got != norm(want)):
        say(f"{where}: output differs\n--- shown\n{norm(want)}\n--- real\n{got}")


def examples(d, tmp, say):
    n = 0
    for f in ("lesson.md", "interview.md"):
        txt = open(os.path.join(d, f), encoding="utf-8").read()
        fences = list(re.finditer(r"^```(\w*)\n(.*?)^```$", txt, re.M | re.S))
        for i, m in enumerate(fences):
            if m[1] != "cpp":
                continue
            n += 1
            want = None
            if i + 1 < len(fences) and fences[i + 1][1] == "text" and len(txt[m.end():fences[i + 1].start()].split()) < 40:
                want = fences[i + 1][2]
            snippet(m[2], want, f"{f} line {txt[:m.start()].count(chr(10)) + 1}", tmp, f"{f[0]}{i}", say)
        if "\u2014" in txt or "\u2013" in txt:
            say(f"{f}: long dash")
    return n


def questions(d, tmp, say):
    n = 0
    for f, key in (("practice.yaml", "exercises"), ("quiz.yaml", "questions")):
        for i, q in enumerate(yaml.safe_load(open(os.path.join(d, f), encoding="utf-8"))[key], 1):
            code = q.get("code") or (q["q"].split("\n", 1)[1] if "\n" in q["q"] else "")
            if "int main" not in code:
                if code and q.get("type") == "output":
                    say(f"{f} {i}: output question without main()")
                continue
            n += 1
            want = q["options"][q["answer"]] if "options" in q else str(q["answer"])
            snippet(code, want, f"{f} {i}", tmp, f"q{key[0]}{i}", say, loose=True)
    return n


def size(d, say):
    body = open(os.path.join(d, "lesson.md"), encoding="utf-8").read().split("\n---\n", 1)[1]
    learn = body.split("\n## Learn\n")[1].split("\n## Do it\n")[0]
    parts = re.split(r"^### ", learn, flags=re.M)[1:]
    counts = [len(re.sub(r"^```.*?^```$", "", p, flags=re.M | re.S).split()) for p in parts]
    if not 5 <= len(parts) <= 8:
        say(f"{len(parts)} chunks in Learn, want 5 to 8")
    for p, c in zip(parts, counts):
        if c > 185 or len(p.split()) < 80:
            say(f"chunk {p.splitlines()[0]!r}: {c} words of prose, {len(p.split())} with code")
    return f"{len(body.split())} words, chunks {counts}"


def check(d):
    out, tmp = [], tempfile.mkdtemp()
    d2s = glob.glob(os.path.join(d, "*.d2"))
    for p in d2s:
        r = subprocess.run(["d2", p, os.path.join(tmp, "x.svg")], capture_output=True, text=True)
        if r.returncode:
            out.append(f"{os.path.basename(p)}: {r.stderr[:500]}")
    a = lab(d, tmp, out.append)
    b, c = examples(d, tmp, out.append), questions(d, tmp, out.append)
    return d, out, f"{a} lab tests, {b} examples, {c} code questions, {len(d2s)} diagrams, {size(d, out.append)}"


dirs = [d.rstrip("/") for d in sorted(glob.glob(os.path.join(TRACK, "[0-9][0-9]-*/")))]
dirs = [d for d in dirs if not sys.argv[1:] or any(a in d for a in sys.argv[1:])]
bad = 0
with concurrent.futures.ThreadPoolExecutor(8) as ex:
    for d, out, info in ex.map(check, dirs):
        print(("FAIL " if out else "ok   ") + os.path.basename(d) + ": " + info)
        for o in out:
            print("  - " + o.replace("\n", "\n    "))
        bad += len(out)
print(f"{len(dirs)} lessons, {bad} problems")
sys.exit(1 if bad else 0)
