#include <iostream>
#include <string>
using namespace std;

void addBonus(int& marks, int bonus) {
    marks = marks + bonus;
    if (marks > 100) marks = 100;
}

void swapNumbers(int& a, int& b) {
    int temp = a;
    a = b;
    b = temp;
}

void minMax(int a, int b, int c, int& low, int& high) {
    low = a;
    high = a;
    if (b < low) low = b;
    if (c < low) low = c;
    if (b > high) high = b;
    if (c > high) high = c;
}

void splitTime(int total, int& hours, int& minutes) {
    hours = total / 60;
    minutes = total % 60;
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
