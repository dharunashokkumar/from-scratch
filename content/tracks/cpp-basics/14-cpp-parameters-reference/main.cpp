// Lab: Change the real thing
// Complete the four functions. Check the parameters too: some & signs are missing.
#include <iostream>
#include <string>
using namespace std;

// Add bonus to the caller's marks. Marks never go above 100.
void addBonus(int marks, int bonus) {
    marks = marks + bonus;
    // TODO: why does main not see the change? And what about the limit of 100?
}

// Make the two variables in main change places.
void swapNumbers(int a, int b) {
    // TODO
}

// Put the smallest of a, b, c in low and the largest in high.
void minMax(int a, int b, int c, int& low, int& high) {
    // TODO
}

// 135 minutes is 2 hours and 15 minutes.
void splitTime(int total, int hours, int minutes) {
    // TODO
}

// ---------- main is ready, you do not need to change it ----------
int main() {
    string command;
    while (cin >> command) {
        if (command == "bonus") {
            int marks, bonus;
            cin >> marks >> bonus;
            addBonus(marks, bonus);
            cout << marks << "\n";
        }
        if (command == "swap") {
            int x, y;
            cin >> x >> y;
            swapNumbers(x, y);
            cout << x << " " << y << "\n";
        }
        if (command == "minmax") {
            int a, b, c, low = 0, high = 0;
            cin >> a >> b >> c;
            minMax(a, b, c, low, high);
            cout << low << " " << high << "\n";
        }
        if (command == "time") {
            int total, hours = -1, minutes = -1;
            cin >> total;
            splitTime(total, hours, minutes);
            cout << hours << " " << minutes << "\n";
        }
    }
}
