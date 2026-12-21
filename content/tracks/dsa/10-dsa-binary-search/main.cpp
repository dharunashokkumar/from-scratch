// Lab: Binary search drills
// Build: g++ -std=c++20 -O2 -Wall main.cpp -o main
// Run:   ./main < input.txt
// Implement it yourself: no std::lower_bound, std::upper_bound or std::binary_search.
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

// TODO: lowerBound
// a is sorted in non-decreasing order. Return the FIRST index i with a[i] >= x.
// If every element is < x (or a is empty), return a.size().
// Use the half-open range [lo, hi): lo = 0, hi = a.size(), loop while lo < hi,
// mid = lo + (hi - lo) / 2. Target: O(log n) time, O(1) space.
int lowerBound(const vector<long long>& a, long long x) {
    // Your code here.
    return 0;
}

// TODO: upperBound
// Return the FIRST index i with a[i] > x, or a.size() if there is none.
// Same loop as lowerBound, only the comparison changes. Target: O(log n).
int upperBound(const vector<long long>& a, long long x) {
    // Your code here.
    return 0;
}

// TODO: canShip
// Packages w must be shipped in the given order. Each day the ship takes a block of
// consecutive packages whose total weight is <= cap. Return true if D days are enough.
// You may assume cap >= the heaviest package. Target: O(m) time (greedy).
bool canShip(const vector<long long>& w, int D, long long cap) {
    // Your code here.
    return false;
}

// TODO: shipCapacity
// Return the minimum cap for which canShip(w, D, cap) is true.
// Binary search on the answer: lo = max weight (always needed), hi = total weight (1 day).
// While lo < hi: mid = lo + (hi - lo) / 2; if canShip(mid) hi = mid; else lo = mid + 1.
// Target: O(m log(sum of weights)).
long long shipCapacity(const vector<long long>& w, int D) {
    // Your code here.
    return 0;
}

// ---- I/O below is done for you ----
int main() {
    int n;
    if (!(cin >> n)) return 0;
    vector<long long> a(n);
    for (auto& x : a) cin >> x;
    string cmd;
    while (cin >> cmd) {
        if (cmd == "count") {
            long long x;
            cin >> x;
            cout << upperBound(a, x) - lowerBound(a, x) << "\n";
        } else if (cmd == "first_ge") {
            long long x;
            cin >> x;
            cout << lowerBound(a, x) << "\n";
        } else if (cmd == "ship") {
            int D, m;
            cin >> D >> m;
            vector<long long> w(m);
            for (auto& x : w) cin >> x;
            cout << shipCapacity(w, D) << "\n";
        } else {
            cout << "unknown command " << cmd << "\n";
        }
    }
    return 0;
}
