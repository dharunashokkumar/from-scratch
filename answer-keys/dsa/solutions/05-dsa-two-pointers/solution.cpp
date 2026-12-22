// Lab: Two pointers drills
// Fill in the four TODO functions. main() already reads the commands and prints results.
#include <algorithm>
#include <iostream>
#include <sstream>
#include <string>
#include <utility>
#include <vector>
using namespace std;

// pairSum: a is sorted ascending. Find indices i < j with a[i] + a[j] == target
// using the standard opposite-ends scan:
//   i = 0, j = n - 1; while (i < j): s = a[i] + a[j];
//   if s == target return {i, j}; if s < target i++; else j--.
// Return the FIRST pair this exact scan finds (the tests depend on it).
// Return {-1, -1} if there is none (also for n = 0 and n = 1).
// Add as long long: values can be near 2 * 10^9.
// Time O(n), extra space O(1).
pair<int, int> pairSum(const vector<int>& a, long long target) {
    int i = 0, j = (int)a.size() - 1;
    while (i < j) {
        long long s = (long long)a[i] + a[j];
        if (s == target) return {i, j};
        if (s < target) i++;
        else j--;
    }
    return {-1, -1};
}

// dedupe: a is sorted ascending. Remove duplicates IN PLACE so that the first k
// positions hold each distinct value once, in order. Return k.
// What is left after position k does not matter. n = 0 returns 0.
// Use a write index w and a read index r; compare a[r] with the last kept value a[w - 1].
// Time O(n), extra space O(1).
int dedupe(vector<int>& a) {
    if (a.empty()) return 0;
    int w = 1;
    for (int r = 1; r < (int)a.size(); r++)
        if (a[r] != a[w - 1]) a[w++] = a[r];
    return w;
}

// mergeSorted: a and b are each sorted ascending. Return one sorted vector with
// all n + m values (duplicates kept). Either may be empty.
// Use index i for a and j for b; take the smaller, take from a when equal.
// Do not forget the leftover tail of whichever array is not finished.
// Time O(n + m), extra space O(n + m) for the result.
vector<int> mergeSorted(const vector<int>& a, const vector<int>& b) {
    vector<int> out;
    out.reserve(a.size() + b.size());
    size_t i = 0, j = 0;
    while (i < a.size() && j < b.size()) {
        if (a[i] <= b[j]) out.push_back(a[i++]);
        else out.push_back(b[j++]);
    }
    while (i < a.size()) out.push_back(a[i++]);
    while (j < b.size()) out.push_back(b[j++]);
    return out;
}

// maxWater: h[i] is the height of a vertical line at x = i.
// Return the max over i < j of min(h[i], h[j]) * (j - i). Fewer than 2 lines: return 0.
// Opposite ends; always move the SHORTER line inwards.
// Use long long for the area (heights can be up to 2 * 10^9).
// Time O(n), extra space O(1).
long long maxWater(const vector<int>& h) {
    long long best = 0;
    int i = 0, j = (int)h.size() - 1;
    while (i < j) {
        long long area = (long long)min(h[i], h[j]) * (j - i);
        best = max(best, area);
        if (h[i] < h[j]) i++;
        else j--;
    }
    return best;
}

// ---------------- I/O below: you do not need to change it ----------------
// Commands, one per line:
//   pair_sum <target> <n> <v1..vn>     -> "i j" or "-1 -1"
//   dedupe <n> <v1..vn>                -> "k: v1 .. vk"  (just "0:" when k = 0)
//   merge <n> <a1..an> <m> <b1..bm>    -> merged values, or (empty)
//   water <n> <h1..hn>                 -> max area
static vector<int> readList(istringstream& in) {
    int n = 0;
    in >> n;
    vector<int> v(n);
    for (auto& x : v) in >> x;
    return v;
}

int main() {
    string line;
    while (getline(cin, line)) {
        istringstream in(line);
        string cmd;
        if (!(in >> cmd)) continue;
        if (cmd == "pair_sum") {
            long long target;
            in >> target;
            vector<int> a = readList(in);
            auto [i, j] = pairSum(a, target);
            cout << i << " " << j << "\n";
        } else if (cmd == "dedupe") {
            vector<int> a = readList(in);
            int k = dedupe(a);
            cout << k << ":";
            for (int t = 0; t < k && t < (int)a.size(); t++) cout << " " << a[t];
            cout << "\n";
        } else if (cmd == "merge") {
            vector<int> a = readList(in);
            vector<int> b = readList(in);
            vector<int> out = mergeSorted(a, b);
            if (out.empty()) cout << "(empty)";
            for (size_t t = 0; t < out.size(); t++) cout << (t ? " " : "") << out[t];
            cout << "\n";
        } else if (cmd == "water") {
            vector<int> h = readList(in);
            cout << maxWater(h) << "\n";
        }
    }
    return 0;
}
