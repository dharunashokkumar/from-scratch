# Interview: Linked list patterns

### Q: Check if a singly linked list is a palindrome using O(1) extra space.
**Mode:** no-ai

Combine two patterns. Find the middle with slow and fast pointers, reverse the second half in place, then walk one pointer from the head and one from the start of the reversed half, comparing values. Reverse the second half back before returning so the caller's list is unchanged. Time O(n), extra space O(1). (Copying values into a vector is O(n) space: fine as a first answer, but the interviewer will ask for O(1).)

```cpp
bool isPalindrome(Node* head) {
    Node* slow = head; Node* fast = head;
    while (fast && fast->next) { slow = slow->next; fast = fast->next->next; }
    Node* second = reverse(slow);           // reverse from the (second) middle
    bool ok = true;
    for (Node *p = head, *q = second; q; p = p->next, q = q->next)
        if (p->val != q->val) { ok = false; break; }
    reverse(second);                        // restore the list
    return ok;
}
```

**Follow-ups:**
- Why is it safe that the first half still points into the reversed part? (The loop stops when the second-half pointer q ends.)
- Do it with recursion instead. What is the space cost?

### Q: Reverse only the nodes from position `left` to `right` (1-based) in one pass.
**Mode:** no-ai

Use a dummy node so that `left = 1` is not special. Walk `pre` to the node just before position `left`. Then repeat `right - left` times: take the node after `curr` and move it to the front of the sublist (right after `pre`). Each move is three pointer updates. Time O(n), space O(1).

```cpp
Node* reverseBetween(Node* head, int left, int right) {
    Node dummy{0, head};
    Node* pre = &dummy;
    for (int i = 1; i < left; i++) pre = pre->next;
    Node* curr = pre->next;
    for (int i = 0; i < right - left; i++) {
        Node* move = curr->next;
        curr->next = move->next;
        move->next = pre->next;
        pre->next = move;
    }
    return dummy.next;
}
```

**Follow-ups:**
- Extend it: reverse every group of k nodes, leaving a short last group as it is.
- Draw the pointers for 1 2 3 4 5 with left = 2, right = 4.

### Q: An AI assistant wrote this cycle check. Will you accept it?
**Mode:** ai-pair

```cpp
bool hasCycle(Node* head) {
    std::unordered_set<int> seen;
    for (Node* c = head; c; c = c->next) {
        if (seen.count(c->val)) return true;
        seen.insert(c->val);
    }
    return false;
}
```
How to verify: a list with repeated values and no cycle, for example 1 -> 2 -> 1. It returns true, which is wrong. The bug: it remembers values, but a cycle means the same NODE again. Fix 1: store `Node*` in the set (correct, O(n) time and O(n) memory). Fix 2, what the interviewer wants: Floyd's fast and slow pointers, O(n) time and O(1) memory. Prompt back to the AI: "Detect a revisited node, not a repeated value, and use O(1) extra memory."

**Follow-ups:**
- Return the node where the cycle starts. Explain why phase 2 works.
- How would you find the cycle length once fast and slow meet? (Keep one still, walk the other around and count.)

### Q: An AI assistant wrote removeNthFromEnd without a dummy node. Find the input that breaks it.
**Mode:** ai-pair

```cpp
Node* removeNthFromEnd(Node* head, int n) {
    Node* fast = head; Node* slow = head;
    for (int i = 0; i < n; i++) fast = fast->next;
    while (fast->next) { fast = fast->next; slow = slow->next; }
    Node* gone = slow->next;
    slow->next = gone->next;
    delete gone;
    return head;
}
```
How to verify: test n equal to the length, for example the list 7 -> 8 with n = 2 (remove the head). After the first loop fast is `nullptr`, and `fast->next` crashes. Even when it does not crash, this code can never remove the head because it always deletes `slow->next`. Fix: start both pointers on a dummy node in front of head and return `dummy.next` (or add `if (!fast) { Node* h = head->next; delete head; return h; }`). Also test n = 1 (remove the tail) and a one-node list.

**Follow-ups:**
- What tests would you ask the AI to add to its answer?
- Why is the one-pass version preferred over "count the length, then walk again"? (Both are O(n); one pass shows you know the gap trick and works on a stream.)

### Q: Two singly linked lists merge into one shared tail (a Y shape). Find the first shared node in O(1) extra space.
**Mode:** no-ai

Walk pointer `p` from list A and `q` from list B. When `p` reaches the end, send it to the head of B; when `q` reaches the end, send it to the head of A. Both pointers then walk exactly lenA + lenB steps, so they line up and meet at the first shared node, or both become `nullptr` together when there is no shared node. Compare addresses, not values. Time O(n + m), space O(1).

```cpp
Node* intersection(Node* a, Node* b) {
    Node* p = a; Node* q = b;
    while (p != q) {
        p = p ? p->next : b;
        q = q ? q->next : a;
    }
    return p;
}
```

**Follow-ups:**
- Why can this loop not run forever when the lists do not meet?
- Solve it another way: compute both lengths and skip the difference first.
