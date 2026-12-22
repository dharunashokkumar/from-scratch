// Lab: The help desk
//
// The program reads the task number. You write the lines for each task.
// Print exactly what the task says. No prompts.
#include <iomanip>
#include <iostream>
#include <string>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        string name = "";
        // TODO 1: read one word into name, then print Hello, NAME!
        cout << name << "\n";
    }

    if (task == 2) {
        // TODO 2: read two whole numbers and print their sum
    }

    if (task == 3) {
        string full = "";
        // TODO 3: read the whole line into full (an Enter is still waiting)
        cout << "Welcome, " << full << ".\n";
    }

    if (task == 4) {
        double price = 0;
        cin >> price;
        // TODO 4: show exactly two digits after the point
        cout << price << "\n";
    }

    if (task == 5) {
        // TODO 5: read the age, then the full name on the next line
        //         print: FULL NAME is AGE years old
    }

    return 0;
}
