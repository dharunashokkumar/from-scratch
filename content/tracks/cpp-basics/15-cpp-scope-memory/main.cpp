// Lab: Sheets, diaries and self-calls
#include <iostream>
#include <string>
using namespace std;

// Should return 1 + 2 + ... + n, but there is a bug.
int sumTo(int n) {
    int total = 0;
    for (int i = 1; i <= n; i++) {
        int total = 0;
        total = total + i;
    }
    return total;
}

// First call returns 101, then 102, then 103 ... No global variables.
int nextTicket() {
    int ticket = 100;
    ticket++;
    return ticket;
}

// base * base * ... (exponent times). Use recursion, no loop.
int power(int base, int exponent) {
    // TODO
    return base * exponent;
}

// Sum of the digits of n. Use recursion, no loop.
int digitSum(int n) {
    // TODO
    return n;
}

// ---------- main is ready, you do not need to change it ----------
int main() {
    string command;
    while (cin >> command) {
        if (command == "sum") {
            int n;
            cin >> n;
            cout << sumTo(n) << "\n";
        }
        if (command == "ticket") {
            cout << nextTicket() << "\n";
        }
        if (command == "power") {
            int b, e;
            cin >> b >> e;
            cout << power(b, e) << "\n";
        }
        if (command == "digits") {
            int n;
            cin >> n;
            cout << digitSum(n) << "\n";
        }
    }
}
