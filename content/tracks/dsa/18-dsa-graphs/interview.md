# Interview: Graphs: BFS and DFS

### Q: Count the number of islands in a grid of '1' (land) and '0' (water). Land connects up, down, left and right.
**Mode:** no-ai

Treat every land cell as a vertex with up to 4 neighbours. Scan the grid. When you find a land cell that is not visited, count one island and flood it (BFS or DFS) to mark the whole island. Every cell is visited a constant number of times, so time is O(R C) and space O(R C) for the visited marks or the queue. Using BFS avoids deep recursion on a big all-land grid.

```cpp
int numIslands(vector<string>& g) {
    int R = g.size(), C = g[0].size(), count = 0;
    int dr[] = {-1, 1, 0, 0}, dc[] = {0, 0, -1, 1};
    for (int r = 0; r < R; r++)
        for (int c = 0; c < C; c++) {
            if (g[r][c] != '1') continue;
            count++;
            queue<pair<int,int>> q;
            q.push({r, c}); g[r][c] = '0';          // mark on push
            while (!q.empty()) {
                auto [x, y] = q.front(); q.pop();
                for (int k = 0; k < 4; k++) {
                    int nx = x + dr[k], ny = y + dc[k];
                    if (nx < 0 || ny < 0 || nx >= R || ny >= C || g[nx][ny] != '1') continue;
                    g[nx][ny] = '0';
                    q.push({nx, ny});
                }
            }
        }
    return count;
}
```

**Follow-ups:**
- You are not allowed to change the grid. (Use a separate visited array.)
- Diagonal cells also connect. (8 directions.)
- The grid is 10^4 x 10^4. Does recursion still work? (No, use BFS or an explicit stack.)

### Q: Given n courses and prerequisite pairs (a needs b), can you finish all courses? Give an order.
**Mode:** no-ai

Build a directed graph with an edge b -> a. Run Kahn's topological sort: count in-degrees, queue all courses with in-degree 0, pop one into the order, lower the in-degree of everything it unlocks, and queue those that reach 0. If the order has n courses, return it. Otherwise there is a cycle and it is impossible. O(V + E) time and space. This is the same algorithm a package manager or a build system uses to order work.

**Follow-ups:**
- Detect the cycle with DFS colors instead and print one cycle.
- Several orders are valid. How do you return the smallest in dictionary order? (Use a min-heap instead of a queue.)

### Q: Find the fewest moves from a start word to an end word, changing one letter at a time, where each step must be in a dictionary.
**Mode:** no-ai

Words are vertices and two words are joined if they differ by one letter. "Fewest moves" in an unweighted graph means BFS. Do not build all edges up front. Instead, for each popped word try every position and every letter a to z, and push the new word if it is in the dictionary (a hash set) and unseen. Remove words from the set when you push them. Time O(N L 26) set lookups for N words of length L, each lookup O(L) for hashing.

**Follow-ups:**
- Speed it up. (Bidirectional BFS from both ends.)
- Return the path itself. (Store a parent for each word.)

### Q: An AI assistant wrote this BFS to return the distance from s to every vertex. Review it.
**Mode:** ai-pair

```cpp
vector<int> bfsDist(const vector<vector<int>>& adj, int s) {
    vector<int> dist(adj.size(), -1);
    vector<bool> seen(adj.size(), false);
    queue<int> q;
    q.push(s);
    dist[s] = 0;
    while (!q.empty()) {
        int u = q.front(); q.pop();
        if (seen[u]) continue;
        seen[u] = true;
        for (int v : adj[u]) {
            if (!seen[v]) { dist[v] = dist[u] + 1; q.push(v); }
        }
    }
    return dist;
}
```

It marks vertices on pop, so a vertex can be pushed several times, and `dist[v]` is overwritten every time. Build a case: edges 0-1, 0-2, 1-2, 1-3, 2-3 from s = 0. Pop 0: dist[1] = 1, dist[2] = 1. Pop 1: 2 is not seen yet, so dist[2] becomes 2 (wrong, it was 1). Also on a dense graph the queue can grow to O(E) and the run gets slow. Fix: check `dist[v] == -1` and set it when you push, and drop the `seen` array. Test with a triangle, a complete graph and a disconnected vertex (must stay -1). Prompt back: "dist is overwritten because you mark on pop. Mark on push using dist == -1 and add a test with a triangle 0-1-2."

**Follow-ups:**
- Why does the bug not show on a tree? (Every vertex has one route, so it is pushed once.)
- Write a brute-force checker for small random graphs to compare against.

### Q: An AI assistant wrote recursive DFS to count components. It passes small tests but crashes on the hidden test with 10^6 vertices in a chain. Explain and fix.
**Mode:** ai-pair

Each recursive call uses a stack frame, and a chain makes the recursion 10^6 deep. The default stack (often 8 MB on Linux, smaller on some judges and threads) overflows, so the program crashes with a segmentation fault even though the logic is right. Verify by generating a chain input and running it. Fix: replace recursion with an explicit `std::stack<int>` (or use BFS), which keeps the pending work on the heap. Prompt back: "Rewrite dfs iteratively with std::stack so depth does not depend on the call stack, keep the same visit order if needed, and add a test with a 10^6-vertex path."

**Follow-ups:**
- How do you keep the exact recursive preorder with an explicit stack? (Push neighbours in reverse order and mark when you pop.)
- Could `ulimit -s` fix it? (Locally yes, but you do not control the judge or the production server.)
