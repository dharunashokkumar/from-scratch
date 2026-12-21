### Q: What happens, step by step, when a process touches a page that is not in RAM?
**Mode:** no-ai

1. The MMU finds the present bit 0 in the page table entry and raises a
   **page fault** trap; the CPU saves state and enters the kernel.
2. The kernel checks the address against the process's mappings (VMAs). Not
   mapped, or a write to a read-only page that is not copy-on-write ->
   **SIGSEGV**.
3. It gets a free frame; if none, it runs page replacement and writes a dirty
   victim to disk first.
4. It fills the frame: zeros for new anonymous memory, a page cache page, a
   COW copy (all **minor** faults), or a disk read from swap or the file
   (**major** fault; the process sleeps and another one runs).
5. It updates the PTE (frame, present = 1) and the TLB is refilled on the
   next access.
6. It returns and the faulting instruction is **restarted**.

**Follow-ups:**
- How do you count faults for a command? (`/usr/bin/time -v cmd`: minor and major lines; or `perf stat -e page-faults,major-faults cmd`.)
- Why must the instruction be restartable? (It may fault halfway, for example a block move across two pages; the hardware must undo or resume it cleanly.)

### Q: VSZ vs RSS. A Java service shows VSZ 12 GB on a 4 GB box. Is that a problem?
**Mode:** no-ai

- **VSZ** = all virtual memory mapped: heap reserved by the JVM, thread stacks,
  mapped files and libraries, even if never touched.
- **RSS** = pages actually in RAM now; shared pages are counted in each process.
- **PSS** splits shared pages fairly (`/proc/PID/smaps_rollup`).

A 12 GB VSZ is normal (the JVM reserves address space up front); demand
paging means untouched pages cost nothing. Look at RSS or PSS, at
`MemAvailable` in `/proc/meminfo`, and at swap activity in `vmstat 1`. Worry if
RSS keeps growing (a leak) or the box swaps.

**Follow-ups:**
- Why can the sum of RSS of all processes exceed RAM? (Shared pages like libc are counted once per process.)
- Which number does the OOM killer care about? (Mostly RSS plus swap plus page tables, adjusted by oom_score_adj.)

### Q: What is thrashing? How do you detect and fix it?
**Mode:** no-ai

Thrashing is when the pages processes actively use (their **working sets**)
do not fit in RAM, so they fault continuously and spend more time waiting for
paging than running. CPU use drops; an old-style scheduler then admits more
processes, which makes it worse.

Detect: `vmstat 1` with high `si`/`so` (swap in/out), high `wa` (I/O wait),
rising major faults (`sar -B`, `ps -o maj_flt`), slow everything.

Fix: reduce the load (stop or suspend processes, lower concurrency), add RAM,
cap memory per service (cgroups) so one service cannot push out the others.
Theory: the working-set model (suspend a process when the sum of working sets
exceeds the frames) or page-fault frequency control.

**Follow-ups:**
- Working set for D = 4 at t5 of 1 2 1 3 2 4 4 4 4 5? ({1, 2, 3}, size 3.)
- Does adding swap fix thrashing? (No. It only postpones OOM kills; swapping is the thrashing.)

### Q: Explain copy-on-write in fork(). Why is fork() fast even for a 4 GB process?
**Mode:** no-ai

fork() does not copy the parent's memory. It copies the page tables, marks
all writable private pages **read-only** in both processes, and counts the
sharers. When either process writes to a page, the write faults; the kernel
sees a COW page, copies just that 4 KB page into a new frame for the writer,
makes it writable, and restarts the write. Pages never written are never
copied. Since the child usually calls exec() quickly, almost nothing is copied.

The page table copy is still proportional to the mapped size, which is why
huge processes use `posix_spawn` or `vfork` (which shares even the address
space until exec).

**Follow-ups:**
- Why does Redis warn about memory during BGSAVE? (It forks a child to write the snapshot; every page the parent writes meanwhile is copied, so memory use can grow up to double.)
- Is a COW fault minor or major? (Minor: no disk I/O.)

### Q: A teammate asked an AI why their container was killed, and it answered "the host ran out of memory, add swap". The host had 20 GB free. Review the answer.
**Mode:** ai-pair

The AI guessed without the evidence. What I would check:
1. `docker inspect` / `kubectl describe pod`: exit code **137** and reason
   `OOMKilled`.
2. The container's limit: `memory.max` in its cgroup (or the pod's
   `resources.limits.memory`). A cgroup OOM happens when the container hits
   its own limit, no matter how much the host has free.
3. Kernel log: `dmesg` or `journalctl -k`: "Memory cgroup out of memory:
   Killed process 4021 (java)".
4. Memory use over time (RSS of the process, `memory.current`) to see a leak vs
   a too-small limit.

Correct fixes: raise the limit to fit the real working set, fix the leak, or
size the app (for example the JVM's `-Xmx` or `MaxRAMPercentage`) below the
limit. Swap is usually off on Kubernetes nodes and would not raise a cgroup
limit anyway.

**Follow-ups:**
- How would you make sure a critical sidecar is not the one killed? (Give it a lower oom_score_adj, or in Kubernetes a higher QoS class: Guaranteed pods get the lowest scores.)
- How do you see what the OOM killer considered? (The kernel log prints a table of tasks with their RSS and oom_score_adj at the time of the kill.)

### Q: You use AI to write a script that reports, per process, how much memory it "really" uses. What do you verify in its output?
**Mode:** ai-pair

Common AI mistakes here, and the checks:
1. It sums **VSZ**: wrong, VSZ includes untouched and reserved memory. Test with
   a program that maps 200 MiB and never touches it: its real use must stay
   near a few MiB.
2. It sums **RSS** across processes: overcounts shared libraries. Compare the
   total with `MemTotal - MemAvailable`; use **PSS** from
   `/proc/PID/smaps_rollup` for a fair split.
3. It parses `/proc/PID/stat` with a plain split: the process name (field 2)
   can contain spaces and parentheses. Parse after the last `)`.
4. Units: `/proc` shows kB (really KiB); `ps` RSS is KiB; check conversions.
5. Permissions: other users' `smaps_rollup` needs root; the script must not
   silently report zero.

Verify with known programs (like the lab's lazy and eager) where you know the
right answer before trusting it on production.

**Follow-ups:**
- Which file is cheapest to read for a quick PSS? (`/proc/PID/smaps_rollup`, one summary instead of thousands of lines in `smaps`.)
- What does `Rss: ... Pss: ... Swap:` tell you about a process that was swapped? (Swap shows its pages on disk; RSS shrinks while total use stays.)
