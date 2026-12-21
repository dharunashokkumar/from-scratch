### Q: What is the difference between SIGTERM and SIGKILL? When do you use each?
**Mode:** no-ai

- SIGTERM (15) is a request. The process can catch it and shut down cleanly:
  finish the current request, flush buffers, close DB connections, delete its
  PID or lock file. `kill PID`, `systemctl stop`, `docker stop` and Kubernetes
  all send SIGTERM first.
- SIGKILL (9) is done by the kernel. The process cannot catch, block or ignore
  it, so no cleanup runs. You may get half-written files and stale locks.

Use SIGTERM, wait a few seconds (systemd waits `TimeoutStopSec`, Docker 10 s,
Kubernetes `terminationGracePeriodSeconds`), then SIGKILL only if it is still
there. Exit code 143 = killed by SIGTERM, 137 = by SIGKILL.

**Follow-ups:**
- Why does `docker stop` take 10 seconds for some containers? (PID 1 in the container does not handle SIGTERM, for example a shell script, so Docker waits and then sends SIGKILL. Use `exec` in the entrypoint or `--init`.)
- Can root ignore SIGKILL? (No. Only a process stuck in D state delays it until the kernel call returns.)

### Q: What is a zombie process? What is an orphan? How do you deal with many zombies?
**Mode:** no-ai

- Zombie (STAT `Z`, `<defunct>`): the process has exited, but its parent has not
  called `wait()` to read the exit code. It holds only a PID table slot, no
  memory or CPU.
- Orphan: a running process whose parent died. PID 1 (or a "subreaper") adopts
  it and will reap it when it exits.

You cannot kill a zombie, it is already dead. Find the parent:
`ps -o ppid= -p <zombie PID>`, then fix or restart that parent. When the parent
exits, PID 1 adopts the zombies and reaps them. Many zombies mean a bug in the
parent's child handling. In containers, a PID 1 that does not reap (a bare app
or shell) causes this, hence `docker run --init` (tini).

**Follow-ups:**
- Can zombies break a server? (Yes if there are enough to hit the PID limit, `pid_max` or a cgroup `pids.max`; then fork fails.)
- How do you list all zombies? (`ps -eo pid,ppid,stat,comm | awk '$3 ~ /^Z/'`.)

### Q: The server is at 100% CPU and the app is slow. Walk me through it.
**Mode:** no-ai

1. Scope first: is it one box or all of them, since when, did a deploy happen?
2. `uptime` for load, then `top` (press `P`, then `1` for per-CPU). Is it one
   process, user time (`us`) or system time (`sy`), or high `wa` (waiting on disk)?
3. Identify the process: `ps -o pid,ppid,user,etime,cmd -p PID`,
   `cat /proc/PID/cmdline | tr '\0' ' '`, its service (`systemctl status PID`),
   and its logs.
4. Is it expected (batch job) or a runaway loop? For threads: `top -H -p PID`.
5. Mitigate gently: `renice -n 19 -p PID`, or stop the job with SIGTERM, or
   take the box out of the load balancer. SIGKILL only if SIGTERM fails.
6. Root cause and prevention: the bug, a CPU limit (`CPUQuota=` in systemd or a
   container limit), an alert.

**Follow-ups:**
- Load average is 30 but CPU is mostly idle. What is going on? (Load counts D-state processes too: likely stuck I/O, check `wa`, `dmesg`, `iostat`, NFS.)
- How do you see what a process is doing right now without stopping it? (`strace -p PID`, `/proc/PID/stack`, `py-spy` or `perf top` for CPU.)

### Q: You closed your SSH session and your long-running script stopped. Why, and how do you prevent it?
**Mode:** no-ai

Closing the terminal sends SIGHUP to the shell, which passes it to its jobs;
the default action of SIGHUP is to exit. Options:

- `nohup ./job.sh > job.log 2>&1 &` ignores SIGHUP; output goes to the log.
- `setsid` or `disown` detaches it from the shell.
- `tmux` or `screen`: run it inside a session you can reattach to later.
- Best for anything that matters: run it as a service or a transient unit,
  `systemd-run --unit=job ./job.sh`, so it has logs and restart rules.

**Follow-ups:**
- What does SIGHUP do to nginx? (It reloads the config and starts new workers, a graceful reload.)
- How do you find out if the job is still running later? (`pgrep -af job.sh`, or `systemctl status job` for systemd-run.)

### Q: An AI assistant suggested this to "clean up stuck Java processes" on a shared server. Review it.
**Mode:** ai-pair

```
kill -9 $(ps aux | grep java | awk '{print $2}')
```

Problems:
1. `grep java` matches any line containing "java": other teams' services, an
   editor with `java` in a file name, and the `grep java` process itself (so
   kill prints an error for a PID that is already gone).
2. It goes straight to `-9`, so no service shuts down cleanly. Databases or
   brokers written in Java (Kafka, Elasticsearch) can lose or corrupt data.
3. No scope: it hits every user's processes when run as root.
4. "Stuck" is not defined. A process in D state ignores -9 anyway.

Safer approach:

```
pgrep -a -u appuser -f 'java .*myapp.jar'   # look first, exact match, one user
pkill -TERM -u appuser -f 'java .*myapp.jar'
sleep 15
pgrep -u appuser -f 'java .*myapp.jar' && pkill -KILL -u appuser -f 'java .*myapp.jar'
```

Better still: if it runs under systemd, `systemctl restart myapp` does the
TERM-then-KILL dance with the right timeout and logs it. Verify by listing first
(`pgrep -a`) and showing the reviewer exactly which PIDs match before sending any
signal.

**Follow-ups:**
- Why is `pgrep -f` risky too? (It matches the full command line, so a pattern can match more than you think; always run `pgrep -a` with the same pattern first.)
- How would you take a thread dump before killing a hung JVM? (`kill -3 PID` (SIGQUIT) or `jcmd PID Thread.print`, to find the root cause.)
