#!/usr/bin/env python3
"""Verify Cloud-track labs inside the cloud-sim lab env.

Usage: python3 -I /mnt/project-files/cloud-verify/run_lab.py <lesson-dir> [...]
       (run from content/tracks/cloud, or pass full paths)

Lab env = image fromscratch/lab-cloud:dev (Ubuntu 24.04 + moto fake AWS on
localhost:4566 + AWS CLI v2 + Terraform with an offline provider mirror +
policy-eval), run unprivileged with --init and --network none (no internet).

Per lab:
  bash -n every snippet; setup (bash -e);
  break-fix: top check must FAIL after setup;
  every step: check before the solution must FAIL (unless may_pass_early),
              solution must exit 0, check after must PASS;
  break-fix with a top-level solution: run it, top check must PASS;
  FINAL STATE: every step check (and the top check) must PASS again at the end,
              because `fromscratch lab --check` runs them all once at the end.
Exit 1 if anything failed.
"""
import os
import subprocess
import sys
import time
import uuid

import yaml

IMAGE = os.environ.get("LAB_IMAGE", "fromscratch/lab-cloud:dev")


def sh(args, **kw):
    return subprocess.run(args, capture_output=True, text=True, **kw)


def bash_n(code):
    r = sh(["bash", "-n"], input=code)
    return r.returncode == 0, r.stderr.strip()


def run_in(name, code, timeout=90, strict=False):
    flags = "set -e; " if strict else ""
    try:
        r = sh(["docker", "exec", "-w", "/lab", name, "bash", "-c", "umask 022; " + flags + code], timeout=timeout)
        return r.returncode, (r.stdout + r.stderr).strip()[-1200:]
    except subprocess.TimeoutExpired:
        return 124, "TIMEOUT"


def start(name):
    r = sh(["docker", "run", "-d", "--init", "--network", "none", "--name", name, "--hostname", "lab", IMAGE])
    if r.returncode != 0:
        raise RuntimeError(r.stderr)
    for _ in range(120):
        rc, _ = run_in(name, "curl -sf -o /dev/null http://127.0.0.1:4566/moto-api/", timeout=10)
        if rc == 0:
            return
        time.sleep(0.5)
    raise RuntimeError("lab env did not get ready (moto)")


def verify(d):
    lab = yaml.safe_load(open(os.path.join(d, "lab.yaml")))
    fails = []
    snippets = [("setup", lab.get("setup")), ("check", lab.get("check")), ("solution", lab.get("solution"))]
    for i, s in enumerate(lab.get("steps") or [], 1):
        snippets += [(f"step{i}.check", s.get("check")), (f"step{i}.solution", s.get("solution"))]
    for label, code in snippets:
        if code:
            ok, err = bash_n(code)
            if not ok:
                fails.append(f"{label}: bash -n: {err}")
    if lab.get("env") != "docker:cloud-sim":
        fails.append(f"env must be docker:cloud-sim, got {lab.get('env')}")
    name = "vcloud-" + uuid.uuid4().hex[:8]
    print(f"== {d} ({lab.get('kind')})", flush=True)
    bf = lab.get("kind") == "break-fix"
    try:
        start(name)
        if lab.get("setup"):
            rc, out = run_in(name, lab["setup"], timeout=600, strict=True)
            if rc != 0:
                fails.append(f"setup rc={rc}: {out}")
                return fails
        if bf:
            rc, out = run_in(name, lab["check"])
            if rc == 0:
                fails.append("top-level check PASSES right after setup (should fail)")
            else:
                print("  top check fails after setup: ok", flush=True)
        for i, s in enumerate(lab.get("steps") or [], 1):
            label = f"step{i}"
            if "solution" not in s:
                fails.append(f"{label}: no solution")
                continue
            if s.get("check"):
                pre, _ = run_in(name, s["check"])
                if pre == 0 and not s.get("may_pass_early"):
                    fails.append(f"{label}: check passes BEFORE the solution")
            rc, out = run_in(name, s["solution"], timeout=600)
            if rc != 0:
                fails.append(f"{label}: solution rc={rc}: {out}")
            if s.get("check"):
                rc, out = run_in(name, s["check"])
                print(f"  {label}: {'PASS' if rc == 0 else 'FAIL'}", flush=True)
                if rc != 0:
                    fails.append(f"{label}: check fails after solution: {out}")
            else:
                print(f"  {label}: no check (design/rubric)", flush=True)
        if bf and lab.get("solution"):
            rc, out = run_in(name, lab["solution"], timeout=600)
            if rc != 0:
                fails.append(f"break-fix solution rc={rc}: {out}")
            rc, out = run_in(name, lab["check"])
            print(f"  break-fix top check after solution: {'PASS' if rc == 0 else 'FAIL'}", flush=True)
            if rc != 0:
                fails.append(f"top check fails after solution: {out}")
        # final state: all checks again
        finals = [(f"step{i}", s.get("check")) for i, s in enumerate(lab.get("steps") or [], 1)]
        if bf:
            finals.append(("top", lab.get("check")))
        bad = []
        for label, code in finals:
            if code:
                rc, out = run_in(name, code)
                if rc != 0:
                    bad.append(label)
                    fails.append(f"FINAL STATE: {label} check fails at the end: {out}")
        print(f"  final-state re-check: {'PASS' if not bad else 'FAIL ' + ','.join(bad)}", flush=True)
    except Exception as exc:  # noqa: BLE001
        fails.append(f"runner: {exc}")
    finally:
        sh(["docker", "rm", "-f", "-v", name])
    return fails


def main(dirs):
    bad = 0
    for d in dirs:
        f = verify(d.rstrip("/"))
        if f:
            bad += 1
            print("  RESULT: FAIL")
            for x in f:
                print("   -", x)
        else:
            print("  RESULT: PASS")
    print(f"\n{len(dirs) - bad}/{len(dirs)} labs pass")
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
