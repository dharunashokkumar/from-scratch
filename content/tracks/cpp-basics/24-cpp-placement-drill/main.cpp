// Lab: One hour, six questions
// Set a clock. Read all six, start with the easiest, stick to the time limits.
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

// Task 1 (8 minutes): 153 = 1*1*1 + 5*5*5 + 3*3*3
bool isArmstrong(int n) {
    // TODO
    return n < 0;
}

// Task 2 (6 minutes): 6 becomes "110", 0 becomes "0"
string toBinary(int n) {
    // TODO
    return to_string(n);
}

// Task 3 (8 minutes): "aaabcc" becomes "a3b1c2"
string compress(const string& s) {
    // TODO
    return s;
}

// Task 4 (8 minutes): the values that are in both lists, once, sorted
vector<int> common(vector<int> a, vector<int> b) {
    // TODO
    return {};
}

// Task 5 (12 minutes): the largest sum of neighbours, at least one element
int bestSum(const vector<int>& a) {
    // TODO
    return a[0];
}

// Task 6 (15 minutes): from the outside to the inside, clockwise
vector<int> spiral(const vector<vector<int>>& m) {
    // TODO
    return m[0];
}

// ---------- main is ready, you do not need to change it ----------
vector<int> readList() {
    int n = 0;
    cin >> n;
    vector<int> a(n);
    for (int& x : a) {
        cin >> x;
    }
    return a;
}

void show(const vector<int>& a) {
    if (a.empty()) {
        cout << "(empty)";
    }
    for (int x : a) {
        cout << x << " ";
    }
    cout << "\n";
}

int main() {
    string command;
    while (cin >> command) {
        if (command == "armstrong") {
            int n = 0;
            cin >> n;
            if (isArmstrong(n)) {
                cout << "yes\n";
            } else {
                cout << "no\n";
            }
        }
        if (command == "binary") {
            int n = 0;
            cin >> n;
            cout << toBinary(n) << "\n";
        }
        if (command == "compress") {
            string s;
            cin >> s;
            cout << compress(s) << "\n";
        }
        if (command == "common") {
            vector<int> a = readList();
            vector<int> b = readList();
            show(common(a, b));
        }
        if (command == "best") {
            cout << bestSum(readList()) << "\n";
        }
        if (command == "spiral") {
            int rows = 0, cols = 0;
            cin >> rows >> cols;
            vector<vector<int>> m(rows, vector<int>(cols, 0));
            for (vector<int>& row : m) {
                for (int& x : row) {
                    cin >> x;
                }
            }
            show(spiral(m));
        }
    }
}
