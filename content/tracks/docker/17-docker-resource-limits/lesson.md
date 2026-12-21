---
id: docker-resource-limits
title: Resource limits, OOM kills and restart policies
track: docker
level: 2
minutes: 40
prerequisites: [docker-namespaces-cgroups, docker-logs-debugging]
skills: [memory-limits, oom-kill, cpu-limits, cpu-shares, pids-limit, docker-stats, docker-update, restart-policies]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
By default a container may use **all** the memory and **all** the CPUs of
the host. One leaking container can starve every other container on the
machine, and then the Linux kernel starts killing processes to survive,
maybe your database. Limits turn "the whole server fell over" into "one
container was restarted". Every production platform (Compose files,
Kubernetes requests and limits, ECS task sizes) is built on the same few
knobs you learn here: memory, swap, CPU quota, CPU weight, process count, and
what happens after a crash (restart policy). Interviewers love "your container
exits with 137, what happened?" and "what is the difference between a CPU
limit and CPU shares?".

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The host is a **shared hostel** and every container
is a **room** in it. The hostel has one water tank (memory), a few cooks in
the kitchen (CPU cores), and a limited number of beds (process slots). Without
rules, one greedy room can drink the whole tank and keep every cook busy. The
**warden** (cgroups, run by the kernel) enforces each room's ration card.

- cgroup = the warden who measures and enforces each room's ration
- `--memory 64m` = this room may hold at most 64 litres of water (RAM)
- `--memory-swap` = water plus buckets stored on the roof (RAM + swap) in total
- OOM killer = the warden who throws the room's main resident out when the tank ration is exceeded
- exit code 137 / `OOMKilled: true` = the eviction notice on the door
- `--cpus 0.5` = the room may use half a cook's time, even if the kitchen is empty (hard cap)
- `--cpu-shares 512` = a priority ticket: when cooks are busy, rooms share them by ticket weight (default 1024)
- `--pids-limit 10` = at most 10 beds (processes and threads) in the room
- `docker stats` = the warden's live meter board
- `docker update` = the warden changes a ration card while people stay in the room
- restart policy = what the hostel manager does after a resident leaves (call them back or not)

The knobs, side by side:

```
flag                       plain meaning                           what happens when it bites
-------------------------  --------------------------------------  ------------------------------------
--memory 64m  (-m)         RAM ceiling                             OOM kill: exit 137, OOMKilled=true
--memory-swap 64m          RAM + swap total (= -m: no swap)        same OOM kill
--memory-swap not set      RAM + swap total = 2 x --memory         swaps first (if host has swap)
--cpus 0.5                 hard cap: half a core                   throttled (slower), never killed
--cpu-shares 512           weight, only when CPUs are busy         less CPU than others, never killed
--pids-limit 100           max processes + threads                 fork fails: "can't fork"
--restart no               never restart (default)                 stays exited
--restart on-failure:3     restart on non-zero exit, max 3 x       then stays exited
--restart always           restart on any exit                     manual stop holds until dockerd restarts
--restart unless-stopped   like always, manual stop sticks         stays stopped even after dockerd restarts
```

🎬 **What the kernel and Docker do, step by step.** `hog:1.0` allocates
10 MB at a time up to `HOG_MB`. Command:
`docker run -d --name hog -m 64m --memory-swap 64m -e HOG_MB=200 hog:1.0`.

```
event                               state after it
----------------------------------  ---------------------------------------------------
docker run ... -m 64m               cgroup created for hog: memory limit 64 MB, swap 0
                                    HostConfig.Memory=67108864 MemorySwap=67108864
round 1: allocate chunk             hog uses ~10 MB + ~8 MB python -> under 64, OK
round 2                             ~28 MB, OK  log: "hog: allocated 20 MB"
round 3                             ~38 MB, OK
round 4                             ~48 MB, OK
round 5                             ~58 MB, OK
round 6                             ~64 MB, log: "hog: allocated 60 MB" (last line)
round 7: allocate 10 MB more        cgroup would pass 64 MB, no swap allowed
                                    kernel reclaims what it can, nothing left to free
OOM killer fires                    SIGKILL to the biggest process in the cgroup (python)
                                    the loop stops here: no round 8 ever runs
container exits                     ExitCode=137 (128+9)  OOMKilled=true  Status=exited
docker events                       ... start, oom, die (exitCode=137)
other containers (shop, hog-ok)     untouched: only hog's cgroup hit its limit
```

Now the same picture for CPU and beds, because they behave differently from
water: a room over its `--cpus` ration is not thrown out, it just has to
**wait** for the cook (throttled, slower). A room that wants an 11th bed with
`--pids-limit 10` is simply told "no bed" (`can't fork`); the people already
inside stay. Only the water ration (memory) ends in an eviction, because the
tank cannot be "slowed down": either the water is there or it is not.

Without `-m`, the same program would keep eating until the whole host ran out
of memory, and the kernel's global OOM killer might pick your database
instead of the hog.

## Learn

### 1. Where limits live: cgroups in one paragraph

Lesson 04 showed that namespaces decide what a container can **see** and
cgroups (control groups) decide how much it can **use**. When you pass
`-m 64m`, Docker creates a cgroup for the container and writes the limit
into it. The kernel then counts every byte and CPU millisecond of every
process in that group. Two versions exist: cgroup v1 (older, used by the lab
daemon: `docker info -f '{{.CgroupVersion}}'` prints `1`) and cgroup v2
(modern distros, most clouds). The Docker flags are the same on both; only
the files under `/sys/fs/cgroup` differ. So always read limits with
`docker inspect`, which is the same everywhere:

```
$ docker inspect -f 'cpus={{.HostConfig.NanoCpus}} mem={{.HostConfig.Memory}} swap={{.HostConfig.MemorySwap}} pids={{.HostConfig.PidsLimit}}' shop
cpus=1000000000 mem=134217728 swap=134217728 pids=100
```

Units: memory in bytes (134217728 = 128 MiB), CPUs in nano-CPUs
(1000000000 = 1 CPU). `0` (or `<no value>` for pids) means "no limit".

### 2. Memory limits and the OOM kill

1. `-m 64m` (or `--memory 64m`) sets the RAM ceiling. Units: `b`, `k`, `m`,
   `g`. The minimum is 6 MB: `docker run -m 4m ...` fails with
   `Minimum memory limit allowed is 6MB` (exit 125).
2. When the container tries to go past it and nothing can be reclaimed, the
   kernel's **OOM killer** sends SIGKILL to a process in that cgroup. If that
   is PID 1, the container stops with **exit 137**.
3. Prove it was memory, not a manual kill:

   ```
   $ docker inspect -f 'exit={{.State.ExitCode}} oom={{.State.OOMKilled}}' hog
   exit=137 oom=true
   $ docker events --since 30m --until 0s --filter container=hog --format '{{.Action}} {{.Actor.Attributes.name}} {{.Actor.Attributes.exitCode}}'
   create hog <no value>
   start hog <no value>
   oom hog <no value>
   die hog 137
   ```

4. The logs just stop. There is no Python traceback, because SIGKILL cannot be
   caught. That silence plus 137 is the fingerprint of an OOM kill.

### 3. Swap: why `--memory-swap` confuses everyone

`--memory-swap` is **not** "how much swap". It is the **total** of memory
plus swap.

1. `-m 64m --memory-swap 64m`: total = RAM, so **no swap**. Predictable.
2. `-m 64m` alone: Docker sets the total to **2 x memory**:

   ```
   $ docker run -d --name m2 -m 64m alpine:3.20 sleep 100
   $ docker inspect -f 'mem={{.HostConfig.Memory}} swap={{.HostConfig.MemorySwap}}' m2
   mem=67108864 swap=134217728
   ```

   So it may use 64 MB of RAM plus 64 MB of swap, if the host has swap. A
   swapping container does not die, it becomes very slow, which is harder to
   notice than a crash.
3. `--memory-swap -1`: unlimited swap. Rarely what you want.

For servers, set both to the same value. (Kubernetes does the same by
default: no swap for containers.)

### 4. CPU: hard cap vs weight

Two different ideas that interviewers mix up on purpose:

1. **`--cpus 0.5` is a hard cap (CFS quota).** Even on an idle 4-core host,
   the container gets at most half a core. A busy loop shows it:

   ```
   $ docker run -d --name burner --cpus 0.5 python:3.12-alpine python -c "while True: pass"
   $ docker stats --no-stream --format 'table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}' burner
   NAME      CPU %     MEM USAGE / LIMIT
   burner    50.36%    3.602MiB / 15.71GiB
   ```

   After `docker update --cpus 1.5 burner` it showed `100.37%`, not 150 %:
   a single-threaded Python loop can only ever use one core. A limit is a
   ceiling, not a promise.
2. **`--cpu-shares` is a weight (default 1024), used only when CPUs are
   busy.** Two busy loops pinned to the same core (`--cpuset-cpus 0`), one with
   1024 shares and one with 512:

   ```
   NAME      CPU %
   big       67.22%
   small     33.70%
   ```

   1024 : 512 = 2 : 1, so 67 % vs 33 %. On an idle host `small` could use the
   whole core. Kubernetes "CPU requests" map to shares and "CPU limits" to the
   quota.
3. CPU over the limit is **throttled** (slowed down), never killed. Memory
   over the limit is **killed**. That asymmetry is a favourite interview point.

### 5. Process limit: stopping fork bombs

`--pids-limit 10` caps processes **and threads** in the container:

```
$ docker run --rm --pids-limit 10 alpine:3.20 sh -c 'for i in $(seq 1 20); do sleep 100 & done; echo started all'
sh: can't fork: Resource temporarily unavailable
```

Without it, a bug that spawns processes in a loop (or a fork bomb from an
attacker) can exhaust the host's PID table, and then **nothing** on the host,
not even `ssh`, can start a process. A few hundred is a sane value for a web
app; check `docker stats` (the `PIDS` column) to see what yours really uses.

### 6. Watching usage: `docker stats`

```
$ docker stats --no-stream
CONTAINER ID   NAME      CPU %     MEM USAGE / LIMIT     MEM %     NET I/O       BLOCK I/O   PIDS
82528341c2b1   shop      0.02%     12.59MiB / 128MiB     9.83%     84B / 126B    0B / 0B     1
5eb9b1a8bdeb   burner    50.12%    3.602MiB / 15.71GiB   0.02%     126B / 126B   0B / 0B     1
```

1. `MEM USAGE / LIMIT`: with no `-m` the limit shown is the host's RAM
   (15.71GiB here): that means "unlimited".
2. `MEM %` close to 100 means an OOM kill is coming.
3. Without `--no-stream` it refreshes like `top` until Ctrl-C.
4. Use `--format` with a table template to pick columns.

### 7. Changing limits live: `docker update`

Recreating a container means downtime. `docker update` changes most limits on
a **running** container, same ID, no restart:

```
$ docker update --cpus 1 --memory 128m --memory-swap 128m --pids-limit 100 shop
shop
$ docker stats --no-stream --format 'table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.PIDs}}' shop
NAME      CPU %     MEM USAGE / LIMIT   PIDS
shop      0.01%     11.6MiB / 128MiB    1
```

It also changes the restart policy: `docker update --restart unless-stopped
hog-ok`. Caution: lowering memory below what the app already uses can
trigger an immediate OOM kill.

### 8. Restart policies, precisely

| Policy | Restarts after a crash? | After `docker stop`? | When dockerd restarts (e.g. host reboot)? |
|---|---|---|---|
| `no` (default) | no | no | no |
| `on-failure[:N]` | only on non-zero exit, at most N times | no | no (do not count on it) |
| `always` | yes, any exit code | no (until dockerd restarts) | yes, even if you had stopped it |
| `unless-stopped` | yes, any exit code | no | only if it was running before |

Real run of `flaky` (`exit 1` after 1 s, `--restart on-failure:2`), checked
once per second:

```
t=1 status=restarting restarts=1 exit=1
t=2 status=running restarts=1 exit=0
t=3 status=running restarts=2 exit=0
t=4 status=exited restarts=2 exit=1
```

Note that `ExitCode` shows 0 while a new run is up: it always describes the
**last finished** run, so read it once the container has stopped. Docker waits
longer between each restart (doubling from 100 ms), so a crash loop slows
down instead of burning the CPU. A container that runs for at least 10
seconds resets that delay.

### 9. Choosing values

1. Measure first: run under normal load, watch `docker stats` for a while.
2. Memory limit = peak usage + 25-50 % headroom. Set `--memory-swap` equal.
3. CPU: give a limit to batch jobs and noisy neighbours; use shares or no cap
   for latency-sensitive APIs, which suffer badly from throttling.
4. Always set `--pids-limit`.
5. Services: `unless-stopped` (or `always`). Jobs: `on-failure:3`.
6. An OOM-killed container that keeps restarting is a crash loop: raise the
   limit or fix the leak, do not just add `always`.

## Do it
Open the lab: you will OOM-kill a memory hog on purpose and prove it with
`docker inspect`, size it correctly, cap Ravi's running shop with
`docker update` without recreating it, watch a pids limit stop a fork storm,
and set up two restart policies.

## Check yourself
Take the quiz: what 137 plus OOMKilled means, `--memory-swap` arithmetic,
`--cpus` versus `--cpu-shares`, and which restart policy survives a manual
stop.

## Interview angle
Expect "a container exits with 137, why?", "difference between CPU limit and
CPU shares (or Kubernetes requests and limits)?", and "how do you stop one
container from taking down the host?". Strong answers mention that memory
over the limit is killed while CPU is throttled, that `--memory-swap` is a
total, that a pids limit stops fork bombs, and that you size limits from
measured usage, then watch for OOM kills and throttling.
