// Lab: Pick the right box
//
// Every task reads a value (cin) and shows it again (cout).
// The values get damaged, because the boxes have the wrong type.
// Change only the types (and in task 3 the start value).
#include <iostream>
#include <string>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        // TODO 1: 49.75 must stay 49.75
        int price = 0;
        cin >> price;
        cout << price << "\n";
    }

    if (task == 2) {
        // TODO 2: 9876543210 must stay 9876543210
        int phone = 0;
        cin >> phone;
        cout << phone << "\n";
    }

    if (task == 3) {
        // TODO 3: show the whole name, not one letter
        char name = ' ';
        cin >> name;
        cout << name << "\n";
    }

    if (task == 4) {
        // TODO 4: the sum of two big numbers must be right
        int first = 0;
        int second = 0;
        cin >> first >> second;
        int sum = first + second;
        cout << sum << "\n";
    }

    if (task == 5) {
        // TODO 5: show the letter, not its number in the ASCII table
        char letter = ' ';
        cin >> letter;
        int shown = letter;
        cout << shown << "\n";
    }

    return 0;
}
