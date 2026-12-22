---
id: dsa-queues
title: "Queues and deques"
track: dsa
level: 1
minutes: 45
prerequisites: [dsa-stacks]
skills: [queue, circular-buffer, deque, monotonic-deque]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A queue is "first in, first out", the shape of most backend work: job queues (Celery, SQS, Kafka consumers), request buffers in web servers, the kernel's network packet ring buffers, and log shippers. Ring (circular) buffers are how fixed-size queues are built in real systems. In interviews, queues drive BFS on trees and graphs, and the monotonic deque solves sliding window maximum in O(n).

## Picture
![diagram](diagram.d2)
A circular buffer: `head` and `tail` move right and wrap back to slot 0 with `% cap`. No value is ever shifted.

![deque](diagram-deque.d2)
A deque on a doubly linked list: each push or pop at either end changes two or three pointers.

![window](diagram-window.d2)
Sliding window maximum: follow the deque column. The front is always the answer for the current window.


## 💡 Understand it simply

**🏠 Real-life picture** A queue is the OPD (outpatient) line at a government hospital: first come, first served. New patients join at the BACK; the doctor calls the patient at the FRONT.

The waiting hall has only 4 chairs, numbered 0 to 3, and nobody ever shifts chairs. A board on the wall shows two numbers: "now calling: chair `head`" and "next patient sits in: chair `tail`". After chair 3, both numbers go back to chair 0 (the wrap-around). The attendant also keeps a tally of how many chairs are taken (`count`), because when the two board numbers are equal she cannot tell "all 4 chairs full" from "hall empty" by looking at the board alone. That hall is a **circular buffer**.

Out in the corridor there is a second, longer line with no chairs, for patients who can come and go at BOTH ends: an emergency patient is put at the very front, and the last person in line may give up and leave from the back. Each person in that line only remembers who stands just ahead of them and who stands just behind. That line is a **deque** on a doubly linked list.

- queue = the OPD line; FIFO (first in, first out) = whoever came first is seen first
- `enqueue(x)` = a patient sits in chair `tail`; `dequeue()` = the doctor calls chair `head`
- `vector` + `erase(begin())` = after every call, ALL patients stand up and move one chair forward (slow)
- `buf[cap]` = the 4 chairs; `cap` = 4
- `head` = "now calling" number; `tail` = "next free chair" number; `% cap` = after chair 3 comes chair 0
- `count` = the attendant's tally; full = `count == cap`; empty = `count == 0`
- deque = the corridor line; `push_front` = emergency patient goes to the front; `pop_back` = last person leaves
- node = one person; `prev` = the person just ahead (closer to the front); `next` = the person just behind
- deque `head` / `tail` = the person at the front / back of the corridor line
- sliding window max = "who is the sickest among the last k patients who arrived?", asked again after every arrival

The operations:

```
operation             circular buffer          linked deque         vector
push_back / enqueue   O(1)  (fails if full)    O(1)                 O(1) amortized
pop_front / dequeue   O(1)                     O(1)                 O(n), every value shifts
push_front            O(1) (head moves back)   O(1)                 O(n)
pop_back              O(1)                     O(1)                 O(1)
read index i          O(1)  buf[(head+i)%cap]  O(n), walk           O(1)
memory                one fixed block          node + 2 pointers    one growing block
```

**🎬 What the program does, step by step**

Trace 1: a circular buffer queue with `cap = 4`. enqueue is `buf[tail] = x; tail = (tail + 1) % cap; count++;` after checking `count == cap`. dequeue is `x = buf[head]; head = (head + 1) % cap; count--;` after checking `count == 0`. In `buf`, `_` is a slot never written and `(10)` is an old value already dequeued: still in memory, no longer in the queue.

```
line                          buf [0 1 2 3]         head  tail  count
start                         [_ _ _ _]             0     0     0
enqueue(10):
  buf[tail] = x;   // slot 0  [10 _ _ _]            0     0     0
  tail = (0 + 1) % 4;         [10 _ _ _]            0     1     0
  count++;                    [10 _ _ _]            0     1     1
enqueue(20):
  buf[tail] = x;   // slot 1  [10 20 _ _]           0     1     1
  tail = (1 + 1) % 4;         [10 20 _ _]           0     2     1
  count++;                    [10 20 _ _]           0     2     2
enqueue(30):
  buf[tail] = x;   // slot 2  [10 20 30 _]          0     2     2
  tail = (2 + 1) % 4;         [10 20 30 _]          0     3     2
  count++;                    [10 20 30 _]          0     3     3
dequeue():
  x = buf[head];   // x = 10  [(10) 20 30 _]        0     3     3
  head = (0 + 1) % 4;         [(10) 20 30 _]        1     3     3
  count--; return 10          [(10) 20 30 _]        1     3     2
dequeue():
  x = buf[head];   // x = 20  [(10) (20) 30 _]      1     3     2
  head = (1 + 1) % 4;         [(10) (20) 30 _]      2     3     2
  count--; return 20          [(10) (20) 30 _]      2     3     1
enqueue(40):
  buf[tail] = x;   // slot 3  [(10) (20) 30 40]     2     3     1
  tail = (3 + 1) % 4;         [(10) (20) 30 40]     2     0     1
  count++;                    [(10) (20) 30 40]     2     0     2
enqueue(50):
  buf[tail] = x;   // slot 0  [50 (20) 30 40]       2     0     2
  tail = (0 + 1) % 4;         [50 (20) 30 40]       2     1     2
  count++;                    [50 (20) 30 40]       2     1     3
enqueue(60):
  buf[tail] = x;   // slot 1  [50 60 30 40]         2     1     3
  tail = (1 + 1) % 4;         [50 60 30 40]         2     2     3
  count++;                    [50 60 30 40]         2     2     4
enqueue(70):
  count == cap (4) -> FULL, refuse
while (dequeue(x)) print x;   // drain the queue
round 1 of the drain loop, dequeue():
  x = buf[head];   // x = 30  [50 60 (30) 40]       2     2     4
  head = (2 + 1) % 4;         [50 60 (30) 40]       3     2     4
  count--; return 30          [50 60 (30) 40]       3     2     3
round 2 of the drain loop, dequeue():
  x = buf[head];   // x = 40  [50 60 (30) (40)]     3     2     3
  head = (3 + 1) % 4;         [50 60 (30) (40)]     0     2     3
  count--; return 40          [50 60 (30) (40)]     0     2     2
round 3 of the drain loop, dequeue():
  x = buf[head];   // x = 50  [(50) 60 (30) (40)]   0     2     2
  head = (0 + 1) % 4;         [(50) 60 (30) (40)]   1     2     2
  count--; return 50          [(50) 60 (30) (40)]   1     2     1
round 4 of the drain loop, dequeue():
  x = buf[head];   // x = 60  [(50) (60) (30) (40)] 1     2     1
  head = (1 + 1) % 4;         [(50) (60) (30) (40)] 2     2     1
  count--; return 60          [(50) (60) (30) (40)] 2     2     0
round 5 of the drain loop, dequeue():
  count == 0 -> return false -> loop stops (queue empty)
```

Look at enqueue(50): `tail` was 0 because of the wrap after 40, so 50 went into chair 0, on top of the old 10. Look at the two moments `head == tail == 2`: after enqueue(60) the queue is FULL (count 4), and after drain round 4 it is EMPTY (count 0). Only `count` tells them apart. The drain loop `while (dequeue(x))` stops in round 5, when dequeue finds `count == 0` and returns false.

Trace 2: the lab's `Deque` on a doubly linked list. Each node column shows `[prev|val|next]`. `node` is the new node `n` in a push, or `old` in a pop. Nodes are born at 0x10 (value 1), 0x20 (value 2), 0x30 (value 0).

```
line                               node  head  tail  | 0x10           0x20           0x30
push_back(1):
  n = new Node{v, tail, nullptr};  0x10  null  null  | [null|1|null]  -              -
  if (!tail) head = n;             0x10  0x10  null  | [null|1|null]  -              -
  tail = n; count++;               0x10  0x10  0x10  | [null|1|null]  -              -
  => front -> 1 <- back   count = 1
push_back(2):
  n = new Node{v, tail, nullptr};  0x20  0x10  0x10  | [null|1|null]  [0x10|2|null]  -
  else tail->next = n;             0x20  0x10  0x10  | [null|1|0x20]  [0x10|2|null]  -
  tail = n; count++;               0x20  0x10  0x20  | [null|1|0x20]  [0x10|2|null]  -
  => front -> 1 2 <- back   count = 2
push_front(0):
  n = new Node{v, nullptr, head};  0x30  0x10  0x20  | [null|1|0x20]  [0x10|2|null]  [null|0|0x10]
  else head->prev = n;             0x30  0x10  0x20  | [0x30|1|0x20]  [0x10|2|null]  [null|0|0x10]
  head = n; count++;               0x30  0x30  0x20  | [0x30|1|0x20]  [0x10|2|null]  [null|0|0x10]
  => front -> 0 1 2 <- back   count = 3
pop_back():
  old = tail; out = 2;             0x20  0x30  0x20  | [0x30|1|0x20]  [0x10|2|null]  [null|0|0x10]
  tail = old->prev;                0x20  0x30  0x10  | [0x30|1|0x20]  [0x10|2|null]  [null|0|0x10]
  else tail->next = nullptr;       0x20  0x30  0x10  | [0x30|1|null]  [0x10|2|null]  [null|0|0x10]
  delete old; count--;             0x20  0x30  0x10  | [0x30|1|null]  freed          [null|0|0x10]
  => front -> 0 1 <- back   count = 2
pop_front():
  old = head; out = 0;             0x30  0x30  0x10  | [0x30|1|null]  freed          [null|0|0x10]
  head = old->next;                0x30  0x10  0x10  | [0x30|1|null]  freed          [null|0|0x10]
  else head->prev = nullptr;       0x30  0x10  0x10  | [null|1|null]  freed          [null|0|0x10]
  delete old; count--;             0x30  0x10  0x10  | [null|1|null]  freed          freed
  => front -> 1 <- back   count = 1
pop_front():
  old = head; out = 1;             0x10  0x10  0x10  | [null|1|null]  freed          freed
  head = old->next;                0x10  null  0x10  | [null|1|null]  freed          freed
  if (!head) tail = nullptr;       0x10  null  null  | [null|1|null]  freed          freed
  delete old; count--;             0x10  null  null  | freed          freed          freed
  => (empty)   count = 0
pop_front():
  head == null -> return false ("error")
```

Every push and pop touched only the end it works on: at most 3 pointer writes, no walking, so each is O(1). The last pop_front shows the special case: the deque became empty, so BOTH `head` and `tail` had to become null.

Without `% cap`, enqueue(40) would set `tail = 4`, and enqueue(50) would write `buf[4]`, one slot past the 4-chair array: undefined behaviour, and the free chair 0 would never be reused.

Without `count`, "full?" and "empty?" would both have to be decided by `head == tail`. If that means empty, then after enqueue(60) the queue looks empty: dequeue refuses, and 30, 40, 50 and 60 are stuck. (The other common fix is to never fill the last chair, so `head == tail` can only mean empty.)

If the last pop_front forgot `if (!head) tail = nullptr;`, tail would still hold 0x10, a freed node. The next `push_back` would run `tail->next = n` on freed memory, and the new node would be unreachable from head.

## Learn

### 1. The problem
Backend work arrives in order and should be handled in order: jobs, requests, packets, log lines. We need a **queue**: add at the back (**enqueue**), remove from the front (**dequeue**), both O(1). **FIFO** means first in, first out.

### 2. The naive way
Use a `std::vector`: `push_back` to enqueue, `erase(begin())` to dequeue. Erasing the first element shifts every other element one slot left, so each dequeue is O(n), and n dequeues cost O(n^2). With 100,000 jobs that is about 5 billion moves.

### 3. The better idea
Do not move the values; move two indices instead. `head` marks the front, `tail` marks the next free slot. When an index runs off the end of the array, wrap it back to 0. That is a **circular buffer** (also called a **ring buffer**).

### 4. Circular buffer enqueue and dequeue
Fixed capacity `cap`, an array `buf`, and three ints: `head`, `tail`, `count`.

enqueue(x), one line: write at `tail`, move `tail` forward with wrap.
1. If `count == cap`, it is full: refuse (or grow, Step 5).
2. `buf[tail] = x;`
3. `tail = (tail + 1) % cap;` (`%` is the remainder: with cap 4, 3 + 1 = 4 becomes 0).
4. `count++;`

dequeue(), one line: read at `head`, move `head` forward with wrap.
1. If `count == 0`, it is empty: refuse.
2. `x = buf[head];`
3. `head = (head + 1) % cap;`
4. `count--;` and return x.
```cpp
struct Ring {
    int buf[4];
    int cap = 4, head = 0, tail = 0, count = 0;
    bool enqueue(int x) {
        if (count == cap) return false;          // full
        buf[tail] = x;
        tail = (tail + 1) % cap;
        count++;
        return true;
    }
    bool dequeue(int& out) {
        if (count == 0) return false;            // empty
        out = buf[head];
        head = (head + 1) % cap;
        count--;
        return true;
    }
};
```
Cost: O(1) time each, O(cap) space. Note that `head == tail` in BOTH the full and the empty case (Trace 1 shows both), which is why we keep `count`. The other common fix leaves one slot always unused, so full means `(tail + 1) % cap == head`.

### 5. Growing a ring
You cannot just copy `buf` in index order, because the queue may wrap around the end. Allocate `2 * cap`, copy `count` values starting from `head` (slot `(head + i) % cap` goes to new slot `i`), then set `head = 0`, `tail = count`. One grow is O(n); with doubling, enqueue stays O(1) amortized. Real kernels and network cards usually keep the ring fixed and drop or block when full instead.

### 6. A queue on a linked list
Keep `head` and `tail` pointers (lesson 11). Enqueue is `push_back` using `tail`, dequeue is `pop_front`. Both O(1), no capacity limit, but one `new` per value.

### 7. std::queue and std::deque
```cpp
std::queue<int> q;            // FIFO only
q.push(5); q.push(6);
int f = q.front();            // 5
q.pop();                      // returns nothing
std::deque<int> d;            // both ends
d.push_front(1); d.push_back(2);
d.pop_front(); d.pop_back();
bool e = d.empty();
```
All end operations are O(1) (amortized for pushes). Like `std::stack`, `pop` returns nothing, and `front()` or `pop()` on an empty container is undefined behaviour. `std::deque` stores a list of fixed-size array blocks, so it also gives O(1) `d[i]`.

### 8. Deque on a doubly linked list
You write this one in the lab (class `Deque`). Here is the plan, not the code.

A **deque** ("deck", double-ended queue) pushes and pops at both ends in O(1). Each node has `prev` (toward the front) and `next` (toward the back); the deque keeps `head`, `tail` and `count`.

push_back(v), one line: hang a new node after `tail`.
1. Make the new node. Its `prev` is the old tail, its `next` is nobody.
2. If the deque was empty, the new node is also the head. Otherwise the old tail must point forward to it.
3. The new node is the tail now. Count it.

push_front(v) is the mirror: swap the words head and tail, prev and next.

pop_front(out), one line: unhook the head node and free it.
1. Empty: return false.
2. Remember the old head node and copy its value out.
3. The head moves to the next node.
4. If there is no next node, the deque is empty now, so the tail must become null too. Otherwise the new head must forget the old one (no dangling pointer to the freed node).
5. Free the old node and count down.
```cpp
void push_back(int v) {
    // new node, linked back to the old tail
    // empty deque or not? (two different pointers to set)
    // move tail, count
}
bool pop_front(int& out) {
    // empty? report it
    // remember the old head, copy the value out, move head
    // did the deque become empty? (two cases again)
    // free the old node (why last?), count
}
```
pop_back is the mirror of pop_front. front and back read the end node after an empty check. `clear()` walks from the head and frees every node: save the next address before you delete a node, and reset the three fields at the end. Cost: every end operation O(1); print and clear O(n). Dry run: Trace 2.

### 9. BFS preview
Breadth-first search visits nodes level by level: put the start in a queue; repeatedly dequeue a node, visit it, and enqueue its unvisited neighbours. FIFO order is what makes it "level by level". You will use this in the trees and graphs lessons.

### 10. Monotonic deque, sliding window maximum
You write this one in the lab (`windowMax`).

For every window of k consecutive values, report the max. Naive: scan each window, O(n * k). Better: keep a deque of INDICES whose values decrease from front to back.
1. If the front index has left the window, pop it from the front. The window ending at i covers the indices i - k + 1 to i.
2. While the back value is not bigger than `a[i]`, pop it: it is older AND not bigger, so it can never be a max again.
3. Push `i` at the back.
4. Once the first window is full, the front index holds the max of the window ending at i.
```cpp
std::vector<int> windowMax(const std::vector<int>& a, int k) {
    std::deque<int> dq;                    // indices, values decreasing front to back
    std::vector<int> res;
    // for each index i: steps 1 to 4 from the list above
    //     step 1 can remove at most one index, step 2 can remove many
    //     (so which one is an if, and which one is a while?)
    return res;
}
```
Dry run, k = 3, `a = 1 3 -1 -3 5 3 6 7` (deque shows `index(value)`):
```
i=0 a=1   push 0                                   dq=[0(1)]               window not full
i=1 a=3   pop back 0; push 1                       dq=[1(3)]               window not full
i=2 a=-1  push 2                                   dq=[1(3) 2(-1)]         max 3
i=3 a=-3  push 3                                   dq=[1(3) 2(-1) 3(-3)]   max 3
i=4 a=5   drop front 1 (left); pop back 3, 2; push 4   dq=[4(5)]           max 5
i=5 a=3   push 5                                   dq=[4(5) 5(3)]          max 5
i=6 a=6   pop back 5, 4; push 6                    dq=[6(6)]               max 6
i=7 a=7   pop back 6; push 7                       dq=[7(7)]               max 7
i=8: i == n -> loop stops. Answer: 3 3 5 5 6 7
```
Each index enters and leaves the deque at most once, so the total is O(n) time, O(k) space.

### Edge cases
- Empty deque: pop_front, pop_back, front and back return false ("error"); print shows `empty`.
- One element: head and tail are the same node; popping it from EITHER end must null both.
- Fill, empty, fill again: works only if both ends were reset to `nullptr` when it became empty.
- Duplicates in the window: `<=` pops the older equal value, which is fine because the newer one lives longer.
- Negative values: no special case (the dry run has -1 and -3).
- k = 1: every value is its own max. k = n: one answer, the overall max.

### Common mistakes
- Using `vector::erase(begin())` as a queue.
- Forgetting `% cap`, or mixing up full and empty when `head == tail`.
- In a linked deque, emptying it with a pop but leaving the other end pointer dangling.
- Forgetting `head->prev = nullptr` (or `tail->next = nullptr`) after a pop: print or a later pop follows a pointer into freed memory.
- Storing values instead of indices in the window deque, so you cannot tell when the front left the window.
- Popping the front with `if` versus `while`: one step moves the window by one, so `if` is enough; the back needs `while`.

### Cheat sheet
```
ring enqueue   if count==cap full; buf[tail]=x; tail=(tail+1)%cap; count++   O(1)
ring dequeue   if count==0 empty; x=buf[head]; head=(head+1)%cap; count--    O(1)
full / empty   count==cap / count==0   (head==tail in BOTH)
deque push_back   n=new Node{v,tail,null}; empty? head=n : tail->next=n; tail=n  O(1)
deque pop_front   old=head; head=old->next; empty? tail=null : head->prev=null;
                  delete old                                                     O(1)
window max     deque of indices, values decreasing; drop old front; pop back <=  O(n)
BFS            queue: dequeue, visit, enqueue unvisited neighbours    O(nodes + edges)
```

## Do it
Lab: **Deque from scratch**. Implement-it-yourself drill: build `Deque` on a doubly linked list with raw pointers, `new` and `delete` (no `std::list`, `std::deque` or `std::vector` inside the class), then solve `window_max` with a monotonic deque (your own `Deque` or `std::deque`, your choice). Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz. Aim for 6/7 before moving on.

## Interview angle
- "Implement a queue with two stacks" and "design a circular queue" are common OA and phone screen questions.
- Sliding window maximum is the standard monotonic deque problem. Interviewers want the O(n) argument, not just code.
- For backend roles, be ready to say where queues appear: job queues, bounded buffers, back pressure when a queue is full.
- AI-pair: assistants often get the full vs empty check wrong in a ring buffer, or forget to reset both ends of a linked deque. Test "fill, empty, fill again".
