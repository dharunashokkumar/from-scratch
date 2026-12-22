// Lab: Deque from scratch (implement-it-yourself drill)
// Build: g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt
#include <iostream>
#include <string>
#include <vector>

struct Node {
    int val;
    Node* prev;
    Node* next;
};

class Deque {
    Node* head = nullptr;
    Node* tail = nullptr;
    int count = 0;

public:
    Deque() = default;
    Deque(const Deque&) = delete;
    Deque& operator=(const Deque&) = delete;
    ~Deque() { clear(); }

    void push_front(int v) {
        Node* n = new Node{v, nullptr, head};
        if (head == nullptr) tail = n;
        else head->prev = n;
        head = n;
        count++;
    }

    void push_back(int v) {
        Node* n = new Node{v, tail, nullptr};
        if (tail == nullptr) head = n;
        else tail->next = n;
        tail = n;
        count++;
    }

    bool pop_front(int& out) {
        if (head == nullptr) return false;
        Node* old = head;
        out = old->val;
        head = old->next;
        if (head == nullptr) tail = nullptr;
        else head->prev = nullptr;
        delete old;
        count--;
        return true;
    }

    bool pop_back(int& out) {
        if (tail == nullptr) return false;
        Node* old = tail;
        out = old->val;
        tail = old->prev;
        if (tail == nullptr) head = nullptr;
        else tail->next = nullptr;
        delete old;
        count--;
        return true;
    }

    bool front(int& out) const {
        if (head == nullptr) return false;
        out = head->val;
        return true;
    }

    bool back(int& out) const {
        if (tail == nullptr) return false;
        out = tail->val;
        return true;
    }

    int size() const { return count; }

    void print() const {
        if (head == nullptr) { std::cout << "empty\n"; return; }
        for (Node* c = head; c != nullptr; c = c->next)
            std::cout << c->val << (c->next ? " " : "");
        std::cout << "\n";
    }

    void clear() {
        while (head != nullptr) {
            Node* nxt = head->next;
            delete head;
            head = nxt;
        }
        tail = nullptr;
        count = 0;
    }
};

std::vector<int> windowMax(const std::vector<int>& a, int k) {
    std::vector<int> res;
    Deque dq;  // holds indices; their values decrease from front to back
    for (int i = 0; i < (int)a.size(); i++) {
        int idx;
        if (dq.front(idx) && idx <= i - k) dq.pop_front(idx);          // left the window
        while (dq.back(idx) && a[idx] <= a[i]) dq.pop_back(idx);        // can never be the max again
        dq.push_back(i);
        if (i >= k - 1) { dq.front(idx); res.push_back(a[idx]); }
    }
    return res;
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
