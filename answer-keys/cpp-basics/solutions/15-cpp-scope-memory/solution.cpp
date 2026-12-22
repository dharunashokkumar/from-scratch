#include <iostream>
#include <string>
using namespace std;

int sumTo(int n) {
    int total = 0;
    for (int i = 1; i <= n; i++) {
        total = total + i;
    }
    return total;
}

int nextTicket() {
    static int ticket = 100;
    ticket++;
    return ticket;
}

int power(int base, int exponent) {
    if (exponent == 0) return 1;
    return base * power(base, exponent - 1);
}

int digitSum(int n) {
    if (n < 10) return n;
    return n % 10 + digitSum(n / 10);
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
