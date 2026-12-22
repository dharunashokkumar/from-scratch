#include <iostream>
#include <string>
using namespace std;

int square(int n) { return n * n; }

bool isEven(int n) { return n % 2 == 0; }

int bigger(int a, int b) {
    if (a > b) return a;
    return b;
}

int sumTo(int n) {
    int total = 0;
    for (int i = 1; i <= n; i++) total += i;
    return total;
}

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
