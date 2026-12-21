# Interview: Hashing and unordered_map

### Q: Two sum: return the indices of two numbers that add up to target.
**Mode:** no-ai

Brute force checks every pair: O(n^2). Better: scan once with a hash map from value to index. For each `v[j]`, the partner we need is `target - v[j]`. If the map already has it, we found `(i, j)`. Otherwise store `v[j] -> j`. Look up before inserting, so an element never pairs with itself.

Complexity: O(n) average time, O(n) extra space. Worst case O(n^2) if every key collides, which does not happen with a good hash on normal input.

```cpp
vector<int> twoSum(const vector<int>& v, int target) {
    unordered_map<int, int> idx;      // value -> index
    for (int j = 0; j < (int)v.size(); j++) {
        auto it = idx.find(target - v[j]);
        if (it != idx.end()) return {it->second, j};
        idx[v[j]] = j;
    }
    return {-1, -1};
}
```

**Follow-ups:**
- The array is sorted. Can you do it in O(1) extra space? (Two pointers.)
- Return all pairs, or count pairs, with duplicates.
- Can `target - v[j]` overflow `int`? (Yes near the limits: use `long long`.)

### Q: Count subarrays with sum equal to k. The array can contain negative numbers.
**Mode:** no-ai

Sliding window fails because of negatives. Use prefix sums: let `p` be the sum of the first j elements. Subarray `(i..j]` has sum `p_j - p_i`. We want `p_i = p_j - k`. So keep a map from prefix value to how many times it appeared. For each new prefix, add `count[p - k]`, then record `p`. Start with `count[0] = 1`, which stands for the empty prefix, so subarrays starting at index 0 are counted.

O(n) average time, O(n) space.

```cpp
long long subarraySum(const vector<int>& v, long long k) {
    unordered_map<long long, long long> count{{0, 1}};
    long long p = 0, ans = 0;
    for (int x : v) {
        p += x;
        if (auto it = count.find(p - k); it != count.end()) ans += it->second;
        count[p]++;
    }
    return ans;
}
```

**Follow-ups:**
- Return the length of the longest subarray with sum k. (Store the first index of each prefix instead of a count.)
- Count subarrays whose sum is divisible by k. (Key on `((p % k) + k) % k`.)

### Q: Group anagrams.
**Mode:** no-ai

Two words are anagrams when they have the same letters with the same counts. Give every word a canonical key that is equal for anagrams: its letters sorted ("tea" becomes "aet"). Group with `unordered_map<string, vector<string>>`.

Complexity: O(n * L log L) for n words of length up to L. Faster key: a 26-letter count turned into a string like "1#0#0#...", which is O(n * L).

```cpp
vector<vector<string>> groupAnagrams(const vector<string>& words) {
    unordered_map<string, vector<string>> groups;
    for (const string& w : words) {
        string key = w;
        sort(key.begin(), key.end());
        groups[key].push_back(w);
    }
    vector<vector<string>> out;
    for (auto& [key, g] : groups) out.push_back(move(g));
    return out;
}
```

**Follow-ups:**
- Why does the output order change between runs or compilers? (unordered_map has no defined order.)
- What if words contain Unicode or upper case letters?

### Q: An AI assistant wrote this helper. The numbers it reports look wrong. Review it.
**Mode:** ai-pair

```cpp
// Returns {words of b that are not in a, number of distinct words in a}
pair<int, int> stats(const vector<string>& a, const vector<string>& b) {
    unordered_map<string, int> inA;
    for (const auto& w : a) inA[w]++;
    int missing = 0;
    for (const auto& w : b)
        if (inA[w] == 0) missing++;
    return {missing, (int)inA.size()};
}
```

How to verify: a tiny test where you know both answers. `a = {"x", "y"}`, `b = {"z"}`: expected `{1, 2}`. The function returns `{1, 3}`.

The bug: `inA[w]` in the second loop inserts every missing word of b with value 0, so `inA.size()` grows. The membership test has a side effect.

Fix: `if (!inA.count(w)) missing++;` (or `inA.find(w) == inA.end()`), or compute the size before the second loop. Making `inA` a `const` reference in the check would turn the bug into a compile error, because `operator[]` is not allowed on a const map.

Prompt for the AI: "inA[w] inserts missing keys and changes size(). Use count() for membership. Add a test with a = {x, y}, b = {z} expecting {1, 2}."

**Follow-ups:**
- What else does `operator[]` cost here? (An allocation for every inserted key.)
- When is `operator[]` exactly what you want? (Counting: `freq[w]++`.)

### Q: An AI wrote two sum using two passes. Review it.
**Mode:** ai-pair

```cpp
vector<int> twoSum(vector<int>& v, int target) {
    unordered_map<int, int> idx;
    for (int i = 0; i < (int)v.size(); i++) idx[v[i]] = i;
    for (int i = 0; i < (int)v.size(); i++)
        if (idx.count(target - v[i])) return {i, idx[target - v[i]]};
    return {};
}
```

Tests to try: `{3, 2, 4}` with target 6 (answer `{1, 2}`), `{3, 3}` with target 6 (answer `{0, 1}`), and no-answer input.

Bug: for `{3, 2, 4}`, target 6, at i = 0 it looks for 3, finds index 0 (itself) and returns `{0, 0}`. Fix: also require `idx[target - v[i]] != i`. With duplicates `{3, 3}` it works only because the first pass overwrote index 0 with 1, which is fragile.

Cleaner fix: the one-pass version that looks up before inserting. Also check the contract: the caller may expect `{-1, -1}` instead of an empty vector.

**Follow-ups:**
- An attacker controls the input. How can they make unordered_map slow? (Many keys that collide: worst case O(n) per operation. Defence: a randomized custom hash.)
- How would you write the prompt so the AI adds the self-pair test itself?
