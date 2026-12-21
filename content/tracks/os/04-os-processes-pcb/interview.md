### Q: What is a process? How is it different from a program?
**Mode:** no-ai

A **program** is a passive file on disk: machine code and initial data
(`/usr/bin/bash`). A **process** is a program in execution: the code plus its
current activity: program counter, register values, a stack, a heap, data, open
files and a state, all described by a PCB in the kernel. One program can run as
many processes at once (three terminals = three bash processes from one file),
each with its own PID and memory. A process can also replace its program with
`execve` and keep its PID.

**Follow-ups:**
- Can two processes share code? (Yes. The text segment is read-only, so processes running the same program share the same physical pages.)
- What is a thread then? (A unit of execution inside a process: own stack, registers and PC, but shared memory and files with the other threads.)

### Q: Draw and explain the memory layout of a process.
**Mode:** no-ai

From low to high addresses:

```
text   machine code, read + execute only, shared
data   globals/statics with a value       int count = 5;
bss    globals/statics without one (zero)  int total;
heap   malloc/new, grows UP (brk; big blocks via mmap)
 ...   free gap + mmap area (shared libs, mapped files, thread stacks)
stack  call frames: locals, args, return address, grows DOWN (8 MiB default)
```

On Linux, `/proc/<pid>/maps` shows it: the `r-xp` line of the executable is
text, the `rw-p` lines after it are data and bss, then `[heap]`, the libraries,
and `[stack]` near `0x7ff...`. ASLR randomises the start addresses each run.

**Follow-ups:**
- What causes a stack overflow? (Too deep or infinite recursion, or huge local arrays, exceed the stack limit; the next access hits a guard page and the process gets SIGSEGV.)
- Why separate bss from data? (bss needs no space in the executable file: the loader just gives zeroed memory of the right size.)
- Where is the pointer p in int *p = malloc(10)? (p is a local on the stack; the 10 bytes it points to are on the heap.)

### Q: What is a Process Control Block? What does it contain?
**Mode:** no-ai

The PCB is the kernel's data structure for one process, kept in kernel memory.
It contains:
1. Identity: PID, parent PID, user and group IDs.
2. Process state: new, ready, running, waiting, terminated.
3. Program counter: address of the next instruction.
4. CPU registers: saved values when it last left the CPU.
5. CPU-scheduling info: priority, policy, pointers into the scheduler queues.
6. Memory-management info: page tables or base/limit registers, memory areas.
7. Accounting info: CPU time used, start time, limits.
8. I/O status: open files, devices allocated.

It exists so the OS can stop a process at any moment (I/O, timer, preemption)
and later resume it exactly where it was: the context switch saves the CPU
state into the PCB and loads the next process's state from its PCB.

**Follow-ups:**
- What is the PCB called in Linux? (struct task_struct; one per thread, threads share mm and files; user-visible PID = tgid.)
- Where does the kernel keep the queue of ready processes? (In scheduler run queues that link PCBs; Linux keeps a run queue per CPU, with tasks in a red-black tree ordered for CFS/EEVDF.)

### Q: A Java service on a Linux server uses "too much memory". Using only /proc, how do you see what it really uses and what it has open?
**Mode:** no-ai

1. Find the PID: `pgrep -f myservice.jar`.
2. `grep -E 'VmRSS|VmSize|VmSwap|Threads' /proc/PID/status`: RSS is real RAM,
   VmSize is only mapped address space (often huge for the JVM), Threads shows
   thread count.
3. `/proc/PID/smaps_rollup` (or `pmap -x PID`) for a breakdown, and
   `/proc/PID/maps` to see large anonymous areas (the Java heap) and libraries.
4. Open files and sockets: `ls -l /proc/PID/fd | wc -l` against
   `grep 'open files' /proc/PID/limits` to catch fd leaks.
5. In a container, compare with the cgroup limit
   (`/sys/fs/cgroup/memory.max`, `memory.current`).

**Follow-ups:**
- Why can VmSize be 20 GB on a machine with 8 GB RAM? (Virtual address space is reserved but not backed by RAM until touched; only RSS uses RAM.)
- What does "Too many open files" mean? (The process hit its RLIMIT_NOFILE soft limit; check fd count vs /proc/PID/limits, fix the leak or raise LimitNOFILE in the unit.)

### Q: An AI wrote this C helper to "store each student's mark in the PCB" for a mini OS assignment. Review it.
**Mode:** ai-pair

```
int *read_marks() {
    int marks[3] = {85, 92, 78};   // "saved in the process's PCB"
    return marks;
}
```

Problems:
1. `marks` is a local array: it lives in `read_marks`'s **stack frame**, not in
   any PCB. The PCB is kernel memory the program cannot write to.
2. Returning its address is a **dangling pointer**: the frame is gone after the
   return, and the next call overwrites it. The compiler warns
   (`-Wreturn-local-addr`), and reading it is undefined behaviour.
3. Fix: return by value (`std::array<int,3>` in C++), use a `static` array (bss
   or data, lives for the whole run), or allocate on the heap with `malloc` and
   document who frees it.

What I verify in AI output: where each variable lives (stack, heap, data, bss),
its lifetime, and that the comments match reality. Compile with
`-Wall -Wextra -fsanitize=address` and run a test to catch it.

**Follow-ups:**
- With static int marks[3] = {85, 92, 78};, which segment is it in? (data, because it has initial values.)
- What does AddressSanitizer report here? (stack-use-after-return, when that check is on: ASAN_OPTIONS=detect_stack_use_after_return=1, the default in recent Clang. GCC often compiles this bad return as a NULL pointer, so there you may see a crash on address 0 instead.)

### Q: What does /proc/<PID>/status tell you, and how do you read a process's state?
**Mode:** no-ai

`/proc/<PID>/status` is a readable view of the task's PCB:
- `Name` (comm), `State` (R running/runnable, S sleeping, D uninterruptible,
  T stopped, Z zombie), `Pid`, `PPid`, `Tgid`, `Uid`;
- memory: `VmPeak`, `VmSize`, `VmRSS`, `VmSwap`;
- `Threads` count;
- `voluntary_ctxt_switches` (it gave up the CPU, usually to wait for I/O) and
  `nonvoluntary_ctxt_switches` (it was preempted).

Example: a web server with many voluntary switches is I/O-bound; a job with
many nonvoluntary switches is CPU-bound and competing for CPU.

**Follow-ups:**
- Where else can you see the PCB? (/proc/PID/stat as one line of numbers, maps, fd/, limits, syscall, cmdline, environ.)
- What does /proc/PID/syscall show for a process blocked in read? (The syscall number 0 and its arguments, plus the stack pointer and program counter.)
