---
id: dsa-linked-lists
title: "Linked lists: build one yourself"
track: dsa
level: 1
minutes: 50
prerequisites: [dsa-memory, dsa-arrays]
skills: [linked-list, raw-pointers, doubly-linked-list, sentinel-node]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Linked lists are inside the tools you will run: the Linux kernel keeps its list of processes in a doubly linked list, and the classic LRU cache (used in CDNs, buffer pools and the machine coding round at the end of this track) is a hash map plus a doubly linked list. In interviews, a linked list question tests one thing: can you move pointers without losing nodes or crashing.

## Picture
![diagram](diagram.d2)
Each node sits at its own address on the heap. Only the `next` arrows tell you the order. Compare with the vector at the bottom, where values sit side by side.

![insert](diagram-insert.d2)
Inserting: always link the new node to the rest of the list first, then point the old node (or head) at it.

![delete](diagram-delete.d2)
Deleting from the middle: skip over the node, then free it.

![doubly](diagram-doubly.d2)
A doubly linked list also has `prev`, so a node you already hold can be removed in O(1).


## 💡 Understand it simply

**🏠 Real-life picture** A linked list is a college treasure hunt. Every chit of paper is hidden in a different spot on campus (one under the canteen bench, one behind the notice board). Each chit has a number written on it, and at the bottom one line: "next chit is at: behind the notice board". The organiser's notebook only says where the FIRST chit is (and, to save time, where the LAST chit is). To reach the 4th chit you must start at the first one and follow the lines. You cannot jump straight to chit 4, because nobody wrote down where it is. The last chit says "next: END".

- `node` = one chit (holds one value and one "next place" line)
- `val` = the number written on the chit
- `next` = the line at the bottom: where the next chit is hidden
- address (0x10, 0x20 ...) = the hiding spot itself (the heap is the whole campus)
- `head` = the notebook line "first chit is at ..."
- `tail` = the notebook line "last chit is at ..." (so adding at the end needs no long walk)
- `nullptr` = "next: END" on the last chit (and "first: none" in the notebook when there are no chits)
- `new Node{...}` = take a fresh chit, write on it, hide it in any free spot
- `delete p` = pick that chit up and throw it in the dustbin (the spot is free again)
- traversal = a student following the hunt chit by chit
- memory leak = a chit still hidden that no line points to: nobody can ever find it, but it still uses a spot

What each operation means in the picture:

```
operation         plain meaning (in the hunt)                                cost
push_front(v)     new chit says "next: old first chit"; notebook first = new  O(1)
push_back(v)      old last chit's "END" becomes the new spot; notebook last   O(1) with tail
                  = new                                                       O(n) without tail
pop_front()       notebook first = second chit; throw the old first chit      O(1)
insert_at(i, v)   walk to chit i-1, new chit takes its line, then it points   O(i)
                  to the new chit
remove(v)         walk with two fingers (prev, curr); prev's line skips curr; O(n) to find,
                  throw curr                                                  O(1) to unlink
find(v)           follow chits, counting, until the number matches            O(n)
size()            read the count kept in the notebook                         O(1)
print()           follow every chit and read each number                      O(n)
clear()           walk the hunt, throw every chit, notebook says "none"       O(n)
```

**🎬 What the program does, step by step**

Trace A builds `3 -> 7 -> 9 -> 12`: three `push_front` calls, then one `push_back`. Each node column shows `[val|next]`. `-` means the node does not exist yet. The made-up addresses come in the order `new` hands them out: 9 lands at 0x10, 7 at 0x20, 3 at 0x30, 12 at 0x40. The list starts empty: `head = null`, `tail = null`, `count = 0`.

```
line                               n     head  tail  | 0x10      0x20      0x30      0x40
push_front(9):
  Node* n = new Node{v, head};     0x10  null  null  | [9|null]  -         -         -
  head = n;                        0x10  0x10  null  | [9|null]  -         -         -
  if (!tail) tail = n;  // yes     0x10  0x10  0x10  | [9|null]  -         -         -
  => head -> 0x10(9) -> null    tail = 0x10, count = 1
push_front(7):
  Node* n = new Node{v, head};     0x20  0x10  0x10  | [9|null]  [7|0x10]  -         -
  head = n;                        0x20  0x20  0x10  | [9|null]  [7|0x10]  -         -
  if (!tail) tail = n;  // no      0x20  0x20  0x10  | [9|null]  [7|0x10]  -         -
  => head -> 0x20(7) -> 0x10(9) -> null    tail = 0x10, count = 2
push_front(3):
  Node* n = new Node{v, head};     0x30  0x20  0x10  | [9|null]  [7|0x10]  [3|0x20]  -
  head = n;                        0x30  0x30  0x10  | [9|null]  [7|0x10]  [3|0x20]  -
  if (!tail) tail = n;  // no      0x30  0x30  0x10  | [9|null]  [7|0x10]  [3|0x20]  -
  => head -> 0x30(3) -> 0x20(7) -> 0x10(9) -> null    tail = 0x10, count = 3
push_back(12):
  Node* n = new Node{v, nullptr};  0x40  0x30  0x10  | [9|null]  [7|0x10]  [3|0x20]  [12|null]
  if (!tail) ...  // no -> else    0x40  0x30  0x10  | [9|null]  [7|0x10]  [3|0x20]  [12|null]
  tail->next = n;                  0x40  0x30  0x10  | [9|0x40]  [7|0x10]  [3|0x20]  [12|null]
  tail = n;                        0x40  0x30  0x40  | [9|0x40]  [7|0x10]  [3|0x20]  [12|null]
  => head -> 0x30(3) -> 0x20(7) -> 0x10(9) -> 0x40(12) -> null    tail = 0x40, count = 4
```

Look at push_back: only TWO cells change (the old tail's `next`, then `tail` itself). Nothing walks the list, because `tail` already knew where 9 was.

Trace B deletes from that list: first 7 (a middle node), then 3 (the head), then 12 (the tail). The search loop is `while (curr != nullptr && curr->val != v) { prev = curr; curr = curr->next; }`. A "move on" round shows the state AFTER `prev = curr; curr = curr->next;`. A "stop" round is the check that ends the loop. `freed` means `delete` gave that memory back; nobody may touch it again.

```
line                               prev  curr  head  tail  | 0x10      0x20      0x30      0x40
remove(7):
  prev = nullptr; curr = head;     null  0x30  0x30  0x40  | [9|0x40]  [7|0x10]  [3|0x20]  [12|null]
  round 1: 3 != 7 -> move on       0x30  0x20  0x30  0x40  | [9|0x40]  [7|0x10]  [3|0x20]  [12|null]
  round 2: 7 == 7 -> stop          0x30  0x20  0x30  0x40  | [9|0x40]  [7|0x10]  [3|0x20]  [12|null]
  prev->next = curr->next;         0x30  0x20  0x30  0x40  | [9|0x40]  [7|0x10]  [3|0x10]  [12|null]
  if (curr == tail) ...  // no     0x30  0x20  0x30  0x40  | [9|0x40]  [7|0x10]  [3|0x10]  [12|null]
  delete curr; count--;            0x30  0x20  0x30  0x40  | [9|0x40]  freed     [3|0x10]  [12|null]
  => head -> 0x30(3) -> 0x10(9) -> 0x40(12) -> null    tail = 0x40, count = 3
remove(3):
  prev = nullptr; curr = head;     null  0x30  0x30  0x40  | [9|0x40]  freed     [3|0x10]  [12|null]
  round 1: 3 == 3 -> stop          null  0x30  0x30  0x40  | [9|0x40]  freed     [3|0x10]  [12|null]
  head = curr->next;  // prev null null  0x30  0x10  0x40  | [9|0x40]  freed     [3|0x10]  [12|null]
  if (curr == tail) ...  // no     null  0x30  0x10  0x40  | [9|0x40]  freed     [3|0x10]  [12|null]
  delete curr; count--;            null  0x30  0x10  0x40  | [9|0x40]  freed     freed     [12|null]
  => head -> 0x10(9) -> 0x40(12) -> null    tail = 0x40, count = 2
remove(12):
  prev = nullptr; curr = head;     null  0x10  0x10  0x40  | [9|0x40]  freed     freed     [12|null]
  round 1: 9 != 12 -> move on      0x10  0x40  0x10  0x40  | [9|0x40]  freed     freed     [12|null]
  round 2: 12 == 12 -> stop        0x10  0x40  0x10  0x40  | [9|0x40]  freed     freed     [12|null]
  prev->next = curr->next;         0x10  0x40  0x10  0x40  | [9|null]  freed     freed     [12|null]
  if (curr == tail) tail = prev;   0x10  0x40  0x10  0x10  | [9|null]  freed     freed     [12|null]
  delete curr; count--;            0x10  0x40  0x10  0x10  | [9|null]  freed     freed     freed
  => head -> 0x10(9) -> null    tail = 0x10, count = 1
```

After each `delete curr;` the variable `curr` still holds the old address (0x20, 0x30, 0x40). That is a dangling pointer: the number is still there, but the chit is in the dustbin. Never read through it.

If remove(12) skipped `if (curr == tail) tail = prev;`, tail would still say 0x40, a freed node. The next `push_back` would run `tail->next = n` on freed memory: undefined behaviour, and the new node would never be reachable from head.

If remove(3) used `prev->next = curr->next;` without the `prev == nullptr` head case, it would dereference a null pointer and crash, because the head has no node before it.

If push_front(3) were written as `Node* n = new Node{3, nullptr}; head = n; n->next = head;` (head moved BEFORE the link), node 0x30 would point at itself, and 7 and 9 would be lost forever: a memory leak, plus a print loop that never ends.

## Learn

**Step 1: the problem.** A `std::vector` keeps values side by side in one block. Reading `v[i]` is instant, but adding at the FRONT slides every value one slot right: with 1,000,000 values, one `insert(v.begin(), x)` moves 1,000,000 ints.

"Leave gaps in the array" only delays this: the gaps fill up and you slide again.

**Step 2: the better idea.** Stop keeping values side by side. Put each value in its own small box anywhere in memory, and write inside each box the address of the next box. To add a value at the front you only write two addresses, no matter how long the list is.

**Words you need**
- **pointer**: a variable that holds an address. `Node* p` holds the address of a `Node`.
- `p->val` means "go to the box at address p and read its `val`". It is the same as `(*p).val`.
- **nullptr**: the special address that means "no box". Following it (`nullptr->val`) crashes the program.
- **heap**: the big pool of memory that `new` takes from and `delete` gives back to.
- **node**: one box: a value plus a `next` pointer.

```cpp
struct Node {
    int val;
    Node* next;   // address of the next node, or nullptr at the end
};
Node* head = nullptr;   // first node; nullptr means the list is empty
Node* tail = nullptr;   // last node; nullptr when empty
int count = 0;          // number of nodes, kept up to date by every method
```

**Step 3: traversal (walking the list).** One line: visit every node from head to the end.
1. Start a pointer `c` at `head`.
2. While `c` is not `nullptr`, use `c->val`, then jump: `c = c->next`.
3. When `c` becomes `nullptr` you have passed the last node, so the loop stops.
```cpp
for (Node* c = head; c != nullptr; c = c->next)
    std::cout << c->val << "\n";
```
Cost: O(n) time, O(1) extra space.

**Step 4: push_front(v).** Put v before the current first node.
1. Make the new node and point it at the old head right away: `new Node{v, head}`.
2. Move head to the new node.
3. If the list was empty, the new node is also the tail.
```cpp
void push_front(int v) {
    Node* n = new Node{v, head};   // link first ...
    head = n;                      // ... then move head
    if (tail == nullptr) tail = n;
    count++;
}
```
Cost: O(1), whatever the length.

**Step 5: push_back(v).** Put v after the current last node. The naive way walks from head to the last node every time: O(n). With a `tail` pointer it is O(1):
1. Make the new node with `next = nullptr` (it will be the last one).
2. Empty list: head and tail both become the new node.
3. Otherwise hook it on: `tail->next = n`, then move `tail = n`.
```cpp
void push_back(int v) {
    Node* n = new Node{v, nullptr};
    if (tail == nullptr) { head = tail = n; }
    else { tail->next = n; tail = n; }
    count++;
}
```
Cost: O(1) time, O(1) space.

**Step 6: pop_front(out).** Remove the first node and give back its value.
1. Empty list: return false, change nothing.
2. Remember the old head in a temporary pointer and copy its value out.
3. Move head to the second node.
4. If head became `nullptr`, the list is empty, so `tail = nullptr` too.
5. `delete` the old head (from the temporary), `count--`.
```cpp
bool pop_front(int& out) {
    if (head == nullptr) return false;
    Node* old = head;
    out = old->val;
    head = old->next;
    if (head == nullptr) tail = nullptr;
    delete old;
    count--;
    return true;
}
```
Cost: O(1).

**Step 7: insert_at(index, v).** Put v so it ends up at position `index` (0-based). Valid indices are 0 to `size()` inclusive.
1. Index out of range: return false.
2. `index == 0`: this is push_front. `index == count`: this is push_back (tail must move).
3. Otherwise walk `index - 1` steps from head to reach the node BEFORE the spot, call it `p`.
4. Link in this order: `p->next = new Node{v, p->next};`. The new node grabs `p->next` first, then p points at it.
```cpp
Node* p = head;
for (int k = 0; k < index - 1; k++) p = p->next;
p->next = new Node{v, p->next};
count++;
```
Cost: O(index) to walk, O(1) to link.

**Step 8: remove(v).** Delete the first node holding v (Trace B shows every line).
1. Walk with two pointers: `prev` (the node before) and `curr` (the node being checked).
2. Stop when `curr->val == v`, or when `curr` is `nullptr` (not found: return false).
3. Unlink: if `prev` is `nullptr`, curr is the head, so `head = curr->next`. Else `prev->next = curr->next`.
4. If `curr == tail`, the tail moves back: `tail = prev`.
5. `delete curr; count--;`
```cpp
bool remove(int v) {
    Node* prev = nullptr;
    Node* curr = head;
    while (curr != nullptr && curr->val != v) { prev = curr; curr = curr->next; }
    if (curr == nullptr) return false;
    if (prev == nullptr) head = curr->next;
    else prev->next = curr->next;
    if (curr == tail) tail = prev;
    delete curr;
    count--;
    return true;
}
```
Cost: O(n) to find, O(1) to unlink. Removing the only node works too: head and tail both become `nullptr`.

**Step 9: find, size, print.**
- `find(v)`: walk with a counter `i`; return `i` at the first match, `-1` after the loop. O(n).
- `size()`: return `count`. O(1), because every method updates it.
- `print()`: values joined by `" -> "` (for example `3 -> 7 -> 9`), or `empty`. Print the arrow only when `c->next != nullptr`. O(n).

**Step 10: clear() and the destructor.** Every `new` needs exactly one `delete`.
```cpp
void clear() {
    Node* c = head;
    while (c != nullptr) {
        Node* nxt = c->next;   // save BEFORE delete
        delete c;
        c = nxt;
    }
    head = tail = nullptr;
    count = 0;
}
```
Cost: O(n). The destructor `~SinglyList() { clear(); }` runs it when the list goes away. The lab class forbids copies: two lists sharing nodes would delete them twice (a double free).

**Step 11: doubly linked list and sentinel.**
- **Doubly linked**: each node also has `prev`. Removing a node x you already hold is O(1), no search: `x->prev->next = x->next; x->next->prev = x->prev; delete x;`. Inserting x between a and b takes 4 writes: `x->prev = a; x->next = b;` first, then `a->next = x; b->prev = x;`. Lesson 14 and the LRU cache use it.
- **Sentinel (dummy) head**: a fake node before the real first one. "Delete the head" becomes "delete after dummy", so the head special case disappears.

**Vector or list?**

| Operation | vector | singly list (head + tail) |
|---|---|---|
| read index i | O(1) | O(i), walk from head |
| insert/remove at front | O(n), shifts | O(1) |
| insert/remove after a node you hold | O(n), shifts | O(1) |
| push at back | O(1) amortized | O(1) with tail, O(n) without |
| memory | one block, cache friendly | scattered, one extra pointer per node |

Vectors usually win (the CPU cache loves side-by-side memory). Lists win when you hold node pointers and splice often.

**Edge cases and what the code does**
- Empty list: `pop_front` returns false ("error"), `remove` returns false ("not found"), `find` returns -1, `print` prints `empty`, `insert_at(0, v)` works, `insert_at(1, v)` is "error".
- One node: head and tail are the same node. Removing it must set BOTH to `nullptr`.
- Duplicates: `remove(v)` and `find(v)` act on the FIRST match only.
- Negative values: no special case, they are just values.
- Removing the tail: tail must move back to `prev`, or the next push_back writes into freed memory.

**Common mistakes**
- Losing the rest of the list: doing `p->next = n` before `n->next = p->next`.
- Dereferencing `nullptr`: reading `curr->next` or `curr->val` without checking `curr` first.
- Forgetting the head case in remove (no `prev`), which crashes on `prev->next`.
- Not updating `tail` when you remove the last node or the list becomes empty.
- Forgetting `delete` (a leak), or deleting a node and then reading `node->next` (use after free). Save `next` first.
- Forgetting `count++` / `count--` in one method, so `size()` lies.
- Walking with `head` itself instead of a separate pointer: the start of the list is lost.

**Cheat sheet**
```
struct Node { int val; Node* next; };      head, tail, count
traverse      for (c = head; c; c = c->next)          O(n)
push_front    n = new Node{v, head}; head = n          O(1)
push_back     tail->next = n; tail = n (empty: both)   O(1) with tail
pop_front     old = head; head = head->next; delete    O(1)  (empty after? tail = null)
insert_at i   walk i-1 steps; p->next = new{v, p->next} O(i)
remove v      prev/curr walk, unlink, fix tail, delete O(n)
find / print  walk                                     O(n)
size          return count                             O(1)
clear         save next, delete, repeat                O(n)
doubly: unlink known x in O(1); dummy head kills the head special case
```

## Do it
Lab: **Singly linked list from scratch**. This is an implement-it-yourself drill: write `push_front`, `push_back`, `pop_front`, `insert_at`, `remove`, `find`, `size`, `print` and `clear` with raw pointers, `new` and `delete` (no `std::list`). Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz in quiz.yaml. Aim for 6/7 before moving on.

## Interview angle
- Expect "implement a linked list" or "delete a node" in campus OAs and phone screens, often on a plain text editor with no compiler help.
- Interviewers listen for edge cases said out loud: empty list, one node, head, tail.
- Draw boxes and arrows before coding. Saying "I save next before I delete" is exactly what they want to hear.
- AI-pair: assistants often forget the tail update or the head case in delete. Test with a one-node list and a delete-the-last-node case.
- Know why LRU uses a doubly linked list: O(1) unlink of a known node. See interview.md.
