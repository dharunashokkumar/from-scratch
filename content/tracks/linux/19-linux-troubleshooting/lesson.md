---
id: linux-troubleshooting
title: Troubleshooting a slow or broken server
track: linux
level: 3
minutes: 45
prerequisites: [linux-logs, linux-networking-cmds, linux-disks-mounts]
skills: [troubleshooting-method, load-average, use-method, oom-killer, ss-lsof-strace]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"The site is slow" is the most common ticket an on-call engineer gets, and the
favourite question in SRE and DevOps interviews. People who know many commands
still get lost, because they jump to a cause and start changing things. What
saves you is a **method**: the same steps every time, with evidence at each step.

## Picture
![diagram](diagram.d2)

Where to look, one resource at a time:

![checklist](diagram-checklist.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A slow server is a sick patient in a hospital. A good
doctor does not grab a scalpel the moment the patient walks in. The doctor asks
what hurts, checks how bad it is, measures the vital signs, makes a guess, orders
the test that proves or kills that guess, stabilises the patient if they are in
danger, then finds the real cause and gives advice so it does not come back.

- symptom = what the patient says ("my chest hurts" / "checkout times out")
- scope = triage at the front desk: how bad, how many people, since when
- hypothesis = the doctor's guess ("the CPU is full")
- evidence = a test result that proves or kills the guess (a command's output)
- 60-second checklist = the vital signs everyone takes first (pulse, temperature, blood pressure)
- mitigate = stabilise the patient now (restart, kill, roll back), even before the diagnosis
- root cause = the real diagnosis ("an old process from yesterday still holds the port")
- verify = the check-up: run the same test that failed and see it pass
- prevent = the advice that stops it happening again (systemd, health checks)
- CPU = the doctors; load average = the queue in the waiting room
- a task in state D = a patient waiting for the X-ray machine (the disk); still counted in the queue
- OOM killer = the beds run out, so the hospital sends home the patient using the most beds (SIGKILL)
- connection refused = the room's door is locked: nobody is listening on that port
- connects but hangs = the door opens, a doctor sits there, but never speaks

What the first answer from `curl` tells you:

```
what curl says                        plain meaning                      next suspect
------------------------------------  ---------------------------------  ----------------------------------
answers 200 fast                      healthy from here                  the problem is elsewhere (DNS, LB)
HTTP 500 / 502 / 503                  app is reachable but broken        app logs, its backends
(7) Couldn't connect to server        refused: nobody listens there      is the service running? right port?
connected, then (28) timed out        something listens, never answers   who owns the port? ss -tlnp, ps, strace
(6) Could not resolve host            the name does not turn into an IP  DNS, /etc/hosts
slow but answers                      overloaded or waiting              the 60-second checklist (CPU, mem, disk)
```

The vital signs, and the value that means trouble:

```
command          reads                                 trouble looks like
---------------  ------------------------------------  ------------------------------------------
uptime           load average 1, 5, 15 min             load much bigger than nproc
free -m          memory; read "available"              available near 0, swap in use
vmstat 1         r (run queue), si/so, wa              r > CPUs, si/so not 0, wa high
df -h / df -i    space / inodes (file slots)           Use% or IUse% at 100%
dmesg -T         kernel messages                       "Out of memory: Killed process", I/O errors
ss -tlnp         who listens on which port, Recv-Q     wrong process on the port, Recv-Q growing
```

🎬 **What the system does, step by step.** This is the lab's story. Times come
from `deploy.log`; PIDs from one real run.

```
event or command (who)                         state after it
---------------------------------------------  -----------------------------------------------------------
01:47 python3 .../releases/v41/server.py       PID 486 holds :8080, waits forever for /run/checkout/cache.ready
      (on-call, by hand)                       (it accepts TCP connections but never answers them)
02:10 pkill -f /opt/checkout/current/server.py "no process matched": 486's command line says releases/v41
      (deploy)
02:10 current -> v42; start-checkout (deploy)  v42 log: "FATAL cannot listen on :8080: [Errno 98] Address
                                               already in use" -> v42 exits. Deploy still prints "finished OK"
curl -v -m 3 http://127.0.0.1:8080/  (you)     "Connected to 127.0.0.1 port 8080", then
                                               "Operation timed out after 3003 milliseconds with 0 bytes
                                               received", exit 28  -> shape: connects but hangs
ss -tlnp 'sport = :8080'                       LISTEN  Recv-Q 2  users:(("python3",pid=486,fd=3))
                                               (2 connections queued, never picked up)
ps -fp 486                                     python3 /opt/checkout/releases/v41/server.py  <- the OLD release
cat /usr/local/bin/start-checkout              the normal start runs /opt/checkout/current/server.py
strace -p 486                                  newfstatat("/run/checkout/cache.ready") = -1 ENOENT,
                                               sleep 1 s, same call again, round after round
kill 486            (SIGTERM, polite)          log: "SIGTERM received, draining..."; PID 486 still alive
kill -9 486         (SIGKILL, forced)          PID 486 gone; ss 'sport = :8080' shows no listener
/usr/local/bin/start-checkout                  "checkout started (pid 519)"; log: "checkout[v42] listening
                                               on :8080"
curl -s -m 3 http://127.0.0.1:8080/            "checkout OK"; ss shows only pid=519 on :8080  -> verified
```

What if you just run `start-checkout` again without stopping PID 486? v42 fails
with "Address already in use" a second time, curl still hangs, and you have
"restarted the app" without changing anything.

## Learn

### 1. The loop: the same eight steps every time

1. **Symptom.** Start from what the user sees, in their words: "checkout times out".
2. **Scope.** Who is affected, how badly, since when? All users or one? Since the
   02:10 deploy? This decides how fast you must act.
3. **Hypothesis.** Say one guess out loud: "the CPU is full".
4. **Evidence.** Run the command that proves or kills the guess. If it is killed,
   make the next guess. Never change anything just to "see what happens".
5. **Mitigate.** If users are hurting, make them happy first: restart, kill, roll
   back. Save evidence (logs, `ss`, `ps` output) before you restart.
6. **Root cause.** The real reason, including why nobody caught it.
7. **Verify.** Run the same test that failed (the same `curl`) and see it pass.
8. **Prevent.** Change the system so it cannot happen the same way again.

### 2. Reproduce from the user's side first

`curl -v -m 3 URL` (`-v` = talk out loud, `-m 3` = give up after 3 seconds)
tells you which **shape** the problem has. The exit code is a quick summary:

| curl result | Exit | Meaning |
|---|---|---|
| `Couldn't connect to server` | 7 | **refused**: nothing listens on that port |
| `Connected...` then `Operation timed out` | 28 | something listens but never answers |
| `Could not resolve host` | 6 | DNS problem, not the server |
| HTTP 5xx with a body | 0 | the app runs but fails inside |

### 3. The 60-second checklist

Run these before you change anything:

| Command | What you learn |
|---|---|
| `uptime` | load average: 1, 5, 15 minute numbers |
| `dmesg -T \| tail` | kernel errors: OOM kills, disk errors, crashes |
| `vmstat 1` | `r` run queue, `si/so` swapping, `wa` waiting for disk |
| `free -m` | memory; read the `available` column, not `free` |
| `df -h` and `df -i` | full disk, or out of inodes (file slots) |
| `top`, `ps aux --sort=-%cpu` / `--sort=-%mem` | which process eats CPU or memory |
| `ss -s`, `ss -tanp`, `ss -tlnp` | connection counts and states, who listens on which port |
| `journalctl -p err -b` | errors logged since this boot |
| `iostat -xz 1` (package sysstat) | per-disk busy % and wait time |
| `strace -p PID` | what system calls a stuck process is making |
| `lsof -p PID`, `lsof -i :8080` | files and sockets a process has open |

Real output from a healthy 4-CPU box, read line by line:

```
$ uptime
 14:15:51 up 27 min,  0 user,  load average: 0.86, 0.78, 0.73
$ free -m
               total        used        free      shared  buff/cache   available
Mem:           16087         657       15096          17         593       15429
Swap:              0           0           0
$ vmstat 1 2
procs -----------memory---------- ---swap-- -----io---- -system-- -------cpu-------
 r  b   swpd   free   buff  cache   si   so    bi    bo   in   cs us sy id wa st gu
 0  0      0 15459032   6660 601172    0    0  1142  5026 2226    8 10  3 86  0  0  0
 0  0      0 15475304   6660 601260    0    0     0     0  236  244  0  0 100  0  0  0
```

1. `uptime`: load 0.86 on 4 CPUs (`nproc` prints 4). Plenty of room.
2. `free -m`: `available` 15429 MB is what new programs can still get. `buff/cache`
   is disk cache the kernel gives back when asked, so a small `free` is normal.
3. `vmstat 1 2`: ignore the **first** line; it is the average since boot. From
   the second line: `r 0` (nobody waiting for a CPU), `si 0 so 0` (no swapping),
   `id 100` (CPU idle), `wa 0` (no time lost waiting for disk).

### 4. Load average, explained

**Load average** is the average number of tasks that are running or waiting to
run on a CPU. On Linux it also counts tasks stuck waiting for disk (state `D`,
"uninterruptible sleep"). Compare it with the number of CPUs (`nproc`):

| Load on 4 CPUs | Meaning |
|---|---|
| 0.8 | mostly idle |
| 4 | busy but fine: every CPU has work, nobody waits |
| 20 | work is queuing: 16 tasks wait on average |

The three numbers show the trend. `1.2, 5.8, 9.4` means it was bad and is
getting better. `9.4, 5.8, 1.2` means it is getting worse right now.

A high load with idle CPUs (`id` high in vmstat) points to disk or NFS waits,
not CPU. Look for `D` in `ps -eo pid,stat,cmd` and for a high `wa`.

### 5. Memory and the OOM killer

When memory and swap run out, the kernel's **OOM killer** (Out Of Memory)
picks the process with the highest `oom_score` and kills it with `SIGKILL`.
`SIGKILL` cannot be caught, so the app just "disappears" with no goodbye in its
own log. Look for `Out of memory: Killed process 1234 (java)` in `dmesg -T` or
`journalctl -k`; systemd shows the unit with result `oom-kill`. Before it gets
that far, you usually see `si`/`so` above 0 in vmstat (swapping) and the box
becomes very slow.

### 6. Disk: space, inodes, and busy

1. `df -h`: a filesystem at 100% `Use%` makes writes fail ("No space left on device").
2. `df -i`: every file uses one **inode** (a file slot). Millions of tiny files
   can fill `IUse%` while `df -h` still shows free space. Same error message.
3. `iostat -xz 1`: `%util` near 100 and a large `await` (milliseconds per
   request) mean the disk itself is the bottleneck.

### 7. The USE method

For every resource ask three questions: **U**tilization (how busy), **S**aturation
(how much work is waiting), **E**rrors.

| Resource | Utilization | Saturation | Errors |
|---|---|---|---|
| CPU | `us`+`sy` in vmstat/top | `r` > CPUs, load > CPUs | `dmesg` machine errors |
| Memory | `free -m` used | swapping (`si/so`), OOM kills | `dmesg` OOM lines |
| Disk | `%util` in iostat, `df -h` | `aqu-sz`, `await` in iostat | I/O errors in `dmesg` |
| Network | traffic vs link speed | dropped packets, full listen queue (`Recv-Q` in `ss -tlnp`) | `ip -s link` errors |

### 8. Looking inside one process

When the shape is "connects but hangs", walk from the port to the process:

```
$ ss -tlnp 'sport = :8080'
State  Recv-Q Send-Q Local Address:Port Peer Address:PortProcess
LISTEN 2      64           0.0.0.0:8080      0.0.0.0:*    users:(("python3",pid=486,fd=3))
$ ps -fp 486
UID          PID    PPID  C STIME TTY          TIME CMD
root         486       1  0 14:15 ?        00:00:00 python3 /opt/checkout/releases/v41/server.py
```

1. `ss -tlnp`: `-t` TCP, `-l` listening, `-n` numbers not names, `-p` the process.
   On a LISTEN line, `Recv-Q` is the number of connections waiting to be picked up
   by `accept()`, and `Send-Q` (64) is the size of that queue. A growing `Recv-Q`
   means the app is not taking new connections.
2. `ps -fp PID`: the full command line. Compare it with how the app is normally
   started. Here it is the old release.
3. `strace -p PID`: the system calls it makes right now. A loop of the same
   failing `newfstatat(... "/run/checkout/cache.ready") = -1 ENOENT` shows what it
   waits for.
4. `lsof -p PID -a -i`: its network sockets (`TCP *:8080 (LISTEN)`).

### 9. Mitigate safely

1. Smallest change first: stop **one** process by PID, not `pkill python3`.
2. Ask politely: `kill PID` sends `SIGTERM` (15). A good app cleans up and exits.
3. Check: `kill -0 PID` succeeds while the process is still alive.
4. Force only if needed: `kill -9 PID` sends `SIGKILL`, which cannot be ignored.
5. Confirm the port is free (`ss -tlnp`), start the app **the normal way**, then
   verify with the same `curl`.

## Do it
Open the break-fix lab: the checkout API times out. Scope it with curl, find who
really owns port 8080, read the app's logs, mitigate safely and verify.

## Check yourself
Take the quiz: load average, the USE method, reading vmstat and free, and the
order of the troubleshooting loop.

## Interview angle
Troubleshooting rounds score the **order** of your steps: scope the impact
before hunting the root cause, mitigate first when users are hurting, say what
evidence you are looking for before each command, and verify at the end. Talk
out loud: "I expect X; if I see Y instead, the next suspect is Z."
