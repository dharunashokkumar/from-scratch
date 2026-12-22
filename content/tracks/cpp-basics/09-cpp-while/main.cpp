// Lab: Loops with numbers
// Every loop needs a start, a question and a step.
#include <iostream>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        int n = 0;
        cin >> n;
        // TODO 1: print n, n-1, ... 1, each with a space behind it
        cout << "Go!\n";
    }

    if (task == 2) {
        int n = 0;
        cin >> n;
        int digits = 0;
        // TODO 2: count the digits (and think about 0)
        cout << digits << "\n";
    }

    if (task == 3) {
        int n = 0;
        cin >> n;
        int result = 0;
        // TODO 3: move the digits of n one by one into result
        cout << result << "\n";
    }

    if (task == 4) {
        int n = 0;
        cin >> n;
        // TODO 4: print yes if n reads the same backwards, otherwise no
    }

    if (task == 5) {
        int x = 0;
        cin >> x;
        int best = 0;
        // TODO 5: go on until x is 0, and keep the largest number in best
        cout << best << "\n";
    }

    return 0;
}
