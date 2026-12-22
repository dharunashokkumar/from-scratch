// Lab: Shop maths
// Every task reads its values. You calculate and print.
#include <iomanip>
#include <iostream>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        int length = 0, width = 0;
        cin >> length >> width;
        // TODO 1: calculate both values
        int area = 0;
        int perimeter = 0;
        cout << area << " " << perimeter << "\n";
    }

    if (task == 2) {
        int a = 0, b = 0, c = 0;
        cin >> a >> b >> c;
        // TODO 2: this loses the decimals and forgets something else too
        double average = a + b + c / 3;
        cout << fixed << setprecision(2) << average << "\n";
    }

    if (task == 3) {
        int n = 0;
        cin >> n;
        // TODO 3: add the three digits of n
        cout << n << "\n";
    }

    if (task == 4) {
        int seconds = 0;
        cin >> seconds;
        // TODO 4: split seconds into hours, minutes and seconds
        cout << 0 << " " << 0 << " " << seconds << "\n";
    }

    if (task == 5) {
        int amount = 0;
        cin >> amount;
        // TODO 5: count the notes of 500, then 100, then 10
        int notes = 0;
        cout << notes << "\n";
    }

    return 0;
}
