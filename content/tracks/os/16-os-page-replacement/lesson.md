---
id: os-page-replacement
title: Page replacement algorithms (FIFO, OPT, LRU, Clock)
track: os
level: 2
minutes: 50
prerequisites: [os-virtual-memory]
skills: [page-replacement, fifo-replacement, optimal-replacement, lru-replacement, clock-second-chance, beladys-anomaly, linux-page-reclaim]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
RAM is always too small. When a page fault happens and every frame is full,
the OS must throw one page out to make room, and a bad choice means another
slow disk read a moment later. The same idea runs every cache you will build:
Redis eviction, CDN caches, the LRU cache interview problem. In campus tests
and GATE-style interviews you will be given a reference string and asked to
count page faults for FIFO, OPT and LRU, and to explain Belady's anomaly. This
lesson traces all of them, frame by frame.

## Picture
![diagram](diagram.d2)

The clock (second chance) algorithm, state after the reference to 4 in the main trace:

![clock](diagram-clock.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You are studying for exams at a small hostel desk
that holds only **3 textbooks**. All your other books stay in your **trunk
under the bed**. Every few minutes you need a particular book. If it is on the
desk, good (a **hit**). If not, you must dig it out of the trunk (a **fault**,
slow), and when the desk is full one book has to go back into the trunk first.
Which one? That choice is page replacement.

- frame = one place on the desk (the desk has 3 places)
- page = one textbook
- trunk = the disk (swap space or the file on disk)
- reference string = the order in which you need books: 7, 0, 1, 2, 0, 3 ...
- hit = the book is already on the desk
- page fault = the book is in the trunk; slow fetch
- victim = the book you put back into the trunk
- FIFO = put back the book that came to the desk first, even if you use it all the time
- OPT (optimal) = look at tomorrow's study timetable and put back the book needed farthest in the future (impossible in real life: nobody has the timetable)
- LRU (least recently used) = put back the book you have not opened for the longest time
- reference bit = a pencil tick on a book each time you open it
- clock / second chance = walk along the desk; a ticked book gets its tick erased and stays (second chance); the first unticked book goes back
- dirty bit = you wrote notes in the book's margin, so it must be copied back carefully (written to disk) before it goes in the trunk
- Belady's anomaly = with FIFO, a bigger desk (4 places) can make you dig in the trunk MORE often

The algorithms:

```
algorithm        evicts                                    consequence (main string, 3 frames)
FIFO             the page loaded earliest                  10 faults; simple queue; Belady's anomaly possible
OPT (Belady)     the page used farthest in the future      7 faults; the best possible; needs the future,
                                                           so only used to measure other algorithms
LRU              the page used longest ago                 9 faults; close to OPT; exact LRU needs hardware
                                                           help on every access (too costly)
Clock            first page with reference bit 0,          9 faults here; cheap LRU approximation;
(second chance)  clearing bits of pages it skips           all bits 1 -> behaves like FIFO
Enhanced clock   class (ref, dirty): (0,0) first, then     prefers clean pages, saves disk writes
                 (0,1), (1,0), (1,1)
LFU / MFU        smallest / largest use count              rarely used; old heavy use keeps a page forever
```

🎬 **What the system does, step by step.** LRU, 3 frames, reference string
7, 0, 1, 2, 0, 3, 0, 4, 2, 3, 0, 3, 2 (13 references). Time t counts the
references. "7@1" means page 7 was last used at time 1. Empty frames fill
from frame 0.

```
t   ref  frames before  result  why (last use of each page in memory)       frames after
--  ---  -------------  ------  ------------------------------------------  ------------
1   7    -  -  -        FAULT   empty frame 0                               7  -  -
2   0    7  -  -        FAULT   empty frame 1                               7  0  -
3   1    7  0  -        FAULT   empty frame 2                               7  0  1
4   2    7  0  1        FAULT   7@1 0@2 1@3 -> oldest is 7, evict 7         2  0  1
5   0    2  0  1        HIT     0 is now last used at 5                     2  0  1
6   3    2  0  1        FAULT   2@4 0@5 1@3 -> evict 1                      2  0  3
7   0    2  0  3        HIT     0@7                                         2  0  3
8   4    2  0  3        FAULT   2@4 0@7 3@6 -> evict 2                      4  0  3
9   2    4  0  3        FAULT   4@8 0@7 3@6 -> evict 3                      4  0  2
10  3    4  0  2        FAULT   4@8 0@7 2@9 -> evict 0                      4  3  2
11  0    4  3  2        FAULT   4@8 3@10 2@9 -> evict 4                     0  3  2
12  3    0  3  2        HIT     3@12                                        0  3  2
13  2    0  3  2        HIT     2@13; string ends, simulation stops         0  3  2
total: 9 faults, 4 hits. Fault rate 9 / 13 = 69%. (FIFO 10, OPT 7, Clock 9.)
```

What if you update the time stamp only when a page is loaded, not on every
hit? Then your "LRU" is really FIFO: at t = 6 it would evict 0 (loaded at
t = 2) instead of 1, and you get 10 faults instead of 9.

## Learn

### 1. Why replacement and what it costs
When a page fault finds no free frame (lesson 15), the OS:
1. Picks a **victim** frame with a replacement algorithm.
2. If the victim's **dirty bit** is 1, writes it to disk first (a second disk
   transfer). A clean page is simply dropped.
3. Reads the wanted page into that frame, updates both page tables, restarts
   the instruction.

We compare algorithms by the number of page faults on a **reference string**
(the list of page numbers accessed, with repeats of the same page in a row
removed). Fewer faults = better. **Fault rate** = faults / references.

All tables below use 3 frames, the main string 7 0 1 2 0 3 0 4 2 3 0 3 2,
empty frames filled from f0, and the new page takes the victim's frame.

### 2. FIFO: first in, first out
Evict the page that has been in memory the longest. A queue is enough.

```
ref     7   0   1   2   0   3   0   4   2   3   0   3   2
f0      7   7   7   2   2   2   2   4   4   4   0   0   0
f1          0   0   0   0   3   3   3   2   2   2   2   2
f2              1   1   1   1   0   0   0   3   3   3   3
        F   F   F   F   H   F   F   F   F   F   F   H   H   FIFO: 10 faults, 3 hits
```

Walk the evictions: 2 evicts 7 (oldest), 3 evicts 0 (even though 0 was just
used: FIFO ignores hits), 0 evicts 1, 4 evicts 2, 2 evicts 3, 3 evicts 0,
0 evicts 4.

### 3. OPT: Belady's optimal algorithm
Evict the page whose next use is **farthest in the future**. It gives the
lowest possible fault count, so it is the yardstick. It needs the future, so
no real OS can run it. Tie rule used here (and in the lab): if several pages
are never used again, evict the one in the lowest frame index.

```
ref     7   0   1   2   0   3   0   4   2   3   0   3   2
f0      7   7   7   2   2   2   2   2   2   2   2   2   2
f1          0   0   0   0   0   0   4   4   4   0   0   0
f2              1   1   1   3   3   3   3   3   3   3   3
        F   F   F   F   H   F   H   F   H   H   F   H   H   OPT: 7 faults, 6 hits
```

The reasons at each eviction:
1. ref 2 (t 4): next uses: 7 never, 0 at t 5, 1 never. Tie 7 and 1, lowest frame: evict 7.
2. ref 3 (t 6): 2 at t 9, 0 at t 7, 1 never: evict 1.
3. ref 4 (t 8): 2 at t 9, 0 at t 11, 3 at t 10: 0 is farthest, evict 0.
4. ref 0 (t 11): 2 at t 13, 4 never, 3 at t 12: evict 4.

### 4. LRU: least recently used
Evict the page not used for the longest time: use the past as a guess for the
future. The full trace with reasons is in the section above; in table form:

```
ref     7   0   1   2   0   3   0   4   2   3   0   3   2
f0      7   7   7   2   2   2   2   4   4   4   0   0   0
f1          0   0   0   0   0   0   0   0   3   3   3   3
f2              1   1   1   3   3   3   2   2   2   2   2
        F   F   F   F   H   F   H   F   F   F   F   H   H   LRU: 9 faults, 4 hits
```

Two exact implementations, both needing work on **every** memory access:
1. **Counters**: each entry gets a time-of-use field, written on every access;
   evict the smallest. Needs a search and a write per access.
2. **Stack** (a doubly linked list): on every access move the page to the top;
   the bottom is the LRU page. No search, but about six pointer updates per
   access.

No real CPU does this for every load and store, so operating systems
**approximate** LRU with the reference bit.

### 5. LRU approximations
- **Reference bit**: hardware sets it to 1 when the page is used; the OS
  clears it. "0" means "not used since I last cleared it".
- **Additional reference bits**: every 100 ms or so the OS shifts the bit into
  an 8-bit history. History 11000100 (used in the last two periods) beats
  01110111; evict the page with the smallest number.
- **Second chance / Clock**: frames in a circle with a hand. On a fault: if
  the bit under the hand is 1, clear it and move on (second chance); if 0,
  evict it. New and hit pages get bit 1. On the main string:

```
ref     7   0   1   2   0   3   0   4   2   3   0   3   2
f0     7*  7*  7*  2*  2*  2*  2*  4*  4*  4*   4  3*  3*
f1         0*  0*   0  0*   0  0*   0  2*  2*   2   2  2*
f2             1*   1   1  3*  3*   3   3  3*  0*  0*  0*
        F   F   F   F   H   F   H   F   F   H   F   F   H   Clock: 9 faults   (* = bit 1)
```

  At ref 2 all bits are 1, so the hand clears all three, comes back to f0 and
  evicts 7: exactly FIFO's choice. That is the classic exam point: **clock
  with all bits set degenerates to FIFO**.
- **Enhanced second chance**: use (reference, dirty) pairs. Class (0,0) is
  the best victim, then (0,1), then (1,0), then (1,1). Clean pages are
  preferred because dropping them needs no disk write.
- **LFU / MFU**: evict the page with the smallest / largest use count. Rare in
  practice, expensive, and a page used heavily long ago stays forever under LFU.

### 6. Belady's anomaly
For FIFO, more frames can mean **more** faults. The classic string
1 2 3 4 1 2 5 1 2 3 4 5:

```
3 frames:  F F F F F F F H H F F H   -> 9 faults
4 frames:  F F F F H H F F F F F F   -> 10 faults
```

LRU and OPT never show it. They are **stack algorithms**: the set of pages in
memory with n frames is always a subset of the set with n + 1 frames, so every
hit with n frames is also a hit with n + 1. On the same string LRU gives 10
then 8 faults, OPT 7 then 6.

### 7. What real Linux does
Linux does not run textbook LRU. It keeps pages on **active** and **inactive**
LRU lists (separately for anonymous memory and file pages), uses the hardware
accessed bit to promote and demote pages, and reclaims from the tail of the
inactive list. The background thread **kswapd** reclaims when free memory
drops below a watermark, and `vm.swappiness` (default 60) tilts the choice
between dropping file pages and swapping anonymous pages. Since kernel 6.1
there is **MGLRU** (multi-generational LRU), which several distributions turn
on by default; `cat /sys/kernel/mm/lru_gen/enabled` shows it.

### 8. Common mistakes
1. Updating FIFO order on a hit. FIFO ignores hits.
2. Forgetting to count the first faults that fill empty frames (compulsory misses).
3. For OPT, looking backwards instead of forwards.
4. For LRU, using load time instead of last-use time.
5. Saying Belady's anomaly happens in LRU. It cannot: LRU is a stack algorithm.
6. Saying clock is the same as LRU. It only approximates it.

### 9. Cheat sheet
```
FIFO: evict oldest loaded               anomaly possible
OPT : evict farthest next use           minimum faults, needs the future
LRU : evict oldest last use             stack algorithm, no anomaly
Clock: bit 1 -> clear, move on; bit 0 -> evict     all 1s -> FIFO
main string, 3 frames: FIFO 10, OPT 7, LRU 9, Clock 9
Galvin's 20-ref string, 3 frames: FIFO 15, OPT 9, LRU 12
Belady 1 2 3 4 1 2 5 1 2 3 4 5: FIFO 3 frames 9, 4 frames 10
```

## Do it
Open the lab: build a simulator in C++ that runs FIFO, LRU, OPT and Clock on
any reference string, prints the frames after every reference and counts the
faults. Every trace in this lesson is a test.

## Check yourself
Take the quiz: fault counts, which page each algorithm evicts, Belady's
anomaly and the clock algorithm.

## Interview angle
Expect "count the faults for FIFO, OPT and LRU", "what is Belady's anomaly",
and "implement an LRU cache" (hash map plus doubly linked list, O(1) get and
put). Draw the frame table column by column and say the reason for each
eviction out loud. Mention that real kernels approximate LRU with reference
bits (Linux: active/inactive lists, MGLRU).
