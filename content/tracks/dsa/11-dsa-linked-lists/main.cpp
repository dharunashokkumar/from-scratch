// Lab: Singly linked list from scratch (implement-it-yourself drill)
// Build: g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt
//
// Rules: raw pointers, new and delete only. No std::list, no std::vector inside the class.
// main() already reads the commands and prints the results. You fill in every TODO.
#include <iostream>
#include <string>

struct Node {
    int val;
    Node* next;  // address of the next node, or nullptr at the end
};

class SinglyList {
    Node* head = nullptr;  // first node, or nullptr when the list is empty
    Node* tail = nullptr;  // last node, or nullptr when the list is empty
    int count = 0;         // number of nodes

public:
    SinglyList() = default;
    SinglyList(const SinglyList&) = delete;             // no copies: two lists must
    SinglyList& operator=(const SinglyList&) = delete;  // never share (and free) nodes
    ~SinglyList() { clear(); }  // frees every node when the list goes away

    // TODO: push_front(v)
    // Make a new node holding v and put it before the current head.  O(1).
    // Edge case: if the list was empty, the new node is also the tail.
    void push_front(int v) {
        (void)v;
    }

    // TODO: push_back(v)
    // Make a new node holding v and put it after the current tail.  O(1) thanks to tail.
    // Edge case: empty list, then head and tail both point to the new node.
    void push_back(int v) {
        (void)v;
    }

    // TODO: pop_front(out)
    // Remove the first node: copy its value into out, move head forward, delete the old node.
    // Return false (and change nothing) if the list is empty.  O(1).
    // Edge case: removing the last node must also set tail = nullptr.
    bool pop_front(int& out) {
        (void)out;
        return false;
    }

    // TODO: insert_at(index, v)
    // Insert v so that it ends up at position index (0-based).
    // Valid index: 0 to size() inclusive (index == size() means "at the end").
    // Return false for any other index.  O(index).
    // Edge cases: index 0 is push_front, index size() is push_back (tail must move).
    // Middle case: walk to the node BEFORE the spot, then link the new node in.
    bool insert_at(int index, int v) {
        (void)index; (void)v;
        return false;
    }

    // TODO: remove(v)
    // Delete the FIRST node whose value is v. Return false if no node has v.  O(n).
    // Keep two pointers: prev (node before curr) and curr.
    // Edge cases: v is in the head (no prev), v is in the tail (tail must move back to prev).
    // Do not forget to delete the node.
    bool remove(int v) {
        (void)v;
        return false;
    }

    // TODO: find(v)
    // Return the 0-based index of the first node holding v, or -1.  O(n).
    int find(int v) const {
        (void)v;
        return -1;
    }

    // TODO: size()
    // Return the number of nodes.  O(1) (keep count up to date in every method).
    int size() const {
        return 0;
    }

    // TODO: print()
    // Print the values from head to tail joined by " -> ", then a newline, e.g. "3 -> 7 -> 9".
    // Print "empty" if there are no nodes.  O(n).
    void print() const {
        std::cout << "empty\n";
    }

    // TODO: clear()
    // Delete every node (save next BEFORE you delete the current node),
    // then set head = tail = nullptr and count = 0.  O(n).
    void clear() {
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
