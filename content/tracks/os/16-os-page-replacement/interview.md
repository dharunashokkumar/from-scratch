### Q: Reference string 7 0 1 2 0 3 0 4 2 3 0 3 2, 3 frames. Count the faults for FIFO, OPT and LRU.
**Mode:** no-ai

Draw one column per reference and say each eviction out loud.

```
ref     7   0   1   2   0   3   0   4   2   3   0   3   2
FIFO    F   F   F   F   H   F   F   F   F   F   F   H   H   10 faults
OPT     F   F   F   F   H   F   H   F   H   H   F   H   H    7 faults
LRU     F   F   F   F   H   F   H   F   F   F   F   H   H    9 faults
```

- FIFO evicts by load order: 7, 0, 1, 2, 3, 0, 4. It throws out 0 at the
  reference to 3 even though 0 was just used.
- OPT evicts the page used farthest ahead: 7 (never), 1 (never), 0 (next at
  t 11), 4 (never).
- LRU evicts the page used longest ago: 7, 1, 2, 3, 0, 4.

OPT is the lower bound; LRU is close to it; FIFO is worst here.

**Follow-ups:**
- What is a lower bound for any algorithm on this string? (6: there are six distinct pages 7, 0, 1, 2, 3, 4, and each must be loaded once. OPT, the true minimum with 3 frames, gets 7.)
- What are the first 3 faults called? (Compulsory or cold misses: the frames start empty.)

### Q: What is Belady's anomaly? Show an example and explain why LRU does not have it.
**Mode:** no-ai

With FIFO, adding frames can increase faults. String 1 2 3 4 1 2 5 1 2 3 4 5:
3 frames give 9 faults, 4 frames give 10. With 4 frames FIFO keeps 1 and 2 at
the start, but then evicts them right before they are needed again.

LRU and OPT are **stack algorithms**: the set of pages in memory with n frames
is always contained in the set with n + 1 frames (LRU keeps the n most recently
used pages, and those are always among the n + 1 most recent). So every hit
with n frames is a hit with n + 1, and faults never go up. On that string LRU
gives 10 then 8, OPT 7 then 6.

**Follow-ups:**
- Is FIFO a stack algorithm? (No. The pages it keeps depend on load order, not on a ranking that is the same for every frame count.)
- Does Belady's anomaly matter in practice? (Rarely, but it is a sign FIFO ignores usage; real systems use LRU approximations.)

### Q: Design an LRU cache with O(1) get and put.
**Mode:** no-ai

Use a hash map from key to a node in a doubly linked list. The list is ordered
by recency: front = most recently used, back = least recently used.

```
class LRUCache {
    int cap;
    list<pair<int,int>> order;                          // front = newest
    unordered_map<int, list<pair<int,int>>::iterator> where;
public:
    LRUCache(int c) : cap(c) {}
    int get(int k) {
        auto it = where.find(k);
        if (it == where.end()) return -1;
        order.splice(order.begin(), order, it->second); // move to front, O(1)
        return it->second->second;
    }
    void put(int k, int v) {
        auto it = where.find(k);
        if (it != where.end()) {                         // update and move to front
            it->second->second = v;
            order.splice(order.begin(), order, it->second);
            return;
        }
        if ((int)order.size() == cap) {                  // evict the back
            where.erase(order.back().first);
            order.pop_back();
        }
        order.emplace_front(k, v);
        where[k] = order.begin();
    }
};
```

This is the "stack" implementation of LRU from the OS textbook, made O(1) by
the hash map. It is affordable in software for a cache, but not for every
memory access in hardware, which is why kernels approximate.

**Follow-ups:**
- Why a doubly linked list and not a vector? (Removing from the middle and moving to the front must be O(1).)
- How would you make it thread safe? (One mutex around get and put, or sharded caches each with its own lock.)

### Q: Exact LRU is expensive. How do real operating systems approximate it? What does Linux do?
**Mode:** no-ai

Hardware sets a **reference (accessed) bit** in the page table entry on every
access; the OS reads and clears it.
- **Additional reference bits**: shift the bit into an 8-bit history every
  period; smallest value is the victim.
- **Clock / second chance**: a hand goes round the frames; bit 1 -> clear and
  skip, bit 0 -> evict. All bits 1 -> it acts like FIFO.
- **Enhanced second chance**: prefer (0,0), then (0,1), (1,0), (1,1) using the
  dirty bit too, to avoid disk writes.

Linux keeps **active** and **inactive** lists for anonymous and file pages,
promotes pages that are accessed again, reclaims from the inactive tail, and
runs this in **kswapd** when free memory falls below a watermark (or directly
in the allocating task under pressure). Kernel 6.1 added **MGLRU**, which
tracks several generations of age.

**Follow-ups:**
- What does `vm.swappiness` change? (How much reclaim favours swapping anonymous pages vs dropping file cache; default 60.)
- Why prefer evicting clean file pages? (They can be dropped and re-read from the file; dirty or anonymous pages must be written out first.)

### Q: An AI assistant wrote this LRU cache for your service. Review it.
**Mode:** ai-pair

```
int get(int k) {
    if (!where.count(k)) return -1;
    return where[k]->second;
}
void put(int k, int v) {
    if ((int)order.size() == cap) {
        where.erase(order.back().first);
        order.pop_back();
    }
    order.emplace_front(k, v);
    where[k] = order.begin();
}
```

Bugs:
1. `get` does not move the key to the front, so reads do not count as use.
   This is FIFO by insert order, not LRU.
2. `put` on an existing key adds a second node and leaves the old one in the
   list; the map points to the new one, the stale node later evicts a live key
   (it erases `where[k]` for a key that is still in use).
3. `put` of an existing key when full evicts someone else first, though no
   eviction was needed.
4. `where.count(k)` then `where[k]` does two lookups; use `find` once.

How I verify AI code like this: a tiny trace with capacity 2: put(1), put(2),
get(1), put(3). Correct LRU evicts 2 (1 was just read); this code evicts 1.
Then put the same key twice and check the size stays 1.

**Follow-ups:**
- Which OS algorithm does the buggy version implement? (FIFO.)
- How would you test it at scale? (Compare against a slow reference implementation on random operation sequences.)

### Q: You asked an AI to count page faults for a 200-reference string under FIFO, LRU and OPT. How do you check its answer?
**Mode:** ai-pair

Do not trust counted-by-hand numbers from a model on long strings; check them:
1. Run a simulator (like the lab) on the same string and frame count.
2. Sanity bounds that must always hold:
   - faults >= number of distinct pages (compulsory misses), and <= length;
   - OPT <= LRU and OPT <= FIFO for the same frames;
   - for LRU and OPT, more frames never means more faults.
3. Spot-check a few evictions by hand at the start of the string.
4. Check the tie rule it used for OPT; different tie rules change frame
   contents but not OPT's fault count.

If the AI's numbers break a bound (for example OPT higher than LRU), the
answer is wrong without further work.

**Follow-ups:**
- Can FIFO ever beat LRU? (Yes, on some strings. LRU is not optimal, only usually better.)
- Can two OPT runs with different tie rules give different fault counts? (No: every choice among pages never used again leads to the same minimum.)
