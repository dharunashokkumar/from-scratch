# Interview: Patterns cheat sheet and timed OA

### Q: Longest subarray with sum exactly k. Values can be negative. n up to 2 * 10^5.
**Mode:** no-ai

Constraint math first: O(n^2) is 4 * 10^10, too slow, so aim for O(n). Sliding window needs all values positive, so it is out. Use prefix sums: if `P[j]` is the sum of the first j values, the subarray between i and j has sum `P[j] - P[i]`. For each j, look for an earlier i with `P[i] = P[j] - k`. To make the subarray as long as possible, keep the **first** index of every prefix sum in a hash map, seeded with `{0: 0}`. O(n) average time, O(n) space.

```cpp
int longestSubarraySumK(const vector<long long>& a, long long k) {
    unordered_map<long long, int> first{{0, 0}};
    long long sum = 0;
    int best = 0;
    for (int j = 1; j <= (int)a.size(); j++) {
        sum += a[j - 1];
        auto it = first.find(sum - k);
        if (it != first.end()) best = max(best, j - it->second);
        first.emplace(sum, j);           // emplace does nothing if the key exists: keeps the first index
    }
    return best;
}
```

**Follow-ups:**
- Count all subarrays with sum k instead. (Store how many times each prefix sum was seen.)
- All values are positive now. What is simpler? (Sliding window, O(1) extra space.)
- What is the worst case of unordered_map, and how could an adversarial test hit it?

### Q: Count islands in a grid of '0' and '1', joined up, down, left and right.
**Mode:** no-ai

Scan the grid. Each time you meet a '1' that has not been visited, add one to the count and flood the whole island with BFS so it is never counted again. Mark a cell when you push it, not when you pop it, or one cell can be pushed up to four times. Every cell is pushed at most once: O(r * c) time, O(r * c) space in the worst case for the queue. I would mention that recursive DFS is shorter to write but can reach a depth of r * c, about 10^6 for a 1000 x 1000 grid of land, which can overflow the default stack.

**Follow-ups:**
- Diagonals also connect. What changes? (8 direction pairs.)
- Return the size of the largest island.
- The grid is too big for memory and arrives row by row. (Union-find over two rows at a time.)

### Q: You open an OA with two problems and 90 minutes. What do you do in the first five minutes?
**Mode:** no-ai

Read both problems fully, including constraints and the sample output format. For each, write the largest n and value limits, then translate them into a target complexity (10^5 means O(n log n), 10^3 means O(n^2) is fine, values up to 10^9 summed means `long long`). Name a candidate pattern for each from the signals: "contiguous" means window or prefix sums, "fewest steps" means BFS, "min over choices" means DP. Start with the problem I am more confident about, because a fully solved problem usually scores more than two half-solved ones. Add the fast I/O lines before writing anything else.

**Follow-ups:**
- You have 20 minutes left and only a brute force for problem 2. What do you submit?
- How do you test without the hidden test cases?

### Q: An AI assistant wrote this for "longest subarray with sum k". It passes the sample. Review it.
**Mode:** ai-pair

```cpp
int longestSubarraySumK(const vector<long long>& a, long long k) {
    int l = 0, best = 0;
    long long sum = 0;
    for (int r = 0; r < (int)a.size(); r++) {
        sum += a[r];
        while (sum > k && l <= r) sum -= a[l++];
        if (sum == k) best = max(best, r - l + 1);
    }
    return best;
}
```

The sample probably had only positive values. Check the constraints: values can be negative, and the shrink rule "sum too big, so drop from the left" is only valid when every value is positive. Counter-example: a = [5, -5, 3], k = 3. The answer is 3 (5 - 5 + 3). The code shrinks at r = 0 (sum 5 > 3), losing the 5, so the sum stays below k for the rest of the scan and it returns 0. Fix: prefix sums with a hash map of first indices (see the first question). To prompt the assistant: "Values can be negative. Give me a counter-example where this sliding window fails, then rewrite it with prefix sums, and list the edge cases you tested." Then run your own counter-example; do not trust its list.

**Follow-ups:**
- Under what exact condition is the sliding-window version correct?
- Write three tests that would have caught this before submitting.

### Q: The AI's island counter uses recursive DFS. All visible tests pass. Would you submit it?
**Mode:** ai-pair

```cpp
void dfs(vector<string>& g, int i, int j) {
    if (i < 0 || j < 0 || i >= (int)g.size() || j >= (int)g[0].size() || g[i][j] != '1') return;
    g[i][j] = '0';
    dfs(g, i + 1, j); dfs(g, i - 1, j); dfs(g, i, j + 1); dfs(g, i, j - 1);
}
```

The logic is correct, but the constraints say up to 1000 x 1000. A grid that is all land, or one long snake, makes the recursion about 10^6 calls deep. Each call needs a stack frame, and a typical 8 MB stack overflows long before that, so a hidden test crashes with a segmentation fault. Verify by generating the worst case yourself (a short loop printing 1000 lines of 1000 ones) and running it. Fix: the same flood fill with an explicit `queue` (BFS) or `stack` (iterative DFS); the visit order changes but the count does not. Ask the assistant: "Rewrite this without recursion; the grid can be 1000 x 1000."

**Follow-ups:**
- Why does an explicit stack not overflow when the call stack does?
- Which other recursive solutions in this track have the same risk?
