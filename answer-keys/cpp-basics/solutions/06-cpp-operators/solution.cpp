#include <iomanip>
#include <iostream>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        int length = 0, width = 0;
        cin >> length >> width;
        int area = length * width;
        int perimeter = 2 * (length + width);
        cout << area << " " << perimeter << "\n";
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
        int last = n % 10;
        int middle = n / 10 % 10;
        int first = n / 100;
        cout << first + middle + last << "\n";
    }

    if (task == 4) {
        int seconds = 0;
        cin >> seconds;
        int hours = seconds / 3600;
        int rest = seconds % 3600;
        cout << hours << " " << rest / 60 << " " << rest % 60 << "\n";
    }

    if (task == 5) {
        int amount = 0;
        cin >> amount;
        int notes = amount / 500;
        amount %= 500;
        notes += amount / 100;
        amount %= 100;
        notes += amount / 10;
        cout << notes << "\n";
    }

    return 0;
}
