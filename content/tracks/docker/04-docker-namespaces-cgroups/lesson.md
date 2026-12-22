---
id: docker-namespaces-cgroups
title: Under the hood - namespaces and cgroups
track: docker
level: 1
minutes: 45
prerequisites: [docker-first-container]
skills: [linux-namespaces, cgroups, nsenter, unshare, container-pid, oom-killer]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"There is no such thing as a container in the Linux kernel." That sentence
surprises people, and it is true. What Docker calls a container is a normal
process plus two kernel features: **namespaces** decide what the process can
**see**, and **cgroups** (control groups) decide how much it can **use**.
Interviewers for DevOps and SRE roles ask "how are containers implemented?",
"what is a namespace?", "what happens when a container hits its memory limit?",
and "how do you get a shell into a container that has no shell?". With this
lesson you can answer all four, because you will find a container's real PID on
the host, compare its namespace IDs, step into them with `nsenter`, build a
mini container with `unshare`, and watch the kernel kill a process that goes
over its memory limit.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **college hostel**. One building, one
warden, one water tank, one power line: that is the **Linux kernel**, and
there is only one. Each **room** is a container. The rooms are made private
in two different ways.

First, **curtains and nameplates** (namespaces). They change what you can
**see**: inside room 12 you see only your own roommates, your own room number
on the door, your own cupboard, your own intercom extension. You do not see
room 14's people, even though everyone eats from the same kitchen.

Second, **meters and fuses** (cgroups). They change how much you can **use**:
room 12 gets a power sub-meter with a 64-unit fuse, a water quota, and a limit
of 50 people. If room 12 plugs in a heater that pulls 100 units, the fuse
trips and only room 12 goes dark (the out-of-memory kill), not the whole hostel.

- kernel = the hostel building + warden (one, shared by all rooms)
- container = one room (a normal process with curtains and meters around it)
- namespace = a curtain that gives the room a private view of one thing
- PID namespace = your own roommate list (you are "person number 1" in your room)
- NET namespace = your own intercom line and number (own eth0, own IP 172.18.0.2)
- MNT namespace = your own cupboard (the image's files seen as /)
- UTS namespace = your own nameplate on the door (hostname shop-box)
- IPC namespace = your own notice board (shared memory and message queues)
- USER namespace = a private list of who counts as "warden" in the room (root inside != root outside). Docker does NOT use it by default
- cgroup = the meter and fuse box of the room (memory, CPU, number of processes)
- OOM killer = the fuse tripping (the kernel kills the process that went over its memory limit)
- `/proc/<pid>/ns/*` = the room's ID cards, one per curtain (same number = same room)
- nsenter = walking into an existing room through its curtains
- unshare = putting up new curtains around yourself (making a room by hand)

The six namespaces (Docker makes the first five; `user` is off by default), and the main cgroup limits:

```
namespace  what the container sees privately            proof command
---------  -------------------------------------------  ----------------------------------
pid        its own process list, starting at PID 1      docker exec shop ps
net        own interfaces, IP, routes, ports            nsenter -t PID -n ip addr
mnt        own mount table; the image is its /          nsenter -t PID -m ls /
uts        own hostname                                 nsenter -t PID -u hostname
ipc        own shared memory / message queues           (rarely seen)
user       own user IDs (root inside -> nobody outside) OFF by default in Docker: "same"

cgroup limit (docker run flag)   effect when reached
-------------------------------  --------------------------------------------------
-m 64m      memory               kernel OOM-kills a process: exit 137, OOMKilled=true
--cpus 0.5  CPU time             process is slowed down (throttled), never killed
--pids-limit 50  process count   fork() fails: "can't fork: Resource temporarily unavailable"
```

🎬 **What the kernel does for `docker run -d --name shop --hostname shop-box -m 64m --cpus 0.5 --pids-limit 50 nginx:1.27-alpine`, step by step.**

```
event                                         state after it
--------------------------------------------  -------------------------------------------------------
dockerd -> containerd -> shim -> runc         runc gets a spec: namespaces, limits, image rootfs
runc: clone() with new pid,net,mnt,uts,ipc    a new process exists; host PID 6606; in its new PID
                                              namespace it is PID 1 (NSpid: 6606 1)
runc: new mnt ns, mount image as /            /proc/6606/ns/mnt -> mnt:[4026532627] (host: ...463)
                                              the process sees bin, etc, docker-entrypoint.sh ...
runc: new uts ns, set hostname                hostname = shop-box (host stays "lab")
runc: new net ns + veth pair from Docker      inside: eth0 172.18.0.2; host side: docker0 172.18.0.1
runc: create cgroup, write limits             memory 67108864 B, cpu 0.5 (500000000 nano), pids 50
runc: exec nginx in that process              nginx master (6606) forks 4 workers (6643-6646),
                                              all inside the same namespaces and cgroup
docker stats shop                             MEM USAGE / LIMIT 5.121MiB / 64MiB, PIDS 5
user namespace                                NOT created: user:[4026531837] same as host
                                              -> root in shop is the same UID 0 as root on the host

later: hog asks for 100 MB under -m 32m       memory cgroup full -> kernel OOM killer sends SIGKILL
                                              hog: exited 137, OOMKilled true; other containers fine
later: 20 forks under --pids-limit 10         fork #10 fails "can't fork"; nothing is killed
```

What if you think a container is a "small VM" and run it as root with no
user namespace? Then a process that escapes its namespaces is plain **root on
the host** (UID 0 is the same number inside and outside), which is why
`--privileged`, a mounted docker socket or a kernel bug are so dangerous.

## Learn

### 1. A container is a process: find it

1. Start a container and ask Docker for its host PID:

   ```
   $ docker run -d --name shop --hostname shop-box -m 64m --cpus 0.5 --pids-limit 50 nginx:1.27-alpine
   $ docker inspect -f '{{.State.Pid}}' shop
   6606
   ```

2. Look at it with ordinary Linux tools on the host:

   ```
   $ ps -o pid,ppid,user,cmd -p 6606
       PID    PPID USER     CMD
      6606    6581 root     nginx: master process nginx -g daemon off;
   $ ps -o pid,cmd -p 6581
       PID CMD
      6581 /usr/bin/containerd-shim-runc-v2 -namespace moby -id 2c5823a4f8bd...
   $ ps --ppid 6606 -o pid,user,cmd
       PID USER     CMD
      6643 101      nginx: worker process
      ...
   ```

   The chain is `dockerd -> containerd -> containerd-shim-runc-v2 -> nginx`. The
   shim is a small parent that keeps each container alive even if dockerd
   restarts. The workers run as UID **101** (nginx's user in the image); the host
   has no name for 101, so `ps` prints the number.

3. The kernel keeps both numbers for the process:

   ```
   $ grep -E '^(Name|NSpid)' /proc/6606/status
   Name:   nginx
   NSpid:  6606    1
   ```

   `NSpid` = "6606 in the host's PID namespace, 1 in its own". Same process.

### 2. Namespaces: what a process can see

1. Every process has one link per namespace in `/proc/<pid>/ns/`. The number in
   brackets is the namespace's ID. Two processes with the same number share
   that namespace.

   ```
   $ for ns in pid net mnt uts ipc user cgroup; do
       printf "%-7s shop=%-22s host=%s\n" $ns $(readlink /proc/6606/ns/$ns) $(readlink /proc/self/ns/$ns)
     done
   pid     shop=pid:[4026532630]       host=pid:[4026532466]
   net     shop=net:[4026532631]       host=net:[4026532467]
   mnt     shop=mnt:[4026532627]       host=mnt:[4026532463]
   uts     shop=uts:[4026532628]       host=uts:[4026532464]
   ipc     shop=ipc:[4026532629]       host=ipc:[4026532465]
   user    shop=user:[4026531837]      host=user:[4026531837]
   cgroup  shop=cgroup:[4026531835]    host=cgroup:[4026531835]
   ```

2. Read it line by line:
   1. **pid, net, mnt, uts, ipc: different.** Docker made five new namespaces.
   2. **user: same.** Docker does not use user namespaces unless the daemon is
      configured with `userns-remap` (or you run rootless Docker). So UID 0 in
      the container is UID 0 on the host.
   3. **cgroup: same here.** On a cgroup v1 host (like this lab) Docker shares
      the cgroup namespace; on cgroup v2 hosts it creates a private one by
      default. That is why lab checks never read `/sys/fs/cgroup` directly.
3. There is also a **time** namespace in new kernels; Docker does not use it.

### 3. nsenter: step into a container's namespaces

`nsenter -t <PID>` runs a program inside the namespaces of process PID. Flags
pick which ones: `-u` uts, `-n` net, `-m` mnt, `-p` pid, `-i` ipc.

```
$ nsenter -t 6606 -u hostname
shop-box
$ nsenter -t 6606 -n ip -4 addr show eth0
2: eth0@if112: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc noqueue state UP ...
    inet 172.18.0.2/16 brd 172.18.255.255 scope global eth0
$ docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' shop
172.18.0.2
$ nsenter -t 6606 -m -p ls /
bin  dev  docker-entrypoint.d  docker-entrypoint.sh  etc  home  lib ...
```

The second command is the key trick: `-n` enters **only** the network
namespace, so `ip` comes from the **host's** disk but sees the **container's**
network. That is how you debug a container whose image has no `ip`, `ss`,
`tcpdump` or even a shell (distroless images). `docker exec` does the same thing
for you, but only with programs that exist inside the image.

### 4. unshare: make namespaces by hand

`unshare` starts a program in **new** namespaces. It is Docker's core idea in
one command:

```
$ hostname
lab
$ unshare --uts sh -c 'hostname ravi-box; hostname'
ravi-box
$ hostname
lab
$ unshare --pid --fork --mount-proc ps -e
    PID TTY          TIME CMD
      1 ?        00:00:00 ps
$ unshare --net ip link
1: lo: <LOOPBACK> mtu 65536 qdisc noop state DOWN mode DEFAULT group default qlen 1000
```

1. New UTS namespace: changing the hostname inside did not touch the host.
2. New PID namespace (`--fork` so the child is PID 1, `--mount-proc` so `ps`
   reads a fresh `/proc`): `ps` sees only itself, as PID 1.
3. New NET namespace: only a loopback, and it is DOWN. Docker's extra work is
   to add a virtual cable (veth) to a bridge and give it an IP.

Add a new mount namespace with an image's files as `/` (pivot_root), cgroup
limits and a few security filters, and you have built what runc does.

### 5. cgroups: what a process can use

cgroups group processes and put **limits and accounting** on the group. Docker
creates one cgroup per container and writes your flags into it. Read them back
with `docker inspect`, which works on cgroup v1 and v2 alike:

```
$ docker inspect -f '{{.HostConfig.Memory}} {{.HostConfig.MemorySwap}} {{.HostConfig.NanoCpus}} {{.HostConfig.PidsLimit}}' shop
67108864 134217728 500000000 50
$ docker stats --no-stream shop
CONTAINER ID   NAME   CPU %   MEM USAGE / LIMIT   MEM %   NET I/O    BLOCK I/O   PIDS
2c5823a4f8bd   shop   0.00%   5.121MiB / 64MiB    8.00%   0B / 84B   0B / 0B     5
```

1. `-m 64m` = 67108864 bytes. `MemorySwap` defaults to twice the memory
   (memory + an equal amount of swap); `--memory-swap 64m` means no swap.
2. `--cpus 0.5` = 500000000 nano-CPUs: at most half of one CPU's time. Over
   the limit, the process is **throttled** (slowed), never killed.
3. `--pids-limit 50`: at most 50 processes and threads. It stops fork bombs:

   ```
   $ docker run --rm --pids-limit 10 alpine:3.20 sh -c 'for i in $(seq 1 20); do sleep 5 & done; wait'
   sh: can't fork: Resource temporarily unavailable
   ```

4. Memory over the limit: the kernel's **OOM killer** sends SIGKILL:

   ```
   $ docker run --name hog -m 32m --memory-swap 32m python:3.12-alpine python -c "x = bytearray(100*1024*1024)"
   $ echo $?
   137
   $ docker inspect -f '{{.State.Status}} {{.State.ExitCode}} {{.State.OOMKilled}}' hog
   exited 137 true
   ```

   Only `hog` died. Without a limit, a leaking container eats the whole host's
   memory and the kernel picks victims from **everything** on the machine.

5. Change limits on a running container without recreating it:

   ```
   $ docker update --memory 128m --memory-swap 128m shop
   shop
   $ docker inspect -f '{{.HostConfig.Memory}}' shop
   134217728
   ```

   Same PID, new fuse. If you raise only `--memory` past the current
   `--memory-swap` (128 MB here), Docker refuses:

   ```
   $ docker update --memory 256m shop
   Error response from daemon: Cannot update container 2c5823a4f8bd...: Memory limit
   should be smaller than already set memoryswap limit, update the memoryswap at the same time
   ```

### 6. Where the cgroup lives (for the curious)

```
$ cat /proc/6606/cgroup | head -2
9:name=systemd:/docker/9b10cfddf242.../docker/2c5823a4f8bd...
8:pids:/docker/9b10cfddf242.../docker/2c5823a4f8bd...
```

The first `/docker/9b10cfddf242...` is the lab environment itself (it is a
container too); the second is `shop` (ID 2c5823a4f8bd). On this cgroup v1 lab
each controller (memory, pids, cpu...) has its own tree.
On cgroup v2 (most new distros) there is a single tree under
`/sys/fs/cgroup/system.slice/docker-<id>.scope/` with files like `memory.max`.
Because the layout differs, scripts and checks should read limits through
`docker inspect` or `docker stats`, not from those files.

### 7. Why this matters for security

1. Namespaces hide things; they are not a hard wall. All containers share one
   kernel, so a kernel bug can break out.
2. Without user namespaces, root in the container is UID 0 on the host. Run
   apps as a non-root `USER` (lesson 15), and consider rootless Docker.
3. `--privileged` gives the container nearly all host powers (all devices, no
   seccomp filter). Our lab env runs privileged only because it runs its own
   Docker daemon inside.

## Do it
Open the lab: you will start `shop` with memory, CPU and process limits, find
its host PID, compare its six namespace links with your own shell's, enter its
UTS and NET namespaces with `nsenter`, build mini namespaces with `unshare`,
watch the OOM killer end a container that grabs 100 MB under a 32 MB limit, and
raise `shop`'s memory limit live with `docker update`.

## Check yourself
Take the quiz: which namespace gives which private view, namespaces vs cgroups,
what each limit does when it is reached, why the user namespace is "same" by
default, and what `nsenter` is good for.

## Interview angle
Say it in one breath: "A container is a process the kernel isolates with
namespaces (pid, net, mnt, uts, ipc, optionally user) and limits with cgroups
(memory, CPU, pids). runc sets these up; Docker and containerd manage it."
Then prove it: host PID via `docker inspect`, `/proc/<pid>/ns` links,
`nsenter -t PID -n` for debugging images with no tools, and OOM kills showing
as exit 137 with `OOMKilled: true`. Mention that user namespaces are off by
default and what that means for root.
