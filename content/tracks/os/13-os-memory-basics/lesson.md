---
id: os-memory-basics
title: Memory basics, address binding and contiguous allocation
track: os
level: 1
minutes: 45
prerequisites: [os-deadlocks]
skills: [memory-hierarchy, logical-physical-address, mmu, address-binding, base-limit-registers, swapping, contiguous-allocation, first-best-worst-fit, fragmentation, compaction]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every program you run needs a piece of RAM, and many programs share the same
RAM at the same time. The operating system must decide where each program
sits, stop one program from reading another's memory, and avoid wasting space.
Campus placement tests and GATE-style interviews love this topic: "logical vs
physical address", "what does the MMU do", and "place these processes with
first fit, best fit and worst fit" are asked again and again. It is also the
base for paging and virtual memory in the next two lessons.

## Picture
![diagram](diagram.d2)

The textbook fit question, with the four requests placed by each policy:

![fits](diagram-fits.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** RAM is the **long bench in the hostel mess hall**.
Seats are numbered 0, 1, 2 ... from the door. A group of friends (a program)
wants to eat and must sit **together, side by side** (contiguous). Some
stretches are already taken by the staff (the OS) and by other groups. The
empty stretches are **gaps**. The **mess manager** (the OS) decides which gap
each new group gets. Inside a group, friends only know "I am friend number 3
of my group". A **warden at the bench** (the MMU) turns that into a real seat:
"your group starts at seat 300040, so friend 3 sits at 300043", and stops
anyone who claims a friend number bigger than the group.

- RAM = the long bench (one long row of numbered seats = bytes)
- process = a group of friends who must sit together
- hole = an empty stretch of bench
- logical address = "I am friend number 3 of my group" (what the program uses)
- physical address = the real seat number on the bench (what the RAM chip sees)
- MMU (memory management unit) = the warden who converts friend number to seat number, on every single access
- base (relocation) register = the seat where this group starts
- limit register = how many seats this group owns
- trap = the warden blows a whistle and the manager throws the offender out (segmentation fault)
- first fit = walk from the door, take the first gap that is big enough
- best fit = look at all gaps, take the tightest one that still fits
- worst fit = take the biggest gap, hoping the leftover is still useful
- next fit = like first fit, but start walking from where the last group sat
- external fragmentation = 959 empty seats in total, but scattered, so a group of 426 cannot sit together
- internal fragmentation = the manager gives a group of 7 a fixed table of 10; 3 seats wasted inside the table
- compaction = asking every group to slide toward the door so all the gaps join into one
- swapping = sending a whole group out to the corridor (disk) and calling them back later

The placement policies:

```
policy      plain meaning                               consequence
first fit   first hole from address 0 that is big enough  fast (stops early); small holes pile up at the low end
best fit    smallest hole that is big enough               must scan all holes; leaves tiny useless slivers
worst fit   largest hole                                   must scan all holes; big holes disappear quickly
next fit    first fit, but resume from the last placement  spreads blocks out; often a little worse than first fit
compaction  slide all blocks together, one big hole        fixes external fragmentation; costs a big copy,
                                                           needs execution-time binding (MMU)
```

🎬 **What the system does, step by step.** Memory is 2300 KB. Holes (free
stretches) are 100, 500, 200, 300 and 600 KB at addresses 200, 400, 1000,
1300 and 1700. Requests arrive in order: A 212 KB, B 417 KB, C 112 KB, D 426
KB. Policy: **first fit**. Holes are written as start(size).

```
event                         holes after it (address order)                       result
----------------------------  ---------------------------------------------------  -----------------
start                         200(100) 400(500) 1000(200) 1300(300) 1700(600)       total free 1700
A 212: 100 too small, 500 ok  200(100) 612(288) 1000(200) 1300(300) 1700(600)       A at 400-611
B 417: 100,288,200,300 small  200(100) 612(288) 1000(200) 1300(300) 2117(183)       B at 1700-2116
       600 ok
C 112: 100 small, 288 ok      200(100) 724(176) 1000(200) 1300(300) 2117(183)       C at 612-723
D 426: 100,176,200,300,183    no change                                             D FAILS: free 959,
       all too small                                                                largest hole 300
compaction (slide all down)   one hole of 959 KB at the top of memory              D 426 now fits

Address check for block A (base 400, limit 212), done by the MMU on every access:
A uses logical 0       0 < 212 yes  -> physical 400 + 0   = 400
A uses logical 211     211 < 212 yes -> physical 400 + 211 = 611   (last byte of A)
A uses logical 212     212 < 212 NO  -> trap to the OS: addressing error, A is killed
```

What if you forget the limit check and only add the base? Logical 212 becomes
physical 612, which is C's first byte, so A silently overwrites C's data.

## Learn

### 1. The memory hierarchy: fast and small at the top
The CPU can only work on data in its **registers**. Everything else must be
brought closer, level by level. Numbers below are rough, for a modern desktop CPU.

| Level | Typical size | Rough access time | Who manages it |
|---|---|---|---|
| Registers | about 16 to 32 registers of 8 bytes | under 1 ns (one clock cycle) | compiler |
| L1 cache | 32 to 64 KB per core | about 1 ns | hardware |
| L2 cache | 0.5 to 2 MB per core | about 3 to 5 ns | hardware |
| L3 cache | 8 to 64 MB shared | about 10 to 20 ns | hardware |
| RAM (main memory) | 8 to 512 GB | about 60 to 100 ns | operating system |
| NVMe SSD | 0.5 to 8 TB | about 10,000 to 100,000 ns | operating system (files, swap) |
| Hard disk | 1 to 20 TB | about 5,000,000 ns (5 ms) | operating system |

Each step down is roughly 10 to 1000 times slower but much bigger and cheaper.
The OS manages RAM and disk; this lesson is about RAM.

### 2. Logical address, physical address and the MMU
1. The program is compiled as if it owns memory starting at 0. The addresses
   the CPU generates while running it are **logical** (also called virtual)
   addresses.
2. The real position of a byte in the RAM chips is its **physical** address.
3. The **MMU** (memory management unit) is hardware inside the CPU. On every
   load and store it converts logical to physical. The program never sees
   physical addresses.

The set of all logical addresses of a program is its **logical address
space**; the matching physical addresses are its **physical address space**.

### 3. Address binding: when is the real address decided?
**Binding** means fixing which physical address a name like `marks[0]` will use.

| When | How | Can the program move later? | Example |
|---|---|---|---|
| Compile time | compiler writes absolute addresses; must know where the program will load | no, recompile | MS-DOS `.COM` files |
| Load time | compiler makes relocatable code; the loader adds the start address when loading | no, reload | early batch systems |
| Execution time | addresses stay logical; the MMU adds the base on every access | yes, just change the base | every modern OS |

Logical and physical addresses are the same in the first two schemes. They
differ only with execution-time binding, which is why swapping and compaction
need it.

### 4. Base and limit registers: protection with two numbers
The simplest MMU has two registers, loaded by the OS at every context switch:
**base** (also called the relocation register) and **limit**. Galvin's example:
base = 300040, limit = 120900, so the process owns physical 300040 to 420939.

On every access with logical address L:
1. If L >= limit: trap to the OS ("addressing error"); Linux would send SIGSEGV.
2. Else physical = base + L.

| Logical L | L < 120900? | Physical | Result |
|---|---|---|---|
| 0 | yes | 300040 | ok, first byte |
| 5000 | yes | 305040 | ok |
| 120899 | yes | 420939 | ok, last byte |
| 120900 | no | none | trap |
| 250000 | no | none | trap |

Some books draw the check on the physical address instead: legal if
base <= P < base + limit. Same protection, written another way. Only the
kernel (in kernel mode) may load base and limit; a user program trying it
causes a trap.

### 5. Swapping
**Swapping** moves a whole process out of RAM to a **backing store** (a fast
disk area) and back later, so more processes can run than fit. Cost example:
a 100 MB process, disk speed 50 MB/s: 2 s to swap out plus 2 s to swap in = 4 s,
far too slow for every switch. Modern Linux does not swap whole processes. It
moves single **pages** (lesson 15). Phones do not swap to flash storage in the
classic way: Android compresses pages in RAM (zram), iOS compresses memory,
and both kill background apps when memory runs low.

### 6. Contiguous allocation: fixed and variable partitions
In **contiguous allocation** each process gets one unbroken block of RAM.

1. **Fixed partitions**: RAM is cut into blocks of fixed size at boot, one
   process per block. A 70 KB process in a 100 KB partition wastes 30 KB
   **inside** the partition: **internal fragmentation**.
2. **Variable partitions**: each process gets exactly what it asks for. Free
   space becomes a set of **holes**. When a process exits, its block becomes
   a hole and is merged with neighbouring holes (**coalescing**).

### 7. First, best, worst and next fit: the worked exam answer
Holes in address order: 100, 500, 200, 300, 600 KB. Requests in order: 212,
417, 112, 426 KB. Each line shows the hole chosen and the leftover.

| Request | First fit | Best fit | Worst fit |
|---|---|---|---|
| 212 | 500 (leaves 288) | 300 (leaves 88) | 600 (leaves 388) |
| 417 | 600 (leaves 183) | 500 (leaves 83) | 500 (leaves 83) |
| 112 | 288 (leaves 176) | 200 (leaves 88) | 388 (leaves 276) |
| 426 | must wait | 600 (leaves 174) | must wait |
| Holes left | 100, 176, 200, 300, 183 | 100, 83, 88, 88, 174 | 100, 83, 200, 300, 276 |

Next fit on the same input: 212 into 500 (rover now at the 288 leftover), 417
skips 288, 200, 300 and takes 600, 112 takes the 183 leftover, 426 scans the
71 KB leftover and then wraps round 100, 288, 200 and 300: must wait.

Here best fit is the only one that placed all four. That is this input, not a
law: simulations (Galvin) show first fit and best fit are both better than
worst fit in storage use, and first fit is usually faster.

### 8. Fragmentation and compaction
- **External fragmentation**: enough total free memory, but not in one piece.
  First fit above has 959 KB free and still cannot place 426 KB because the
  largest hole is 300 KB.
- **Internal fragmentation**: memory given to a process but not used by it,
  because blocks come in fixed sizes. Galvin's example: a hole of 18,464 bytes
  and a request of 18,462 bytes; tracking a 2-byte hole costs more than it
  saves, so the whole 18,464 is given and 2 bytes are wasted inside.
- **50-percent rule**: for first fit, with N allocated blocks about 0.5 N more
  blocks are lost to fragmentation, so up to one third of memory may be unusable.
- **Compaction**: move all blocks together so the holes join into one. In the
  first fit trace this gives one 959 KB hole and D fits. It needs
  execution-time binding (just change each base register) and is expensive:
  every moved byte is copied.

The real cures are **paging** (lesson 14) and **segmentation** (lesson 17),
which let a process live in many separate pieces.

### 9. Where real Linux differs
Linux gives processes paged virtual memory, never one contiguous physical
block. The same fit problems still exist one level down: the kernel's **buddy
allocator** hands out physical pages in blocks of 1, 2, 4 ... 1024 pages
(`cat /proc/buddyinfo` shows free blocks of each size), and it can **compact**
memory to build big contiguous blocks for huge pages. `malloc` inside your
program also manages holes in the heap.

### 10. Common mistakes
1. Saying "best fit always wins". It depends on the input; worst fit is
   usually the worst.
2. Forgetting that a request equal to the hole size uses the hole completely.
3. Calling leftover slivers "internal" fragmentation. Gaps between blocks are
   external; waste inside a given block is internal.
4. Checking L <= limit instead of L < limit (off by one: logical 120900 is illegal).
5. Saying compaction works with compile-time or load-time binding. It does not.

### 11. Cheat sheet
```
physical = base + logical          only if logical < limit, else trap
first fit = first big-enough hole  best = smallest big-enough  worst = largest
external fragmentation: free total >= request > largest hole
internal fragmentation: allocated block size - size actually needed
compaction needs execution-time binding; paging removes external fragmentation
```

## Do it
Open the lab: build a memory allocator in C++ that places blocks with first,
best or worst fit, frees and merges holes, and prints the memory map. The three
textbook runs above are tests in the lab.

## Check yourself
Take the quiz: hierarchy order, binding times, a base and limit check, a fit
placement, and the two kinds of fragmentation.

## Interview angle
Expect "logical vs physical address", "what does the MMU do", "internal vs
external fragmentation", and a placement question with numbers. Write the hole
list after every request, as in the trace, and state the tie rule you use. A
strong answer ends with "paging removes external fragmentation, at the cost of
some internal fragmentation in the last page".
