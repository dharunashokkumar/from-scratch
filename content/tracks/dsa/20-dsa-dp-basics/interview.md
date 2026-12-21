# Interview: Dynamic programming basics

### Q: House robber. Houses in a row hold money a[0..n-1]. You cannot rob two neighbours. What is the most you can rob?
**Mode:** no-ai

State: `best[i]` = most money from houses 0..i. Transition: at house i you either skip it (`best[i-1]`) or rob it and add the best up to i-2 (`best[i-2] + a[i]`). Base: `best[-1] = 0`, `best[-2] = 0`. Answer: `best[n-1]`. Only the last two values are needed, so keep two variables. O(n) time, O(1) space.

```cpp
long long rob(const vector<long long>& a) {
    long long prev2 = 0, prev1 = 0;      // best up to i-2, best up to i-1
    for (long long x : a) {
        long long cur = max(prev1, prev2 + x);
        prev2 = prev1;
        prev1 = cur;
    }
    return prev1;                        // 0 for an empty street
}
```

**Follow-ups:**
- The houses are in a circle (first and last are neighbours). Hint: run it twice, once without the first house, once without the last.
- Also print which houses you robbed.
- Why does greedy "take every other house" fail? Try [2, 1, 1, 2].

### Q: Fewest coins to make an amount, or -1. Walk me from brute force to DP.
**Mode:** no-ai

Brute force: `f(x) = 1 + min f(x - c)` over all coins, which is exponential because the same x is reached through many paths (4 then 1, or 1 then 4). Add a memo on x and every amount is solved once. Bottom-up: `dp[0] = 0`, fill x = 1..amount, `dp[x] = min(dp[x], dp[x - c] + 1)` for every coin c <= x. Use `amount + 1` as infinity so `+ 1` cannot overflow. Time O(amount * coins), space O(amount).

```cpp
int minCoins(int amount, const vector<int>& coins) {
    vector<int> dp(amount + 1, amount + 1);
    dp[0] = 0;
    for (int x = 1; x <= amount; x++)
        for (int c : coins)
            if (c <= x) dp[x] = min(dp[x], dp[x - c] + 1);
    return dp[amount] > amount ? -1 : dp[amount];
}
```

**Follow-ups:**
- When does greedy work? (Canonical coin systems such as 1, 2, 5, 10. Give a set where it fails: {1, 3, 4}, amount 6.)
- Each coin may be used at most once. What changes? (It becomes 0/1 knapsack style: loop amounts downwards.)
- Return the coins used, not just the count.

### Q: What is the difference between memoization and tabulation? When would you pick each?
**Mode:** no-ai

Memoization is top-down: keep the recursive function, store each result in a table, return the stored value on the next call. It only computes states that are actually reached, and it is quick to write from the brute force. The cost is recursion depth (stack overflow risk for n around 10^5 or more) and function-call overhead. Tabulation is bottom-up: loops fill the table from the base cases. No recursion, often faster, and it makes space cuts easy (keep only the last row). Pick memoization when the reachable states are sparse or the order is hard to see; pick tabulation for large n or when you need O(1) or O(W) space.

**Follow-ups:**
- Your memoized solution crashes for n = 10^6. Why, and what do you do?
- Can every memoized solution be turned into a table? What decides the loop order?

### Q: An AI assistant wrote this to count the ways to make change (order does not matter). Review it.
**Mode:** ai-pair

```cpp
long long countWays(int amount, const vector<int>& coins) {
    vector<long long> ways(amount + 1, 0);
    ways[0] = 1;
    for (int x = 1; x <= amount; x++)
        for (int c : coins)
            if (c <= x) ways[x] += ways[x - c];
    return ways[amount];
}
```

How to verify: pick a case you can count by hand. Amount 3, coins {1, 2}: the combinations are {1,1,1} and {1,2}, so the answer is 2. This code returns 3, because it counts 1+2 and 2+1 separately. The loop order is the bug: with amounts outside, every coin can be appended at every step, so it counts ordered sequences (that is the answer to "climbing stairs" style questions, not to coin change). Fix: put the coin loop outside and run x from c to amount. A good prompt back to the assistant: "This counts permutations. Amount 3 with coins {1, 2} should return 2. Rewrite it so each combination is counted once, and explain why your loop order does that."

**Follow-ups:**
- Which problem is this code actually correct for?
- What other tests would you run? (amount 0 gives 1, an impossible amount gives 0, a big amount to check for overflow)

### Q: An AI assistant shrank your 0/1 knapsack to one row. Is it right?
**Mode:** ai-pair

```cpp
long long knapsack(int W, const vector<int>& w, const vector<long long>& v) {
    vector<long long> dp(W + 1, 0);
    for (size_t i = 0; i < w.size(); i++)
        for (int cap = w[i]; cap <= W; cap++)
            dp[cap] = max(dp[cap], dp[cap - w[i]] + v[i]);
    return dp[W];
}
```

Test with one item: W = 4, item (weight 2, value 3). The right answer is 3, this returns 6: at cap = 4 it reads dp[2], which already contains the same item. The upward loop turns 0/1 knapsack into unbounded knapsack. Fix: `for (int cap = W; cap >= w[i]; cap--)`, so dp[cap - w[i]] still holds the value from before item i. Explain it with the 2D table: the 1D row must imitate reading from row i-1, and only the downward loop does that. Always keep a tiny hand-checked case for any "space optimisation" an assistant offers.

**Follow-ups:**
- Which problem is the upward loop correct for?
- Return the chosen items as well. Can you still use one row?
