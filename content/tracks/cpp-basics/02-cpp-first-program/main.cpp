// Lab: Print a visiting card
//
// The checker types a task number (1 to 6), and only that task runs.
// Write your cout lines under each TODO, between the { and the }.
// You do not need to understand the "if" lines yet.
#include <iostream>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        // TODO 1: print   I can write C++
    }

    if (task == 2) {
        // TODO 2: print two lines
        //   Name: Anu Kumar
        //   City: Madurai
    }

    if (task == 3) {
        // TODO 3: two rows, a tab between the columns (no spaces)
        //   Pen   10
        //   Book  45
    }

    if (task == 4) {
        // TODO 4: print   Ravi said "good luck" to me
    }

    if (task == 5) {
        // TODO 5: print a box
        //   *****
        //   *   *
        //   *****
    }

    if (task == 6) {
        // TODO 6: print   Total: 375
        // Do not type 375. Let the computer add 125 and 250.
    }

    return 0;
}
