#include <iostream>
using namespace std;

int main() {
    int task = 0;
    int n = 0;
    cin >> task >> n;

    if (task == 1) {
        for (int i = 1; i <= 10; i++) {
            cout << n << " x " << i << " = " << n * i << "\n";
        }
    }

    if (task == 2) {
        for (int i = 1; i <= n; i++) {
            if (i % 3 == 0 && i % 5 == 0) {
                cout << "FizzBuzz\n";
            } else if (i % 3 == 0) {
                cout << "Fizz\n";
            } else if (i % 5 == 0) {
                cout << "Buzz\n";
            } else {
                cout << i << "\n";
            }
        }
    }

    if (task == 3) {
        for (int d = 1; d <= n; d++) {
            if (n % d == 0) {
                cout << d << " ";
            }
        }
        cout << "\n";
    }

    if (task == 4) {
        int count = 0;
        for (int x = 2; x <= n; x++) {
            bool is_prime = true;
            for (int d = 2; d * d <= x; d++) {
                if (x % d == 0) {
                    is_prime = false;
                    break;
                }
            }
            if (is_prime) {
                count++;
            }
        }
        cout << count << "\n";
    }

    if (task == 5) {
        long long a = 0;
        long long b = 1;
        for (int i = 0; i < n; i++) {
            cout << a << " ";
            long long next = a + b;
            a = b;
            b = next;
        }
        cout << "\n";
    }

    return 0;
}
