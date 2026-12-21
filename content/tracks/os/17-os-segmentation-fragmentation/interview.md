### Q: Translate these logical addresses with the segment table below, and explain each step.
**Mode:** no-ai

Segment table: 0 (base 219, limit 600), 1 (2300, 14), 2 (90, 100),
3 (1327, 580), 4 (1952, 96). Addresses: (0, 430), (1, 10), (2, 500), (3, 400), (4, 112).

For each address the MMU checks the segment exists, then `offset < limit`, then
adds the base:

| Logical | Check | Physical |
|---|---|---|
| (0, 430) | 430 < 600 | 219 + 430 = **649** |
| (1, 10) | 10 < 14 | 2300 + 10 = **2310** |
| (2, 500) | 500 >= 100 | **trap** (addressing error) |
| (3, 400) | 400 < 580 | 1327 + 400 = **1727** |
| (4, 112) | 112 >= 96 | **trap** |

Say out loud that the limit is a length, so the last valid offset is limit - 1,
and that the trap goes to the OS, which normally ends the process (SIGSEGV on
Linux).

**Follow-ups:**
- Where are the segment table's location and size kept? (In the STBR and STLR registers, saved and restored at every context switch.)
- How can two processes share a library with segmentation? (Both segment tables point their library segment at the same base, usually marked read-only and execute.)

### Q: What is the difference between internal and external fragmentation? Give an example of each and a fix.
**Mode:** no-ai

- **Internal**: wasted space inside an allocated block, because the block is
  bigger than the request. Example: 4 KB pages, a 72,766-byte process gets 18
  pages and wastes 962 bytes in the last one. A buddy allocator turning a 33 KB
  request into 64 KB wastes 31 KB. Fix: smaller units (smaller pages, slab
  caches for small objects), at the cost of bigger tables.
- **External**: free memory split into holes between allocations, none big
  enough. Example: holes of 800, 600 and 1300 bytes (2700 free) but a 1500-byte
  segment does not fit. First fit loses about 0.5 N blocks for N allocated (the
  50-percent rule). Fixes: compaction (needs run-time relocation, costly) or
  paging (fixed-size frames, any frame fits any page).

**Follow-ups:**
- Which of first fit, best fit and worst fit is best? (First and best fit beat worst fit in time and space use; first fit is usually fastest. Best fit leaves the tiniest, often useless, holes.)
- Does malloc suffer from fragmentation? (Yes, inside the heap: allocators like glibc's ptmalloc or jemalloc use size classes and arenas to limit it.)

### Q: Segmentation vs paging. Which one does Linux on x86-64 use?
**Mode:** no-ai

Segmentation splits memory into variable-size logical units (code, data, heap,
stack) and translates (segment, offset) with base + limit; it matches how
programmers think and makes sharing and protection per unit easy, but suffers
from external fragmentation. Paging splits memory into fixed-size pages and
frames; it is invisible to the programmer, has no external fragmentation and
only a little internal fragmentation.

Linux on x86-64 uses **paging only**, with a flat address space: in long mode
the CS, DS, ES and SS bases are 0 and limits are ignored. FS and GS keep a base:
FS for thread-local storage in user space, GS for per-CPU data in the kernel.
32-bit x86 used segmentation and then paging (logical -> linear -> physical).
The "segments" in `/proc/PID/maps` (text, heap, stack) are virtual memory areas
in a paged address space.

**Follow-ups:**
- Why is a crash still called a "segmentation fault"? (Historical name; today it means an access to an unmapped address or with the wrong permission, reported as SIGSEGV.)
- What was real mode addressing? (16-bit: physical = segment x 16 + offset, giving 1 MB.)

### Q: Explain the buddy system. Allocate 5, 12, 7 and 20 KB from 64 KB, then free them all.
**Mode:** no-ai

Sizes are powers of two. Round each request up, take the smallest free block
that fits, split it in halves until it is the right size; on free, merge a block
with its buddy (address XOR size) while the buddy is free.

1. A 5 -> 8 KB: split 64 -> 32+32, 32 -> 16+16, 16 -> 8+8. A = 0. Free: 8@8, 16@16, 32@32.
2. B 12 -> 16 KB: B = 16. C 7 -> 8 KB: C = 8. D 20 -> 32 KB: D = 32. Nothing free.
   Internal fragmentation 3 + 4 + 1 + 12 = 20 KB.
3. Free A: buddy 8 (C) is used, no merge. Free C: merges with 0 into 16@0; buddy 16 (B) used.
4. Free B: 16@0 + 16@16 = 32@0. Free D: 32@0 + 32@32 = 64@0. Back to one block.

Linux uses this for physical pages: orders 0 to 10 (4 KB to 4 MB), visible in
`/proc/buddyinfo`.

**Follow-ups:**
- Why is merging fast? (The buddy's address is one XOR away, and the free lists are per size.)
- What does a buddyinfo with zeros in the high orders mean? (Memory is fragmented; big contiguous allocations such as huge pages may fail even with free RAM; the kernel can try compaction, see /proc/sys/vm/compact_memory.)

### Q: An AI assistant wrote this limit check for a toy segmentation MMU. Review it.
**Mode:** ai-pair

```cpp
long long translate(int s, long long offset) {
    Segment seg = table[s];
    if (offset > seg.limit) return -1;   // trap
    return seg.limit + offset;
}
```

Bugs and what to verify:
1. `table[s]` with no bounds check: an unknown or negative segment number reads
   garbage (or, with `std::map`, silently creates an empty entry). Check
   `s < table.size()` (the STLR check) first and trap.
2. `offset > seg.limit` is off by one: offset == limit is already outside. Use
   `offset >= seg.limit`.
3. `seg.limit + offset` should be `seg.base + offset`.
4. `-1` as the trap value mixes a valid-looking number with an error; return a
   status (`std::optional` or an error enum) so the caller cannot forget to check.
5. Negative offsets are not rejected if the type is signed.

How to use the AI well here: ask it for test cases at the edges (offset 0,
limit - 1, limit, unknown segment, limit 0), then run them against the fixed
code yourself, and read the diff line by line; do not accept "looks right".

**Follow-ups:**
- Which single test would have caught bug 2? (offset == limit, for example (1, 400) with limit 400 must trap.)
- Which would have caught bug 3? (Any valid address where base != limit, for example (2, 53) must give 4353.)

### Q: How does the Linux kernel allocate memory for its own objects, such as a task_struct?
**Mode:** no-ai

Two layers. The **buddy allocator** manages physical page frames in power-of-two
blocks (order 0 = 4 KB up to order 10 = 4 MB). On top of it the **slab
allocator** (SLUB, the only one left since kernel 6.8) keeps a cache per object
type: `task_struct`, `dentry`, `inode`, plus general `kmalloc-64`,
`kmalloc-128`, and so on. Each cache owns slabs (pages cut into equal slots);
allocation takes a free slot from a partial slab, freeing returns it. This is
fast and wastes very little memory compared with giving every small object a
whole page. You can watch it with `/proc/slabinfo` or `slabtop`: a
`task_struct` is about 6 KB (6016 bytes on one 6.18 kernel), 5 per 8-page slab.

**Follow-ups:**
- What is vmalloc for? (Large allocations that must be virtually contiguous but not physically contiguous; slower, mapped page by page.)
- A server shows huge "dentry" usage in slabtop. Is that a leak? (Usually not: it is a cache of looked-up names and is reclaimable under memory pressure; it shows as SReclaimable in /proc/meminfo.)
