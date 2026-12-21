// Lab: Deque from scratch (implement-it-yourself drill)
// Build: g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt
//
// Rules for Deque: a doubly linked list with raw pointers, new and delete.
// No std::list, std::deque or std::vector inside the class.
// For windowMax() you MAY use your own Deque or std::deque (your choice).
#include <iostream>
#include <string>
#include <vector>

struct Node {
    int val;
    Node* prev;  // node closer to the front, or nullptr
    Node* next;  // node closer to the back, or nullptr
};

class Deque {
    Node* head = nullptr;  // front node, or nullptr when empty
    Node* tail = nullptr;  // back node, or nullptr when empty
    int count = 0;

public:
    Deque() = default;
    Deque(const Deque&) = delete;
    Deque& operator=(const Deque&) = delete;
    ~Deque() { clear(); }  // frees every node

    // TODO: push_front(v)
    // New node goes before head: n->next = head, and the old head's prev = n.
    // Empty deque: head and tail both become n.  O(1).
    void push_front(int v) {
        (void)v;
    }

    // TODO: push_back(v)
    // New node goes after tail: n->prev = tail, and the old tail's next = n.
    // Empty deque: head and tail both become n.  O(1).
    void push_back(int v) {
        (void)v;
    }

    // TODO: pop_front(out)
    // Copy the front value into out, unlink the head node and delete it. Return false if empty.
    // The new head's prev must become nullptr. If the deque becomes empty, tail = nullptr too.  O(1).
    bool pop_front(int& out) {
        (void)out;
        return false;
    }

    // TODO: pop_back(out)
    // Mirror of pop_front at the tail end. Return false if empty.
    // The new tail's next must become nullptr. If the deque becomes empty, head = nullptr too.  O(1).
    bool pop_back(int& out) {
        (void)out;
        return false;
    }

    // TODO: front(out) and back(out)
    // Copy the front (or back) value into out without removing it. Return false if empty.  O(1).
    bool front(int& out) const {
        (void)out;
        return false;
    }
    bool back(int& out) const {
        (void)out;
        return false;
    }

    // TODO: size()
    // Number of values.  O(1) (keep count up to date).
    int size() const {
        return 0;
    }

    // TODO: print()
    // Values from front to back separated by single spaces, e.g. "1 2 3", then a newline.
    // Print "empty" if there are no values.  O(n).
    void print() const {
        std::cout << "empty\n";
    }

    // TODO: clear()
    // Delete every node (save next before delete), then head = tail = nullptr, count = 0.  O(n).
    void clear() {
    }
};

// TODO: windowMax(a, k)
// Return the maximum of every window of k consecutive values, left to right
// (n - k + 1 answers, 1 <= k <= n). Example: k = 3, 1 3 -1 -3 5 3 6 7 -> 3 3 5 5 6 7
// Monotonic deque of INDICES whose values decrease from front to back:
//   1. pop the front if its index has left the window (index <= i - k)
//   2. pop the back while its value <= a[i] (it can never be a max again)
//   3. push i at the back
//   4. once i >= k - 1, the front index holds the window max
// O(n): each index enters and leaves the deque at most once.
std::vector<int> windowMax(const std::vector<int>& a, int k) {
    (void)a; (void)k;
    return {};
}

// ---------- Given: command loop ----------
int main() {
    int q;
    if (!(std::cin >> q)) return 0;
    Deque dq;
    while (q--) {
        std::string cmd;
        std::cin >> cmd;
        int v;
        if (cmd == "push_front") {
            int x; std::cin >> x; dq.push_front(x);
        } else if (cmd == "push_back") {
            int x; std::cin >> x; dq.push_back(x);
        } else if (cmd == "pop_front") {
            if (dq.pop_front(v)) std::cout << v << "\n"; else std::cout << "error\n";
        } else if (cmd == "pop_back") {
            if (dq.pop_back(v)) std::cout << v << "\n"; else std::cout << "error\n";
        } else if (cmd == "front") {
            if (dq.front(v)) std::cout << v << "\n"; else std::cout << "error\n";
        } else if (cmd == "back") {
            if (dq.back(v)) std::cout << v << "\n"; else std::cout << "error\n";
        } else if (cmd == "size") {
            std::cout << dq.size() << "\n";
        } else if (cmd == "print") {
            dq.print();
        } else if (cmd == "window_max") {
            int k, n; std::cin >> k >> n;
            std::vector<int> a(n);
            for (int& x : a) std::cin >> x;
            std::vector<int> res = windowMax(a, k);
            for (size_t i = 0; i < res.size(); i++) std::cout << (i ? " " : "") << res[i];
            std::cout << "\n";
        }
    }
    return 0;  // the destructor frees every node that is left
}
