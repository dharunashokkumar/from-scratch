// Lab: Graph walks  (adjacency list, BFS, DFS, components, fewest-edges path)
// Fill in every function marked TODO. main() already reads the graph and the commands.
// Compile and run:  g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt
#include <algorithm>
#include <iostream>
#include <queue>
#include <string>
#include <utility>
#include <vector>
using namespace std;

// TODO 1: build an adjacency list for an UNDIRECTED graph with vertices 0..n-1.
// For each edge (u, v) add v to adj[u] AND u to adj[v].
// Then sort every list, so that walks visit neighbours in increasing order.
// The same edge may appear more than once; that must not break anything.
// Time O(V + E log E) with the sorting, memory O(V + E).
vector<vector<int>> buildAdj(int n, const vector<pair<int, int>>& edges) {
    (void)edges;
    return vector<vector<int>>(n);
}

// TODO 2: BFS from s. Return vertices in the order they are popped from the queue.
// Mark a vertex as seen when you PUSH it (not when you pop it), so it is pushed only once.
// Time O(V + E).
vector<int> bfsOrder(const vector<vector<int>>& adj, int s) {
    (void)adj; (void)s;
    return {};
}

// TODO 3: recursive DFS helper. Mark u, append it to order, then call itself on each
// unseen neighbour in list order (lists are sorted, so smallest first).
void dfsVisit(const vector<vector<int>>& adj, int u, vector<bool>& seen, vector<int>& order) {
    (void)adj; (void)u; (void)seen; (void)order;
}

// TODO 4: DFS preorder from s using dfsVisit. Time O(V + E).
vector<int> dfsOrder(const vector<vector<int>>& adj, int s) {
    (void)adj; (void)s;
    return {};
}

// TODO 5: number of connected components. Loop over all vertices; each time you find
// an unseen one, count it and walk (BFS or DFS) from it to mark its whole component.
// A vertex with no edges is a component by itself. Time O(V + E).
int countComponents(const vector<vector<int>>& adj) {
    (void)adj;
    return 0;
}

// TODO 6: fewest edges on a path from s to t, or -1 if t cannot be reached.
// BFS with a dist array (dist = -1 means not seen). s == t gives 0. Time O(V + E).
int fewestEdges(const vector<vector<int>>& adj, int s, int t) {
    (void)adj; (void)s; (void)t;
    return -1;
}

// ---------- I/O: do not change below this line ----------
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
