#!/usr/bin/env python3
"""Reference runner for System design labs (env: docker:ubuntu-24.04).

Per lab: fresh ubuntu:24.04 (--init, root, /lab), setup online, then OFFLINE
(network disconnected; steps with internet: true get it back for that step).
Every step: check must FAIL (unless may_pass_early), solution runs, check must PASS.
Then the FINAL-STATE pass: every check runs again and must pass.
Also verifies the embedded labcheck helper matches ../labcheck.py.

Usage: python3 run_lab.py LESSON_DIR [...] [-j 4] [--keep]
Solutions: solutions/<lesson-folder>.yaml  ->  steps: ["bash", ...]
"""
import argparse, concurrent.futures as cf, os, re, subprocess, sys, uuid
import yaml

HERE = os.path.dirname(os.path.abspath(__file__))
SOL = os.path.join(HERE, "solutions")
CANON = open(os.path.join(HERE, "labcheck.py")).read().strip()


def sh(cmd, timeout=120):
    return subprocess.run(cmd, capture_output=True, text=True, timeout=timeout)


def dexec(name, script, timeout=60):
    try:
        r = sh(["docker", "exec", "-w", "/lab", name, "bash", "-c", script], timeout=timeout)
        return r.returncode, (r.stdout + r.stderr)[-1500:]
    except subprocess.TimeoutExpired:
        return 124, "TIMEOUT"


def net(name, on):
    sh(["docker", "network", "connect" if on else "disconnect", "bridge", name])


def run_lab(ldir, keep=False):
    folder = os.path.basename(os.path.normpath(ldir))
    lab = yaml.safe_load(open(os.path.join(ldir, "lab.yaml")))
    sp = os.path.join(SOL, folder + ".yaml")
    if not os.path.exists(sp):
        return folder, False, ["no solution file " + sp]
    sol = yaml.safe_load(open(sp))
    setup = lab.get("setup", "")
    m = re.search(r"<<'LABCHECK'\n(.*?)\nLABCHECK", setup, re.S)
    if not m or m.group(1).strip() != CANON:
        return folder, False, ["embedded labcheck missing or differs from labcheck.py (run sync_labcheck.py)"]
    steps = lab["steps"]
    if len(sol["steps"]) != len(steps):
        return folder, False, [f"{len(steps)} steps but {len(sol['steps'])} solutions"]
    name = "sdlab-" + folder[:20] + "-" + uuid.uuid4().hex[:6]
    log, ok = [], True
    try:
        r = sh(["docker", "run", "-d", "--init", "--name", name, "-w", "/lab", "ubuntu:24.04", "sleep", "infinity"])
        if r.returncode:
            return folder, False, [r.stderr]
        sh(["docker", "exec", name, "mkdir", "-p", "/lab"])
        code, out = dexec(name, "set -e\n" + setup, timeout=600)
        if code:
            return folder, False, ["setup failed: " + out]
        net(name, False)
        for i, (st, fix) in enumerate(zip(steps, sol["steps"]), 1):
            if st.get("internet"):
                net(name, True)
            code, out = dexec(name, st["check"])
            if code == 0 and not st.get("may_pass_early"):
                ok = False; log.append(f"step {i}: check PASSED before solution")
            code, out = dexec(name, fix, timeout=300)
            if code:
                ok = False; log.append(f"step {i}: solution failed: {out}")
            code, out = dexec(name, st["check"])
            if code:
                ok = False; log.append(f"step {i}: check FAILED after solution: {out}")
            else:
                log.append(f"step {i}: ok")
            if st.get("internet"):
                net(name, False)
        for i, st in enumerate(steps, 1):
            code, out = dexec(name, st["check"])
            if code:
                ok = False; log.append(f"final state: step {i} check FAILED: {out}")
    except Exception as e:  # noqa
        return folder, False, [f"error: {e}"]
    finally:
        if not keep:
            sh(["docker", "rm", "-f", name])
    return folder, ok, log


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("dirs", nargs="+")
    ap.add_argument("-j", type=int, default=4)
    ap.add_argument("--keep", action="store_true")
    ap.add_argument("-v", action="store_true")
    a = ap.parse_args()
    bad = 0
    with cf.ThreadPoolExecutor(a.j) as ex:
        for folder, ok, log in ex.map(lambda d: run_lab(d, a.keep), a.dirs):
            print(("PASS " if ok else "FAIL ") + folder, flush=True)
            if not ok or a.v:
                bad += (not ok)
                for line in log:
                    print("   ", line)
    sys.exit(1 if bad else 0)


if __name__ == "__main__":
    main()
