// Lab: Hash map drills
// Build: g++ -std=c++20 -O2 -Wall main.cpp -o main
// Run:   ./main < input.txt
#include <algorithm>
#include <iostream>
#include <string>
#include <unordered_map>
#include <unordered_set>
#include <utility>
#include <vector>
using namespace std;

// TODO: twoSum
// Scan j = 0, 1, 2, ... For each j, if some earlier i < j has v[i] + v[j] == target,
// return {i, j} using the SMALLEST such i. Return the first j that works.
// If no pair exists, return {-1, -1}. An element cannot pair with itself.
// Target: O(n) average time with unordered_map<long long, int> (value -> first index).
// Edge cases: n = 0 or 1, duplicates (keep the first index), negative numbers.
pair<int, int> twoSum(const vector<long long>& v, long long target) {
    unordered_map<long long, int> first;
    for (int j = 0; j < (int)v.size(); j++) {
        auto it = first.find(target - v[j]);
        if (it != first.end()) return {it->second, j};
        first.try_emplace(v[j], j);
    }
    return {-1, -1};
}

// TODO: firstUnique
// Return the index of the first character in s that occurs exactly once, or -1.
// Target: O(n) time, two passes, O(1) extra space (only 26 letters) or a hash map.
int firstUnique(const string& s) {
    int cnt[26] = {0};
    for (char c : s) cnt[c - 'a']++;
    for (int i = 0; i < (int)s.size(); i++) if (cnt[s[i] - 'a'] == 1) return i;
    return -1;
}

// TODO: countSubarraysSumK
// Return how many contiguous, non-empty subarrays of v have sum exactly k.
// Values can be negative, so the sliding window does NOT work here.
// Target: O(n) average time using prefix sums + unordered_map<long long, long long>.
// Edge cases: start the map with {0: 1}; all zeros; n = 0 gives 0.
long long countSubarraysSumK(const vector<long long>& v, long long k) {
    unordered_map<long long, long long> seen{{0, 1}};
    long long p = 0, count = 0;
    for (long long x : v) {
        p += x;
        auto it = seen.find(p - k);
        if (it != seen.end()) count += it->second;
        seen[p]++;
    }
    return count;
}

// TODO: countAnagramGroups
// Words that are anagrams of each other (same letters, same counts) form one group.
// Return the number of groups. Equal words belong to the same group.
// Target: O(n * L log L) for n words of length L.
int countAnagramGroups(const vector<string>& words) {
    unordered_set<string> keys;
    for (string w : words) { sort(w.begin(), w.end()); keys.insert(w); }
    return keys.size();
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
        if (cmd == "two_sum") {
            long long target;
            int n;
            cin >> target >> n;
            vector<long long> v = readValues(n);
            auto [i, j] = twoSum(v, target);
            cout << i << " " << j << "\n";
        } else if (cmd == "first_unique") {
            string s;
            cin >> s;
            cout << firstUnique(s) << "\n";
        } else if (cmd == "subarray_sum_k") {
            long long k;
            int n;
            cin >> k >> n;
            vector<long long> v = readValues(n);
            cout << countSubarraysSumK(v, k) << "\n";
        } else if (cmd == "group_anagrams") {
            int n;
            cin >> n;
            vector<string> words(n);
            for (auto& w : words) cin >> w;
            cout << countAnagramGroups(words) << "\n";
        } else {
            cout << "unknown command " << cmd << "\n";
        }
    }
    return 0;
}
