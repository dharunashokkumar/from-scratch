#include <iostream>
#include <string>
#include <vector>
using namespace std;

vector<int> removeDoubles(const vector<int>& a) {
    vector<int> result;
    for (int x : a) {
        if (result.empty() || x != result.back()) {
            result.push_back(x);
        }
    }
    return result;
}

void zerosToEnd(vector<int>& a) {
    vector<int> result;
    for (int x : a) {
        if (x != 0) {
            result.push_back(x);
        }
    }
    while (result.size() < a.size()) {
        result.push_back(0);
    }
    a = result;
}

vector<int> mergeSorted(const vector<int>& a, const vector<int>& b) {
    vector<int> result;
    int n = a.size(), m = b.size();
    int i = 0, j = 0;
    while (i < n || j < m) {
        if (j == m || (i < n && a[i] <= b[j])) {
            result.push_back(a[i]);
            i++;
        } else {
            result.push_back(b[j]);
            j++;
        }
    }
    return result;
}

vector<int> findPair(const vector<int>& a, int target) {
    int n = a.size();
    for (int i = 0; i < n; i++) {
        for (int j = i + 1; j < n; j++) {
            if (a[i] + a[j] == target) {
                return {i, j};
            }
        }
    }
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
