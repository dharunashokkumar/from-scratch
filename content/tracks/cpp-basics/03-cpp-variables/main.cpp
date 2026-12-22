// Lab: The two-cup swap
//
// The checker types a task number and three whole numbers.
// The cin line below puts them into the boxes task, a, b and c.
// You will learn cin in the lesson "Input and output". Leave it as it is.
#include <iostream>
using namespace std;

int main() {
    int task = 0;
    int a = 0;
    int b = 0;
    int c = 0;
    cin >> task >> a >> b >> c;

    if (task == 1) {
        // TODO 1: swap a and b here. You need one more box.

        cout << a << " " << b << "\n";
    }

    if (task == 2) {
        int score = a;
        // TODO 2: add b to score, three times.

        cout << score << "\n";
    }

    if (task == 3) {
        // TODO 3: make a constant named DAYS with the value 7,
        // then change the line below so that it prints a + DAYS.
        cout << a << "\n";
    }

    if (task == 4) {
        // TODO 4: a gets the old b, b gets the old c, c gets the old a.

        cout << a << " " << b << " " << c << "\n";
    }

    return 0;
}
