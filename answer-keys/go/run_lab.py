#!/usr/bin/env python3
"""Reference runner for Go-backend track labs.

For every lab:
  1. start a fresh container for its env (offline: --network none)
  2. run `setup` (bash -e, cwd /lab)
  3. every step check (or the top-level check for break-fix) must FAIL
     (unless the step says may_pass_early: true)
  4. apply the reference solution from solutions/<lesson-folder>/:
       files/   copied over /lab (same relative paths)
       solve.sh run with bash -e in /lab after the copy (optional)
  5. every check must PASS (this is the final-state run: all checks, once)
  6. tamper test: if the lab keeps pristine tests in /var/lib/lab-check,
     the checks must restore them (a learner cannot pass by editing tests)

Usage:
  python3 -I run_lab.py LESSON_DIR [LESSON_DIR ...] [-j 3] [--keep]
  (run from content/tracks/go-backend, or pass full paths)
Prints RESULT: PASS|FAIL per lab, exit 1 if any FAIL.
"""
import argparse
import concurrent.futures as cf
import os
import subprocess
import sys
import time
import uuid

import yaml

HERE = os.path.dirname(os.path.abspath(__file__))
SOL_DIR = os.path.join(HERE, "solutions")

ENVS = {
    "go:1.26": {"image": "fromscratch/lab-go:dev", "run": ["sleep", "infinity"], "pg": False},
    "go:1.26-postgres-17": {"image": "fromscratch/lab-go-pg:dev", "run": [], "pg": True},
}
CHECK_TIMEOUT = 60


def sh(args, timeout=None, inp=None):
    return subprocess.run(args, capture_output=True, text=True, timeout=timeout, input=inp)


def dexec(name, script, flags="-c", timeout=CHECK_TIMEOUT):
    try:
        r = sh(["docker", "exec", "-i", "-w", "/lab", name, "bash", flags, script], timeout=timeout)
        return r.returncode, (r.stdout + r.stderr)
    except subprocess.TimeoutExpired:
        return 124, "TIMEOUT"


def run_one(ldir, keep=False):
    log = []
    lab_path = os.path.join(ldir, "lab.yaml")
    folder = os.path.basename(os.path.normpath(ldir))
    with open(lab_path, encoding="utf-8") as fh:
        lab = yaml.safe_load(fh)
    env = ENVS.get(lab.get("env"))
    if not env:
        return False, [f"{folder}: unknown env {lab.get('env')!r}"]
    sol = os.path.join(SOL_DIR, folder)
    if not os.path.isdir(sol):
        return False, [f"{folder}: no solution dir {sol}"]
    name = "golab-" + uuid.uuid4().hex[:10]
    ok = True
    try:
        r = sh(["docker", "run", "-d", "--network", "none", "--name", name, env["image"]] + env["run"], timeout=120)
        if r.returncode != 0:
            return False, [f"{folder}: docker run failed: {r.stderr}"]
        if env["pg"]:
            for _ in range(120):
                logs = sh(["docker", "logs", name]).stdout + sh(["docker", "logs", name]).stderr
                if "init process complete" in logs:
                    break
                time.sleep(0.5)
            for _ in range(60):
                if dexec(name, "pg_isready -q -h localhost")[0] == 0:
                    break
                time.sleep(0.5)
        dexec(name, "mkdir -p /lab")
        setup = lab.get("setup") or ""
        if setup.strip():
            code, out = dexec(name, setup, "-ec", timeout=180)
            if code != 0:
                return False, [f"{folder}: setup failed ({code}):\n{out[-3000:]}"]
        if lab.get("kind") == "break-fix":
            checks = [("top", lab["check"], bool(lab.get("may_pass_early")))]
        else:
            checks = [(f"step{i}", s["check"], bool(s.get("may_pass_early"))) for i, s in enumerate(lab["steps"], 1)]
        for label, chk, early in checks:
            code, out = dexec(name, chk)
            if code == 0 and not early:
                ok = False
                log.append(f"  {label}: check PASSED before solution (should fail)")
            else:
                log.append(f"  {label}: fails before solution: ok")
        files = os.path.join(sol, "files")
        if os.path.isdir(files):
            r = sh(["docker", "cp", files + "/.", f"{name}:/lab/"])
            if r.returncode != 0:
                return False, [f"{folder}: docker cp failed {r.stderr}"]
        solve = os.path.join(sol, "solve.sh")
        if os.path.isfile(solve):
            with open(solve, encoding="utf-8") as fh:
                code, out = dexec(name, fh.read(), "-ec", timeout=180)
            if code != 0:
                ok = False
                log.append(f"  solve.sh failed ({code}):\n{out[-3000:]}")
        for label, chk, _ in checks:
            t0 = time.time()
            code, out = dexec(name, chk)
            dt = time.time() - t0
            if code == 0:
                log.append(f"  {label}: passes after solution ({dt:.1f}s)")
            else:
                ok = False
                log.append(f"  {label}: FAILS after solution ({code}, {dt:.1f}s):\n{out[-2500:]}")
        # tamper test: break every protected test file, checks must still pass (they restore them)
        code, _ = dexec(name, "ls /var/lib/lab-check/*_test.go >/dev/null 2>&1")
        if code == 0:
            dexec(name, "for f in /var/lib/lab-check/*_test.go; do b=$(basename $f); "
                        "[ -f /lab/$b ] && printf 'package main\\n' > /lab/$b || true; done")
            for label, chk, _ in checks:
                code, out = dexec(name, chk)
                if code != 0:
                    ok = False
                    log.append(f"  {label}: tamper test FAILED (check does not restore tests):\n{out[-1500:]}")
            log.append("  tamper test done")
    finally:
        if not keep:
            sh(["docker", "rm", "-f", "-v", name])
        else:
            log.append(f"  kept container {name}")
    return ok, log


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("lessons", nargs="+")
    ap.add_argument("-j", type=int, default=3)
    ap.add_argument("--keep", action="store_true")
    a = ap.parse_args()
    bad = 0
    with cf.ThreadPoolExecutor(max_workers=a.j) as ex:
        futs = {ex.submit(run_one, l, a.keep): l for l in a.lessons}
        for f in cf.as_completed(futs):
            l = futs[f]
            try:
                ok, log = f.result()
            except Exception as e:  # noqa
                ok, log = False, [repr(e)]
            print(f"== {os.path.basename(os.path.normpath(l))}")
            print("\n".join(log))
            print("RESULT:", "PASS" if ok else "FAIL")
            bad += 0 if ok else 1
    sys.exit(1 if bad else 0)


if __name__ == "__main__":
    main()
