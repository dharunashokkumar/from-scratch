---
id: os-paging
title: Paging, page tables and the TLB
track: os
level: 1
minutes: 50
prerequisites: [os-memory-basics]
skills: [paging, page-table, address-translation, page-table-entry, tlb, effective-access-time, multi-level-page-table, inverted-page-table]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every memory access your program makes goes through paging: every variable
read, every function call, every array index. Paging is how Linux, Windows,
macOS, Android and iOS give each process its own private memory without
needing one big contiguous block. Interviews and GATE-style tests ask for the
bit split of an address, a full translation in hex, the page table size, and
the effective access time with a TLB. These are pure arithmetic once you know
the steps, so they are easy marks if you practise them.

## Picture
![diagram](diagram.d2)

x86-64 four-level page table walk for the address 0x401abc:

![four-level walk](diagram-multilevel.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Your college library has one huge shelf with
**numbered slots**, all exactly the same size. Your lecture notes (a program)
are cut into **booklets** of the same size, so each booklet fits exactly one
slot. The booklets can sit in **any free slots**, not side by side. At the desk
the librarian keeps a **register book**: one line per booklet, "booklet 1 is in
slot 9, booklet 3 is in slot 2". You ask for "booklet 1, line 564"; she reads
line 1 of the register, walks to slot 9, and opens line 564. Opening the big
register every time is slow, so she keeps a **sticky note** on her desk with
the last two lookups she did.

- page = one booklet of your program (fixed size, for example 4096 bytes)
- frame = one slot on the shelf (same size as a page, a piece of physical RAM)
- page table = the register book: page number -> frame number, one per process
- logical address = "booklet 1, line 564" = (page number, offset)
- offset = the line inside the booklet; it is copied unchanged
- physical address = "slot 9, line 564" = frame * page size + offset
- valid / present bit = a tick in the register: "this booklet is on the shelf now"
- page fault = the tick is missing: the booklet is in the cupboard at home (disk), go fetch it (lesson 15)
- segfault = asking for booklet 7 when your notes have only 4 booklets
- page-table length register (PTLR) = the number of lines in your register; checked first
- TLB (translation lookaside buffer) = the sticky note: a tiny, very fast cache of recent page -> frame lookups
- TLB hit = the answer is on the sticky note; TLB miss = open the register (one extra memory read)
- multi-level page table = a register of registers: a small master book says which register covers booklets 0-1023
- inverted page table = one register for the whole shelf: "slot 9 holds booklet 1 of Ravi's notes"

The kinds of page table:

```
kind              plain meaning                                consequence
single-level      one array: entry i = frame of page i          simple; 32-bit, 4 KB pages: 4 MB per process
two-level         outer table points to inner tables            only the used parts exist; 1 extra read on a miss
four-level        x86-64: 9+9+9+9 index bits, 12 offset bits     covers 48-bit addresses; 4 reads per TLB miss
                  (five-level, 57-bit, on newer CPUs)
hashed            hash(page) -> chain of (page, frame) entries   good for sparse 64-bit spaces; chain walk
inverted          one entry per physical frame: (pid, page)      tiny table; slow search, hard to share memory
```

🎬 **What the system does, step by step.** Page size 4096 bytes (0x1000), so
the offset is the low 12 bits (the last 3 hex digits). Page table of process
Ravi: page 0 -> frame 5, page 1 -> frame 9, page 2 -> invalid, page 3 -> frame
2, length 4. The TLB holds 2 entries and replaces the oldest one. Memory reads
are counted (one read for a page table entry, one for the data).

```
access (logical)    page, offset     TLB before      what happens                          TLB after       reads
------------------  ---------------  --------------  ------------------------------------  --------------  -----
0x1234 (4660)       1, 0x234 (564)   empty           miss; PTE[1] = frame 9, valid         {1->9}          2
                                                     physical 0x9234 (37428)
0x1ff0              1, 0xff0         {1->9}          HIT; physical 0x9ff0                   {1->9}          1
0x0010              0, 0x010         {1->9}          miss; PTE[0] = frame 5; phys 0x5010    {1->9, 0->5}    2
0x3abc              3, 0xabc         {1->9, 0->5}    miss; PTE[3] = frame 2; phys 0x2abc    {0->5, 3->2}    2
                                                     TLB full: oldest entry 1->9 removed
0x1000              1, 0x000         {0->5, 3->2}    miss (1->9 was removed); PTE[1] = 9    {3->2, 1->9}    2
                                                     phys 0x9000; oldest 0->5 removed
0x2003 (8195)       2, 0x003         {3->2, 1->9}    miss; PTE[2] invalid -> PAGE FAULT     {3->2, 1->9}    1
                                                     trap, the OS takes over (lesson 15)
0x4e20 (20000)      4, 0xe20         {3->2, 1->9}    4 >= PTLR 4 -> SEGFAULT, no table     {3->2, 1->9}    0
                                                     read at all
totals              7 accesses       1 TLB hit in 7 accesses                                                10 reads
```

What if you add the offset to the page number instead of the frame number?
For 0x1234 you would get 0x1234 again (logical = physical), which reads frame
1, memory that may belong to another process, not Ravi's data in frame 9.

## Learn

### 1. Why paging?
Contiguous allocation (lesson 13) suffers from external fragmentation: free
memory in pieces that no process can use. Paging fixes it by cutting both sides
into equal pieces:
1. Physical memory is split into **frames** of a fixed size (on Linux x86-64,
   4096 bytes; check with `getconf PAGESIZE`).
2. A process's logical memory is split into **pages** of the same size.
3. Any page can go into any free frame. A **page table** per process records
   page -> frame.

Since any free frame fits any page, there is **no external fragmentation**.

### 2. Splitting a logical address
If the page size is 2^n bytes and the logical address has m bits:
- the low **n** bits are the **offset** d
- the high **m - n** bits are the **page number** p

Example: 32-bit addresses, 4 KB pages. 4 KB = 4096 = 2^12, so offset = 12 bits,
page number = 32 - 12 = **20 bits**. The process can have 2^20 = 1,048,576 pages.

In decimal: p = address / page size (integer division), d = address % page size.
In hex with 4 KB pages: the last 3 hex digits are the offset (3 x 4 = 12 bits).

### 3. Worked translations
**Galvin's tiny example** (page size 4 bytes, physical memory 32 bytes = 8
frames, page table 0->5, 1->6, 2->1, 3->2):

| Logical | p = L / 4 | d = L % 4 | frame | Physical = f x 4 + d |
|---|---|---|---|---|
| 0 | 0 | 0 | 5 | 20 |
| 3 | 0 | 3 | 5 | 23 |
| 4 | 1 | 0 | 6 | 24 |
| 13 | 3 | 1 | 2 | 9 |

**4 KB pages in hex** (table 0->5, 1->9, 2->invalid, 3->2):
1. 0x1234: p = 0x1, d = 0x234. Frame 9. Physical = 0x9 followed by 0x234 = **0x9234**.
   Check in decimal: 4660 / 4096 = 1 rem 564; 9 x 4096 + 564 = 37428 = 0x9234.
2. 0x3abc: p = 3, d = 0xabc, frame 2 -> **0x2abc**.
3. 0x2003: p = 2, entry invalid -> **page fault**.
4. 20000 = 0x4e20: p = 4, but the table has only 4 entries (0 to 3) -> **segfault**.

### 4. What is inside a page table entry (PTE)
| Bit | Meaning | Who sets it |
|---|---|---|
| frame number | where the page lives in RAM | OS |
| valid / present (x86: P, bit 0) | 1 = page is in RAM; 0 = fault on access | OS |
| read/write (x86: R/W, bit 1) | 0 = read-only; a write traps | OS |
| user/supervisor (x86: U/S, bit 2) | 0 = only the kernel may touch it | OS |
| accessed (x86: A, bit 5) | page was read or written recently | hardware sets, OS clears |
| dirty (x86: D, bit 6) | page was written since it was loaded | hardware sets |
| no-execute (x86: NX, bit 63) | code may not run from this page | OS |

The dirty bit saves disk writes later (a clean page need not be written back),
and the accessed bit drives page replacement (lesson 16).

### 5. How big is the page table?
Size = number of pages x bytes per entry.
1. 32-bit, 4 KB pages, 4-byte entries: 2^20 x 4 = 2^22 bytes = **4 MB per process**.
2. 64-bit with one level, 4 KB pages, 8-byte entries: 2^52 x 8 = 2^55 bytes =
   32 PB. Impossible, so 64-bit systems use multi-level tables.

### 6. The TLB and effective access time (EAT)
Without help every access costs two memory reads: the PTE, then the data. The
**TLB** is a small, fast associative cache inside the CPU (tens to a few
thousand entries) of recent page -> frame pairs.

Let t = TLB lookup time, m = memory access time, h = TLB hit ratio:

```
EAT = h x (t + m) + (1 - h) x (t + 2m)
```

Worked, t = 20 ns, m = 100 ns:
1. h = 0.80: 0.80 x 120 + 0.20 x 220 = 96 + 44 = **140 ns** (40% slower than 100 ns).
2. h = 0.98: 0.98 x 120 + 0.02 x 220 = 117.6 + 4.4 = **122 ns**.

Recent Galvin editions ignore the TLB time (t = 0): m = 10 ns, h = 0.80 gives
0.80 x 10 + 0.20 x 20 = **12 ns**; h = 0.99 gives **10.1 ns**. Read the question
to see which form it wants.

On a context switch the TLB entries belong to the old process. Either the TLB
is flushed, or each entry carries an **ASID** (address-space identifier; Intel
calls it PCID) so entries of different processes can live together.

### 7. Multi-level page tables
Page the page table itself, so unused parts need no table at all.

**Two-level, 32-bit** (Galvin): 10 bits outer index p1, 10 bits inner index p2,
12 bits offset. Address 0x00403004: p1 = 0x00403004 >> 22 = 1,
p2 = (0x00403004 >> 12) & 0x3ff = 3, d = 0x004 = 4.

**x86-64, four levels**, 48-bit addresses: 9 + 9 + 9 + 9 index bits + 12 offset
bits. Each table has 2^9 = 512 entries of 8 bytes = 4096 bytes, exactly one page.
Intel names the levels PML4, PDPT, PD and PT (Linux: PGD, PUD, PMD, PTE).
Address 0x401abc: indices 0, 0, 2, 1 and offset 0xabc.

Cost: a TLB miss now needs 4 table reads plus the data read (ignoring the
CPU's caches of upper-level entries). With t = 20, m = 100, h = 0.98:
EAT = 0.98 x 120 + 0.02 x (20 + 5 x 100) = 117.6 + 10.4 = **128 ns**.
Newer Intel and AMD CPUs support **five-level** paging (57-bit addresses).

### 8. Hashed and inverted page tables
- **Hashed**: hash the page number into a table of chains holding (page, frame).
  Good for sparse 64-bit address spaces.
- **Inverted**: one entry per physical frame, holding (process id, page). Tiny
  table (size depends on RAM, not on processes), but a lookup must search it
  (helped by hashing), and sharing one frame between two processes is awkward.
  Galvin names the 64-bit UltraSPARC and PowerPC as users.

### 9. Internal fragmentation in paging
The last page of a process is rarely full. Galvin: 72,766 bytes with 2,048-byte
pages = 35 full pages + 1,086 bytes, so 36 frames; 2,048 - 1,086 = **962 bytes**
wasted. Average waste is half a page per process. Bigger pages mean smaller
tables and fewer TLB misses but more internal fragmentation. Linux offers
**huge pages** (2 MB and 1 GB on x86-64) for big databases and VMs.

### 10. Common mistakes
1. Mixing KB = 1000 and KiB = 1024. In paging questions 4 KB means 4096.
2. Physical = frame x page size + offset, not page x page size + offset.
3. Forgetting the segfault check (page >= table length) before reading the entry.
4. Writing EAT for a miss as t + m (it is t + 2m with one level).
5. Saying paging has no fragmentation at all: it has internal fragmentation.

### 11. Cheat sheet
```
offset bits = log2(page size)        page bits = address bits - offset bits
p = L / P, d = L % P                 physical = frame x P + d
table size = 2^(page bits) x entry size
EAT = h(t + m) + (1 - h)(t + 2m)     k-level table: miss = t + (k + 1)m
x86-64: 4 levels x 9 bits + 12 = 48 bits; 512 entries x 8 B = 4 KB per table
```

## Do it
Open the lab: write the address translator in C++ (page number, offset, frame,
page fault, segfault), the bits calculator for table sizes, and the EAT
formula. The traces above are tests.

## Check yourself
Take the quiz: bit splits, a hex translation, table size, EAT, and what each
PTE bit does.

## Interview angle
Expect "how does a virtual address become a physical one", "what is a TLB and
why does it matter", "why multi-level page tables", and number questions. Say
the steps in order: split, check length, read the entry, check valid and
protection bits, frame x page size + offset, and mention the TLB first.
