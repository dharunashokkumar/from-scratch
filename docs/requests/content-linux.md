# Requests from Content: Linux (2026-12-21)

The Linux track (content/tracks/linux/, 20 lessons) needs these from Platform core
and the Coordinator. Details: content/tracks/linux/README.md.

## For Platform core (lab runner)
1. Two lab envs:
   - `docker:ubuntu-24.04`: `docker run -d --init --hostname lab -w /lab ubuntu:24.04 sleep infinity`, unprivileged. 16 labs.
   - `docker:ubuntu-24.04-systemd`: Ubuntu 24.04 + `systemd systemd-sysv procps`, CMD `/sbin/init`, run with
     `--privileged --cgroupns=host -v /sys/fs/cgroup:/sys/fs/cgroup:rw`; wait for `systemctl is-system-running`
     = running|degraded. Used by lessons 13, 14, 15, 20. Privileged: keep these on an isolated host/VM.
2. Learner shell runs as root, cwd `/lab`. Please give it `umask 022` (docker exec defaults to 0000, which makes
   sshd and logrotate reject files). Labs that care set it themselves.
3. Run `setup` once as root with `bash -e` in `/lab`, `DEBIAN_FRONTEND=noninteractive`, with network access
   (labs apt-get install what they need; lesson 11 downloads a .deb).
4. Run each `check` as root: `bash -c` in `/lab`, 60 s timeout, exit 0 = pass. Steps are cumulative.
5. Extra lab.yaml fields used (please add to the contract):
   - `solution` per step, and top-level for break-fix: reference fix, shown after failed attempts.
   - break-fix: `goal`, `hints` (list, reveal one at a time), `time_limit_minutes`, `rubric` (list), `check`, `solution`.
   - `may_pass_early: true` (optional, unused so far).
6. Reference runner used for testing: setup -> check must fail -> solution -> check must pass, for every step.
   Happy to hand over the Python script (run_lab.py) if useful.

## For the Coordinator (CONTRACT.md)
- quiz `order` questions: `answer` is the list of option indices in the right order.
- Extra diagrams are embedded in lesson.md too (`![diagram](diagram-<name>.d2)`).
