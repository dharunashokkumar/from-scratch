#!/usr/bin/env python3
"""Verify Kubernetes-track labs inside the k3s lab env.

Usage: python3 -I /mnt/project-files/k8s-verify/run_lab.py <lesson-dir> [...]
  (run from content/tracks/kubernetes, or pass full paths)

Lab env = image fromscratch/lab-k3s:dev (Ubuntu 24.04 + single-node k3s v1.32.9,
kubectl, helm, offline images). Run --privileged --cgroupns=host on an
--internal docker network (no internet), anonymous volume on /var/lib/rancher/k3s.

Per lab: bash -n every snippet; wait for `lab-wait`; run setup (bash -e);
break-fix: top check must FAIL after setup; every step: check before solution
must FAIL (unless may_pass_early), solution must exit 0, check after must PASS;
break-fix top-level solution: run it, top check must PASS.
FINAL STATE: after all steps, every step check runs again and must still PASS
(the platform's `fromscratch lab --check`).
Exit 1 if anything failed.
"""
import os
import subprocess
import sys
import uuid

import yaml

IMAGE = os.environ.get("LAB_IMAGE", "fromscratch/lab-k3s:dev")
NET = os.environ.get("LAB_NET", "k8slab")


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
    sh(["docker", "network", "create", "--internal", NET])
    r = sh(["docker", "run", "-d", "--privileged", "--cgroupns=host", "--name", name, "--hostname", "lab",
            "--network", NET, "-v", "/var/lib/rancher/k3s", IMAGE])
    if r.returncode != 0:
        raise RuntimeError(r.stderr)
    rc, out = run_in(name, "lab-wait", timeout=240)
    if rc != 0:
        raise RuntimeError("lab env did not get ready: " + out)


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
    name = "k8slab-" + uuid.uuid4().hex[:8]
    print(f"== {d} ({lab.get('kind')})", flush=True)
    try:
        start(name)
        if lab.get("setup"):
            rc, out = run_in(name, lab["setup"], timeout=600, strict=True)
            if rc != 0:
                fails.append(f"setup rc={rc}: {out}")
                return fails
        bf = lab.get("kind") == "break-fix"
        if bf:
            rc, out = run_in(name, lab["check"], timeout=120)
            if rc == 0:
                fails.append("top-level check PASSES right after setup (should fail)")
            else:
                print("  top check fails after setup: ok", flush=True)
        steps = lab.get("steps") or []
        for i, s in enumerate(steps, 1):
            label = f"step{i}"
            if "solution" not in s:
                fails.append(f"{label}: no solution")
                continue
            if s.get("check"):
                pre, _ = run_in(name, s["check"], timeout=120)
                if pre == 0 and not s.get("may_pass_early"):
                    fails.append(f"{label}: check passes BEFORE the solution")
            rc, out = run_in(name, s["solution"], timeout=600)
            if rc != 0:
                fails.append(f"{label}: solution rc={rc}: {out}")
            if s.get("check"):
                rc, out = run_in(name, s["check"], timeout=120)
                print(f"  {label}: {'PASS' if rc == 0 else 'FAIL'}", flush=True)
                if rc != 0:
                    fails.append(f"{label}: check fails after solution: {out}")
            else:
                print(f"  {label}: no check (design/rubric)", flush=True)
        if bf and lab.get("solution"):
            rc, out = run_in(name, lab["solution"], timeout=600)
            if rc != 0:
                fails.append(f"break-fix solution rc={rc}: {out}")
            rc, out = run_in(name, lab["check"], timeout=120)
            print(f"  break-fix top check after solution: {'PASS' if rc == 0 else 'FAIL'}", flush=True)
            if rc != 0:
                fails.append(f"top check fails after solution: {out}")
        # final state: every check again
        for i, s in enumerate(steps, 1):
            if s.get("check"):
                rc, out = run_in(name, s["check"], timeout=120)
                if rc != 0:
                    fails.append(f"FINAL STATE step{i}: check fails after all steps: {out}")
        print("  final-state recheck done", flush=True)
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
