// Lab: The ticket office
// Every task reads its values. You write the decisions.
#include <iostream>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        int n = 0;
        cin >> n;
        // TODO 1: print even or odd
    }

    if (task == 2) {
        int n = 0;
        cin >> n;
        // TODO 2: print positive, negative or zero
    }

    if (task == 3) {
        int age = 0;
        cin >> age;
        int price = 100;
        // TODO 3: change price for children and for people from 60
        cout << price << "\n";
    }

    if (task == 4) {
        int marks = 0;
        cin >> marks;
        // TODO 4: the order of the questions is wrong
        if (marks >= 40) {
            cout << "C\n";
        } else if (marks >= 75) {
            cout << "B\n";
        } else if (marks >= 90) {
            cout << "A\n";
        } else {
            cout << "F\n";
        }
    }

    if (task == 5) {
        int a = 0, b = 0, c = 0;
        cin >> a >> b >> c;
        int smallest = 0;
        // TODO 5: find the smallest of a, b and c
        cout << smallest << "\n";
    }

    return 0;
}
