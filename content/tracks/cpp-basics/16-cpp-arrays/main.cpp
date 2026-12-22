// Lab: Lockers
// Complete the four functions. main is ready.
#include <iostream>
#include <string>
using namespace std;

// The sum of the first n elements.
int sumOf(const int a[], int n) {
    int sum = 0;
    // TODO: this reads one box too many and forgets to add
    for (int i = 0; i < n; i++) {
        sum = a[i];
    }
    return sum;
}

// The largest value below the maximum, or -1 if there is none.
int secondLargest(const int a[], int n) {
    // TODO
    return 0;
}

// Turn the array around in place.
void reverseArray(int a[], int n) {
    // TODO
}

// Move every element one place to the left. The first goes to the end.
void rotateLeft(int a[], int n) {
    // TODO
}

// ---------- main is ready, you do not need to change it ----------
void show(const int a[], int n) {
    for (int i = 0; i < n; i++) {
        cout << a[i] << " ";
    }
    cout << "\n";
}

int main() {
    string command;
    while (cin >> command) {
        int n = 0;
        int a[100] = {};
        cin >> n;
        for (int i = 0; i < n; i++) {
            cin >> a[i];
        }
        if (command == "sum") {
            cout << sumOf(a, n) << "\n";
        }
        if (command == "second") {
            cout << secondLargest(a, n) << "\n";
        }
        if (command == "reverse") {
            reverseArray(a, n);
            show(a, n);
        }
        if (command == "rotate") {
            rotateLeft(a, n);
            show(a, n);
        }
    }
}
