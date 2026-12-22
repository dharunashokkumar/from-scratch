// Lab: The order list
// Complete the four functions. main is ready.
#include <iostream>
#include <string>
#include <vector>
using namespace std;

// a is sorted. Each value only once.
vector<int> removeDoubles(const vector<int>& a) {
    vector<int> result;
    // TODO: this keeps everything
    for (int x : a) {
        result.push_back(x);
    }
    return result;
}

// Move the zeros to the end. The order of the others stays.
void zerosToEnd(vector<int> a) {
    // TODO (and look at the parameter: is it the original?)
}

// Two sorted vectors become one sorted vector.
vector<int> mergeSorted(const vector<int>& a, const vector<int>& b) {
    vector<int> result;
    // TODO
    return result;
}

// The indexes of two elements with the sum target, or an empty vector.
vector<int> findPair(const vector<int>& a, int target) {
    // TODO: return {i, j}; gives back a vector with two values
    return {};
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
        if (command == "unique") {
            show(removeDoubles(readList()));
        }
        if (command == "zeros") {
            vector<int> a = readList();
            zerosToEnd(a);
            show(a);
        }
        if (command == "merge") {
            vector<int> a = readList();
            vector<int> b = readList();
            show(mergeSorted(a, b));
        }
        if (command == "pair") {
            int target = 0;
            cin >> target;
            show(findPair(readList(), target));
        }
    }
}
