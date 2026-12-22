#!/usr/bin/env python3
"""Usage: python3 run_lab.py [NN ...]
Runs every git lab without Docker: /lab becomes a throwaway folder, HOME is private, apt-get is a stub.
For each step the check must FAIL before the solution and PASS after it; at the end all checks run again."""
import glob, os, re, shutil, subprocess, sys, yaml

HERE = os.path.dirname(os.path.abspath(__file__))
TRACK = os.path.join(HERE, "..", "..", "content", "tracks", "git")
BASE = "/tmp/git-track/labs"


def main():
    bad = 0
    for d in sorted(glob.glob(os.path.join(TRACK, "[0-9][0-9]-*", ""))):
        name = os.path.basename(d.rstrip("/"))
        if sys.argv[1:] and name[:2] not in sys.argv[1:]:
            continue
        lab = yaml.safe_load(open(os.path.join(d, "lab.yaml"), encoding="utf-8"))
        root = f"{BASE}/{name}"
        shutil.rmtree(root, ignore_errors=True)
        for p in ("lab", "home", "bin"):
            os.makedirs(f"{root}/{p}")
        with open(f"{root}/bin/apt-get", "w") as f:
            f.write("#!/bin/sh\nexit 0\n")
        os.chmod(f"{root}/bin/apt-get", 0o755)
        env = {"HOME": f"{root}/home", "PATH": f"{root}/bin:/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM": "1", "TERM": "dumb", "LC_ALL": "C.UTF-8"}

        def run(code, setup=False):
            code = re.sub(r"/lab(?![\w-])", f"{root}/lab", code)
            r = subprocess.run(["bash", "-e", "-c", code] if setup else ["bash", "-c", "umask 022\n" + code], cwd=f"{root}/lab", env=env,
                               capture_output=True, text=True, timeout=60, stdin=subprocess.DEVNULL)
            return r.returncode, (r.stdout + r.stderr).strip()[-600:]

        fails = []
        if lab.get("setup"):
            rc, out = run(lab["setup"], True)
            if rc: fails.append(f"setup rc={rc}: {out}")
        steps = lab.get("steps") or []
        goal = lab.get("check")
        if goal and run(goal)[0] == 0: fails.append("goal check passes before the learner acts")
        for i, s in enumerate(steps, 1):
            if run(s["check"])[0] == 0 and not s.get("may_pass_early"): fails.append(f"step {i}: check passes before the solution")
            rc, out = run(s["solution"])
            if rc: fails.append(f"step {i}: the solution ends with rc={rc}: {out}")
            rc, out2 = run(s["check"])
            if rc: fails.append(f"step {i}: check fails after the solution: {out2} | solution said: {out}")
        if goal:
            rc, out = run(lab.get("solution") or "true")
            if rc: fails.append(f"goal solution ends with rc={rc}: {out}")
            rc, out2 = run(goal)
            if rc: fails.append(f"goal check fails after the solution: {out2} | {out}")
        for i, s in enumerate(steps, 1):
            if run(s["check"])[0]: fails.append(f"step {i}: check fails at the end")
        print(f"{'FAIL' if fails else 'PASS'} {name} ({lab['kind']}, {len(steps)} steps{', goal' if goal else ''})")
        for f in fails: print("   ", f)
        bad += bool(fails)
    sys.exit(1 if bad else 0)


main()
