#include <iomanip>
#include <iostream>
#include <string>
using namespace std;

int main() {
    int task = 0;
    cin >> task;

    if (task == 1) {
        string name = "";
        cin >> name;
        cout << "Hello, " << name << "!\n";
    }

    if (task == 2) {
        int a = 0;
        int b = 0;
        cin >> a >> b;
        cout << a + b << "\n";
    }

    if (task == 3) {
        string full = "";
        getline(cin >> ws, full);
        cout << "Welcome, " << full << ".\n";
    }

    if (task == 4) {
        double price = 0;
        cin >> price;
        cout << fixed << setprecision(2) << price << "\n";
    }

    if (task == 5) {
        int age = 0;
        string full = "";
        cin >> age;
        getline(cin >> ws, full);
        cout << full << " is " << age << " years old\n";
    }

    return 0;
}
