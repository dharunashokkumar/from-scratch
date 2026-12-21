### Q: What is a container, under the hood? How is it different from a virtual machine?
**Mode:** no-ai

A container is a group of ordinary Linux processes that the kernel gives:
1. **Namespaces** (what they see): pid, mount, net, uts, ipc, user, cgroup, time.
2. A **cgroup** (what they may use): memory.max, cpu.max, pids.max, io.max.
3. A **root file system** from an image, usually overlayfs (read-only layers plus
   a writable layer), entered with pivot_root.
4. **Reduced privileges**: a small capability set, a seccomp filter on system
   calls, an AppArmor or SELinux profile.

`ps` on the host shows the container's processes with host PIDs.

A VM runs its own guest kernel on a hypervisor (KVM, VMware). Containers share
the host kernel: they start in milliseconds and use MBs, but they cannot run a
different kernel, and a kernel vulnerability is shared by all of them, so the
isolation is weaker. gVisor and Kata Containers or Firecracker trade some speed
for VM-like isolation.

**Follow-ups:**
- Can a Linux container run on a Windows or Mac laptop? (Only inside a Linux VM; Docker Desktop runs one for you.)
- What is a rootless container? (One that uses a user namespace: root inside maps to your normal UID outside, so an escape lands as an unprivileged user.)

### Q: A Kubernetes pod keeps restarting with "OOMKilled" and exit code 137. Walk me through it.
**Mode:** no-ai

1. 137 = 128 + 9: the main process got **SIGKILL**. `OOMKilled` (in
   `kubectl describe pod` and `docker inspect`) says the kernel OOM killer did
   it.
2. The pod's `limits.memory` became `memory.max` of the container's cgroup. When
   `memory.current` reached it and reclaim failed, the OOM killer ran **inside
   that cgroup** and killed a process there. `memory.events` shows `oom_kill`.
3. Check usage: `kubectl top pod`, the container's metrics over time (a steady
   climb means a leak, a spike means a big request or batch).
4. Fix by cause: raise the limit if the app really needs more; fix the leak;
   for JVMs make the heap fit the limit (`-XX:MaxRAMPercentage`, container-aware
   since JDK 10); reduce concurrency.
5. Note the other OOM: if the **node** runs out of memory, the kubelet evicts
   pods (BestEffort first, then Burstable over their requests) and the node's
   kernel OOM killer may act, which is why requests should be realistic.

**Follow-ups:**
- What does memory.high do? (Soft limit: above it the group is throttled and reclaimed hard, but not killed; Kubernetes MemoryQoS uses it.)
- Why might a container be killed even though `top` inside shows low usage? (Page cache, tmpfs files and kernel memory charged to the cgroup count too; look at memory.stat.)

### Q: What is the difference between CPU requests and CPU limits in Kubernetes, at the kernel level?
**Mode:** no-ai

- `requests.cpu` is used by the **scheduler** to place the pod on a node with
  enough unreserved CPU, and becomes **cpu.weight** (CFS shares). It only matters
  when CPUs are busy: a container with twice the weight gets twice the share.
  When the node is idle, a container can use more than its request.
- `limits.cpu` becomes **cpu.max** (quota and period): 500m = `50000 100000`,
  50 ms per 100 ms. Above it the container is **throttled** until the next
  period, even if the node is idle. Never killed.
- Memory differs: `limits.memory` is a hard cap that OOM-kills; `requests.memory`
  is used for scheduling and eviction order, not enforced by the kernel by
  default.

Many teams set CPU requests but no CPU limits for latency-sensitive services,
because throttling causes tail-latency spikes; they keep memory limits.

**Follow-ups:**
- How do you see throttling? (cpu.stat in the container's cgroup: nr_periods, nr_throttled, throttled_usec; or the container_cpu_cfs_throttled_periods_total metric.)
- What are the QoS classes? (Guaranteed: requests = limits for all; Burstable: some requests; BestEffort: none. Eviction goes BestEffort first.)

### Q: Name the Linux namespaces and what each isolates. How do you inspect and enter them?
**Mode:** no-ai

| Namespace | Isolates |
|---|---|
| pid | process IDs (own PID 1) |
| mount | the mount table (own /) |
| net | interfaces, IPs, routes, ports, iptables/nftables, sockets |
| uts | hostname, NIS domain name |
| ipc | System V IPC, POSIX message queues |
| user | UID and GID mappings (root inside, normal user outside) |
| cgroup | the visible root of the cgroup tree |
| time | CLOCK_MONOTONIC and CLOCK_BOOTTIME offsets (kernel 5.6+) |

Inspect: `ls -l /proc/PID/ns` (same number = same namespace) or `lsns`. Create:
`unshare --uts --pid --mount --fork --mount-proc cmd`. Enter:
`nsenter -t PID -u -p -m -n cmd`, which is what `docker exec` does via
`setns()`. Debug a container's network with the host's tools:
`nsenter -t $(docker inspect -f '{{.State.Pid}}' web) -n ss -tlnp`.

**Follow-ups:**
- Which namespace does Docker not use by default? (user; you turn it on with userns-remap, or use rootless Docker or Podman.)
- How does a network namespace reach the outside? (A veth pair: one end inside as eth0, the other on a bridge like docker0, plus NAT rules on the host.)

### Q: An AI assistant suggested this to "fix" a container that cannot mount a FUSE file system. Review it.
**Mode:** ai-pair

```
docker run --privileged -v /:/host --pid=host myapp
```

What it does and why it is dangerous:
1. `--privileged` gives all capabilities, disables seccomp and AppArmor and
   exposes all host devices. Root in this container is effectively root on the
   host.
2. `-v /:/host` mounts the host's entire file system read-write: the app can
   change `/host/etc/shadow` or drop a cron job.
3. `--pid=host` shares the host PID namespace: it can see and signal every host
   process.
4. None of this is needed for FUSE.

Least-privilege version: `--device /dev/fuse --cap-add SYS_ADMIN` (and, if
AppArmor blocks the mount, a custom profile rather than unconfined), with no
host mounts beyond what the app needs. Even better, avoid FUSE in the container
and mount on the host.

What to verify yourself: read every flag in the AI's answer against the Docker
docs, ask "which capability does the failing system call need" (check with
`strace` or the error), and test that the app works with only that added.

**Follow-ups:**
- How would you find which capability is missing? (The error is usually EPERM from a specific syscall; `strace -f` shows it; capabilities(7) lists what each syscall needs.)
- Why is `--cap-add SYS_ADMIN` still risky? (It covers many operations, including mount; it is the "new root". Prefer narrower options when they exist.)

### Q: Why does docker stop take 10 seconds for some containers, and why do some leave zombie processes?
**Mode:** no-ai

The container's main process is **PID 1** in its PID namespace. The kernel
delivers a signal to a namespace's init only if it has a handler for it (SIGKILL
and SIGSTOP from outside are forced). A shell-script entrypoint such as
`sh -c "python app.py"` usually has no SIGTERM handler, so `docker stop`'s
SIGTERM is ignored; after the 10-second timeout Docker sends SIGKILL, and the
app never shuts down cleanly.

PID 1 also adopts orphaned processes and must **reap** them with `wait()`. An app
that is not written as an init leaves zombies.

Fixes: `exec` the real app in the entrypoint (`exec python app.py`) so it becomes
PID 1 and gets the signal; handle SIGTERM in the app; or run `docker run --init`
(tini), a tiny init that forwards signals and reaps zombies. In Kubernetes, the
same rules apply with `terminationGracePeriodSeconds` (default 30 s).

**Follow-ups:**
- What happens to the other processes when PID 1 exits? (The kernel kills every process in that PID namespace.)
- How do you prove the signal is ignored? (In the lab: kill the box's PID 1 with SIGTERM from outside; it survives; SIGKILL works.)
