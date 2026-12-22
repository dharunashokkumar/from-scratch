#include <iostream>
using namespace std;

int main() {
    int task = 0;
    int a = 0;
    int b = 0;
    int c = 0;
    cin >> task >> a >> b >> c;

    if (task == 1) {
        int saved = a;
        a = b;
        b = saved;
        cout << a << " " << b << "\n";
    }

    if (task == 2) {
        int score = a;
        score = score + b;
        score = score + b;
        score = score + b;
        cout << score << "\n";
    }

    if (task == 3) {
        const int DAYS = 7;
        cout << a + DAYS << "\n";
    }

    if (task == 4) {
        int saved = a;
        a = b;
        b = c;
        c = saved;
        cout << a << " " << b << " " << c << "\n";
    }

    return 0;
}
