#!/usr/bin/env python3
"""Usage: verify_examples.py <lesson_dir> [...]
Compiles and runs every C++ example in lesson.md, interview.md, quiz.yaml and practice.yaml.

Markdown convention: a ```cpp block is followed by labelled blocks:
  "You type:"            the input
  "Output:"              must equal the real output
  "Output, cut short:"   the program never stops, only the start is compared
  "The compiler says:"   the build must fail and print these lines
  "The compiler warns:"  the build works with -Wall and prints these lines
Blocks without main() are wrapped in one and must compile. A block that starts with
"// not real C++" is skipped.
quiz (type short, q says "print") and practice (type output) answers are run as well."""
import os, re, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
import yaml

HEAD = "#include <iostream>\n#include <string>\n#include <iomanip>\n#include <climits>\nusing namespace std;\n"
ENV = dict(os.environ, LC_ALL="C")


def build(code, d):
    if "main(" not in code:
        inc = "\n".join(l for l in code.split("\n") if l.startswith("#include"))
        rest = "\n".join(l for l in code.split("\n") if not l.startswith("#include"))
        code = HEAD + inc + "\nint main() {\n" + rest + "\nreturn 0;\n}\n"
    open(os.path.join(d, "main.cpp"), "w").write(code)
    r = subprocess.run(["g++", "-std=c++20", "-Wall", "main.cpp", "-o", "main"], cwd=d, env=ENV, capture_output=True, text=True)
    return r.returncode, r.stderr


def run(d, inp):
    try:
        r = subprocess.run(["./main"], cwd=d, input=inp, capture_output=True, text=True, timeout=5)
        return r.stdout, r.returncode
    except subprocess.TimeoutExpired as e:
        return (e.stdout or b"").decode(errors="replace")[:20000], "timeout"


def norm(s):
    return "\n".join(l.rstrip() for l in s.strip("\n").split("\n")).rstrip()


def check(job):
    where, code, inp, out, label = job
    if code.lstrip().startswith("// not real C++"):
        return None
    with tempfile.TemporaryDirectory() as d:
        rc, err = build(code, d)
        if label.startswith("the compiler"):
            if ("says" in label) != (rc != 0):
                return f"{where}: build result is wrong for this label\n{err[:600]}"
            miss = [l for l in out.strip().split("\n") if l.strip() and l.strip() not in err]
            return f"{where}: not in compiler text: {miss}\n--- real\n{err[:900]}" if miss else None
        if rc:
            return f"{where}: does not compile\n{err[:900]}"
        if out is None:
            return None
        if label == "cut":
            got, st = run(d, inp)
            return None if st == "timeout" and got.startswith(norm(out).rstrip(".").rstrip()) else f"{where}: endless output differs: {got[:200]!r}"
        got, st = run(d, inp)
        if label == "loose":
            a, b = " ".join(got.split()), " ".join(out.split())
            return None if a == b else f"{where}: answer {b!r} but it prints {a!r}\n{code}"
        return None if norm(got) == norm(out) else f"{where}: output differs (exit {st})\n--- shown\n{norm(out)}\n--- real\n{norm(got)}"


def md_jobs(path):
    lines, jobs, i, label = open(path, encoding="utf-8").read().split("\n"), [], 0, ""
    cur = None
    while i < len(lines):
        ln = lines[i]
        if ln.startswith("```"):
            lang, start = ln[3:].strip(), i + 1
            j = start
            while not lines[j].startswith("```"):
                j += 1
            text = "\n".join(lines[start:j]) + "\n"
            if lang == "cpp":
                cur = [f"{path}:{start}", text, "", None, ""]
                jobs.append(cur)
            elif cur is not None:
                low = label.lower()
                if low.endswith("you type:"):
                    cur[2] = text
                elif low.endswith("output, cut short:"):
                    cur[3], cur[4] = text, "cut"
                elif low.endswith("output:"):
                    cur[3] = text
                elif re.search(r"the compiler (says|warns):$", low):
                    cur[3], cur[4] = text, low[low.rfind("the compiler"):]
            i, label = j + 1, ""
            continue
        if ln.strip():
            label = ln.strip()
        if ln.startswith("#"):
            cur = None
        i += 1
    return jobs


def yaml_jobs(d):
    jobs = []
    for i, q in enumerate(yaml.safe_load(open(f"{d}/quiz.yaml", encoding="utf-8"))["questions"], 1):
        first, _, code = q["q"].partition("\n")
        if "print" in first and code.strip():
            ans = str(q["answer"]) if q["type"] == "short" else q["options"][q["answer"]]
            jobs.append([f"{d}/quiz.yaml q{i}", code, "", ans, "loose"])
    for i, e in enumerate(yaml.safe_load(open(f"{d}/practice.yaml", encoding="utf-8"))["exercises"], 1):
        if e["type"] == "output":
            jobs.append([f"{d}/practice.yaml ex{i}", e["code"], e.get("_input", ""), e["options"][e["answer"]], "loose"])
    return jobs


bad = total = 0
with ThreadPoolExecutor(8) as pool:
    for d in sys.argv[1:]:
        d = d.rstrip("/")
        jobs = md_jobs(f"{d}/lesson.md") + md_jobs(f"{d}/interview.md") + yaml_jobs(d)
        res = [r for r in pool.map(check, jobs) if r]
        shown = sum(1 for j in jobs if j[3] is not None)
        words = len(open(f"{d}/lesson.md", encoding="utf-8").read().split())
        learn = open(f"{d}/lesson.md", encoding="utf-8").read().split("\n## Learn\n")[1].split("\n## Do it")[0]
        sizes = [len(c.split()) for c in re.split(r"^### ", learn, flags=re.M)[1:]]
        print(f"{'FAIL' if res else 'ok  '} {d}: {len(jobs)} examples, {shown} with checked output; {words} words, chunks {sizes}")
        for r in res:
            print("   " + r.replace("\n", "\n   "))
        bad += len(res); total += len(jobs)
        if "\u2014" in "".join(open(os.path.join(d, f), encoding="utf-8").read() for f in os.listdir(d)):
            print("   em dash found"); bad += 1
print(f"{total} examples, {bad} problem(s)")
sys.exit(1 if bad else 0)
