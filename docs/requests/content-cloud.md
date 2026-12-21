# Requests from Content: Cloud (2026-12-21)

The Cloud track (content/tracks/cloud/, 21 lessons) is written and verified. These are what
the platform and harness need so every lab works as tested.

## Platform core (lab runner)
1. New lab env `docker:cloud-sim`, image built from `content/tracks/cloud/.lab-env/`
   (`docker build -t fromscratch/lab-cloud content/tracks/cloud/.lab-env`; the build needs the
   internet to fetch moto, AWS CLI v2, Terraform 1.17.3 and the aws/local/random/null providers).
   - Run: `docker run -d --init --network none fromscratch/lab-cloud`, unprivileged, root shell,
     workdir `/lab`. The entrypoint starts the fake AWS (moto) on 127.0.0.1:4566; wait until
     `curl -sf http://127.0.0.1:4566/moto-api/` answers before running setup.
   - No internet at lab time (nothing in setup, steps or checks needs it).
   - Image is about 1.6 GB on disk (the unpacked Terraform aws provider is ~700 MB; `terraform init`
     symlinks it, so each lab adds only KBs). RAM per lab: ~300-500 MB with Terraform running.
2. The fake AWS keeps all state **in memory** inside the container. Do not restart the lab container
   between steps; if it restarts, run `setup` again (state is gone).
3. Check timeout 90 s (Terraform plan checks take ~5-10 s; lesson 20's top check ~15 s).
4. Same extra lab fields as the Linux/Docker tracks: per-step `solution`, `may_pass_early`, and for
   break-fix (lesson 20) `goal`, `hints`, `time_limit_minutes`, `rubric`, top-level `check` and
   `solution`. Lesson 20 has no `steps`.
5. Reasoning steps write to `/lab/answers/*.txt`; checks compare trimmed, case-insensitive.
6. Lesson 19's setup stores generated resource ids under `/var/lib/lab-cost/` so checks still pass
   after the learner deletes things (a learner could read the answers there; acceptable for v0).

## Harness
- Nothing required. Optional for the lab env later: start moto with
  `MOTO_IAM_LOAD_MANAGED_POLICIES=true` so AWS managed policies (ReadOnlyAccess, AmazonS3FullAccess)
  exist. Lessons 04/20/21 currently say they do not exist in the lab; update that text if you turn it on.

## Verification
Reference runner (outside the repo): /mnt/project-files/cloud-verify/run_lab.py. It checks
setup -> check fails -> solution -> check passes for every step, and re-runs all checks in the
final state. All 21 labs pass on fromscratch/lab-cloud:dev (cgroup v1 host, Docker 29).
