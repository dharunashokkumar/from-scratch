// Lab: Merge sort by hand (+ a custom comparator)
// Build: g++ -std=c++20 -O2 -Wall main.cpp -o main
// Run:   ./main < input.txt
// Implement it yourself: do NOT use std::sort or std::stable_sort for the inversions part.
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

// TODO: mergeCount
// a[lo..mid) and a[mid..hi) are each sorted (hi is exclusive).
// Merge them into sorted order in a[lo..hi), using tmp as scratch space (tmp has a.size() slots).
// Return the number of "cross" inversions: pairs (i in left, j in right) with a[i] > a[j].
// Rule: when a[j] < a[i] STRICTLY, take a[j] and add (mid - i). On a tie take a[i] (left first):
// equal values are not inversions, and taking left first keeps the sort stable.
// Target: O(hi - lo) time.
long long mergeCount(vector<long long>& a, vector<long long>& tmp, int lo, int mid, int hi) {
    long long inv = 0;
    int i = lo, j = mid, k = lo;
    while (i < mid && j < hi) {
        if (a[j] < a[i]) { inv += mid - i; tmp[k++] = a[j++]; }
        else tmp[k++] = a[i++];
    }
    while (i < mid) tmp[k++] = a[i++];
    while (j < hi) tmp[k++] = a[j++];
    for (k = lo; k < hi; k++) a[k] = tmp[k];
    return inv;
}

// TODO: sortCount
// Merge sort a[lo..hi) recursively and return the number of inversions inside it.
// Base case: a range of size 0 or 1 is sorted and has 0 inversions.
// Otherwise: mid = lo + (hi - lo) / 2, sort both halves, then mergeCount.
// Target: O(n log n) time, O(n) extra space (tmp, allocated once by the caller).
long long sortCount(vector<long long>& a, vector<long long>& tmp, int lo, int hi) {
    if (hi - lo <= 1) return 0;
    int mid = lo + (hi - lo) / 2;
    long long c = sortCount(a, tmp, lo, mid) + sortCount(a, tmp, mid, hi);
    return c + mergeCount(a, tmp, lo, mid, hi);
}

struct Person {
    string name;
    long long score;
};

// TODO: comesBefore
// Comparator for std::sort: return true when x must come BEFORE y.
// Order: higher score first; if scores are equal, name in increasing (A to Z) order.
// Must be a strict weak ordering: comesBefore(p, p) is false. Never use <= or >=.
bool comesBefore(const Person& x, const Person& y) {
    if (x.score != y.score) return x.score > y.score;
    return x.name < y.name;
}

// ---- I/O below is done for you ----
long long mergeSortCount(vector<long long>& a) {
    vector<long long> tmp(a.size());
    return sortCount(a, tmp, 0, (int)a.size());
}

int main() {
    string mode;
    int n;
    cin >> mode >> n;
    if (mode == "inversions") {
        vector<long long> a(n);
        for (auto& x : a) cin >> x;
        long long inv = mergeSortCount(a);
        for (int i = 0; i < n; i++) cout << (i ? " " : "") << a[i];
        cout << "\n" << inv << "\n";
    } else if (mode == "people") {
        vector<Person> people(n);
        for (auto& p : people) cin >> p.name >> p.score;
        sort(people.begin(), people.end(), comesBefore);
        for (const auto& p : people) cout << p.name << " " << p.score << "\n";
    } else {
        cout << "unknown mode " << mode << "\n";
    }
    return 0;
}
