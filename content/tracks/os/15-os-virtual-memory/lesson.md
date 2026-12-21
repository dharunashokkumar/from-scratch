---
id: os-virtual-memory
title: Virtual memory, demand paging and page faults
track: os
level: 2
minutes: 50
prerequisites: [os-paging]
skills: [virtual-memory, demand-paging, page-fault-handling, minor-major-faults, copy-on-write, mmap, swap, thrashing, working-set, overcommit, oom-killer, vsz-rss]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
`top` says your Java service has a VSZ of 12 GB on a 4 GB machine, yet it runs
fine. A container dies with exit code 137 and `dmesg` says "Out of memory:
Killed process". A server becomes slow and the disk light never stops. All
three are virtual memory at work. Interviewers ask "what happens on a page
fault", "what is thrashing", "VSZ vs RSS" and "what is copy-on-write in fork",
and SRE rounds expect you to read `/proc/meminfo` and the OOM killer's logs.

## Picture
![diagram](diagram.d2)

The lab's two programs: same virtual size, very different real use:

![vsz vs rss](diagram-vsz-rss.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The college gives every student a **reading list**
of 200 books. Nobody carries 200 books. You sit at a small **desk** in the
reading room, and a **library attendant** brings a book only when you open it
for the first time. If the book is on the shelf right behind the counter, it
takes a moment. If it is in the **far warehouse**, you wait a long time. The
college happily gives 200-book lists to every student, because most students
open only a few. If the desks really fill up, the **warden** sends one student
out of the room.

- virtual memory = the reading list: every address your program may use, far bigger than the desk
- physical memory (RAM) = the desks in the reading room
- page = one book; frame = one place on a desk
- demand paging = the attendant brings a book only when you first open it
- page fault = you open a book that is not on your desk: the attendant (kernel) must act
- minor fault = the book is near (already in RAM, for example in the page cache, or a brand-new blank notebook: a zero page)
- major fault = the book is in the far warehouse (disk): slow
- swap space = the warehouse shelf where desks' books are parked when space runs out
- copy-on-write (COW) = two roommates share one copy until one wants to write in it; then the attendant photocopies it for the writer
- memory-mapped file = a book whose pages ARE a file on disk; reading a page reads the file
- VSZ (virtual size) = the length of your reading list
- RSS (resident set size) = how many of your books are on your desk right now
- overcommit = promising everyone 200 books, knowing most will open few
- OOM killer = the warden who, when the room is truly full, removes the student taking the most space
- thrashing = so many students that the attendant only runs to the warehouse and back; nobody reads
- working set = the books you used in the last hour; if they fit on your desk, you rarely wait

The kinds of page fault:

```
kind                  what happened                           cost          Linux counter
minor (soft)          page is in RAM or can be made in RAM:   about 1 us    min_flt
                      first touch of new memory (zero page),
                      page cache hit, copy-on-write copy
major (hard)          page must be read from disk             0.1 to 10 ms  maj_flt
                      (swap or the file)
invalid (segfault)    address not mapped, or wrong permission none: killed  SIGSEGV sent
                      (write to read-only, user to kernel)
```

🎬 **What the system does, step by step.** The lab's program `eager` maps
200 MiB (204,800 KiB = 51,200 pages of 4 KiB), then writes one byte into each
page. Numbers are from one real run; yours will differ a little.

```
event                                         VSZ KiB   RSS KiB   min_flt   what the kernel did
--------------------------------------------  --------  --------  --------  -------------------------------------
python3 starts (comm set to "eager")            15,276    ~9,400    ~1,042   loaded interpreter pages on demand
mmap(200 MiB, private, anonymous)              220,076    ~9,400    ~1,042   only a note "this range is valid";
                                                                             no frames, no page table entries
round 1: write byte at offset 0                220,076    ~9,404    ~1,043   MMU: page not present -> trap
                                                                             kernel: address inside the mapping,
                                                                             take a free frame, fill it with zeros,
                                                                             PTE = frame, present, writable;
                                                                             restart the write -> succeeds
round 2: write at offset 4,096                 220,076    ~9,408    ~1,044   same: one more minor fault
round 3: write at offset 8,192                 220,076    ~9,412    ~1,045   same
...      (one fault per new page)
round 51,200: write at offset 209,711,104      220,076   214,200    52,242   last page faulted in
round 51,201: offset 209,715,200 = end        220,076   214,200    52,242   loop stops; then sleeps forever
`lazy` (same mmap, never writes)               220,076     9,484     1,046   its 200 MiB stays only "promised"
```

What if eager wrote each byte twice? Still 51,200 faults, not 102,400: the
second write finds the page present, so there is no fault at all.

## Learn

### 1. The idea of virtual memory
**Virtual memory** separates the memory a program sees (its virtual address
space) from the RAM it really uses. Results:
1. A program can be bigger than RAM; only the parts in use need frames.
2. Each process gets its own private address space (from 0 up), protected by
   the page tables of lesson 14.
3. Memory can be shared (libraries, copy-on-write) and files can be mapped.
4. More programs fit in RAM at once, so the CPU stays busy.

### 2. Demand paging
With **demand paging** a page is loaded only when it is first used. The valid
bit in the page table says whether the page is in RAM. A page that has never
been used is not loaded at all. **Pure demand paging** starts a process with
zero pages in RAM; every first touch faults.

### 3. Handling a page fault, step by step
When the MMU finds the present bit 0:
1. **Trap**: the CPU stops the instruction and jumps into the kernel, saving
   the registers.
2. **Check validity**: the kernel looks up the address in the process's
   memory map (Linux: the list of VMAs, the ranges you see in
   `/proc/PID/maps`). Not in any range, or a write to a read-only range ->
   **SIGSEGV** (segmentation fault), done.
3. **Find a free frame**. If none is free, run page replacement (lesson 16),
   writing the victim to disk first if it is dirty.
4. **Get the contents**: for new anonymous memory, fill the frame with zeros
   (minor fault); for a page in the page cache, just map it (minor); otherwise
   **schedule a disk read** from swap or the file (major fault). While the disk
   works, the scheduler runs another process.
5. **Update the tables**: the disk interrupt says the read is done; the kernel
   writes the frame number into the PTE and sets present = 1.
6. **Restart the instruction** that faulted. The program never knows anything
   happened, apart from the delay.

### 4. Effective access time with page faults
Let ma = memory access time, p = page fault rate. Galvin's numbers: ma =
200 ns, fault service time = 8 ms = 8,000,000 ns.

```
EAT = (1 - p) x ma + p x fault_time
    = (1 - p) x 200 + p x 8,000,000  =  200 + 7,999,800 x p   (ns)
```

1. p = 1 / 1,000: EAT = 200 + 7,999.8 = **8,199.8 ns**, about 8.2 microseconds,
   41 times slower than 200 ns.
2. To stay within 10% (EAT < 220 ns): 7,999,800 p < 20, so p < 0.0000025:
   fewer than **1 fault in 399,990 accesses**.

Lesson: major faults must be extremely rare, so locality really matters.

### 5. Copy-on-write (COW)
`fork()` (lesson 6) must give the child a copy of the parent's memory. Copying
1 GB every fork would be slow, and most children call `exec()` right after.
So the kernel shares all the pages and marks them **read-only**. When either
process writes to a page, the write faults, the kernel copies that one page,
gives the writer its own writable copy, and restarts the write. Only written
pages are ever copied. (This is a minor fault.)

### 6. Memory-mapped files
`mmap()` on a file maps the file into the address space: reading memory reads
the file, page by page on demand, through the **page cache**. With
`MAP_SHARED`, writes go back to the file; with `MAP_PRIVATE`, writes are
copy-on-write and never reach the file. The kernel loads your programs and
shared libraries (like libc) this way, which is why many processes share one
copy of libc in RAM.

### 7. Swap space
**Swap** is disk space (a partition or a swapfile) where the kernel parks
**anonymous** pages (heap, stack: data that has no file). Clean file-backed
pages need no swap: they are dropped and re-read from their file. Commands:
`swapon --show` (devices), `free -h` (totals), `vmstat 1` (columns `si` and
`so`: KiB swapped in and out per second; non-zero all the time = trouble).
Many cloud VMs and Kubernetes nodes run with no swap at all.

### 8. Thrashing, the working set and PFF
**Thrashing**: the processes' active pages do not fit in RAM, so they fault
constantly and spend more time paging than running. The classic trap: CPU use
drops (everyone waits for the disk), the scheduler thinks the CPU is idle and
admits more processes, which makes it worse.

The **working set** WS(t, D) is the set of pages used in the last D references.
Example with D = 4 and references t1..t10 = 1 2 1 3 2 4 4 4 4 5:

| Time | Window (last 4) | Working set | Size |
|---|---|---|---|
| t5 | 2 1 3 2 | {1, 2, 3} | 3 |
| t9 | 4 4 4 4 | {4} | 1 |
| t10 | 4 4 4 5 | {4, 5} | 2 |

If the total demand (sum of all working-set sizes) is bigger than the number of
frames, the OS should **suspend** (swap out) a process instead of letting all
of them thrash. **Page-fault frequency (PFF)** is the simpler control: set an
upper and a lower bound on each process's fault rate; above the upper bound
give it more frames, below the lower bound take some away.

### 9. Overcommit and the OOM killer (Linux)
Linux lets processes reserve more memory than exists, because most of it is
never touched (like `lazy` in the lab). `/proc/sys/vm/overcommit_memory`:

| Value | Mode | Effect |
|---|---|---|
| 0 | heuristic (default) | refuses only obviously impossible requests |
| 1 | always | never refuses |
| 2 | strict | total commit limited to `CommitLimit` = swap + RAM x `overcommit_ratio`% (default 50) |

`Committed_AS` in `/proc/meminfo` is the total promised. If the promises are
called in and RAM plus swap run out, the **OOM killer** picks a victim by
`/proc/PID/oom_score` (mostly its RSS plus swap use, adjusted by
`oom_score_adj` from -1000 = never to 1000 = first) and sends it SIGKILL. The
log says `Out of memory: Killed process 4021 (java)`. In a container, hitting
the cgroup's `memory.max` triggers the same, and the exit code is 137
(128 + 9).

### 10. VSZ vs RSS
- **VSZ** (virtual size): all mapped memory, touched or not. Can be huge and
  harmless.
- **RSS** (resident set size): pages in RAM now. Shared pages (libc) are counted
  in every process that maps them, so adding RSS across processes overcounts.
  `/proc/PID/smaps_rollup` gives **PSS** (proportional set size), which splits
  shared pages fairly.

From the lab run: lazy VSZ 220,076 KiB, RSS 9,484 KiB; eager VSZ 220,076 KiB,
RSS 214,200 KiB. Difference in RSS: 204,716 KiB = 199.9 MiB, the 200 MiB eager
touched. Reading fault counters: `/usr/bin/time -v` prints "Major (requiring
I/O) page faults" and "Minor (reclaiming a frame) page faults"; for a running
process `/proc/PID/stat` fields 10 (minflt) and 12 (majflt), or
`ps -o min_flt,maj_flt -p PID`.

### 11. Common mistakes
1. Thinking VSZ is memory used. RSS (or better PSS) is.
2. Calling every page fault an error. Most are normal minor faults.
3. Saying swap makes memory faster. Swap only avoids OOM kills; using it is slow.
4. Believing `malloc` returning non-NULL means the memory exists. With
   overcommit, the OOM killer may strike later, on first touch.
5. Fixing thrashing by adding processes because "the CPU is idle".

### 12. Cheat sheet
```
page fault: trap -> valid? (no: SIGSEGV) -> free frame (or replace) -> zero / cache / disk read
            -> PTE present -> restart instruction
minor = no disk I/O; major = disk read
EAT = (1 - p) x ma + p x fault_time;  200 ns, 8 ms, p = 0.001 -> 8,199.8 ns
COW: fork shares pages read-only; first write copies one page
thrashing: sum of working sets > frames; fix: fewer processes or more RAM
overcommit_memory 0/1/2; OOM killer: highest oom_score, SIGKILL, exit 137
```

## Do it
Open the lab: read `/proc/meminfo` and swap, compare VSZ and RSS of a program
that only maps memory with one that touches it, count minor faults with
`/usr/bin/time -v` and `/proc/PID/stat`, and steer the OOM killer with
`oom_score_adj`.

## Check yourself
Take the quiz: fault handling order, minor vs major, the EAT formula with
faults, copy-on-write, thrashing and the OOM killer.

## Interview angle
Expect "what happens on a page fault" (say all six steps), "VSZ vs RSS", "why
was my container OOM-killed with free memory on the host" (cgroup limit, exit
137), and "what is thrashing and how do you spot it" (`vmstat 1`: high `si`/`so`,
high `wa`, low useful CPU). Back every answer with a command you would run.
