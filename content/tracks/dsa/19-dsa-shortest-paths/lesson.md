---
id: dsa-shortest-paths
title: Shortest paths
track: dsa
level: 2
minutes: 50
prerequisites: [dsa-graphs, dsa-heaps]
skills: [dijkstra, bellman-ford, zero-one-bfs, path-reconstruction]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Routers run shortest-path algorithms all day: OSPF and IS-IS compute routes with Dijkstra, and distance-vector protocols such as RIP are built on the Bellman-Ford idea. Maps, ride-hailing ETAs and "cheapest flight" searches are the same problem. In interviews, "network delay time", "cheapest flights within k stops" and "path with minimum effort" are standard Dijkstra questions.

## Picture
![diagram](diagram.d2)
Read the table top to bottom. Each row pops the smallest entry from the heap. Notice the stale entry (4,1): by then dist[1] is already 3, so it is skipped.

![relax](diagram-relax.d2)
Relaxing one edge: if going through u is cheaper, update v's distance and parent.

![negative edge](diagram-negative.d2)
One negative edge and Dijkstra finalizes B too early.

## 💡 Understand it simply

**🏠 Real-life picture** Dijkstra is planning the cheapest trip from your town to every other town, using one-way private buses with fixed fares. You keep three things on your desk:
1. A fare chart: for each town, the cheapest fare you have found so far (blank = not reachable yet).
2. A "came from" column next to it: which town you were in just before, on that cheapest trip.
3. A token box. Each token says "town v for Rs d". You always pull out the CHEAPEST token first.

When you pull a token, you look at every bus leaving that town and ask: "is going through here cheaper than what my chart says?" If yes, you correct the chart, write the "came from" town, and drop a new token in the box. Old tokens are never taken out early, so sometimes you pull a token whose fare is higher than the chart already says. That token is out of date: you throw it away.

- vertex = one town
- directed edge u -> v with weight w = a one-way bus from u to v with fare w (never negative here)
- `dist[v]` = the fare chart entry for town v (INF = blank, not reached yet)
- `parent[v]` = the "came from" column (-1 = start town or not reached)
- min-heap / priority queue of (d, v) = the token box, cheapest token comes out first
- pop = pull the cheapest token
- relax edge u -> v = "is `dist[u] + w` cheaper than `dist[v]`? then fix the chart"
- stale entry = an out-of-date token (its d is bigger than the chart's `dist[v]`), thrown away
- path reconstruction = read the "came from" column backwards from the target to the start
- negative edge = a bus that PAYS you to ride; it breaks the "cheapest token is final" promise

Pick the tool by the fares (V towns, E buses):

```
algorithm      when to use it                  how it works                    time
BFS            every edge costs the same       plain queue, waves              O(V + E)
0-1 BFS        every edge costs 0 or 1         deque: 0 -> front, 1 -> back    O(V + E)
Dijkstra       any weights >= 0                min-heap, skip stale entries    O((V + E) log V)
Bellman-Ford   weights may be negative         relax every edge, V - 1 rounds  O(V E)
relax u -> v   the step all of them share      if dist[u] + w < dist[v], fix   O(1)
build path     after the run                   follow parent from t, reverse   O(V)
```

**🎬 What the program does, step by step**

The lab's sample: 5 towns, directed buses `0->1 (4)`, `0->2 (1)`, `2->1 (2)`, `1->3 (1)`, `2->3 (5)`,
`3->4 (3)`, start s = 0, target t = 4. Heap entries are written `(d, v)`, cheapest first.
In the sketch, `^` marks the arrow head of 2 -> 1 and of 2 -> 3; the other buses run left to right.

```
          1
     4 /  ^  \ 1
      /   |2  \
     0    |    3 --3--> 4
      \   |   ^
     1 \  |  / 5
          2
```

```
event                                       dist[0..4]          parent[0..4]     heap after
start: dist[0] = 0, push (0,0)              [0 INF INF INF INF] [-1 -1 -1 -1 -1] (0,0)
round 1: pop (0,0), 0 == dist[0], use it
  0->1 w4: 0+4 = 4 < INF -> fix, push       [0 4 INF INF INF]   [-1 0 -1 -1 -1]
  0->2 w1: 0+1 = 1 < INF -> fix, push       [0 4 1 INF INF]     [-1 0 0 -1 -1]   (1,2) (4,1)
round 2: pop (1,2), 1 == dist[2], use it
  2->1 w2: 1+2 = 3 < 4   -> fix, push       [0 3 1 INF INF]     [-1 2 0 -1 -1]
  2->3 w5: 1+5 = 6 < INF -> fix, push       [0 3 1 6 INF]       [-1 2 0 2 -1]    (3,1) (4,1) (6,3)
round 3: pop (3,1), 3 == dist[1], use it
  1->3 w1: 3+1 = 4 < 6   -> fix, push       [0 3 1 4 INF]       [-1 2 0 1 -1]    (4,1) (4,3) (6,3)
round 4: pop (4,1): 4 > dist[1] = 3
  STALE -> skip, relax nothing              [0 3 1 4 INF]       unchanged        (4,3) (6,3)
round 5: pop (4,3), 4 == dist[3], use it
  3->4 w3: 4+3 = 7 < INF -> fix, push       [0 3 1 4 7]         [-1 2 0 1 3]     (6,3) (7,4)
round 6: pop (6,3): 6 > dist[3] = 4
  STALE -> skip                             [0 3 1 4 7]         unchanged        (7,4)
round 7: pop (7,4), 7 == dist[4], use it
  town 4 has no buses out                   [0 3 1 4 7]         [-1 2 0 1 3]     empty
round 8: heap empty -> loop stops
line 1 printed: 0 3 1 4 7
```

Why `(4,1)` pops before `(4,3)`: pairs compare by distance first, then by vertex, and 1 < 3.

Path rebuild for t = 4, following `parent = [-1 2 0 1 3]`:

```
v = 4         path so far [4]           parent[4] = 3
v = 3         path so far [4, 3]        parent[3] = 1
v = 1         path so far [4, 3, 1]     parent[1] = 2
v = 2         path so far [4, 3, 1, 2]  parent[2] = 0
v = 0         path so far [4, 3, 1, 2, 0]  parent[0] = -1 -> loop stops
reverse       [0, 2, 1, 3, 4]           line 2 printed: 0 2 1 3 4   (cost 1 + 2 + 1 + 3 = 7)
```

What if you use `int` for distances? Three buses of fare 10^9 sum to 3 x 10^9, above the int limit of about 2.1 x 10^9. Signed overflow is undefined behaviour; on a typical machine it wraps to -1294967296, a "negative fare" that then wins every comparison.
What if you skip the stale check? Rounds 4 and 6 would relax town 1 and town 3 again with old fares. Nothing improves, so the answer is the same, but on big graphs this repeats a lot of work.
What if one bus has a negative fare? The promise "the cheapest token is final" breaks (third picture): a version that marks a town done when popped says B = 2 and D = 3, but the truth is B = 1 and D = 2.

## Learn
**Step 1: the problem.** Given a directed graph where every edge has a weight (cost, latency, distance) and a source s, find the cheapest total weight from s to every vertex. The weight of a path is the sum of its edge weights. "Cheapest" is not "fewest edges": in the trace, 0 -> 1 directly costs 4, but 0 -> 2 -> 1 costs 1 + 2 = 3.

**Step 2: why BFS is not enough.** BFS (lesson 18) finds the fewest EDGES, because it treats every edge as cost 1. With weights, the first time BFS reaches a vertex may be along an expensive edge. BFS would set dist[1] = 4 from the edge 0 -> 1 and never fix it.

**Step 3: pick the tool by the weights.**

| Edge weights | Algorithm | Time |
|---|---|---|
| all equal (unweighted) | BFS | O(V + E) |
| only 0 or 1 | 0-1 BFS with a deque | O(V + E) |
| any non-negative | Dijkstra with a binary heap | O((V + E) log V) |
| can be negative | Bellman-Ford | O(V E) |

**Step 4: relax.** The one operation all of them share. What it does: checks whether reaching v through u is cheaper, and if so records it.
```cpp
if (dist[u] + w < dist[v]) {     // a cheaper way to reach v, through u
    dist[v] = dist[u] + w;
    parent[v] = u;               // remember how we got here
}
```
O(1) time. Use strict `<`: updating on equal distance can change the printed path depending on edge order.

**Step 5: Dijkstra.** The idea: always expand the vertex with the smallest known distance, because nothing cheaper can still be discovered for it.
1. `dist[s] = 0`, every other dist = INF. Push (0, s) into a min-heap.
2. Pop the pair (d, u) with the smallest d.
3. If `d > dist[u]`, this entry is **stale** (u was improved after it was pushed). Skip it.
4. Otherwise relax every edge u -> v, and push (dist[v], v) for each improvement.
5. Repeat until the heap is empty.

```cpp
using P = pair<long long, int>;                    // (dist, vertex)
priority_queue<P, vector<P>, greater<P>> pq;       // min-heap
dist[s] = 0; pq.push({0, s});
while (!pq.empty()) {
    auto [d, u] = pq.top(); pq.pop();
    if (d > dist[u]) continue;                     // stale
    for (auto [v, w] : adj[u])
        if (d + w < dist[v]) { dist[v] = d + w; parent[v] = u; pq.push({dist[v], v}); }
}
```
Here `adj[u]` holds (to, w) pairs for the edges leaving u, and `greater<P>` turns the default max-heap into a min-heap. Why stale entries exist: `std::priority_queue` cannot lower a key in place, so we push a new, cheaper entry and leave the old one inside. This is called "lazy deletion".

Cost: each edge can cause at most one push, so the heap holds at most E + 1 entries. Each push and pop is O(log E) = O(log V) (since E <= V^2, log E <= 2 log V). Total O((V + E) log V) time and O(V + E) extra space.

**Step 6: why it works.** When u is popped with the smallest distance, every other route to u would have to pass through a vertex that is at least as far, and adding non-negative edges cannot make it cheaper. So dist[u] is final. A negative edge breaks exactly this step (see the third picture). The textbook version, which marks a vertex "done" when popped, then returns wrong answers. The lazy code above re-pushes and happens to repair that small example, but it loses its time guarantee (it can take exponential time), and with a negative cycle it never stops. Rule: no negative edges in Dijkstra.

**Step 7: path reconstruction.** Start at t, follow `parent` back to s, then reverse the list. If dist[t] is INF, there is no path.
```cpp
vector<int> path;
if (dist[t] == INF) return path;                   // unreachable: empty
for (int v = t; v != -1; v = parent[v]) path.push_back(v);
reverse(path.begin(), path.end());                 // now s ... t
```
O(V) time and space. If s == t, `parent[s]` is -1, so the path is just {s}.

**Step 8: use long long.** Three edges of weight 10^9 already overflow `int` (max about 2.1 x 10^9). Use a large INF such as 4 x 10^18 and never add to INF: the stale check and the `d + w` with a real d keep you safe, because you only relax from popped vertices, whose dist is finite.

**Step 9: Bellman-Ford.** Relax every edge, V - 1 rounds in total. A shortest path uses at most V - 1 edges, so that is enough. If a further round still improves something, a negative cycle is reachable and "shortest" has no meaning (you could loop forever and keep getting cheaper). O(V E) time, O(V) space. Routers running distance-vector protocols use this idea.

**Step 10: 0-1 BFS.** When weights are only 0 or 1, use a `deque`: after relaxing, push to the front for weight 0 and to the back for weight 1. The deque stays sorted, so no heap is needed. O(V + E).

**Edge cases and what the code does**
- s == t: dist[s] = 0 and the path is just s.
- Unreachable vertex: dist stays INF; the lab prints -1 for it, and -1 for the path if it is t.
- Zero-weight edges: allowed; Dijkstra still works because 0 is not negative.
- Several edges between the same pair: each is relaxed; the cheapest wins.
- Huge weights (10^9) on long paths: long long holds up to about 9.2 x 10^18.
- No edges at all (m = 0): only s is reachable.

**Complexity**

| Algorithm | Time | Extra space |
|---|---|---|
| BFS | O(V + E) | O(V) |
| 0-1 BFS | O(V + E) | O(V) |
| Dijkstra (binary heap, lazy skip) | O((V + E) log V) | O(V + E) heap entries |
| Bellman-Ford | O(V E) | O(V) |
| path reconstruction | O(V) | O(V) |

**Common mistakes**
- Forgetting the stale check. The result is still right, but it can be much slower.
- Using `int` for distances, or `INF + w` overflowing.
- Running Dijkstra with negative edges.
- A max-heap by accident (`priority_queue` default), which pops the largest distance.
- Updating parent on equal distance, which can make the printed path depend on edge order.
- Marking a vertex visited when it is PUSHED: a later, cheaper route to it is then ignored.
- Forgetting to reverse the rebuilt path (it comes out t ... s).

**Cheat sheet**
```
weights equal -> BFS | 0/1 -> deque | >= 0 -> Dijkstra | negative -> Bellman-Ford
relax:    if (dist[u] + w < dist[v]) { dist[v] = dist[u] + w; parent[v] = u; }
Dijkstra: min-heap of (dist, v) with greater<>; pop; if (d > dist[u]) skip; relax; push
          O((V + E) log V) time, O(V + E) heap
path:     for (v = t; v != -1; v = parent[v]) push; reverse        O(V)
distances in long long, INF = 4e18, never add to INF
Bellman-Ford: V - 1 rounds over all edges; round V improves -> negative cycle   O(V E)
```

## Do it
Lab: **Dijkstra by hand**. You write `dijkstra()` with a min-heap and stale-entry skipping, and `buildPath()` with the parent array. The program prints all distances and the path to t.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 6-question quiz in `quiz.yaml`. Aim for 5/6 before moving on.

## Interview angle
- Say which algorithm and why, from the weights: unweighted BFS, 0/1 deque, non-negative Dijkstra, negative Bellman-Ford.
- Write Dijkstra with `greater<>` and the stale check from memory. It is asked often.
- Mention long long and how you rebuild the path.
- Expect twists: "at most k stops" changes the state to (vertex, stops used); grids become graphs with 4 neighbours.
- AI-pair: generated Dijkstra often uses a max-heap, `int` distances, or a visited set marked at push time. See `interview.md`.
