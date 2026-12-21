# Interview: Linked lists

### Q: Remove every node with value `val` from a singly linked list and return the new head.
**Mode:** no-ai

Use a dummy node in front of the head so the head is not a special case. Walk with `prev` starting at the dummy. If `prev->next` holds `val`, unlink it and delete it, but do NOT move `prev` (the new `prev->next` may also hold `val`). Otherwise move `prev` forward. Return `dummy.next`.
Time O(n), one pass. Extra space O(1).

```cpp
Node* removeAll(Node* head, int val) {
    Node dummy{0, head};
    Node* prev = &dummy;
    while (prev->next != nullptr) {
        if (prev->next->val == val) {
            Node* gone = prev->next;
            prev->next = gone->next;
            delete gone;
        } else {
            prev = prev->next;
        }
    }
    return dummy.next;
}
```

**Follow-ups:**
- What if every node holds `val`? (The loop deletes them all and returns nullptr.)
- Write it without a dummy node. Which extra loop do you need at the start?
- The dummy lives on the stack here. Why must you not `delete` it?

### Q: You get a pointer to a node in the middle of a singly linked list, but not the head. Delete that node.
**Mode:** no-ai

You cannot reach the node before it, so you cannot unlink it. Trick: copy the next node's value into this node, then unlink and delete the next node instead. The list now looks as if this node was removed.

```cpp
void deleteGiven(Node* node) {      // node is not the tail
    Node* nxt = node->next;
    node->val = nxt->val;
    node->next = nxt->next;
    delete nxt;
}
```
O(1) time and space.

**Follow-ups:**
- Why does this fail when the node is the tail?
- If other code holds a pointer to the next node, what breaks? (That pointer now dangles.)
- How would a doubly linked list make this a normal O(1) delete?

### Q: An AI assistant wrote `remove(v)` for a list with head and tail. Review it.
**Mode:** ai-pair

```cpp
bool remove(int v) {
    Node* prev = head;
    Node* curr = head->next;
    while (curr && curr->val != v) { prev = curr; curr = curr->next; }
    if (!curr) return false;
    prev->next = curr->next;
    delete curr;
    count--;
    return true;
}
```
How to verify: run it on an empty list, on a one-node list, on "remove the head", and on "remove the tail, then push_back".
Bugs found:
1. Empty list: `head->next` dereferences nullptr and crashes.
2. The head is never checked, so `remove(head value)` returns false or removes a later copy.
3. Removing the last node leaves `tail` pointing at freed memory; the next `push_back` writes to it.

Fix: start with `prev = nullptr; curr = head;`, handle `prev == nullptr` with `head = curr->next`, and add `if (curr == tail) tail = prev;`. A good prompt back to the AI: "Handle the empty list, the head node and the tail pointer. Add tests for each."

**Follow-ups:**
- Which sanitizer flag would catch bug 3 fast? (`-fsanitize=address` reports heap-use-after-free.)
- Rewrite it with a dummy node. Which bugs disappear?

### Q: Why does an LRU cache use a hash map plus a doubly linked list?
**Mode:** no-ai

The list keeps keys in order of use: most recent at the front, least recent at the back. On every get or put the key moves to the front; on overflow the back node is evicted. The hash map stores key to node pointer, so we find the node in O(1). Because the node has `prev`, we unlink it in O(1) without searching. Both operations are O(1). A singly linked list would need the previous node, which is an O(n) search. A vector would need O(n) shifting.

**Follow-ups:**
- Why keep the key inside the node too? (To erase it from the map on eviction.)
- How do dummy head and dummy tail nodes simplify the code?
- What changes for an LFU cache?

### Q: An AI assistant wrote this destructor. It "works" in a quick test. Is it correct?
**Mode:** ai-pair

```cpp
~SinglyList() {
    for (Node* c = head; c != nullptr; c = c->next)
        delete c;
}
```
No. After `delete c`, the loop step reads `c->next` from freed memory. That is undefined behaviour: it may seem to work, crash later, or corrupt the heap. Verify with `g++ -fsanitize=address -g` on any list of 2 or more nodes, which reports heap-use-after-free.
Fix: save next first.
```cpp
Node* c = head;
while (c != nullptr) { Node* nxt = c->next; delete c; c = nxt; }
```

**Follow-ups:**
- Why did the quick test pass anyway?
- Why should this class delete its copy constructor, or else implement a deep copy?
