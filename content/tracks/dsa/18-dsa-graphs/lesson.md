---
id: dsa-graphs
title: "Graphs: BFS and DFS"
track: dsa
level: 2
minutes: 55
prerequisites: [dsa-queues, dsa-recursion, dsa-hashing]
skills: [adjacency-list, bfs, dfs, connected-components, topological-sort]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Microservices that call each other, packages that depend on packages, routers linked by cables, and Terraform resources are all graphs. "Which services break if this one goes down?" is a graph walk, and `apt` or `pip` ordering installs is a topological sort. In interviews, BFS and DFS questions (islands, shortest steps, course schedule) are some of the most common medium problems.

## Picture
![diagram](diagram.d2)
The same 5-vertex graph as a picture, as an adjacency list (one small array per vertex) and as a matrix. In an undirected graph each edge appears in two lists.

![BFS](diagram-bfs.d2)
BFS empties the queue layer by layer, so the first time it reaches a vertex is by the fewest edges.

![DFS](diagram-dfs.d2)
DFS goes as deep as it can, and the call stack remembers where to continue.

## 💡 Understand it simply

**🏠 Real-life picture** A graph is the bus route map of a district. Towns are numbered 0 to 5, and a road between two towns means a bus runs both ways on it. Each town's bus stand has a board listing the towns you can reach with ONE bus ride from there. You start at town 0 with a map and a piece of chalk.

- vertex = one town
- edge = one road with a two-way bus (undirected); a one-way road would be a directed edge
- weight = the fare or travel time on a road (lesson 19; here every ride counts as 1)
- adjacency list `adj[u]` = the board at town u's bus stand: "direct buses to ..."
- adjacency matrix = a big V x V chart with a tick where two towns have a road
- `seen[v]` = a chalk tick on town v on your map: "already found, do not plan it again"
- BFS = sending survey teams out in waves: first every town 1 ride away, then every town 2 rides away, and so on
- queue (BFS) = the notebook list of towns found but not yet explored, in the order they were found
- `dist[v]` = the number of bus rides from town 0 to town v
- DFS = one traveller who always takes the first road to a town not yet ticked, and walks back when stuck
- call stack (DFS) = the traveller's diary of towns on the way, used to walk back
- connected component = a group of towns that can reach each other; a town with no roads is a group by itself

Our district (the lab's sample): roads 0-1, 0-2, 1-3, 2-4, 3-5, 4-5, 1-2.

```
      0
     / \
    1---2
    |   |
    3   4
     \ /
      5
```

The tools and what they cost (V = towns, E = roads):

```
name                  plain meaning                                      cost
adjacency list        each town keeps a list of its direct neighbours    O(V + E) memory
adjacency matrix      V x V chart, m[u][v] = 1 if a road                 O(V^2) memory, O(1) check
BFS (queue)           explore in waves, nearest towns first              O(V + E) time, O(V) space
DFS (recursion)       go deep first, walk back when stuck                O(V + E) time, O(V) stack
DFS (own stack)       same as DFS, no risk of call stack overflow        O(V + E) time, O(V) space
components            start a new walk from every town still unticked    O(V + E)
fewest rides s -> t   BFS dist[] (only when every road costs the same)   O(V + E)
cycle (undirected)    a ticked neighbour that is not your parent         O(V + E)
cycle (directed)      reach a gray town (still on the current path)      O(V + E)
topological sort      Kahn: take in-degree 0 towns first                 O(V + E)
```

**🎬 What the program does, step by step**

Trace 1: building the list. Each undirected road is written on BOTH boards, then every board is sorted.

```
edge read      boards after it
0-1            adj[0]=[1]      adj[1]=[0]
0-2            adj[0]=[1,2]    adj[2]=[0]
1-3            adj[1]=[0,3]    adj[3]=[1]
2-4            adj[2]=[0,4]    adj[4]=[2]
3-5            adj[3]=[1,5]    adj[5]=[3]
4-5            adj[4]=[2,5]    adj[5]=[3,4]
1-2            adj[1]=[0,3,2]  adj[2]=[0,4,1]
sort each      adj[0]=[1,2] adj[1]=[0,2,3] adj[2]=[0,1,4] adj[3]=[1,5] adj[4]=[2,5] adj[5]=[3,4]
```

Trace 2: `bfs 0` and `path 0 5`. Mark `seen` when you PUSH.

```
event                          queue after    seen after        dist[0..5] after      order
start: seen[0]=1, dist[0]=0    [0]            {0}               [0,-1,-1,-1,-1,-1]    []
round 1: pop 0
  1 new -> mark, dist 1, push
  2 new -> mark, dist 1, push  [1, 2]         {0,1,2}           [0, 1, 1,-1,-1,-1]    [0]
round 2: pop 1
  0 seen, 2 seen, skip
  3 new -> dist 2, push        [2, 3]         {0,1,2,3}         [0, 1, 1, 2,-1,-1]    [0,1]
round 3: pop 2
  0 seen, 1 seen, skip
  4 new -> dist 2, push        [3, 4]         {0,1,2,3,4}       [0, 1, 1, 2, 2,-1]    [0,1,2]
round 4: pop 3
  1 seen, skip
  5 new -> dist 3, push        [4, 5]         {0,1,2,3,4,5}     [0, 1, 1, 2, 2, 3]    [0,1,2,3]
round 5: pop 4
  2 seen, 5 seen, skip         [5]            all               same                  [0,1,2,3,4]
round 6: pop 5
  3 seen, 4 seen, skip         []             all               same                  [0,1,2,3,4,5]
round 7: queue empty -> loop stops
prints "0 1 2 3 4 5"; path 0 5 = dist[5] = 3   (0 -> 1 -> 3 -> 5)
```

Trace 3: `dfs 0`, recursive. The stack column is the call stack, bottom to top.

```
event                                   call stack            order after
enter dfs(0)                            [0]                   [0]
  0: neighbour 1 new -> call
  enter dfs(1)                          [0, 1]                [0, 1]
    1: neighbour 0 seen, skip
    1: neighbour 2 new -> call
    enter dfs(2)                        [0, 1, 2]             [0, 1, 2]
      2: neighbours 0, 1 seen, skip
      2: neighbour 4 new -> call
      enter dfs(4)                      [0, 1, 2, 4]          [0, 1, 2, 4]
        4: neighbour 2 seen, skip
        4: neighbour 5 new -> call
        enter dfs(5)                    [0, 1, 2, 4, 5]       [0, 1, 2, 4, 5]
          5: neighbour 3 new -> call
          enter dfs(3)                  [0, 1, 2, 4, 5, 3]    [0, 1, 2, 4, 5, 3]
            3: neighbours 1, 5 seen -> list ends
          return from 3                 [0, 1, 2, 4, 5]
          5: neighbour 4 seen -> list ends
        return from 5                   [0, 1, 2, 4]
        4: list ends
      return from 4                     [0, 1, 2]
      2: list ends
    return from 2                       [0, 1]
    1: neighbour 3 seen, skip -> list ends
  return from 1                         [0]
  0: neighbour 2 seen -> list ends
return from 0                           []                    stack empty -> done
prints "0 1 2 4 5 3"   (deepest stack: 6 frames, one per town on the path)
```

What if BFS marks `seen` on POP instead of push? Town 2 is pushed by 0 and again by 1, town 4 twice, town 5 three times, and the "order" becomes `0 1 2 2 3 4 4 5 5 5`: wrong output and wasted work.
What if you add only `adj[u].push_back(v)` for an undirected road? Town 5's board stays empty, and `bfs 5` prints only `5`.
What if you use DFS for "fewest rides"? DFS reaches 3 through 0 -> 1 -> 2 -> 4 -> 5 -> 3 (5 rides), but the true answer is 2 (0 -> 1 -> 3).

## Learn
**Step 1: the problem.** Arrays and lists hold items in a line; trees hold them in a hierarchy with one parent each. Many real things have neither shape: any service can call any other, any router can link to any router, and there can be loops. We need a structure for "these things are connected to those things" with no rules about shape. That is a graph.

**Step 2: words.** A **graph** is a set of **vertices** (nodes) joined by **edges**. **Undirected**: an edge goes both ways (a cable). **Directed**: an edge has a direction (service A calls B). **Weighted**: each edge has a number such as latency or cost. The **degree** of a vertex is how many edges touch it. A **path** is a chain of edges; a **cycle** is a path that comes back to its start. V = number of vertices, E = number of edges.

**Step 3: storing a graph.**

| | Adjacency matrix | Adjacency list |
|---|---|---|
| idea | `m[u][v] = 1` if edge u-v | `adj[u]` = vector of neighbours |
| memory | O(V^2) | O(V + E) |
| is u-v an edge? | O(1) | O(degree of u) |
| visit all neighbours of u | O(V) | O(degree of u) |

Real graphs are sparse (few edges per vertex), so use the list. A matrix for 10^5 vertices would need 10^10 cells.

```cpp
vector<vector<int>> adj(n);
for (auto [u, v] : edges) {
    adj[u].push_back(v);
    adj[v].push_back(u);    // drop this line for a directed graph
}
for (auto& list : adj) sort(list.begin(), list.end());   // the lab wants increasing order
```
Cost: O(V + E) to build, plus O(E log E) in total if you sort the lists. A repeated edge simply appears twice in a list; the `seen` check makes walks ignore the second copy.

**Step 4: the naive walk and why it breaks.** "From a vertex, go to each neighbour, and from there to each of its neighbours" never ends on a graph with a cycle: 0 -> 1 -> 2 -> 0 -> 1 ... The fix is the `seen` array: a vertex is handled at most once. That one array is what makes every walk O(V + E).

**Step 5: BFS (breadth-first search).** What it does: visits vertices in order of distance (number of edges) from s. Uses a queue and a `seen` array.
1. Mark s seen, set `dist[s] = 0`, push s.
2. Pop u from the front. For each neighbour v not seen: mark it, set `dist[v] = dist[u] + 1`, push it.
3. Repeat until the queue is empty.

```cpp
vector<int> dist(n, -1);          // -1 = not reached
queue<int> q;
dist[s] = 0; q.push(s);           // dist != -1 doubles as "seen"
while (!q.empty()) {
    int u = q.front(); q.pop();
    for (int v : adj[u])
        if (dist[v] == -1) { dist[v] = dist[u] + 1; q.push(v); }
}
// fewest edges s -> t is dist[t] (or -1 if unreachable)
```
Mark when you push, not when you pop, or a vertex can enter the queue many times. Why BFS gives the **fewest edges** in an unweighted graph: the queue always holds vertices at distance d before vertices at distance d + 1, so the first time BFS reaches a vertex, no shorter route exists. Cost: O(V + E) time (each vertex is pushed once, each list scanned once), O(V) extra space.

**Step 6: DFS (depth-first search).** What it does: goes to an unseen neighbour, then its unseen neighbour, and so on; backs up when stuck.
```cpp
void dfs(int u) {
    seen[u] = true;
    order.push_back(u);                          // preorder: record on entry
    for (int v : adj[u]) if (!seen[v]) dfs(v);
}
```
The call stack remembers where to continue after each return (Trace 3). The recursion depth can reach V, so for very large graphs (10^5 or more vertices in a chain) use an explicit `std::stack` to avoid a stack overflow. Both BFS and DFS are **O(V + E)**: each vertex is handled once and each list is scanned once.

**Step 7: connected components.** Loop over all vertices. Each time you meet an unseen one, add 1 and run BFS or DFS from it to mark its whole component. Use ONE shared `seen` array, so vertices marked by an earlier walk are skipped. A vertex with no edges is its own component. O(V + E) in total, because each vertex is still visited once overall.

**Step 8: grids are graphs.** A cell (r, c) has up to 4 neighbours: (r-1, c), (r+1, c), (r, c-1), (r, c+1). "Number of islands" = count the components of land cells. Check bounds before you read a neighbour.

**Step 9: cycles.**
- Undirected: during DFS, an already-seen neighbour that is not your parent means a cycle. (The parent is always seen, because you just came from it.)
- Directed: color vertices white (new), gray (on the current DFS path), black (done). Reaching a gray vertex means a cycle.

**Step 10: topological sort (Kahn's algorithm).** For a directed graph with no cycle: compute every vertex's in-degree (number of incoming edges), push all with in-degree 0 into a queue, pop one, output it, lower the in-degree of its neighbours, and push any that reach 0. If you output fewer than V vertices, there is a cycle. O(V + E). This is how build tools order tasks.

**Edge cases and what the code does**
- One vertex, no edges: BFS and DFS print just that vertex; one component.
- s == t: `dist[s] = 0`, so the answer is 0.
- Unreachable t: `dist[t]` stays -1.
- Isolated vertices: each counts as a component; the outer loop in components finds them.
- Repeated edges: appear twice in a list; `seen` (or `dist`) ignores the repeat.
- Self-loop (not in the lab): u is in its own list and is already seen, so it is skipped.
- Very deep graph (a long chain): recursive DFS can overflow the stack; BFS or an explicit stack is safe.

**Complexity**

| Task | Time | Extra space |
|---|---|---|
| build adjacency list | O(V + E) | O(V + E) |
| BFS, DFS | O(V + E) | O(V) |
| connected components | O(V + E) | O(V) |
| fewest-edge path (BFS) | O(V + E) | O(V) |
| topological sort (Kahn) | O(V + E) | O(V) |
| grid with R x C cells | O(R C) | O(R C) |

**Common mistakes**
- Adding only one direction for an undirected edge.
- Marking seen on pop in BFS: a vertex can enter the queue many times, which wastes time and memory and can overwrite distances.
- Forgetting isolated vertices when counting components.
- Using DFS to find the fewest edges. Only BFS guarantees that.
- Reading grid neighbours without bounds checks.
- Making a fresh `seen` array for every start vertex in components (each walk then re-counts old vertices).
- Treating the parent as a cycle in an undirected graph.

**Cheat sheet**
```
store       vector<vector<int>> adj(n); add u->v and v->u for undirected    O(V + E)
BFS         queue + seen; mark on PUSH; dist[v] = dist[u] + 1               O(V + E)
DFS         recursion (or own stack) + seen; record on entry for preorder   O(V + E)
components  for every unseen vertex: count++, walk it                       O(V + E)
fewest edges (unweighted)  = BFS dist[]; weighted = Dijkstra (lesson 19)
cycle: undirected = seen neighbour that is not parent; directed = gray vertex
topo sort   Kahn: queue of in-degree 0; fewer than V output = cycle         O(V + E)
grid        4 neighbours, check bounds                                       O(R C)
```

## Do it
Lab: **Graph walks**. You build the adjacency list, then BFS order, DFS order, the component count and the fewest-edges distance, driven by commands.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz in `quiz.yaml`. Aim for 6/7 before moving on.

## Interview angle
- First ask: directed or undirected, weighted or not, can it have cycles, how big are V and E. Then pick list vs matrix.
- "Fewest steps" means BFS. "Explore everything" or "does a path exist" can be BFS or DFS.
- Grid problems (islands, rotting oranges, shortest path in a maze) are graph problems in disguise.
- "Course schedule" and "build order" are topological sort with cycle detection.
- AI-pair: check generated code for marking on pop, missing reverse edges, and recursion depth on big inputs. See `interview.md`.
