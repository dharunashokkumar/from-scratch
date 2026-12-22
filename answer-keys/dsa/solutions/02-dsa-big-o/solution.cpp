// Lab: Make it fast
// Count pairs (i, j) with i < j and a[i] + a[j] == k.
// Step 1: countPairsSlow, the simple O(n^2) version.
// Step 2: countPairsFast, O(n) average with a hash map (or O(n log n) with sorting).
// main() prints countPairsFast. Use countPairsSlow to check your fast one on small inputs.
#include <iostream>
#include <unordered_map>
#include <vector>
using namespace std;

// countPairsSlow: check every pair i < j.
// Time O(n^2), extra space O(1). Fine for n up to a few thousand.
// Return long long: with n = 10^5 equal values the answer is about 5 * 10^9.
// The values are stored as long long on purpose: with values near 1.5 * 10^9,
// a[i] + a[j] would overflow an int.
long long countPairsSlow(const vector<long long>& a, long long k) {
    long long count = 0;
    int n = (int)a.size();
    for (int i = 0; i < n; i++)
        for (int j = i + 1; j < n; j++)
            if (a[i] + a[j] == k) count++;
    return count;
}

// countPairsFast: same answer, faster.
// Idea: walk left to right. For each a[j], the partner it needs is k - a[j].
// If you have already seen that partner c times (to the left of j), there are c new pairs.
// Then record a[j] as seen. unordered_map<long long, long long> seen;
// Time O(n) average, extra space O(n).
// Edge cases: n = 0 or n = 1 gives 0. Duplicates count separately (four 2s with k = 4 give 6 pairs).
long long countPairsFast(const vector<long long>& a, long long k) {
    unordered_map<long long, long long> seen;
    long long count = 0;
    for (long long x : a) {
        auto it = seen.find(k - x);
        if (it != seen.end()) count += it->second;
        seen[x]++;
    }
    return count;
}

// ---------------- I/O below: you do not need to change it ----------------
// Input: first line "n k", then n integers. Output: one line, the number of pairs.
int main() {
    int n;
    long long k;
    if (!(cin >> n >> k)) return 0;
    vector<long long> a(n);
    for (auto& x : a) cin >> x;
    long long fast = countPairsFast(a, k);
    if (n <= 2000 && fast != countPairsSlow(a, k)) cout << "MISMATCH\n";
    cout << fast << "\n";
    // To compare while learning, you can temporarily print countPairsSlow(a, k) too.
    return 0;
}
