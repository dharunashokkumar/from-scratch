### Q: What is an operating system? What does it do?
**Mode:** no-ai

An operating system is the software layer between programs and the hardware.
It has two roles:
1. **Resource allocator**: it shares the CPU, memory, disk and devices between
   programs and users, and decides who gets what when they compete.
2. **Control program**: it stops a buggy or hostile program from damaging the
   hardware, other programs or other users.

Its five jobs: process management (create, schedule, switch), memory management
(give and protect memory), file management (names and folders over disk
blocks), device management (drivers, queues) and protection/security (users,
permissions, privileged mode). It also creates clean illusions: each process
seems to have its own CPU and its own memory, and the disk looks like named
files.

**Follow-ups:**
- What is the kernel? (The core part of the OS that stays in memory and runs in the CPU's privileged mode; it handles scheduling, memory, drivers and system calls.)
- Can a computer run without an OS? (Yes: firmware or bare-metal embedded code runs directly on hardware, but then each program must drive the hardware itself and nothing protects programs from each other.)

### Q: Explain multiprogramming, multitasking and multiprocessing. How do they differ?
**Mode:** no-ai

- **Multiprogramming**: several programs are in memory; when the running one
  waits for I/O, the CPU switches to another. Works on one CPU. Goal: CPU
  utilization. Example: two jobs (CPU 10, I/O 10, CPU 10 ms) take 60 ms with
  66.7 % CPU use one by one, and 40 ms with 100 % use when overlapped.
- **Multitasking (time-sharing)**: multiprogramming plus switching on a timer
  every few milliseconds even when nobody waits. Works on one CPU. Goal: short
  response time for interactive users.
- **Multiprocessing**: two or more CPUs (cores) run instructions at the same
  moment. Goal: throughput and real parallelism.

On one core you get concurrency (turns, very fast); on many cores you get
parallelism (truly at the same time). A modern Linux server does all three.

**Follow-ups:**
- What is multithreading? (One process with several threads that share its memory and files; threads can run on different cores.)
- Concurrency vs parallelism? (Concurrency = several tasks in progress, taking turns; parallelism = several tasks executing at the same instant on different cores.)

### Q: What is the difference between the kernel, the operating system and the shell?
**Mode:** no-ai

- **Kernel**: the privileged core. Always in memory. Schedules processes,
  manages memory, runs drivers, handles system calls. Linux is a kernel.
- **Operating system**: the kernel plus the system programs and libraries that
  make it usable: C library (glibc), init (systemd), shell, core tools,
  package manager. Ubuntu 24.04 is an OS.
- **Shell**: one of those user programs. It reads commands and starts other
  programs using system calls (fork, execve, wait). It has no special power:
  run `bash` or `zsh`, the kernel does not care.

**Follow-ups:**
- Is Android a Linux? (Android uses the Linux kernel, but its user space (libc Bionic, ART runtime, app framework) is different from a GNU/Linux distribution.)
- Why does `uname -r` inside a Docker container show the host's kernel? (Containers are just isolated processes on the host kernel; they have no kernel of their own.)

### Q: What types of operating systems are there? Give an example of each.
**Mode:** no-ai

1. Batch: jobs grouped and run one by one, no interaction (old IBM mainframe
   batch; today's nightly batch jobs keep the idea).
2. Multiprogramming: several jobs in memory, switch on I/O wait.
3. Time-sharing / multitasking: switch on a timer for interactive users (Unix,
   Linux, Windows, macOS).
4. Real-time: deadlines. Hard (airbag, pacemaker; FreeRTOS, VxWorks) or soft
   (video streaming). Linux has real-time scheduling classes and PREEMPT_RT.
5. Distributed: many machines cooperate and can look like one (cluster systems;
   the idea lives on in Kubernetes and distributed file systems).
6. Mobile / embedded: Android (Linux kernel), iOS (XNU), router firmware.

**Follow-ups:**
- Hard vs soft real-time? (Hard: a missed deadline is a system failure. Soft: a missed deadline lowers quality but is tolerated.)
- Is Linux a real-time OS? (Not by default; it is a general-purpose time-sharing kernel. With PREEMPT_RT, now in mainline, and SCHED_FIFO tasks, it serves many soft and some firm real-time needs.)

### Q: A teammate asked an AI to explain "multiprogramming vs multitasking" for the team wiki. Review its answer.
**Mode:** ai-pair

The AI wrote:

> Multiprogramming means running many programs at the same time on many CPUs.
> Multitasking is the same as multiprocessing. Both need multiple cores.

What is wrong:
1. Multiprogramming does **not** need many CPUs and does not run programs at
   the same instant. It keeps several programs in memory and switches when the
   running one waits for I/O.
2. Multitasking is **not** multiprocessing. Multitasking (time-sharing) switches
   on a timer and works on one core; multiprocessing means two or more CPUs.
3. "Both need multiple cores" is false for both.

How to verify instead of trusting it: check the textbook definitions (Galvin,
chapter 1), and test the claim with a counter-example: a single-core 1990s
Linux PC ran many programs interactively, so multitasking cannot require
several cores. Then rewrite with the table: name, CPUs needed, trigger for
switching, goal.

**Follow-ups:**
- What would you ask the AI to make the output safer? (Ask for definitions with the number of CPUs needed and the switching trigger for each, plus a source; then check each line against the source.)
- Give a one-line correct version. (Multiprogramming: switch on I/O wait; multitasking: also switch on a timer; multiprocessing: several CPUs truly in parallel.)

### Q: Using only the shell on an unknown Linux server, how do you find the kernel version, CPU count, RAM and uptime?
**Mode:** no-ai

```
uname -r                                  # kernel release
nproc                                     # usable cores (grep -c ^processor /proc/cpuinfo for all)
grep -m1 'model name' /proc/cpuinfo       # CPU model
grep MemTotal /proc/meminfo               # RAM in kB (free -h for a friendly view)
cat /proc/uptime                          # seconds since boot (uptime for a friendly view)
cat /etc/os-release                       # which distribution
```

`/proc` is not on disk: the kernel generates each file when you read it, so the
values are always current. Inside a container, `nproc` can be lower than the
number of cores in `/proc/cpuinfo` when the container is pinned to some cores
(for example `docker run --cpuset-cpus=0,1`), and `uname -r` shows
the host kernel.

**Follow-ups:**
- Why might `free` inside a container show the host's RAM, not the container's limit? (/proc/meminfo is not namespaced; the limit lives in the cgroup, for example /sys/fs/cgroup/memory.max.)
- What is the second number in /proc/uptime? (Total idle time, summed over all cores, so it can be larger than the first number.)
