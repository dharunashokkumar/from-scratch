### Q: What is the difference between a process and a thread?
**Mode:** no-ai

A **process** is a running program with its own address space, open files,
PID and user IDs. A **thread** is a path of execution inside a process: its own
program counter, registers, stack and thread ID. Every process has at least one
thread.

| | Process | Thread |
|---|---|---|
| Memory | own address space | shares it with the other threads |
| Shared with peers | nothing by default (needs IPC) | code, globals, heap, open files, signal handlers |
| Private | everything | stack, registers, PC, TID, thread-local storage |
| Creation and switching | more costly (page tables, TLB) | cheaper |
| Fault isolation | crash stays in that process | a segfault kills all threads |

Pick threads for shared in-memory work and cheap concurrency; pick processes for
isolation (Chrome tabs, PostgreSQL backends, running untrusted code).

**Follow-ups:**
- Is a thread switch always cheaper than a process switch? (Yes in direct cost: no page-table change and no TLB effects, because the address space stays the same. Both still save and restore registers.)
- Do threads share the stack? (No. Each has its own; but since memory is shared, a pointer to another thread's local variable still works, which is a common bug.)

### Q: Explain user-level vs kernel-level threads and the multithreading models.
**Mode:** no-ai

- **Kernel-level**: the kernel creates and schedules each thread. Blocking calls
  block only that thread; threads run on many cores.
- **User-level**: a library switches threads inside the process; the kernel sees
  one thread. Very cheap switches, but one blocking system call blocks all, and
  no parallelism by itself.

Models: **many-to-one** (all user threads on one kernel thread: early green
threads), **one-to-one** (Linux NPTL, Windows: every thread is a kernel thread),
**many-to-many** (M user threads on N kernel threads: Go's scheduler runs
goroutines on a few OS threads, Java 21 virtual threads run on carrier threads).
The two-level model is many-to-many plus the option to bind a user thread to
one kernel thread.

**Follow-ups:**
- How does Go avoid the "one blocking call blocks all" problem? (When a goroutine enters a blocking syscall, the runtime hands its processor to another OS thread; network I/O uses non-blocking sockets with epoll.)
- Why did Linux choose one-to-one? (Simpler, and kernel thread creation and switching became cheap enough with NPTL; M:N added complexity for little gain.)

### Q: How are threads implemented in Linux?
**Mode:** no-ai

Linux has one kind of schedulable object, the **task** (`task_struct`). A
thread is a task created by `clone()` (glibc uses `clone3()`) with flags that
share resources with the creator: `CLONE_VM` (memory), `CLONE_FS` (cwd, umask),
`CLONE_FILES` (fd table), `CLONE_SIGHAND` (signal handlers), `CLONE_THREAD`
(same thread group), `CLONE_SETTLS` (its own thread-local storage). `fork()` is
the same machinery with almost nothing shared.

All threads of a process share a **thread group ID** (TGID), which is what
`getpid()` returns and what `ps` shows as PID. Each thread has its own ID
(`gettid()`), visible as `/proc/<pid>/task/<tid>`, the SPID/LWP column of
`ps -T`/`ps -L`, and rows in `top -H`.

**Follow-ups:**
- What is the default thread stack size and where does it come from? (glibc uses RLIMIT_STACK, usually 8 MB, as virtual space; only touched pages use RAM.)
- What happens to other threads when one calls exec? (All other threads are destroyed; the calling thread takes over the TGID and runs the new program.)

### Q: A Java service on a Linux box is at 300% CPU. How do you find which code is burning it?
**Mode:** no-ai

1. `top` to confirm the process and that it is user CPU (`us`), not `sy` or `wa`.
2. `top -H -p <pid>` (or `ps -T -p <pid> -o spid,pcpu,comm --sort=-pcpu`) to
   find the 3 or 4 hot **thread IDs**.
3. Convert each TID to hex: `printf '%x\n' 23456` gives `5ba0`.
4. Take a thread dump: `jcmd <pid> Thread.print` (or `jstack`). Find `nid=0x5ba0`:
   that line shows the thread name and stack. Take two or three dumps a few
   seconds apart to see if it stays in the same place.
5. If they are GC threads, the problem is memory (check GC logs, heap size), not code.

For non-Java code: `perf top -p <pid>` or `perf record -g -p <pid>`.

**Follow-ups:**
- Why does 300% make sense for one process? (%CPU in top is per core; 3 busy threads on 3 cores show 300%.)
- How do you see thread count over time? (ps -o nlwp -p PID, or the Threads line of /proc/PID/status; a steady climb means a thread leak.)

### Q: An AI wrote this parallel sum. The total is wrong and sometimes it crashes. Review it.
**Mode:** ai-pair

```cpp
long long total = 0;
vector<long long> partial;
vector<thread> ts;
for (int i = 0; i < k; i++) {
    ts.emplace_back([&] {
        long long s = sumRange(chunks[i]);
        total += s;
        partial.push_back(s);
    });
}
for (auto& t : ts) t.join();
```

Bugs:
1. `[&]` captures `i` **by reference**: threads may see `i` after the loop
   moved it, even `i == k` (out of bounds on `chunks`). Capture `[&, i]`.
2. `total += s` from many threads is a **data race**: lost updates, wrong total.
3. `partial.push_back(s)` from many threads is a race on the vector: a
   reallocation in one thread while another writes can corrupt memory and crash.
   Also the order of `partial` would be random.

Fix: pre-size `vector<long long> partial(k)`, each thread writes only
`partial[i]`, and the main thread adds them **after** all joins. Or use
`std::atomic<long long>` for total, but per-slot results are simpler and faster.

How to verify the AI's fix: compare with the formula `(a + b) * (b - a + 1) / 2`
for many random ranges and k values, run 100 times in a loop, and build once with
`-fsanitize=thread` (ThreadSanitizer); it must report no data race.

**Follow-ups:**
- Is writing neighbouring slots of one vector from different threads a race? (No, different memory locations are fine. It can be slow due to false sharing: slots on the same 64-byte cache line bounce between cores.)
- Why is std::atomic not the best fix here? (Every add becomes a contended atomic operation; local sums plus one combine at the end avoid that.)

### Q: An AI suggested a 512-thread pool for CPU-bound image resizing on an 8-core server. Do you agree?
**Mode:** ai-pair

No. For **CPU-bound** work, more runnable threads than cores do not add
throughput: at most 8 run at a time, the rest wait in the run queue. The extra
threads cost memory (each has its own stack, 8 MB virtual by default) and cause
many **involuntary context switches** and cache misses, so throughput usually
drops and latency becomes unpredictable.

What to ask the AI and check:
1. Is the work CPU-bound or I/O-bound? For CPU-bound, start with a pool of about
   the number of cores (`nproc`, or the container's CPU limit, not the host's
   core count). For I/O-bound work more threads can help, or use async I/O.
2. Measure, do not guess: run a benchmark with 4, 8, 16, 32 threads, record
   images per second and p99 latency, and watch `pidstat -w` (involuntary
   switches) and `vmstat 1` (run queue `r` column).
3. Put a bounded queue in front of the pool so bursts wait instead of creating threads.

**Follow-ups:**
- In a container limited to 2 CPUs on a 64-core host, what pool size? (About 2; read the cgroup cpu.max, many runtimes like recent JVMs and Go 1.25+ do this automatically.)
- What does Amdahl's law say about adding threads? (Speedup is capped by the serial part: with 10% serial work the maximum speedup is 10x no matter how many cores.)
