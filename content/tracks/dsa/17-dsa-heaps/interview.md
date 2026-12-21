# Interview: Heaps and priority queues

### Q: Find the k-th largest element in an unsorted array.
**Mode:** no-ai

Keep a min-heap of the k largest values seen so far. For each value, push it; if the heap now has more than k values, pop the smallest. At the end the heap holds the k largest and its top is the k-th largest. Time O(n log k), space O(k). Sorting is O(n log n). Quickselect is O(n) on average but O(n^2) in the worst case.

```cpp
int kthLargest(const vector<int>& nums, int k) {
    priority_queue<int, vector<int>, greater<int>> minq;
    for (int x : nums) {
        minq.push(x);
        if ((int)minq.size() > k) minq.pop();
    }
    return minq.top();
}
```

**Follow-ups:**
- Values arrive as an endless stream. Does the approach still work? (Yes, memory stays O(k).)
- When would you pick quickselect or std::nth_element instead?

### Q: Merge k sorted lists into one sorted list.
**Mode:** no-ai

Put the first item of each list into a min-heap as (value, list index, position). Pop the smallest, append it to the answer, and push the next item from the same list. Each of the N items is pushed and popped once, and the heap never holds more than k entries, so time is O(N log k) and extra space O(k).

```cpp
vector<int> mergeK(const vector<vector<int>>& lists) {
    using T = tuple<int, int, int>;                 // value, list, index
    priority_queue<T, vector<T>, greater<T>> pq;
    for (int i = 0; i < (int)lists.size(); i++)
        if (!lists[i].empty()) pq.push({lists[i][0], i, 0});
    vector<int> out;
    while (!pq.empty()) {
        auto [v, li, j] = pq.top(); pq.pop();
        out.push_back(v);
        if (j + 1 < (int)lists[li].size()) pq.push({lists[li][j + 1], li, j + 1});
    }
    return out;
}
```

**Follow-ups:**
- Compare with merging lists two at a time. (Pairwise in rounds is also O(N log k); one by one is O(N k).)
- How does this relate to merging sorted log files from many servers?

### Q: Design a structure that returns the running median of a stream of numbers.
**Mode:** no-ai

Use two heaps. A max-heap `low` holds the smaller half, a min-heap `high` holds the larger half. Keep their sizes equal or `low` one bigger. Insert: push into `low`, move `low.top()` to `high`, and if `high` became bigger, move its top back. The median is `low.top()` (odd count) or the average of both tops (even count). Insert O(log n), median O(1).

**Follow-ups:**
- What if you also need to delete arbitrary values? (Lazy deletion with a hash map, or two multisets.)
- What type do you return for the average of two ints? (double, and watch overflow when adding.)

### Q: An AI assistant wrote this siftDown for a min-heap. Review it.
**Mode:** ai-pair

```cpp
void siftDown(vector<int>& a, int i) {
    int n = a.size();
    while (2 * i + 1 < n) {
        int c = 2 * i + 1;
        if (a[c] < a[i]) { swap(a[c], a[i]); i = c; }
        else break;
    }
}
```

It only ever looks at the left child. Find a failing case: pop from the valid heap 1 3 2 4. Pop removes 1 and moves the last value 4 to the root, giving 4 3 2. The left child 3 < 4, swap: 3 4 2. Now the root is 3 but 2 is smaller, so the heap is broken and the next pop returns 3 instead of 2. Fix: pick the smaller of the two children (check the right child index is < n) and stop if that child is not smaller. A good test set: duplicates, reverse-sorted pushes, and popping everything to check the output is sorted. Prompt back: "siftDown ignores the right child. Compare both children, swap with the smaller one, and add a test that pushes 10..1 and pops all of them."

**Follow-ups:**
- Write a quick checker: after every operation, verify `a[(i-1)/2] <= a[i]` for all i > 0.
- How would a randomized test against std::priority_queue catch this?

### Q: You asked an AI for "a priority queue of jobs, cheapest cost first". It produced this. Is it right?
**Mode:** ai-pair

```cpp
struct Job { string name; int cost; };
auto cmp = [](const Job& a, const Job& b) { return a.cost < b.cost; };
priority_queue<Job, vector<Job>, decltype(cmp)> pq(cmp);
```

Verify with three jobs of cost 5, 1, 9 and print `pq.top()`: it gives cost 9. The comparator in std::priority_queue means "a has lower priority than b", and the top is the highest priority. With `<`, larger cost wins, so this is a max-heap. Fix: `return a.cost > b.cost;`. Also ask about ties: if two jobs have the same cost, should the older one go first? Then compare a sequence number as a tie breaker. Prompt back: "top() returns the most expensive job. Flip the comparison to >, add a tie breaker on submit order, and add a test with three jobs."

**Follow-ups:**
- Why does `greater<int>` make a min-heap?
- Can you change a job's cost after pushing it? (Not in place; push a new entry and skip stale ones on pop.)
