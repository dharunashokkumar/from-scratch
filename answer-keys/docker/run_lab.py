#!/usr/bin/env python3
"""Verify Docker-track labs inside the Docker-in-Docker lab env.

Usage: python3 -I /mnt/project-files/docker-verify/run_lab.py <lesson-dir> [...]

Lab env = image fromscratch/lab-dind:dev (Ubuntu 24.04 + docker.io + compose +
buildx, entrypoint starts dockerd and loads /lab-images/*.tar), run
--privileged with an anonymous volume on /var/lib/docker. No internet inside:
base images come preloaded from images.tar (see content/tracks/docker/.lab-env).

Per lab: bash -n every snippet; run setup (bash -e); break-fix: top check must
FAIL after setup; every step: check before solution must FAIL (unless
may_pass_early), solution must exit 0, check after must PASS; break-fix with a
top-level solution: run it, top check must PASS.
Exit 1 if anything failed.
"""
import os
import subprocess
import sys
import time
import uuid

import yaml

IMAGE = os.environ.get("LAB_IMAGE", "fromscratch/lab-dind:dev")
TAR = os.environ.get("LAB_IMAGES_TAR", "/mnt/project-files/docker-verify/images.tar")


def sh(args, **kw):
    return subprocess.run(args, capture_output=True, text=True, **kw)


def bash_n(code):
    r = sh(["bash", "-n"], input=code)
    return r.returncode == 0, r.stderr.strip()


def run_in(name, code, timeout=60, strict=False):
    flags = "set -e; " if strict else ""
    try:
        r = sh(["docker", "exec", "-w", "/lab", name, "bash", "-c", "umask 022; " + flags + code], timeout=timeout)
        return r.returncode, (r.stdout + r.stderr).strip()[-900:]
    except subprocess.TimeoutExpired:
        return 124, "TIMEOUT"


def start(name):
    r = sh(["docker", "run", "-d", "--privileged", "--name", name, "--hostname", "lab",
            "-v", "/var/lib/docker", "-v", f"{TAR}:/lab-images/images.tar:ro", IMAGE])
    if r.returncode != 0:
        raise RuntimeError(r.stderr)
    for _ in range(180):
        rc, _ = run_in(name, "docker image inspect registry:2 >/dev/null 2>&1 && docker image inspect golang:1.23-alpine >/dev/null 2>&1", timeout=10)
        if rc == 0:
            return
        time.sleep(1)
    raise RuntimeError("lab env did not get ready (dockerd/images)")


def verify(d):
    lab = yaml.safe_load(open(os.path.join(d, "lab.yaml")))
    fails, notes = [], []
    snippets = [("setup", lab.get("setup")), ("check", lab.get("check")), ("solution", lab.get("solution"))]
    for i, s in enumerate(lab.get("steps") or [], 1):
        snippets += [(f"step{i}.check", s.get("check")), (f"step{i}.solution", s.get("solution"))]
    for label, code in snippets:
        if code:
            ok, err = bash_n(code)
            if not ok:
                fails.append(f"{label}: bash -n: {err}")
    name = "vlab-" + uuid.uuid4().hex[:8]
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
            rc, out = run_in(name, lab["check"], timeout=90)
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
                pre, _ = run_in(name, s["check"], timeout=90)
                if pre == 0 and not s.get("may_pass_early"):
                    fails.append(f"{label}: check passes BEFORE the solution")
            rc, out = run_in(name, s["solution"], timeout=600)
            if rc != 0:
                fails.append(f"{label}: solution rc={rc}: {out}")
            if s.get("check"):
                rc, out = run_in(name, s["check"], timeout=90)
                print(f"  {label}: {'PASS' if rc == 0 else 'FAIL'}", flush=True)
                if rc != 0:
                    fails.append(f"{label}: check fails after solution: {out}")
            else:
                print(f"  {label}: no check (design/rubric)", flush=True)
        if bf and lab.get("solution"):
            rc, out = run_in(name, lab["solution"], timeout=600)
            if rc != 0:
                fails.append(f"break-fix solution rc={rc}: {out}")
            rc, out = run_in(name, lab["check"], timeout=90)
            print(f"  break-fix top check after solution: {'PASS' if rc == 0 else 'FAIL'}", flush=True)
            if rc != 0:
                fails.append(f"top check fails after solution: {out}")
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
