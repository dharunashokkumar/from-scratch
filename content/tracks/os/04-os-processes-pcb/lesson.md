---
id: os-processes-pcb
title: Processes and the Process Control Block
track: os
level: 0
minutes: 40
prerequisites: [os-boot]
skills: [program-vs-process, process-memory-layout, pcb, task-struct, proc-pid, proc-maps, file-descriptors]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
The process is the unit the OS schedules, protects and accounts for. Every
later topic (states, fork, threads, scheduling, context switches, memory) is
about processes. "What is a process?", "process vs program" and "what is in the
PCB?" are asked in nearly every campus OS round. On the job, reading
`/proc/<pid>/` is how you answer "how much memory does this really use?",
"which files does it have open?" and "is it stuck in a system call?" without
restarting anything.

## Picture
![diagram](diagram.d2)

The PCB, and where Linux keeps each part:

![pcb](diagram-pcb.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A **hospital**. The **treatment protocol** printed in
the medical book is just text; it treats nobody. A **patient** being treated
right now is the real thing. At the nurses' station every patient has a **case
sheet**: token number, who referred them, status (being treated / waiting for
a scan report / discharged), which **step** of the protocol is next, the last
**vitals** taken, priority, the **bed and ward**, the **reports checked out**
to them, and the **bill** so far. One nurse looks after many patients. Before
moving from patient Ravi to patient Anu, the nurse first writes Ravi's current
step and vitals on Ravi's case sheet, so the nurse (or anyone) can continue
later exactly where Ravi left off. Each patient's **room** is laid out the same way: the
protocol chart fixed on the wall, a drawer of filled-in forms, a drawer of
blank forms, a pile of supplies that grows from the door, and a tray stack on
the table that grows from the top.

- program = the protocol in the book (an executable file on disk, like `/usr/bin/bash`)
- process = a patient being treated now (a program in execution, with its own state)
- PID = the token number (unique while the process lives)
- PPID = who referred the patient (the parent process)
- PCB (Process Control Block) = the case sheet (everything the OS must know to manage and resume the process)
- process state = status on the case sheet (new, ready, running, waiting, terminated)
- program counter (PC, `rip` on x86-64) = the next step of the protocol to perform
- CPU registers = the vitals noted at that moment (values the CPU was working with)
- scheduling info (priority, nice, queue) = how urgent the patient is
- memory-management info (page tables, `mm_struct`) = bed and ward numbers (which RAM the process owns)
- open files list (file descriptors 0, 1, 2, 3 ...) = reports checked out to the patient
- accounting info (CPU time used, start time) = the bill
- context switch = the nurse writing Ravi's step and vitals down before going to Anu
- text segment = the protocol chart on the wall (program code, read-only)
- data segment = drawer of filled-in forms (global variables with a starting value)
- bss segment = drawer of blank forms (global variables without a value, all zero)
- heap = supplies piled from the door inward (memory from `malloc`/`new`, grows up)
- stack = the tray stack on the table (function calls and local variables, grows down)
- `task_struct` = Linux's actual case sheet format (one per process or thread)
- `/proc/<pid>/` = a window into the case sheet you can read at any time

The parts of a process's memory:

```
segment  holds                                       example in C              grows?          permissions
-------  ------------------------------------------  ------------------------  --------------  -----------
text     machine code of the program                 main(), printf code       no (fixed)      r-x
data     globals/statics WITH a starting value       int count = 5;            no              rw-
bss      globals/statics WITHOUT a value (zeroed)    int total;                no              rw-
heap     memory you ask for while running            malloc(4000), new int[10] up (brk/mmap)   rw-
mmap     shared libraries, mapped files, big mallocs libc.so.6                 as needed       varies
stack    one frame per call: locals, return address  int x = 10; in main()    down            rw-
```

🎬 **What the system does, step by step.** Ravi runs `./marks` (program file
`/home/ravi/marks`) from bash (PID 1500). The code:

```
int count = 5;              // data
int total;                  // bss
int main() {
    int x = 10;             // stack
    int *p = malloc(4000);  // heap
    FILE *f = fopen("marks.txt", "r");
    fgets(buf, 100, f);     // reads the disk
    ...
    return 0;
}
```

```
event                                  PCB and memory after it (PID 4021)
-------------------------------------  ---------------------------------------------------------------
bash forks                             new PCB: PID 4021, PPID 1500, state NEW -> READY,
                                       copy of bash's memory, fds 0 1 2 = terminal
child calls execve("./marks")          memory replaced: text (code), data count=5, bss total=0,
                                       empty heap, fresh stack; PC = program entry point
scheduler picks 4021                   state RUNNING on CPU 0; CPU registers loaded from the PCB
main() starts: int x = 10              stack: frame for main, x = 10, return address
malloc(4000)                           heap grows (glibc calls brk, about 132 KiB at once);
                                       p = start of 4000 bytes in it
fopen("marks.txt")                     openat syscall -> fd 3 added to the open files list
fgets -> read(3, ...)                  data not in memory yet: state WAITING (blocked on disk);
                                       PC and registers saved in the PCB; CPU goes to another process
disk interrupt: data arrived           state READY (back in the ready queue, not running yet)
scheduler picks 4021 again             state RUNNING; registers and PC restored from the PCB;
                                       continues right after the read
time slice ends (timer interrupt)      PC + registers saved again, state READY; accounting:
                                       CPU time used so far added (utime)
picked again, return 0 from main       exit(0): memory, fds 0-3 released; state TERMINATED (zombie):
                                       only the PCB with exit code 0 is left
bash calls wait()                      bash reads exit code 0; PCB freed; PID 4021 can be reused
```

What if the OS did not save the PC and registers into the PCB at the switch?
When 4021 runs again it would start with another process's values, continue
from the wrong instruction and crash, or worse, silently compute wrong marks.

## Learn

### 1. Program vs process

A **program** is a passive file on disk: code plus some fixed data
(`/usr/bin/bash`, 1.4 MB). A **process** is a program **in execution**: the
code plus everything that changes while it runs: the program counter, register
values, its stack, heap and data, its open files and its state. The textbook
says: a program is a **passive** entity, a process is an **active** entity.

One program can be many processes at once. Open three terminals and you have
three `bash` processes from one file, each with its own PID, own variables and
own current folder.

### 2. The memory layout of a process

Every process sees its own **virtual address space**: addresses from near 0 up
to about 128 TiB on x86-64 Linux, as if it owned the machine (the OS maps them
to real RAM; see the memory lessons). From low to high addresses:

1. **Text**: the machine code. Read and execute only (`r-x`), so a bug cannot
   overwrite the code. Shared between all processes running the same program.
2. **Data**: global and static variables with an initial value (`int count = 5;`).
3. **BSS**: global and static variables without one (`int total;`). The file
   does not store them; the OS gives zero-filled memory. BSS stands for "block
   started by symbol", an old assembler term.
4. **Heap**: memory requested at run time with `malloc`/`new`. Grows **up**
   with the `brk` syscall; glibc uses `mmap` instead for big requests (128 KiB
   and more by default).
5. **Memory-mapped area**: shared libraries (`libc.so.6`), files mapped with
   `mmap`, big allocations, thread stacks.
6. **Stack**: one **frame** per function call (local variables, arguments,
   return address). Grows **down** toward the heap. Default limit 8 MiB
   (`ulimit -s` prints 8192, in KiB). Too deep a recursion gives a **stack
   overflow** and the process dies with SIGSEGV.

Real `/proc/<pid>/maps` lines from the lab's bash process `ravi-worker`:

```
55ad6bca5000-55ad6bd94000 r-xp 00030000 00:2b 558057   /usr/bin/bash   <- text
55ad6bdcd000-55ad6bdd6000 rw-p 00158000 00:2b 558057   /usr/bin/bash   <- data
55ad6bdd6000-55ad6bde1000 rw-p 00000000 00:00 0                        <- bss (anonymous, zeroed)
55ad95fc1000-55ad965aa000 rw-p 00000000 00:00 0        [heap]
7f5627953000-7f5627adb000 r-xp 00028000 00:2b 558713   /usr/lib/x86_64-linux-gnu/libc.so.6
7fffd3425000-7fffd3446000 rw-p 00000000 00:00 0        [stack]
```

Columns: address range, permissions (`p` = private copy), offset in the file,
device, inode, file name. The heap above is 0x55ad965aa000 - 0x55ad95fc1000 =
0x5e9000 bytes = 6,197,248 bytes, about 5.9 MiB (the script holds a 3 MB
string). Addresses change on every run because of **ASLR** (address space
layout randomization, a security feature).

### 3. The Process Control Block (PCB)

The **PCB** (also called task control block) is the kernel's record of one
process. It is kept in kernel memory, where the process cannot touch it. The
textbook fields, with an example:

| PCB field | Meaning | Example for PID 4021 |
|---|---|---|
| Process ID, parent ID | identity and family | PID 4021, PPID 1500 |
| Process state | new, ready, running, waiting, terminated | waiting (on disk) |
| Program counter | address of the next instruction | 0x401a3c |
| CPU registers | all register values when it last stopped | rax, rbx, rsp, flags ... |
| CPU-scheduling info | priority, nice, pointers into scheduling queues | nice 0, in the disk wait queue |
| Memory-management info | page tables, segment sizes, limits | page table at some physical address |
| Accounting info | CPU time used, start time, limits | 0.02 s user, 0.01 s system |
| I/O status info | open files, devices in use | fds 0, 1, 2 (terminal), 3 (marks.txt) |

Why it exists: the CPU is shared. Each time the OS takes the CPU away (I/O
wait, timer, a higher-priority task), it must save exactly where the process
was so it can resume later as if nothing happened. That save and restore is
the **context switch** (its own lesson later), and the PCB is where the context
is stored.

### 4. The PCB in real Linux: `task_struct`

Linux's PCB is `struct task_struct` (in `include/linux/sched.h`), several
kilobytes each. Important members:

| PCB idea | task_struct member |
|---|---|
| state | `__state` |
| PID / process ID | `pid` (per thread), `tgid` (thread group = the PID users see) |
| parent, children | `real_parent`, `parent`, `children`, `sibling` |
| scheduling info | `prio`, `static_prio`, `policy`, `se` (the CFS/EEVDF entity) |
| memory info | `mm` (points to `mm_struct`: page tables, list of memory areas) |
| open files | `files` (points to `files_struct`: the fd table) |
| current folder, root | `fs` |
| saved registers | user registers saved on the kernel stack (`pt_regs`) on entry; kernel-side registers in `thread` at a switch |
| accounting | `utime`, `stime`, `start_time` |
| name | `comm` (15 characters, what `ps` shows) |
| credentials | `cred` (UIDs, GIDs, capabilities) |

Linux difference: **every thread is a task** with its own `task_struct`. Threads
of one process share the same `mm` and `files`. The "PID" you see in `ps` is the
`tgid`; each thread's own `pid` is its thread ID (TID).

### 5. `/proc/<pid>/`: a window into the PCB

| Path | What it shows |
|---|---|
| `status` | readable summary: Name, State, Pid, PPid, Uid, VmRSS, Threads, context switch counts |
| `stat` | the same data as one line of numbers (what `ps` and `top` parse) |
| `maps` | memory layout, one line per area |
| `fd/` | one link per open file descriptor |
| `limits` | resource limits (max open files, stack size ...) |
| `cmdline`, `environ` | command line and environment (NUL-separated) |
| `syscall` | the system call it is blocked in, plus its stack pointer and PC |

Real output for the lab process:

```
$ grep -E '^(Name|State|Pid|PPid|VmRSS|Threads)' /proc/11/status
Name:   ravi-worker
State:  S (sleeping)
Pid:    11
PPid:   1
VmRSS:      9420 kB          <- RAM really in use (resident set size)
Threads:        1
$ ls -l /proc/11/fd
0 -> /dev/null   1 -> /dev/null   2 -> /dev/null
3 -> /lab/ravi.log   4 -> /etc/hostname   255 -> /opt/demo/ravi-worker
$ cat /proc/11/syscall
61 0xffffffff 0x7fffd34436f0 ... 0x7fffd34436b8 0x7f5627a3b517
```

Read it: PPid 1 means its original parent (the setup shell) has exited and
PID 1 adopted it. fd 255 is bash keeping its own script open. Syscall 61 is
`wait4`: bash is waiting for its child `sleep 1`. The last two numbers are the
stack pointer and the program counter, straight from the saved registers.

### Common mistakes
- "A process is a program." A program is a file; a process is a running
  instance with state. One program, many processes.
- Mixing up data and bss: initialised globals are data, uninitialised (zeroed)
  globals are bss. Locals are on the stack, `malloc` memory is on the heap.
- Saying the stack grows up. On x86-64 and most CPUs it grows **down**.
- Thinking the PCB lives in the process's own memory. It is in kernel memory.
- Reading VmSize as memory use. VmSize is all mapped address space; VmRSS is
  what is really in RAM.

### Cheat sheet
```
program = passive file; process = program in execution (PC, registers, memory, files, state)
memory (low -> high): text | data | bss | heap (up) ... mmap ... stack (down)
PCB: PID/PPID, state, PC, registers, scheduling, memory, accounting, I/O (open files)
Linux PCB = task_struct; threads are tasks; ps PID = tgid
/proc/PID/status (State, PPid, VmRSS, Threads)  /proc/PID/maps ([heap], [stack])
/proc/PID/fd/ (open files)  /proc/PID/limits  /proc/PID/syscall
```

## Do it
Open the lab. A background process `ravi-worker` is already running. You find
its PID and parent, read its state, thread count and memory from
`/proc/<pid>/status`, list its open files, and find its code, heap and stack in
`/proc/<pid>/maps`.

## Check yourself
Take the quiz: program vs process, the memory segments, PCB fields, and where
Linux shows each of them.

## Interview angle
Expect "process vs program", "draw the memory layout of a process" and "what
does the PCB contain?". Draw the segments with what lives in each (a global, a
local, a `malloc`), list the PCB fields, and say why the PCB exists (to resume
after a context switch). Then add the Linux view: `task_struct`, threads as
tasks, and `/proc/<pid>/status`, `maps` and `fd/` as the live window into it.
