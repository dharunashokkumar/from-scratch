### Q: "The website is slow." You have SSH to the server. Walk me through the first five minutes.
**Mode:** no-ai

1. Scope before anything else: which endpoint, all users or some, since when,
   did anything change (deploy, config, traffic)? Reproduce it myself with a
   timeout: `curl -s -o /dev/null -w '%{http_code} %{time_total}\n' -m 5 URL`.
2. The 60-second checklist, without changing anything: `uptime` (load vs
   `nproc`), `dmesg -T | tail` (OOM, disk errors), `vmstat 1 5` (run queue,
   swap, iowait), `free -m` (available), `df -h; df -i`, `top` sorted by CPU and
   memory, `ss -s` and `ss -tanp` (connection pile-ups), `journalctl -p err -b`.
3. Name a hypothesis per finding and go deeper only there: `iostat -xz 1` for
   disk, `ps -fp PID`, `strace -p PID`, `lsof -p PID` for one process.
4. If users are hurting and I have a safe lever (roll back the deploy, restart
   one instance, shift traffic), mitigate first and keep the evidence (copy
   logs, note PIDs) so I can still find the root cause.
5. Verify with the same curl from step 1, and say what I would add to prevent it.

**Follow-ups:**
- How do you avoid making it worse? (Read-only commands first, one change at a time, write down what you changed.)
- What would you check first if only some users are slow? (Which backend, region or instance they hit; a load balancer with one bad node.)

### Q: What is load average, and is load 8 bad?
**Mode:** no-ai

It is the average number of tasks running or waiting to run, over 1, 5 and 15
minutes. On Linux it also counts tasks in uninterruptible sleep (`D`), usually
waiting for disk or NFS. Whether 8 is bad depends on CPU count: on 16 CPUs it is
half busy, on 2 CPUs work is queuing. The three numbers show the trend: `8, 4, 1`
is getting worse, `1, 4, 8` is recovering. High load with idle CPUs means I/O
waits, so I would check `vmstat` (`b`, `wa`) and `iostat -xz 1`, and look for `D`
processes with `ps -eo state,pid,cmd | grep '^D'`.

**Follow-ups:**
- Which column in vmstat shows CPU saturation? (`r`, the run queue, compared with the CPU count.)
- Why can a hung NFS mount push load to 100 on an idle box?

### Q: A process "just disappears" every few hours. Nothing in its log. How do you investigate?
**Mode:** no-ai

Something killed it from outside, most likely the OOM killer, since `SIGKILL`
gives the app no chance to log. Check `dmesg -T | grep -i -e 'out of memory' -e
'killed process'` or `journalctl -k -g oom`. If it runs under systemd,
`systemctl status app` shows `Result: oom-kill` or `status=9/KILL`. Then
measure memory over time (`ps -o pid,rss,cmd -p PID` in a loop, or the unit's
`MemoryCurrent`) to tell a leak from a real need. Mitigate with a restart policy
and a `MemoryMax=` limit so one service cannot take the box down; fix the leak or
size the box. Other killers to rule out: a cgroup limit, a watchdog, a cron job
or a deploy script that runs `pkill`.

**Follow-ups:**
- How does the kernel choose a victim? (Highest `oom_score`, mostly memory use, adjusted by `oom_score_adj`.)
- Why is disabling the OOM killer a bad idea?

### Q: A request hangs. ss shows the app listening and many connections in CLOSE-WAIT. What is going on?
**Mode:** no-ai

`CLOSE-WAIT` means the other side closed the connection but our process has
not called `close()` on its socket. Many of them point at the application:
threads stuck (waiting on a database or a lock) or a socket leak. Steps:
`ss -tanp state close-wait` to see which process holds them, `ls /proc/PID/fd |
wc -l` against `ulimit -n` to see if it is running out of file descriptors,
`strace -f -p PID` to see what the threads are blocked on, and the app's thread
dump if it has one. Mitigate with a restart, then fix the code path that forgets
to close or the call that has no timeout.

**Follow-ups:**
- How is `TIME-WAIT` different, and is it a problem? (Normal after an active close; only a concern at very high connection rates.)
- What does a full listen queue look like in `ss -tlnp`? (`Recv-Q` reaching `Send-Q` on the LISTEN line.)

### Q: An AI assistant gave you this one-liner to "free memory" on a slow server: `sync; echo 3 > /proc/sys/vm/drop_caches; kill -9 $(ps aux --sort=-%mem | awk 'NR==2{print $2}')`. Review it.
**Mode:** ai-pair

It is dangerous and treats the wrong symptom:
- `drop_caches` throws away the page cache, which is reusable memory, not a
  leak. The box gets slower right after, because every file must be read from
  disk again. `free -m` "available" already counts that cache.
- `kill -9` on the biggest process is a blind guess. It could be the database
  or the app you are trying to save. `-9` gives it no chance to flush data.
- `NR==2` assumes the header is line 1 and that the top process is the culprit;
  nothing proves memory is even the problem.

What I would do instead: confirm the symptom (`free -m` available, `vmstat 1`
for `si/so`, `dmesg -T` for OOM lines), find the process that grows
(`ps aux --sort=-%mem | head`), and mitigate the specific service the clean way
(`systemctl restart app`) while keeping evidence. In the interview I would say:
"The script deletes evidence and may kill the wrong thing. Here is how I verify
first, and the smallest action I would take."

**Follow-ups:**
- When is dropping caches legitimate? (Benchmarking cold-cache performance on a test box.)
- How would you cap one service's memory so it cannot starve others? (`MemoryMax=` in its systemd unit.)
