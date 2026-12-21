---
id: docker-vms-vs-containers
title: Virtual machines vs containers
track: docker
level: 0
minutes: 30
prerequisites: [docker-why-containers]
skills: [vm-vs-container, hypervisor-concept, shared-kernel, container-isolation-basics]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"What is the difference between a VM and a container?" is the most asked Docker
interview question in India and abroad, from campus placements to SRE loops.
Most people answer "containers are lightweight VMs", and that answer is
**wrong** in a way interviewers love to dig into. A container does not have
its own kernel. It is an ordinary Linux process that the kernel has been told
to isolate. Once you really understand that, you can explain why containers
start in milliseconds, why they are smaller, why their isolation is weaker, and
why you cannot run a Windows container on a Linux host. In this lesson you
prove each of these facts with your own commands.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's company needs homes for three families (three
apps).

Option one is **three separate houses** on one big plot of land. Each house has
its own **foundation, its own water tank, its own electricity meter, its own
kitchen, everything**. A **plot manager** divides the land and makes sure no
house steps on another. Very private and very safe: if one house catches fire,
the others are far away. But each house takes months to build and uses a lot of
land and material, even if the family is just two people.

Option two is **three flats in one apartment building**. All flats stand on the
**same foundation** and use the **same water main and power line** from the
building. Each flat has its **own front door with a lock, its own walls, its
own nameplate, its own sub-meter** that limits how much power it can draw. A
new flat is ready in minutes because the building already exists. But if the
foundation cracks, every flat feels it.

- physical server = the land (real CPU, RAM, disk)
- hypervisor (KVM, VMware ESXi, Hyper-V) = the plot manager (splits hardware into virtual machines)
- virtual machine (VM) = a separate house (virtual hardware + its OWN kernel + OS + app)
- guest kernel = the house's own foundation (a full Linux or Windows kernel per VM)
- host kernel = the apartment building's one foundation (shared by every container)
- container = a flat (a normal process with its own view, no own kernel)
- namespaces = walls, door and nameplate (each container sees only its own processes, network, files, hostname)
- cgroups = the sub-meter (limits how much CPU and memory a container may use)
- image = the furniture pack for a flat (the app's files and libraries, no kernel inside)
- container runtime (Docker, containerd, runc) = the building's caretaker (makes and removes flats)

Ways to run Ravi's `shop` app, from most to least isolated:

```
way                     own kernel?  size on disk    start time       isolation   typical use
----------------------  -----------  --------------  ---------------  ----------  ---------------------------
bare metal server       yes (one)    whole disk      minutes (boot)   physical    databases, big hosts
VM (type 1, e.g. KVM)   yes, per VM  GBs per VM      10-60 s (boot)   strong      cloud instances (EC2), Proxmox
VM (type 2, VirtualBox) yes, per VM  GBs per VM      30-90 s (boot)   strong      a VM on your laptop
container (Docker)      no, shared   MBs per image   < 1 s            weaker      apps, microservices, CI jobs
containers inside a VM  VM has one,  GBs + MBs       VM boot once,    both        how most clouds run k8s
                        containers                   then < 1 s per
                        share it                     container
```

🎬 **What happens when Ravi starts his app in a VM vs in a container, step by step.**

```
event                                  state after it
-------------------------------------  ----------------------------------------------------------
VM path
 1. click "start VM"                   hypervisor gives the VM 2 virtual CPUs, 2 GB RAM, a virtual disk
 2. virtual BIOS/UEFI runs             VM checks virtual hardware, finds the boot disk
 3. bootloader loads the guest kernel  a SECOND Linux kernel now runs, inside the VM
 4. guest kernel starts init/systemd   20-40 system services start (logging, ssh, cron, network)
 5. Ravi's shop app starts             finally serving, often 20-60 seconds after step 1
                                       RAM used: kernel + services + app (hundreds of MB)

Container path
 1. docker run -d --name shop ...      daemon asks runc to create a container
 2. runc asks the HOST kernel for      new namespaces (own PID list, network, hostname, mounts)
    namespaces + cgroups               + a cgroup with limits; no new kernel, no boot
 3. image files mounted as its /       the process sees Alpine files, not the host's Ubuntu files
 4. Ravi's shop app starts as PID 1    serving; in our lab the whole docker run --rm alpine true
                                       took about 260-290 ms
                                       RAM used: only the app itself (a few MB)
 5. docker exec shop ps                inside: PID 1 = the app, nothing else
    ps -ef on the host                 outside: the same process, with a normal host PID like 4444
```

What if you believe "a container is a small VM with its own kernel"? You would
expect `uname -r` inside an Alpine container to show an Alpine kernel, but it
prints the host's `6.18.44-fc-v3140`, and you would wrongly think root inside a
container is as safely walled off as root inside a VM.

## Learn

### 1. What a virtual machine is

1. A **hypervisor** is software that splits one physical machine into several
   virtual machines. Type 1 hypervisors run directly on the hardware (KVM inside
   Linux, VMware ESXi, Hyper-V, the one behind AWS EC2). Type 2 hypervisors run
   as an app on your normal OS (VirtualBox, VMware Workstation).
2. Each **VM** gets **virtual hardware**: virtual CPUs, virtual RAM, a virtual
   disk, a virtual network card.
3. On that virtual hardware the VM **boots its own full operating system**,
   including its own kernel. A Windows VM and a Linux VM can sit side by side on
   the same host because each brings its own kernel.
4. Cost: every VM carries a whole OS (GBs on disk, hundreds of MB of RAM before
   your app even starts) and must boot (tens of seconds).
5. Benefit: strong isolation. To escape a VM, an attacker must break the
   hypervisor, a small and heavily hardened piece of code.

### 2. What a container is

1. A container is a **normal Linux process** (or a small group of processes).
2. When Docker starts it, the **host kernel** is asked to give that process:
   - **namespaces**: a private view. Its own process list (it thinks it is
     PID 1), its own network interfaces and IP, its own hostname, its own
     mount table (so it sees the image's files as `/`).
   - **cgroups**: limits and accounting. "This process may use at most 256 MB
     RAM and half a CPU."
3. There is **no second kernel and no boot**. Starting a container is about as
   fast as starting a process.
4. The image holds only the **userland**: files like `/bin/sh`, `/etc/os-release`,
   libraries and your app. That is why `alpine:3.20` is about 3.6 MB of content.
5. Lesson 04 opens the hood on namespaces and cgroups. Here you only need: a
   container is an isolated process on the shared host kernel.

### 3. Proof 1: same kernel, different userland

1. Ask the lab machine and a container for the kernel release:

   ```
   $ uname -r
   6.18.44-fc-v3140
   $ docker run --rm alpine:3.20 uname -r
   6.18.44-fc-v3140
   ```

   Identical. `uname` asks the running kernel, and there is only one.

2. Ask both which Linux distribution they are:

   ```
   $ grep PRETTY_NAME /etc/os-release
   PRETTY_NAME="Ubuntu 24.04.5 LTS"
   $ docker run --rm alpine:3.20 grep PRETTY_NAME /etc/os-release
   PRETTY_NAME="Alpine Linux v3.20"
   ```

   Different. `/etc/os-release` is a plain **file**, and the container reads the
   file from its image. So "an Alpine container on Ubuntu" means "Alpine's files,
   Ubuntu host's kernel".

3. Consequence: a container image built for Linux needs a Linux kernel. On a
   Mac or Windows laptop, Docker Desktop silently runs one Linux VM and puts all
   your containers inside it.

### 4. Proof 2: a container is a process the host can see

1. Start a long-running container in the background:

   ```
   $ docker run -d --name ravi-sleep alpine:3.20 sleep 3600
   28e6db19d45a63d07b8ca44613d74ca51cb9ff5cee5940671e4dd0a3912effad
   ```

2. Look inside it:

   ```
   $ docker exec ravi-sleep ps
   PID   USER     TIME  COMMAND
       1 root      0:00 sleep 3600
       7 root      0:00 ps
   ```

   The container sees two processes: its own `sleep` as **PID 1**, and the `ps`
   we just ran. It cannot see the host's dockerd, containerd or anything else.
   That is the **PID namespace** at work.

3. Look from the host:

   ```
   $ ps -ef | grep "sleep 3600" | grep -v grep
   root        4444    4419  6 14:43 ?        00:00:00 sleep 3600
   $ docker inspect -f '{{.State.Pid}}' ravi-sleep
   4444
   ```

   The same `sleep` process, now with host PID **4444**. Its parent (4419) is a
   `containerd-shim`, the small helper that babysits each container. A VM would
   show up on the host as one big hypervisor process; you could not see the
   programs inside it with `ps`.

### 5. Proof 3: start time

```
$ s=$(date +%s%N); docker run --rm alpine:3.20 true; e=$(date +%s%N); echo $(( (e - s) / 1000000 )) ms
291 ms
256 ms     (second run)
290 ms     (third run)
```

That is the **whole** cycle: create the container, set up namespaces, start
`true`, wait for it to exit, remove the container. Most of the 260-290 ms is
Docker's bookkeeping; the process itself starts in a few milliseconds. A VM
needs tens of seconds to boot a kernel and its services.

### 6. Proof 4: own hostname, shared hardware

```
$ docker run --rm --hostname anu-box alpine:3.20 hostname
anu-box
$ hostname
lab
$ docker run --rm alpine:3.20 nproc
4
$ nproc
4
$ docker run --rm alpine:3.20 grep MemTotal /proc/meminfo
MemTotal:       16473128 kB
$ grep MemTotal /proc/meminfo
MemTotal:       16473128 kB
```

1. The hostname is per container (the **UTS namespace**).
2. CPUs and memory are **not** virtual. The container sees the host's 4 CPUs and
   16 GB. A VM would see only the virtual CPUs and RAM you gave it.
3. Limits (lesson 04 and 17) restrict how much a container may **use**, but
   tools like `free` and `nproc` inside it often still show the host's totals.
   This is why old Java versions in containers grabbed too much memory: they read
   the host total, not the limit.

### 7. Side by side

| Question | VM | Container |
|---|---|---|
| Own kernel? | Yes | No, shares the host kernel |
| What is in the image? | Full OS: kernel, init, services, app | App + its userland files only |
| Size | GBs | MBs (alpine:3.20 = 3.6 MB content) |
| Start | Boot: 10-60 s | Process start: ms (whole `docker run` ~0.3 s here) |
| Seen from host | One hypervisor process | Each process, by `ps` |
| Run Windows on Linux host? | Yes | No (needs a matching kernel) |
| Isolation | Strong (hypervisor boundary) | Weaker (one shared kernel; a kernel bug affects all) |
| Density | Tens per host | Hundreds per host |

### 8. Not either-or

In real life you get **both**. An AWS EC2 instance is a VM; your Kubernetes
nodes are VMs; your containers run **inside** those VMs. The VM gives a strong
wall between customers, the containers give fast, dense packing of your own
apps inside it. A Proxmox homelab server mixes them the same way: VMs and LXC
containers side by side on one host. For untrusted code (other people's
programs), teams add sandboxes like gVisor or micro-VMs like Firecracker,
which give each container a small VM boundary.

## Do it
Open the lab: you will prove that a container shares the lab machine's kernel
but carries Alpine's files, start a container and find the same process inside
(PID 1) and outside (a big host PID), time a full container start in
milliseconds, and show that a container gets its own hostname but sees the
host's real CPUs.

## Check yourself
Take the quiz: own kernel or not, what a hypervisor does, which namespace gives
which private view, why start-up is fast, and where isolation is weaker.

## Interview angle
Answer in this shape: "A VM virtualizes **hardware** and boots its own kernel; a
container virtualizes the **OS view**: it is a process on the host kernel,
isolated with namespaces and limited with cgroups." Then give one proof
(`uname -r` is the same inside and out), the trade-offs (size, start time,
density vs isolation strength), and the real-world answer (containers usually
run inside VMs). Never say "lightweight VM" without correcting yourself.
