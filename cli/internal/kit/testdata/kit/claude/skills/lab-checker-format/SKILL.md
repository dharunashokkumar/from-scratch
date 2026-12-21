---
name: lab-checker-format
description: The lab.yaml format (terminal, cpp, sql, go, design, break-fix) and the rules for deterministic lab checkers and setup scripts. Use when designing, running, checking or reviewing a hands-on lab or a break-fix scenario.
user-invocable: false
---

# Lab format and checker rules

Source of truth: `docs/CONTRACT.md` in the platform repo (via `get_lesson`).
Platform labs also use a few extra fields (marked *extra* below); keep them when
you copy a platform lab, use them in your own labs when they help.

## Workspace layout for a lab run

```
labs/<lab-id>-<YYYYMMDD>/
  lab.yaml      the lab (format below)
  setup.sh      prepares the env (and breaks it, for break-fix). Idempotent.
  check.sh      runs the checker. exit 0 = pass, non-zero = fail + one-line reason
  work/         where the learner types (cpp/go/sql files, notes)
  run.log       checker results, appended: "<ISO time> step=<n> exit=<code> <reason>"
```

## lab.yaml

Common fields:
```yaml
id: linux-permissions-lab        # kebab-case, ends in -lab (custom: <skill>-custom-lab)
kind: terminal                   # terminal | cpp | sql | go | design | break-fix
env: docker:ubuntu-24.04         # or local | cpp:g++-14 | sqlite | go:1.26
title: ...                       # extra
time_limit_minutes: 20           # extra, optional
steps:
  - prompt: "Create notes.txt readable only by you"
    hint: "chmod with octal"
    check: "test $(stat -c %a notes.txt) = 600"   # shell; exit 0 = pass
```

Per kind:

| kind | Extra fields | Checker |
|---|---|---|
| terminal | `steps[].check` | shell per step, run inside the container (`docker exec`) |
| cpp | `starter: main.cpp`, `compile:` (*extra*), `io:` (*extra*), `tests: [{name, input, expected}]` | compile, then run each test, compare stdout exactly (trailing newline trimmed) |
| go | `starter: main.go`, `tests:` as cpp, or `check:` running `go test ./...` | `go test` exit code or stdout compare |
| sql | `env: sqlite`, `schema:` / `seed:` SQL, `steps[].check` comparing query output | `sqlite3 db.sqlite < answer.sql` diffed with expected |
| design | `prompt`, `rubric:` list (*extra*) | no shell checker; graded with the rubric (score 1-4 per line) |
| break-fix | `setup:` (breaks it), `goal:`, `check:`, `hints:` list, `rubric:`, `solution:` (*extra*) | `check` exit 0 = fixed |

## Checker rules (all kinds)

1. **Deterministic.** Same state in, same result out. No random, no wall-clock
   dependence, no network unless the lab is about the network (then only to
   `127.0.0.1` or containers in the lab's own docker network).
2. **Idempotent.** Running check twice changes nothing. Checks read; they never fix.
3. **Exit codes.** 0 = pass. Non-zero = fail, and print ONE line saying what is
   wrong in learner words ("notes.txt is 644, expected 600"), never the answer.
4. **Timeouts.** Wrap anything that can hang: `timeout 10 ...`, `curl -m 3`.
   Whole check must finish in < 30 s. Retry flaky readiness up to 3 times, 1 s apart.
5. **Test the behaviour, not the keystrokes.** Check the file mode, not that they typed `chmod 600`.
   Accept every correct solution.
6. **No `set -e` surprises.** Use explicit `|| { echo reason; exit 1; }` per check.
7. **Fresh-state proof.** Before handing a lab over: check FAILS on a fresh setup, and
   PASSES after applying `solution`. If you cannot prove both, the lab is not ready.

## Safety rules (setup and check)

- Docker first. Name containers `fs-<lab-id>`; label them `fromscratch=1`.
  `docker run -d --name fs-<id> --label fromscratch=1 ubuntu:24.04 sleep infinity`.
- Never `--privileged`, never `-v /:/...`, never mount anything but the lab folder,
  never `--network host` unless the lab needs it and the learner agrees.
- Never `sudo` on the host. Root inside the container is fine.
- On the host, write only inside `labs/<lab-id>-<date>/`. No `rm -rf` outside it.
- Setup may break things only inside the container (kill, chmod, fill a disk file,
  bad config). Never touch the learner's real services, files or network.
- Cleanup: `docker rm -f fs-<id>` when the learner is done (ask first).
- `env: local` only for pure file/text labs inside the lab folder; no package installs.

## C++ test format

```yaml
kind: cpp
env: cpp:g++-14
compile: "g++ -std=c++20 -O2 -Wall -o main main.cpp"
starter: main.cpp
io: |
  Input: n, then n integers. Output: their sum.
tests:
  - name: sample
    input: |
      3
      1 2 3
    expected: |
      6
  - name: needs long long
    input: |
      2
      2000000000 2000000000
    expected: |
      4000000000
```
Cover: the sample, smallest input, all-equal / all-negative, overflow, the worst-case size
(for complexity: a test big enough that O(n^2) times out at 2 s).

Matching `check.sh` core:
```sh
cd "$(dirname "$0")/work" || exit 2
timeout 60 g++ -std=c++20 -O2 -Wall -o main main.cpp 2>compile.err || { echo "does not compile: $(head -n1 compile.err)"; exit 1; }
# for each test: printf '%s' "$input" | timeout 2 ./main > out.txt; diff <(printf '%s' "$expected") out.txt
```

## Break-fix format

```yaml
kind: break-fix
env: docker:ubuntu-24.04
time_limit_minutes: 20
setup: |            # runs as root INSIDE the container; breaks one realistic thing
  ...
goal: |             # what "fixed" means, from the user's side, testable
  curl -s -m 3 http://127.0.0.1:8080/ answers "ok"
hints: [...]        # ordered: scope -> evidence -> cause -> fix
rubric: [...]       # scope first, evidence, smallest safe mitigation, verify, root cause, prevention
check: |            # exit 0 only when the goal holds AND nothing stale is left
  ...
solution: |         # for the fresh-state proof; never shown to the learner
  ...
```

Good break-fix scenarios are realistic and have one root cause with a red
herring at most: port held by a stale process, disk full from a log, wrong
permission on a socket or key, DNS/hosts entry wrong, service crash-looping on a
bad config, cron filling `/tmp`, OOM-killed worker. The learner must be able to
find it with standard tools: `curl -v`, `ss -tlnp`, `ps`, `top`, `df -h`,
`du`, `journalctl`/log files, `strace`, `lsof`, `dig`.

## Example: terminal lab with three steps

```yaml
id: umask-custom-lab
kind: terminal
env: docker:ubuntu-24.04
steps:
  - prompt: "Set your umask so new files are created as 640"
    hint: "umask removes bits from 666"
    check: "cd /lab && bash -ic 'umask' | grep -qx 0027"
  - prompt: "Create /lab/report.txt and show its mode is 640"
    hint: "touch, then stat -c %a"
    check: "test \"$(stat -c %a /lab/report.txt)\" = 640"
  - prompt: "Make /lab/run.sh executable by you only, readable by the group"
    check: "test \"$(stat -c %a /lab/run.sh)\" = 740"
```
