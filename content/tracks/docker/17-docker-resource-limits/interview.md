### Q: A container keeps exiting with code 137. What does it mean and how do you find the cause?
**Mode:** no-ai

137 = 128 + 9, so PID 1 was killed with SIGKILL. Three usual causes:

1. **OOM kill**: the container hit its memory limit (or the host ran out of
   memory). `docker inspect -f '{{.State.OOMKilled}}'` is `true`, and
   `docker events` shows an `oom` event before `die`. The logs just stop
   with no stack trace.
2. **docker stop timeout**: the app ignored SIGTERM, so after 10 s Docker
   sent SIGKILL. `OOMKilled` is false and the stop took exactly the timeout.
3. **Someone ran docker kill** (or an orchestrator did).

For an OOM kill: compare the limit (`.HostConfig.Memory`) with real usage
(`docker stats`), check for a leak (usage climbing over time), then raise the
limit with headroom or fix the leak. I set `--memory-swap` equal to
`--memory` so the app fails fast instead of swapping.

**Follow-ups:**
- Why is there no error message in the logs? (SIGKILL cannot be caught or handled; the process gets no chance to print anything.)
- In Kubernetes, where do you see it? (`kubectl describe pod`: Last State Terminated, Reason OOMKilled, Exit Code 137.)
- Can the host's OOM killer kill a container that is under its own limit? (Yes, if the whole host runs out of memory; that is why every container should have a limit.)

### Q: Explain --cpus versus --cpu-shares (or Kubernetes CPU limits versus requests).
**Mode:** no-ai

- `--cpus 0.5` sets a **hard cap** (CFS quota): at most half a core per
  scheduling period, even if the host is idle. In Kubernetes this is the CPU
  **limit**.
- `--cpu-shares` sets a **weight** (default 1024). It only matters when the
  CPUs are fully busy: 1024 vs 512 splits time 2:1. On an idle host a
  low-share container can use everything. Kubernetes CPU **requests** map to
  this weight and are also used for scheduling.
- Going over a CPU cap means **throttling** (latency goes up), never a kill.

In practice many teams set CPU requests but no CPU limit for latency-sensitive
APIs, because throttling causes slow requests even when the node has spare
CPU, and set a limit for batch jobs and noisy neighbours.

**Follow-ups:**
- How do you notice throttling? (Latency spikes while CPU usage sits flat at the limit; cgroup throttling counters such as nr_throttled, exposed by cAdvisor as container_cpu_cfs_throttled_*.)
- A single-threaded app with --cpus 2 shows 100 % in docker stats. Why not 200 %? (One thread can only run on one core at a time; the limit is a ceiling, not a promise.)

### Q: Which restart policy would you use for a web API, a nightly job, and why?
**Mode:** no-ai

- Web API: `unless-stopped` (or `always`). It comes back after crashes and
  host reboots, and with unless-stopped a deliberate `docker stop` sticks
  during maintenance.
- Nightly job: `on-failure:3`. A clean exit 0 means done, so do not run it
  again; a failure gets a few retries, then it stays exited so someone looks.
- Never rely on a restart policy as the fix: a crash loop with growing
  `RestartCount` is still an outage. Docker backs off (100 ms, doubling) to
  limit the damage.

**Follow-ups:**
- What does `always` do after a manual `docker stop`? (Stays stopped until the daemon restarts, then starts again.)
- In Compose or Kubernetes, who restarts containers? (Compose uses the same Docker policies via `restart:`; Kubernetes uses the pod's restartPolicy and the kubelet, plus liveness probes.)

### Q: An AI assistant wrote this run command for Anu's notes API. Review it.
**Mode:** ai-pair

```
docker run -d --name notes --memory 64m --memory-swap -1 --cpus 8 --restart always notes:1.0
```

The AI said: "64 MB is enough for Python, -1 swap prevents OOM kills, 8 CPUs
makes it fast, and always keeps it up."

Problems:
1. `--memory-swap -1` gives **unlimited swap**. The app will not be killed,
   it will swap and become extremely slow, and it can push the host into
   swapping too. For servers set `--memory-swap` equal to `--memory`.
2. 64 MB was not measured. The python:3.12-alpine runtime alone uses about
   10-15 MB idle; with real traffic and data it may need much more. Size from
   `docker stats` under load, plus headroom.
3. `--cpus 8` on a 4-core host does not even start: Docker refuses it with
   `range of CPUs is from 0.01 to 4.00, as there are only 4 CPUs available`
   (exit 125). And a single-threaded Python server cannot use more than one
   core anyway.
4. No `--pids-limit`.
5. `--restart always` is acceptable for a service, but combined with a too
   small memory limit it becomes a silent OOM crash loop.

Better: `docker run -d --name notes -m 256m --memory-swap 256m --cpus 1
--pids-limit 200 --restart unless-stopped notes:1.0` with the memory value
taken from measurements.

How I verify: `docker inspect` the HostConfig values, load-test it while
watching `docker stats`, and confirm `OOMKilled=false` and `RestartCount=0`
afterwards.

**Follow-ups:**
- What does `docker stats` show as the limit when no -m is set? (The host's total memory.)
- How would you get alerted on OOM kills? (`docker events --filter event=oom`, or metrics from cAdvisor/Prometheus on container restarts and OOM events.)

### Q: How do Docker resource limits actually work under the hood?
**Mode:** no-ai

They are **cgroups** (control groups), a Linux kernel feature. Docker creates
one cgroup per container and writes the limits into it: memory max, CPU quota
and period, CPU weight, pids max. The kernel accounts every process in that
group, including child processes and threads, and enforces the limits
(reclaim and OOM kill for memory, throttling for CPU, failing fork for pids).
There are two versions: cgroup v1 (separate hierarchies per controller) and
cgroup v2 (one unified tree, used by modern distros and Kubernetes). Docker's
flags work the same on both; `docker info` shows which one the host uses, and
`docker inspect` shows the configured limits in a version-independent way.

**Follow-ups:**
- What is the difference between namespaces and cgroups? (Namespaces limit what a process can see; cgroups limit how much it can use.)
- Does a memory limit also limit the page cache? (Page cache used by the container's file I/O is charged to its cgroup too, but the kernel reclaims it before killing.)
