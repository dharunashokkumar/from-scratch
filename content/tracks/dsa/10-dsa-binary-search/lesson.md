---
id: dsa-binary-search
title: Binary search
track: dsa
level: 1
minutes: 40
prerequisites: [dsa-sorting]
skills: [binary-search, lower-bound, upper-bound, binary-search-on-answer]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Binary search finds things in sorted data in O(log n): 30 steps for a billion items. It runs inside database B-tree indexes, `git bisect` (find the commit that broke the build), and capacity planning ("what is the smallest instance size that meets the SLO?"). In interviews it is a favourite because it is short to write and very easy to get wrong by one.

## Picture
![diagram](diagram.d2)
Watch `lo`, `mid` and `hi` on a sorted array: each step throws away the half that cannot contain the answer.

![binary search on the answer](diagram-answer.d2)
The second picture is the same idea on an answer space: a yes/no test that is false, false, ..., then true, true. We search for the first true.

## 💡 Understand it simply

**🏠 Real-life picture**
The notice board shows the marks of 8 students, already sorted from lowest to highest: 1, 2, 2, 2, 5, 7, 7, 9 (rows 0 to 7). You want the first row with marks at least 2. You could read from the top, row by row, but with 10 lakh rows that takes forever. Instead, put your left finger on the first row (`lo`) and your right finger just below the last row (`hi`). Look at the row in the middle. If its marks are too small (below 2), the answer must be below it, so move the left finger to just under that row. Otherwise that row might be the answer, so move the right finger up to it. Every look throws away half of the rows. When both fingers touch the same spot, that spot is the answer.

The same trick works when there is no list at all. A shop must send 6 parcels, in order, within 3 days, using one van. Which van size is the smallest that works? Sizes are "too small, too small, ..., big enough, big enough": once a size works, every bigger van works too. So you guess a size in the middle, test it by loading the parcels, and throw away half of the sizes each time.

- sorted array = the notice board, lowest marks at the top
- `x` = the marks you are looking for
- `lo` = left finger: everything above it is known to be `< x`
- `hi` = right finger: everything from it downwards is known to be `>= x` (it starts just past the end)
- `mid` = the row you look at in this round, halfway between the fingers
- lower_bound = the first row with marks `>= x` (where the fingers meet)
- upper_bound = the first row with marks `> x`
- not found = the fingers meet at row 8, just past the end (every value is `< x`)
- answer space = all van sizes from the heaviest parcel up to the total weight
- `canShip(cap)` = the test "load the van greedily; does it need at most D days?"

The searches you should know:

```
search                 plain meaning                          result if absent  time
lowerBound(x)          first index with a[i] >= x             n (past the end)  O(log n)
upperBound(x)          first index with a[i] > x              n                 O(log n)
exists(x)              lb < n and a[lb] == x                  false             O(log n)
count(x)               upperBound(x) - lowerBound(x)          0                 O(log n)
last index <= x        upperBound(x) - 1                      -1                O(log n)
search on the answer   smallest C where test(C) is true       (range must hold  O(log R) tests,
                       (R = size of the range of C)            the answer)       R = hi - lo
linear scan            read every row from the top            n                 O(n)
```

**🎬 What the program does, step by step**

`lowerBound(a, 2)` on `a = [1, 2, 2, 2, 5, 7, 7, 9]` (index 0..7, n = 8), half-open range `[lo, hi)`.

```
code                                      state after it
lo = 0, hi = a.size()                     lo = 0, hi = 8     candidates: index 0..8
round 1: mid = 0 + (8 - 0) / 2 = 4        a[4] = 5, 5 < 2? no  -> hi = mid = 4   candidates 0..4
round 2: mid = 0 + (4 - 0) / 2 = 2        a[2] = 2, 2 < 2? no  -> hi = 2          candidates 0..2
round 3: mid = 0 + (2 - 0) / 2 = 1        a[1] = 2, 2 < 2? no  -> hi = 1          candidates 0..1
round 4: mid = 0 + (1 - 0) / 2 = 0        a[0] = 1, 1 < 2? yes -> lo = mid + 1 = 1
round 5: lo = 1, hi = 1, lo < hi is false -> loop stops
return lo                                 1   (the first 2 is at index 1)
```

The same array, `lowerBound(a, 3)` (3 is not in the array):

```
lo = 0, hi = 8
round 1: mid = 4   a[4] = 5, 5 < 3? no  -> hi = 4
round 2: mid = 2   a[2] = 2, 2 < 3? yes -> lo = 3
round 3: mid = 3   a[3] = 2, 2 < 3? yes -> lo = 4
round 4: lo = 4, hi = 4 -> loop stops     return 4 (where 3 would be inserted; a[4] = 5)
```

Binary search on the answer: ship `w = [3, 2, 2, 4, 1, 4]` in D = 3 days. `lo` = heaviest parcel = 4, `hi` = total = 16.

```
round 1: lo = 4, hi = 16, mid = 10   load: [3 2 2] [4 1 4]        = 2 days <= 3 yes -> hi = 10
round 2: lo = 4, hi = 10, mid = 7    load: [3 2 2] [4 1] [4]      = 3 days <= 3 yes -> hi = 7
round 3: lo = 4, hi = 7,  mid = 5    load: [3 2] [2] [4 1] [4]    = 4 days > 3  no  -> lo = 6
round 4: lo = 6, hi = 7,  mid = 6    load: [3 2] [2 4] [1 4]      = 3 days <= 3 yes -> hi = 6
round 5: lo = 6, hi = 6 -> loop stops                             answer: capacity 6
```

What if you write `lo = mid` instead of `lo = mid + 1`? With `a = [1, 2]` and x = 2: round 1 gives mid = 1, hi = 1; round 2 gives mid = 0, a[0] = 1 < 2, lo = 0 again. `lo` and `hi` never change, and the loop runs forever.
What if you write `(lo + hi) / 2` when `lo` and `hi` are both about 1.5 * 10^9 (`int` holds at most 2147483647)? The sum overflows and `mid` becomes negative; `lo + (hi - lo) / 2` never overflows.

## Learn
### 1. The problem
"Is x in this list, and where?" On an unsorted list you must check every element: O(n). When the list is **sorted**, you can do far better. A sorted list of 10^9 numbers needs only about 30 looks, because 2^30 is about 10^9. This is **binary search**: each look cuts the remaining range in half.

### 2. The naive way
```cpp
int firstGeLinear(const vector<long long>& a, long long x) {
    for (int i = 0; i < (int)a.size(); i++)
        if (a[i] >= x) return i;      // first index with a[i] >= x
    return a.size();                  // none
}
```
O(n) per question. With n = 10^5 numbers and 10^5 questions, that is 10^10 steps: too slow. It also ignores that the list is sorted.

### 3. The idea
Look at the middle element `a[mid]`:
1. If `a[mid] < x`, then `a[mid]` and everything left of it are also `< x` (the array is sorted). The answer is to the right: throw the left half away.
2. Otherwise `a[mid] >= x`. The answer is `mid` or something to its left: throw the right half away, but keep `mid`.
3. Repeat until one candidate is left.

After k rounds about n / 2^k candidates remain, so about log2(n) rounds are enough. Time **O(log n)**, extra space **O(1)**.

### 4. Ranges and the invariant
A **half-open range** `[lo, hi)` means lo is included and hi is not. We start with `lo = 0`, `hi = n`. The answer can also be n itself ("not found"), so the candidates are lo..hi including hi. The **loop invariant** (a fact that stays true after every round) is:
- every index before `lo` holds a value `< x`,
- every index from `hi` on holds a value `>= x`.

When `lo == hi`, the invariant tells us `lo` is exactly the first index with `a[i] >= x`.

**Safe middle**: `mid = lo + (hi - lo) / 2`, not `(lo + hi) / 2`. The sum `lo + hi` can overflow `int` when both are large; the difference cannot. Because `/ 2` rounds down, `lo <= mid < hi` whenever `lo < hi`, so `a[mid]` is always a real element.

### 5. lower_bound: first index with a[i] >= x
You write this one in the lab (`lowerBound`). Sections 3 and 4 hold every piece you need; the first trace above shows the rounds.
```cpp
int lowerBound(const vector<long long>& a, long long x) {
    // 1. candidates are lo..hi: where do both start, if "not found" is a.size()?
    // 2. while more than one candidate is left, look at the safe middle:
    //      a[mid] too small  -> the answer is to the right, drop mid too
    //      a[mid] big enough -> mid might be the answer, keep it
    // 3. one candidate is left: return it
}
```
Why it always stops: in every round either `lo` grows (to `mid + 1 > lo`) or `hi` shrinks (to `mid < hi`), so the range gets smaller by at least 1. Cost: **O(log n) time, O(1) space**.

### 6. upper_bound, count, exists
**upper_bound** (first index with `a[i] > x`) is the same loop with one change: equal values now count as "too small", so `lo` moves past them. Which comparison does that? You decide in the lab (`upperBound`).
- `count(x) = upperBound(x) - lowerBound(x)`: all copies of x sit between the two. For `[1, 2, 2, 2, 5, 7, 7, 9]`, count of 2 is 4 - 1 = 3.
- `exists(x)`: `lb < n && a[lb] == x`. Check `lb < n` first, or you read past the end.
- last index with `a[i] <= x`: `upperBound(x) - 1` (it is -1 if there is none).

| Query | How | Time |
|---|---|---|
| first index >= x | lowerBound(x) | O(log n) |
| first index > x | upperBound(x) | O(log n) |
| does x exist? | lb < n and a[lb] == x | O(log n) |
| count of x | upperBound(x) - lowerBound(x) | O(log n) |
| last index <= x | upperBound(x) - 1 | O(log n) |

The standard library has the same: `std::lower_bound(v.begin(), v.end(), x)` returns an iterator; subtract `v.begin()` for the index. `std::binary_search` only answers yes or no. (The lab asks you to write your own.)

### 7. Binary search on the answer
Sometimes there is no array, but the answer is a number with a **monotonic** yes/no test: if capacity C works, every bigger capacity works too. The answers look like `no no no yes yes yes`, and we want the first yes. That is lower_bound on a range of numbers.

Example: you write this one in the lab (`canShip` and `shipCapacity`). Packages must go in the given order within D days; each day carries consecutive packages with total weight at most C.
1. Smallest possible C: the heaviest package (it must fit on some day).
2. Largest needed C: the sum of all weights (everything in one day).
3. Test `canShip(C)`: walk the packages, add each to today's load; if it does not fit, start a new day. Yes if the days used are `<= D`. One pass: O(m) for m packages.
```cpp
bool canShip(const vector<long long>& w, int D, long long cap) {
    // 1. start on day 1 with an empty load
    // 2. for each package: if it does not fit today, open a new day with an empty load
    //    then put the package on the current day
    // 3. were the days enough?
}
```
4. Binary search the first C where the test says yes. It is the lower_bound loop again, on capacities instead of indices:
```cpp
long long shipCapacity(const vector<long long>& w, int D) {
    // 1. lo = smallest possible capacity, hi = largest needed one (steps 1 and 2)
    // 2. while more than one candidate is left, test the middle capacity:
    //      it works -> the answer is mid or smaller
    //      it fails -> the answer is bigger than mid
    // 3. return the candidate that is left
}
```
The search does about log2(total - max) rounds, each costing O(m): **O(m log(sum of weights))** time, O(1) extra space. Same pattern: Koko eating bananas (smallest speed), smallest maximum pages per student, minimum time to finish jobs.

### 8. Rotated sorted array
A sorted array rotated at an unknown point (`[4, 5, 6, 7, 0, 1, 2]`) can still be searched in O(log n). At each `mid`, at least one half (`[lo..mid]` or `[mid..hi]`) is sorted. Check whether x lies inside that sorted half's range; if yes, keep that half, otherwise keep the other.

### Edge cases
- Empty array (n = 0): `lo = hi = 0`, the loop never runs, the result is 0 (= n). `count` is 0.
- x smaller than every element: lowerBound returns 0.
- x larger than every element: lowerBound returns n. Never read `a[n]`.
- All duplicates (`3 3 3 3 3`): lowerBound(3) = 0, upperBound(3) = 5, count 5.
- Negatives and zeros: nothing changes, comparisons work the same.
- `ship` with D = 1: the answer is the total weight. With D >= number of packages: the answer is the heaviest package.
- Big weights (10^9 each): totals pass the `int` limit, so `lo`, `hi`, `mid` and `load` are `long long`.

### Common mistakes
- `while (lo <= hi)` mixed with `hi = mid`: an infinite loop.
- `lo = mid` instead of `lo = mid + 1`: stuck when `hi = lo + 1`.
- Forgetting the "not found" result: lowerBound can return `n`; check before reading `a[n]`.
- Searching an unsorted array: the halving logic is simply wrong there.
- Binary search on the answer with a test that is not monotonic, or a range that does not contain the answer (starting `lo` at 0 instead of the heaviest package).
- `int` overflow in sums or in `lo + hi`.

### Cheat sheet
```text
lowerBound: lo=0, hi=n; while lo<hi: mid=lo+(hi-lo)/2; a[mid] <  x ? lo=mid+1 : hi=mid; return lo
upperBound: same loop with a[mid] <= x
count(x) = ub - lb     exists = lb < n && a[lb] == x     last <= x: ub - 1
answer search: lo = smallest possible, hi = largest needed; test(mid) ? hi = mid : lo = mid + 1
ship: lo = max(w), hi = sum(w), greedy canShip O(m)  ->  O(m log(sum))
time O(log n), space O(1); mid = lo + (hi - lo) / 2 (never overflows)
```

## Do it
Lab "Binary search drills": implement lowerBound and upperBound yourself (no `std::lower_bound`), use them for `count` and `first_ge`, then implement `canShip` and the binary search on the answer for `ship`.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz. Aim for 6/7 before moving on.

## Interview angle
- State your range convention ([lo, hi) or [lo, hi]) and the invariant before writing code.
- Trace a 2-element case out loud to prove the loop ends. Interviewers watch for infinite loops.
- "Minimum X such that ..." or "maximum X such that ..." usually means binary search on the answer.
- Mention `std::lower_bound` / `upper_bound` and that `count` is their difference.
- AI-pair: AI-written binary search often has an off-by-one or a stuck loop on 2 elements.
