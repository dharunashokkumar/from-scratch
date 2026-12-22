// Lab: Singly linked list from scratch (implement-it-yourself drill)
// Build: g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt
#include <iostream>
#include <string>

struct Node {
    int val;
    Node* next;
};

class SinglyList {
    Node* head = nullptr;  // first node, or nullptr when the list is empty
    Node* tail = nullptr;  // last node, or nullptr when the list is empty
    int count = 0;         // number of nodes

public:
    SinglyList() = default;
    SinglyList(const SinglyList&) = delete;             // no copies: two lists must
    SinglyList& operator=(const SinglyList&) = delete;  // never share (and free) nodes
    ~SinglyList() { clear(); }

    void push_front(int v) {
        Node* n = new Node{v, head};
        head = n;
        if (tail == nullptr) tail = n;
        count++;
    }

    void push_back(int v) {
        Node* n = new Node{v, nullptr};
        if (tail == nullptr) {
            head = tail = n;
        } else {
            tail->next = n;
            tail = n;
        }
        count++;
    }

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

    bool insert_at(int index, int v) {
        if (index < 0 || index > count) return false;
        if (index == 0) { push_front(v); return true; }
        if (index == count) { push_back(v); return true; }
        Node* prev = head;
        for (int i = 0; i < index - 1; i++) prev = prev->next;
        Node* n = new Node{v, prev->next};
        prev->next = n;
        count++;
        return true;
    }

    bool remove(int v) {
        Node* prev = nullptr;
        Node* curr = head;
        while (curr != nullptr && curr->val != v) {
            prev = curr;
            curr = curr->next;
        }
        if (curr == nullptr) return false;
        if (prev == nullptr) head = curr->next;
        else prev->next = curr->next;
        if (curr == tail) tail = prev;
        delete curr;
        count--;
        return true;
    }

    int find(int v) const {
        int i = 0;
        for (Node* c = head; c != nullptr; c = c->next, i++)
            if (c->val == v) return i;
        return -1;
    }

    int size() const { return count; }

    void print() const {
        if (head == nullptr) { std::cout << "empty\n"; return; }
        for (Node* c = head; c != nullptr; c = c->next) {
            std::cout << c->val;
            if (c->next != nullptr) std::cout << " -> ";
        }
        std::cout << "\n";
    }

    void clear() {
        Node* c = head;
        while (c != nullptr) {
            Node* nxt = c->next;
            delete c;
            c = nxt;
        }
        head = tail = nullptr;
        count = 0;
    }
};

int main() {
    int q;
    if (!(std::cin >> q)) return 0;
    SinglyList list;
    while (q--) {
        std::string cmd;
        std::cin >> cmd;
        if (cmd == "push_front") {
            int x; std::cin >> x; list.push_front(x);
        } else if (cmd == "push_back") {
            int x; std::cin >> x; list.push_back(x);
        } else if (cmd == "pop_front") {
            int out;
            if (list.pop_front(out)) std::cout << out << "\n";
            else std::cout << "error\n";
        } else if (cmd == "insert_at") {
            int i, x; std::cin >> i >> x;
            if (!list.insert_at(i, x)) std::cout << "error\n";
        } else if (cmd == "remove") {
            int x; std::cin >> x;
            if (!list.remove(x)) std::cout << "not found\n";
        } else if (cmd == "find") {
            int x; std::cin >> x; std::cout << list.find(x) << "\n";
        } else if (cmd == "size") {
            std::cout << list.size() << "\n";
        } else if (cmd == "print") {
            list.print();
        } else if (cmd == "clear") {
            list.clear();
        }
    }
    return 0;  // the destructor runs here and frees every node
}
