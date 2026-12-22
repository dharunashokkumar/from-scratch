// Lab: Rules and menus
// Every task reads its values. You write the rules.
#include <iostream>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        int marks = 0;
        cin >> marks;
        // TODO 1: this accepts 101 and -1. Use two questions.
        if (marks <= 100) {
            cout << "valid\n";
        }
    }

    if (task == 2) {
        char letter = ' ';
        cin >> letter;
        // TODO 2: print vowel or consonant
    }

    if (task == 3) {
        int year = 0;
        cin >> year;
        // TODO 3: this forgets the full hundreds
        if (year % 4 == 0) {
            cout << "leap\n";
        } else {
            cout << "normal\n";
        }
    }

    if (task == 4) {
        int a = 0, b = 0;
        char op = ' ';
        cin >> a >> op >> b;
        switch (op) {
            case '+':
                cout << a + b << "\n";
                break;
            // TODO 4: add - * and / (look out for zero), and a default
        }
    }

    if (task == 5) {
        int month = 0, year = 0;
        cin >> month >> year;
        int days = 31;
        // TODO 5: change days for the shorter months
        cout << days << "\n";
    }

    return 0;
}
