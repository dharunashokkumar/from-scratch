#include <iostream>
#include <string>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        double price = 0;
        cin >> price;
        cout << price << "\n";
    }

    if (task == 2) {
        long long phone = 0;
        cin >> phone;
        cout << phone << "\n";
    }

    if (task == 3) {
        string name = "";
        cin >> name;
        cout << name << "\n";
    }

    if (task == 4) {
        long long first = 0;
        long long second = 0;
        cin >> first >> second;
        long long sum = first + second;
        cout << sum << "\n";
    }

    if (task == 5) {
        char letter = ' ';
        cin >> letter;
        char shown = letter;
        cout << shown << "\n";
    }

    return 0;
}
