// Lab: A stack that says no. Fill in every TODO. main() is ready.
#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>
using namespace std;

// TODO 1: derive both from runtime_error and give them their text.
class StackFull {};
class StackEmpty {};

template <typename T>
class Stack {
    vector<T> data;
    size_t cap;

public:
    Stack(size_t c) : cap(c) {}

    // TODO 2: throw StackFull() when cap elements are inside, otherwise store x.
    void push(const T& x) { (void)x; }

    // TODO 3: throw StackEmpty() when empty. Otherwise return the newest element.
    T top() const { return T(); }

    // TODO 3: the same, and remove the element too.
    T pop() { return T(); }

    size_t size() const { return data.size(); }
    size_t capacity() const { return cap; }
};

template <typename T>
void run(size_t cap, int q) {
    Stack<T> s(cap);
    while (q--) {
        string cmd;
        cin >> cmd;
        // TODO 4: catch the errors of this one command and print "error: <text>".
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
