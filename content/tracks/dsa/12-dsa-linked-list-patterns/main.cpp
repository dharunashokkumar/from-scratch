// Lab: Linked list patterns (reverse, middle, cycle, remove n-th from end, merge)
// Build: g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt
//
// Implement-it-yourself drill: raw pointers only, no std::list, no copying values into a vector.
// main() (at the bottom) builds the lists, prints results and frees memory. You fill in the TODOs.
#include <iostream>
#include <string>

struct Node {
    int val;
    Node* next;
};

// TODO: reverse(head)
// Reverse the list in place by turning every next pointer around. Return the new head.
// Use three pointers: prev (starts nullptr), curr (starts head), nxt (saved before you change curr->next).
// Empty list returns nullptr. O(n) time, O(1) extra space.
Node* reverse(Node* head) {
    return head;
}

// TODO: middle(head)
// Return the middle node. For even length return the SECOND middle (1 2 3 4 -> node 3).
// Empty list returns nullptr. Use slow (1 step) and fast (2 steps). O(n), O(1) space.
Node* middle(Node* head) {
    (void)head;
    return nullptr;
}

// TODO: hasCycle(head)
// Return true if following next pointers ever comes back to a node already seen.
// Floyd: slow moves 1, fast moves 2; if they ever point to the same node there is a cycle;
// if fast reaches nullptr there is none. O(n), O(1) space. Do not modify the list.
bool hasCycle(Node* head) {
    (void)head;
    return false;
}

// TODO: cycleStart(head)
// Return the 0-based index of the node where the cycle begins, or -1 if there is no cycle.
// After slow and fast meet, start a pointer at head and move it and slow one step at a time.
// They meet at the cycle start. Count the steps from head to get the index. O(n), O(1) space.
int cycleStart(Node* head) {
    (void)head;
    return -1;
}

// TODO: removeNthFromEnd(head, n)
// Remove the n-th node from the end (n = 1 is the last node). 1 <= n <= length is guaranteed.
// Use a dummy node before head, move fast n steps ahead, then move fast and slow together
// until fast->next is nullptr. slow is now just before the node to remove.
// delete the removed node. Return the new head (it changes when n == length). One pass, O(n).
Node* removeNthFromEnd(Node* head, int n) {
    (void)n;
    return head;
}

// TODO: mergeSorted(a, b)
// a and b are sorted (non-decreasing). Return one sorted list made by relinking their nodes
// (do not create new nodes). On equal values take from a first.
// Use a dummy node and a tail pointer; attach the leftover list at the end. O(n + m), O(1) space.
Node* mergeSorted(Node* a, Node* b) {
    (void)a; (void)b;
    return nullptr;
}

// ---------- Everything below is given: list building, printing, freeing, commands ----------

Node* readList(int n, Node*& tail) {
    Node dummy{0, nullptr};
    Node* last = &dummy;
    for (int i = 0; i < n; i++) {
        int x; std::cin >> x;
        last->next = new Node{x, nullptr};
        last = last->next;
    }
    tail = (n == 0) ? nullptr : last;   // tail = last real node, or nullptr for an empty list
    return dummy.next;
}

void printList(Node* head) {
    if (head == nullptr) { std::cout << "empty\n"; return; }
    for (Node* c = head; c != nullptr; c = c->next) {
        std::cout << c->val;
        if (c->next != nullptr) std::cout << " -> ";
    }
    std::cout << "\n";
}

void freeList(Node* head) {
    while (head != nullptr) {
        Node* nxt = head->next;
        delete head;
        head = nxt;
    }
}

int main() {
    int q;
    if (!(std::cin >> q)) return 0;
    while (q--) {
        std::string cmd;
        int n;
        std::cin >> cmd;
        Node* tail = nullptr;
        if (cmd == "reverse") {
            std::cin >> n;
            Node* head = readList(n, tail);
            head = reverse(head);
            printList(head);
            freeList(head);
        } else if (cmd == "middle") {
            std::cin >> n;
            Node* head = readList(n, tail);
            Node* mid = middle(head);
            if (mid == nullptr) std::cout << "empty\n";
            else std::cout << mid->val << "\n";
            freeList(head);
        } else if (cmd == "cycle") {
            std::cin >> n;
            Node* head = readList(n, tail);
            int pos; std::cin >> pos;
            if (pos >= 0 && head != nullptr) {          // make the loop: tail -> node at pos
                Node* target = head;
                for (int i = 0; i < pos; i++) target = target->next;
                tail->next = target;
            }
            bool has = hasCycle(head);
            int start = cycleStart(head);
            std::cout << (has ? "yes" : "no") << " " << start << "\n";
            if (tail != nullptr) tail->next = nullptr;   // break the loop before freeing
            freeList(head);
        } else if (cmd == "remove_nth") {
            int k; std::cin >> k >> n;
            Node* head = readList(n, tail);
            head = removeNthFromEnd(head, k);
            printList(head);
            freeList(head);
        } else if (cmd == "merge") {
            Node* tailA = nullptr;
            Node* tailB = nullptr;
            std::cin >> n;
            Node* a = readList(n, tailA);
            int m; std::cin >> m;
            Node* b = readList(m, tailB);
            Node* merged = mergeSorted(a, b);
            printList(merged);
            freeList(merged);
        }
    }
    return 0;
}
