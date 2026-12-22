// DP drills: fewest coins, number of ways, 0/1 knapsack, LCS length.
// Fill in the four TODO functions. main() already reads the commands and prints the answers.
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

// TODO 1: fewest coins.
// Return the smallest number of coins (each coin value can be used any number of times)
// that add up to exactly `amount`, or -1 if it is impossible.
// State: dp[x] = fewest coins that make x. Base: dp[0] = 0.
// Target: O(amount * coins.size()) time, O(amount) space.
// Edge cases: amount 0 -> 0. Use amount + 1 as "infinity", not INT_MAX (INT_MAX + 1 overflows).
int minCoins(int amount, const vector<int>& coins) {
    vector<int> dp(amount + 1, amount + 1);
    dp[0] = 0;
    for (int x = 1; x <= amount; x++)
        for (int c : coins)
            if (c <= x && dp[x - c] + 1 < dp[x]) dp[x] = dp[x - c] + 1;
    return dp[amount] > amount ? -1 : dp[amount];
}

// TODO 2: number of ways (combinations).
// Count how many different multisets of coins add up to `amount`. Order does NOT matter:
// 1+2 and 2+1 are the same way. Counts can be large: use long long.
// Base: ways[0] = 1 (one way to make 0: take nothing).
// Hint: the coin loop goes OUTSIDE the amount loop.
// Target: O(amount * coins.size()) time, O(amount) space.
long long countWays(int amount, const vector<int>& coins) {
    vector<long long> ways(amount + 1, 0);
    ways[0] = 1;
    for (int c : coins)
        for (int x = c; x <= amount; x++) ways[x] += ways[x - c];
    return ways[amount];
}

// TODO 3: 0/1 knapsack.
// Item i has weight w[i] and value v[i]. Each item can be taken at most once.
// Return the largest total value with total weight <= W. Values can be large: long long.
// Target: O(n * W) time. Try the one-row version: O(W) space, capacity loop going DOWN.
// Edge cases: W = 0 -> 0. Items heavier than W can never be taken.
long long knapsack(int W, const vector<int>& w, const vector<long long>& v) {
    vector<long long> dp(W + 1, 0);
    for (size_t i = 0; i < w.size(); i++)
        for (int cap = W; cap >= w[i]; cap--)
            dp[cap] = max(dp[cap], dp[cap - w[i]] + v[i]);
    return dp[W];
}

// TODO 4: length of the longest common subsequence of a and b.
// A subsequence keeps the order but may skip characters ("ace" is a subsequence of "abcde").
// State: dp[i][j] = LCS of the first i chars of a and the first j chars of b.
// Target: O(|a| * |b|) time and space.
int lcsLength(const string& a, const string& b) {
    int n = a.size(), m = b.size();
    vector<vector<int>> dp(n + 1, vector<int>(m + 1, 0));
    for (int i = 1; i <= n; i++)
        for (int j = 1; j <= m; j++)
            dp[i][j] = a[i - 1] == b[j - 1] ? dp[i - 1][j - 1] + 1 : max(dp[i - 1][j], dp[i][j - 1]);
    return dp[n][m];
}

int main() {
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    int q;
    if (!(cin >> q)) return 0;
    while (q--) {
        string cmd;
        cin >> cmd;
        if (cmd == "min_coins" || cmd == "ways") {
            int amount, n;
            cin >> amount >> n;
            vector<int> coins(n);
            for (int& c : coins) cin >> c;
            if (cmd == "min_coins") cout << minCoins(amount, coins) << "\n";
            else cout << countWays(amount, coins) << "\n";
        } else if (cmd == "knapsack") {
            int W, n;
            cin >> W >> n;
            vector<int> w(n);
            vector<long long> v(n);
            for (int i = 0; i < n; i++) cin >> w[i] >> v[i];
            cout << knapsack(W, w, v) << "\n";
        } else if (cmd == "lcs") {
            string a, b;
            cin >> a >> b;
            cout << lcsLength(a, b) << "\n";
        }
    }
    return 0;
}
