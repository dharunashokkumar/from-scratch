// Lab: Classic loops
// Every task reads n. You write the loops.
#include <iostream>
using namespace std;

int main() {
    int task = 0;
    int n = 0;
    cin >> task >> n;

    if (task == 1) {
        // TODO 1: ten lines such as 7 x 3 = 21
        cout << n << " x 1 = " << n << "\n";
    }

    if (task == 2) {
        // TODO 2: Fizz, Buzz, FizzBuzz or the number
        for (int i = 1; i <= n; i++) {
            cout << i << "\n";
        }
    }

    if (task == 3) {
        // TODO 3: print every divisor of n
        cout << "\n";
    }

    if (task == 4) {
        int count = 0;
        // TODO 4: count the primes from 1 to n
        cout << count << "\n";
    }

    if (task == 5) {
        long long a = 0;
        long long b = 1;
        // TODO 5: print a, then move both boxes one place, n times
        cout << a << " " << b << "\n";
    }

    return 0;
}
