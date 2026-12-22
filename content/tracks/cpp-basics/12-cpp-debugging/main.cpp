// Lab: The repair shop
// Every task compiles, but gives wrong answers. Find out why.
// Change as little as possible, and one thing at a time.
#include <iomanip>
#include <iostream>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        // BUG 1: the sum from a to b is too small
        int a = 0, b = 0;
        cin >> a >> b;
        int sum = 0;
        for (int i = a; i < b; i++) {
            sum += i;
        }
        cout << sum << "\n";
    }

    if (task == 2) {
        // BUG 2: the decimals of the average are lost
        int a = 0, b = 0, c = 0;
        cin >> a >> b >> c;
        double average = (a + b + c) / 3;
        cout << fixed << setprecision(2) << average << "\n";
    }

    if (task == 3) {
        // BUG 3: 9 and 21 should be out of range
        int n = 0;
        cin >> n;
        if (n >= 10 || n <= 20) {
            cout << "in range\n";
        } else {
            cout << "out of range\n";
        }
    }

    if (task == 4) {
        // BUG 4: count the digits that are 7 (there are two bugs here)
        int n = 0;
        cin >> n;
        int count = 1;
        while (n > 0) {
            int digit = n % 10;
            if (digit == 7) {
                count = 1;
            }
            n /= 10;
        }
        cout << count << "\n";
    }

    if (task == 5) {
        // BUG 5: the largest of n numbers is wrong for some lists
        int n = 0;
        cin >> n;
        int best = 0;
        for (int i = 0; i < n; i++) {
            int x = 0;
            cin >> x;
            if (x > best) {
                best = x;
            }
        }
        cout << best << "\n";
    }

    return 0;
}
