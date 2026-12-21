---
id: os-segmentation-fragmentation
title: Segmentation, fragmentation, buddy and slab allocators
track: os
level: 2
minutes: 45
prerequisites: [os-page-replacement]
skills: [segmentation, segment-table, address-translation, internal-fragmentation, external-fragmentation, compaction, buddy-allocator, slab-allocator]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Segmentation vs paging", "internal vs external fragmentation" and "translate
(2, 53) with this segment table" are fixed questions in campus OS rounds and
in GATE-style written tests. The same ideas live on inside Linux today: the
kernel hands out RAM with a **buddy allocator** and its small objects with a
**slab allocator**, and the error you see when a C program touches bad memory
is still called a **segmentation fault**.

## Picture
![diagram](diagram.d2)

Buddy splitting and merging of a 64 KB block:

![buddy](diagram-buddy.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A long **storeroom shelf** in a college hostel is the
RAM. Each student (a process) keeps things in a few **named boxes**: a box of
books, a box of notes, a snacks box, a stack of plates. The boxes have
different lengths. The **warden's register** has one line per box: where on
the shelf it starts and how long it is. When a student says "give me item 53
from box 2", the warden checks that 53 is inside the box, then counts 53 steps
from the box's start. Over the year, students leave and new ones arrive, and
the shelf gets small **gaps** between boxes that nobody can use.

- segment = one named box (code, global data, heap, stack, a library)
- logical address (s, offset) = "box s, item number offset"
- segment table = the warden's register, one line per box
- base = where the box starts on the shelf (a physical address)
- limit = how long the box is (valid offsets are 0 to limit-1)
- MMU = the warden doing the check and the counting on every access
- trap = the warden refuses and calls the principal (the OS); on Linux the program gets SIGSEGV
- external fragmentation = enough free shelf in total, but only in gaps too small for the new box
- internal fragmentation = you were given a bigger space than you asked for; the rest of it sits empty
- compaction = slide all boxes to one end so the gaps join into one big gap (slow, and the register must be rewritten)
- paging = cut everything into equal small trays; any free tray fits any piece, so no gaps
- buddy allocator = a manager who hands out space only in sizes 4, 8, 16, 32, 64 by cutting a space in half; two halves of the same cut are "buddies" and are glued back when both come back
- slab allocator = a ready rack of identical slots for one kind of thing (like a plate rack): take a slot, return a slot, no measuring

Ways to divide memory:

```
scheme                  pieces                     external frag   internal frag          note
segmentation            variable size, by meaning  YES (gaps)      no                     each segment needs one free run of memory
paging                  fixed size pages (4 KB)    NO              yes, last page only    any free frame fits any page
segmentation + paging   segments made of pages     no              yes, last page         old x86 (protected mode)
buddy system            powers of two              some            yes (rounding up)      Linux page allocator, fast split/merge
slab                    one size per object type   no              very little            Linux kernel objects (task_struct, dentry)
```

🎬 **What the system does, step by step.** The textbook segment table (Galvin).
Memory is 8000 bytes; the OS uses 0-1399.

```
event                             state after it
--------------------------------  ---------------------------------------------------------------
load segment table                0: base 1400 limit 1000 (code)      1: base 6300 limit 400 (global data)
                                  2: base 4300 limit 400  (heap)      3: base 3200 limit 1100 (stack)
                                  4: base 4700 limit 1000 (library)
translate (2, 53)                 2 in table; 53 < 400 ok;  4300 + 53  = 4353
translate (3, 852)                3 in table; 852 < 1100 ok; 3200 + 852 = 4052
translate (1, 399)                399 < 400 ok (last byte); 6300 + 399 = 6699
translate (0, 1222)               1222 >= 1000 -> TRAP (addressing error), program gets SIGSEGV
translate (7, 10)                 segment 7 not in table -> TRAP
free memory now                   holes: 2400-3199 (800 B), 5700-6299 (600 B), 6700-7999 (1300 B)
new process wants a 1500 B segment total free 2700 B, biggest hole 1300 B -> does NOT fit (external fragmentation)
compaction: slide segments down   0 -> 1400-2399, 3 -> 2400-3499, 2 -> 3500-3899, 4 -> 3900-4899,
                                  1 -> 4900-5299. Bases rewritten. One hole: 5300-7999 (2700 B)
place the 1500 B segment          base 5300, limit 1500. Hole left: 6800-7999 (1200 B)
```

The buddy allocator from the lab, 64 KB of memory, smallest block 4 KB:

```
command        state after it (free lists by size)                 who has what
-------------  --------------------------------------------------  ------------------------------
buddy 64 4     64:{0}                                              nobody
alloc A 5      split 64->32+32, 32->16+16, 16->8+8                 A = block 0 (size 8, 3 wasted)
               8:{8} 16:{16} 32:{32}
alloc B 12     16:{16} fits exactly                                B = block 16 (size 16, 4 wasted)
               8:{8} 32:{32}
alloc C 7      8:{8} fits                                          C = block 8 (size 8, 1 wasted)
               32:{32}
alloc D 20     32:{32} fits                                        D = block 32 (size 32, 12 wasted)
               all lists empty                                     internal fragmentation 3+4+1+12 = 20
free A         buddy of 0 (size 8) is 8 = C, in use: no merge      8:{0}
free C         buddy of 8 is 0, free: merge -> 0 size 16;          16:{0}
               buddy of 0 (size 16) is 16 = B, in use: stop
free B         merge 16 with 0 -> 0 size 32; buddy 32 = D in use   32:{0}
free D         merge 32 with 0 -> 0 size 64; whole memory, stop    64:{0}
```

What if you check the limit with `offset > limit` instead of `offset >= limit`?
Then (1, 400) passes and reads byte 6700, one byte past segment 1, which may
belong to another process: a classic off-by-one security bug.

## Learn

### 1. Memory as the programmer sees it: segments

A programmer does not think of a program as "page 0, page 1, page 2". They think
of parts with a meaning: the **code**, the **global variables**, the **heap**
(memory from `malloc` / `new`), the **stack** (local variables and return
addresses), and **libraries** like the math library. **Segmentation** is a
memory scheme that follows exactly this view: each part is a **segment** with
its own number and its own length.

A **logical address** in segmentation has two parts: **(segment number,
offset)**. "Offset 53 inside segment 2" means "the 54th byte of the heap". The
compiler and linker decide which segment each variable goes into.

### 2. The segment table and the translation

Each process has a **segment table** in memory. Each entry holds:
- **base**: the physical address where the segment starts,
- **limit**: the length of the segment in bytes,
- usually also protection bits (read, write, execute) and a valid bit.

Two CPU registers point to it: the **STBR** (segment-table base register: where
the table is) and the **STLR** (segment-table length register: how many
segments this process has). They are saved and restored on a context switch.

The hardware (the MMU) translates every access:
1. Take the segment number s. If s >= STLR (no such segment), trap.
2. Read entry s of the segment table: base and limit.
3. If offset >= limit, trap: "addressing error". On Linux this ends as SIGSEGV.
4. Check the protection bits (a write to the code segment traps too).
5. Physical address = **base + offset**.

### 3. Worked translations (exam style)

Segment table:

| Segment | Meaning | Base | Limit | Valid offsets | Physical range |
|---|---|---|---|---|---|
| 0 | code | 1400 | 1000 | 0-999 | 1400-2399 |
| 1 | global data | 6300 | 400 | 0-399 | 6300-6699 |
| 2 | heap | 4300 | 400 | 0-399 | 4300-4699 |
| 3 | stack | 3200 | 1100 | 0-1099 | 3200-4299 |
| 4 | library | 4700 | 1000 | 0-999 | 4700-5699 |

| Logical (s, offset) | Check | Result |
|---|---|---|
| (2, 53) | 53 < 400 | 4300 + 53 = **4353** |
| (3, 852) | 852 < 1100 | 3200 + 852 = **4052** |
| (0, 0) | 0 < 1000 | 1400 + 0 = **1400** |
| (1, 399) | 399 < 400 | 6300 + 399 = **6699** |
| (1, 400) | 400 >= 400 | **TRAP** (one past the end) |
| (0, 1222) | 1222 >= 1000 | **TRAP** |
| (4, 999) | 999 < 1000 | 4700 + 999 = **5699** |
| (7, 10) | no segment 7 | **TRAP** |

### 4. Segmentation vs paging

| | Segmentation | Paging |
|---|---|---|
| Piece size | variable, set by the program | fixed (4 KB on x86-64) |
| Who sees it | programmer and compiler (logical units) | invisible to the programmer |
| Address | (segment, offset) | one number, split by hardware into (page, offset) |
| Table entry | base + limit | frame number (+ bits) |
| External fragmentation | yes | no |
| Internal fragmentation | no | yes, in the last page |
| Sharing and protection | natural per segment (share the code segment) | per page |
| Allocation | find a hole big enough (first, best, worst fit) | take any free frame |

### 5. Segmentation with paging, and what x86 does today

Old 32-bit x86 (protected mode) used **both**: a logical address (selector,
offset) went through a segment descriptor in the GDT or LDT (descriptor tables)
to make a **linear address**, and that linear address then went through the
page tables to a physical address. Even older 16-bit **real mode** computed
physical = segment x 16 + offset.

In **x86-64 long mode** (every 64-bit PC and server today), segmentation is
almost switched off: the bases of CS, DS, ES and SS are treated as 0 and their
limits are ignored. The address space is **flat**, and protection is done by
paging. Two segment registers still matter: **FS** and **GS** keep a usable
base. Linux uses **FS** in user space for **thread-local storage** (each thread's
own copy of variables such as `errno`) and **GS** inside the kernel for
**per-CPU data**. The "text, data, heap, stack" regions you see in
`/proc/PID/maps` are **VMAs** (virtual memory areas) inside one paged address
space, not hardware segments. The name "segmentation fault" stayed from the old
days: today it means "you touched an address with no valid mapping or the wrong
permission".

### 6. Internal vs external fragmentation, with numbers

**Internal fragmentation** is wasted space **inside** a block you were given.
Pages are 4096 bytes and a process needs 72,766 bytes:
1. 72,766 / 4096 = 17 full pages (69,632 bytes) and 3,134 bytes left over.
2. So it gets 18 pages = 73,728 bytes.
3. Waste = 4096 - 3134 = **962 bytes** in the last page.
On average the waste is half a page per process (per memory region, to be exact).

**External fragmentation** is free space **between** blocks, split into holes
too small to use. In the trace: holes of 800, 600 and 1300 bytes = 2700 bytes
free, yet a 1500-byte segment does not fit. Statistics for first fit (the
**50-percent rule**): for N allocated blocks, about 0.5 N more blocks are lost to
fragmentation, so up to **one third** of memory may be unusable.

**Fixes for external fragmentation:**
1. **Compaction**: move all used blocks to one end so the holes join. Possible
   only if addresses are translated at run time (base registers), because every
   moved segment needs a new base. Expensive: it copies memory and stops the
   processes while it runs.
2. **Paging**: make every piece the same size. Then any free frame fits any page,
   so there is no external fragmentation at all. This is the main reason paging
   won.

### 7. The buddy system (Linux page allocator)

The buddy allocator gives out blocks whose sizes are powers of two. To serve a
request:
1. Round the size up to the next power of two, b (at least the minimum block).
2. Find the smallest free block of size >= b.
3. While it is bigger than b, **split** it into two halves (two **buddies**),
   keep the left one, put the right one on the free list of its size.

To free a block of size s at address a:
1. Its buddy is at **a XOR s** (a block of size s at address 8 has its buddy at
   8 XOR 8 = 0; the block at 16 has its buddy at 16 XOR 16 = 0 for size 16, but
   16 XOR 8 = 24 for size 8).
2. If the buddy is free and the same size, **merge** them into one block of size
   2s at the lower address, and repeat one level up.

The trace above shows a full round. Strengths: splitting and merging are fast
(a few bit operations). Weakness: rounding up wastes space (a 33 KB request
takes 64 KB) and free blocks that are not buddies can never merge, so some
external fragmentation stays (the lab has a case where 32 KB are free but no
32 KB block exists).

Linux manages physical page frames this way: **order 0** = 1 page (4 KB) up to
**order 10** = 1024 pages (4 MB) by default on x86-64. `/proc/buddyinfo` shows
how many free blocks of each order every memory zone has, one column per order:

```
$ cat /proc/buddyinfo
Node 0, zone   Normal    695    620    630    660    577    570    234     73     23      5    357
```

Few blocks in the high orders means memory is fragmented, and large contiguous
allocations (huge pages) may fail even with plenty of free RAM.

### 8. The slab allocator (kernel objects)

The kernel creates and frees the same small structures all the time: a
`task_struct` for every process, a `dentry` for every looked-up name, an inode
for every file. Asking the buddy allocator for a whole 4 KB page each time would
waste memory. A **slab allocator** keeps a **cache** per object type. Each cache
owns **slabs**: one or more pages cut into equal slots. A slab is **full**,
**partial** or **empty**. Allocation takes a free slot from a partial slab
(fast, no searching, almost no waste); freeing returns the slot, and the memory
can stay initialised for the next object. Since kernel 6.8, **SLUB** is the only
slab allocator left in Linux. Real lines from `/proc/slabinfo`:

```
# name          <active_objs> <num_objs> <objsize> <objperslab> <pagesperslab>
task_struct          237    290   6016    5    8
dentry             87946  90657    192   21    1
kmalloc-64          2168   2432     64   64    1
```

So on this kernel (6.18) one `task_struct` is 6016 bytes and 5 of them fit in a slab of 8 pages. The size depends on the kernel version and build options.
`slabtop` shows the same data live. `kmalloc()` uses general caches of fixed
sizes (kmalloc-64, kmalloc-128, ...), which is again a kind of rounding up.

### 9. Common mistakes and cheat sheet

- Using `>` instead of `>=` in the limit check: offset == limit is already outside.
- Adding the offset to the limit instead of the base.
- Saying paging has no fragmentation. It has no **external** fragmentation; it still has internal.
- Saying x86-64 Linux uses segmentation for protection. It is flat; paging protects; FS/GS are for TLS and per-CPU data.
- Merging a freed block with any free neighbour in the buddy system. Only its own buddy (a XOR s) counts.

```
physical = base + offset            valid only if offset < limit (else trap)
internal frag (paging)              page size - (size mod page size), if size mod page size != 0
50-percent rule (first fit)         N blocks used -> about 0.5 N lost -> up to 1/3 unusable
buddy of block (addr a, size s)     a XOR s
Linux buddy orders                  0..10  = 4 KB .. 4 MB      /proc/buddyinfo
slab                                one cache per object type  /proc/slabinfo, slabtop, SLUB
```

## Do it
Open the lab: a C++ program that translates (segment, offset) pairs through a
segment table, with traps, and a buddy allocator simulator that allocates,
splits, frees, merges and prints its free lists and the internal fragmentation.
Ten tests check every edge: the last valid byte, unknown segments, rounding to
the minimum block, lowest-address tie-breaks and a failed allocation caused by
fragmentation.

## Check yourself
Take the quiz: translations with traps, segmentation vs paging, the two kinds of
fragmentation, buddy addresses and the slab allocator.

## Interview angle
Expect a written translation question with a segment table, "internal vs
external fragmentation with an example", "how does paging remove external
fragmentation" and "does Linux use segmentation?" (flat on x86-64, FS/GS for
thread-local storage). Senior or kernel-curious interviewers ask how the kernel
allocates memory: buddy for pages, slab (SLUB) for objects, and what
`/proc/buddyinfo` tells you about fragmentation.
