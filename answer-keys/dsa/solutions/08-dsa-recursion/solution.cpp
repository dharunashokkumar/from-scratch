// Lab: Recursion drills (fast power, subsets, permutations)
// Build: g++ -std=c++20 -O2 -Wall main.cpp -o main
// Run:   ./main < input.txt
// Implement it yourself: no std::next_permutation, no bitmask loops. Use recursion.
#include <iostream>
#include <string>
#include <vector>
using namespace std;

// Given: (x * y) % m without overflow, for 0 <= x, y < m <= 10^18.
// x * y can be up to 10^36, too big for long long, so multiply in 128 bits.
long long mulmod(long long x, long long y, long long m) {
    return (long long)((__int128)x * y % m);
}

// TODO: power
// Return a^b mod m, recursively, using O(log b) calls.
//   b == 0      -> 1 % m        (so the answer is 0 when m == 1)
//   otherwise   -> half = power(a, b / 2, m); square it; if b is odd multiply by a % m.
// Use mulmod for every multiplication. Call power(a, b / 2, m) only ONCE per level
// (calling it twice makes the time O(b) instead of O(log b)).
// Limits: 0 <= a, b <= 10^18, 1 <= m <= 10^18. Reduce a with a % m first.
long long power(long long a, long long b, long long m) {
    if (b == 0) return 1 % m;
    long long half = power(a, b / 2, m);
    long long r = mulmod(half, half, m);
    return (b % 2) ? mulmod(r, a % m, m) : r;
}

// TODO: subsetsRec
// Backtracking template. v is sorted, values are distinct.
//   1. Record the current path: out.push_back(path).
//   2. For i = start .. n-1: choose v[i] (push_back), explore subsetsRec(v, i + 1, ...),
//      un-choose (pop_back).
// Produces all 2^n subsets, starting with the empty one. Time O(2^n * n).
void subsetsRec(const vector<long long>& v, int start, vector<long long>& path,
                vector<vector<long long>>& out) {
    out.push_back(path);
    for (int i = start; i < (int)v.size(); i++) {
        path.push_back(v[i]);
        subsetsRec(v, i + 1, path, out);
        path.pop_back();
    }
}

// TODO: permsRec
// Backtracking with a used[] array. v is sorted, values are distinct.
//   If path.size() == v.size(): record path and return.
//   Else for every i in increasing order with !used[i]:
//      used[i] = true; path.push_back(v[i]); recurse; path.pop_back(); used[i] = false;
// Produces all n! permutations in lexicographic order. Time O(n! * n).
void permsRec(const vector<long long>& v, vector<bool>& used, vector<long long>& path,
              vector<vector<long long>>& out) {
    if (path.size() == v.size()) { out.push_back(path); return; }
    for (size_t i = 0; i < v.size(); i++) {
        if (used[i]) continue;
        used[i] = true; path.push_back(v[i]);
        permsRec(v, used, path, out);
        path.pop_back(); used[i] = false;
    }
}

// ---- Wrappers and I/O below are done for you ----
vector<vector<long long>> allSubsets(const vector<long long>& v) {
    vector<vector<long long>> out;
    vector<long long> path;
    subsetsRec(v, 0, path, out);
    return out;
}

vector<vector<long long>> allPermutations(const vector<long long>& v) {
    vector<vector<long long>> out;
    vector<long long> path;
    vector<bool> used(v.size(), false);
    permsRec(v, used, path, out);
    return out;
}

static void printAll(const vector<vector<long long>>& all) {
    for (const auto& s : all) {
        cout << "{";
        for (size_t i = 0; i < s.size(); i++) cout << (i ? "," : "") << s[i];
        cout << "}\n";
    }
}

int main() {
    string cmd;
    while (cin >> cmd) {
        if (cmd == "power") {
            long long a, b, m;
            cin >> a >> b >> m;
            cout << power(a, b, m) << "\n";
        } else if (cmd == "subsets" || cmd == "permutations") {
            int n;
            cin >> n;
            vector<long long> v(n);
            for (auto& x : v) cin >> x;
            printAll(cmd == "subsets" ? allSubsets(v) : allPermutations(v));
        } else {
            cout << "unknown command " << cmd << "\n";
        }
    }
    return 0;
}
