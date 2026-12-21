### Q: Draw the process state diagram and explain every transition.
**Mode:** no-ai

Five states (Galvin): **new, ready, running, waiting (blocked), terminated**.
Six arrows, each with its cause:

1. new to ready, **admitted**: the OS finished building the PCB.
2. ready to running, **dispatch**: the short-term scheduler picked it for a free CPU.
3. running to ready, **interrupt / timeout**: its time slice ended (timer
   interrupt) or a higher-priority process became ready (preemption).
4. running to waiting, **I/O or event wait**: it called `read()`, `sleep()`,
   `wait()`, or tried to take a lock that is held.
5. waiting to ready, **I/O or event completion**: the device interrupt arrived.
6. running to terminated, **exit**: `exit()`, return from `main`, or killed.

Key points: there is no waiting to running arrow (a woken process queues first),
only a running process can block or exit, and at most one process per core is
running. With swapping, the seven-state model adds ready/suspend and
blocked/suspend, managed by the medium-term scheduler.

**Follow-ups:**
- Which scheduler does what? (Long-term admits new jobs, short-term picks the next ready process many times a second, medium-term swaps processes out and in.)
- How does this map to Linux ps? (R = running or ready, S and D = waiting, T = stopped, Z = terminated but not reaped.)
- Can a process go from ready to waiting? (No. It must be running to ask for I/O.)

### Q: What is a zombie process and what is an orphan? How do you get rid of zombies?
**Mode:** no-ai

- **Zombie**: the child has exited, the kernel freed its memory and files, but
  kept its PID and exit status because the parent has not called
  `wait()`/`waitpid()` yet. `ps` shows `Z` and `<defunct>`.
- **Orphan**: the parent exited while the child is still running. The kernel
  re-parents the child to the nearest subreaper or to PID 1, which reaps it later.

`kill -9` on a zombie does nothing, it is already dead. Fix the **parent**: make it
reap (a SIGCHLD handler that loops `waitpid(-1, &st, WNOHANG)`), or set
`signal(SIGCHLD, SIG_IGN)` so children are reaped automatically, or kill or
restart the parent so PID 1 adopts and reaps the zombies.

Find them: `ps -eo pid,ppid,stat,comm | awk '$3 ~ /^Z/'`, then look at the PPID.

**Follow-ups:**
- Does a zombie use memory? (No user memory; only a small kernel record and a PID. The danger is running out of PIDs, then fork fails.)
- Who reaps orphans inside a Docker container? (PID 1 of the container. If that is your app and it never waits, zombies pile up; use docker run --init (tini) or a real init.)
- Can a process be a zombie and an orphan at once? (Yes for a moment: if a zombie's parent dies, the zombie is re-parented to PID 1, which then reaps it.)

### Q: A process is in state D and ignores kill -9. Load average is 40 but CPU is idle. Explain.
**Mode:** no-ai

`D` is uninterruptible sleep: the process is inside the kernel waiting for I/O
that must not be interrupted, usually a disk, an NFS mount or a stuck storage
device. Signals, including SIGKILL, are delivered only when that kernel call
returns. Linux load average counts runnable (`R`) **and** `D` processes, so many
tasks stuck on dead storage give a high load with an idle CPU.

Steps: `ps -eo pid,stat,wchan:32,comm | awk '$2 ~ /D/'` to see where they wait,
`dmesg` for disk or NFS errors, `cat /proc/<PID>/stack` (root) for the kernel
stack, check mounts (`mount`, `df` may itself hang on a dead NFS mount). Fix the
storage (bring the NFS server back, unmount with `umount -l`, replace the disk).

**Follow-ups:**
- What is state I? (Idle kernel threads. Like D they cannot be woken by signals, but they do not count in load average.)
- Why not make every sleep interruptible? (Some driver paths cannot be safely abandoned halfway. Newer code uses TASK_KILLABLE, which only fatal signals can wake.)

### Q: Why is PID 1 special, and why does docker run --init exist?
**Mode:** no-ai

PID 1 is the first user process (`systemd` on most servers). Two special jobs:
1. It **adopts orphans** and must **reap** them by calling `wait()` in a loop.
2. The kernel protects it: signals it has no handler for are ignored (even SIGKILL when sent from inside its own namespace), and if
   PID 1 dies, the whole system (or the whole PID namespace, the container) goes down.

In a container, your app often becomes PID 1. A typical app does not reap
orphans, so zombies from child processes pile up, and it may not handle
SIGTERM, so `docker stop` waits 10 seconds and then sends SIGKILL. `--init`
starts `docker-init` (tini) as PID 1: it reaps zombies and forwards signals to
your app.

**Follow-ups:**
- What is a subreaper? (A process marked with prctl(PR_SET_CHILD_SUBREAPER); orphans below it are re-parented to it instead of PID 1. systemd --user and container runtimes use it.)
- What happens to the container if PID 1 exits? (All other processes in its PID namespace are killed with SIGKILL and the container stops.)

### Q: An AI wrote this forking TCP server. After a day the box cannot start new processes. Review it.
**Mode:** ai-pair

```c
for (;;) {
    int c = accept(s, NULL, NULL);
    if (fork() == 0) {
        handle(c);
        exit(0);
    }
    close(c);
}
```

The bug: the parent never calls `wait()`. Every finished child stays a
**zombie** holding a PID. After enough connections the PID limit (`pid_max`, or
the cgroup `pids.max`) is reached and `fork()` fails with EAGAIN.

Other problems:
1. No check for `fork() < 0`; on failure the parent silently drops the client.
2. The child keeps the listening socket `s` open; it should `close(s)` first.
3. `accept()` errors (returns -1) are not handled. Once a SIGCHLD handler is
   added, `accept()` can also fail with `EINTR` each time a child exits, unless
   the handler is installed with `sigaction` and `SA_RESTART`.

Fix the reaping with either:
```c
signal(SIGCHLD, SIG_IGN);                  /* children reaped automatically */
/* or a handler: */
void on_chld(int sig) { int e = errno; while (waitpid(-1, NULL, WNOHANG) > 0) {} errno = e; }
```

How to verify the AI's fix: run 1,000 connections in a loop
(`for i in $(seq 1000); do nc -z localhost 8080; done`) and count zombies with
`ps -eo stat | grep -c '^Z'`; it must stay at 0. Also check that `waitpid` is in a
loop (one SIGCHLD can stand for several exited children).

**Follow-ups:**
- Why loop in the handler instead of one waitpid call? (Signals do not queue: two children exiting together may produce one SIGCHLD.)
- Why save and restore errno in the handler? (waitpid can change errno and break code that the signal interrupted.)

### Q: You asked an AI for a monitoring script that alerts when a host has "stuck processes". What do you check in its answer?
**Mode:** ai-pair

What to verify before trusting it:
1. **Which states it counts.** `R` is normal (running or ready). Stuck usually
   means many `D` (storage) or a growing number of `Z` (a parent not reaping).
   An AI often alerts on `R` or treats `S` as stuck, which is wrong: `S` is
   normal idle sleeping.
2. **How it reads state.** `ps -eo stat` first letter, or `/proc/<pid>/stat`
   field 3. Parsing `ps aux` by column position breaks when a user name is long.
3. **Thresholds over time.** One zombie for a second is normal (exit before
   reap). Alert on zombies older than N minutes, or on a count that keeps
   growing, and report the **parent** PID and name, because that is what to fix.
4. **No dangerous "auto-fix".** Reject any line like `kill -9` on zombies (does
   nothing) or on D-state tasks (does nothing until I/O returns) or killing
   parents automatically.

Test it: create a zombie (`bash -c 'sleep 1 & exec sleep 600' &`) and check that
the alert fires and names the parent.

**Follow-ups:**
- Where else can you see the counts? (/proc/loadavg includes D tasks; node_exporter exposes node_procs_blocked and process states.)
- How would you alert on a single container? (Count inside its PID namespace, or watch the cgroup's pids.current against pids.max.)
