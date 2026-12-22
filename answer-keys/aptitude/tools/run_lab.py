#!/usr/bin/env python3
"""Test a built aptitude lab against its spec, the way the platform would run it.

Usage: run_lab.py <spec.yaml> [...]
Per lab: run setup (with /lab and /usr/local/bin mapped to a temp dir), then for every step:
  check fails with no answer; fails with a wrong answer; passes with the key and every
  accepted form and with formatting variants ("(B)", " 240 ", "Rs 240", "240.0").
Finally every check passes together (final-state rule).
"""
import os
import re
import shutil
import subprocess
import sys
import tempfile

import yaml

REPO = os.environ.get("APT_REPO", "/mnt/project-files/from-scratch/content/tracks/aptitude")
LETTERS = "abcde"


def remap(text, lab, binp):
    text = text.replace("/usr/local/bin", "\0BIN\0")
    text = re.sub(r"/lab(?![-\w])", lab, text)
    return text.replace("\0BIN\0", binp)


def sh(cmd, lab, binp):
    env = dict(os.environ, PATH=binp + ":" + os.environ["PATH"], LC_ALL="C")
    return subprocess.run(["bash", "-c", cmd], cwd=lab, env=env, capture_output=True, text=True, timeout=60)


def variants(ans, has_opts):
    a = str(ans)
    if has_opts:
        return [a, f"({a.upper()})", f"option {a}", f" {a.upper()} "]
    out = [a, f" {a} "]
    if re.fullmatch(r"[0-9]+", a):
        out += [f"Rs {a}", f"{a}.0", f"\u20b9{a}", f"0{a}"]
    if re.fullmatch(r"[0-9]+\.[0-9]+", a):
        out += [a + "0"]
    return out


def wrong(ans, opts):
    a = str(ans).strip().lower()
    if opts:
        return [LETTERS[j] for j in range(len(opts)) if LETTERS[j] != a]
    if re.fullmatch(r"-?[0-9]+(\.[0-9]+)?", a):
        return [str(float(a) + 1).rstrip("0").rstrip("."), "0" if a != "0" else "1"]
    return [a + "1", "x"]


def test(spec_path):
    spec = yaml.safe_load(open(spec_path))
    folder = os.path.basename(spec_path)[:-5]
    lab_yaml = yaml.safe_load(open(os.path.join(REPO, folder, "lab.yaml")))
    tmp = tempfile.mkdtemp(prefix="apt-")
    lab, binp = os.path.join(tmp, "lab"), os.path.join(tmp, "bin")
    os.makedirs(lab)
    os.makedirs(binp)
    fails = []
    try:
        r = subprocess.run(["bash", "-e", "-c", remap(lab_yaml["setup"], lab, binp)], cwd=lab,
                           capture_output=True, text=True)
        if r.returncode:
            return [f"setup failed: {r.stderr}"]
        steps = lab_yaml["steps"]
        if len(steps) != len(spec["questions"]):
            return ["step count differs from spec"]
        for n, (st, q) in enumerate(zip(steps, spec["questions"]), 1):
            chk = remap(st["check"], lab, binp)
            if sh(chk, lab, binp).returncode == 0:
                fails.append(f"Q{n}: check passes with no answer")
            for w in wrong(q["answer"], q.get("options")):
                sh(f"answer {n} '{w}'", lab, binp)
                if sh(chk, lab, binp).returncode == 0:
                    fails.append(f"Q{n}: wrong answer {w!r} passes")
            forms = variants(q["answer"], bool(q.get("options"))) + [str(x) for x in (q.get("accept") or [])]
            for v in forms:
                r = sh(f"answer {n} '{v}'", lab, binp)
                if r.returncode or sh(chk, lab, binp).returncode != 0:
                    fails.append(f"Q{n}: correct form {v!r} fails")
            sh(f"answer {n} '{q['answer']}'", lab, binp)
        for n, st in enumerate(steps, 1):
            if sh(remap(st["check"], lab, binp), lab, binp).returncode != 0:
                fails.append(f"Q{n}: fails in final state")
        if not os.path.isfile(os.path.join(lab, "questions.txt")):
            fails.append("questions.txt missing")
    finally:
        shutil.rmtree(tmp)
    return fails


if __name__ == "__main__":
    bad = 0
    for p in sys.argv[1:]:
        f = test(p)
        name = os.path.basename(p)[:-5]
        if f:
            bad += 1
            print(f"FAIL {name}")
            for x in f:
                print("   ", x)
        else:
            print(f"PASS {name}")
    sys.exit(1 if bad else 0)
