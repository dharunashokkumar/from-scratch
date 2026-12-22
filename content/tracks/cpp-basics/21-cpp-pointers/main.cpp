// Lab: Follow the address
// Complete the four functions. main is ready.
#include <iostream>
#include <string>
using namespace std;

struct Worker {
    string name = "";
    int salary = 0;
};

// The numbers behind a and b change places.
void swapValues(int* a, int* b) {
    // TODO: this swaps only the two papers, not the houses
    int* temp = a;
    a = b;
    b = temp;
}

// The address of the largest element, or nullptr if n is 0.
int* findLargest(int* a, int n) {
    // TODO
    return nullptr;
}

// How often is wanted in the boxes from first up to (not including) last?
int countBetween(const int* first, const int* last, int wanted) {
    int count = 0;
    // TODO
    return count;
}

// Add amount to the salary. false if p points to nothing.
bool raise(Worker* p, int amount) {
    // TODO
    return false;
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
