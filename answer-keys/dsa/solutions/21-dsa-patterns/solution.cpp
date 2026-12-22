// Timed OA mock (No-AI, 90 minutes). Set a timer now. No AI, no web search.
// The first input line is the problem number (1 or 2). main() reads the input and prints the answer.
#include <iostream>
#include <queue>
#include <string>
#include <unordered_map>
#include <utility>
#include <vector>
using namespace std;

// TODO (problem 1): longest subarray with sum exactly k.
// a has n values (1 <= n <= 2*10^5, |a[i]| <= 10^9, so NEGATIVE values are allowed).
// Return the length of the longest contiguous subarray whose sum is exactly k, or 0 if none.
// Target: O(n) average time with prefix sums + a hash map.
// Careful: sliding window does NOT work with negatives. Use long long for sums.
// Edge cases: the best subarray may start at index 0; k may be 0; no subarray at all.
int longestSubarraySumK(const vector<long long>& a, long long k) {
    unordered_map<long long, int> first;   // prefix sum -> first index where it appeared
    first[0] = 0;
    long long sum = 0;
    int best = 0;
    for (int j = 1; j <= (int)a.size(); j++) {
        sum += a[j - 1];
        auto it = first.find(sum - k);
        if (it != first.end() && j - it->second > best) best = j - it->second;
        if (!first.count(sum)) first[sum] = j;
    }
    return best;
}

// TODO (problem 2): number of islands.
// grid has r rows of c characters, each '0' (water) or '1' (land), 1 <= r, c <= 1000.
// An island is a group of land cells joined up, down, left or right (NOT diagonally).
// Return how many islands there are. You may change grid (for example, mark visited land as '0').
// Target: O(r * c) time. Prefer BFS with a queue: deep recursion can overflow the stack.
int countIslands(vector<string>& grid) {
    int r = grid.size(), c = r ? grid[0].size() : 0, islands = 0;
    const int dr[4] = {1, -1, 0, 0}, dc[4] = {0, 0, 1, -1};
    for (int i = 0; i < r; i++)
        for (int j = 0; j < c; j++) {
            if (grid[i][j] != '1') continue;
            islands++;
            queue<pair<int, int>> q;
            q.push({i, j});
            grid[i][j] = '0';
            while (!q.empty()) {
                auto [x, y] = q.front();
                q.pop();
                for (int d = 0; d < 4; d++) {
                    int nx = x + dr[d], ny = y + dc[d];
                    if (nx >= 0 && nx < r && ny >= 0 && ny < c && grid[nx][ny] == '1') {
                        grid[nx][ny] = '0';
                        q.push({nx, ny});
                    }
                }
            }
        }
    return islands;
}

int main() {
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    int problem;
    if (!(cin >> problem)) return 0;
    if (problem == 1) {
        int n;
        long long k;
        cin >> n >> k;
        vector<long long> a(n);
        for (auto& x : a) cin >> x;
        cout << longestSubarraySumK(a, k) << "\n";
    } else if (problem == 2) {
        int r, c;
        cin >> r >> c;
        vector<string> grid(r);
        for (auto& row : grid) cin >> row;
        cout << countIslands(grid) << "\n";
    }
    return 0;
}
