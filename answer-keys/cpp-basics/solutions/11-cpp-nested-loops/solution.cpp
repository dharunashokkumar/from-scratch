#include <iostream>
using namespace std;

int main() {
    int task = 0;
    int n = 0;
    cin >> task >> n;

    if (task == 1) {
        for (int r = 1; r <= n; r++) {
            for (int c = 1; c <= n; c++) {
                if (r == 1 || r == n || c == 1 || c == n) {
                    cout << "*";
                } else {
                    cout << " ";
                }
            }
            cout << "\n";
        }
    }

    if (task == 2) {
        for (int r = 1; r <= n; r++) {
            for (int c = 1; c <= r; c++) {
                cout << "*";
            }
            cout << "\n";
        }
    }

    if (task == 3) {
        for (int r = 1; r <= n; r++) {
            for (int s = 1; s <= n - r; s++) {
                cout << " ";
            }
            for (int c = 1; c <= 2 * r - 1; c++) {
                cout << "*";
            }
            cout << "\n";
        }
    }

    if (task == 4) {
        int next = 1;
        for (int r = 1; r <= n; r++) {
            for (int c = 1; c <= r; c++) {
                cout << next << " ";
                next++;
            }
            cout << "\n";
        }
    }

    if (task == 5) {
        for (int r = 1; r <= n; r++) {
            for (int s = 1; s <= n - r; s++) {
                cout << " ";
            }
            for (int c = 1; c <= 2 * r - 1; c++) {
                cout << "*";
            }
            cout << "\n";
        }
        for (int r = n - 1; r >= 1; r--) {
            for (int s = 1; s <= n - r; s++) {
                cout << " ";
            }
            for (int c = 1; c <= 2 * r - 1; c++) {
                cout << "*";
            }
            cout << "\n";
        }
    }

    return 0;
}
