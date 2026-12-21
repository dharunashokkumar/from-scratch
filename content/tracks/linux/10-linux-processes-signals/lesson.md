---
id: linux-processes-signals
title: Processes and signals
track: linux
level: 1
minutes: 30
prerequisites: [linux-pipes-redirection]
skills: [process-model, ps-top, process-states, signals, kill-pkill, job-control, nice, proc-fs]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"The server is slow", "the app will not stop", "port 8080 is still in use after
I closed it": all of these are about processes. On call you need to find the
right process fast, see what it is doing, and stop it without losing data.
Interviewers ask about SIGTERM vs SIGKILL and zombie processes all the time.

## Picture
![diagram](diagram.d2)

Stopping a process, the safe order:

![signals](diagram-signals.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The computer is a busy **restaurant kitchen**. The
**recipe book** on the shelf does nothing by itself. Work only happens when a
**cook** picks up a recipe and starts cooking. Every cook wears a **badge
number**, and every cook was called in by another cook (their boss). The
**head chef** at the top was there first and called in everyone else. The
manager does not shout across the kitchen: they pass **notes** to a cook, and
most notes are polite requests the cook may answer in their own way.

- program = a recipe in the book (a file on disk, does nothing alone)
- process = a cook working from that recipe right now (has memory, open files)
- PID = the cook's badge number (unique while the cook is working)
- PPID = the badge number of the cook who called this one in (the parent)
- PID 1 = the head chef (`systemd` on a server, `tini` or your app in a container)
- process tree = who called in whom, all the way up to the head chef
- signal = a note passed to a cook by the manager (the kernel delivers it)
- `kill` = the manager's note pad (it sends any note, not only "die")
- trap / handler = the cook's own plan for a note ("if told to leave, wipe my station first")
- zombie = a cook who finished and left a time sheet on the counter; the boss has not picked it up yet
- D state = a cook standing at the delivery door waiting for a truck; cannot hear any note until it arrives
- nice = how polite a cook is when sharing the one stove (the CPU)
- `/proc` = the staff noticeboard: one card per cook with their recipe, address and tools

The notes the manager can pass:

```
note      number  plain meaning                  can the cook choose what to do?
SIGHUP     1      "your phone line was cut"      yes; many daemons re-read config
SIGINT     2      "stop!" (you pressed Ctrl+C)   yes; most programs just exit
SIGKILL    9      security drags the cook out    NO: kernel removes it, no cleanup
SIGTERM   15      "please finish up and leave"   yes: save work, close files, exit
SIGCONT   18      "unfreeze, carry on"           no handler needed, it just resumes
SIGSTOP   19      "freeze where you stand"       NO: cannot be caught or ignored
SIGTSTP   20      "pause" (you pressed Ctrl+Z)   yes, but by default it pauses

kill PID        sends 15 (SIGTERM), the default
kill -9 PID     sends 9  (SIGKILL), the last resort
exit code after a signal = 128 + number: TERM -> 143, KILL -> 137, INT -> 130
```

🎬 **What the system does, step by step.** This is the lab's kitchen. Setup
starts three cooks: `fake-api` (stops politely on SIGTERM), `cpu-burner` (an
endless loop that ignores SIGTERM) and `supervisor` (which calls in a `worker`
with `JOB_QUEUE=emails-high`). PIDs are from one run; yours will differ.

```
command or event (who)                   state after it
---------------------------------------  ------------------------------------------------
setup starts the three programs          164 fake-api S | 165 cpu-burner R 98% CPU | 166 supervisor S
supervisor starts worker                 168 worker S, PPID 166, cwd /srv/jobs
fake-api loop, round 1                   starts sleep 1 (PID 172), waits for it   tree: fake-api(164)---sleep(172)
fake-api loop, round 2                   172 ended; starts sleep 1 (PID 175), waits
fake-api loop, round 3                   175 ended; starts sleep 1 (PID 177), waits ... and so on
pgrep -x fake-api            (you)       prints 164
ps -o ppid= -p 168           (you)       prints 166  -> ps -o comm= -p 166 prints supervisor
tr '\0' '\n' </proc/168/environ          JOB_QUEUE=emails-high (plus PWD=/srv/jobs, PATH=...)
ps -eo pid,comm,pcpu --sort=-pcpu        first row: 165 cpu-burner 98.0
renice -n 15 -p 165          (you)       "165 (process ID) old priority 0, new priority 15"; NI 15
kill 164   (SIGTERM to fake-api)         round 4 never starts: the trap runs instead,
                                         writes "graceful shutdown" to /lab/api-shutdown.log,
                                         kills its sleep 177, exit 0. PID 164 is gone.
pgrep -x fake-api            (you)       prints nothing, exit code 1
kill 165   (SIGTERM to cpu-burner)       trap '' TERM = ignore. 165 still R, still burning CPU
kill -STOP 165               (you)       165 state T (stopped): frozen, uses no new CPU
kill -CONT 165               (you)       165 state R again
kill -9 165                  (you)       kernel removes it at once. No trap, no cleanup.
ps -o pid,stat,comm -p 165   (you)       prints only the header line, exit code 1
```

What if you start with `kill -9 164` on fake-api? It dies at once, its trap
never runs, `/lab/api-shutdown.log` is never written, and in a real app the
half-written data and the lock file stay behind.

## Learn

### 1. Program, process, PID and parent

A **program** is a file on disk, like `/usr/bin/sleep`. A **process** is a
program that is running. The kernel gives it memory, a list of open files, a
current folder, a user and a number: the **PID** (process ID). One program can
run as many processes at once: nginx runs one master and several workers, all
from the same file.

Every process is started by another one, its **parent**. The parent's PID is
the **PPID**. Follow the parents up and you always reach **PID 1**: `systemd`
on a server, often `tini` or your own app inside a container. This family is
the **process tree**.

How a new process is born, step by step:
1. You type `sleep 300 &` in bash (PID 7).
2. bash makes a copy of itself (this is called **fork**). The copy gets a new
   PID, 159, and PPID 7.
3. The copy replaces its own code with `/usr/bin/sleep` (this is **exec**). It
   keeps PID 159.
4. When sleep ends, it leaves an **exit code** for its parent. bash collects it
   (this is **wait**) and the kernel frees PID 159.

A real view of that moment:

```
$ ps -o pid,ppid,stat,ni,comm
    PID    PPID STAT  NI COMMAND
      1       0 Ss     0 docker-init
      7       1 S      0 bash
    159       7 S      0 sleep
    160       7 R      0 ps
```

### 2. Seeing processes

| Command | Shows |
|---|---|
| `ps aux` | every process: USER, PID, %CPU, %MEM, STAT, TIME, COMMAND |
| `ps -ef` | same idea, with PPID |
| `ps -eo pid,ppid,ni,comm --sort=-pcpu` | pick your own columns and sort |
| `pstree -p` | the tree with PIDs |
| `top` / `htop` | live view; in top press `P` (CPU), `M` (memory), `q` (quit) |
| `pgrep -x nginx` | PIDs by exact name (`pgrep -a` also prints the command) |

`ps` and `pgrep` come from `procps`, `pstree` from `psmisc`; the lab installs both.

The tree from the lab, real output:

```
$ pstree -p
docker-init(1)---bash(7)-+-cpu-burner(165)
                         |-fake-api(164)---sleep(172)
                         `-supervisor(166)---worker(168)---sleep(170)
```

**%CPU** is the share of one CPU used over the process's life; **TIME** is
total CPU seconds so far. A busy loop shows %CPU near 100 and a growing TIME.

### 3. Process states (the STAT column)

| Letter | State | In the kitchen |
|---|---|---|
| R | running, or ready and waiting for a CPU | cooking at the stove |
| S | sleeping, waiting for something (most processes) | waiting for the timer |
| D | uninterruptible sleep, stuck on disk or network storage | waiting at the delivery door |
| Z | zombie: finished, parent has not collected the exit code | time sheet left on the counter |
| T | stopped (paused by Ctrl+Z or SIGSTOP) | frozen in place |

Extra letters after the first one: `s` = session leader, `N` = low priority
(nice above 0), `+` = in the foreground of a terminal.

A zombie you can make yourself. `bash -c "sleep 1 & exec sleep 3"` starts a
child `sleep 1`, then turns the parent into `sleep 3`, a program that never
collects children:

```
    PID    PPID STAT COMMAND
    176       7 S    sleep      <- the parent (was bash, now sleep 3)
    178     176 Z    sleep      <- the child: done, nobody collected it
```

A zombie uses no CPU and no memory, only a slot in the process table. You
cannot kill it (it is already dead). You fix or restart the **parent**; when
the parent dies, PID 1 adopts the zombie and collects it.

### 4. Signals: the notes

A **signal** is a small numbered message that the kernel delivers to a process.
`kill -l` lists them all. A program may set a **handler** (in bash: `trap`) to
decide what to do with most signals. Two cannot be caught: **SIGKILL (9)** and
**SIGSTOP (19)**.

| Signal | Number | Meaning | Can the program handle it? |
|---|---|---|---|
| SIGTERM | 15 | please exit (the default of `kill`) | yes, to clean up |
| SIGKILL | 9 | die now, done by the kernel | no |
| SIGINT | 2 | Ctrl+C | yes |
| SIGHUP | 1 | terminal closed; many daemons reload config | yes |

How to send them:
1. `kill 164` sends SIGTERM. Same as `kill -TERM 164` or `kill -15 164`.
2. `kill -9 164` sends SIGKILL.
3. `pkill -x fake-api` sends SIGTERM by exact name; `pkill -KILL -x name` sends SIGKILL.
4. `kill -0 164` sends nothing; it only answers "does 164 exist?" with its exit code.

You can read which signal ended a process from its exit code: **128 + the
signal number**. Real results from bash:

```
sleep 300 & kill $!;      wait $!; echo $?   ->  143   (128 + 15, TERM)
sleep 300 & kill -9 $!;   wait $!; echo $?   ->  137   (128 + 9,  KILL)
sleep 300 & kill -INT $!; wait $!; echo $?   ->  130   (128 + 2,  INT)
```

So when a container or service says "exited with 137", something sent SIGKILL,
very often the out-of-memory killer.

### 5. The safe way to stop something

1. Find it: `pgrep -a name` or `ps aux | grep name`.
2. Send SIGTERM: `kill PID`. The program can finish writes, close connections
   and remove its lock or PID file.
3. Wait a few seconds and check: `ps -p PID` (only a header means it is gone).
4. Only if it is still there, send SIGKILL: `kill -9 PID`. It skips all
   cleanup, so expect stale lock files.

Two surprises:
- A process in **D** state ignores even SIGKILL until its disk or network
  storage call returns. Fix the storage, not the process.
- `kill` on a PID that does not exist prints `kill: (99999) - No such process`
  and returns exit code 1, so check the number first.

### 6. Jobs in your shell

`cmd &` runs a command in the background. `jobs` lists your shell's jobs, `fg`
brings one back to the front, Ctrl+Z pauses the front one (state T) and `bg`
resumes it in the background. Closing the terminal sends SIGHUP to its jobs;
`nohup cmd &` makes the command ignore SIGHUP so it keeps running. For real
services use systemd (lesson 13).

### 7. Niceness: sharing the CPU

**Niceness** is a politeness number from -20 (greedy) to 19 (very polite).
Higher nice means a smaller share of CPU when several processes want it.

```
$ nice -n 10 sleep 5 &          # start polite
$ renice -n 15 -p 4242
4242 (process ID) old priority 10, new priority 15
$ ps -o pid,ni,comm -p 4242
    PID  NI COMMAND
   4242  15 sleep
```

Normal users may only make a process **more** polite. Making it greedier again
needs root with the `CAP_SYS_NICE` power. Surprise: Docker drops that power by
default, so even root in a container gets `renice: failed to set priority ...
Permission denied` when it tries to go back down.

### 8. /proc: the live noticeboard

The kernel shows each process as a folder `/proc/PID/`. `ps` reads from here.

| Path | What it holds |
|---|---|
| `/proc/PID/cmdline` | full command line, parts separated by NUL bytes |
| `/proc/PID/environ` | environment at start, NUL-separated |
| `/proc/PID/cwd` | link to its working folder |
| `/proc/PID/fd/` | one link per open file: 0 stdin, 1 stdout, 2 stderr |

**NUL** is the byte with value 0. Turn it into newlines to read it:

```
$ tr '\0' '\n' < /proc/168/environ | grep JOB
JOB_QUEUE=emails-high
$ ls -l /proc/168/cwd
lrwxrwxrwx 1 root root 0 Dec 21 14:14 /proc/168/cwd -> /srv/jobs
```

Only the owner or root may read `environ`: it often holds secrets.

## Do it
Open the lab: find PIDs and parents, read a process's environment from /proc,
find the CPU hog, renice it, stop an app gracefully, and kill one that ignores
SIGTERM.

## Check yourself
Take the quiz: process states, signal numbers, zombies, and what `kill` sends by
default.

## Interview angle
Expect "SIGTERM vs SIGKILL", "what is a zombie and how do you remove it", and
"the box is at 100% CPU, what do you do". Show the order: find it (`top`, `ps`),
understand it (`/proc`, parent, logs), then the gentlest fix (renice, SIGTERM)
before SIGKILL.
