// Lab: Window drills (sliding window)
// Build: g++ -std=c++20 -O2 -Wall main.cpp -o main
// Run:   ./main < input.txt
#include <algorithm>
#include <climits>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

// Returned by maxSumK when there is no window of size k.
const long long NO_WINDOW = LLONG_MIN;

// TODO: maxSumK
// Return the largest sum of k consecutive values of v.
// If k > v.size() (or k < 1) there is no window: return NO_WINDOW.
// Target: O(n) time, O(1) extra space (fixed-size sliding window).
// Edge cases: k == n (one window), all values negative (answer is negative, not 0).
long long maxSumK(const vector<long long>& v, int k) {
    int n = v.size();
    if (k < 1 || k > n) return NO_WINDOW;
    long long sum = 0;
    for (int i = 0; i < k; i++) sum += v[i];
    long long best = sum;
    for (int r = k; r < n; r++) { sum += v[r] - v[r - k]; best = max(best, sum); }
    return best;
}

// TODO: longestUnique
// Return the length of the longest substring of s with no repeated character.
// s has at least 1 character; any ASCII character may appear.
// Target: O(n) time, O(256) extra space (variable-size window + last-seen index).
// Edge cases: all same characters ("aaaa" -> 1), "abba" (-> 2, do not move l backwards).
int longestUnique(const string& s) {
    int last[256]; fill(last, last + 256, -1);
    int l = 0, best = 0;
    for (int r = 0; r < (int)s.size(); r++) {
        unsigned char c = s[r];
        if (last[c] >= l) l = last[c] + 1;
        last[c] = r;
        best = max(best, r - l + 1);
    }
    return best;
}

// TODO: minLen
// All values in v are positive. Return the length of the shortest contiguous
// subarray whose sum is >= target, or 0 if no subarray reaches target.
// Target: O(n) time, O(1) extra space (grow with r, shrink with l).
// Edge cases: empty v, one element already >= target, whole array needed.
int minLen(long long target, const vector<long long>& v) {
    long long sum = 0; int l = 0, best = INT_MAX;
    for (int r = 0; r < (int)v.size(); r++) {
        sum += v[r];
        while (sum >= target) { best = min(best, r - l + 1); sum -= v[l++]; }
    }
    return best == INT_MAX ? 0 : best;
}

// ---- I/O below is done for you ----
static vector<long long> readValues(int n) {
    vector<long long> v(n);
    for (auto& x : v) cin >> x;
    return v;
}

int main() {
    string cmd;
    while (cin >> cmd) {
        if (cmd == "max_k") {
            int k, n;
            cin >> k >> n;
            vector<long long> v = readValues(n);
            long long r = maxSumK(v, k);
            if (r == NO_WINDOW) cout << "NONE\n";
            else cout << r << "\n";
        } else if (cmd == "longest_unique") {
            string s;
            cin >> s;
            cout << longestUnique(s) << "\n";
        } else if (cmd == "min_len") {
            long long target;
            int n;
            cin >> target >> n;
            vector<long long> v = readValues(n);
            cout << minLen(target, v) << "\n";
        } else {
            cout << "unknown command " << cmd << "\n";
        }
    }
    return 0;
}
