# Interview: Big-O, how fast is fast enough

### Q: Count pairs (i < j) with a[i] + a[j] == k. Start with brute force, then optimise.
**Mode:** no-ai

Brute force: two nested loops over all pairs, O(n^2) time, O(1) space. Say it out loud, then check the constraints: if n can be 10^5, that is 5 * 10^9 pair checks, too slow.

Optimised: scan left to right with a hash map that counts values seen so far. For each `x`, the number of earlier partners is `seen[k - x]`; add it, then record `x`. Counting before inserting is what guarantees i < j and handles `x + x == k` correctly. Time O(n) average (hash map operations are O(1) on average), space O(n). The answer can reach n(n-1)/2, so use `long long`.

```cpp
long long countPairs(const std::vector<long long>& a, long long k) {
    std::unordered_map<long long, long long> seen;
    long long count = 0;
    for (long long x : a) {
        auto it = seen.find(k - x);
        if (it != seen.end()) count += it->second;
        seen[x]++;
    }
    return count;
}
```

**Follow-ups:**
- Do it with O(1) extra space. (Sort, then two pointers, handling runs of equal values: O(n log n).)
- What is the worst case of the hash map version, and how could an attacker trigger it?

### Q: The input says n <= 10^5. How do you decide which algorithm is fast enough?
**Mode:** no-ai

Use the rule of thumb of about 10^8 simple operations per second in C++. Plug in the largest n: O(n^2) gives 10^10, which is about 100 seconds, so it fails. O(n log n) gives about 1.7 * 10^6 and O(n) gives 10^5, both fine. So the target is O(n log n) or better, which points to sorting, hashing, two pointers, or binary search. Also check memory: 10^5 `long long` values is 800 KB, no problem.

**Follow-ups:**
- What if n <= 20? (O(2^n) is about 10^6, so trying all subsets is fine.)
- Why can an O(n log n) solution with a big constant still time out?

### Q: What does amortized O(1) mean? Use vector::push_back as the example.
**Mode:** no-ai

Most pushes write one element. When size reaches capacity, the vector allocates a block about twice as large and moves every element, which costs O(n) for that one push. Because the capacity doubles, these expensive pushes happen at sizes 1, 2, 4, 8 and so on, and their total copy work over n pushes is less than 2n. So n pushes cost O(n) in total, which is O(1) per push on average over the sequence. Amortized is a guarantee about the sequence, not about every single call, which matters for latency-sensitive code.

**Follow-ups:**
- What happens if the vector grows by a fixed +10 instead of doubling? (Total work becomes O(n^2).)
- How does `reserve` help?

### Q: An AI assistant wrote this to remove duplicate user ids while keeping order. It is slow on 10^5 ids. Review it.
**Mode:** ai-pair

```cpp
std::vector<int> uniqueIds(const std::vector<int>& ids) {
    std::vector<int> out;
    for (int id : ids)
        if (std::find(out.begin(), out.end(), id) == out.end())
            out.push_back(id);
    return out;
}
```

How to verify: it is correct on small tests, so test speed: generate 10^5 distinct ids and time it. `std::find` on a vector is O(n), inside a loop of n, so the function is O(n^2): about 5 * 10^9 comparisons in the worst case.

Fix: keep an `unordered_set<int> seen` beside `out`. `seen.insert(id).second` is true only the first time, in O(1) average. Total O(n) average time, O(n) space, order kept.

Prompt to the AI: "This is O(n^2) because std::find is linear inside the loop. Rewrite it in O(n) average with an unordered_set, keep the original order, and state the complexity."

**Follow-ups:**
- If order does not matter, what is another O(n log n) approach? (Sort, then `std::unique` and `erase`.)
- What other standard calls hide an O(n) cost? (`vector::erase` at the front, `string::substr`, `insert` in the middle.)

### Q: An AI says this function is O(n). Is it?
**Mode:** ai-pair

```cpp
long long work(const std::string& s) {
    long long total = 0;
    for (size_t i = 0; i < s.size(); i++) {
        std::string rest = s.substr(i);
        total += rest.size();
    }
    return total;
}
```

No. `substr(i)` copies `s.size() - i` characters each time, so the total copying is n + (n-1) + ... + 1 = O(n^2) time, and each copy uses O(n) memory temporarily. How to verify: count the characters copied by hand for n = 4 (4+3+2+1 = 10), or time it with n = 10^5.

Fix: the answer only needs the lengths, so `total += s.size() - i;` is O(n), or use the formula n(n+1)/2 for O(1). If you need to look at the suffix, use `std::string_view`, which does not copy.

**Follow-ups:**
- When is it fine to accept an O(n^2) solution in an interview?
- How would you make the AI show its complexity reasoning step by step so you can check it?
