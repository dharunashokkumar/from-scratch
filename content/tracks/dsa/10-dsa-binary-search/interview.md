# Interview: Binary search

### Q: Find the first and last position of a target in a sorted array (with duplicates). Return -1 -1 if absent.
**Mode:** no-ai

Two binary searches. First position = lowerBound(target): the first index with `a[i] >= target`. If it is `n` or `a[first] != target`, the target is absent. Last position = upperBound(target) - 1: one before the first index with `a[i] > target`.

Both are O(log n), so the total is O(log n) and O(1) space. A linear scan from the found position would be O(n) when all elements are equal, which is what the interviewer tests.

```cpp
int lowerBound(const vector<int>& a, int x) {
    int lo = 0, hi = a.size();
    while (lo < hi) { int mid = lo + (hi - lo) / 2; if (a[mid] < x) lo = mid + 1; else hi = mid; }
    return lo;
}
vector<int> searchRange(const vector<int>& a, int t) {
    int first = lowerBound(a, t);
    if (first == (int)a.size() || a[first] != t) return {-1, -1};
    int last = lowerBound(a, t + 1) - 1;      // upperBound(t) - 1 (careful: t + 1 can overflow at INT_MAX)
    return {first, last};
}
```

**Follow-ups:**
- Count occurrences in O(log n).
- How would you avoid the `t + 1` overflow? (Write a real upperBound with `a[mid] <= x`.)

### Q: Koko eats bananas: piles p[i], h hours, each hour she eats up to k bananas from one pile. Find the minimum k to finish in h hours.
**Mode:** no-ai

The test "can she finish at speed k?" is monotonic: a faster speed never needs more hours. Hours at speed k is the sum of `ceil(p[i] / k)`. Binary search k between 1 and `max(p)` (at max speed each pile takes one hour, and h >= number of piles).

Time O(n log(max p)), space O(1). Use `long long` for the hour sum.

```cpp
bool canFinish(const vector<int>& p, long long h, long long k) {
    long long hours = 0;
    for (int x : p) hours += (x + k - 1) / k;     // ceil(x / k)
    return hours <= h;
}
int minSpeed(const vector<int>& p, long long h) {
    long long lo = 1, hi = *max_element(p.begin(), p.end());
    while (lo < hi) {
        long long mid = lo + (hi - lo) / 2;
        if (canFinish(p, h, mid)) hi = mid; else lo = mid + 1;
    }
    return lo;
}
```

**Follow-ups:**
- Why is the lower bound 1 here, but max(weight) in the ship problem?
- Infra version: the smallest number of workers so a job queue drains within an SLA. Same shape.

### Q: Search for a target in a rotated sorted array of distinct values, in O(log n).
**Mode:** no-ai

Example: [4,5,6,7,0,1,2]. At any mid, at least one half is sorted. If `a[lo] <= a[mid]`, the left half `[lo..mid]` is sorted: if the target lies between `a[lo]` and `a[mid]`, go left, else go right. Otherwise the right half `[mid..hi]` is sorted: if the target lies between `a[mid]` and `a[hi]`, go right, else go left.

O(log n) time, O(1) space.

```cpp
int searchRotated(const vector<int>& a, int t) {
    int lo = 0, hi = (int)a.size() - 1;
    while (lo <= hi) {
        int mid = lo + (hi - lo) / 2;
        if (a[mid] == t) return mid;
        if (a[lo] <= a[mid]) {                       // left half sorted
            if (a[lo] <= t && t < a[mid]) hi = mid - 1; else lo = mid + 1;
        } else {                                     // right half sorted
            if (a[mid] < t && t <= a[hi]) lo = mid + 1; else hi = mid - 1;
        }
    }
    return -1;
}
```

**Follow-ups:**
- Find the rotation point (the minimum) in O(log n).
- With duplicates, why can the worst case become O(n)? (`a[lo] == a[mid] == a[hi]` tells you nothing.)

### Q: An AI wrote this "find first index >= x". It hangs on some inputs. Review it.
**Mode:** ai-pair

```cpp
int firstGE(const vector<int>& a, int x) {
    int lo = 0, hi = a.size() - 1;
    while (lo <= hi) {
        int mid = (lo + hi) / 2;
        if (a[mid] < x) lo = mid + 1;
        else hi = mid;
    }
    return lo;
}
```

How to verify: test tiny arrays, where off-by-one bugs live: `{5}` with x = 5, `{1, 5}` with x = 5, empty array, x larger than all. Add a timeout to the test run.

Bugs:
1. Infinite loop: with `lo <= hi` and `hi = mid`, once `lo == hi` and `a[mid] >= x`, nothing changes. `{5}` with x = 5 hangs.
2. Empty array: `a.size() - 1` is computed in `size_t` (unsigned) and wraps to the largest `size_t` value. Storing it in `int` gives -1 (guaranteed since C++20), so the empty case works only by luck; the same expression used directly in a loop condition would read far past the array.
3. `(lo + hi) / 2` can overflow for very large arrays. Minor here, but say it.

Fix: use one convention consistently. Half-open: `lo = 0, hi = a.size()`, `while (lo < hi)`, `lo = mid + 1` or `hi = mid`, return lo (which can be n, meaning none).

Prompt for the AI: "This hangs on {5}, x = 5 because lo <= hi with hi = mid never shrinks. Rewrite with half-open [lo, hi), return n when none, and add tests for size 0, 1, 2 and x outside the range."

**Follow-ups:**
- Which of the two conventions do you prefer, and why?
- How can a property test catch this? (Compare with `std::lower_bound` on random sorted arrays.)

### Q: An AI wrote "minimum ship capacity". It returns 1 for some inputs. Review it.
**Mode:** ai-pair

```cpp
bool canShip(const vector<int>& w, int D, long long cap) {
    int days = 1; long long load = 0;
    for (int x : w) {
        if (load + x > cap) { days++; load = 0; }
        load += x;
    }
    return days <= D;
}
long long shipCapacity(const vector<int>& w, int D) {
    long long lo = 1, hi = accumulate(w.begin(), w.end(), 0LL);
    while (lo < hi) {
        long long mid = lo + (hi - lo) / 2;
        if (canShip(w, D, mid)) hi = mid; else lo = mid + 1;
    }
    return lo;
}
```

How to verify: hand-check a tiny case: `w = {1, 10}`, D = 2. The answer must be 10 (the 10 must fit in one day). The code returns 1.

The bug: `canShip` assumes `cap >= max(w)`. With cap = 1, the package 10 starts a new day but is still loaded although it does not fit, and the function says yes. Because `lo` starts at 1, the search reaches these invalid capacities. (Also, with a too-small cap the test stops being monotonic, so the binary search itself is no longer valid.)

Fix: start `lo` at `max(w)`, or make `canShip` return false when any `x > cap`. Doing both is safest.

Prompt for the AI: "canShip says yes when a single package is heavier than cap. Start lo at the max weight and return false if x > cap. Add tests: {1, 10} with D = 2 gives 10; D = 1 gives the sum; D >= n gives the max."

**Follow-ups:**
- What is the time complexity, and can `hi` be tightened?
- Why does binary search on the answer require the test to be monotonic?
