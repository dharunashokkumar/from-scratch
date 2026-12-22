#include <iomanip>
#include <iostream>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        int a = 0, b = 0;
        cin >> a >> b;
        int sum = 0;
        for (int i = a; i <= b; i++) {
            sum += i;
        }
        cout << sum << "\n";
    }

    if (task == 2) {
        int a = 0, b = 0, c = 0;
        cin >> a >> b >> c;
        double average = (a + b + c) / 3.0;
        cout << fixed << setprecision(2) << average << "\n";
    }

    if (task == 3) {
        int n = 0;
        cin >> n;
        if (n >= 10 && n <= 20) {
            cout << "in range\n";
        } else {
            cout << "out of range\n";
        }
    }

    if (task == 4) {
        int n = 0;
        cin >> n;
        int count = 0;
        while (n > 0) {
            int digit = n % 10;
            if (digit == 7) {
                count++;
            }
            n /= 10;
        }
        cout << count << "\n";
    }

    if (task == 5) {
        int n = 0;
        cin >> n;
        int best = 0;
        for (int i = 0; i < n; i++) {
            int x = 0;
            cin >> x;
            if (i == 0 || x > best) {
                best = x;
            }
        }
        cout << best << "\n";
    }

    return 0;
}
