#!/usr/bin/env python3
"""Build content/tracks/aptitude/<folder>/lab.yaml from aptitude-verify/labs/<folder>.yaml.

Usage: build_lab.py <spec.yaml> [<spec.yaml> ...]
The spec holds the real answers (kept out of the public repo). The built lab.yaml
holds only salted hashes of the answers.

Spec format:
  lab_id: aptitude-percentages-lab
  title: Percentages practice set
  time_limit_minutes: 20          # optional
  marking: {correct: 1, wrong: -0.25, blank: 0}   # optional (practice-set scoring)
  intro: one or two lines shown at the top of questions.txt
  questions:
    - q: question text
      options: [..]               # optional; then answer is a letter a-e
      answer: "240"               # canonical answer
      accept: ["0.25"]            # optional extra accepted forms
      format: "a fraction in lowest terms, like 5/36"   # optional answer-format note
      hint: nudge, never the answer
      solution: worked solution (for the verify kit only)
      verify: python expression computing the answer a second, independent way
      section: "Section A: Quant"  # optional (mock OA)
"""
import math
import os
import re
import sys
from fractions import Fraction
from itertools import permutations, combinations, product  # noqa: F401 (for verify exprs)

import yaml

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from aptlib import ANSWER_SH, LAB_HASH_SH, normalize, qhash, salt  # noqa: E402

REPO = os.environ.get("APT_REPO", "/mnt/project-files/from-scratch/content/tracks/aptitude")
LETTERS = "abcde"


class Lit(str):
    pass


def lit_rep(dumper, data):
    return dumper.represent_scalar("tag:yaml.org,2002:str", data, style="|")


def str_rep(dumper, data):
    if "\n" in data:
        return dumper.represent_scalar("tag:yaml.org,2002:str", data, style="|")
    return dumper.represent_scalar("tag:yaml.org,2002:str", data)


yaml.add_representer(Lit, lit_rep)
yaml.add_representer(str, str_rep)


def as_value(x):
    """Turn a verify result or answer string into a comparable number, or a string."""
    if isinstance(x, bool):
        return str(x).lower()
    if isinstance(x, (int, Fraction)):
        return Fraction(x)
    if isinstance(x, float):
        return x
    s = normalize(str(x))
    try:
        if "/" in s:
            a, b = s.split("/")
            return Fraction(int(a), int(b))
        if re.fullmatch(r"-?[0-9]+", s):
            return Fraction(int(s))
        return float(s)
    except (ValueError, ZeroDivisionError):
        return s


def same(a, b):
    a, b = as_value(a), as_value(b)
    if isinstance(a, str) or isinstance(b, str):
        return str(a) == str(b)
    return math.isclose(float(a), float(b), rel_tol=1e-6, abs_tol=1e-9)


def option_value(opt: str):
    # strip trailing units like "Rs", "km/h", "%", "days" to compare with a number
    m = re.match(r"\s*(?:rs\.?|\u20b9)?\s*(-?[0-9][0-9,]*(?:\.[0-9]+)?(?:/[0-9]+)?)", opt.lower())
    if m:
        return m.group(1).replace(",", "")
    return opt


def verify_spec(spec, path):
    errs = []
    for i, q in enumerate(spec["questions"], 1):
        ans = str(q["answer"])
        opts = q.get("options")
        if opts:
            if normalize(ans) not in LETTERS[: len(opts)]:
                errs.append(f"Q{i}: answer {ans!r} is not an option letter")
                continue
        v = q.get("verify")
        if v is None:
            errs.append(f"Q{i}: no verify expression")
            continue
        try:
            got = eval(str(v), {"Fraction": Fraction, "math": math, "permutations": permutations,
                                "combinations": combinations, "product": product, "comb": math.comb,
                                "perm": math.perm, "factorial": math.factorial, "gcd": math.gcd,
                                "lcm": math.lcm})
        except Exception as e:  # noqa: BLE001
            errs.append(f"Q{i}: verify failed: {e}")
            continue
        if opts:
            if isinstance(got, str) and normalize(got) in LETTERS:
                ok = normalize(got) == normalize(ans)
            else:
                ok = same(got, option_value(opts[LETTERS.index(normalize(ans))]))
                # also make sure no other option equals the verified value
                for j, o in enumerate(opts):
                    if j != LETTERS.index(normalize(ans)) and same(got, option_value(o)):
                        errs.append(f"Q{i}: option {LETTERS[j]} also equals verified value {got}")
        else:
            ok = same(got, ans)
            for a in q.get("accept") or []:
                if not same(got, a):
                    errs.append(f"Q{i}: accepted form {a!r} differs from verified value {got}")
        if not ok:
            errs.append(f"Q{i}: verify gives {got!r}, key says {ans!r}")
        if opts and len(set(normalize(o) for o in opts)) != len(opts):
            errs.append(f"Q{i}: duplicate options")
    return errs


def fmt_note(q):
    if q.get("options"):
        return "Answer with the option letter: answer {n} <letter>"
    if q.get("format"):
        return f"Answer with {q['format']}: answer {{n}} <your answer>"
    return "Answer with the number only, no units: answer {n} <number>"


def question_block(n, q):
    lines = []
    if q.get("section"):
        lines.append(f"[{q['section']}]")
    lines.append(f"Q{n:02d}. {q['q'].strip()}")
    for j, o in enumerate(q.get("options") or []):
        lines.append(f"   ({LETTERS[j]}) {o}")
    return "\n".join(lines)


def build(spec_path):
    spec = yaml.safe_load(open(spec_path))
    folder = os.path.basename(spec_path)[:-5]
    errs = verify_spec(spec, spec_path)
    if errs:
        for e in errs:
            print(f"{folder}: {e}")
        return False
    lab_id = spec["lab_id"]
    qs = spec["questions"]
    sheet = []
    if spec.get("intro"):
        sheet.append(spec["intro"].strip())
        sheet.append("")
    sheet.append("Save each answer with:  answer <question-number> <your answer>")
    sheet.append("Numbers only (no units). Option questions: the letter. Check your work with the Check button.")
    sheet.append("")
    for n, q in enumerate(qs, 1):
        sheet.append(question_block(n, q))
        sheet.append("")
    sheet_txt = "\n".join(sheet).rstrip() + "\n"
    assert "EOF_SHEET" not in sheet_txt
    setup = (
        "# Practice-set helpers: `answer N value` saves an answer; the checks compare a salted hash.\n"
        "mkdir -p /lab/answers\n"
        "cat > /usr/local/bin/answer <<'EOF_ANSWER'\n" + ANSWER_SH + "EOF_ANSWER\n"
        "cat > /usr/local/bin/lab-hash <<'EOF_HASH'\n" + LAB_HASH_SH.replace("__SALT__", salt(lab_id)) + "EOF_HASH\n"
        "chmod 755 /usr/local/bin/answer /usr/local/bin/lab-hash\n"
        "cat > /lab/questions.txt <<'EOF_SHEET'\n" + sheet_txt + "EOF_SHEET\n"
    )
    steps = []
    for n, q in enumerate(qs, 1):
        forms = [str(q["answer"])] + [str(a) for a in (q.get("accept") or [])]
        hashes = sorted({qhash(lab_id, n, f) for f in forms})
        if len(hashes) == 1:
            check = f'test "$(lab-hash {n})" = {hashes[0]}'
        else:
            check = f'case "$(lab-hash {n})" in {"|".join(hashes)}) exit 0;; *) exit 1;; esac'
        prompt = question_block(n, q) + "\n\n" + fmt_note(q).format(n=n)
        step = {"prompt": Lit(prompt)}
        if q.get("hint"):
            step["hint"] = q["hint"]
        step["check"] = check
        steps.append(step)
    lab = {"id": lab_id, "title": spec["title"], "kind": "terminal", "env": "docker:ubuntu-24.04"}
    if spec.get("time_limit_minutes"):
        lab["time_limit_minutes"] = int(spec["time_limit_minutes"])
    if spec.get("marking"):
        m = spec["marking"]
        assert set(m) <= {"correct", "wrong", "blank"}, "marking keys: correct, wrong, blank"
        lab["marking"] = {k: m[k] for k in ("correct", "wrong", "blank") if k in m}
    lab["setup"] = Lit(setup)
    lab["steps"] = steps
    out_dir = os.path.join(REPO, folder)
    if not os.path.isdir(out_dir):
        print(f"{folder}: lesson folder {out_dir} does not exist")
        return False
    header = ("# Generated from the aptitude verify kit (answers are kept outside the public repo).\n"
              "# Each check compares a salted hash of the saved answer. See ../README.md.\n")
    with open(os.path.join(out_dir, "lab.yaml"), "w") as f:
        f.write(header)
        yaml.dump(lab, f, sort_keys=False, allow_unicode=True, width=100)
    print(f"{folder}: built lab.yaml with {len(qs)} questions")
    return True


if __name__ == "__main__":
    ok = all([build(p) for p in sys.argv[1:]])
    sys.exit(0 if ok else 1)
