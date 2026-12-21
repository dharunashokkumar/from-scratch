### Q: Walk me through what happens during a context switch.
**Mode:** no-ai

Example: process P1 is running and its time slice ends.

1. The **timer interrupt** fires. The CPU switches to kernel mode and saves P1's
   user program counter, stack pointer and flags on P1's **kernel stack**.
2. Kernel entry code saves the rest of P1's registers there too.
3. The timer handler sees P1 used its slice and sets **need_resched**.
4. Before returning to user mode the kernel calls the scheduler, which picks P2.
   P1 stays runnable in the run queue.
5. If P2 is in another process, the kernel loads P2's **page-table base** (CR3
   on x86). With PCID/ASID the TLB is not flushed.
6. `switch_to` saves P1's kernel stack pointer and FPU/vector state in P1's
   PCB (`task_struct`) and loads P2's. Now the CPU runs on P2's kernel stack.
7. P2's registers are restored from its kernel stack and the CPU returns to
   user mode at P2's saved program counter. P2 continues as if never stopped.

Saved state: general registers, PC, SP, flags, TLS base (FS), FPU/SSE/AVX
state; the memory itself is never copied.

**Follow-ups:**
- Where exactly is the state stored? (User registers on the task's kernel stack (pt_regs); kernel SP, FPU state and TLS base in task_struct's thread_struct.)
- What is dispatch latency? (The time the dispatcher needs to stop one task and start another; Galvin's term for the switch overhead.)

### Q: What is the difference between a mode switch and a context switch?
**Mode:** no-ai

- **Mode switch**: the CPU changes privilege level, user to kernel and back,
  on a system call, interrupt or exception. The **same task** continues.
  Example: `getpid()` or a `write()` that does not block.
- **Context switch**: the CPU starts running a **different task**. It needs
  the kernel (so it includes mode switches), the scheduler, saving one task's
  state and loading another's, and maybe an address-space change.

A context switch always involves mode switches; most mode switches are not
context switches. A mode switch is much cheaper.

**Follow-ups:**
- Does an interrupt always cause a context switch? (No. Most interrupts are handled and return to the interrupted task; a switch happens only if the scheduler decides another task should run.)
- What is vDSO and how does it relate? (Calls like clock_gettime run in user space through the vDSO page, avoiding even the mode switch.)

### Q: Why is switching between threads cheaper than switching between processes?
**Mode:** no-ai

Both save and restore the CPU registers. A process switch also changes the
address space: it loads a new page-table base (CR3). Without address-space
tags that flushes the **TLB** (the cache of virtual-to-physical translations),
so the new task pays for many page-table walks. Threads of one process share
page tables, so none of that happens, and the caches more likely still hold
shared data.

Modern CPUs reduce the gap with **PCID** (x86) or **ASID** (ARM): TLB entries
are tagged with the address space, so a process switch need not flush. The
indirect cost (cold caches and TLB after the switch) is usually bigger than the
direct cost of saving registers, which is in the microsecond range on current
hardware.

**Follow-ups:**
- How would you measure context switch cost? (Two processes ping-pong a byte over two pipes, pinned to one CPU: perf bench sched pipe, or lmbench lat_ctx; divide time by number of switches.)
- What did Meltdown mitigations (KPTI) change? (Separate page tables for user and kernel mode, so even mode switches change CR3; PCID keeps that affordable.)

### Q: vmstat shows 250,000 context switches per second and p99 latency doubled after a deploy. How do you investigate?
**Mode:** no-ai

1. Baseline: was it 30,000 before? A number alone means little; compare with
   the old release and with load (requests per second).
2. `vmstat 1`: look at `r` (runnable tasks vs core count), `sy` (system CPU),
   `cs`, `in`.
3. Find who: `pidstat -w 1` per process, `pidstat -wt -p <pid> 1` per thread.
   - High **nvcswch/s** (involuntary): CPU contention. Too many runnable
     threads for the cores, a new busy loop, a smaller CPU limit, noisy neighbours.
   - High **cswch/s** (voluntary): tasks block and wake constantly: lock
     contention, tiny I/O, short sleeps or polling in a loop, a thread per request.
4. Confirm with `perf` (`perf sched record` then `perf sched latency`,
   or `perf top` for hot locks such as futex calls) and compare thread counts
   (`ps -o nlwp`).
5. Fix by cause: right-size the pool, remove the polling loop, batch, shard the
   hot lock, roll back if needed.

**Follow-ups:**
- In Kubernetes, what else causes latency with a CPU limit? (CFS bandwidth throttling: check nr_throttled in cpu.stat of the container's cgroup.)
- Why can a thread-per-connection server suffer here? (Thousands of threads waking for small reads give huge voluntary switch rates; an epoll event loop or pool avoids it.)

### Q: An AI benchmark says "a context switch costs only 60 ns" and shows this code. Do you trust it?
**Mode:** ai-pair

```c
for (int i = 0; i < 10000000; i++) syscall(SYS_getpid);
/* total time / 10,000,000 = 60 ns per context switch */
```

No. This measures a **mode switch** (enter the kernel, return to the same
task), not a context switch: no other task ever runs. To verify any AI claim
about it, count the switches: `/proc/self/status` `voluntary_ctxt_switches`
before and after would barely change.

A real measurement:
1. Two processes (or threads, to compare) **pinned to the same CPU**
   (`taskset -c 0`), passing one byte back and forth over two pipes, so every
   message forces a switch.
2. Count round trips; each has two switches. Subtract the pipe cost measured
   without switching if you want the pure switch cost.
3. Repeat many times, report median and spread, and state the CPU, kernel and
   mitigations (they change the number).
4. Or use a known tool: `perf bench sched pipe` (it reports time per operation).

Prompt for the AI: "Your loop measures getpid system calls, not context switches.
Rewrite it as a two-process pipe ping-pong pinned to one CPU and report switches
counted from /proc/<pid>/status."

**Follow-ups:**
- Why pin both to one CPU? (On two CPUs they could run in parallel and the kernel may not switch at all; you would measure cross-CPU wakeups instead.)
- What does the benchmark miss even when done right? (Indirect costs: a real workload's cache and TLB working set is evicted by the other task.)

### Q: You asked an AI how to make a low-latency service faster. It suggested a spin loop with sched_yield() and 2,000 worker threads. Review it.
**Mode:** ai-pair

Concerns to check before accepting:
1. **2,000 workers** for a service on, say, 16 cores: for CPU work only 16 run at
   once; the rest add involuntary switches, memory for stacks and cache misses.
   Ask for the workload type and size the pool near the core count for CPU work.
2. **Spinning with sched_yield()**: every yield enters the kernel and may switch
   tasks, burning CPU that other tasks need; with several spinners on a busy box
   it causes thousands of pointless switches. Its exact behaviour also depends
   on the scheduler. Use a proper blocking primitive (condition variable, futex,
   `epoll_wait`) or, for truly tiny waits on dedicated cores, a bounded spin
   followed by blocking.
3. **Verify with numbers**, not with the AI's words: run a load test before and
   after, track p50/p99 latency and throughput, and watch `pidstat -wt`
   (voluntary and involuntary per thread) and `vmstat 1` (`cs`, `r`, `sy`).

Ask the AI to explain why each change should reduce switches, and reject
changes you cannot measure.

**Follow-ups:**
- When is spinning acceptable? (Short critical sections on cores reserved for that thread, as in some trading or DPDK setups; the cores do nothing else.)
- What kernel feature lets a busy-polling network app avoid interrupts and wakeups? (Busy polling on sockets, SO_BUSY_POLL, or kernel bypass like DPDK and AF_XDP.)
