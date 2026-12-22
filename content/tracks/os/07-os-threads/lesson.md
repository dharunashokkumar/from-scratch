---
id: os-threads
title: Threads
track: os
level: 1
minutes: 45
prerequisites: [os-fork-exec-wait]
skills: [thread-vs-process, user-kernel-threads, threading-models, linux-clone-nptl, std-thread, thread-inspection]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A web server answers thousands of requests, a database runs queries while it
writes to disk, a build tool compiles 16 files at once. Inside one program, the
units doing these jobs at the same time are **threads**. "Process vs thread" is
one of the most asked OS questions in campus placements, and on a real server
you will look at threads every time a Java or Go service eats CPU (`top -H`).

## Picture
![diagram](diagram.d2)

How user threads map to kernel threads in the three textbook models:

![models](diagram-models.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A **joint family living in one house**. Everyone in
the house shares the **kitchen**, the **fridge**, the **TV** and the **phone
line**, and the house has **one address**. But each person has their **own
diary** where they write what they are doing right now, and their **own hands**:
Amma is cutting vegetables while Ravi is on step 3 of his homework. Building a
**second house** for another family is expensive (land, walls, new furniture),
and the two families cannot simply open each other's fridges. Adding one more
person to the same house is cheap, but now two people can grab the same milk
packet at the same moment.

- process = the house (its own address space, its own PID; the house address)
- thread = one person living in the house
- code, global variables, heap = the kitchen, fridge and TV: shared by everyone in the house
- open files and sockets = the phone line: any person can use it
- stack = the person's own diary (local variables, which function called which)
- registers and program counter (PC) = the person's own hands and the line of the recipe they are on
- thread ID (TID) = the person's name; PID = the house address (same for everyone inside)
- creating a thread = a new person moves in (cheap); creating a process = building a new house (costly)
- kernel-level thread = a person the colony guard knows by name, so the guard (kernel scheduler) can send each one out separately
- user-level thread = a person only the family knows about; the guard sees just one person for the whole group
- data race = two people taking the same milk packet at the same moment
- join() = waiting at the door until that person comes home

What is shared and what is private:

```
item                          shared by all threads?   consequence
code (the program text)       shared                   every thread can call every function
global and static variables   shared                   one copy: changes are seen by all (and can race)
heap (new, malloc)            shared                   pass a pointer and another thread can use it
open files, sockets           shared                   one thread can close a file another is reading
current dir, PID, user IDs    shared                   getpid() is the same in every thread
signal handlers               shared                   one handler per signal for the whole process
stack (local variables)       PRIVATE                  int local in thread 1 is not seen by thread 2
registers, PC, stack pointer  PRIVATE                  each thread is at its own line of code
thread ID (TID), signal mask  PRIVATE                  gettid() differs per thread
thread_local variables, errno PRIVATE                  each thread has its own copy

model            user threads : kernel threads   one blocks in a syscall   uses many cores   examples
many-to-one      many : 1                        whole process blocks      no                old green threads
one-to-one       1 : 1                           only that thread blocks   yes               Linux NPTL, Windows
many-to-many     many : fewer or equal           only that thread blocks   yes               Go goroutines, Java virtual threads
```

🎬 **What the system does, step by step.** The lab command `sum 1 10 3` on a
4-core machine: main thread, PID 5100 (its TID is also 5100), creates three
threads with TIDs 5101, 5102, 5103. The threads really run at the same time,
so the order of their lines below is one possible order; the output is the same
in every order because each thread writes only its own slot and main prints
only after all the joins.

```
event                                 threads (TID: state)                         results[]     shared / private
------------------------------------  -------------------------------------------  ------------  ----------------------------------
main: splitRange(1, 10, 3)            5100: running                                -             chunks [1,4] [5,7] [8,10] on heap
main: results(3, 0)                   5100: running                                [0, 0, 0]     results on heap: SHARED
main: emplace_back thread 0           5100 run | 5101 new -> ready                 [0, 0, 0]     clone3(CLONE_VM | CLONE_THREAD ...)
main: emplace_back thread 1           5100 run | 5101 run (core 1) | 5102 ready    [0, 0, 0]     each new thread gets its own 8 MB stack
main: emplace_back thread 2           5100 run | 5101 run | 5102 run | 5103 run    [0, 0, 0]
5101: sumRange([1,4]), s on 5101's    5101 running                                 [0, 0, 0]     s = 1+2+3+4 = 10 (PRIVATE, its stack)
      stack
main: ts[0].join()                    5100: waiting for 5101                       [0, 0, 0]
5101: results[0] = 10, thread ends    5101: finished                               [10, 0, 0]    writes only its own slot
main: join returns, ts[1].join()      5100: waiting for 5102                       [10, 0, 0]
5102: s = 5+6+7 = 18, results[1] = 18 5102: finished                               [10, 18, 0]
main: join returns, ts[2].join()      5100: waiting for 5103                       [10, 18, 0]
5103: s = 8+9+10 = 27, results[2]=27  5103: finished                               [10, 18, 27]
main: join returns                    only 5100 left                               [10, 18, 27]  all threads joined
main: prints 3 lines + total          5100 running                                 total = 55    "sum total: 55". Stop.
```

What if every thread did `total += s` on one shared `long long total` instead of
writing its own slot? Two threads can read the same old value and both write
back, so updates are lost: two threads doing `counter++` a million times each
printed 1151398, 1058553 and 1864245 in three real runs, never 2000000.

## Learn

### 1. Why threads exist
One process can do several things at once only if it has several **threads of
execution**. Without threads a server waiting for one slow client cannot answer
the next one, and a program with 8 cores available uses only 1. With threads:
1. **Responsiveness**: one thread waits for the network, another keeps working.
2. **Parallelism**: CPU-heavy work is split across cores (the lab does this).
3. **Cheap sharing**: threads see the same memory, so no copying between them.
4. **Cheap creation**: no new address space to build.

### 2. What a thread is
A **thread** is the unit the CPU scheduler runs: a program counter, a set of
registers, a stack and a thread ID. A process is the **container**: address
space, open files, PID, user IDs. Every process starts with one thread (the
**main thread**) and may create more. All threads of a process run the same code
and see the same globals and heap (see the table above).

### 3. Thread vs process
| | Process | Thread |
|---|---|---|
| Memory | own address space | shares the process's address space |
| Create | `fork()`: new page tables, COW setup | `pthread_create` / `std::thread`: new stack only |
| Switch between two | change page tables (CR3), TLB effects | same page tables, cheaper |
| Talk to each other | pipes, sockets, shared memory (IPC) | just read and write shared variables (with locks) |
| One crashes | others keep running | a segfault kills the **whole process**, every thread |
| Isolation and security | strong | none inside the process |

Chrome runs each site in its own **process** so a crash or exploit in one tab
does not take the others. nginx runs a few worker **processes**, each with an
event loop. Java and Go services usually run one process with many **threads**.

### 4. User-level vs kernel-level threads
- **Kernel-level threads**: the kernel knows each thread, schedules each one on
  any core, and when one blocks in a system call the others keep running.
- **User-level threads**: a library inside the process switches between them;
  the kernel sees only the process. Switching is very cheap (no system call),
  but one blocking system call blocks all of them, and they cannot use two cores
  at once unless the runtime maps them onto several kernel threads.

### 5. The three mapping models (Galvin)
1. **Many-to-one**: all user threads on one kernel thread. Simple, but no
   parallelism and one blocking call stops everyone. Early Java "green threads".
2. **One-to-one**: every user thread is a kernel thread. Real parallelism; cost:
   each thread is a kernel object. **Linux (NPTL) and Windows** use this.
3. **Many-to-many**: M user threads on N kernel threads, N chosen by the runtime.
   Today this lives in language runtimes: **Go** runs goroutines on a few OS
   threads, **Java 21 virtual threads** run on a small pool of carrier threads.
   A variant that also allows binding one user thread to one kernel thread is
   called the **two-level model**.

### 6. Linux: threads are tasks
Linux has no separate "thread" object. Every process and every thread is a
**task** (`struct task_struct`). A thread is a task created with `clone()`
(`clone3()` in current glibc) and flags that say what to **share** with the
creator. Real `strace -f` output of `std::thread` on Ubuntu 24.04:

```
clone3({flags=CLONE_VM|CLONE_FS|CLONE_FILES|CLONE_SIGHAND|CLONE_THREAD|CLONE_SYSVSEM
        |CLONE_SETTLS|CLONE_PARENT_SETTID|CLONE_CHILD_CLEARTID, ...,
        stack_size=0x7fff80, ...}) = 19073
```

`CLONE_VM` shares memory, `CLONE_FILES` the fd table, `CLONE_SIGHAND` signal
handlers, `CLONE_THREAD` puts it in the same **thread group**. The stack size
0x7fff80 is about 8 MB, the default (`ulimit -s`). `fork()` is the same
`clone` with almost no sharing flags. Each task has its own ID; the thread
group ID (**TGID**) is what user space calls the PID. `getpid()` returns the
TGID, `gettid()` the thread's own ID.

### 7. Seeing threads on Linux
Real output for a program `workers` with 3 sleeping threads (PIDs from one run):

```
$ ps -T -p 19045                 # one row per thread; SPID = thread ID
  PID  SPID TTY          TIME CMD
19045 19045 ?        00:00:00 workers
19045 19047 ?        00:00:00 workers
19045 19048 ?        00:00:00 workers
19045 19049 ?        00:00:00 workers
$ ps -o pid,nlwp,stat,comm -p 19045      # NLWP = number of threads; l = multi-threaded
  PID NLWP STAT COMMAND
19045    4 Sl   workers
$ ls /proc/19045/task
19045  19047  19048  19049
$ grep -E '^(Tgid|Pid)' /proc/19045/task/19049/status
Tgid:   19045
Pid:    19049
```

`top -H -p 19045` shows a live row per thread: the way to find which thread of
a Java service burns CPU. `ps -eLf` lists every thread on the machine.

### 8. std::thread in C++
```cpp
vector<thread> ts;
for (int i = 0; i < k; i++)
    ts.emplace_back([&, i] { results[i] = work(chunks[i]); });   // i by VALUE
for (auto& t : ts) t.join();                                     // wait for all
```
1. A `std::thread` starts running as soon as it is constructed.
2. `join()` blocks until it finishes. Destroying a thread that was neither
   joined nor `detach()`ed calls `std::terminate`: the program aborts.
3. Capture the loop index **by value**. By reference, threads may see `i`
   after the loop changed it.
4. Each thread writes its **own slot**, so no two threads touch the same
   variable and no lock is needed. Combining shared data safely (mutexes,
   atomics) is the next big topic: synchronization.

### 9. When to use which
- Threads: shared in-memory state, many cheap concurrent tasks, CPU work split
  across cores in one program.
- Processes: isolation (a crash or a hack stays contained), different users or
  programs, running untrusted code, or code that is not thread-safe.
- For CPU-bound work, more threads than cores does not help: they only take
  turns (context switches, two lessons later).

### Common mistakes
- "Threads have separate memory." Only the stack and registers are private.
- "A crash in one thread kills only that thread." It kills the whole process.
- Forgetting `join()`, or capturing the loop variable by reference.
- Many threads updating one variable without a lock or atomic: lost updates.
- Thinking `getpid()` differs between threads. It is the same (TGID).

### Cheat sheet
```
thread = PC + registers + stack + TID      process = address space + files + PID
shared: code, globals, heap, fds, cwd, handlers     private: stack, registers, TID, TLS, errno
models: M:1 (green, no parallelism)  1:1 (Linux NPTL, Windows)  M:N (Go, Java virtual threads)
Linux: thread = task made by clone(CLONE_VM|CLONE_FILES|CLONE_SIGHAND|CLONE_THREAD...)
see them: ps -T -p PID, ps -o nlwp, ls /proc/PID/task, top -H -p PID
std::thread: start on construction, join every one, capture i by value, own slot per thread
```

## Do it
Lab "Split work across k threads": split a range into k chunks, run one
`std::thread` per chunk (sum of a range, count of primes), join them and add the
results; then prove that each thread has its own stack while all threads share
one global variable.

## Check yourself
Take the quiz: shared vs private, threading models, Linux tasks, and std::thread
rules.

## Interview angle
Expect "process vs thread", "what do threads share", "user vs kernel threads and
the three models", and "how does Linux implement threads". Answer with the table
(shared: code, globals, heap, files; private: stack, registers), then say "Linux
uses one-to-one: each thread is a task created by `clone()` with `CLONE_VM` and
`CLONE_THREAD`". In an AI-pair round expect AI-written thread code with a data
race or a captured loop variable; see the interview part.
