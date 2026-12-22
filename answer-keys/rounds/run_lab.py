#!/usr/bin/env python3
"""Reference runner for Interview rounds labs.

envs: docker:ubuntu-24.04 (ubuntu:24.04, --init, root, /lab, OFFLINE after setup; a step with
internet: true gets the network back for that step) and docker:postgres-17 (as the DBMS track).
Per lab: setup -> for each step with a check: check must FAIL (unless may_pass_early),
reference solution runs, check must PASS. break-fix (top-level check): check fails ->
solution -> passes. Then FINAL STATE: every check runs again and must pass.
Steps with no check (rubric-only) are skipped. If setup embeds roundcheck it must match roundcheck.py.

Usage: python3 run_lab.py LESSON_DIR [...] [-j 4] [--keep] [-v]
Solutions: solutions/<lesson-folder>.yaml -> steps: ["bash" or null, ...] (one per step), solution: "bash" (break-fix)
"""
import argparse, concurrent.futures as cf, os, re, subprocess, sys, time, uuid
import yaml

HERE = os.path.dirname(os.path.abspath(__file__))
SOL = os.path.join(HERE, "solutions")
CANON = open(os.path.join(HERE, "roundcheck.py")).read().strip()
PGENV = ["-e", "PGUSER=postgres", "-e", "PGDATABASE=lab", "-e", "LANG=C.UTF-8"]


def sh(cmd, timeout=120):
    return subprocess.run(cmd, capture_output=True, text=True, timeout=timeout)


def run_lab(ldir, keep=False):
    folder = os.path.basename(os.path.normpath(ldir))
    lab = yaml.safe_load(open(os.path.join(ldir, "lab.yaml")))
    sp = os.path.join(SOL, folder + ".yaml")
    if not os.path.exists(sp):
        return folder, False, ["no solution file " + sp]
    sol = yaml.safe_load(open(sp)) or {}
    env = lab.get("env", "")
    pg = env == "docker:postgres-17"
    setup = lab.get("setup", "") or ""
    if "<<'ROUNDCHECK'" in setup:
        m = re.search(r"<<'ROUNDCHECK'\n(.*?)\n[ \t]*ROUNDCHECK", setup, re.S)
        if not m or m.group(1).strip() != CANON:
            return folder, False, ["embedded roundcheck differs from roundcheck.py (run sync_roundcheck.py)"]
    name = "irlab-" + folder[:20] + "-" + uuid.uuid4().hex[:6]
    xenv = PGENV if pg else []

    def dexec(script, timeout=60):
        try:
            r = sh(["docker", "exec", "-w", "/lab", *xenv, name, "bash", "-c", "umask 022; " + script], timeout=timeout)
            return r.returncode, (r.stdout + r.stderr)[-1500:]
        except subprocess.TimeoutExpired:
            return 124, "TIMEOUT"

    def net(on):
        if not pg:
            sh(["docker", "network", "connect" if on else "disconnect", "bridge", name])

    log, ok = [], True
    try:
        if pg:
            r = sh(["docker", "run", "-d", "--name", name, "-e", "POSTGRES_HOST_AUTH_METHOD=trust",
                    "-e", "POSTGRES_DB=lab", "postgres:17"])
            if r.returncode:
                return folder, False, [r.stderr]
            t0 = time.time()
            while True:
                lg = sh(["docker", "logs", name])
                if "init process complete" in lg.stdout + lg.stderr:
                    sh(["docker", "exec", name, "bash", "-c", "mkdir -p /lab && chmod 755 /lab"])
                    if dexec("psql -tAc 'select 1'", 10)[0] == 0:
                        break
                if time.time() - t0 > 90:
                    return folder, False, ["postgres did not start"]
                time.sleep(1)
        else:
            r = sh(["docker", "run", "-d", "--init", "--name", name, "-w", "/lab", "ubuntu:24.04", "sleep", "infinity"])
            if r.returncode:
                return folder, False, [r.stderr]
            sh(["docker", "exec", name, "mkdir", "-p", "/lab"])
        if setup:
            code, out = dexec("set -e\n" + setup, timeout=900)
            if code:
                return folder, False, ["setup failed: " + out]
        net(False)
        pairs = []
        steps = lab.get("steps") or []
        fixes = sol.get("steps") or []
        if steps and len(fixes) != len(steps):
            return folder, False, [f"{len(steps)} steps but {len(fixes)} solutions"]
        for st, fx in zip(steps, fixes):
            pairs.append((st, fx))
        if lab.get("check"):
            pairs.append(({"check": lab["check"]}, sol.get("solution")))
        for i, (st, fix) in enumerate(pairs, 1):
            if st.get("internet"):
                net(True)
            chk = st.get("check")
            if not chk:
                if fix:
                    code, out = dexec(fix, 300)
                    if code:
                        ok = False; log.append(f"step {i}: solution failed: {out}")
                log.append(f"step {i}: rubric only")
                continue
            code, out = dexec(chk)
            if code == 0 and not st.get("may_pass_early"):
                ok = False; log.append(f"step {i}: check PASSED before solution")
            if not fix:
                ok = False; log.append(f"step {i}: no solution")
            else:
                code, out = dexec(fix, 300)
                if code:
                    ok = False; log.append(f"step {i}: solution failed: {out}")
            code, out = dexec(chk)
            if code:
                ok = False; log.append(f"step {i}: check FAILED after solution: {out}")
            else:
                log.append(f"step {i}: ok")
            if st.get("internet"):
                net(False)
        for i, (st, _) in enumerate(pairs, 1):
            if st.get("check"):
                code, out = dexec(st["check"])
                if code:
                    ok = False; log.append(f"final state: step {i} check FAILED: {out}")
        log.append("final state: done")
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
