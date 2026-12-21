### Q: What is the difference between a virtual machine and a container?
**Mode:** no-ai

A **VM** virtualizes **hardware**. A hypervisor (KVM, ESXi, Hyper-V) gives each
VM virtual CPUs, RAM, disks and NICs, and the VM boots a full OS with **its own
kernel**. A **container** virtualizes the **operating system view**. It is a
normal process on the host kernel; the kernel isolates it with **namespaces**
(own PIDs, network, mounts, hostname) and limits it with **cgroups** (CPU,
memory, PIDs). No second kernel, no boot.

Consequences:
1. Size: VM images are GBs (whole OS); container images are MBs (app + userland).
2. Start: VMs boot in tens of seconds; a container starts like a process (a full
   `docker run --rm alpine true` takes about 0.3 s).
3. Density: hundreds of containers per host vs tens of VMs.
4. Isolation: VMs are stronger. Containers share one kernel, so a kernel exploit
   or a misconfiguration (privileged container, mounted docker socket) can reach
   the host.
5. Kernel type: a VM can run Windows on a Linux host; a container cannot.

Proof I can show: `uname -r` is identical inside a container and on the host,
while `/etc/os-release` differs.

**Follow-ups:**
- Then why do clouds run containers inside VMs? (The VM is the strong wall between customers; containers pack your own apps densely inside it.)
- What are gVisor and Firecracker? (Ways to give containers a stronger boundary: a user-space kernel, or a tiny micro-VM per container or function.)
- Does `free -m` in a container show its memory limit? (Usually not: it reads /proc/meminfo, which shows the host's total. Check the limit with docker inspect or docker stats.)

### Q: If a container is just a process, how can it think it is PID 1?
**Mode:** no-ai

The kernel puts it in a new **PID namespace**. Inside that namespace process
numbers start again at 1, so the container's first process is PID 1 and it can
only see processes in its own namespace. The host is in the parent namespace and
sees the same process with a normal number. Example: `docker exec ravi-sleep ps`
shows `1 sleep 3600`; on the host `docker inspect -f '{{.State.Pid}}' ravi-sleep`
gives 4444, and `ps -ef` lists PID 4444 with parent `containerd-shim-runc-v2`.

**Follow-ups:**
- Why does being PID 1 matter? (PID 1 gets special signal handling: default signal actions do not apply, so an app that does not handle SIGTERM may ignore `docker stop`. Lesson 08.)

### Q: When would you choose a VM over a container?
**Mode:** no-ai

1. You need a different kernel or OS (Windows, a different kernel version, a
   kernel module).
2. You run untrusted code from other tenants and need a strong boundary.
3. Legacy software that expects a full machine (its own init, many services).
4. Compliance rules that demand hardware-level isolation.

Otherwise, for packaging and running my own services, containers win on speed,
size and density, usually running inside VMs anyway.

**Follow-ups:**
- What is LXC/LXD and how is it different from Docker? (System containers: a full init and many services per container, like a light VM, still on the shared kernel. Docker focuses on one app per container.)

### Q: An AI assistant wrote this paragraph for your team wiki. Review it.
**Mode:** ai-pair

The AI wrote:
> "Containers are lightweight VMs. Each container boots a minimal Linux kernel
> from its image, which is why Alpine images are small. Because each container
> has its own kernel, containers are fully isolated from each other and from the
> host, so it is safe to run untrusted customer code in plain Docker containers.
> Use `free -m` inside a container to see its memory limit."

What is wrong:
1. "Lightweight VMs" and "boots a kernel": false. No kernel is in the image and
   nothing boots. Alpine is small because its userland (musl, busybox) is small.
2. "Fully isolated": no. They share the host kernel. Isolation comes from
   namespaces and cgroups, which is weaker than a hypervisor boundary.
3. "Safe for untrusted code in plain Docker": risky advice. Use a VM per tenant,
   gVisor, Kata Containers or Firecracker micro-VMs for untrusted code.
4. "`free -m` shows the limit": usually it shows the host's memory, because
   `/proc/meminfo` is not namespaced.

Fixed text: "A container is an isolated process on the host's kernel. Docker
uses namespaces to give it a private view and cgroups to limit its resources.
Containers start fast and are small because there is no guest OS to boot. They
are less isolated than VMs, so untrusted code needs an extra sandbox layer.
Check memory limits with `docker inspect` or `docker stats`."

How I would verify: `docker run --rm alpine:3.20 uname -r` vs `uname -r` (same);
`docker run --rm -m 64m alpine:3.20 free -m` still shows host memory, while
`docker stats` or `docker inspect -f '{{.HostConfig.Memory}}'` shows 64 MB.

**Follow-ups:**
- Name one real container escape cause. (A privileged container, a mounted /var/run/docker.sock, or a kernel vulnerability such as Dirty Pipe.)
