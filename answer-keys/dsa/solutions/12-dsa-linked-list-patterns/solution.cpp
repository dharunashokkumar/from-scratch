// Lab: Linked list patterns (reverse, middle, cycle, remove n-th from end, merge)
// Build: g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt
#include <iostream>
#include <string>

struct Node {
    int val;
    Node* next;
};

Node* reverse(Node* head) {
    Node* prev = nullptr;
    Node* curr = head;
    while (curr != nullptr) {
        Node* nxt = curr->next;
        curr->next = prev;
        prev = curr;
        curr = nxt;
    }
    return prev;
}

Node* middle(Node* head) {
    Node* slow = head;
    Node* fast = head;
    while (fast != nullptr && fast->next != nullptr) {
        slow = slow->next;
        fast = fast->next->next;
    }
    return slow;
}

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

int cycleStart(Node* head) {
    Node* slow = head;
    Node* fast = head;
    while (fast != nullptr && fast->next != nullptr) {
        slow = slow->next;
        fast = fast->next->next;
        if (slow == fast) {
            Node* a = head;
            int idx = 0;
            while (a != slow) {
                a = a->next;
                slow = slow->next;
                idx++;
            }
            return idx;
        }
    }
    return -1;
}

Node* removeNthFromEnd(Node* head, int n) {
    Node dummy{0, head};
    Node* fast = &dummy;
    Node* slow = &dummy;
    for (int i = 0; i < n; i++) fast = fast->next;
    while (fast->next != nullptr) {
        fast = fast->next;
        slow = slow->next;
    }
    Node* gone = slow->next;
    slow->next = gone->next;
    delete gone;
    return dummy.next;
}

Node* mergeSorted(Node* a, Node* b) {
    Node dummy{0, nullptr};
    Node* tail = &dummy;
    while (a != nullptr && b != nullptr) {
        if (a->val <= b->val) { tail->next = a; a = a->next; }
        else { tail->next = b; b = b->next; }
        tail = tail->next;
    }
    tail->next = (a != nullptr) ? a : b;
    return dummy.next;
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
