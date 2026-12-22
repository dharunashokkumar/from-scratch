#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>
using namespace std;

class StackFull : public runtime_error {
public:
    StackFull() : runtime_error("stack is full") {}
};
class StackEmpty : public runtime_error {
public:
    StackEmpty() : runtime_error("stack is empty") {}
};

template <typename T>
class Stack {
    vector<T> data;
    size_t cap;

public:
    Stack(size_t c) : cap(c) {}

    void push(const T& x) {
        if (data.size() >= cap) throw StackFull();
        data.push_back(x);
    }

    T top() const {
        if (data.empty()) throw StackEmpty();
        return data.back();
    }

    T pop() {
        T x = top();
        data.pop_back();
        return x;
    }

    size_t size() const { return data.size(); }
};

template <typename T>
void run(size_t cap, int q) {
    Stack<T> s(cap);
    while (q--) {
        string cmd;
        cin >> cmd;
        try {
            if (cmd == "push") {
                T x;
                cin >> x;
                s.push(x);
                cout << "ok\n";
            } else if (cmd == "pop") {
                cout << s.pop() << "\n";
            } else if (cmd == "top") {
                cout << s.top() << "\n";
            } else {
                cout << s.size() << "\n";
            }
        } catch (const exception& e) {
            cout << "error: " << e.what() << "\n";
        }
    }
}

int main() {
    string kind;
    size_t cap;
    int q;
    cin >> kind >> cap >> q;
    if (kind == "int") run<int>(cap, q);
    else run<string>(cap, q);
}
