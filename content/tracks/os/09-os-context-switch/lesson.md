---
id: os-context-switch
title: Context switching
track: os
level: 1
minutes: 40
prerequisites: [os-cpu-scheduling]
skills: [context-switch, cpu-context-save-restore, mode-vs-context-switch, tlb-pcid, voluntary-involuntary-switches, proc-status-ctxt, pidstat]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
The scheduler decides **who** runs next. The **context switch** is the act of
actually stopping one task and starting another on the same CPU. It happens
thousands of times per second on every machine, and each one costs time that no
program gets. "What happens during a context switch?", "what is saved?", "mode
switch vs context switch?" and "why is a thread switch cheaper?" are standard
interview questions. In production, a service with 2,000 busy threads can spend
a real share of its CPU just switching, and `vmstat`'s `cs` column and
`pidstat -w` are how you see it.

## Picture
![diagram](diagram.d2)

A mode switch is not a context switch:

![mode vs context](diagram-modes.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A **government hospital OPD** with **one doctor**
and a long line of patients. Each patient has a **case file**. When the doctor
must stop with Ravi and see Anu, the doctor first writes in Ravi's file exactly
where they stopped ("pulse taken, about to check BP, holding the stethoscope"),
puts the file back on the rack, takes Anu's file, reads where Anu's checkup
stopped last time, and continues from that exact point. Ravi and Anu each feel
the doctor never left. A **bell** rings every few minutes so nobody keeps the
doctor forever. Sometimes a patient leaves by choice: "I will go for a blood
test, call me when the report comes". Sometimes the bell sends them back to the
bench although they still had questions. If the next patient is from a
**different family**, the doctor must also switch to that family's
**consultation room**, and the notes on the wall about where things are kept in
the old room are useless there.

- CPU = the one doctor
- task (process or thread) = a patient
- CPU registers = what the doctor is holding and remembering right now
- program counter (PC, RIP on x86) = "the next step of the checkup"
- stack pointer (SP, RSP) = which page of the case file is open
- PCB / task_struct = the case file on the rack, where the saved state goes
- context switch = write Ravi's file, put it back, open Anu's file, continue
- timer interrupt = the bell: "time is up"
- voluntary switch = the patient leaves by choice to wait for a test (blocking I/O, sleep)
- involuntary switch = the bell sends a patient back who still wanted the doctor (preemption)
- address space and page-table base (CR3 on x86) = the family's consultation room
- TLB = the doctor's notes on the wall about where things are in this room
- PCID / ASID = writing the family name on each note, so old notes need not be wiped
- mode switch = the doctor steps into the back room to fetch a medicine for the **same** patient (a system call) and returns
- dispatcher = the nurse who swaps the files and calls the next patient

What is saved and restored, and when:

```
part of the CPU state           what it is                            saved on   where it goes
general registers (RAX ...)     the values the code is working with    every      task's kernel stack (pt_regs)
program counter (RIP)           address of the next instruction        every      kernel stack (pushed by the CPU)
stack pointer (RSP)             top of the task's stack                every      kernel stack; kernel RSP in task_struct
flags (RFLAGS)                  results of comparisons, interrupt bit  every      kernel stack
FS/GS base                      pointer to thread-local storage        every      task_struct
FPU / SSE / AVX registers       floating point and vector values       every*     XSAVE area in task_struct
page-table base (CR3)           which address space is active          process    task's mm (not saved: reloaded)
                                                                       switch only

* modern x86 Linux saves the FPU state at the switch and reloads it just before
  returning to user mode. The old "lazy" method (trap on the first FPU use) was
  dropped in Linux 4.14 (2017); the LazyFP bug found in 2018 showed it could
  also leak data between tasks.

trigger                         kind of switch     example
timer: time slice used up       involuntary        two CPU-bound loops on one core
higher-priority task wakes up   involuntary        a woken task should run before the current one
blocking system call            voluntary          read() from disk, accept() with no client yet
sleep / wait for an event       voluntary          sleep(1), waitpid(), a lock that is taken
task exits                      (last switch)      exit(0)
```

🎬 **What the system does, step by step.** One CPU. **Ravi** (PID 4021) is a
CPU-bound loop. **Anu** (PID 4022) was preempted earlier and is ready. Ravi's
time slice ends. Addresses are examples.

```
step  event                                       CPU state after it                       saved where
----  ------------------------------------------  ---------------------------------------  ------------------------------------------
1     Ravi runs user code                         user mode, RIP 0x401136, RSP 0x7ffd1000  -
                                                  CR3 0x1a2000 (Ravi's page tables)
2     timer interrupt fires                       kernel mode, RIP = timer handler,        CPU pushes Ravi's RIP 0x401136, RSP
                                                  RSP = Ravi's KERNEL stack                0x7ffd1000, RFLAGS, CS, SS
3     entry code saves the other registers        kernel mode                              RAX, RBX, RCX ... on Ravi's kernel stack
4     timer handler: Ravi's slice is used up      kernel mode                              need_resched flag set for Ravi
5     on the way back to user: need_resched?      kernel calls schedule()                  -
      yes
6     scheduler picks Anu; Ravi is still          kernel mode                              Ravi.nivcsw + 1 (involuntary);
      runnable, back in the run queue (R)                                                  Ravi stays in state R
7     switch_mm: load Anu's page table            CR3 0x3c4000 (Anu's page tables)         with PCID, Ravi's TLB entries stay, tagged
8     switch_to: save Ravi's kernel registers,    RSP = Anu's kernel stack, FS base = Anu  Ravi's kernel RSP + FPU state saved in
      load Anu's kernel stack pointer                                                      Ravi's task_struct
9     execution continues inside the schedule()   kernel mode, now on Anu's kernel stack   -
      call where Anu stopped last time
10    load Anu's FPU state, pop Anu's saved       kernel mode                              -
      registers from Anu's kernel stack
11    iret back to user mode                      user mode, RIP 0x401a20, RSP 0x7ffe2000  Anu continues exactly where it stopped
                                                  CR3 0x3c4000                             -
12    next timer tick: Anu's slice is used up     same steps 2 to 11 with names swapped    Anu.nivcsw + 1; Ravi resumes at 0x401136
```

What if Ravi and Anu were two **threads** of the same process? Step 7 is
skipped: same page tables, no CR3 load, no TLB effect. That is why a thread
switch is cheaper than a process switch.

## Learn

### 1. What a context switch is
A CPU core runs one task at a time. To make 300 tasks look like they run at
once, the OS keeps taking the CPU from one task and giving it to another. The
**context** of a task is everything the CPU needs to continue it later as if
nothing happened: its registers, program counter, stack pointer, flags and
which address space it uses. A **context switch** saves the context of the
current task into its PCB (on Linux, its `task_struct` plus its kernel stack)
and loads the context of the next task. Galvin calls the code that does the hand
over the **dispatcher**: it switches context, switches to user mode and jumps to
the right instruction. The time this takes is the **dispatch latency**.

### 2. Exactly what is saved
1. **General-purpose registers**: on x86-64, RAX, RBX, RCX, RDX, RSI, RDI, RBP,
   R8 to R15. They hold the values the code is in the middle of using.
2. **Program counter** (RIP): the address of the next instruction.
3. **Stack pointer** (RSP): where the task's stack top is.
4. **Flags** (RFLAGS): comparison results, the interrupt-enable bit.
5. **Thread-local storage pointer** (FS base): so `errno` and `thread_local`
   point to this task's copy.
6. **FPU, SSE and AVX registers**: large (up to a few KB with AVX-512), saved
   with the XSAVE family of instructions.
7. **Page-table base** (CR3): only when the next task is in a **different**
   process. It is not "saved", it is reloaded from the next task's memory map.

What is **not** copied: the task's memory. RAM stays where it is; only the
pointer to its page tables changes.

### 3. Who triggers a switch
- **Timer interrupt**: the hardware timer fires regularly (every 1 to 4 ms
  depending on the kernel's `CONFIG_HZ`, plus precise one-off timers). If the
  running task has used its share, the kernel sets a **need_resched** flag and
  switches on the way back from the interrupt. This is **preemption**.
- **A blocking system call**: `read()` on a socket with no data, `sleep()`,
  `waitpid()`, waiting for a lock. The task cannot continue, so it calls the
  scheduler itself.
- **A wake-up**: a task with a better claim to the CPU becomes runnable (for
  example its I/O finished), and the scheduler preempts the current task.
- **`sched_yield()`**: the task offers the CPU to others.
- **Exit**: the task ends and never comes back.

### 4. The switch step by step (Linux on x86-64)
The trace above, as a numbered list:
1. Interrupt or system call: the CPU enters **kernel mode** and pushes the user
   RIP, RSP and RFLAGS onto the task's **kernel stack** (every task has one).
2. Kernel entry code saves the remaining registers there (`struct pt_regs`).
3. The kernel decides to switch and calls `schedule()`, which picks the next
   task (`pick_next_task`, using CFS/EEVDF on current kernels).
4. `context_switch()` calls `switch_mm()`: if the next task has a different
   address space, load its page-table base into CR3.
5. `switch_to()` saves the old task's kernel stack pointer and callee-saved
   registers into its `task_struct`, then loads the new task's. From here the
   CPU runs on the **new task's kernel stack**.
6. The new task "returns" from the `schedule()` call it made when it was
   switched out, its FPU state is loaded, its user registers are popped from its
   kernel stack, and `iret` (or `sysret`) puts it back in user mode at its saved RIP.

### 5. Mode switch vs context switch
| | Mode switch | Context switch |
|---|---|---|
| What changes | privilege level: user to kernel and back | which task owns the CPU |
| Same task after it? | yes | no |
| Caused by | every system call, interrupt, exception | scheduler decision |
| Cost | small: save and restore user registers | larger: plus scheduler, other task's state, maybe CR3 and cache/TLB effects |
| Example | `getpid()` returns to the same process | `read()` blocks, another process runs |

Every context switch includes mode switches (you must be in the kernel to
switch), but most mode switches are **not** context switches: a fast `write()`
to a pipe enters and leaves the kernel in the same task.

### 6. Thread switch vs process switch
- **Threads of one process** share the address space, so there is no CR3 load,
  and the TLB (the CPU's cache of address translations) stays valid.
- **Different processes**: CR3 changes. On older CPUs that flushed the whole
  TLB, so the next task suffered many slow page-table walks. Modern CPUs tag TLB
  entries with an address-space ID (**PCID** on x86, **ASID** on ARM), so old
  entries can stay without being wrong; Linux uses PCID when available.
- In both cases the new task finds the CPU caches full of the old task's data.
  This **indirect cost** (cache and TLB misses after the switch) is often larger
  than the **direct cost** of the switch itself, which on modern hardware is
  usually quoted as roughly 1 to a few microseconds. Numbers vary a lot by CPU,
  kernel and security mitigations: measure, do not memorize.

### 7. Why too many switches hurt
Each switch is time when no useful work runs, plus cache refills afterwards.
Symptoms: very high `cs` in `vmstat 1`, high system CPU (`sy`), high `nvcswch/s`
in `pidstat -w`, and latency that grows with load. Typical causes: far more
runnable threads than cores, many threads fighting for one lock (each one
sleeps and wakes), very short sleeps in a loop. Fixes: a thread pool sized near
the core count for CPU work, event loops (`epoll`) instead of a thread per
connection, batching, fewer locks.

### 8. Voluntary vs involuntary on Linux
Linux counts both per task. Real numbers from the lab after about 3 seconds
(`ticker` sleeps 20 ms in a loop; two `burner` loops pinned to one CPU):

```
$ grep ctxt /proc/<ticker>/status          $ grep ctxt /proc/<burner>/status
voluntary_ctxt_switches:    150            voluntary_ctxt_switches:    2
nonvoluntary_ctxt_switches: 4              nonvoluntary_ctxt_switches: 374

$ pidstat -w -p <ticker>,<burner1>,<burner2> 1 3
Average:      UID       PID   cswch/s nvcswch/s  Command
Average:        0       420     49.50      0.00  ticker
Average:        0       426      0.00    123.00  burner
Average:        0       427      0.00    123.50  burner
```

- **Voluntary** (`cswch/s`): the task blocked or slept. 50 per second for ticker
  = one per 20 ms sleep. High voluntary counts mean an I/O-bound or lock-heavy task.
- **Involuntary** (`nvcswch/s`): the task was runnable but preempted. About 123
  per second each: each burner gets half the CPU (500 ms per second) in about
  123 pieces, so they take turns in slices of roughly 4 ms. High
  involuntary counts mean CPU contention: too many runnable tasks for the cores.
- Machine-wide totals: the `ctxt` line of `/proc/stat` (since boot) and the `cs`
  column of `vmstat 1` (per second). Inside a container `/proc/stat` shows the
  **host's** numbers.

### Common mistakes
- "A context switch copies the process's memory." Only registers and pointers change.
- Calling every system call a context switch. It is a mode switch unless another task runs.
- "Threads switch for free." They still save and restore registers; they only skip CR3 and TLB effects.
- Reading high voluntary switches as CPU contention. That is involuntary.
- Adding threads to a CPU-bound program on a busy box and expecting speedup.

### Cheat sheet
```
saved: GPRs, RIP (PC), RSP, RFLAGS, FS/GS base, FPU/SSE/AVX (XSAVE); CR3 reloaded on process switch
trigger: timer (preempt), blocking syscall, sleep/wait, wake-up of a better task, yield, exit
path: interrupt -> save regs on kernel stack -> schedule() -> switch_mm (CR3) -> switch_to -> iret
mode switch = user<->kernel, same task (cheap)   context switch = different task (costlier)
thread switch: no CR3, TLB stays   process switch: CR3, TLB tagged by PCID/ASID or flushed
see it: /proc/PID/status *_ctxt_switches, pidstat -w (cswch/s, nvcswch/s), vmstat cs, /proc/stat ctxt
```

## Do it
Open the lab. Start a program that sleeps 50 times a second and read its
voluntary switch counter; pin two CPU burners to one CPU and watch their
involuntary counter climb; measure the rates with `pidstat -w` and the whole
machine's switches per second from `/proc/stat`.

## Check yourself
Take the quiz: what is saved, what triggers a switch, mode vs context switch,
thread vs process switch cost, and reading the counters.

## Interview angle
Expect "walk me through a context switch", "what is saved", "mode switch vs
context switch", "why are thread switches cheaper", and in SRE rounds "vmstat
shows 200,000 cs per second, is that bad?". Answer with the step list (interrupt,
save to kernel stack, schedule, CR3 only for a new process, restore, iret), then
connect to tools: voluntary vs involuntary counters tell you whether tasks are
waiting on I/O or fighting for CPU.
