#!/usr/bin/env python3
"""Validate content/tracks/* against docs/CONTRACT.md.

Usage:
  python3 .claude/scripts/content_check.py            # all tracks
  python3 .claude/scripts/content_check.py --changed  # lessons changed per git status
  python3 .claude/scripts/content_check.py --track linux
  python3 .claude/scripts/content_check.py --json

Output: one `path: message` line per problem. Warnings are prefixed
"warning:" and do not fail the run. Exit 1 if any error, else 0.
Stdlib + PyYAML. Without PyYAML it prints a notice and exits 0.
"""
from __future__ import annotations

import argparse
import json
import os
import re
import subprocess
import sys
import unicodedata

try:
    import yaml  # type: ignore
except ImportError:  # pragma: no cover
    print("content_check: PyYAML not installed (pip install pyyaml); skipping content check.")
    sys.exit(0)

ROOT = os.path.abspath(
    os.environ.get("CLAUDE_PROJECT_DIR")
    or os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..")
)
TRACKS = os.path.join("content", "tracks")

KEBAB = re.compile(r"^[a-z0-9]+(?:-[a-z0-9]+)*$")
LESSON_DIR = re.compile(r"^(\d{2})-([a-z0-9]+(?:-[a-z0-9]+)*)$")
SECTIONS = ["Why it matters", "Picture", "Understand it simply", "Learn", "Do it", "Check yourself", "Interview angle"]
SIMPLE = "Understand it simply"  # docs/STYLE-EXPLAIN.md: heading is "## 💡 Understand it simply"


def norm_head(h: str) -> str:
    """Drop a leading emoji/symbol so '💡 Understand it simply' compares as 'Understand it simply'."""
    return re.sub(r"^[^\w(]+", "", h).strip()


def check_simple(body: str, r: str, rep) -> None:
    """Required parts of the 'Understand it simply' section (docs/STYLE-EXPLAIN.md)."""
    m = re.search(r"^## +[^\n]*Understand it simply[^\n]*$(.*?)(?=^## |\Z)", body, re.M | re.S)
    if not m:
        return  # missing section is already reported by the section-order check
    sec = m.group(1)
    head = re.search(r"^## +(.*)$", body[m.start():], re.M).group(1)
    if not head.startswith("\U0001F4A1"):
        rep.err(r, "heading must be exactly '## \U0001F4A1 Understand it simply'")
    prose = strip_fences(sec)
    fences = len(re.findall(r"^\s*(```|~~~)", sec, re.M)) // 2
    if "\U0001F3E0" not in prose or not re.search(r"real-life picture", prose, re.I):
        rep.err(r, "Understand it simply: missing '\U0001F3E0 Real-life picture' (one everyday analogy)")
    if len(re.findall(r"^\s*[-*]?\s*`?[^=\n]{1,40}`?\s+=\s+\S", prose, re.M)) < 2:
        rep.err(r, "Understand it simply: map at least 2 terms to the picture ('term = thing (what it does)')")
    if "\U0001F3AC" not in prose or not re.search(r"step by step", prose, re.I):
        rep.err(r, "Understand it simply: missing '\U0001F3AC What ... does, step by step' trace")
    if fences < 1:
        rep.err(r, "Understand it simply: the step-by-step trace must be a code block (command | state after it)")
    elif fences < 2:
        rep.warn(r, "Understand it simply: no options/modes table code block (fine only if the concept has no variants)")
    lines = sec.strip().splitlines()
    para = []
    for ln in reversed(lines):  # last paragraph (a wrapped what-if line spans several lines)
        if not ln.strip() or ln.lstrip().startswith(("```", "~~~")):
            break
        para.insert(0, ln.strip())
    last = " ".join(para)
    if not last:
        rep.err(r, "Understand it simply: end with one 'what if' line (the classic mistake and its effect)")
    elif not re.search(r"\b(without|if|forget|instead|what if|miss|skip|unless)\w*\b", last, re.I):
        rep.warn(r, "Understand it simply: last line should be a 'what if' (e.g. 'Without X, Y would happen.')")
LAB_KINDS = {"terminal", "cpp", "sql", "go", "design", "break-fix"}
QUIZ_TYPES = {"mcq", "short", "order"}
MODES = {"no-ai", "ai-pair"}
LESSON_FILES = ["lesson.md", "diagram.d2", "lab.yaml", "quiz.yaml", "interview.md"]
FM_KEYS = ["id", "title", "track", "level", "minutes", "prerequisites", "skills", "interview_modes"]


class Report:
    def __init__(self) -> None:
        self.items: list[dict] = []

    def err(self, path: str, msg: str) -> None:
        self.items.append({"path": path, "severity": "error", "message": msg})

    def warn(self, path: str, msg: str) -> None:
        self.items.append({"path": path, "severity": "warning", "message": msg})


def rel(path: str) -> str:
    return os.path.relpath(path, ROOT)


def load_yaml(path: str, rep: Report):
    try:
        with open(path, encoding="utf-8") as fh:
            return yaml.safe_load(fh)
    except yaml.YAMLError as exc:
        mark = getattr(exc, "problem_mark", None)
        where = f" (line {mark.line + 1})" if mark else ""
        rep.err(rel(path), f"invalid YAML{where}: {getattr(exc, 'problem', exc)}")
    except OSError as exc:
        rep.err(rel(path), f"cannot read: {exc}")
    return None


def read_text(path: str, rep: Report) -> str | None:
    try:
        with open(path, encoding="utf-8") as fh:
            return fh.read()
    except UnicodeDecodeError:
        rep.err(rel(path), "not valid UTF-8")
    except OSError as exc:
        rep.err(rel(path), f"cannot read: {exc}")
    return None


def strip_fences(text: str) -> str:
    out, fenced = [], False
    for line in text.splitlines():
        if line.lstrip().startswith(("```", "~~~")):
            fenced = not fenced
            out.append("")
            continue
        out.append("" if fenced else line)
    return "\n".join(out)


def non_english(text: str) -> str | None:
    """Return the first letter from a non-Latin script, if any (heuristic)."""
    for ch in text:
        if ord(ch) > 0x24F and unicodedata.category(ch).startswith("L"):
            return ch
    return None


def is_str_list(value) -> bool:
    return isinstance(value, list) and all(isinstance(v, str) for v in value)


def is_int(value) -> bool:
    return isinstance(value, int) and not isinstance(value, bool)


# ---------------------------------------------------------------- track level

def check_track(tdir: str, rep: Report, track_ids: set[str]) -> dict:
    tid = os.path.basename(tdir)
    tpath = os.path.join(tdir, "track.yaml")
    info = {"id": tid, "order": [], "lessons": {}}
    if not os.path.isfile(tpath):
        rep.err(rel(tdir), "missing track.yaml")
        data = None
    else:
        data = load_yaml(tpath, rep)
        if data is not None and not isinstance(data, dict):
            rep.err(rel(tpath), "track.yaml must be a mapping")
            data = None
    if data is not None:
        for key in ["id", "title", "summary", "order", "prerequisites"]:
            if key not in data:
                rep.err(rel(tpath), f"missing field '{key}'")
        if "id" in data and data["id"] != tid:
            rep.err(rel(tpath), f"id '{data['id']}' does not match folder name '{tid}'")
        for key in ["title", "summary"]:
            if key in data and not (isinstance(data[key], str) and data[key].strip()):
                rep.err(rel(tpath), f"'{key}' must be a non-empty string")
        order = data.get("order")
        if "order" in data:
            if not is_str_list(order):
                rep.err(rel(tpath), "'order' must be a list of lesson ids")
                order = []
            else:
                seen = set()
                for lid in order:
                    if lid in seen:
                        rep.err(rel(tpath), f"order lists '{lid}' twice")
                    seen.add(lid)
                    if not KEBAB.match(lid):
                        rep.err(rel(tpath), f"order entry '{lid}' is not kebab-case")
            info["order"] = order or []
        prereq = data.get("prerequisites")
        if "prerequisites" in data:
            if not is_str_list(prereq):
                rep.err(rel(tpath), "'prerequisites' must be a list of track ids")
            else:
                for p in prereq:
                    if p == tid:
                        rep.err(rel(tpath), "track lists itself as a prerequisite")
                    elif p not in track_ids:
                        rep.warn(rel(tpath), f"prerequisite track '{p}' does not exist yet")

    order = info["order"]
    for name in sorted(os.listdir(tdir)):
        path = os.path.join(tdir, name)
        if not os.path.isdir(path) or name.startswith("."):
            continue
        m = LESSON_DIR.match(name)
        if not m:
            rep.err(rel(path), "lesson folder must be named NN-<lesson-id> (e.g. 06-linux-permissions)")
            continue
        num, lid = int(m.group(1)), m.group(2)
        if data is not None:
            if lid not in order:
                rep.err(rel(path), f"lesson '{lid}' is not listed in track.yaml order")
            elif order.index(lid) + 1 != num:
                rep.warn(rel(path), f"folder number {num:02d} but '{lid}' is #{order.index(lid) + 1} in order")
        info["lessons"][lid] = path
    todo = [lid for lid in order if lid not in info["lessons"]]
    if todo:
        shown = ", ".join(todo[:6]) + (f", ... (+{len(todo) - 6})" if len(todo) > 6 else "")
        rep.warn(rel(tpath), f"{len(todo)} order entr{'y' if len(todo) == 1 else 'ies'} without a lesson folder yet: {shown}")
    return info


# --------------------------------------------------------------- lesson level

def check_lesson(ldir: str, track_id: str, folder_id: str, rep: Report) -> dict | None:
    for fname in LESSON_FILES:
        if not os.path.isfile(os.path.join(ldir, fname)):
            rep.err(rel(os.path.join(ldir, fname)), "missing file")
    fm = check_lesson_md(os.path.join(ldir, "lesson.md"), ldir, track_id, folder_id, rep)
    modes = set(fm.get("interview_modes") or []) if isinstance(fm, dict) and is_str_list(fm.get("interview_modes")) else set()
    if os.path.isfile(os.path.join(ldir, "lab.yaml")):
        check_lab(os.path.join(ldir, "lab.yaml"), ldir, rep)
    if os.path.isfile(os.path.join(ldir, "quiz.yaml")):
        check_quiz(os.path.join(ldir, "quiz.yaml"), rep)
    if os.path.isfile(os.path.join(ldir, "interview.md")):
        check_interview(os.path.join(ldir, "interview.md"), modes, rep)
    for fname in os.listdir(ldir):
        if fname.endswith(".d2"):
            p = os.path.join(ldir, fname)
            if os.path.getsize(p) == 0:
                rep.err(rel(p), "diagram is empty")
    return fm


def check_lesson_md(path: str, ldir: str, track_id: str, folder_id: str, rep: Report):
    if not os.path.isfile(path):
        return None
    text = read_text(path, rep)
    if text is None:
        return None
    r = rel(path)
    m = re.match(r"^---\s*\n(.*?)\n---\s*\n?(.*)$", text, re.S)
    if not m:
        rep.err(r, "missing YAML frontmatter between --- lines at the top")
        return None
    try:
        fm = yaml.safe_load(m.group(1)) or {}
    except yaml.YAMLError as exc:
        rep.err(r, f"invalid frontmatter YAML: {getattr(exc, 'problem', exc)}")
        return None
    if not isinstance(fm, dict):
        rep.err(r, "frontmatter must be a mapping")
        return None
    body = m.group(2)

    for key in FM_KEYS:
        if key not in fm:
            rep.err(r, f"frontmatter missing '{key}'")
    lid = fm.get("id")
    if lid is not None:
        if not (isinstance(lid, str) and KEBAB.match(lid)):
            rep.err(r, "id must be kebab-case")
        elif lid != folder_id:
            rep.err(r, f"id '{lid}' does not match folder id '{folder_id}'")
    if "title" in fm and not (isinstance(fm["title"], str) and fm["title"].strip()):
        rep.err(r, "title must be a non-empty string")
    if "track" in fm and fm["track"] != track_id:
        rep.err(r, f"track '{fm['track']}' does not match track folder '{track_id}'")
    if "level" in fm and not (is_int(fm["level"]) and 0 <= fm["level"] <= 3):
        rep.err(r, "level must be an integer 0-3")
    if "minutes" in fm and not (is_int(fm["minutes"]) and fm["minutes"] > 0):
        rep.err(r, "minutes must be a positive integer")
    if "prerequisites" in fm and not is_str_list(fm["prerequisites"]):
        rep.err(r, "prerequisites must be a list of lesson ids ([] if none)")
    if "skills" in fm:
        sk = fm["skills"]
        if not is_str_list(sk) or not sk:
            rep.err(r, "skills must be a non-empty list of skill ids")
        else:
            for s in sk:
                if not KEBAB.match(s):
                    rep.err(r, f"skill id '{s}' is not kebab-case")
    if "interview_modes" in fm:
        im = fm["interview_modes"]
        if not is_str_list(im) or not im:
            rep.err(r, "interview_modes must be a non-empty list")
        else:
            bad = [x for x in im if x not in MODES]
            if bad:
                rep.err(r, f"interview_modes has unknown value(s) {bad}; allowed: no-ai, ai-pair")

    plain = strip_fences(body)
    heads = [norm_head(h) for h in re.findall(r"^## +(.+?)\s*$", plain, re.M)]
    if heads != SECTIONS:
        missing = [s for s in SECTIONS if s not in heads]
        extra = [h for h in heads if h not in SECTIONS]
        detail = []
        if missing:
            detail.append(f"missing {missing}")
        if extra:
            detail.append(f"unexpected {extra}")
        if not missing and not extra:
            detail.append(f"wrong order {heads}")
        rep.err(r, "body sections must be exactly " + " > ".join(SECTIONS) + " (" + "; ".join(detail) + ")")
    check_simple(body, r, rep)
    pic = re.search(r"^## +Picture\s*$(.*?)(?=^## |\Z)", plain, re.M | re.S)
    if pic and "![diagram](diagram.d2)" not in pic.group(1):
        rep.err(r, "Picture section must embed ![diagram](diagram.d2)")
    for ref in re.findall(r"\]\(([^)\s]+\.d2)\)", plain):
        if "/" in ref or ".." in ref:
            rep.err(r, f"diagram ref '{ref}' must be a file in the lesson folder")
        elif ref != "diagram.d2" and not os.path.isfile(os.path.join(ldir, ref)):
            rep.err(r, f"diagram '{ref}' referenced but not found")
    ch = non_english(text)
    if ch:
        rep.warn(r, f"non-English letter '{ch}' found (content must be English only)")
    return fm


def check_lab(path: str, ldir: str, rep: Report) -> None:
    data = load_yaml(path, rep)
    r = rel(path)
    if data is None:
        return
    if not isinstance(data, dict):
        rep.err(r, "lab.yaml must be a mapping")
        return
    if not (isinstance(data.get("id"), str) and KEBAB.match(data["id"])):
        rep.err(r, "missing or non-kebab-case 'id'")
    kind = data.get("kind")
    if kind not in LAB_KINDS:
        rep.err(r, f"kind must be one of {sorted(LAB_KINDS)}")
    steps = data.get("steps")
    if steps is not None:
        if not isinstance(steps, list) or not steps:
            rep.err(r, "steps must be a non-empty list")
            steps = []
        for i, st in enumerate(steps, 1):
            if not isinstance(st, dict):
                rep.err(r, f"step {i} must be a mapping")
                continue
            if not (isinstance(st.get("prompt"), str) and st["prompt"].strip()):
                rep.err(r, f"step {i} missing 'prompt'")
            if kind in {"terminal", "sql", "go"} and not (isinstance(st.get("check"), str) and st["check"].strip()):
                rep.err(r, f"step {i} missing 'check' (shell command, exit 0 = pass)")
            elif kind == "design" and "check" not in st and "rubric" not in st:
                rep.warn(r, f"step {i} has no 'check' or 'rubric'")
    if kind == "cpp":
        if not steps:
            if not data.get("starter"):
                rep.err(r, "cpp lab needs 'starter' (or steps)")
            tests = data.get("tests")
            if not isinstance(tests, list) or not tests:
                rep.err(r, "cpp lab needs 'tests': list of {input, expected}")
            else:
                for i, t in enumerate(tests, 1):
                    if not (isinstance(t, dict) and "input" in t and "expected" in t):
                        rep.err(r, f"test {i} must have 'input' and 'expected'")
        starter = data.get("starter")
        if isinstance(starter, str) and "/" not in starter and not os.path.isfile(os.path.join(ldir, starter)):
            rep.warn(r, f"starter '{starter}' not found in lesson folder")
    elif kind == "break-fix":
        for key in ["setup", "goal", "check"]:
            if not data.get(key) and not steps:
                rep.err(r, f"break-fix lab needs '{key}'")
    elif kind in {"terminal", "sql", "go", "design"} and not steps:
        rep.err(r, f"{kind} lab needs 'steps'")


def check_quiz(path: str, rep: Report) -> None:
    data = load_yaml(path, rep)
    r = rel(path)
    if data is None:
        return
    qs = data.get("questions") if isinstance(data, dict) else None
    if not isinstance(qs, list) or not qs:
        rep.err(r, "needs a non-empty 'questions' list")
        return
    for i, q in enumerate(qs, 1):
        if not isinstance(q, dict):
            rep.err(r, f"question {i} must be a mapping")
            continue
        qt = q.get("type")
        if qt not in QUIZ_TYPES:
            rep.err(r, f"question {i}: type must be mcq, short or order")
        for key in ["q", "explain"]:
            if not (isinstance(q.get(key), str) and q[key].strip()):
                rep.err(r, f"question {i}: missing '{key}'")
        if "answer" not in q:
            rep.err(r, f"question {i}: missing 'answer'")
            continue
        ans, opts = q["answer"], q.get("options")
        if qt == "mcq":
            if not isinstance(opts, list) or len(opts) < 2:
                rep.err(r, f"question {i}: mcq needs 'options' (2 or more)")
            elif not (is_int(ans) and 0 <= ans < len(opts)):
                rep.err(r, f"question {i}: answer must be an option index 0-{len(opts) - 1}")
        elif qt == "order":
            if not isinstance(opts, list) or len(opts) < 2:
                rep.err(r, f"question {i}: order needs 'options' (2 or more)")
            elif not (isinstance(ans, list) and sorted(a for a in ans if is_int(a)) == list(range(len(opts)))
                      and len(ans) == len(opts)):
                rep.err(r, f"question {i}: order answer must list every option index once")
        elif qt == "short":
            if isinstance(ans, (list, dict)) or str(ans).strip() == "":
                rep.err(r, f"question {i}: short answer must be text")


def check_interview(path: str, modes: set[str], rep: Report) -> None:
    text = read_text(path, rep)
    r = rel(path)
    if text is None:
        return
    plain = strip_fences(text)
    parts = re.split(r"^### Q:", plain, flags=re.M)
    if len(parts) < 2:
        rep.err(r, "needs at least one '### Q:' heading")
        return
    for i, part in enumerate(parts[1:], 1):
        title = part.splitlines()[0].strip()[:50] if part.strip() else ""
        label = f"Q{i} '{title}'"
        mm = re.search(r"^\*\*Mode:\*\*\s*([a-z-]+)", part, re.M)
        if not mm:
            rep.err(r, f"{label}: missing '**Mode:** no-ai|ai-pair'")
        elif mm.group(1) not in MODES:
            rep.err(r, f"{label}: mode '{mm.group(1)}' must be no-ai or ai-pair")
        elif modes and mm.group(1) not in modes:
            rep.warn(r, f"{label}: mode '{mm.group(1)}' not in lesson interview_modes")
        if not re.search(r"^\*\*Follow-ups:\*\*", part, re.M):
            rep.err(r, f"{label}: missing '**Follow-ups:**'")
        else:
            fu = part.split("**Follow-ups:**", 1)[1]
            if not re.search(r"^\s*[-*] +\S", fu, re.M):
                rep.err(r, f"{label}: Follow-ups list is empty")
    ch = non_english(text)
    if ch:
        rep.warn(r, f"non-English letter '{ch}' found (content must be English only)")


# ----------------------------------------------------------------------- main

def changed_paths() -> list[str] | None:
    try:
        out = subprocess.run(
            ["git", "-C", ROOT, "status", "--porcelain", "--untracked-files=all", "--", TRACKS],
            capture_output=True, text=True, timeout=20,
        )
    except (OSError, subprocess.SubprocessError):
        return None
    if out.returncode != 0:
        return None
    paths = []
    for line in out.stdout.splitlines():
        p = line[3:]
        if " -> " in p:
            p = p.split(" -> ", 1)[1]
        paths.append(p.strip().strip('"'))
    return paths


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--changed", action="store_true", help="only lessons/tracks changed per git status")
    ap.add_argument("--track", help="only this track id")
    ap.add_argument("--json", action="store_true", help="JSON output")
    args = ap.parse_args()

    tracks_root = os.path.join(ROOT, TRACKS)
    rep = Report()
    track_dirs = []
    if os.path.isdir(tracks_root):
        track_dirs = sorted(
            os.path.join(tracks_root, d) for d in os.listdir(tracks_root)
            if os.path.isdir(os.path.join(tracks_root, d)) and not d.startswith(".")
        )
    if not track_dirs:
        if args.json:
            print(json.dumps({"tracks": 0, "lessons": 0, "items": []}))
        else:
            print("no tracks")
        return 0

    track_ids = {os.path.basename(t) for t in track_dirs}
    infos = [check_track(t, rep, track_ids) for t in track_dirs]

    lesson_fms: dict[str, tuple[str, dict]] = {}
    planned: set[str] = set()
    n_lessons = 0
    for info in infos:
        planned.update(info["order"])
        for lid, ldir in info["lessons"].items():
            n_lessons += 1
            fm = check_lesson(ldir, info["id"], lid, rep)
            if isinstance(fm, dict) and isinstance(fm.get("id"), str):
                fid = fm["id"]
                if fid in lesson_fms:
                    rep.err(rel(os.path.join(ldir, "lesson.md")),
                            f"duplicate lesson id '{fid}' (also {lesson_fms[fid][0]})")
                else:
                    lesson_fms[fid] = (rel(os.path.join(ldir, "lesson.md")), fm)
    # order lists across tracks must not collide either
    owner: dict[str, str] = {}
    for info in infos:
        for lid in info["order"]:
            if lid in owner and owner[lid] != info["id"]:
                rep.err(f"{TRACKS}/{info['id']}/track.yaml", f"lesson id '{lid}' also in track '{owner[lid]}'")
            owner.setdefault(lid, info["id"])
    for fid, (path, fm) in lesson_fms.items():
        prereq = fm.get("prerequisites")
        if not is_str_list(prereq):
            continue
        for p in prereq:
            if p == fid:
                rep.err(path, "lesson lists itself as a prerequisite")
            elif p not in lesson_fms and p not in planned:
                rep.err(path, f"prerequisite '{p}' is not a known lesson id")
            elif p not in lesson_fms:
                rep.warn(path, f"prerequisite '{p}' is planned but not written yet")

    # scope filter
    scope: list[str] | None = None
    note = ""
    if args.track:
        if args.track not in track_ids:
            print(f"unknown track '{args.track}'; have: {', '.join(sorted(track_ids))}")
            return 1
        scope = [f"{TRACKS}/{args.track}/"]
    if args.changed:
        ch = changed_paths()
        if ch is None:
            note = "(git status unavailable: checked everything)"
        else:
            prefixes = set()
            for p in ch:
                parts = p.split("/")
                if len(parts) >= 4 and parts[:2] == ["content", "tracks"]:
                    if LESSON_DIR.match(parts[3]):
                        prefixes.add("/".join(parts[:4]) + "/")
                    else:
                        prefixes.add("/".join(parts[:3]) + "/")
                elif len(parts) == 3 and parts[:2] == ["content", "tracks"]:
                    prefixes.add("/".join(parts[:3]) + "/")
            if scope is not None:
                prefixes = {p for p in prefixes if any(p.startswith(s) for s in scope)}
            scope = sorted(prefixes)
            if not scope:
                if args.json:
                    print(json.dumps({"tracks": len(track_dirs), "lessons": n_lessons, "items": [], "note": "no changed content"}))
                else:
                    print("no changed content")
                return 0
    items = rep.items
    if scope is not None:
        items = [it for it in items if any((it["path"] + "/").startswith(s) or it["path"].startswith(s) for s in scope)]

    errors = [it for it in items if it["severity"] == "error"]
    warnings = [it for it in items if it["severity"] == "warning"]
    if args.json:
        print(json.dumps({"tracks": len(track_dirs), "lessons": n_lessons, "scope": scope,
                          "errors": len(errors), "warnings": len(warnings), "items": items}, indent=2))
    else:
        for it in errors:
            print(f"{it['path']}: {it['message']}")
        for it in warnings:
            print(f"{it['path']}: warning: {it['message']}")
        where = "all" if scope is None else ", ".join(scope)
        print(f"content_check: {len(track_dirs)} track(s), {n_lessons} lesson(s); scope {where}; "
              f"{len(errors)} error(s), {len(warnings)} warning(s) {note}".rstrip())
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
