### Q: What is the difference between a logical and a physical address? What does the MMU do?
**Mode:** no-ai

- A **logical** (virtual) address is what the CPU generates while running the
  program. Every program sees its own space starting at 0.
- A **physical** address is the real location in the RAM chips.
- The **MMU** (memory management unit) is hardware in the CPU that converts
  logical to physical on every load and store, and checks protection. In the
  simplest design it has a **limit** and a **base (relocation)** register:
  if logical >= limit it traps to the OS, else physical = base + logical.
  Example: base 300040, limit 120900: logical 5000 -> 305040, logical 120900 -> trap.

They differ only with execution-time binding. That is what lets the OS move a
process (swapping, compaction) and protect processes from each other.

**Follow-ups:**
- Who loads the base and limit registers? (The kernel, at every context switch, using privileged instructions. A user program that tries it traps.)
- What does the MMU use in a modern CPU instead of one base register? (Page tables plus the TLB: lesson 14.)

### Q: Internal vs external fragmentation. Give an example of each and how to reduce it.
**Mode:** no-ai

- **External**: free memory exists in total but is split into holes between
  blocks, so a request cannot be placed. Example: 959 KB free in holes of 100,
  176, 200, 300 and 183 KB; a 426 KB request fails. Fixes: compaction
  (needs execution-time binding, costs copying), paging or segmentation so a
  process does not need one contiguous block.
- **Internal**: memory given to a process but unused inside its block, because
  blocks come in fixed sizes. Example: 100 KB fixed partition, 70 KB process,
  30 KB wasted. In paging: a 72,766-byte process with 2,048-byte pages needs 36
  pages, the last one uses only 1,086 bytes, so 962 bytes are wasted. Fix:
  smaller blocks or pages (but then more table overhead).

**Follow-ups:**
- Does paging have external fragmentation? (No, any free frame fits any page. It has internal fragmentation in the last page, on average half a page per process.)
- What is the 50-percent rule? (With first fit, for N allocated blocks about 0.5 N blocks are lost to fragmentation: up to one third of memory.)

### Q: Holes of 100, 500, 200, 300 and 600 KB (in order). Place 212, 417, 112 and 426 KB with first, best and worst fit.
**Mode:** no-ai

| Request | First fit | Best fit | Worst fit |
|---|---|---|---|
| 212 | 500 -> 288 left | 300 -> 88 left | 600 -> 388 left |
| 417 | 600 -> 183 left | 500 -> 83 left | 500 -> 83 left |
| 112 | 288 -> 176 left | 200 -> 88 left | 388 -> 276 left |
| 426 | waits | 600 -> 174 left | waits |

Best fit places all four here. First fit is fastest because it stops at the
first big-enough hole; best and worst must scan the whole list (unless holes
are kept sorted by size). In simulations, first and best fit both use storage
better than worst fit.

**Follow-ups:**
- What would next fit do? (212 into 500, 417 into 600, 112 into the 183 leftover, 426 waits.)
- Why might a real allocator still prefer first fit? (Speed, and less tiny useless leftovers than best fit in practice.)

### Q: Explain compile-time, load-time and execution-time address binding.
**Mode:** no-ai

1. **Compile time**: the compiler knows where the program will be loaded and
   writes absolute addresses. If the start changes you must recompile
   (MS-DOS `.COM` programs).
2. **Load time**: the compiler makes relocatable code; the loader adds the
   start address when it loads the program. To move it you must reload.
3. **Execution time**: addresses stay logical in the code; the MMU maps them on
   every access. The program can be moved while it runs. Needs hardware
   support. All modern systems (Linux, Windows, macOS) do this.

**Follow-ups:**
- Which binding does swapping a process back into a different place need? (Execution time.)
- Where does linking fit in? (Static linking resolves symbols at build time; dynamic linking resolves shared libraries like libc at load or first call, through the PLT/GOT on Linux.)

### Q: An AI assistant wrote this best-fit chooser for your allocator. Review it.
**Mode:** ai-pair

```
int bestFit(vector<Seg>& mem, long long size) {
    int pick = 0;
    for (int i = 0; i < (int)mem.size(); i++)
        if (mem[i].owner == "FREE" && mem[i].size <= mem[pick].size)
            pick = i;
    return pick;
}
```

Bugs:
1. It never checks `mem[i].size >= size`, so it can return a hole that is too
   small. The request size is not used at all.
2. `pick = 0` starts on segment 0 even if it is not FREE, and the function
   never returns -1 for "no hole fits".
3. `<=` makes it pick the **last** of equal holes; the usual rule (and our
   lab's) is the lowest address, so use `<`.
4. It compares a FREE hole with `mem[pick]` which may be a used block.

Fixed version: `pick = -1`; skip segments that are not FREE or are too small;
if `pick == -1 || mem[i].size < mem[pick].size` then `pick = i`; return pick.
What I verify: run the textbook case (212 must go to the 300 KB hole), a case
with no fitting hole (must return -1), and a tie (must pick the lower address).

**Follow-ups:**
- How would you make best fit faster than O(number of holes)? (Keep free holes in a balanced tree or `std::multimap` keyed by size, then `lower_bound(size)`.)
- What else must free() do that AI code often forgets? (Coalesce with free neighbours on both sides, otherwise holes stay split and external fragmentation grows.)

### Q: An AI says "best fit is always the best policy because it wastes the least memory". Is that right? What would you check?
**Mode:** ai-pair

It is not always right. Best fit leaves the smallest leftover each time, but
those leftovers are often too small to use (83, 88 KB slivers), and it must scan
every hole. Worst fit keeps leftovers large but destroys big holes quickly.
Results depend on the request pattern. Galvin reports that first fit and best
fit are similar in storage use, first fit is faster, and both beat worst fit.

To check the claim instead of trusting it: run a simulation (like the lab) on
several request traces, measure failed requests, total free memory, largest
hole and number of holes after each run, and time the scan. A claim with
"always" about heuristics is a red flag.

**Follow-ups:**
- Where do these policies matter on a real Linux box? (In user-space malloc implementations and in the kernel buddy allocator; processes themselves use paging.)
- What one command shows physical memory fragmentation on Linux? (`cat /proc/buddyinfo`: free block counts by order 0 to 10.)
