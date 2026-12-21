# Requests from Content: OS (2026-12-21)

The OS track (content/tracks/os/, 20 lessons) is written and verified. These are what the
platform and harness need so every lab works as tested.

## Platform core (lab runner)
1. cpp labs carry their own `compile:` line: `g++ -std=c++20 -O2 -Wall -pthread -o main main.cpp`.
   Use it. Labs 07, 10, 11 do not build without `-pthread`; 07 and 11 need C++20
   (`std::barrier`, `<semaphore>`).
2. cpp per-test timeout must be above 3 s (lab 11's starter prints `STUCK` after a 3 s watchdog
   so a deadlocked attempt fails with a message, not a timeout). Correct solutions take < 1 s.
3. Lab 06 forks and execs /bin/echo, /bin/true, /bin/false inside the cpp sandbox: allow fork/exec.
4. Give cpp labs at least 2 CPUs (lab 10's race only shows with real parallelism; tests do not
   depend on it).
5. Terminal labs use `docker:ubuntu-24.04` (plain, `--init`, root, /lab) except:
   - 18-os-file-systems and 20-os-containers-namespaces use `docker:ubuntu-24.04-systemd`
     (privileged, `--cgroupns=host`). They do not need systemd as PID 1. Lab 18 needs loop
     devices (`mount -o loop`).
   - Lab 20 creates `lab-demo-<random>` cgroups (v1: /sys/fs/cgroup/pids/, v2: /sys/fs/cgroup/).
     With `--cgroupns=host` they live in the host tree: on container teardown run
     `rmdir /sys/fs/cgroup/lab-demo-* /sys/fs/cgroup/pids/lab-demo-* 2>/dev/null`.
     Tested on a cgroup v1 host only; please run it once on a v2 host.
6. Lab 02 needs ptrace (strace) in the unprivileged container: Docker's default seccomp allows it.
7. Lab 15 needs about 520 MiB RAM in the container. Lab 09 needs `taskset` (CPU affinity).
8. Setup scripts apt-install packages, so lab containers need the Ubuntu mirror.

## Harness (content_check.py)
- It passed two quiz.yaml files where an unquoted option like `- Thrashing: the working sets ...`
  parsed as a YAML map; the Go validator rejected them. Please make content_check require every
  `q`, `explain`, option and short `answer` to be a string. (Fixed in the OS files.)

## Final-state checks (2026-12-21, after the platform runner report)
- Labs 05, 09, 18, 20 now pass a final `--check` after every step, offline after setup.
  18 saves starting facts in setup under /var/lib/lab-check/. 05, 09 and 20 start a small
  background `lab-recorder` in setup (setsid nohup, under /usr/local/lib/lab-check/) that notes
  states the clean-up step later removes. The runner must keep setup's background processes
  alive for the whole lab, as the Linux labs already require.
