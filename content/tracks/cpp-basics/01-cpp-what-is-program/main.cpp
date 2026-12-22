// Lab: Fix the instruction list
//
// How this file works: the checker types a task number (1 to 5), and only
// that task runs. You do not need to understand the "if" lines yet.
// Change only the cout lines between the { and the } of each task.
//
// To try one task yourself: run the program and type its number.
#include <iostream>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        // TASK 1: put these four lines in the right order.
        cout << "Pour in cup\n";
        cout << "Add tea\n";
        cout << "Boil water\n";
        cout << "Add milk\n";
    }

    if (task == 2) {
        // TASK 2: it must print   Good morning, Ravi
        cout << "Good mornin, Ravi\n";
    }

    if (task == 3) {
        // TASK 3: delete the line that does not belong here.
        cout << "Wet the brush\n";
        cout << "Add toothpaste\n";
        cout << "Start the scooter\n";
        cout << "Brush for two minutes\n";
    }

    if (task == 4) {
        // TASK 4: count 3, 2, 1, Go!   One line is missing.
        cout << "3\n";
        cout << "2\n";
        cout << "Go!\n";
    }

    if (task == 5) {
        // TASK 5: Hello and World must be on two different lines.
        cout << "Hello";
        cout << "World\n";
    }

    return 0;
}
