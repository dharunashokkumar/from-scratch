#!/usr/bin/env python3
"""Reference runner for DBMS track labs (env: docker:postgres-17).

For every lab: start a fresh postgres:17 container, run setup, then for every
step: check must FAIL, run the reference solution, check must PASS.
break-fix labs: setup -> check fails -> solution -> check passes.

Usage:
  python3 run_lab.py LESSON_DIR [LESSON_DIR ...] [-j 4] [--keep]
Solutions live in /mnt/project-files/dbms-verify/solutions/<lesson-folder>.yaml:
  steps: ["bash for step 1", "bash for step 2", ...]   # sql labs
  solution: "bash"                                      # break-fix labs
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
IMAGE = "postgres:17"
PG_ARGS = [
    "-c", "shared_preload_libraries=pg_stat_statements",
    "-c", "logging_collector=on",
    "-c", "log_lock_waits=on",
]
ENV = ["-e", "PGUSER=postgres", "-e", "PGDATABASE=lab", "-e", "LANG=C.UTF-8"]


def sh(cmd, timeout=120, inp=None):
    return subprocess.run(cmd, capture_output=True, text=True, timeout=timeout, input=inp)


def dexec(name, script, timeout=60):
    try:
        r = sh(["docker", "exec", "-i", "-w", "/lab", *ENV, name, "bash", "-c", "umask 022; " + script], timeout=timeout)
        return r.returncode, (r.stdout + r.stderr)[-1500:]
    except subprocess.TimeoutExpired:
        return 124, "TIMEOUT"


def start(name):
    r = sh(["docker", "run", "-d", "--name", name, "-e", "POSTGRES_HOST_AUTH_METHOD=trust",
            "-e", "POSTGRES_DB=lab", IMAGE, *PG_ARGS])
    if r.returncode:
        raise RuntimeError(r.stderr)
    t0 = time.time()
    while time.time() - t0 < 90:
        logs = sh(["docker", "logs", name]).stdout + sh(["docker", "logs", name]).stderr
        if "init process complete" in logs:
            sh(["docker", "exec", name, "bash", "-c", "mkdir -p /lab && chmod 755 /lab"])
            code, _ = dexec(name, "psql -tAc 'select 1'", timeout=10)
            if code == 0:
                return
        time.sleep(1)
    raise RuntimeError("postgres did not start")


def run_lab(ldir, keep=False):
    folder = os.path.basename(os.path.normpath(ldir))
    lab = yaml.safe_load(open(os.path.join(ldir, "lab.yaml")))
    sol_path = os.path.join(SOL_DIR, folder + ".yaml")
    if not os.path.exists(sol_path):
        return folder, False, ["no solution file " + sol_path]
    sol = yaml.safe_load(open(sol_path))
    name = "dbmslab-" + folder[:20] + "-" + uuid.uuid4().hex[:6]
    log = []
    ok = True
    try:
        start(name)
        if lab.get("setup"):
            code, out = dexec(name, "set -e\n" + lab["setup"], timeout=600)
            if code:
                return folder, False, ["setup failed: " + out]
        if lab["kind"] == "break-fix" and not lab.get("steps"):
            pairs = [({"check": lab["check"]}, sol["solution"])]
        else:
            pairs = list(zip(lab["steps"], sol["steps"]))
            if len(sol["steps"]) != len(lab["steps"]):
                return folder, False, [f"{len(lab['steps'])} steps but {len(sol['steps'])} solutions"]
        for i, (st, fix) in enumerate(pairs, 1):
            code, out = dexec(name, st["check"])
            if code == 0 and not st.get("may_pass_early"):
                ok = False
                log.append(f"step {i}: check PASSED before solution")
            code, out = dexec(name, fix, timeout=300)
            if code:
                ok = False
                log.append(f"step {i}: solution failed: {out}")
            code, out = dexec(name, st["check"])
            if code:
                ok = False
                log.append(f"step {i}: check FAILED after solution: {out}")
            else:
                log.append(f"step {i}: ok")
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
    a = ap.parse_args()
    bad = 0
    with cf.ThreadPoolExecutor(a.j) as ex:
        for folder, ok, log in ex.map(lambda d: run_lab(d, a.keep), a.dirs):
            print(("PASS " if ok else "FAIL ") + folder)
            if not ok:
                bad += 1
                for line in log:
                    print("   ", line)
    sys.exit(1 if bad else 0)


if __name__ == "__main__":
    main()
