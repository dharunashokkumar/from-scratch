---
id: dsa-patterns
title: Patterns cheat sheet and timed OA
track: dsa
level: 2
minutes: 60
prerequisites: [dsa-memory, dsa-big-o, dsa-arrays, dsa-strings, dsa-two-pointers, dsa-sliding-window, dsa-hashing, dsa-recursion, dsa-sorting, dsa-binary-search, dsa-linked-lists, dsa-linked-list-patterns, dsa-stacks, dsa-queues, dsa-trees, dsa-bst, dsa-heaps, dsa-graphs, dsa-shortest-paths, dsa-dp-basics]
skills: [pattern-recognition, complexity-from-constraints, prefix-sum-hashing, grid-bfs, timed-oa]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
In an online assessment (OA) you get 2 to 4 problems and a clock. Campus OAs reported in 2025-2026, such as TCS NQT's 90-minute coding section or two medium problems in two hours, are a speed test of one skill: reading a problem and naming the pattern in the first few minutes. The same habit helps at work: "this is a sliding window over logs" or "this is BFS over a dependency graph" is half of the design.

## Picture
![diagram](diagram.d2)
Start at the top with the shape of the input, follow the question you are asked, and land on a pattern and the lesson that taught it.

![90 minute plan](diagram-oa.d2)
The second picture is a time plan for a 90-minute, 2-problem OA.

## 💡 Understand it simply

**🏠 Real-life picture** Picking a pattern is like the mechanic at a two-wheeler workshop near your hostel. A customer rolls in a bike and says "it makes a ticking noise when I go fast". The mechanic does not open every part. First they look at the bike's size (a 100 cc scooter or a 500 cc bike decides which tools even fit). Then they listen for the symptom (ticking at speed points to the chain). Then they open one drawer and pick one tool. If they are not sure, they first do a slow, safe check that always works, then the quick fix. The workshop closes at 7 pm, so they do the bike they are surest about first.

- problem statement = the customer's complaint (what is asked)
- constraints (n, value limits, time limit) = the bike's size (decides which tools can fit, i.e. which complexity is fast enough)
- signal words ("contiguous", "sorted", "fewest steps", "top k") = the symptom you hear
- pattern = the tool you pick (sliding window, prefix sums + hash map, BFS, DP...)
- lesson id = the drawer the tool lives in (dsa-sliding-window, dsa-graphs...)
- brute force = the slow, safe check (always correct, too slow for big n, still scores partial tests)
- edge cases = the test ride before you hand the bike back
- OA timer = closing time at 7 pm

Constraint size to target complexity (the judge does roughly 10^8 simple steps per second):

```
largest n   target complexity   steps at that n         verdict for a 1-2 second limit
10          O(n!)               3,628,800               fine
20          O(2^n * n)          about 2.1 * 10^7        fine
500         O(n^3)              1.25 * 10^8             about 1 second, tight
5000        O(n^2)              2.5 * 10^7              fine
10^6        O(n log n)          about 2 * 10^7          fine (O(n^2) = 10^12, never)
10^18       O(log n)            about 60                fine (you cannot even read n numbers)
```

**🎬 What the program does, step by step**

Trace 1: the decision, for three sample problems. Left: what you do. Right: what you learn.

```
Problem A: "n <= 10^5, every a[i] >= 1, find the shortest subarray with sum >= k"
  read constraints   n = 10^5 -> O(n^2) = 10^10 steps, too slow -> need O(n) or O(n log n)
  read signals       "subarray" = contiguous; a[i] >= 1 = all positive
  pick pattern       sliding window: moving right only grows the sum, moving left only shrinks it
  answer shape       O(n) time, O(1) space -> lesson dsa-sliding-window

Problem B: "n <= 2 * 10^5, a[i] may be negative, count subarrays with sum exactly k"
  read constraints   n = 2 * 10^5 -> need O(n) or O(n log n)
  read signals       contiguous, "exactly k", NEGATIVES allowed
  rule out           sliding window: with negatives, shrinking can make the sum go UP
  pick pattern       prefix sums + hash map: sum(i, j] = P[j] - P[i], look up P[j] - k
  answer shape       O(n) average time, O(n) space -> lessons dsa-arrays, dsa-hashing

Problem C: "grid up to 1000 x 1000 of '.' and '#', fewest moves from S to E, 4 directions"
  read constraints   10^6 cells -> O(r * c) is fine; recursion depth 10^6 is NOT fine
  read signals       "fewest moves", every move costs the same (unweighted)
  pick pattern       BFS from S with a queue (first time BFS reaches E = fewest moves)
  answer shape       O(r * c) time and space -> lesson dsa-graphs
```

Trace 2: longest subarray with sum exactly k = 3 in `a = [2, -1, 3, 1, -2, 2]`.
`P` = running prefix sum. The map stores the FIRST index where each prefix sum appeared. Start: `sum = 0, best = 0, map = {0:0}`.

```
j = 1: a = 2,  P = 2  need P - k = -1  not in map                 best = 0   map {0:0, 2:1}
j = 2: a = -1, P = 1  need -2          not in map                 best = 0   map {0:0, 1:2, 2:1}
j = 3: a = 3,  P = 4  need 1           found at 2 -> len 3-2 = 1  best = 1   ([3])
                                                                  map adds 4:3
j = 4: a = 1,  P = 5  need 2           found at 1 -> len 4-1 = 3  best = 3   ([-1, 3, 1])
                                                                  map adds 5:4
j = 5: a = -2, P = 3  need 0           found at 0 -> len 5-0 = 5  best = 5   ([2, -1, 3, 1, -2])
                                                                  map adds 3:5
j = 6: a = 2,  P = 5  need 2           found at 1 -> len 6-1 = 5  best = 5
                      5 is already in the map at index 4: KEEP 4, do not overwrite
j = 7: j > n = 6 -> loop stops. Answer 5.
```

Store the LATEST index instead of the first, or forget the seed `{0:0}`, and `[3, -3, 1]` with k = 1 prints 1 instead of 3 (the whole array).
Use a sliding window on that same `[3, -3, 1]` and it prints 0: the window throws away the 3 before the -3 can cancel it.

## Learn
### 1. Read the constraints first
**The problem**: you have 2 to 4 problems and 90 minutes. You cannot try every idea, so you need a quick way to rule ideas out.

**The trick**: the input size tells you the complexity the judge expects. A judge does roughly 10^8 simple steps per second. Multiply your complexity by the largest n:
1. Find the largest n (and the grid size or value range) in the constraints.
2. Plug n into the complexity of your idea: n = 10^5 with O(n^2) is 10^10 steps, about 100 seconds. Too slow.
3. Pick the slowest complexity that still fits (see the table above). Slower ideas are usually simpler, so do not over-engineer.

| Largest n | Target complexity |
|---|---|
| up to 10 | O(n!) : try every permutation |
| up to 20 | O(2^n * n) : try every subset |
| up to 500 | O(n^3) |
| up to 5000 | O(n^2) |
| up to 10^6 | O(n log n) or O(n) |
| up to 10^18 | O(log n) : binary search or math |

Values matter too: if values go up to 10^9 and you add 2 * 10^5 of them, the sum reaches 2 * 10^14. That needs `long long` (an `int` stops at about 2.1 * 10^9).

### 2. Signal, pattern, lesson
A **signal** is a word or a limit in the problem that points at a pattern. A **pattern** is a known recipe that solves a family of problems.

| Signal in the problem | Pattern | Typical time | Lesson |
|---|---|---|---|
| Sorted array, find a pair | Two pointers | O(n) | dsa-two-pointers |
| Contiguous subarray or substring, all values positive | Sliding window | O(n) | dsa-sliding-window |
| Subarray sum equals k, negatives allowed | Prefix sums + hash map | O(n) average | dsa-arrays, dsa-hashing |
| "Count", "seen before", duplicates | Hash map or set | O(n) average | dsa-hashing |
| All subsets, permutations, combinations | Backtracking | O(2^n) or O(n!) | dsa-recursion |
| Min or max over choices that overlap | DP | states x work per state | dsa-dp-basics |
| "Smallest x such that ..." and yes/no is monotonic | Binary search on the answer | O(n log range) | dsa-binary-search |
| Next greater or smaller element | Monotonic stack | O(n) | dsa-stacks |
| Top k, k-th largest, running median | Heap | O(n log k) | dsa-heaps |
| Connected parts, fewest steps (unweighted) | BFS or DFS | O(V + E) | dsa-graphs |
| Shortest path, positive weights | Dijkstra | O((V + E) log V) | dsa-shortest-paths |
| Intervals, meetings, overlaps | Sort by start + sweep | O(n log n) | dsa-sorting |
| Linked list middle or cycle | Fast and slow pointers | O(n), O(1) space | dsa-linked-list-patterns |

"Monotonic" means the answer flips once: no, no, no, yes, yes. Binary search finds the flip.

### 3. The decision in four steps
1. **Constraints**: write the target complexity next to n.
2. **Signals**: underline the words that matter: contiguous, sorted, negative, fewest, count, top k, all subsets.
3. **Pattern**: pick one from the table, and say in one sentence why it fits.
4. **Rule out the trap**: check the one fact that breaks the obvious pattern (negatives break sliding window, weights break BFS, overlapping choices break greedy).

### 4. Prefix sums + hash map
**Problem**: longest contiguous subarray with sum exactly k, and values can be negative.

**Naive way**: try every start i and every end j, keep a running sum. O(n^2): at n = 2 * 10^5 that is 4 * 10^10 steps. Too slow.

**Why sliding window breaks**: a window grows on the right and shrinks on the left, and it assumes shrinking lowers the sum. With negatives, dropping a negative number raises the sum, so the window can throw away the answer (see the last line of the trace above).

**Better idea**: let `P[j]` = sum of the first j values, with `P[0] = 0`. The subarray from index i to j-1, written `(i, j]` in prefix terms, has sum `P[j] - P[i]`. We need `P[j] - P[i] = k`, so `P[i] = P[j] - k`. Walk j from left to right and ask a hash map: "where did the prefix sum `P[j] - k` first appear?"
1. Seed the map with `{0: 0}`: the empty prefix, so subarrays that start at index 0 are found.
2. For each j: add `a[j-1]` to the running sum.
3. If `sum - k` is in the map at index i, the length is `j - i`; keep the best.
4. Store `sum` with index j **only if it is not already there**: the first index gives the longest subarray.

The same idea, counting instead of measuring (a different question, so the map stores how many times each sum appeared):
```cpp
long long countSubarraysSumK(const vector<long long>& a, long long k) {
    unordered_map<long long, long long> seen;    // prefix sum -> how many times
    seen[0] = 1;                                 // the empty prefix
    long long sum = 0, count = 0;
    for (long long x : a) {
        sum += x;
        auto it = seen.find(sum - k);
        if (it != seen.end()) count += it->second;
        seen[sum]++;
    }
    return count;
}
```
For `[2, -1, 3, 1, -2, 2]` and k = 3 it returns 4. Cost: O(n) average time (one map lookup and one insert per element), O(n) space for the map.

### 5. Grid BFS
**Problem**: a grid of land and water; count islands, or find the fewest moves between two cells.

**Idea**: a grid is a graph. Each cell is a node; its up, down, left and right neighbours are its edges. BFS (breadth-first search) visits cells in rings of distance 1, 2, 3...
1. Push the start cell into a queue and mark it visited **when you push it**.
2. Pop a cell, look at its 4 neighbours, push each one that is inside the grid, open, and not visited.
3. Stop when the queue is empty.
```cpp
int fewestMoves(const vector<string>& g, int sr, int sc, int er, int ec) {
    int r = g.size(), c = g[0].size();
    vector<vector<int>> dist(r, vector<int>(c, -1));
    queue<pair<int, int>> q;
    q.push({sr, sc}); dist[sr][sc] = 0;
    int dr[] = {1, -1, 0, 0}, dc[] = {0, 0, 1, -1};
    while (!q.empty()) {
        auto [x, y] = q.front(); q.pop();
        for (int d = 0; d < 4; d++) {
            int nx = x + dr[d], ny = y + dc[d];
            if (nx < 0 || ny < 0 || nx >= r || ny >= c) continue;
            if (g[nx][ny] == '#' || dist[nx][ny] != -1) continue;
            dist[nx][ny] = dist[x][y] + 1;
            q.push({nx, ny});
        }
    }
    return dist[er][ec];                         // -1 if E cannot be reached
}
```
Counting islands uses the same loop: scan every cell, and each time you meet land that is not visited yet, add one island and BFS from it to mark its whole island. Each cell is pushed at most once: O(r * c) time and space. Prefer BFS with a queue: recursive DFS on a 1000 x 1000 grid can go 10^6 calls deep and overflow the stack.

### 6. Running a timed OA
1. Read every problem first (5 minutes). Do the one you are surest of first.
2. Write the brute force if the optimal idea is not clear. Partial test cases still score.
3. Before submitting, make edge cases from the constraints: n = 1, all equal, all negative, the largest values.
4. Watch overflow: sums of 10^5 values up to 10^9 need `long long`.
5. Fast I/O: `ios::sync_with_stdio(false); cin.tie(nullptr);` at the top of main.
6. Do not get stuck: after 25 minutes on one problem without progress, move on and come back.

### Edge cases to build from the constraints
- n = 1: the single element equals k (answer 1) or not (answer 0).
- k = 0: a subarray like `[3, -3]` sums to 0; the seed `{0:0}` and first indices matter most here.
- No answer at all: print 0, not -1, if the io says 0.
- Huge values: 10^9 + 10^9 already overflows `int`.
- Grid all water (0 islands), all land (1 island), and diagonal land (diagonals do not connect).
- A 1 x 1 grid, and a long snake-shaped island (one island, deep path).

### Common mistakes
- Picking the pattern from the title, not the constraints.
- Sliding window on arrays with negative numbers.
- Storing the latest index of a prefix sum instead of the first one.
- Forgetting to mark a grid cell as visited when you push it, so it gets pushed many times (up to 4 times per cell, and the queue blows up).
- `int` overflow in sums, and slow `cin` without the fast I/O lines.
- Spending 60 minutes on the harder problem while the easier one sits at zero.

### Cheat sheet
```
n <= 20      subsets / backtracking            O(2^n * n)
n <= 5000    double loop is fine               O(n^2)
n <= 10^6    sort, two pointers, window, map   O(n log n) or O(n)
sum == k, negatives   map of first index of prefix sum, seed {0:0}      O(n) avg, O(n)
all positive window   grow right, shrink left while too big            O(n), O(1)
grid fewest moves     BFS, mark when pushed, 4 directions               O(r*c), O(r*c)
fast I/O              ios::sync_with_stdio(false); cin.tie(nullptr);
```

## Do it
Lab "Timed OA mock (No-AI, 90 minutes)": one program, two problems, the first input line says which. Set a 90-minute timer, close the AI assistant, and solve both TODO functions in `main.cpp`.
Run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 8-question quiz in quiz.yaml: each question is a problem statement, and you name the pattern. Aim for 7/8.

## Interview angle
- Say the constraint math out loud: "n is 10^5, so O(n^2) is 10^10, too slow; I need O(n log n) or better."
- Name the pattern and why it fits before you code. Interviewers listen for the "why".
- Start with the brute force in one sentence, then improve. It shows you can always deliver something.
- No-AI OAs reward speed and edge-case discipline; AI-pair rounds reward spotting when an assistant picked the wrong pattern (a classic: sliding window on negative numbers).
- See interview.md for practice questions with model answers.
