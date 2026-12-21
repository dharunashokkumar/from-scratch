# Interview: Machine coding, LRU cache and rate limiter

### Q: Build an LRU cache with get and put in O(1). You have 45 minutes, then I will review the code.
**Mode:** no-ai

Clarify first: integer keys and values? Does `put` on an existing key count as a use? (Yes.) Capacity 0? (Store nothing.) Then the design: `unordered_map<int, Node*>` for O(1) lookup, plus a doubly linked list with dummy `head` and `tail` for the use order, most recent right after `head`. Two private helpers do all pointer work, so `get` and `put` read like the spec:

```cpp
int get(int key) {
    auto it = map_.find(key);
    if (it == map_.end()) return -1;
    moveToFront(it->second);                 // unlink + pushFront
    return it->second->value;
}
void put(int key, int value) {
    if (capacity_ <= 0) return;
    if (auto it = map_.find(key); it != map_.end()) {
        it->second->value = value;
        moveToFront(it->second);
        return;
    }
    if ((int)map_.size() == capacity_) evictLeastRecent();   // unlink tail_->prev, erase key, delete
    Node* n = new Node{key, value};
    pushFront(n);
    map_[key] = n;
}
```
Both are O(1) average (hash map) and O(capacity) memory. In the review I would point out: copy constructor deleted because the class owns raw pointers, destructor frees every node, and the helpers are the only code that touches `prev` and `next`.

**Follow-ups:**
- Why not `std::list` with iterators stored in the map? (Fine in production; interviewers often ask you to build it by hand.)
- What is the worst case of unordered_map, and does it matter here?

### Q: Live extension: every key now has a time-to-live (TTL). An expired key must behave as missing.
**Mode:** no-ai

Store `expiresAt` in each node (put takes a ttl, or a default). Lazy expiry: on `get`, if `now >= expiresAt`, remove the node (unlink, erase from map, delete) and return -1. This keeps get and put O(1). The catch: expired keys still use capacity until someone touches them, and eviction may throw out a live LRU key while dead ones sit in the middle. Fixes: when evicting, prefer expired nodes if you can find them cheaply, or add a min-heap (or ordered set) keyed by `expiresAt` and purge expired entries before each put, at O(log n) per operation. Redis combines lazy expiry with a periodic random sample of keys; mention that trade-off. Pass the clock in (a `now` parameter or a clock interface) so tests can control time.

**Follow-ups:**
- How do you test TTL without `sleep` in the tests?
- Should `get` refresh the TTL? Who decides?

### Q: Live extension: many threads call get and put. Make it thread safe.
**Mode:** no-ai

Note that `get` writes too: it moves a node to the front, so a reader-writer lock does not help; both operations need exclusive access. Simplest correct version: one `std::mutex` and a `std::lock_guard<std::mutex>` at the top of `get` and `put`. Every operation is short and O(1), so contention is low for moderate load. If profiling shows the lock is hot: shard the cache into N independent LRU caches by `hash(key) % N`, each with its own mutex (LRU becomes approximate across shards), or relax recency (only move a node to the front if it was not moved recently). Never hand out raw `Node*` or references outside the lock.

**Follow-ups:**
- What could go wrong if `get` returned a reference to the stored value?
- How would you test for a data race? (ThreadSanitizer: `-fsanitize=thread`.)

### Q: Live extension: switch to LFU (evict the least frequently used key; ties go to the least recently used).
**Mode:** no-ai

Keep `key -> node` (with value and count) and `count -> doubly linked list of nodes` in recency order, plus `minCount`. On a hit, move the node from list `count` to list `count + 1` (front), and if list `minCount` became empty and it was this node's old count, `minCount++`. On insert of a new key: evict from the back of list `minCount`, then insert with count 1 and set `minCount = 1`. Everything stays O(1) average. A clean LRU with `unlink` and `pushFront` helpers makes this extension much faster, which is exactly what the extension tests.

**Follow-ups:**
- Why can minCount only go up by one on a hit?
- Counts grow forever and old popular keys never leave. How would you age them?

### Q: Our API runs on 20 servers. Design a per-user rate limiter that works across all of them.
**Mode:** no-ai

Per-server limiters fail: a user spread over 20 servers gets 20 x limit. Keep the state in a shared store such as Redis. Sliding window log: a sorted set per user (score = timestamp); in one atomic step (a Lua script or MULTI) remove members with score <= now - window, count, and add now only if the count is below the limit; set an expiry on the key so idle users cost nothing. Memory is O(limit) per active user. Cheaper alternatives: fixed window with `INCR` and `EXPIRE` (O(1), boundary bursts), or a token bucket stored as (tokens, lastRefill) updated atomically in a script. Discuss trade-offs: one network round trip per request, what to do if Redis is down (fail open or fail closed), and clock differences between servers (use the Redis server time).

**Follow-ups:**
- Why must the check-and-add be atomic? Show the race.
- How would you return a Retry-After value?

### Q: An AI assistant wrote this eviction code for your LRU cache. The tests for get and put pass. Review it.
**Mode:** ai-pair

```cpp
void put(int key, int value) {
    if (map_.count(key)) { map_[key]->value = value; moveToFront(map_[key]); return; }
    if ((int)map_.size() == capacity_) {
        Node* victim = tail_->prev;
        unlink(victim);
        delete victim;
    }
    Node* n = new Node{key, value};
    pushFront(n);
    map_[key] = n;
}
```

The evicted key is never erased from `map_`. Verify with a test that targets eviction and then reads the evicted key: capacity 1, `put 1 1`, `put 2 2`, `get 1`. The map still holds key 1 pointing at freed memory, so `get 1` reads a deleted node (use-after-free: random value or a crash; ASan reports heap-use-after-free). Also `map_.size()` never shrinks: after the first eviction it is already above capacity, so `==` is never true again and the cache stops evicting and grows without limit. Fix: `map_.erase(victim->key);` before `delete victim`. Prompt back: "After eviction the key stays in map_. Add the erase, and add a test: capacity 1, put 1, put 2, get 1 must return -1. Run it with -fsanitize=address." Then run that test yourself.

**Follow-ups:**
- The same code with capacity 0: what happens? (The map is empty, so 0 == 0 and victim = tail_->prev is the head dummy; unlink reads head's prev, which is nullptr: a crash.)
- Which sanitizer flag would have caught this in CI?
