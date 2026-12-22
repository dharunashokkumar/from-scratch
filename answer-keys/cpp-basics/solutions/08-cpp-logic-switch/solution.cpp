#include <iostream>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        int marks = 0;
        cin >> marks;
        if (marks >= 0 && marks <= 100) {
            cout << "valid\n";
        } else {
            cout << "invalid\n";
        }
    }

    if (task == 2) {
        char letter = ' ';
        cin >> letter;
        if (letter == 'a' || letter == 'e' || letter == 'i' || letter == 'o' || letter == 'u') {
            cout << "vowel\n";
        } else {
            cout << "consonant\n";
        }
    }

    if (task == 3) {
        int year = 0;
        cin >> year;
        if ((year % 4 == 0 && year % 100 != 0) || year % 400 == 0) {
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
            case '-':
                cout << a - b << "\n";
                break;
            case '*':
                cout << a * b << "\n";
                break;
            case '/':
                if (b == 0) {
                    cout << "error\n";
                } else {
                    cout << a / b << "\n";
                }
                break;
            default:
                cout << "error\n";
        }
    }

    if (task == 5) {
        int month = 0, year = 0;
        cin >> month >> year;
        int days = 31;
        bool leap = (year % 4 == 0 && year % 100 != 0) || year % 400 == 0;
        if (month == 4 || month == 6 || month == 9 || month == 11) {
            days = 30;
        } else if (month == 2 && leap) {
            days = 29;
        } else if (month == 2) {
            days = 28;
        }
        cout << days << "\n";
    }

    return 0;
}
