#include <algorithm>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

bool isArmstrong(int n) {
    int digits = 0;
    for (int x = n; x > 0; x /= 10) {
        digits++;
    }
    long long sum = 0;
    for (int x = n; x > 0; x /= 10) {
        long long power = 1;
        for (int i = 0; i < digits; i++) {
            power *= x % 10;
        }
        sum += power;
    }
    return sum == n;
}

string toBinary(int n) {
    if (n == 0) {
        return "0";
    }
    string result = "";
    while (n > 0) {
        result += to_string(n % 2);
        n /= 2;
    }
    reverse(result.begin(), result.end());
    return result;
}

string compress(const string& s) {
    string result = "";
    int n = s.size();
    int row = 0;
    for (int i = 0; i < n; i++) {
        row++;
        if (i == n - 1 || s[i + 1] != s[i]) {
            result += s[i];
            result += to_string(row);
            row = 0;
        }
    }
    return result;
}

vector<int> common(vector<int> a, vector<int> b) {
    sort(a.begin(), a.end());
    sort(b.begin(), b.end());
    vector<int> result;
    int n = a.size(), m = b.size();
    int i = 0, j = 0;
    while (i < n && j < m) {
        if (a[i] < b[j]) {
            i++;
        } else if (b[j] < a[i]) {
            j++;
        } else {
            if (result.empty() || result.back() != a[i]) {
                result.push_back(a[i]);
            }
            i++;
            j++;
        }
    }
    return result;
}

int bestSum(const vector<int>& a) {
    int best = a[0];
    int current = 0;
    for (int x : a) {
        if (current > 0) {
            current += x;
        } else {
            current = x;
        }
        if (current > best) {
            best = current;
        }
    }
    return best;
}

vector<int> spiral(const vector<vector<int>>& m) {
    vector<int> result;
    int top = 0, bottom = (int)m.size() - 1;
    int left = 0, right = (int)m[0].size() - 1;
    while (top <= bottom && left <= right) {
        for (int c = left; c <= right; c++) {
            result.push_back(m[top][c]);
        }
        top++;
        for (int r = top; r <= bottom; r++) {
            result.push_back(m[r][right]);
        }
        right--;
        if (top <= bottom) {
            for (int c = right; c >= left; c--) {
                result.push_back(m[bottom][c]);
            }
            bottom--;
        }
        if (left <= right) {
            for (int r = bottom; r >= top; r--) {
                result.push_back(m[r][left]);
            }
            left++;
        }
    }
    return result;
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
