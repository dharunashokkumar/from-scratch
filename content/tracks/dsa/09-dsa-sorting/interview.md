# Interview: Sorting

### Q: Count the inversions in an array (pairs i < j with a[i] > a[j]).
**Mode:** no-ai

Brute force checks every pair: O(n^2). Better: piggyback on merge sort. Inversions are either inside the left half, inside the right half, or cross pairs. The first two come from the recursive calls. Cross pairs are counted while merging: when the right front `a[j]` is strictly smaller than the left front `a[i]`, it is also smaller than every remaining left element (the left half is sorted), so add `mid - i`.

O(n log n) time, O(n) extra space. The count can reach n(n-1)/2, about 5 * 10^9 for n = 10^5, so use `long long`.

```cpp
long long sortCount(vector<int>& a, vector<int>& tmp, int lo, int hi) {   // [lo, hi)
    if (hi - lo <= 1) return 0;
    int mid = lo + (hi - lo) / 2;
    long long inv = sortCount(a, tmp, lo, mid) + sortCount(a, tmp, mid, hi);
    int i = lo, j = mid, k = lo;
    while (i < mid && j < hi) {
        if (a[j] < a[i]) { inv += mid - i; tmp[k++] = a[j++]; }
        else tmp[k++] = a[i++];
    }
    while (i < mid) tmp[k++] = a[i++];
    while (j < hi) tmp[k++] = a[j++];
    copy(tmp.begin() + lo, tmp.begin() + hi, a.begin() + lo);
    return inv;
}
```

**Follow-ups:**
- What does the inversion count tell you? (How far from sorted the array is; insertion sort does exactly that many swaps.)
- Can you do it with a Fenwick tree instead? (Yes, also O(n log n), after compressing values.)

### Q: Merge overlapping intervals.
**Mode:** no-ai

Sort intervals by start. Walk through them keeping the last merged interval. If the next one starts at or before the current end, extend the end with `max`. Otherwise start a new interval. Sorting makes overlapping intervals neighbours, which is why one pass is enough.

O(n log n) for the sort plus O(n) for the pass. Backend example: merging maintenance windows or overlapping IP ranges.

```cpp
vector<pair<int,int>> mergeIntervals(vector<pair<int,int>> v) {
    sort(v.begin(), v.end());                       // by start, then end
    vector<pair<int,int>> out;
    for (auto [s, e] : v) {
        if (!out.empty() && s <= out.back().second)
            out.back().second = max(out.back().second, e);
        else out.push_back({s, e});
    }
    return out;
}
```

**Follow-ups:**
- Do [1,2] and [2,3] overlap? (Clarify the contract: touching endpoints.)
- Insert one new interval into an already merged sorted list in O(n).

### Q: Quicksort or merge sort? And what does std::sort actually do?
**Mode:** no-ai

Merge sort: O(n log n) always, stable, needs O(n) extra memory, sequential access (good for linked lists and for files on disk). Quicksort: O(n log n) on average, O(n^2) worst case with bad pivots, in-place, very cache-friendly, usually the fastest in RAM, not stable.

`std::sort` is introsort: quicksort, but if the recursion gets deeper than about 2 log n it switches to heapsort (so the worst case stays O(n log n)), and small ranges finish with insertion sort. `std::stable_sort` is a merge sort.

Infra angle: sorting data larger than RAM (a 100 GB log file) uses an external merge sort: sort chunks that fit in memory, write them as sorted runs, then k-way merge the runs with a min-heap. GNU `sort` does this.

**Follow-ups:**
- Why is a random pivot enough in practice?
- When would you use counting sort? (Small integer range, such as HTTP status codes or ages: O(n + K).)

### Q: An AI wrote a comparator to sort jobs by priority (high first). It crashes sometimes in production. Review it.
**Mode:** ai-pair

```cpp
struct Job { int priority; string id; };
sort(jobs.begin(), jobs.end(), [](const Job& a, const Job& b) {
    return a.priority >= b.priority;
});
```

How to verify: test with many equal priorities (for example 100 jobs, all priority 5). Build with `-D_GLIBCXX_DEBUG`, which checks comparators and reports an invalid one. Without it, this can read past the end of the vector and crash, or silently give garbage.

The bug: `>=` returns true for equal jobs, so `comp(a, a)` is true. That breaks strict weak ordering, and `std::sort` is allowed to do anything.

Fix: `return a.priority > b.priority;`. If the output must be deterministic for equal priorities, add a tie-breaker (`if (a.priority != b.priority) return a.priority > b.priority; return a.id < b.id;`) or use `std::stable_sort` to keep the input order.

Prompt for the AI: "The comparator uses >= which is not a strict weak ordering and is undefined behaviour for equal keys. Use >, add a tie-break on id, and add a test with 1000 equal priorities under _GLIBCXX_DEBUG."

**Follow-ups:**
- Why does it only crash "sometimes"? (It depends on how many equal elements there are and how introsort partitions them.)
- What does `std::tie(b.priority, a.id) < std::tie(a.priority, b.id)` do?

### Q: An AI wrote inversion counting with merge sort. The numbers look too small. Review it.
**Mode:** ai-pair

```cpp
long long mergeCount(vector<int>& a, int lo, int mid, int hi) {
    vector<int> tmp;
    long long inv = 0;
    int i = lo, j = mid;
    while (i < mid && j < hi) {
        if (a[i] <= a[j]) tmp.push_back(a[i++]);
        else { tmp.push_back(a[j++]); inv++; }
    }
    while (i < mid) tmp.push_back(a[i++]);
    while (j < hi) tmp.push_back(a[j++]);
    copy(tmp.begin(), tmp.end(), a.begin() + lo);
    return inv;
}
```

How to verify: compare with a brute-force O(n^2) counter on small arrays. Reverse sorted `[4, 3, 2, 1]` must give 6. `[3, 4, 1, 2]` must give 4; this code gives 2.

The bug: `inv++` counts only one inversion when `a[j]` jumps ahead, but `a[j]` is smaller than every remaining element of the left half. It must add `mid - i`.

The sorting part is correct, and `<=` correctly treats equal values as non-inversions. A second, performance issue: a new `vector` is allocated on every merge call (about n allocations). Allocate one buffer of size n once and pass it down.

Prompt for the AI: "inv++ should be inv += mid - i. Also reuse one temp buffer. Add a randomized test comparing against brute force for n up to 8."

**Follow-ups:**
- Why is a randomized comparison with brute force such a good test for AI-written code?
- How large can the answer be for n = 2 * 10^5?
