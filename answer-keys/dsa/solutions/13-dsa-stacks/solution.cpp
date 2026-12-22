// Lab: Build a min stack (implement-it-yourself drill)
// Build: g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt
#include <iostream>
#include <string>
#include <vector>

class MinStack {
    int* data;   // data[0..n-1] are the stack values, data[n-1] is the top
    int* mins;   // mins[i] = smallest value among data[0..i]
    int cap;     // how many ints each array can hold right now
    int n;       // how many values are on the stack

    void grow() {
        int newCap = cap * 2;
        int* d2 = new int[newCap];
        int* m2 = new int[newCap];
        for (int i = 0; i < n; i++) { d2[i] = data[i]; m2[i] = mins[i]; }
        delete[] data;
        delete[] mins;
        data = d2;
        mins = m2;
        cap = newCap;
    }

public:
    MinStack() : data(new int[2]), mins(new int[2]), cap(2), n(0) {}
    MinStack(const MinStack&) = delete;
    MinStack& operator=(const MinStack&) = delete;
    ~MinStack() { delete[] data; delete[] mins; }

    void push(int x) {
        if (n == cap) grow();
        data[n] = x;
        mins[n] = (n == 0 || x < mins[n - 1]) ? x : mins[n - 1];
        n++;
    }

    bool pop(int& out) {
        if (n == 0) return false;
        n--;
        out = data[n];
        return true;
    }

    bool top(int& out) const {
        if (n == 0) return false;
        out = data[n - 1];
        return true;
    }

    bool getMin(int& out) const {
        if (n == 0) return false;
        out = mins[n - 1];
        return true;
    }

    int size() const { return n; }
};

bool balanced(const std::string& s) {
    std::vector<char> st;
    for (char c : s) {
        if (c == '(' || c == '[' || c == '{') {
            st.push_back(c);
        } else {
            if (st.empty()) return false;
            char open = st.back();
            st.pop_back();
            if ((c == ')' && open != '(') || (c == ']' && open != '[') || (c == '}' && open != '{'))
                return false;
        }
    }
    return st.empty();
}

std::vector<int> nextGreater(const std::vector<int>& a) {
    int n = (int)a.size();
    std::vector<int> res(n, -1);
    std::vector<int> st;  // indices whose answer is not known yet; their values decrease from bottom to top
    for (int i = 0; i < n; i++) {
        while (!st.empty() && a[st.back()] < a[i]) {
            res[st.back()] = a[i];
            st.pop_back();
        }
        st.push_back(i);
    }
    return res;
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
