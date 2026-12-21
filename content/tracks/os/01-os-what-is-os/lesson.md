---
id: os-what-is-os
title: What an operating system is and does
track: os
level: 0
minutes: 35
prerequisites: [linux-terminal-basics]
skills: [os-definition, os-functions, kernel-vs-shell, os-types, multiprogramming-vs-multitasking, proc-fs]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every program you will ever write, deploy or debug runs on top of an operating
system. When a server is slow, out of memory or "stuck", the answer is almost
always in how the OS shares the CPU, the memory, the disk and the devices.
"What is an OS?" and "multiprogramming vs multitasking vs multiprocessing" are
among the first questions in campus placement interviews (TCS, Infosys, Wipro,
Zoho) and they open the OS round at product companies too. A clear, exact
answer here sets the tone for the whole interview.

## Picture
![diagram](diagram.d2)

How multiprogramming keeps the CPU busy (the worked example in the trace below):

![multiprogramming](diagram-multiprog.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A computer is a **college hostel**. The hostel has
one **ironing table** that everyone needs, a **reading room** with a few desks,
a big **luggage store room**, and a **gate** with a phone booth. Students do
not grab these things by themselves. The **warden** owns all of them: the
warden makes the ironing timetable (5 minutes each, then the next student),
gives each student a desk number, keeps the store room keys and checks every
visitor at the gate. Students ask the warden on a **request slip**. The
**office clerk** at the front window writes the slip for you when you say
what you want. Because the warden switches students so fast, every student
feels "I have my own desk and the table is always free for me". That feeling
is an illusion the warden creates.

- hardware = the hostel building and everything in it
- CPU = the ironing table (only one student irons at a time; a CPU **core** = one table)
- CPU cores = several ironing tables (4 cores = 4 students iron at the same moment)
- RAM (main memory) = the reading room desks (fast, close, few, cleared every night: data is lost at power off)
- disk (SSD or hard disk) = the luggage store room (big, slow, keeps things after power off)
- devices (keyboard, screen, network card) = the gate, the phone booth, the notice board
- operating system (OS) = the warden plus the office staff (manages and shares everything)
- kernel = the warden personally (the core of the OS, the only one allowed to touch the building)
- program = a task written in a student's notebook (a file on disk, does nothing alone)
- process = a student doing that task right now
- system call = a request slip to the warden ("give me a desk", "open my locker")
- shell (`bash`) = the office clerk at the front window (turns your words into requests)
- application (`nginx`, Chrome, `ls`) = the students' own work
- time slice = the 5 minutes each student gets at the table before the next one
- I/O wait = a student waiting for the dhobi to bring back clothes (not using the table)
- `/proc` = the warden's register book, written fresh each time you open it

The kinds of OS, like kinds of hostel rules:

```
type               plain meaning                                   consequence
-----------------  ----------------------------------------------  ---------------------------------------------
batch              jobs collected in a pile, run one after another  no talking to a job while it runs; CPU idles on I/O
multiprogramming   several jobs in memory; when one waits for I/O,  CPU stays busy; goal = CPU utilization
                   the CPU switches to another
time-sharing       switch every few milliseconds (time slice)       many users feel they own the machine;
(multitasking)     even if nobody waits                            goal = fast response time
real-time (RTOS)   every task has a deadline it must meet           hard RT: a late answer is a failure (airbag);
                                                                    soft RT: late is bad, not fatal (video call)
distributed        many machines work together, look like one      share load and data; a network fault is now an OS fault
mobile             phone OS: battery, touch, sandboxed apps        Android = Linux kernel underneath; iOS = XNU kernel
multiprocessing    more than one CPU core runs at the same moment  true parallel work, not just fast switching
```

🎬 **What the system does, step by step.** Two jobs, **Ravi** and **Anu**.
Each one needs: CPU 10 ms, then disk I/O 10 ms, then CPU 10 ms. One CPU, and the
disk works on its own while the CPU does something else.

```
BATCH (one job at a time)          CPU            disk           CPU busy so far
t=0   Ravi starts                  Ravi           idle           0 ms
t=10  Ravi waits for disk          IDLE (wasted)  Ravi           10 ms
t=20  Ravi disk done               Ravi           idle           10 ms
t=30  Ravi finished, Anu starts    Anu            idle           20 ms
t=40  Anu waits for disk           IDLE (wasted)  Anu            30 ms
t=50  Anu disk done                Anu            idle           30 ms
t=60  Anu finished                 -              -              40 ms
      total 60 ms, CPU busy 40 of 60 ms = 66.7 %

MULTIPROGRAMMING (both in memory)  CPU            disk           CPU busy so far
t=0   Ravi starts, Anu ready       Ravi           idle           0 ms
t=10  Ravi waits for disk          Anu            Ravi           10 ms
t=20  Ravi disk done, Anu to disk  Ravi           Anu            20 ms
t=30  Ravi finished                Anu            idle           30 ms
t=40  Anu finished                 -              -              40 ms
      total 40 ms, CPU busy 40 of 40 ms = 100 %
```

Same work, finished 20 ms sooner, and the CPU never sat idle. Time-sharing goes
one step further: it also switches every few milliseconds when nobody is
waiting, so a person typing gets a quick answer.

What if the OS had no I/O switching (pure batch)? Every time a job waited for
the disk, the most expensive part of the machine, the CPU, would sit idle, as
it did for 20 of the 60 ms above.

## Learn

### 1. What an operating system is

An **operating system (OS)** is the software that sits between programs and the
hardware. The textbook (Silberschatz/Galvin, "Operating System Concepts") gives
it two roles:

1. **Resource allocator.** It decides who gets the CPU, how much memory, which
   disk blocks and which device, and it settles fights between programs.
2. **Control program.** It watches programs so that a bug or a bad program
   cannot damage the hardware, other programs or other users.

A third way to say it: the OS is an **illusion maker**. It turns ugly hardware
into clean ideas. Your program sees "my own CPU" (really a shared one), "my own
memory starting near address 0" (really scattered pieces of RAM) and "a file
named `marks.txt`" (really numbered blocks on a disk).

### 2. The hardware it manages

| Part | What it is | Rough speed | Kept after power off? |
|---|---|---|---|
| CPU core | does arithmetic and runs instructions; has a few tiny, very fast **registers** | under 1 ns per step | no |
| RAM | main memory, holds running programs and their data | about 100 ns | no (volatile) |
| SSD / hard disk | storage for files | about 0.1 ms SSD, about 10 ms hard disk | yes |
| Devices | keyboard, screen, network card, USB; each has a small **controller** | varies | - |

The OS talks to each device through a **device driver**: a piece of kernel code
that knows that one device. Devices tell the CPU "I am done" with an
**interrupt** (a signal wire that makes the CPU pause and run a kernel handler;
see the interrupts lesson later). Note the speed gap: RAM is about 100,000 times
faster than a hard disk. That gap is why switching to another job during disk
I/O pays off so well.

### 3. The five jobs of an OS

1. **Process management (CPU).** Create and end processes, decide who runs next
   (scheduling), switch between them.
2. **Memory management.** Give each process memory, keep processes out of each
   other's memory, move data between RAM and disk when RAM is full.
3. **File management.** Turn disk blocks into files and folders with names,
   sizes, owners and permissions.
4. **Device (I/O) management.** Drivers, buffers, queues for each device.
5. **Protection and security.** User accounts, permissions, and the rule that
   only the kernel may touch hardware directly.

### 4. Kernel, OS, shell and applications are different things

| Word | What it is | Linux example |
|---|---|---|
| kernel | the core of the OS, always in memory, runs in the CPU's privileged mode | `vmlinuz`, version `6.8.0-51-generic` |
| operating system | kernel plus the basic programs and libraries around it | Ubuntu 24.04 = Linux kernel + glibc + systemd + coreutils + bash |
| shell | an ordinary program that reads your commands and starts other programs | `bash`, `zsh`, `sh` |
| application | any other user program | `nginx`, `python3`, Chrome |

Two exact points interviewers like:
- **Linux is a kernel**, not a full OS. Ubuntu, Debian and Red Hat are full
  operating systems (distributions) built around it.
- **The shell is not part of the kernel.** It is a normal program in user space.
  You can delete bash and the kernel keeps running.

### 5. Types of operating system

1. **Batch (1950s-60s).** Operators collected jobs on punched cards, grouped
   similar ones and ran them one by one. No interaction. CPU idle during I/O.
2. **Multiprogramming.** Keep several jobs in memory. When the running job waits
   for I/O, give the CPU to another job. Goal: keep the CPU busy (CPU
   utilization). The trace above shows 66.7 % becoming 100 %.
3. **Time-sharing (multitasking).** A multiprogramming system that also switches
   on a timer, every few milliseconds, so many users can interact at once. Goal:
   short **response time** (time from your key press to the first answer).
   Every desktop, phone and Linux server today is time-sharing.
4. **Real-time (RTOS).** Correct answer **and** on time. Hard real-time: missing
   a deadline is a failure (airbag, pacemaker, flight control; FreeRTOS,
   VxWorks). Soft real-time: a miss lowers quality (audio, video calls). Linux
   has real-time scheduling classes and, since kernel 6.12, the `PREEMPT_RT`
   option in mainline for lower worst-case delay.
5. **Distributed.** Several computers connected by a network share work and data
   and can look like one system to the user. Today you meet the idea in
   clusters, distributed file systems and Kubernetes.
6. **Mobile and embedded.** Phones, routers, TVs. Android runs the Linux kernel;
   iOS runs Apple's XNU kernel.

### 6. Multiprogramming vs multitasking vs multiprocessing (classic question)

| Term | How many CPUs | What it means | Goal |
|---|---|---|---|
| multiprogramming | 1 is enough | many programs in memory; switch when one waits for I/O | CPU utilization |
| multitasking (time-sharing) | 1 is enough | switch on a timer too, every few ms | response time, interactivity |
| multiprocessing | 2 or more | instructions really run at the same moment on different CPUs | throughput, true parallelism |
| multithreading | 1 or more | one process has several threads of execution | responsiveness, use of many cores |

Memory hook: multi**programming** = many programs loaded; multi**tasking** = many
tasks take turns by the clock; multi**processing** = many processors. With one
core, tasks only take turns very fast (concurrency). With many cores they
really run together (parallelism).

### 7. Look at a real machine

The kernel publishes live facts in `/proc`, a folder that exists only in
memory. Real output from the lab container:

```
$ uname -r
6.18.44-fc-v3140                    <- kernel release
$ nproc
4                                   <- CPU cores this process may use
$ grep -m1 'model name' /proc/cpuinfo
model name : Intel(R) Xeon(R) Processor @ 2.10GHz
$ grep MemTotal /proc/meminfo
MemTotal:       16473128 kB         <- about 15.7 GiB of RAM
$ cat /proc/uptime
408.73 1441.61                      <- seconds since boot, idle seconds summed over all cores
$ cat /proc/version
Linux version 6.18.44-fc-v3140 (builder@sandboxing) (gcc (GCC) 16.2.0 ...) #1 SMP PREEMPT_DYNAMIC
```

Every number in `/proc/<number>/` is one running process. `ls -d /proc/[0-9]* |
wc -l` counts them. Inside a container you see only the container's processes,
but `uname -r` shows the **host's** kernel: a container has no kernel of its own.

### Common mistakes
- Saying "Linux is an operating system like Windows". Precisely: Linux is a
  kernel; a distribution is the OS.
- Saying the shell is part of the kernel. It is a user program.
- Mixing up multiprogramming (switch on I/O wait) and multitasking (switch on a
  timer too). Both work on one CPU; only multiprocessing needs several.
- Thinking real-time means "fast". It means "predictable, meets deadlines".

### Cheat sheet
```
OS = resource allocator + control program (+ illusion maker)
5 jobs: process, memory, file, device (I/O), protection/security
kernel = core, privileged; OS = kernel + system programs; shell = user program
batch -> multiprogramming (CPU util) -> time-sharing (response time)
hard RT = deadline miss is failure; soft RT = quality drops
multiprocessing = 2+ CPUs at once; multitasking = turns on a timer
uname -r, nproc, /proc/cpuinfo, /proc/meminfo, /proc/uptime, /proc/version
```

## Do it
Open the lab. You explore the machine like an OS does: kernel release, CPU
cores and model, total RAM, uptime, and how many processes are running, then
write a one-line machine report.

## Check yourself
Take the quiz: the roles of an OS, kernel vs shell, types of OS, and the
multiprogramming vs multitasking vs multiprocessing table.

## Interview angle
Expect "What is an OS?", "kernel vs OS vs shell", and "multiprogramming vs
multitasking vs multiprocessing" in the first five minutes of a campus round.
Answer with the two roles (resource allocator, control program), name the five
jobs, and use one tiny example with numbers (two jobs, 66.7 % vs 100 % CPU
use). Then show you know real systems: Linux is a kernel, Ubuntu is an OS,
Android is Linux underneath, and a container shares the host kernel.
