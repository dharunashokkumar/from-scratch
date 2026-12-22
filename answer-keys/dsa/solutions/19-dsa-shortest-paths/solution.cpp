#include <algorithm>
#include <functional>
#include <iostream>
#include <queue>
#include <utility>
#include <vector>
using namespace std;

const long long INF = 4000000000000000000LL;   // "not reachable"

struct Edge { int to; long long w; };

vector<long long> dijkstra(const vector<vector<Edge>>& adj, int s, vector<int>& parent) {
    int n = adj.size();
    vector<long long> dist(n, INF);
    parent.assign(n, -1);
    using Item = pair<long long, int>;
    priority_queue<Item, vector<Item>, greater<Item>> pq;
    dist[s] = 0;
    pq.push({0, s});
    while (!pq.empty()) {
        auto [d, u] = pq.top(); pq.pop();
        if (d > dist[u]) continue;                  // stale entry
        for (const Edge& e : adj[u]) {
            if (dist[u] + e.w < dist[e.to]) {
                dist[e.to] = dist[u] + e.w;
                parent[e.to] = u;
                pq.push({dist[e.to], e.to});
            }
        }
    }
    return dist;
}

vector<int> buildPath(const vector<int>& parent, const vector<long long>& dist, int s, int t) {
    if (dist[t] == INF) return {};
    vector<int> path;
    for (int v = t; v != -1; v = parent[v]) path.push_back(v);
    reverse(path.begin(), path.end());
    if (path.front() != s) return {};
    return path;
}

// ---------- I/O (same as the starter) ----------
int main() {
    int n, m;
    if (!(cin >> n >> m)) return 0;
    vector<vector<Edge>> adj(n);
    for (int i = 0; i < m; i++) {
        int u, v; long long w;
        cin >> u >> v >> w;
        adj[u].push_back({v, w});
    }
    int s, t;
    cin >> s >> t;

    vector<int> parent;
    vector<long long> dist = dijkstra(adj, s, parent);
    for (int i = 0; i < n; i++) cout << (i ? " " : "") << (dist[i] == INF ? -1 : dist[i]);
    cout << "\n";

    vector<int> path = buildPath(parent, dist, s, t);
    if (path.empty()) cout << -1 << "\n";
    else {
        for (size_t i = 0; i < path.size(); i++) cout << (i ? " " : "") << path[i];
        cout << "\n";
    }
    return 0;
}
