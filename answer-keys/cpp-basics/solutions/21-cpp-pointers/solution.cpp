#include <iostream>
#include <string>
using namespace std;

struct Worker {
    string name = "";
    int salary = 0;
};

void swapValues(int* a, int* b) {
    int temp = *a;
    *a = *b;
    *b = temp;
}

int* findLargest(int* a, int n) {
    if (n == 0) {
        return nullptr;
    }
    int* best = a;
    for (int i = 1; i < n; i++) {
        if (a[i] > *best) {
            best = &a[i];
        }
    }
    return best;
}

int countBetween(const int* first, const int* last, int wanted) {
    int count = 0;
    while (first != last) {
        if (*first == wanted) {
            count++;
        }
        first++;
    }
    return count;
}

bool raise(Worker* p, int amount) {
    if (p == nullptr) {
        return false;
    }
    p->salary += amount;
    return true;
}

// ---------- main is ready, you do not need to change it ----------
int main() {
    Worker ravi = {"ravi", 100};
    Worker anu = {"anu", 200};
    string command;
    while (cin >> command) {
        int a[100] = {};
        int n = 0;
        if (command == "swap") {
            int x = 0, y = 0;
            cin >> x >> y;
            swapValues(&x, &y);
            cout << x << " " << y << "\n";
        }
        if (command == "largest") {
            cin >> n;
            for (int i = 0; i < n; i++) {
                cin >> a[i];
            }
            int* p = findLargest(a, n);
            if (p == nullptr) {
                cout << "none\n";
            } else {
                cout << *p << " " << p - a << "\n";
            }
        }
        if (command == "count") {
            int wanted = 0;
            cin >> wanted >> n;
            for (int i = 0; i < n; i++) {
                cin >> a[i];
            }
            cout << countBetween(a, a + n, wanted) << "\n";
        }
        if (command == "raise") {
            string name;
            int amount = 0;
            cin >> name >> amount;
            Worker* p = nullptr;
            if (name == "ravi") {
                p = &ravi;
            }
            if (name == "anu") {
                p = &anu;
            }
            if (raise(p, amount)) {
                cout << p->name << " " << p->salary << "\n";
            } else {
                cout << "nobody\n";
            }
        }
    }
}
