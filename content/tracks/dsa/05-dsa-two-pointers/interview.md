# Interview: Two pointers

### Q: Given a sorted array and a target, find two indices whose values add up to the target.
**Mode:** no-ai

Use opposite ends: `i = 0`, `j = n - 1`. If `a[i] + a[j]` equals the target, return the pair. If it is too small, `a[i]` cannot pair with anything left (its biggest possible partner `a[j]` is not enough), so `i++`. If it is too big, `a[j]` is too big for every remaining partner, so `j--`. Each step discards one element, so O(n) time and O(1) extra space. Loop while `i < j` so an element is never paired with itself, and add as `long long` to avoid overflow.

```cpp
std::pair<int, int> pairSum(const std::vector<int>& a, long long target) {
    int i = 0, j = (int)a.size() - 1;
    while (i < j) {
        long long s = (long long)a[i] + a[j];
        if (s == target) return {i, j};
        if (s < target) i++; else j--;
    }
    return {-1, -1};
}
```

**Follow-ups:**
- What if the array is not sorted? (Hash map in O(n) average, or sort pairs of (value, index) in O(n log n).)
- Find all unique triplets that sum to 0. (Sort, fix one element, run this scan on the rest: O(n^2).)

### Q: Remove duplicates from a sorted array in place and return the new length.
**Mode:** no-ai

Keep a write index `w`: positions before `w` hold the distinct values found so far. `a[0]` is always kept, so `w` starts at 1. Read every `a[r]` from index 1; if it differs from the last kept value `a[w - 1]`, write it to `a[w]` and increment `w`. Because the array is sorted, equal values are adjacent, so comparing with the last kept value is enough. O(n) time, O(1) space.

```cpp
int dedupe(std::vector<int>& a) {
    if (a.empty()) return 0;
    int w = 1;
    for (int r = 1; r < (int)a.size(); r++)
        if (a[r] != a[w - 1]) a[w++] = a[r];
    return w;
}
```

**Follow-ups:**
- Allow each value at most twice. (Compare `a[r]` with `a[w - 2]` when `w >= 2`.)
- Move all zeros to the end while keeping the order of the others.

### Q: Container with most water.
**Mode:** no-ai

The area of lines i and j is `min(h[i], h[j]) * (j - i)`. Start with the widest pair (both ends) and record its area. Then move the shorter line inwards. Proof sketch: every other pair that uses the shorter line is narrower and still capped by that shorter height, so none of them can beat what we just recorded; the shorter line is done. Each step drops one line: O(n) time, O(1) space, versus O(n^2) for all pairs. Use `long long` for the area.

```cpp
long long maxWater(const std::vector<int>& h) {
    long long best = 0;
    int i = 0, j = (int)h.size() - 1;
    while (i < j) {
        best = std::max(best, (long long)std::min(h[i], h[j]) * (j - i));
        if (h[i] < h[j]) i++; else j--;
    }
    return best;
}
```

**Follow-ups:**
- When the heights are equal, does it matter which one you move?
- How is this different from "trapping rain water"?

### Q: An AI assistant wrote this merge of two sorted vectors. Review it.
**Mode:** ai-pair

```cpp
std::vector<int> merge(const std::vector<int>& a, const std::vector<int>& b) {
    std::vector<int> out;
    size_t i = 0, j = 0;
    while (i < a.size() && j < b.size()) {
        if (a[i] < b[j]) out.push_back(a[i++]);
        else out.push_back(b[j++]);
    }
    return out;
}
```

How to verify: test with one empty input (`a = [1, 2]`, `b = []` returns empty, should be `[1, 2]`) and unequal lengths (`a = [1, 9]`, `b = [2]` returns `[1, 2]`, loses 9).

Bug: when one array runs out, the rest of the other is never copied. Fix: after the loop, append `a[i..]` and `b[j..]`. Smaller point: using `<` takes from `b` on ties, so equal elements from `a` do not come first; use `<=` if the merge must be stable (it matters when sorting records by a key). Add `out.reserve(a.size() + b.size())` to avoid reallocations.

Prompt to the AI: "The leftover tail is dropped. Append the remaining elements of both arrays after the loop, use <= for stability, and add tests with an empty array, unequal lengths and duplicates."

**Follow-ups:**
- Merge k sorted log files by timestamp. (Min-heap of the current head of each file: O(N log k).)
- Merge into `a` in place when `a` has enough empty space at the end. (Fill from the back.)

### Q: An AI wrote this "pair with target sum" for a sorted array. It passes the sample. Find the problems.
**Mode:** ai-pair

```cpp
bool hasPair(const std::vector<int>& a, int target) {
    int i = 0, j = a.size() - 1;
    while (i <= j) {
        int s = a[i] + a[j];
        if (s == target) return true;
        if (s < target) i++; else j--;
    }
    return false;
}
```

How to verify, with tests:
1. `a = [5]`, target 10: returns true by pairing 5 with itself. The loop must be `i < j`.
2. `a = [2000000000, 2000000000]`, target 4000000000 does not fit `int`, and the sum overflows. Use `long long` for both the target and the sum.
3. `a = []`: `a.size() - 1` is computed in `size_t` and wraps around to a huge number before being stored in `int j`. It happens to become -1 on common compilers, but the conversion is fragile. Write `int j = (int)a.size() - 1;`.

Prompt to the AI: "Fix the i <= j self-pairing, use long long for the sum and target, compute j safely for an empty array, and give me tests for n = 0, n = 1, overflow and no-pair."

**Follow-ups:**
- What would change if you had to return all pairs, including duplicates?
- Which of these bugs would a random test generator likely miss?
