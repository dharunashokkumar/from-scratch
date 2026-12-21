// Lab: Dijkstra by hand
// Fill in the two functions marked TODO. main() already reads the graph and prints the answer.
// You may use std::priority_queue here (you built a heap yourself in the heaps lesson).
// Compile and run:  g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt
#include <algorithm>
#include <functional>
#include <iostream>
#include <queue>
#include <utility>
#include <vector>
using namespace std;

const long long INF = 4000000000000000000LL;   // "not reachable"

struct Edge { int to; long long w; };          // directed edge u -> to with weight w >= 0

// TODO 1: Dijkstra from s on a directed graph with non-negative weights.
// Return dist, where dist[v] is the cheapest total weight from s to v, or INF if unreachable.
// Also fill parent (size n): parent[v] = the vertex before v on the cheapest path, -1 for s
// and for unreachable vertices.
// Steps: dist[s] = 0; min-heap of (dist, vertex); pop the smallest; if it is stale
// (its dist is bigger than dist[u]) skip it; otherwise relax every edge u -> v:
// if dist[u] + w < dist[v], update dist[v] and parent[v] and push (dist[v], v).
// Use long long: sums of weights up to 10^9 overflow int.
// Time O((V + E) log V).
vector<long long> dijkstra(const vector<vector<Edge>>& adj, int s, vector<int>& parent) {
    int n = adj.size();
    (void)s;
    parent.assign(n, -1);
    return vector<long long>(n, INF);
}

// TODO 2: return the path s -> ... -> t as a list of vertices, by following parent
// from t back to s and reversing. Return {} if t is unreachable (dist[t] == INF).
// If s == t the path is just {s}. Time O(V).
vector<int> buildPath(const vector<int>& parent, const vector<long long>& dist, int s, int t) {
    (void)parent; (void)dist; (void)s; (void)t;
    return {};
}

// ---------- I/O: do not change below this line ----------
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
