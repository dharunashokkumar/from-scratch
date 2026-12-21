// Lab: Build a min stack (implement-it-yourself drill)
// Build: g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt
//
// Rules for MinStack: raw dynamic arrays with new[] and delete[] only.
// No std::vector, no std::stack inside the class.
// For balanced() and nextGreater() you MAY use a std::vector as a stack
// (push_back, back, pop_back) or your own MinStack. No std::stack.
#include <iostream>
#include <string>
#include <vector>

class MinStack {
    int* data;   // data[0..n-1] are the stack values, data[n-1] is the top
    int* mins;   // mins[i] = smallest value among data[0..i]  (the "second stack of minimums")
    int cap;     // how many ints each array can hold right now
    int n;       // how many values are on the stack

    // TODO: grow()
    // Double the capacity: allocate two new arrays of size cap * 2, copy the n values
    // of data and mins across, delete[] the old arrays, update data, mins and cap.
    // O(n) when it runs, but it runs rarely, so push is O(1) amortized.
    void grow() {
    }

public:
    // Given: starts with room for 2 values so you hit grow() quickly.
    MinStack() : data(new int[2]), mins(new int[2]), cap(2), n(0) {}
    MinStack(const MinStack&) = delete;
    MinStack& operator=(const MinStack&) = delete;
    ~MinStack() { delete[] data; delete[] mins; }  // frees both arrays

    // TODO: push(x)
    // If the arrays are full (n == cap), call grow() first.
    // Store x at data[n]. Store the minimum of x and the previous minimum at mins[n]
    // (for the very first value, the minimum is x). Then n++.  O(1) amortized.
    void push(int x) {
        (void)x;
    }

    // TODO: pop(out)
    // Remove the top value and copy it into out. Return false if the stack is empty.  O(1).
    bool pop(int& out) {
        (void)out;
        return false;
    }

    // TODO: top(out)
    // Copy the top value into out without removing it. Return false if empty.  O(1).
    bool top(int& out) const {
        (void)out;
        return false;
    }

    // TODO: getMin(out)
    // Copy the smallest value currently on the stack into out. Return false if empty.  O(1).
    bool getMin(int& out) const {
        (void)out;
        return false;
    }

    // TODO: size()
    // Number of values on the stack.  O(1).
    int size() const {
        return 0;
    }
};

// TODO: balanced(s)
// s contains only the characters ( ) [ ] { } and is not empty.
// Return true if every bracket is closed by the matching type in the right order.
// Push opening brackets; on a closing bracket the top must be its partner.
// At the end the stack must be empty.  O(n) time, O(n) space.
bool balanced(const std::string& s) {
    (void)s;
    return false;
}

// TODO: nextGreater(a)
// For each a[i], return the first value to its RIGHT that is strictly greater, or -1.
// Example: 2 1 2 4 3 -> 4 2 4 -1 -1
// Monotonic stack: keep indices still waiting for an answer. For each new value,
// pop every waiting index whose value is smaller and give it the answer a[i].
// O(n): each index is pushed once and popped at most once.
std::vector<int> nextGreater(const std::vector<int>& a) {
    (void)a;
    return {};
}

// ---------- Given: command loop ----------
int main() {
    int q;
    if (!(std::cin >> q)) return 0;
    MinStack st;
    while (q--) {
        std::string cmd;
        std::cin >> cmd;
        int v;
        if (cmd == "push") {
            int x; std::cin >> x; st.push(x);
        } else if (cmd == "pop") {
            if (st.pop(v)) std::cout << v << "\n"; else std::cout << "error\n";
        } else if (cmd == "top") {
            if (st.top(v)) std::cout << v << "\n"; else std::cout << "error\n";
        } else if (cmd == "min") {
            if (st.getMin(v)) std::cout << v << "\n"; else std::cout << "error\n";
        } else if (cmd == "size") {
            std::cout << st.size() << "\n";
        } else if (cmd == "balanced") {
            std::string s; std::cin >> s;
            std::cout << (balanced(s) ? "YES" : "NO") << "\n";
        } else if (cmd == "next_greater") {
            int n; std::cin >> n;
            std::vector<int> a(n);
            for (int& x : a) std::cin >> x;
            std::vector<int> res = nextGreater(a);
            for (size_t i = 0; i < res.size(); i++) std::cout << (i ? " " : "") << res[i];
            std::cout << "\n";
        }
    }
    return 0;
}
