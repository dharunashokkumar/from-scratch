---
id: dsa-linked-list-patterns
title: "Linked list patterns: reverse, middle, cycle, merge"
track: dsa
level: 2
minutes: 50
prerequisites: [dsa-linked-lists]
skills: [list-reversal, fast-slow-pointers, cycle-detection, merge-sorted-lists]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Five small patterns cover most linked list interview questions: reverse, middle, cycle, n-th from end and merge. The same ideas show up in real systems: Floyd's cycle check finds loops in "follow the next pointer" data (a corrupted free list, a chain of redirects, a symlink loop), and merging sorted runs is the heart of merge sort and of how log-structured databases combine sorted files.

## Picture
![diagram](diagram.d2)
Reversing: watch one `next` arrow flip per loop while `prev` and `curr` walk forward together.

![cycle](diagram-cycle.d2)
Floyd's algorithm: follow the two tables. Phase 1 finds a meeting point, phase 2 finds where the loop starts.

![merge](diagram-merge.d2)
Merging: the tail pointer stitches the smaller node onto the result each step. No new nodes are created.


## 💡 Understand it simply

**🏠 Real-life picture** Think of the "rail gaadi" game in a school ground. Kids stand in a line, and each kid holds the shirt of exactly one kid: the next one in the train. Nobody knows the whole line; each kid only knows whom they hold. The PE teacher only knows who stands first. Every pattern in this lesson is a trick the teacher plays with this line without making any kid move to a new spot.

- `node` = one kid (a value: the kid's roll number)
- `next` = "whom I am holding"; `nullptr` = the last kid, holding nobody
- `head` = the kid the teacher points at as "first"
- reverse = every kid lets go and holds the kid BEHIND them instead; the old last kid becomes the new first
- `prev` = the kid who has already turned around; `curr` = the kid turning now; `nxt` = the teacher's finger on the next kid, so the rest of the line is not lost when `curr` lets go
- `slow` / `fast` = two monitors walking along the line, one passing 1 kid per step, the other 2 kids per step
- cycle = the last kid grabs a kid in the middle instead of nobody: the line becomes a loop, walking never ends
- merge = two lines, each sorted by roll number, join into one at the gate; `tail` = the last kid of the new line, who grabs the smaller front kid each time
- `dummy` = a cone the teacher puts down to start the new line, so even the first kid has "someone" to be grabbed by; the real line starts at `dummy.next`

The patterns and what they cost:

```
pattern              plain meaning                                        time      extra space
reverse (loop)       each node's next flips to the node behind it         O(n)      O(1)
reverse (recursion)  reverse the rest first, then hook me at its end      O(n)      O(n) stack
middle               fast walks 2, slow walks 1; fast at end -> slow mid  O(n)      O(1)
has cycle (Floyd)    in a loop fast gains 1 node per step, catches slow   O(n)      O(1)
cycle start          after meeting: one from head + slow, both 1 step     O(n)      O(1)
remove n-th from end fast goes n ahead, both walk; slow stops before it   O(n)      O(1)
merge two sorted     tail takes the smaller front node each round         O(n + m)  O(1)
hash set of seen     remember every node address (cycle check)            O(n)      O(n)
```

**🎬 What the program does, step by step**

Trace 1: reverse `1 -> 2 -> 3 -> 4`, nodes at 0x10, 0x20, 0x30, 0x40. Each node column shows `[val|next]`. `nxt` is declared inside the loop body; its column shows the value from the latest round (`-` before it exists). Loop: `while (curr != nullptr) { Node* nxt = curr->next; curr->next = prev; prev = curr; curr = nxt; }`

```
line                          prev  curr  nxt   | 0x10      0x20      0x30      0x40
prev = nullptr; curr = head;  null  0x10  -     | [1|0x20]  [2|0x30]  [3|0x40]  [4|null]
round 1: curr != null         null  0x10  -     | [1|0x20]  [2|0x30]  [3|0x40]  [4|null]
  Node* nxt = curr->next;     null  0x10  0x20  | [1|0x20]  [2|0x30]  [3|0x40]  [4|null]
  curr->next = prev;          null  0x10  0x20  | [1|null]  [2|0x30]  [3|0x40]  [4|null]
  prev = curr;                0x10  0x10  0x20  | [1|null]  [2|0x30]  [3|0x40]  [4|null]
  curr = nxt;                 0x10  0x20  0x20  | [1|null]  [2|0x30]  [3|0x40]  [4|null]
round 2: curr != null         0x10  0x20  0x20  | [1|null]  [2|0x30]  [3|0x40]  [4|null]
  Node* nxt = curr->next;     0x10  0x20  0x30  | [1|null]  [2|0x30]  [3|0x40]  [4|null]
  curr->next = prev;          0x10  0x20  0x30  | [1|null]  [2|0x10]  [3|0x40]  [4|null]
  prev = curr;                0x20  0x20  0x30  | [1|null]  [2|0x10]  [3|0x40]  [4|null]
  curr = nxt;                 0x20  0x30  0x30  | [1|null]  [2|0x10]  [3|0x40]  [4|null]
round 3: curr != null         0x20  0x30  0x30  | [1|null]  [2|0x10]  [3|0x40]  [4|null]
  Node* nxt = curr->next;     0x20  0x30  0x40  | [1|null]  [2|0x10]  [3|0x40]  [4|null]
  curr->next = prev;          0x20  0x30  0x40  | [1|null]  [2|0x10]  [3|0x20]  [4|null]
  prev = curr;                0x30  0x30  0x40  | [1|null]  [2|0x10]  [3|0x20]  [4|null]
  curr = nxt;                 0x30  0x40  0x40  | [1|null]  [2|0x10]  [3|0x20]  [4|null]
round 4: curr != null         0x30  0x40  0x40  | [1|null]  [2|0x10]  [3|0x20]  [4|null]
  Node* nxt = curr->next;     0x30  0x40  null  | [1|null]  [2|0x10]  [3|0x20]  [4|null]
  curr->next = prev;          0x30  0x40  null  | [1|null]  [2|0x10]  [3|0x20]  [4|0x30]
  prev = curr;                0x40  0x40  null  | [1|null]  [2|0x10]  [3|0x20]  [4|0x30]
  curr = nxt;                 0x40  null  null  | [1|null]  [2|0x10]  [3|0x20]  [4|0x30]
round 5: curr null -> stop    0x40  null  null  | [1|null]  [2|0x10]  [3|0x20]  [4|0x30]
return prev;  -> new head 0x40:  4 -> 3 -> 2 -> 1 -> null
```

Exactly one `next` changes per round (the `curr->next = prev;` line). After round 4 every arrow points backwards, and `prev` holds the old last node, which is the new head.

Trace 2: middle with slow and fast. Loop: `while (fast != nullptr && fast->next != nullptr) { slow = slow->next; fast = fast->next->next; }` The values are the node values.

```
list 1 2 3 4 5 (odd length)
start: slow=1 fast=1
check 1: ok, move -> slow=2 fast=3
check 2: ok, move -> slow=3 fast=5
check 3: fast=5 but fast->next is null -> stop, answer slow=3

list 1 2 3 4 (even length)
start: slow=1 fast=1
check 1: ok, move -> slow=2 fast=3
check 2: ok, move -> slow=3 fast=null
check 3: fast is null -> stop, answer slow=3   (the SECOND middle, as the lab wants)
```

Trace 3: Floyd on the lab's sample, values `3 2 0 -4 7` at indices 0 to 4 (0x10 to 0x50), and the last node 7 points back to index 1 (value 2). So the walk goes 3, 2, 0, -4, 7, 2, 0, -4, 7, 2 ... forever. Each cell is `address(index, value)`. Phase 1 loop: `while (fast && fast->next) { slow = slow->next; fast = fast->next->next; if (slow == fast) break; }`

```
step    slow              fast              same address?
start   0x10(i0,3)        0x10(i0,3)        (not checked)
1       0x20(i1,2)        0x30(i2,0)        no
2       0x30(i2,0)        0x50(i4,7)        no
3       0x40(i3,-4)       0x30(i2,0)        no      (fast went 7 -> 2 -> 0, round the loop)
4       0x50(i4,7)        0x50(i4,7)        YES -> stop phase 1
phase 2: p = head, slow stays at the meeting point; both move 1 step per round
start   0x10(i0,3)        0x50(i4,7)        no
1       0x20(i1,2)        0x20(i1,2)        YES -> stop, cycle starts at index 1
```

In phase 2 the left column is `p`, the middle column is `slow`. Here mu (steps from head to the loop start) is 1, and after phase 1 slow is also exactly 1 step away from the loop start (7 -> 2), so they meet there.

Trace 4: merge `a = 1 2 4` (0x10, 0x20, 0x30) with `b = 1 3 4` (0x40, 0x50, 0x60). Tags: `1a` is the node 1 from list a, `1b` is node 1 from list b. The last column follows `next` pointers from the dummy, exactly as they are in memory after the round. Loop: `while (a && b) { take the smaller (a on ties); tail->next = it; advance that list; tail = tail->next; }`

```
line                          a     b     tail  chain from dummy (exact, following next)
tail = &dummy;                0x10  0x40  dummy dummy
round 1: a 1 <= b 1, take a   0x20  0x40  0x10  dummy -> 1a -> 2a -> 4a
round 2: a 2 > b 1, take b    0x20  0x50  0x40  dummy -> 1a -> 1b -> 3b -> 4b
round 3: a 2 <= b 3, take a   0x30  0x50  0x20  dummy -> 1a -> 1b -> 2a -> 4a
round 4: a 4 > b 3, take b    0x30  0x60  0x50  dummy -> 1a -> 1b -> 2a -> 3b -> 4b
round 5: a 4 <= b 4, take a   null  0x60  0x30  dummy -> 1a -> 1b -> 2a -> 3b -> 4a
round 6: a is null -> stop    null  0x60  0x30  dummy -> 1a -> 1b -> 2a -> 3b -> 4a
tail->next = a ? a : b;       null  0x60  0x30  dummy -> 1a -> 1b -> 2a -> 3b -> 4a -> 4b
return dummy.next: 0x10(1) -> 0x40(1) -> 0x20(2) -> 0x50(3) -> 0x30(4) -> 0x60(4) -> null
```

Everything up to `tail` is the finished result. The part after `tail` is old wiring (for example `1a -> 2a` in round 1); the next round overwrites `tail->next`, so it never leaks into the answer. No new node was made: only `next` fields changed.

Without saving `nxt` first, round 1 of the reverse would run `curr->next = prev` and set 0x10's next to null: nodes 2, 3 and 4 are lost forever (a leak), and the "reversed" list is just `1`.

With `while (fast->next)` (no `fast != nullptr` check), the even list 1 2 3 4 crashes at check 3, because fast is already null and `fast->next` reads through a null pointer.

Without the dummy in merge, round 1 has no `tail` to attach to, so you need a special "pick the first head" branch before the loop, and forgetting it returns a list that starts in the wrong place.

## Learn

**Step 1: the problem.** A singly linked list only has `next` arrows. You cannot go backwards, you cannot jump to index i, and you do not know the length until you walk it. Yet interviewers ask: reverse it, find the middle, find a loop, remove the n-th node from the end, merge two sorted lists.

**Step 2: the naive way.** Copy every value (or node pointer) into a `std::vector`, solve the easy array problem, then rebuild. It works, but it costs O(n) extra memory, and the interviewer will say "now do it in O(1) extra space". For a cycle, the naive way is a hash set of visited addresses: also O(n) memory.

**Step 3: the better idea.** Use a few extra pointers that walk the list at the same time: `prev` / `curr` / `nxt` for reversing, `slow` / `fast` for distances, and a `dummy` node so the head is never a special case. Each pattern below is O(n) time and O(1) extra space.

Words: **in place** means we reuse the existing nodes and only change `next` fields. **Dummy (sentinel) node**: a fake node placed before the real head, so "the node before the head" exists.

**Pattern 1: reverse (iterative).** Turn every `next` arrow around; return the new head.
1. `prev = nullptr` (the reversed part is empty), `curr = head`.
2. Save the rest: `nxt = curr->next`.
3. Flip: `curr->next = prev`.
4. Step both forward: `prev = curr; curr = nxt;`.
5. When `curr` is `nullptr`, `prev` is the new head.
```cpp
Node* reverse(Node* head) {
    Node* prev = nullptr;
    Node* curr = head;
    while (curr != nullptr) {
        Node* nxt = curr->next;   // 1. save
        curr->next = prev;        // 2. flip
        prev = curr;              // 3. advance prev
        curr = nxt;               // 4. advance curr
    }
    return prev;                  // new head (nullptr for an empty list)
}
```
Cost: O(n) time (each node flipped once), O(1) space. Dry run: Trace 1 above.

A recursive version reverses the rest first, then hooks the current node at its end:
```cpp
Node* reverseRec(Node* head) {
    if (head == nullptr || head->next == nullptr) return head;
    Node* newHead = reverseRec(head->next);
    head->next->next = head;   // the node after me now points back at me
    head->next = nullptr;
    return newHead;
}
```
Cost: O(n) time, but O(n) call stack space. A list of a million nodes can overflow the stack, so prefer the loop.

**Pattern 2: middle with slow and fast.** `slow` moves 1 node per step, `fast` moves 2. When fast falls off the end, slow has walked half as far.
1. Both start at head.
2. While `fast != nullptr && fast->next != nullptr`: `slow = slow->next; fast = fast->next->next;`.
3. Return slow.
```cpp
Node* middle(Node* head) {
    Node* slow = head;
    Node* fast = head;
    while (fast != nullptr && fast->next != nullptr) {
        slow = slow->next;
        fast = fast->next->next;
    }
    return slow;   // second middle for even length; nullptr for empty
}
```
Cost: O(n) time, O(1) space. Odd length 5 gives node 3; even length 4 gives node 3 (the second middle), as Trace 2 shows. The check `fast != nullptr` must come first: `&&` stops early, so `fast->next` is never read through a null pointer.

**Pattern 3: cycle check (Floyd's tortoise and hare).**
1. Same walk as the middle, but after each move check `slow == fast` (compare ADDRESSES, not values).
2. If fast reaches `nullptr`, there is no loop: return false.
3. If they ever point at the same node, there is a loop: return true.

Why they must meet: once both are inside the loop, think of the gap from slow forward to fast. Each step slow adds 1 and fast adds 2, so the gap shrinks by exactly 1. It cannot jump over 0, so it reaches 0: they meet within one lap.
```cpp
bool hasCycle(Node* head) {
    Node* slow = head;
    Node* fast = head;
    while (fast != nullptr && fast->next != nullptr) {
        slow = slow->next;
        fast = fast->next->next;
        if (slow == fast) return true;
    }
    return false;
}
```
Cost: O(n) time, O(1) space.

**Pattern 4: where does the cycle start?** Let `mu` be the steps from head to the loop start and `L` the loop length. When they meet, fast has walked twice as far as slow, and the extra distance is a whole number of laps. Working that out shows: from the meeting point, walking `mu` more steps lands exactly on the loop start. So:
1. Run phase 1 until `slow == fast` (if fast hits `nullptr`, return -1).
2. Put `p` at head. Move `p` and `slow` 1 step each until they are equal.
3. That node is the loop start. The lab wants its index, so count the steps of `p`.
```cpp
int cycleStart(Node* head) {
    Node* slow = head; Node* fast = head;
    while (fast != nullptr && fast->next != nullptr) {
        slow = slow->next; fast = fast->next->next;
        if (slow == fast) {
            Node* p = head; int idx = 0;
            while (p != slow) { p = p->next; slow = slow->next; idx++; }
            return idx;
        }
    }
    return -1;
}
```
Cost: O(n) time, O(1) space. Trace 3 meets at index 4, then finds index 1.

**Pattern 5: remove the n-th node from the end, one pass.**
1. Put a dummy before head. Start `fast` and `slow` at the dummy.
2. Move `fast` n steps. Now there is a gap of n nodes.
3. Move both until `fast->next == nullptr`. Now `slow` is just before the target.
4. Unlink `slow->next`, `delete` it, return `dummy.next` (the head may have changed).
```cpp
Node* removeNthFromEnd(Node* head, int n) {
    Node dummy{0, head};
    Node* fast = &dummy; Node* slow = &dummy;
    for (int i = 0; i < n; i++) fast = fast->next;
    while (fast->next != nullptr) { fast = fast->next; slow = slow->next; }
    Node* gone = slow->next;
    slow->next = gone->next;
    delete gone;
    return dummy.next;
}
```
Dry run on `1 2 3 4 5`, n = 2: fast moves to 2; then both move 3 times (fast 3, 4, 5; slow 1, 2, 3); fast->next is null, stop. slow is 3, so node 4 is removed: `1 2 3 5`. With n = 5 (the head), fast ends on 5 at once, slow stays on the dummy, and the dummy makes it normal. Cost: O(n), O(1).

**Pattern 6: merge two sorted lists.** Relink nodes, no new nodes.
1. A dummy node and `tail = &dummy`.
2. While both lists have nodes, attach the smaller front node (take `a` on ties), advance that list, advance `tail`.
3. Attach whatever is left: `tail->next = a ? a : b`.
```cpp
Node* mergeSorted(Node* a, Node* b) {
    Node dummy{0, nullptr};
    Node* tail = &dummy;
    while (a != nullptr && b != nullptr) {
        if (a->val <= b->val) { tail->next = a; a = a->next; }
        else                  { tail->next = b; b = b->next; }
        tail = tail->next;
    }
    tail->next = (a != nullptr) ? a : b;   // the leftover is already sorted
    return dummy.next;
}
```
Cost: O(n + m) time, O(1) extra space. `<=` keeps equal values from `a` first, which makes the merge **stable** (equal items keep their original order). Dry run: Trace 4.

**Pattern 7: palindrome list** (combines the others). Find the middle, reverse the second half, compare the halves node by node, then reverse it back so the caller's list is unchanged. O(n) time, O(1) space.

**Edge cases and what the code does**
- Empty list (`head == nullptr`): reverse returns nullptr, middle returns nullptr ("empty"), hasCycle false, cycleStart -1.
- One node: reverse returns it, middle is it. A one-node self loop (`pos = 0`): fast moves 2 and lands on the same node, so the cycle is found, start index 0.
- Duplicates: cycle checks compare addresses, so two nodes holding 7 are never confused. Merge with ties takes `a` first.
- Negative values: no special case (the sample has -4).
- remove_nth with n equal to the length removes the head; the dummy handles it.

**Common mistakes**
- Flipping `curr->next` before saving it: the rest of the list is lost.
- Writing `while (fast->next)` without checking `fast` first: crash on even length.
- Comparing values instead of addresses in a cycle check.
- Forgetting the dummy, then crashing when asked to remove the head.
- Returning `head` instead of `prev` after reversing (that is now the LAST node).
- Freeing a list that still has a cycle: the free loop comes back to deleted nodes. Break the loop first (the lab's `main()` does this).

**Cheat sheet**
```
reverse       prev=null; curr=head; loop { nxt=curr->next; curr->next=prev; prev=curr; curr=nxt }
              return prev                                  O(n) time, O(1) space
middle        slow 1 step, fast 2 steps, while (fast && fast->next); return slow   O(n), O(1)
has cycle     same walk, if (slow == fast) -> true; fast hits null -> false       O(n), O(1)
cycle start   after meeting: p=head; move p and slow 1 step until equal          O(n), O(1)
n-th from end dummy; fast n ahead; both until fast->next==null; unlink slow->next O(n), O(1)
merge         dummy + tail; take smaller (a on ties); tail->next = leftover     O(n+m), O(1)
palindrome    middle + reverse second half + compare + reverse back            O(n), O(1)
```

## Do it
Lab: **Linked list patterns**. Implement-it-yourself drill: write `reverse`, `middle`, `hasCycle`, `cycleStart`, `removeNthFromEnd` and `mergeSorted` with raw pointers. `main()` builds each list from the input, makes the cycle for you, prints the result and frees memory. Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 8-question quiz in quiz.yaml. Aim for 7/8 before moving on.

## Interview angle
- "Reverse a linked list" is one of the most asked warm-ups in campus OAs and phone screens. Be able to write it in under 2 minutes with no bugs.
- Interviewers want O(1) extra space for cycle and middle. Say why fast and slow must meet, not just that they do.
- Talk through n = 0, n = 1, even length, and "remove the head" before you code.
- AI-pair: assistants often get the loop condition of fast and slow wrong, or forget the dummy. Trace a 1-node and a 2-node list by hand.
- Follow-ups combine patterns: palindrome list, reorder list, reverse in groups of k. See interview.md.
