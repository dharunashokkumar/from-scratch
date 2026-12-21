# Interview: Shortest paths

### Q: Network delay time. A signal starts at node k. Edges (u, v, t) mean it takes t ms from u to v. How long until every node has the signal, or -1 if some node never gets it?
**Mode:** no-ai

Every node gets the signal at its shortest-path time from k, and the answer is the largest of those times. Weights are non-negative, so run Dijkstra from k with a min-heap of (time, node) and the stale check. If any node is still INF, return -1. O((V + E) log V) time, O(V + E) space.

```cpp
int networkDelay(int n, const vector<array<int,3>>& times, int k) {   // nodes 1..n
    vector<vector<pair<int,int>>> adj(n + 1);
    for (auto& e : times) adj[e[0]].push_back({e[1], e[2]});
    const long long INF = 1e18;
    vector<long long> dist(n + 1, INF);
    priority_queue<pair<long long,int>, vector<pair<long long,int>>, greater<>> pq;
    dist[k] = 0; pq.push({0, k});
    while (!pq.empty()) {
        auto [d, u] = pq.top(); pq.pop();
        if (d > dist[u]) continue;
        for (auto [v, w] : adj[u])
            if (d + w < dist[v]) { dist[v] = d + w; pq.push({dist[v], v}); }
    }
    long long ans = *max_element(dist.begin() + 1, dist.end());
    return ans == INF ? -1 : (int)ans;
}
```

**Follow-ups:**
- n is 100 and the graph is dense. Would an O(V^2) Dijkstra without a heap be better? (Yes when E is close to V^2.)
- How would OSPF react when one link goes down? (Recompute shortest paths from the new link-state database.)

### Q: Cheapest flight from src to dst using at most k stops.
**Mode:** no-ai

Plain Dijkstra fails, because a cheaper route with too many stops can block a slightly dearer route with few stops. Two good answers. (1) Bellman-Ford limited to k + 1 rounds: each round relaxes every edge using a copy of the previous round's distances, so round i only allows paths of at most i edges. O(k E). (2) Dijkstra on the state (city, stops used). Explain why the copy matters: without it, one round can chain several edges and break the stop limit.

**Follow-ups:**
- Return the route, not only the price. (Keep a parent per state.)
- What if prices can be negative? (Option 1 still works; option 2 does not.)

### Q: In a grid, each cell has a height. Moving costs the absolute height difference, and the effort of a path is its MAXIMUM single step. Find the minimum effort from top-left to bottom-right.
**Mode:** no-ai

Cells are vertices with 4 neighbours. The "distance" is now the max step on the path, not the sum, and it still never decreases along a path, so Dijkstra works with `max(d, step)` in place of `d + w`. O(R C log(R C)). Another valid approach: binary search the effort and check reachability with BFS.

**Follow-ups:**
- Why does Dijkstra still work with max instead of plus? (Extending a path never lowers its value, the same property non-negative weights give.)
- Could union-find solve it? (Sort edges by step and join until start and end connect.)

### Q: An AI assistant wrote this Dijkstra. It returns wrong distances on some graphs. Review it.
**Mode:** ai-pair

```cpp
vector<int> dijkstra(vector<vector<pair<int,int>>>& adj, int s) {
    vector<int> dist(adj.size(), INT_MAX);
    priority_queue<pair<int,int>> pq;          // (dist, node)
    dist[s] = 0; pq.push({0, s});
    while (!pq.empty()) {
        auto [d, u] = pq.top(); pq.pop();
        for (auto [v, w] : adj[u])
            if (dist[u] + w < dist[v]) { dist[v] = dist[u] + w; pq.push({dist[v], v}); }
    }
    return dist;
}
```

Three problems. (1) `priority_queue<pair<int,int>>` is a max-heap, so it pops the largest distance first. It may still end with right answers on small graphs because of repeated relaxing, but it can be exponentially slow. Use `greater<>` or push negative distances. (2) `int` distances: a path sum above about 2.1 x 10^9 overflows and wraps to a negative number, which then looks like the cheapest path. Use long long and a safe INF. (3) No stale check, so popped entries are processed again. Tests to run: three edges of weight 10^9 in a row (overflow), a graph where the cheapest path has more hops, and a random graph compared with a slow Bellman-Ford. Prompt back: "Use a min-heap with greater<>, long long distances, and skip entries where d > dist[u]. Add tests for weights near 10^9 and compare against Bellman-Ford on random graphs."

**Follow-ups:**
- Why can a max-heap version still print correct numbers? (It keeps relaxing until nothing improves, like a slow label-correcting search.)
- How would you test performance? (A large grid graph; count heap pops.)

### Q: You asked an AI for shortest paths in a graph that has some negative edges. It gave you Dijkstra. What do you say?
**Mode:** ai-pair

Dijkstra is only correct when every edge is >= 0: once it pops a vertex it treats the distance as final, and a negative edge seen later can make it cheaper. Show a small counterexample: A->B 2, A->C 3, C->B -2, B->D 1. Dijkstra that marks a vertex done when popped reports B = 2 and D = 3, but the truth is B = 1 and D = 2. (The lazy version from the lab re-pushes B and happens to fix this small case, but it loses its time guarantee, can take exponential time on bigger graphs, and never stops on a negative cycle, so it is still the wrong tool.) Ask for Bellman-Ford (O(V E)) with an extra round that reports a negative cycle. If the graph is a DAG, a topological order plus one relax pass is O(V + E) and handles negative edges. Verify the new code on the counterexample and on a graph with a negative cycle, where it must report the cycle instead of a number.

**Follow-ups:**
- What does a negative cycle mean in a real system? (For currency exchange, an arbitrage loop.)
- What is Johnson's algorithm for? (All-pairs shortest paths with negative edges: Bellman-Ford once, then Dijkstra from each vertex.)
