#include <algorithm>
#include <iostream>
#include <queue>
#include <string>
#include <utility>
#include <vector>
using namespace std;

vector<vector<int>> buildAdj(int n, const vector<pair<int, int>>& edges) {
    vector<vector<int>> adj(n);
    for (auto [u, v] : edges) {
        adj[u].push_back(v);
        adj[v].push_back(u);
    }
    for (auto& list : adj) sort(list.begin(), list.end());
    return adj;
}

vector<int> bfsOrder(const vector<vector<int>>& adj, int s) {
    vector<int> order;
    vector<bool> seen(adj.size(), false);
    queue<int> q;
    seen[s] = true;
    q.push(s);
    while (!q.empty()) {
        int u = q.front(); q.pop();
        order.push_back(u);
        for (int v : adj[u]) {
            if (!seen[v]) { seen[v] = true; q.push(v); }
        }
    }
    return order;
}

void dfsVisit(const vector<vector<int>>& adj, int u, vector<bool>& seen, vector<int>& order) {
    seen[u] = true;
    order.push_back(u);
    for (int v : adj[u]) {
        if (!seen[v]) dfsVisit(adj, v, seen, order);
    }
}

vector<int> dfsOrder(const vector<vector<int>>& adj, int s) {
    vector<int> order;
    vector<bool> seen(adj.size(), false);
    dfsVisit(adj, s, seen, order);
    return order;
}

int countComponents(const vector<vector<int>>& adj) {
    int n = adj.size(), count = 0;
    vector<bool> seen(n, false);
    vector<int> dummy;
    for (int u = 0; u < n; u++) {
        if (!seen[u]) { count++; dfsVisit(adj, u, seen, dummy); }
    }
    return count;
}

int fewestEdges(const vector<vector<int>>& adj, int s, int t) {
    vector<int> dist(adj.size(), -1);
    queue<int> q;
    dist[s] = 0;
    q.push(s);
    while (!q.empty()) {
        int u = q.front(); q.pop();
        if (u == t) return dist[u];
        for (int v : adj[u]) {
            if (dist[v] == -1) { dist[v] = dist[u] + 1; q.push(v); }
        }
    }
    return -1;
}

// ---------- I/O (same as the starter) ----------
static void printList(const vector<int>& v) {
    for (size_t i = 0; i < v.size(); i++) cout << (i ? " " : "") << v[i];
    cout << "\n";
}

int main() {
    int n, m;
    if (!(cin >> n >> m)) return 0;
    vector<pair<int, int>> edges(m);
    for (auto& e : edges) cin >> e.first >> e.second;
    vector<vector<int>> adj = buildAdj(n, edges);

    string cmd;
    while (cin >> cmd) {
        if (cmd == "bfs") {
            int s; cin >> s; printList(bfsOrder(adj, s));
        } else if (cmd == "dfs") {
            int s; cin >> s; printList(dfsOrder(adj, s));
        } else if (cmd == "components") {
            cout << countComponents(adj) << "\n";
        } else if (cmd == "path") {
            int s, t; cin >> s >> t;
            cout << fewestEdges(adj, s, t) << "\n";
        }
    }
    return 0;
}
