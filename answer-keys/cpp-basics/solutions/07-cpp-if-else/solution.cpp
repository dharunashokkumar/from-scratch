#include <iostream>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        int n = 0;
        cin >> n;
        if (n % 2 == 0) {
            cout << "even\n";
        } else {
            cout << "odd\n";
        }
    }

    if (task == 2) {
        int n = 0;
        cin >> n;
        if (n > 0) {
            cout << "positive\n";
        } else if (n < 0) {
            cout << "negative\n";
        } else {
            cout << "zero\n";
        }
    }

    if (task == 3) {
        int age = 0;
        cin >> age;
        int price = 100;
        if (age < 5) {
            price = 0;
        } else if (age < 18) {
            price = 50;
        } else if (age >= 60) {
            price = 70;
        }
        cout << price << "\n";
    }

    if (task == 4) {
        int marks = 0;
        cin >> marks;
        if (marks >= 90) {
            cout << "A\n";
        } else if (marks >= 75) {
            cout << "B\n";
        } else if (marks >= 40) {
            cout << "C\n";
        } else {
            cout << "F\n";
        }
    }

    if (task == 5) {
        int a = 0, b = 0, c = 0;
        cin >> a >> b >> c;
        int smallest = a;
        if (b < smallest) {
            smallest = b;
        }
        if (c < smallest) {
            smallest = c;
        }
        cout << smallest << "\n";
    }

    return 0;
}
