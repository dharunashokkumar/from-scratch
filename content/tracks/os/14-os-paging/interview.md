### Q: Walk me through how a virtual address becomes a physical address with paging.
**Mode:** no-ai

1. The CPU generates a virtual (logical) address, say 0x1234, with 4 KB pages.
2. The MMU splits it: page number p = 0x1 (high bits), offset d = 0x234 (low 12 bits).
3. It looks p up in the **TLB**. On a hit it has the frame at once.
4. On a miss it checks p against the page-table length, then reads the page
   table entry (on x86-64 it walks 4 levels starting from CR3).
5. It checks the entry: present bit (else **page fault**, the OS loads the page),
   permission bits like read-only or user/kernel (else a protection fault).
6. Physical = frame x 4096 + d. With frame 9: 0x9234. It fills the TLB and
   reads the data.

**Follow-ups:**
- Who walks the page table on a TLB miss on x86? (The hardware page walker. On some RISC designs like older MIPS, the OS does it in a TLB-miss handler.)
- What happens to the TLB on a context switch? (It is flushed, or entries are tagged with an ASID / PCID so they can stay.)

### Q: What is a TLB? Compute the effective access time for a 90% hit ratio, TLB 10 ns, memory 100 ns.
**Mode:** no-ai

The TLB (translation lookaside buffer) is a small, fast, associative cache in
the CPU that stores recent page -> frame translations, so most accesses skip
the page table read.

EAT = h(t + m) + (1 - h)(t + 2m) = 0.9 x 110 + 0.1 x 210 = 99 + 21 = **120 ns**.
Without a TLB every access costs 200 ns. With 99%: 0.99 x 110 + 0.01 x 210 = 111 ns.
Programs usually hit over 99% because of locality: they touch the same pages
again and again.

**Follow-ups:**
- What is the EAT formula with a 4-level table? (Miss = t + 5m: four table reads plus the data.)
- Why do huge pages help databases? (One 2 MB TLB entry covers 512 times more memory than a 4 KB entry, so fewer TLB misses.)

### Q: 32-bit address, 4 KB page, 4-byte entry. How big is the page table? Why is that a problem, and how do we fix it?
**Mode:** no-ai

Offset 12 bits, page number 20 bits, so 2^20 = 1,048,576 entries x 4 bytes =
**4 MB per process**, even for a tiny program, and it must be contiguous. With
100 processes that is 400 MB of tables.

Fixes:
- **Multi-level page tables** (two-level 10 + 10 + 12 on 32-bit; four-level
  9 + 9 + 9 + 9 + 12 on x86-64): inner tables exist only for used regions.
- **Hashed page tables** for sparse 64-bit spaces.
- **Inverted page table**: one entry per physical frame, size depends on RAM.

**Follow-ups:**
- Split 0x00403004 for the two-level 10/10/12 scheme. (p1 = 1, p2 = 3, offset = 4.)
- Downside of an inverted table? (Lookup needs a search or hash; sharing one frame between processes is hard because each entry holds one (pid, page).)

### Q: Paging vs contiguous allocation: what problem does paging solve and what does it cost?
**Mode:** no-ai

Solves: external fragmentation. Any free frame fits any page, so a process can
use scattered frames, and the OS can place or move pages freely.

Costs:
- Memory for page tables.
- An extra lookup on each access (hidden by the TLB).
- Internal fragmentation in the last page, half a page per process on average
  (72,766 bytes with 2 KB pages wastes 962 bytes).

It also gives protection (per-page read/write/execute and user/kernel bits) and
easy sharing: two processes can map the same frame, which is how shared
libraries like libc are kept once in RAM.

**Follow-ups:**
- Why not make pages very small, say 64 bytes? (Huge page tables and constant TLB misses.)
- How do you see the page size on Linux? (`getconf PAGESIZE`, usually 4096 on x86-64.)

### Q: An AI tool generated this translation function for a 4 KB paging simulator. Review it.
**Mode:** ai-pair

```
long translate(long addr, vector<int>& table) {
    long page = addr >> 12;
    long offset = addr & 0xFFF;
    int frame = table[page];
    if (frame == -1) return -1;     // page fault
    return page * 4096 + offset;
}
```

Bugs:
1. **Wrong base**: returns `page * 4096 + offset`, which equals the logical
   address. It must be `frame * 4096 + offset`.
2. **No bounds check**: `table[page]` with page >= table.size() is undefined
   behaviour; it must report a segfault first.
3. Page fault and segfault are mixed into one -1 return; callers need to know
   which one (the OS loads the page in one case and kills the process in the other).
4. Page size is hard-coded twice (12 and 0xFFF and 4096); compute shift and
   mask from one page size value.

How I verify AI output here: run known vectors. 0x1234 with page 1 in frame 9
must give 0x9234; 0x2003 with page 2 invalid must be a page fault; an address
past the table must be a segfault. The buggy version returns 0x1234 for the
first one, which a single test catches.

**Follow-ups:**
- Why is `int frame` risky for big memories? (Frame numbers times 4096 overflow 32 bits above 4 GB of RAM; use 64-bit types.)
- What test would catch an off-by-one in the bounds check? (The first address of the first page past the table, for example page == table.size().)

### Q: Use AI to draft an explanation of x86-64 four-level paging for your team wiki. What do you check before publishing?
**Mode:** ai-pair

Check every number against the arithmetic and the CPU manual instead of
trusting the draft:
1. 48-bit virtual addresses = 9 + 9 + 9 + 9 + 12. Each table 512 entries x
   8 bytes = 4 KB.
2. Level names: PML4, PDPT, PD, PT (Intel); Linux calls them PGD, PUD, PMD,
   PTE, with P4D folded away unless five-level paging is on.
3. Five-level paging (57-bit) exists on newer CPUs; the draft should not say
   "x86-64 always uses 4 levels".
4. Huge pages: a PD entry can map 2 MB directly and a PDPT entry 1 GB.
5. Work one example by hand: 0x401abc -> indices 0, 0, 2, 1 and offset 0xabc.

AI drafts often get the bit counts or level names subtly wrong, so a worked
example in the page is both the test and the best teaching aid.

**Follow-ups:**
- Which register points at the top-level table? (CR3, loaded on every context switch to a different process.)
- What part of the 64-bit address is not used with 4-level paging? (Bits 48 to 63, which must be copies of bit 47: canonical addresses.)
