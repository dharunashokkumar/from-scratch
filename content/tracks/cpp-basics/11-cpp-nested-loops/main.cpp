// Lab: Star shapes
// Plan for every shape: for each row { print the row; then one new line }
#include <iostream>
using namespace std;

int main() {
    int task = 0;
    int n = 0;
    cin >> task >> n;

    if (task == 1) {
        // TODO 1: this square is full. Make it hollow.
        for (int r = 1; r <= n; r++) {
            for (int c = 1; c <= n; c++) {
                cout << "*";
            }
            cout << "\n";
        }
    }

    if (task == 2) {
        // TODO 2: the new line is in the wrong place, and the limit is wrong too
        for (int r = 1; r <= n; r++) {
            for (int c = 1; c <= n; c++) {
                cout << "*";
                cout << "\n";
            }
        }
    }

    if (task == 3) {
        // TODO 3: a pyramid: first the spaces of the row, then the stars
    }

    if (task == 4) {
        // TODO 4: numbers that run on from row to row
    }

    if (task == 5) {
        // TODO 5: a diamond
    }

    return 0;
}
