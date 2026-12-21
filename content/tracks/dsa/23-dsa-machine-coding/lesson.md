---
id: dsa-machine-coding
title: "Machine coding: LRU cache and rate limiter"
track: dsa
level: 3
minutes: 90
prerequisites: [dsa-hashing, dsa-linked-lists, dsa-queues]
skills: [machine-coding, lru-cache, doubly-linked-list, rate-limiter, class-design]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Caches and rate limiters sit in front of almost every backend: Redis can evict with an LRU-style policy, and API gateways and nginx limit requests per user. Indian product companies run a "machine coding" round for this: 60 to 120 minutes to build a small working in-memory system, then the interviewer reads your code and asks for a live change (reported for Flipkart SDE-2 rounds in 2025-2026). It tests clean design under time pressure, not just a single algorithm.

## Picture
![diagram](diagram.d2)
The hash map finds a node in O(1); the doubly linked list keeps the order of use. Most recently used is next to `head`, least recently used is next to `tail`.

![put on a full cache](diagram-evict.d2)
A `put` on a full cache: unlink the node before `tail`, erase its key from the map, then insert the new node after `head`.

![sliding window log](diagram-ratelimit.d2)
The rate limiter keeps each user's recent request times in a deque and drops the old ones from the front.

## 💡 Understand it simply

**🏠 Real-life picture** The LRU cache is a study desk in the LPU library that has room for only 3 books. Every book you touch goes on the top of the pile. When the desk is full and you need a fourth book, the book at the bottom of the pile (the one you touched longest ago) goes back to the shelf. Next to the pile is a register: for each book name it says exactly where the book sits, so you never dig through the pile to find it. Two wooden bookends hold the pile, one at the top and one at the bottom; they never move and are never "books".

The rate limiter is the night canteen rule: "at most 2 Maggi plates per student in any 10 minutes". The cashier keeps one small page per student with the times of the orders that were served. Before each new order, the cashier strikes out times older than 10 minutes from the top of the page. If 2 times are still left, the order is refused and nothing is written. Otherwise it is served and the time is written at the bottom.

- `Node` = one book (it carries its own name, the key, and its content, the value)
- `prev` / `next` = the book just above it / just below it in the pile
- `head_` = the top bookend (dummy): `head_->next` is the most recently used book
- `tail_` = the bottom bookend (dummy): `tail_->prev` is the least recently used book
- `map_` = the register: key -> exactly where that book is in the pile (a `Node*`)
- `capacity_` = how many books fit on the desk
- `unlink(n)` = pull one book out of the pile; its neighbours now touch each other
- `pushFront(n)` = put a book on top, right under the top bookend
- eviction = return the bottom book to the shelf AND strike its name from the register
- `log_[user]` = the student's page of served order times (a deque, oldest at the front)
- `window_` = the 10 minutes; `limit_` = the 2 plates

Every operation and what it costs:

```
operation              plain meaning                                       cost
get k (hit)            find in map, move node to front, return value       O(1) average
get k (miss)           not in map: return -1, list unchanged               O(1) average
put k v (new, room)    new node, pushFront, add to map                     O(1) average
put k v (new, full)    unlink tail_->prev, erase its key, delete it, then  O(1) average
                       add the new node at the front
put k v (existing)     update value, move node to front, NO eviction       O(1) average
lru_print              walk head_->next to tail_ (does not change order)   O(size)
request user t         pop old times from front, then allow or deny        O(1) amortized
```

**🎬 What the program does, step by step**

Trace 1: an LRU cache with capacity 3. `[k:v]` is a node. The map always holds exactly the keys in the list.

```
lru_init 3           head <-> tail                                       map {}
put 1 10             head <-> [1:10] <-> tail                            map {1}
put 2 20             head <-> [2:20] <-> [1:10] <-> tail                 map {1, 2}
put 3 30             head <-> [3:30] <-> [2:20] <-> [1:10] <-> tail      map {1, 2, 3}  (full)
get 1 -> 10          hit: unlink [1:10], pushFront
                     head <-> [1:10] <-> [3:30] <-> [2:20] <-> tail      map {1, 2, 3}
put 4 40             new key, full: victim = tail_->prev = [2:20]
                     unlink [2:20], map.erase(2), delete it
                     pushFront [4:40]
                     head <-> [4:40] <-> [1:10] <-> [3:30] <-> tail      map {1, 3, 4}
get 2 -> -1          miss: list unchanged                                map {1, 3, 4}
put 3 33             existing key: value 30 -> 33, move to front, no eviction
                     head <-> [3:33] <-> [4:40] <-> [1:10] <-> tail      map {1, 3, 4}
get 4 -> 40          head <-> [4:40] <-> [3:33] <-> [1:10] <-> tail      map {1, 3, 4}
put 5 50             new key, full: victim = [1:10] -> unlink, map.erase(1), delete
                     head <-> [5:50] <-> [4:40] <-> [3:33] <-> tail      map {3, 4, 5}
get 1 -> -1          key 1 was evicted                                   map {3, 4, 5}
lru_print            cur = head_->next = [5:50] -> print 5
                     cur = [4:40] -> print 4;  cur = [3:33] -> print 3
                     cur == tail_ -> loop stops.  Output: "5 4 3"
```

Inside `pushFront([4:40])` when the list is `head <-> [1:10] <-> [3:30] <-> tail`:

```
n->next = head_->next     [4]->next = [1]
n->prev = head_           [4]->prev = head
head_->next->prev = n     [1]->prev = [4]      (must happen BEFORE the next line)
head_->next = n           head->next = [4]     list: head <-> [4] <-> [1] <-> [3] <-> tail
```

Trace 2: rate limiter, `limit = 2`, `window = 10`, user ravi. A time counts only if it is `> t - 10`, so the loop pops every front time `<= t - 10`.

```
request ravi 1    cut = -9   pop nothing           size 0 < 2 -> ALLOW   deque [1]
request ravi 3    cut = -7   pop nothing           size 1 < 2 -> ALLOW   deque [1, 3]
request ravi 8    cut = -2   front 1 > -2, stop    size 2     -> DENY    deque [1, 3] (8 not kept)
request ravi 11   cut = 1    front 1 <= 1: pop 1   (boundary: exactly 10 s old no longer counts)
                             front 3 > 1, stop     size 1 < 2 -> ALLOW   deque [3, 11]
request ravi 12   cut = 2    front 3 > 2, stop     size 2     -> DENY    deque [3, 11]
request ravi 13   cut = 3    front 3 <= 3: pop 3; front 11 > 3, stop
                                                   size 1 < 2 -> ALLOW   deque [11, 13]
request ravi 21   cut = 11   pop 11; front 13 > 11, stop  -> ALLOW         deque [13, 21]
request ravi 40   cut = 30   pop 13; pop 21; deque empty -> loop stops -> ALLOW   deque [40]
```

Forget `map_.erase(victim->key)` on eviction and after `put 4 40` the map still says "2 is at this address"; `get 2` then reads a deleted node (use-after-free) and may print 20 or crash.
Record denied requests too, and the denied 8 stays in ravi's deque, so the requests at 11, 12, 13 and 21 are all denied as well (only 40 gets through): a user who keeps retrying is blocked forever.

## Learn
### 1. The round and a 90-minute plan
A machine coding round asks you to build a small working system, not one algorithm.

| Minutes | Do |
|---|---|
| 0-10 | Clarify: inputs, outputs, limits, what happens on bad input. Write them down. |
| 10-20 | Entities and interfaces: class names, public methods, data structures. |
| 20-65 | Core logic, compiled and run often. |
| 65-80 | Tests and edge cases: empty, capacity 0 or 1, duplicates, boundaries. |
| 80-90 | The extension the interviewer asks for. |

What is scored: working code, separation of concerns (one class per job), clear names, how easy an extension is, edge cases, and explaining trade-offs out loud.

### 2. LRU cache: the problem
LRU means "least recently used": when the cache is full, throw out the key that was used longest ago. "Used" means a `get` that found the key or any `put` of it. Both `get` and `put` must be O(1).

**Naive way 1**: a `vector` of (key, value, lastUsedTime). `get` scans for the key: O(n). Eviction scans for the smallest time: O(n). Too slow.
**Naive way 2**: only an `unordered_map<int, int>`. Lookup is O(1), but the map has no order, so you cannot tell which key is the oldest without scanning: O(n).
**Better idea**: use two structures together, each covering the other's weakness:
- `unordered_map<int, Node*> map_`: key to node, O(1) average lookup.
- Doubly linked list: each node has `prev` and `next`, so a node can be unlinked in O(1) when you hold a pointer to it. The order of the list is the order of use.
- Two **dummy** nodes, `head_` and `tail_`, that hold no data. Every real node always has a real `prev` and `next`, so there are no `nullptr` special cases, even for the first or last real node.

### 3. The two helpers
**unlink(n)**: take n out of the list. Its left neighbour now points right past it, and its right neighbour points left past it.
1. `n->prev->next = n->next`
2. `n->next->prev = n->prev`

**pushFront(n)**: insert n right after `head_`.
1. `n->next = head_->next` (n points to the old first node)
2. `n->prev = head_`
3. `head_->next->prev = n` (old first node points back to n)
4. `head_->next = n` (do this last, or step 3 would change n itself)
```cpp
struct Node { int key, value; Node* prev = nullptr; Node* next = nullptr; };

void unlink(Node* n) {            // O(1)
    n->prev->next = n->next;
    n->next->prev = n->prev;
}
void pushFront(Node* n) {         // O(1): insert right after head_
    n->next = head_->next;
    n->prev = head_;
    head_->next->prev = n;
    head_->next = n;
}
```
Both change exactly the pointers listed: 2 for unlink, 4 for pushFront. O(1) time, no extra space.

### 4. get and put
**get(k)**:
1. Look up k in `map_`. Missing: return -1, change nothing.
2. Found node n: `unlink(n)` then `pushFront(n)`: n is now the most recently used.
3. Return `n->value`.
```cpp
int get(int key) {
    auto it = map_.find(key);
    if (it == map_.end()) return -1;
    Node* n = it->second;
    unlink(n);
    pushFront(n);
    return n->value;
}
```
**put(k, v)**:
1. Capacity 0: return at once (nothing can ever be stored).
2. k already in the map: update the value, `unlink` + `pushFront`. No eviction, because the size does not change.
3. k is new and `map_.size() == capacity_`: evict the least recently used node, which is `tail_->prev`.
4. Create the new node with `new`, `pushFront` it, and store it in `map_`.

The eviction step, in this exact order:
```cpp
Node* victim = tail_->prev;       // least recently used, never the tail_ dummy when full
unlink(victim);
map_.erase(victim->key);          // read victim->key BEFORE delete
delete victim;
```
The node stores its own key so eviction knows which map entry to erase. After `delete`, reading `victim->key` is a use-after-free. Time O(1) average for both operations (one hash lookup plus a fixed number of pointer moves), space O(capacity).

**Printing** (`keysMostRecentFirst`): start at `cur = head_->next`, push `cur->key`, move `cur = cur->next`, stop when `cur == tail_`. The dummies are never printed. O(size).

**Memory**: every `new` needs one `delete`. The destructor walks from `head_` to the end and deletes every node, dummies included. Copying the cache would make two objects delete the same nodes, which is why the copy constructor is deleted.

### 5. Rate limiter: the problem
Rule: at most `limit` requests per user in any window of `window` seconds. A request at time t counts the accepted requests with time `> t - window`.

| Algorithm | Idea | Memory per user | Accuracy |
|---|---|---|---|
| Fixed window | counter per clock window (e.g. per minute) | O(1) | a burst at the boundary can pass 2 x limit |
| Sliding window log | keep every accepted timestamp, drop old ones | O(limit) | exact |
| Token bucket | tokens refill at a steady rate, each request spends one | O(1) | allows short bursts, smooth average |

**Why fixed window leaks**: limit 2 per minute, windows [0, 60) and [60, 120). Requests at 58 and 59 pass (window 1), requests at 60 and 61 pass (window 2). That is 4 requests in 4 seconds, twice the limit.

**Sliding window log**, one deque per user in `unordered_map<string, deque<long long>> log_`:
1. Get this user's deque (`log_[user]` creates an empty one for a new user; here that is what we want).
2. While the front time is `<= t - window_`, pop it: it is too old to count.
3. If the size is still `>= limit_`, return false and record nothing.
4. Otherwise push t at the back and return true.
```cpp
bool allow(const string& user, long long t) {
    deque<long long>& q = log_[user];
    while (!q.empty() && q.front() <= t - window_) q.pop_front();   // too old
    if ((int)q.size() >= limit_) return false;    // denied: not recorded
    q.push_back(t);
    return true;
}
```
Times arrive in non-decreasing order, so the oldest is always at the front and the pops stop at the first fresh time. Each timestamp is pushed once and popped once: O(1) amortized per request ("amortized" means averaged over many calls: one call may pop many times, but the total pops never exceed the total pushes). Memory: at most `limit_` times per user.

**Token bucket** in one line per request: add `(t - last) * rate` tokens (capped at the bucket size), and allow if at least one token is left, spending it. O(1) time and memory per user.

### Edge cases
- Capacity 0: `put` does nothing, `get` returns -1, print shows "empty".
- Capacity 1: every new key evicts the only node.
- `put` of an existing key when full: update and move, never evict.
- `get` of a missing key must not change the order.
- Rate limit window boundary: a time exactly `window` seconds ago no longer counts (`<=` pops it).
- New user: an empty deque, first request always allowed (if `limit_ >= 1`).
- Many users: each has its own deque; one user's traffic never blocks another.

### Common mistakes
- Forgetting to erase the evicted key from the map: the map then holds a pointer to deleted memory.
- Moving a node to the front on `put` of a new key, but not on `get` or on an update.
- Evicting before checking whether the key already exists, so an update throws out a node for no reason.
- Wrong order in `pushFront`: setting `head_->next = n` first, then `head_->next->prev = n` makes n point to itself.
- Reaching for `std::list` when the interviewer asked you to build the list: it is fine at work, but here the pointer code is what is tested.
- Off-by-one at the window edge: decide if a request exactly `window` seconds ago still counts (here: no).
- Recording denied requests, so a user who keeps retrying is blocked forever.

### Cheat sheet
```
LRU fields   unordered_map<int, Node*> map_; Node *head_, *tail_ (dummies); int capacity_
unlink(n)    n->prev->next = n->next; n->next->prev = n->prev;                    O(1)
pushFront(n) n->next = head_->next; n->prev = head_;
             head_->next->prev = n; head_->next = n;                              O(1)
get          miss -1; hit: unlink, pushFront, return value                        O(1) avg
put          cap 0 return; exists: update + move; full: evict tail_->prev
             (unlink, erase key, delete); new node pushFront + map                O(1) avg
limiter      pop front while <= t - window; size >= limit -> deny (no record);
             else push_back(t), allow                                             O(1) amortized
```

## Do it
Lab "LRU cache + rate limiter": implement `LRUCache` with your own doubly linked list (raw pointers, `new` and `delete`, no `std::list`) and `RateLimiter` with a deque per user. This is an implement-it-yourself drill: main() parses commands and calls your methods.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`
Try it as a mock round: 90 minutes, plan first, no AI.

## Check yourself
Take the 6-question quiz in quiz.yaml. Aim for 5/6 before moving on.

## Interview angle
- Spend the first minutes on questions: capacity 0? update of an existing key? are timestamps sorted? Write the answers as comments.
- Say why both structures are needed: the map alone has no order, the list alone has O(n) lookup.
- Draw the list with dummy nodes before coding the pointer moves.
- Expect a live extension: TTL, thread safety, LFU, or a distributed limiter (see interview.md).
- AI-pair: assistants often forget the map erase on eviction. Test eviction, then `get` the evicted key.
