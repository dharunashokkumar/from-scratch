---
id: dsa-arrays
title: Arrays and vectors
track: dsa
level: 0
minutes: 35
prerequisites: [dsa-big-o]
skills: [array-indexing, vector, prefix-sum, kadane]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Arrays are the most used data structure in real systems: request buffers, metric time series, rows read from a database. Most OA problems are array problems, and prefix sums plus Kadane's algorithm turn many O(n^2) "check every range" questions into O(n).

## Picture
![diagram](diagram.d2)
The `vector` object itself is small and lives on the stack: a data pointer, a size and a capacity. The elements live in a heap block. When the block of 4 is full, a push copies everything into a new block of 8.

![insert shifts cells](diagram-shift.d2)
Inserting at index 2 forces every element from index 2 onwards to move one cell right. That is why insert in the middle is O(n).

## 💡 Understand it simply

**🏠 Real-life picture**
An array is a row of numbered seats in an exam hall. Seat numbers start at 0. Because the seats are in one straight row and all the same width, the invigilator can walk straight to seat 37 without counting seats one by one: "start of the row + 37 seat widths". A `vector` is a booking for such a row that can grow. When every booked seat is taken and one more student arrives, the hall office books a NEW row about twice as long somewhere else, every student walks over to the same seat number in the new row, and the old row is handed back.

- array / vector elements = students sitting in a row of seats
- index `i` = the seat number (starts at 0)
- `v[i]` = walk straight to seat i (one jump, no counting)
- contiguous = the seats are side by side with no gaps
- `size()` = how many students are sitting now
- `capacity()` = how many seats the current row has
- `push_back(x)` = the next student sits in the first empty seat at the end
- reallocation = the move to a row twice as long (everyone walks over, old row handed back)
- a pointer kept into the vector = a seat number in the OLD row written on a slip (after the move it points at an empty, returned row)
- `insert` in the middle = everyone from that seat onwards shifts one seat right to make room
- `erase` in the middle = everyone after the gap shifts one seat left
- prefix sum `p[i]` = a running-total card at seat i: the total marks of everyone sitting before seat i
- Kadane's `cur` = the bag of points a team carries while walking along the row (drop the bag when starting fresh is better)

What each operation costs:

```
OPERATION              PLAIN MEANING                               COST
v[i]                   walk straight to seat i                     O(1)
v.size(), v.back()     read the counter / the last seat            O(1)
push_back(x)           sit in the next empty seat                  amortized O(1) (rare O(n) move)
pop_back()             last student leaves                         O(1)
insert(pos, x)         everyone from pos shifts right              O(n - pos)
erase(pos)             everyone after pos shifts left              O(n - pos)
insert/erase at front  the whole row shifts                        O(n)
find(x)                look at every seat until found              O(n)
reserve(n)             book a long enough row up front             O(size) once, then no moves
prefix sums            build once, then any range total            O(n) build, O(1) per query
Kadane                 one walk, best consecutive total            O(n) time, O(1) space
```

**🎬 What the program does, step by step**

Trace 1: `push_back` six marks into an empty vector (g++ / libstdc++ doubles the capacity; the block addresses are example numbers).

```
vector<int> v;  then v.push_back(m) for m in 40, 72, 91, 55, 63, 88

EVENT      size  cap  BLOCK           CONTENTS                         WHAT HAPPENED
start      0     0    none            []                               nothing booked yet
push 40    1     1    0xA000 (new)    [40]                             booked 1 seat
push 72    2     2    0xB000 (new)    [40, 72]                         moved 1 value, freed 0xA000
push 91    3     4    0xC000 (new)    [40, 72, 91, _]                  moved 2 values, freed 0xB000
push 55    4     4    0xC000 (same)   [40, 72, 91, 55]                 free seat: just wrote it
push 63    5     8    0xD000 (new)    [40, 72, 91, 55, 63, _, _, _]    moved 4 values, freed 0xC000
push 88    6     8    0xD000 (same)   [40, 72, 91, 55, 63, 88, _, _]   free seat: just wrote it
no more marks   -> loop stops: 6 pushes, 4 blocks booked, 1 + 2 + 4 = 7 values moved in total
```

Trace 2: build prefix sums for a = [3, 1, 4, 1, 5], then answer ranges.

```
p has n + 1 cards, all 0. Each round writes one card: the card before it plus a[i].

ROUND    a[i]    p AFTER THIS ROUND
start            [0, 0, 0, 0, 0, 0]
i = 0    3       [0, 3, 0, 0, 0, 0]    p[1] = 0 + 3
i = 1    1       [0, 3, 4, 0, 0, 0]    p[2] = 3 + 1
i = 2    4       [0, 3, 4, 8, 0, 0]    p[3] = 4 + 4
i = 3    1       [0, 3, 4, 8, 9, 0]    p[4] = 8 + 1
i = 4    5       [0, 3, 4, 8, 9, 14]   p[5] = 9 + 5
i = 5    5 < 5 is false -> loop stops

query l=1 r=3:  p[4] - p[1] = 9 - 3  = 6    (1 + 4 + 1)
query l=0 r=4:  p[5] - p[0] = 14 - 0 = 14   (whole array)
query l=2 r=2:  p[3] - p[2] = 8 - 4  = 4    (just a[2])
```

Trace 3: Kadane on a = [-2, 1, -3, 4, -1, 2, 1].

```
cur  = the bag: best total of a run that ends exactly here
best = the biggest bag seen so far
each round: keep the bigger of "x alone" and "bag + x", then compare the bag with best

ROUND    x = a[i]   cur + x   max(x, cur + x)  -> cur   best   MEANING
start    -2         -         -                  -2     -2     the run [-2]
i = 1    1          -1        max(1, -1)         1      1      start fresh at 1 (old bag < 0)
i = 2    -3         -2        max(-3, -2)        -2     1      extend: [1, -3] beats [-3] alone
i = 3    4          2         max(4, 2)          4      4      start fresh at 4
i = 4    -1         3         max(-1, 3)         3      4      extend: [4, -1]
i = 5    2          5         max(2, 5)          5      5      extend: [4, -1, 2]
i = 6    1          6         max(1, 6)          6      6      extend: [4, -1, 2, 1]
i = 7    7 < 7 is false -> loop stops, answer best = 6
```

What if you start `best = 0` instead of `a[0]`? For [-3, -1, -4, -2] you print 0, but no non-empty run sums to 0: the right answer is -1.
What if you answer a range with `p[r] - p[l]`? For l = 1, r = 3 you get 8 - 3 = 5 and silently drop a[3].
What if you keep `int* first = &v[0];` and then push 63? The vector moves to 0xD000, `first` still holds 0xC000 (a returned row), and `*first` is undefined behaviour.

## Learn
We go from "a row of boxes" to two of the most useful array tricks in interviews: prefix sums and Kadane's algorithm.

### 1. Static array vs vector
`int a[5];` has a fixed size known at compile time. `std::vector<int> v;` can grow and shrink. Both store elements **contiguously** (side by side, no gaps), so `v[i]` is O(1): address = base + i * sizeof(int). Indices are 0-based: a vector of size n has valid indices 0 to n - 1.

```cpp
std::vector<int> v = {40, 72, 91};   // size 3
v[1] = 75;                           // O(1) write
int last = v.back();                 // 91, O(1)
v.at(5);                             // throws std::out_of_range: a safe check while debugging
```

### 2. Size and capacity
A vector object is small (a data pointer, a size and a capacity) and its elements live in one heap block. `v.size()` is how many elements you have. `v.capacity()` is how many fit before the vector must grow.

`push_back(x)` works like this:
1. If `size < capacity`, write x into the next free cell and add 1 to size. O(1).
2. Otherwise allocate a new block about twice as big (libstdc++ doubles: 1, 2, 4, 8, ...).
3. Copy or move the old elements into it. O(n).
4. Free the old block. Every old pointer, reference and iterator into it is now dangling.
5. Write x and add 1 to size.

Because the moves get rarer as the vector doubles, n pushes cost under 3n steps in total, so `push_back` is **amortized O(1)**. If you know the final size, call `v.reserve(n)` first: one allocation, no moves later.

| Operation | Time |
|---|---|
| `v[i]`, `v.back()`, `v.size()` | O(1) |
| `push_back`, `pop_back` | amortized O(1), O(1) |
| `insert` / `erase` at position p | O(n - p): elements after p shift |
| `insert` / `erase` at the front | O(n) |
| `find` (linear search) | O(n) |
| `reserve(n)` | up to O(size) once (it may move the elements), then no growth until n |

### 3. Why insert in the middle is slow
To insert at index 2, every element from index 2 to the end moves one cell right first, starting from the last one so nothing is overwritten. With n elements that is n - 2 moves. Erase does the opposite shift. This is why `v.erase(v.begin())` inside a loop turns an O(n) job into O(n^2).

### 4. 2D vectors
`vector<vector<int>> g(rows, vector<int>(cols, 0));` makes a grid. Access `g[r][c]` in O(1). Each row is its own heap block, so rows are not next to each other in memory. Building the grid is O(rows * cols) time and space.

### 5. Range sums with a prefix array
You get an array and q questions "what is the sum of a[l..r]?" (inclusive).

1. **Naive way.** For each query, loop from l to r. One query is O(n), q queries are O(n * q). With n = q = 10^5 that is 10^10 steps: too slow.
2. **Better idea.** Pre-compute running totals once. Let `p[i]` be the sum of the first i elements (a[0] to a[i-1]), with `p[0] = 0`. Then the sum of a[l..r] is "total up to r" minus "total before l".
3. **The rule.** Every new card is the card before it plus one more value: `p[i + 1] = p[i] + a[i]`. Then the sum of a[l..r] (inclusive) is `p[r + 1] - p[l]`.
4. **Dry run.** a = [3, 1, 4, 1, 5], p = [0, 3, 4, 8, 9, 14]; sum of a[1..3] = p[4] - p[1] = 9 - 3 = 6 (1 + 4 + 1).
5. **Cost.** Building is O(n) time and O(n) extra space. Each range-sum query is then O(1). Total O(n + q) instead of O(n * q).

Why n + 1 entries? The extra `p[0] = 0` means a range starting at l = 0 needs no special case: `p[r + 1] - p[0]`.

The same trick answers "how many" questions. Here is the code for "how many marks in a[l..r] are 60 or more?":

```cpp
std::vector<int> passCounts(const std::vector<int>& marks) {
    std::vector<int> p(marks.size() + 1, 0);
    for (size_t i = 0; i < marks.size(); i++)
        p[i + 1] = p[i] + (marks[i] >= 60 ? 1 : 0);   // passes among the first i + 1 marks
    return p;
}
// passes in marks[l..r] = p[r + 1] - p[l]
```

For marks [40, 72, 91, 55, 63] it returns [0, 0, 1, 2, 2, 3], so seats 1 to 3 hold 2 - 0 = 2 passes. In the lab you build the version that adds the values themselves.

### 6. Maximum subarray: one walk (Kadane)
A **subarray** is a non-empty run of consecutive elements. Find the largest sum of any subarray. Example: [-2, 1, -3, 4, -1, 2, 1] has best run [4, -1, 2, 1] with sum 6.

1. **Naive way.** Try every start l and every end r: about n^2 / 2 runs. With a running sum per start that is O(n^2).
2. **Better idea (Kadane's algorithm).** Walk once and keep `cur`, the best sum of a subarray that ends exactly at the current index. A run ending at i either continues the best run ending at i - 1, or starts fresh at i. If the best run ending at i - 1 has a negative sum, adding it only hurts, so start fresh.
3. **Steps.**
   1. Start with `cur = best = a[0]`.
   2. For each next x: `cur` becomes the bigger of `x` (start fresh) and `cur + x` (extend the run).
   3. If `cur` is now bigger than `best`, copy it to `best`.
4. **Dry run.** See trace 3 above: cur goes -2, 1, -2, 4, 3, 5, 6 and best ends at 6.
5. **Cost.** O(n) time, O(1) extra space. Starting from `a[0]` (not 0) makes all-negative arrays return the largest element.

To also return where the run is, remember the index where you last started fresh, and copy it to the answer whenever `best` improves.

You write Kadane yourself in the lab. Here is its cousin, so you can see the shape "one walk, two small variables". Problem: buy a share on one day and sell it on a later day, what is the best profit?

```cpp
int bestProfit(const std::vector<int>& price) {     // price is non-empty
    int lowest = price[0], best = 0;
    for (size_t i = 1; i < price.size(); i++) {
        best = std::max(best, price[i] - lowest);   // sell today
        lowest = std::min(lowest, price[i]);        // or remember a cheaper day
    }
    return best;
}
```

For prices [7, 1, 5, 3, 6, 4]: `lowest` drops to 1 on day 1, and `best` grows 0, 4, 4, 5, 5. The answer is 5 (buy at 1, sell at 6). Here `best` starts at 0 because not trading is allowed. In Kadane a run must hold at least one value, so there you start at `a[0]`.

### 7. In-place tricks
"In place" means O(1) extra space: you change the input array itself. Examples: reverse with two indices swapping inwards, rotate right by k with three reverses (reverse all, reverse the first k, reverse the rest), or overwrite while reading with a write index (you will see more in Two pointers).

### Edge cases
- n = 1: the prefix array is [0, a[0]]; Kadane's loop never runs and returns a[0].
- All negative: Kadane returns the largest single value, for example -1 for [-3, -1, -4, -2].
- All zeros: every range sum is 0, the best subarray is 0.
- l == r: the range has one element, `p[l + 1] - p[l]` = a[l].
- Overflow: two values of 2 * 10^9 sum to 4 * 10^9, past the int limit. Use `long long` for the array, the prefix sums and Kadane's variables.
- No queries (q = 0): only the Kadane line is printed.
- Empty array: Kadane needs at least one element (`a[0]`); the lab guarantees n >= 1, but in your own code check `a.empty()` first.

### Common mistakes
- Off by one in prefix sums: the range a[l..r] is `p[r + 1] - p[l]`, not `p[r] - p[l]`.
- Using `int` for sums: 10^5 values of 10^9 overflow. Use `long long`.
- Kadane starting `best = 0`: wrong when every number is negative.
- Calling `v.erase(v.begin())` in a loop: each call is O(n), the loop becomes O(n^2).
- Reading `v[i]` with i == v.size(): out of bounds, undefined behaviour (use `.at(i)` while debugging).
- Keeping a pointer or iterator into a vector across `push_back` or `insert`.
- Writing `for (int i = 0; i <= v.size(); i++)`: one step too far.

### Cheat sheet

```
v[i], size, back              O(1)
push_back                     amortized O(1)   (doubling: 1, 2, 4, 8, ...)
insert/erase at p             O(n - p)         front: O(n)
find                          O(n)
prefix: p[0] = 0, p[i+1] = p[i] + a[i]        build O(n), space O(n)
sum a[l..r] = p[r+1] - p[l]                    O(1) per query
Kadane: cur = best = a[0]; cur = max(x, cur + x); best = max(best, cur)   O(n), O(1)
use long long for sums
```

## Do it
Lab: **Prefix sums and the best stretch**. Build prefix sums, answer q range-sum queries in O(1) each, then print the maximum subarray sum with Kadane.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz. Aim for 6/7 before moving on.

## Interview angle
- Range-sum and maximum-subarray are standard OA questions (TCS NQT, Flipkart, Amazon online tests).
- Interviewers listen for: the brute force complexity, why prefix sums make queries O(1), and why Kadane's reset rule is correct.
- They test edge cases: all negative, a single element, empty ranges, overflow.
- AI-pair angle: AI code for Kadane often starts at 0 or uses `int`; spot it with an all-negative test.
- The interview questions of this lesson have model answers.
