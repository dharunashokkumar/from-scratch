// Lab: Prefix sums and the best stretch
// Fill in the three TODO functions. main() already reads input and prints results.
#include <algorithm>
#include <iostream>
#include <vector>
using namespace std;

// buildPrefix: return p with a.size() + 1 entries where
//   p[0] = 0 and p[i + 1] = p[i] + a[i].
// So p[i] is the sum of the first i elements.
// Time O(n), extra space O(n). Use long long (values can be up to 2 * 10^9).
vector<long long> buildPrefix(const vector<long long>& a) {
    // TODO
    return {};
}

// rangeSum: sum of a[l..r], both inclusive, 0-based, 0 <= l <= r < n.
// Use the prefix array: one subtraction, O(1). No loop here.
long long rangeSum(const vector<long long>& p, int l, int r) {
    // TODO
    return 0;
}

// maxSubarray: the largest sum of a non-empty run of consecutive elements (Kadane).
// a has at least one element.
// If every value is negative, the answer is the largest single value (not 0).
// Time O(n), extra space O(1).
long long maxSubarray(const vector<long long>& a) {
    // TODO: cur = best = a[0]; then cur = max(x, cur + x), best = max(best, cur)
    return 0;
}

// ---------------- I/O below: you do not need to change it ----------------
// Input: n (n >= 1), then n integers, then q, then q lines "l r".
// Output: q lines with the range sums, then one last line with the maximum subarray sum.
int main() {
    int n;
    if (!(cin >> n)) return 0;
    vector<long long> a(n);
    for (auto& x : a) cin >> x;
    vector<long long> p = buildPrefix(a);
    int q;
    cin >> q;
    while (q--) {
        int l, r;
        cin >> l >> r;
        cout << (p.size() == a.size() + 1 ? rangeSum(p, l, r) : 0) << "\n";
    }
    cout << maxSubarray(a) << "\n";
    return 0;
}
