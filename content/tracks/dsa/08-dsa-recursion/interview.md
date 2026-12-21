# Interview: Recursion and backtracking

### Q: Return all subsets of an array of distinct integers.
**Mode:** no-ai

Approach: backtracking. Every node of the recursion is a valid subset, so record `path` at the start of each call. Then for each index `i` from `start` onward: choose `v[i]`, recurse with `start = i + 1` (so each element is used at most once and order does not repeat), un-choose.

There are 2^n subsets, and copying each one costs up to n, so time is O(2^n * n). Extra space is O(n) for the path and the stack depth, plus the output.

```cpp
void rec(const vector<int>& v, int start, vector<int>& path, vector<vector<int>>& out) {
    out.push_back(path);
    for (int i = start; i < (int)v.size(); i++) {
        path.push_back(v[i]);
        rec(v, i + 1, path, out);
        path.pop_back();
    }
}
vector<vector<int>> subsets(const vector<int>& v) {
    vector<vector<int>> out; vector<int> path;
    rec(v, 0, path, out);
    return out;
}
```

**Follow-ups:**
- The array has duplicates; return each subset once. (Sort, then skip `v[i] == v[i-1]` when `i > start`.)
- Do it without recursion. (Bitmasks: for mask in 0..2^n-1, bit i set means include v[i].)
- Only subsets of size k (combinations)? (Record only when `path.size() == k`, and stop early.)

### Q: Return all permutations of distinct integers.
**Mode:** no-ai

Approach: build the permutation one position at a time. Keep `used[i]`. At each depth, try every unused element: mark it, push it, recurse, pop it, unmark it. When `path` has n elements, record it.

There are n! permutations, each of length n: O(n! * n) time, O(n) extra space besides the output. If the input is sorted and you try indices in increasing order, the output is in lexicographic order.

```cpp
void rec(const vector<int>& v, vector<bool>& used, vector<int>& path, vector<vector<int>>& out) {
    if (path.size() == v.size()) { out.push_back(path); return; }
    for (size_t i = 0; i < v.size(); i++) {
        if (used[i]) continue;
        used[i] = true; path.push_back(v[i]);
        rec(v, used, path, out);
        path.pop_back(); used[i] = false;
    }
}
```

**Follow-ups:**
- With duplicates? (Sort; skip `v[i]` if it equals `v[i-1]` and `v[i-1]` is not used.)
- How does `std::next_permutation` produce the next one in O(n) without recursion?

### Q: Implement pow(x, n) for a double x and an int n that can be negative.
**Mode:** no-ai

Fast exponentiation: `x^n = (x^(n/2))^2`, times x if n is odd. That is O(log n) multiplications and O(log n) recursion depth, versus O(n) for a simple loop.

For negative n, compute `1 / x^(-n)`. Trap: `-n` overflows when `n == INT_MIN` (-2147483648 has no positive int). Convert to `long long` first.

```cpp
double powPos(double x, long long n) {
    if (n == 0) return 1.0;
    double half = powPos(x, n / 2);
    return (n % 2) ? half * half * x : half * half;
}
double myPow(double x, int n) {
    long long N = n;
    return N < 0 ? 1.0 / powPos(x, -N) : powPos(x, N);
}
```

**Follow-ups:**
- Write it as a loop over the bits of n (no recursion).
- Where is modular fast power used in real systems? (RSA and Diffie-Hellman key exchange compute a^b mod m with huge b.)

### Q: An AI wrote this permutations function. The output has missing and repeated rows. Review it.
**Mode:** ai-pair

```cpp
void rec(vector<int>& v, vector<bool>& used, vector<int>& path, vector<vector<int>>& out) {
    if (path.size() == v.size()) { out.push_back(path); return; }
    for (size_t i = 0; i < v.size(); i++) {
        if (used[i]) continue;
        used[i] = true;
        path.push_back(v[i]);
        rec(v, used, path, out);
        path.pop_back();
    }
}
```

How to verify: run it on `{1, 2, 3}`. Expected 6 rows. Count the rows and look for duplicates. A quick automatic check: compare with `std::next_permutation` output for n up to 6.

The bug: `used[i]` is never reset to false (the un-choose step is half done). After the first full branch, elements stay marked as used, so later branches have nothing to choose. For `{1, 2, 3}` it prints only `{1, 2, 3}`.

Fix: add `used[i] = false;` after `path.pop_back();`. Every change made before the recursive call must be undone after it.

Prompt for the AI: "rec never resets used[i] after recursion, so it returns 1 row for n = 3. Restore used[i] after pop_back and add a test that the count is n! for n = 0..5."

**Follow-ups:**
- What should n = 0 return? (One empty permutation. Say the contract out loud.)
- Is passing `v` by non-const reference a problem here?

### Q: An AI wrote modular fast power for a crypto helper. Review it.
**Mode:** ai-pair

```cpp
long long power(long long a, long long b, long long m) {
    if (b == 0) return 1;
    long long half = power(a, b / 2, m);
    long long r = half * half % m;
    if (b % 2 == 1) r = r * a % m;
    return r;
}
```

Tests to try: `power(5, 0, 1)` (expected 0, it returns 1), `power(10^18, 2, 10^18 - 11)` (expected 121), and `power(2, 10, 1000)` (24, the easy case it passes).

Problems:
1. `b == 0` returns 1 even when `m == 1`. Return `1 % m`.
2. `half * half` overflows `long long` when m is above about 3 * 10^9 (half can be up to m - 1). Use `(__int128)half * half % m`.
3. `r * a` overflows when `a` is large and is not reduced. Use `a % m` and the same 128-bit multiply.

The recursion shape (one recursive call, O(log b)) is correct.

Prompt for the AI: "Use __int128 for both multiplications, reduce a by m, return 1 % m for b == 0. Add tests for m = 1 and m near 10^18."

**Follow-ups:**
- What if `__int128` is not available (MSVC)? (Multiply with doubling: add-and-shift in O(log) steps, or use a library type.)
- How deep is the recursion for b = 10^18? (About 60 levels: safe.)
