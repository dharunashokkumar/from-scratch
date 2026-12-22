// Lab: Four small functions
// Complete the four functions. Return the answer, do not print it.
#include <iostream>
#include <string>
using namespace std;

// Return n multiplied by itself. square(4) is 16.
int square(int n) {
    // TODO: replace this line
    return n;
}

// Return true if n is even, false if n is odd.
bool isEven(int n) {
    // TODO: replace this line
    return n == 0;
}

// Return the larger of a and b.
int bigger(int a, int b) {
    // TODO: right now it always gives back the sum
    return a + b;
}

// Return 1 + 2 + 3 + ... + n. sumTo(0) is 0.
int sumTo(int n) {
    // TODO: use a loop
    return n;
}

// ---------- main is ready, you do not need to change it ----------
int main() {
    string command;
    while (cin >> command) {
        int a = 0, b = 0;
        cin >> a;
        if (command == "bigger") cin >> b;

        if (command == "square") cout << square(a) << "\n";
        if (command == "even") cout << (isEven(a) ? "yes" : "no") << "\n";
        if (command == "bigger") cout << bigger(a, b) << "\n";
        if (command == "sumto") cout << sumTo(a) << "\n";
    }
}
