#!/usr/bin/env python3
"""Usage: python3 -I run_terminal.py <lesson-dir> [...]
Runs a terminal or break-fix lab.yaml in a fresh docker container.
env docker:ubuntu-24.04          -> ubuntu:24.04 --init, unprivileged, workdir /lab
env docker:ubuntu-24.04-systemd  -> ubuntu:24.04 --init --privileged --cgroupns=host (no systemd here)
For each step: check BEFORE solution should fail (unless may_pass_early), run solution, check must pass.
break-fix: setup, top-level check must FAIL, run steps/solution, top-level check must PASS."""
import subprocess, sys, uuid, os, yaml

def sh(args, **kw):
    return subprocess.run(args, capture_output=True, text=True, **kw)

def run_in(name, code, timeout=120):
    try:
        r = sh(["docker", "exec", "-w", "/lab", name, "bash", "-c", code], timeout=timeout)
        return r.returncode, (r.stdout + r.stderr).strip()[-800:]
    except subprocess.TimeoutExpired:
        return 124, "TIMEOUT"

def main(dirs):
    bad = 0
    for d in dirs:
        lab = yaml.safe_load(open(os.path.join(d, "lab.yaml")))
        kind, env = lab.get("kind"), lab.get("env", "")
        if kind not in ("terminal", "break-fix"):
            print(f"== {d}: kind {kind}, skipped"); continue
        extra = ["--privileged", "--cgroupns=host"] if env.endswith("-systemd") else []
        name = "oslab-" + uuid.uuid4().hex[:8]
        sh(["docker", "run", "-d", "--init", "--name", name, *extra, "-w", "/lab", "ubuntu:24.04", "sleep", "infinity"])
        sh(["docker", "exec", name, "mkdir", "-p", "/lab"])
        fails = []
        print(f"== {d} ({kind}, {env})")
        try:
            snippets = [("setup", lab.get("setup")), ("check", lab.get("check")), ("solution", lab.get("solution"))]
            for i, s in enumerate(lab.get("steps") or []):
                snippets += [(f"step{i+1}.check", s.get("check")), (f"step{i+1}.solution", s.get("solution"))]
            for label, code in snippets:
                if code:
                    r = sh(["bash", "-n"], input=code)
                    if r.returncode: fails.append(f"{label}: bash -n: {r.stderr.strip()}")
            if lab.get("setup"):
                rc, out = run_in(name, "set -e\n" + lab["setup"], timeout=600)
                if rc: fails.append(f"setup rc={rc}: {out}")
            sh(["docker", "network", "disconnect", "bridge", name])  # offline after setup, like the platform
            if kind == "break-fix" and lab.get("check"):
                rc, _ = run_in(name, lab["check"])
                if rc == 0: fails.append("top-level check passes right after setup (should fail)")
            for i, s in enumerate(lab.get("steps") or []):
                label = f"step{i+1}"
                if "solution" not in s:
                    fails.append(f"{label}: no solution"); continue
                pre, _ = run_in(name, s["check"]) if s.get("check") else (1, "")
                rc, out = run_in(name, s["solution"])
                if rc: fails.append(f"{label}: solution rc={rc}: {out}")
                if s.get("check"):
                    rc, out = run_in(name, s["check"])
                    if rc: fails.append(f"{label}: check FAILS after solution: {out}")
                    if pre == 0 and not s.get("may_pass_early"):
                        fails.append(f"{label}: check passes BEFORE solution (fix check or set may_pass_early: true)")
                print(f"  {label}: {'ok' if not any(f.startswith(label+':') for f in fails) else 'FAIL'}")
            if kind == "break-fix":
                if lab.get("solution"):
                    rc, out = run_in(name, lab["solution"])
                    if rc: fails.append(f"top-level solution rc={rc}: {out}")
                if lab.get("check"):
                    rc, out = run_in(name, lab["check"])
                    if rc: fails.append(f"top-level check fails after fix: {out}")
            # final state: every check must still pass after all steps are done
            for i, s in enumerate(lab.get("steps") or []):
                if s.get("check"):
                    rc, out = run_in(name, s["check"])
                    if rc: fails.append(f"final-state step{i+1}: check fails after all steps: {out[-300:]}")
        finally:
            sh(["docker", "rm", "-f", name])
        for f in fails: print("  FAIL", f)
        print(("PASS " if not fails else "FAIL ") + d)
        bad += bool(fails)
    sys.exit(1 if bad else 0)

main(sys.argv[1:])
