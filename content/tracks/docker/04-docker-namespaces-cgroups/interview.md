### Q: How are containers implemented in Linux?
**Mode:** no-ai

There is no "container" object in the kernel. A container is a normal process
(and its children) that runc starts with:

1. **Namespaces** for a private view: `pid` (own process tree, app is PID 1),
   `net` (own interfaces, IP, routing table, ports), `mnt` (own mount table, the
   image as `/` via pivot_root), `uts` (hostname), `ipc` (shared memory), and
   optionally `user` (UID mapping, off by default in Docker) and `cgroup`.
2. **cgroups** for limits and accounting: memory, CPU, pids, block I/O.
3. **A layered root filesystem** (overlayfs) from the image.
4. **Security filters**: dropped capabilities, a seccomp profile that blocks
   dangerous syscalls, AppArmor or SELinux.

Docker's stack: `docker` CLI -> `dockerd` -> `containerd` -> `containerd-shim`
-> `runc`, which does the kernel calls and then execs the app.

Proof on a host: `docker inspect -f '{{.State.Pid}}' shop` gives e.g. 6606;
`ps -p 6606` shows nginx; `/proc/6606/status` shows `NSpid: 6606 1`;
`ls -l /proc/6606/ns` shows namespace IDs different from the host's.

**Follow-ups:**
- What is the containerd shim for? (It is the container's parent, so containers keep running when dockerd or containerd restart, and it collects the exit code.)
- What does seccomp add? (A filter on system calls; Docker's default profile blocks around 40+ risky ones like mount or kexec_load.)

### Q: What happens when a container exceeds its memory limit? And its CPU limit?
**Mode:** no-ai

Memory is not compressible. When the memory cgroup is full and the kernel
cannot reclaim cache, the **OOM killer** kills a process in that cgroup with
SIGKILL. If it was PID 1 the container exits with **137** and
`docker inspect` shows `OOMKilled: true`. With a restart policy it comes back
and may loop. Only that container is affected; without a limit the host-wide
OOM killer may choose any process on the box.

CPU is compressible. Over `--cpus` the process is **throttled**: the CFS
scheduler gives it less time per period. It runs slower (higher latency), never
dies. `--pids-limit` makes fork() fail with EAGAIN ("can't fork").

**Follow-ups:**
- How do you confirm an OOM kill? (`docker inspect -f '{{.State.OOMKilled}} {{.State.ExitCode}}'`, `dmesg` / kernel log "Memory cgroup out of memory", `docker events` shows an oom event.)
- Why can a Java or Node app get OOM-killed while "free" shows plenty of memory? (free reads host /proc/meminfo; the runtime must be told the container limit, e.g. -XX:MaxRAMPercentage or --max-old-space-size.)

### Q: The image is distroless: no shell, no curl, no ip. How do you debug its networking?
**Mode:** no-ai

1. `PID=$(docker inspect -f '{{.State.Pid}}' app)`
2. `nsenter -t $PID -n ip addr`, `nsenter -t $PID -n ss -ltnp`,
   `nsenter -t $PID -n curl localhost:8080`: enter **only** the network
   namespace and use the host's tools.
3. Without host access to nsenter: run a debug container that shares the
   namespace: `docker run --rm -it --network container:app nicolaka/netshoot`
   (or `--pid container:app` to see its processes).

**Follow-ups:**
- What does `--network container:app` do? (The new container joins app's network namespace: same IP, same localhost.)
- How does Kubernetes do the same? (`kubectl debug` with an ephemeral container in the pod.)

### Q: Root inside a container: is it root on the host?
**Mode:** no-ai

By default, yes, it is the same UID 0, because Docker does not create a user
namespace (`/proc/<pid>/ns/user` matches the host). It is a restricted root:
capabilities are dropped and seccomp filters syscalls, and the mount namespace
hides the host's files. But if it escapes (kernel bug, `--privileged`, a
mounted docker socket, a host path mounted read-write) it acts as real root.
Mitigations: `USER` non-root in the Dockerfile, `--cap-drop ALL`, read-only
root filesystem, `userns-remap` or rootless Docker so container root maps to an
unprivileged host UID.

**Follow-ups:**
- What does --privileged turn off? (Capability dropping, the device cgroup filter, seccomp and AppArmor confinement: the container gets almost full host power.)

### Q: An AI assistant suggested this to "find out why the payments container keeps dying". Review it.
**Mode:** ai-pair

The AI wrote:
```bash
# check memory limit
cat /sys/fs/cgroup/memory/docker/$(docker ps -qf name=payments)/memory.limit_in_bytes
# it is fine, so raise CPU instead
docker update --cpus 4 payments
docker restart payments
```

Problems:
1. The cgroup path is v1-only and uses the short ID. On cgroup v2 hosts the file
   is `/sys/fs/cgroup/system.slice/docker-<full id>.scope/memory.max`, and
   `docker ps -q` prints a 12-char ID, so the path is wrong on v1 too. Use
   `docker inspect -f '{{.HostConfig.Memory}}' payments`.
2. `docker ps -q` only lists running containers; a dying container may not be
   running at that moment (`docker ps -aq`).
3. It never checks **why** it died. First: `docker inspect -f '{{.State.ExitCode}} {{.State.OOMKilled}}' payments`
   and `docker logs --tail 100 payments`. Exit 137 with OOMKilled true means
   memory, not CPU.
4. Raising CPU does not fix an OOM kill: CPU over the limit only throttles.
5. `docker update` already applies live; the restart is unneeded (and drops
   in-flight requests).

Better:
```bash
docker inspect -f '{{.State.ExitCode}} {{.State.OOMKilled}} {{.RestartCount}}' payments
docker logs --tail 100 payments
docker stats --no-stream payments
# if OOMKilled=true and usage sits near the limit:
docker update --memory 512m --memory-swap 512m payments
```

How I would verify: watch `docker stats payments` under load, confirm
`RestartCount` stops climbing, and check `docker events --filter container=payments --filter event=oom`
shows no new events.

**Follow-ups:**
- When is raising the limit the wrong fix? (When usage grows without bound: a memory leak. Then you fix the app, and the limit just protects the host.)
