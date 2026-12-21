# Interview: Sliding window

### Q: Longest substring without repeating characters.
**Mode:** no-ai

Approach: keep a window [l..r] that never contains a repeated character. Move r one step at a time. Keep `last[c]`, the last index where character c was seen. When the new character was seen inside the window (`last[c] >= l`), jump `l` to `last[c] + 1`. After each step the window is valid, so update `best = max(best, r - l + 1)`.

Why it works: every valid substring ending at r starts at l or later, and l is the smallest valid start. Complexity: O(n) time, because r moves n times and l only moves right. O(256) extra space for ASCII.

```cpp
int lengthOfLongestSubstring(const string& s) {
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
```

**Follow-ups:**
- What if the string is Unicode? (Use `unordered_map<char32_t, int>` or work on code points.)
- Return the substring itself, not only the length.
- Longest substring with at most k distinct characters? (Count map, shrink while the map has more than k keys.)

### Q: Maximum average of any k consecutive elements.
**Mode:** no-ai

Approach: fixed-size window. Sum the first k values, then slide: add `v[r]`, subtract `v[r-k]`, track the maximum sum. The maximum average is `best / k` (as a double). Dividing only once at the end avoids rounding errors in the loop. Start `best` at the first window's sum, not at 0, because all values may be negative.

Complexity: O(n) time, O(1) space. Brute force recomputes each window: O(n*k).

```cpp
double maxAverage(const vector<int>& v, int k) {
    long long sum = 0;
    for (int i = 0; i < k; i++) sum += v[i];
    long long best = sum;
    for (int r = k; r < (int)v.size(); r++) {
        sum += v[r] - v[r - k];
        best = max(best, sum);
    }
    return (double)best / k;
}
```

**Follow-ups:**
- What if k > n? (Say what you return before coding: error, or no answer.)
- Window of at least k elements instead of exactly k? (Harder: binary search on the answer plus prefix sums.)

### Q: Shortest subarray with sum at least target. Then: what if numbers can be negative?
**Mode:** no-ai

Positive numbers: grow r and add `v[r]`. While the sum is >= target, record `r - l + 1` and remove `v[l]`, l++. O(n) time, O(1) space. Return 0 if nothing was recorded.

With negatives the window breaks: removing a negative number from the left makes the sum bigger, so "shrink while valid" can stop too early and "grow until valid" can skip answers. The interviewer wants you to notice this. The known fix for "shortest subarray with sum >= k" with negatives uses prefix sums and a monotonic deque (O(n)). For "count subarrays with sum exactly k" with negatives, use prefix sums + a hash map (O(n) average).

**Follow-ups:**
- Prove the positive version never misses the answer.
- Count subarrays with sum exactly k when there are negatives.

### Q: An AI assistant wrote this "longest substring without repeats". Review it.
**Mode:** ai-pair

```cpp
int longestUnique(const string& s) {
    unordered_map<char, int> last;
    int l = 0, best = 0;
    for (int r = 0; r < (int)s.size(); r++) {
        if (last.count(s[r])) l = last[s[r]] + 1;
        last[s[r]] = r;
        best = max(best, r - l + 1);
    }
    return best;
}
```

How to verify: run small cases where you know the answer: "abcabcbb" (3), "bbbb" (1), "pwwkew" (3), and a case where a character repeats from **before** the window: "abba" (2).

The bug: on "abba", at r = 3 the old 'a' is at index 0, which is already outside the window (l = 2). The code sets `l = 1`, moving the window backwards, and the window "bba" (length 3) now contains two 'b's. It returns 3 instead of 2.

Fix: only jump forward: `if (last.count(s[r]) && last[s[r]] >= l) l = last[s[r]] + 1;` or `l = max(l, last[s[r]] + 1);`.

Prompt for the AI: "Your function returns 3 for \"abba\"; the answer is 2. l must never move left. Fix it and add tests for abba, empty string, and all same characters."

**Follow-ups:**
- Why is the original still O(n) even though it is wrong?
- Would you keep `unordered_map` or switch to `int last[256]`? (Array is faster and simpler for ASCII.)

### Q: An AI wrote max sum of k consecutive numbers. Review it.
**Mode:** ai-pair

```cpp
int maxSumK(vector<int>& v, int k) {
    int sum = 0, best = 0;
    for (int r = 0; r < v.size(); r++) {
        sum += v[r];
        if (r >= k) sum -= v[r - k];
        if (r >= k - 1) best = max(best, sum);
    }
    return best;
}
```

Tests to try: all negative values (`{-3, -1, -2}`, k = 2: answer -3), k > n, and large values (three times 1000000000, k = 2).

Problems found:
1. `best = 0` is wrong when every window sum is negative: it returns 0 instead of -3. Start best at the first full window, or at `LLONG_MIN`.
2. `int` overflows for large values: 2000000000 does not fit. Use `long long`.
3. k > n silently returns 0. Decide a contract (return an error value or `optional`).
4. Minor: `r < v.size()` compares signed and unsigned (a compiler warning).

The sliding logic itself (add right, subtract `v[r-k]`) is correct.

**Follow-ups:**
- Write the three tests as asserts before asking the AI to fix it.
- Return the start index of the best window as well.
