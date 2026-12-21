---
id: os-containers-namespaces
title: Containers from the OS view, namespaces and cgroups
track: os
level: 2
minutes: 50
prerequisites: [os-io-interrupts]
skills: [namespaces, unshare-nsenter, cgroups-v2, resource-limits, oom-in-cgroup, container-vs-vm, docker-internals, capabilities-seccomp]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every backend, DevOps and SRE interview asks "what is a container, really?" and
"container vs VM". The honest answer is short: a container is **ordinary Linux
processes** that the kernel shows a private view of the system (**namespaces**)
and holds to a budget (**cgroups**), started on their own root file system.
Once you see that, Docker's `--memory`, Kubernetes `limits` and `requests`, the
"exit code 137" mystery and "why does my container ignore Ctrl+C" all make
sense. This lesson closes the OS track by tying processes, memory, file systems
and scheduling into the tool you use every day.

## Picture
![diagram](diagram.d2)

What `docker run --memory 100m` turns into:

![docker run](diagram-docker.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** One **apartment building** has one foundation, one
water tank and one electricity connection from the board: that is the Linux
**kernel**, shared by everyone. Each **flat** has its own name plate, its own
door numbers starting from 1, its own phone line and its own view of the
cupboards; people inside a flat cannot see the other flats. Each flat also has
a **prepaid meter** and a fuse that cuts off when the flat uses too much. A
**separate bungalow** with its own foundation and its own water tank is a
virtual machine.

- container = one flat (a group of normal processes on the shared kernel)
- kernel = the building's foundation and water tank (one for all flats)
- namespace = a wall that gives a flat its own private view of one thing
- UTS namespace = the flat's own name plate (hostname)
- PID namespace = door numbers inside the flat start again at 1 (the first process is PID 1)
- mount namespace = the flat's own view of the cupboards (its own list of mounted file systems)
- network namespace = the flat's own phone line (own interfaces, IPs, ports, routes, firewall)
- IPC namespace = the flat's own notice board (System V and POSIX message queues, shared memory)
- user namespace = "owner inside the flat" but a normal tenant to the building (root inside, unprivileged outside)
- cgroup namespace = the flat sees its own meter as the main meter
- time namespace = the flat's own idea of "time since the building opened" (boot and monotonic clocks)
- cgroup = the prepaid meter and fuse (memory.max, cpu.max, pids.max)
- root file system = the furniture the flat came with (the image, mounted with overlayfs)
- capabilities and seccomp = the society rules: even the flat owner may not touch the main switchboard
- `unshare` = build new walls and move in; `nsenter` = walk into an existing flat (`docker exec`)
- VM = a separate bungalow with its own foundation (its own kernel, on a hypervisor)

The eight namespaces and the three most-used cgroup limits:

```
namespace  isolates (own copy of)                      a container sees
pid        process ID numbers                          its app as PID 1, no host processes
mount      the list of mounts                          its own / (image), /proc, /dev
net        interfaces, IPs, routes, ports, firewall     its own eth0 and lo, its own port 80
uts        hostname and NIS domain name                hostname = container id
ipc        SysV IPC and POSIX message queues           no shared memory with the host
user       UID/GID numbers (mapped)                    root inside = an unprivileged UID outside (rootless)
cgroup     the cgroup tree's root                      /proc/self/cgroup shows "0::/"
time       CLOCK_MONOTONIC and CLOCK_BOOTTIME offsets  its own uptime (used for checkpoint/restore)

cgroup v2 file  docker flag          meaning                         when exceeded
memory.max      --memory 100m        hard memory cap (bytes)          reclaim, then OOM kill INSIDE the cgroup (exit 137)
cpu.max         --cpus 0.5           "50000 100000" = 50 ms per 100 ms  throttled (waits), never killed
pids.max        --pids-limit 100     max processes + threads          fork()/clone() fails with EAGAIN
```

🎬 **What the system does, step by step.** `docker run -d --name web --memory
100m nginx` on an Ubuntu 24.04 host with cgroup v2 and the systemd cgroup
driver. IDs and IPs are examples.

```
event                                         state after it
--------------------------------------------  -------------------------------------------------------------
docker CLI -> dockerd -> containerd -> runc   a bundle: config.json (namespaces, mounts, limits) + root fs path
image layers mounted with overlayfs           root fs = image layers (read-only, lowerdir) + empty upperdir (writes go here)
runc creates the cgroup                       /sys/fs/cgroup/system.slice/docker-3f2a....scope/
write memory.max                              memory.max = 104857600 (100 x 1024 x 1024)
                                              memory.swap.max = 104857600 (default: swap equal to --memory, if the host has swap)
                                              pids.max = max, cpu.max = "max 100000" (no limits asked for)
clone() with new namespaces                   new pid, mnt, uts, ipc, net, cgroup namespaces (no user ns by default)
network setup                                 veth pair: eth0 (172.17.0.2/16) inside, vethab12 on bridge docker0 outside
pivot_root to the overlay, mount /proc /dev   the process sees only the image's files and its own /proc
hostname set                                  hostname = 3f2a9c1b7e64 (inside the UTS namespace only)
drop capabilities, apply seccomp + AppArmor   14 default capabilities kept (no SYS_ADMIN, NET_ADMIN...);
                                              about 44 risky syscalls blocked (mount, reboot, kexec_load...)
exec nginx                                    nginx master = PID 1 inside, PID 48213 on the host; workers PID 29, 30
nginx serves traffic                          memory.current = 9 MB; pids.current = 3
a bug makes the nginx master (PID 1) grow    memory.current reaches memory.max: kernel reclaims page cache first
reclaim fails                                 OOM killer runs INSIDE this cgroup only: kills the biggest process,
                                              here the nginx master (if only a worker were killed, the master
                                              would start a new one and the container would keep running)
                                              memory.events: oom_kill 1. Host and other containers untouched
PID 1 dies                                    container exits with code 137 (128 + 9, SIGKILL); docker inspect: OOMKilled true
docker rm web                                 namespaces gone (no process holds them), cgroup directory removed,
                                              upperdir deleted, veth pair deleted
```

What if you run `docker run` with no `--memory` at all? memory.max stays `max`,
so a leaking container can eat the whole host's RAM and the host's OOM killer
may pick a random victim, perhaps your database in another container.

## Learn

### 1. A container is just processes

Run `docker run -d nginx`, then on the host `ps -ef | grep nginx`: the nginx
processes are right there in the host's process list, with host PIDs. There is
no "container object" in the kernel. A container is:
1. one or more **processes**,
2. placed in new **namespaces** (what they can see),
3. placed in a **cgroup** (how much they can use),
4. started on a **root file system** from an image (overlayfs),
5. with reduced privileges: dropped **capabilities**, a **seccomp** filter
   (allowed system calls), and an **AppArmor** or SELinux profile.

The kernel calls involved are `clone()` (start a process in new namespaces),
`unshare()` (move the calling process into new namespaces) and `setns()` (join
an existing one, what `nsenter` and `docker exec` do).

### 2. Namespaces, seen from the shell

Every process shows its namespaces as links in `/proc/PID/ns/`. Two processes
are in the same namespace when the numbers match. Real output from the lab's
box process:

```
$ ls -l /proc/$P/ns
cgroup -> cgroup:[4026531835]
ipc -> ipc:[4026532303]
mnt -> mnt:[4026532409]
net -> net:[4026532305]
pid -> pid:[4026532412]
uts -> uts:[4026532411]
...
```

Step by step, what the lab does:
1. **UTS**: `unshare --uts sh -c 'hostname lab-box; hostname'` prints `lab-box`;
   `hostname` outside still prints the old name.
2. **PID**: `unshare --pid --fork --mount-proc ps -o pid,comm` prints
   `1 ps`. `--fork` is needed because the process that calls `unshare` stays in
   the old PID namespace; only its children enter the new one. `--mount-proc`
   mounts a new `/proc` in a new mount namespace, so `ps` reads the new
   namespace's process list.
3. **A long-lived box**:
   `unshare --uts --pid --mount --fork --mount-proc boxed-app infinity &`.
   `lsns` lists all namespaces with the lowest PID using each one.
4. **Enter it**: `nsenter -t $P -u hostname box-1` changes the hostname inside
   the box only. `nsenter -t $P -p -m ps -o pid,comm` shows:

```
    PID COMMAND
      1 boxed-app
      2 ps
```

A namespace lives as long as a process is in it (or a file or bind mount holds
it open, which is how `ip netns add` keeps a network namespace alive).

### 3. PID 1 inside a namespace is special

The first process in a PID namespace is its **init**. Two consequences that
cause real outages:
1. The kernel does not deliver a signal to it unless it has set a **handler** for
   that signal. From the parent namespace only SIGKILL and SIGSTOP are forced.
   So `kill` (SIGTERM) on the lab's box does nothing; a shell-script entrypoint
   without a `trap` ignores `docker stop`, and Docker sends SIGKILL after 10 s.
2. Orphaned processes in the namespace are re-parented to it, so it must
   **reap** zombies. Use a real init (`docker run --init` adds tini) when your
   app does not.
When PID 1 of a namespace exits, the kernel kills every other process in it.

### 4. cgroups v2

A **cgroup** (control group) is a group of processes with resource accounting
and limits. In **cgroup v2** there is one tree, mounted at `/sys/fs/cgroup`.
Each directory is a cgroup; you create one with `mkdir` and remove it with
`rmdir` (only when empty). Moving a process in = writing its PID to
`cgroup.procs`. A parent lists which controllers its children may use in
`cgroup.subtree_control`.

| File | Meaning | Example |
|---|---|---|
| `memory.max` | hard limit in bytes | `104857600` or `max` |
| `memory.high` | soft limit: above it the group is throttled and reclaimed hard | `90M` |
| `memory.current` | usage now | `9437184` |
| `memory.events` | counters: `high`, `max`, `oom`, `oom_kill` | `oom_kill 1` |
| `cpu.max` | quota and period in microseconds | `50000 100000` = half a CPU |
| `cpu.weight` | share when CPUs are busy (1-10000, default 100) | `200` = twice the default |
| `pids.max` | max tasks (processes + threads) | `100` |
| `pids.current`, `pids.events` | count now; how many forks were refused | `max 1` |
| `io.max` | read/write bytes or IOPS per device | `8:0 rbps=10485760` |

What happens at each limit:
1. **memory.max**: the kernel first reclaims (drops page cache, swaps if
   allowed). If it still cannot fit, the **OOM killer runs inside that cgroup**
   and kills a process there (all of them if `memory.oom.group` is 1). The rest
   of the machine is not touched. The killed process's exit code is 137.
2. **cpu.max**: the group gets at most 50 ms of CPU time per 100 ms period, then
   it is **throttled** until the next period (`cpu.stat` counts
   `nr_throttled`). Never killed, just slower: a classic cause of latency spikes.
3. **pids.max**: `fork()` or `clone()` fails with `EAGAIN` ("Resource
   temporarily unavailable"). The lab hits it:

```
$ sh -c "echo \$\$ > $CG/cgroup.procs && exec spawn 10"
child 1 started (pid 235)
child 2 started (pid 236)
child 3 started (pid 237)
child 4 started (pid 238)
child 5: fork failed: Resource temporarily unavailable
started 4 of 10 children
$ cat $CG/pids.events
max 1
```

Only 4 children fit, because the shell itself (now running `spawn`) is the
fifth member. Older systems use **cgroup v1**: one tree per controller
(`/sys/fs/cgroup/pids/`, `/sys/fs/cgroup/memory/` with `memory.limit_in_bytes`).
The pids files have the same names in both, which is why the lab works on either.

### 5. From Docker and Kubernetes flags to the kernel

| You write | Kernel setting (cgroup v2) |
|---|---|
| `docker run --memory 100m` | `memory.max = 104857600` |
| `docker run --cpus 1.5` | `cpu.max = 150000 100000` |
| `docker run --pids-limit 200` | `pids.max = 200` |
| `docker run --cpu-shares 512` | `cpu.weight` (converted from shares) |
| Kubernetes `limits.memory: 256Mi` | `memory.max` of the container's cgroup: above it, OOM kill (OOMKilled, exit 137) |
| Kubernetes `limits.cpu: 500m` | `cpu.max = 50000 100000`: throttling |
| Kubernetes `requests.cpu: 250m` | `cpu.weight` (share under contention) and used by the scheduler to place the pod |
| Kubernetes `requests.memory: 128Mi` | used by the scheduler to place the pod; not a kernel limit by default |

`docker stats` and `kubectl top` read these same cgroup counters.

### 6. Container vs virtual machine

| | Container | Virtual machine |
|---|---|---|
| Kernel | shares the host kernel | its own guest kernel |
| Isolation by | namespaces, cgroups, capabilities, seccomp | hypervisor and hardware virtualization (VT-x, AMD-V) |
| Start time | milliseconds (it is a process start) | seconds (boots an OS) |
| Size | MBs (app + libraries) | GBs (a full OS) |
| Other OS kernels | no: Linux containers need a Linux kernel | yes: Windows on a Linux host is fine |
| Security boundary | weaker: one kernel bug can affect all | stronger: an attacker must escape the hypervisor |
| Examples | Docker, Podman, containerd, LXC | KVM/QEMU, Proxmox VMs, VMware, Hyper-V |

In between: **gVisor** (a user-space kernel in front of the container) and
**Kata Containers / Firecracker** (each container inside a tiny VM).

### 7. Common mistakes and cheat sheet

- Saying a container is "a lightweight VM". It has no kernel of its own.
- Forgetting `--fork` with `unshare --pid`: the caller stays in the old namespace.
- Moving your own shell into a tiny cgroup: then your next commands cannot fork.
- Expecting `kill` (SIGTERM) to stop PID 1 of a namespace that has no handler.
- Thinking a CPU limit kills a process. It throttles; only memory.max OOM-kills.
- Setting Kubernetes memory requests but no limits: the pod may use the node's RAM until the node is under pressure.

```
ls -l /proc/PID/ns        namespaces of a process      lsns              all namespaces
unshare --uts --pid --mount --fork --mount-proc CMD     new namespaces
nsenter -t PID -u -p -m CMD                             join them (docker exec)
mkdir /sys/fs/cgroup/G    new cgroup                   echo PID > G/cgroup.procs   move a process
G/memory.max G/cpu.max G/pids.max                       limits      G/*.events   what was hit
exit 137 = 128 + 9        killed by SIGKILL, often the OOM killer (docker inspect: OOMKilled)
```

## Do it
Open the lab (a privileged Ubuntu container, so you can make namespaces and
cgroups inside it). You change a hostname in a UTS namespace, become PID 1 in a
PID namespace, build a long-running box and enter it with nsenter, create a
cgroup with pids.max 5 and watch fork fail, move the box into the cgroup, and
clean up, finding out why SIGTERM does not stop a namespace's PID 1.

## Check yourself
Take the quiz: which namespace isolates what, what each cgroup limit does when
hit, container vs VM, and what `docker run --memory` really sets.

## Interview angle
Expect "what is a container under the hood", "container vs VM", "a pod was
OOMKilled with exit 137, explain", "CPU limit vs request", and "why does
`docker stop` take 10 seconds". Answer from the kernel up: namespaces for the
view, cgroups for the budget, overlayfs for the root file system, capabilities
and seccomp for safety, and PID 1 behaviour for signals.
