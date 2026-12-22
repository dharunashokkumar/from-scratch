#include <iostream>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        int n = 0;
        cin >> n;
        while (n > 0) {
            cout << n << " ";
            n--;
        }
        cout << "Go!\n";
    }

    if (task == 2) {
        int n = 0;
        cin >> n;
        int digits = 0;
        do {
            digits++;
            n /= 10;
        } while (n > 0);
        cout << digits << "\n";
    }

    if (task == 3) {
        int n = 0;
        cin >> n;
        int result = 0;
        while (n > 0) {
            result = result * 10 + n % 10;
            n /= 10;
        }
        cout << result << "\n";
    }

    if (task == 4) {
        int n = 0;
        cin >> n;
        int copy = n;
        int result = 0;
        while (copy > 0) {
            result = result * 10 + copy % 10;
            copy /= 10;
        }
        if (result == n) {
            cout << "yes\n";
        } else {
            cout << "no\n";
        }
    }

    if (task == 5) {
        int x = 0;
        cin >> x;
        int best = x;
        while (x != 0) {
            if (x > best) {
                best = x;
            }
            cin >> x;
        }
        cout << best << "\n";
    }

    return 0;
}
