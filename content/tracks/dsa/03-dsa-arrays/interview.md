# Interview: Arrays and vectors

### Q: Find the maximum subarray sum.
**Mode:** no-ai

Brute force checks every (start, end) pair: O(n^2) with a running sum, O(n^3) without. Kadane does it in one pass. Keep `cur`, the best sum of a subarray that ends at the current index. For each x, either extend the previous run (`cur + x`) or start fresh (`x`), whichever is bigger. Track the best `cur` ever seen. It works because a run with a negative sum never helps whatever comes after it. Time O(n), space O(1). Start from `a[0]`, not 0, so all-negative arrays return their largest element.

```cpp
long long maxSubarray(const std::vector<long long>& a) {
    long long cur = a[0], best = a[0];
    for (size_t i = 1; i < a.size(); i++) {
        cur = std::max(a[i], cur + a[i]);
        best = std::max(best, cur);
    }
    return best;
}
```

**Follow-ups:**
- Return the start and end indices too. (Remember where the current run started when you reset.)
- What if the array is circular? (Answer is max of normal Kadane and total minus the minimum subarray, unless all are negative.)

### Q: Answer many "sum of a[l..r]" queries on a fixed array.
**Mode:** no-ai

Build a prefix array `p` of size n + 1 with `p[0] = 0` and `p[i + 1] = p[i] + a[i]`. Then the sum of `a[l..r]` is `p[r + 1] - p[l]`. Building is O(n) time and O(n) space, each query is O(1). Use `long long`. The extra 0 at the front removes the special case for l = 0.

```cpp
std::vector<long long> p(n + 1, 0);
for (int i = 0; i < n; i++) p[i + 1] = p[i] + a[i];
auto query = [&](int l, int r) { return p[r + 1] - p[l]; };
```

**Follow-ups:**
- What if values change between queries? (Prefix sums break: each update is O(n). Use a Fenwick tree or segment tree for O(log n).)
- Count subarrays whose sum equals k. (Prefix sums plus a hash map of seen prefix values, O(n).)

### Q: Rotate an array right by k steps using O(1) extra space.
**Mode:** no-ai

First set `k = k % n` (and return if n is 0). Then reverse the whole array, reverse the first k elements, and reverse the remaining n - k. Example: [1,2,3,4,5], k = 2: reverse all gives [5,4,3,2,1], reverse first 2 gives [4,5,3,2,1], reverse the rest gives [4,5,1,2,3]. Each element moves a constant number of times: O(n) time, O(1) extra space.

```cpp
void rotateRight(std::vector<int>& a, int k) {
    int n = a.size();
    if (n == 0) return;
    k %= n;
    std::reverse(a.begin(), a.end());
    std::reverse(a.begin(), a.begin() + k);
    std::reverse(a.begin() + k, a.end());
}
```

**Follow-ups:**
- Why is `k %= n` needed? (k can be larger than n.)
- How would you rotate left instead?

### Q: An AI assistant wrote this Kadane function. It passes the sample test. Review it.
**Mode:** ai-pair

```cpp
int maxSubarray(const std::vector<int>& a) {
    int cur = 0, best = 0;
    for (int x : a) {
        cur = std::max(0, cur + x);
        best = std::max(best, cur);
    }
    return best;
}
```

How to verify: run edge cases the sample does not cover. An all-negative array `[-3, -1, -2]` should give -1, but this returns 0 (the empty subarray, which the problem does not allow). Large values `[2000000000, 2000000000]` overflow `int`.

Fix: start `cur` and `best` at `a[0]`, use `cur = max(x, cur + x)`, and use `long long` for the sums and return type. Also decide what to do for an empty input (throw, or document that n >= 1).

Prompt to the AI: "This returns 0 for all-negative input and overflows int. Rewrite it with long long, require a non-empty subarray, and add tests for all-negative, single element and large values."

**Follow-ups:**
- When would the "empty subarray allowed, answer at least 0" version actually be correct?
- What other tests would you ask the AI to generate?

### Q: An AI wrote this to remove every negative number from a vector. Is it correct and fast?
**Mode:** ai-pair

```cpp
void removeNegatives(std::vector<int>& v) {
    for (size_t i = 0; i < v.size(); i++)
        if (v[i] < 0) v.erase(v.begin() + i);
}
```

Two problems. Correctness: after `erase`, the next element slides into index i, but the loop does `i++` and skips it. `[-1, -2, 3]` gives `[-2, 3]`. Speed: each `erase` shifts the rest of the vector, so many negatives make it O(n^2).

How to verify: test two negatives in a row, all negatives, and an empty vector.

Fix: one pass with a write index (O(n), O(1) extra space), or the erase-remove idiom:

```cpp
v.erase(std::remove_if(v.begin(), v.end(), [](int x) { return x < 0; }), v.end());
```

**Follow-ups:**
- Explain what `std::remove_if` actually does (it moves kept elements forward and returns the new logical end; it does not change the size).
- Does the order of the kept elements stay the same? (Yes.)
