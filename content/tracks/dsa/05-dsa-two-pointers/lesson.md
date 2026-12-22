---
id: dsa-two-pointers
title: Two pointers
track: dsa
level: 1
minutes: 35
prerequisites: [dsa-arrays, dsa-strings]
skills: [two-pointers, in-place-arrays, merge-sorted]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Merging two sorted lists is the heart of merge sort, of combining sorted log files by timestamp, and of how databases join sorted data. Two pointers turn many O(n^2) "check every pair" problems on sorted data into one O(n) pass with O(1) extra space, which is exactly what interviewers want to hear.

## Picture
![diagram](diagram.d2)
`i` starts at the left end and `j` at the right end of a sorted array. Each step looks at `a[i] + a[j]` and moves exactly one of them inwards. Follow the decisions until the sum hits the target.

![merging two sorted arrays](diagram-merge.d2)
`i` walks array A, `j` walks array B, and `k` is where the next output goes. The smaller of `a[i]` and `b[j]` is written to `out[k]`.

## 💡 Understand it simply

**🏠 Real-life picture**
You have a gift voucher of exactly Rs 9 at the college canteen, and you must buy exactly two different items. The menu card lists prices sorted from cheapest to costliest. Put your left finger on the cheapest item and your right finger on the costliest. Add the two prices. Too much? The costliest item cannot work even with the cheapest partner, so move the right finger one step left. Too little? The cheapest item cannot work even with the costliest partner, so move the left finger one step right. Each look rules out one whole item, so you read the menu at most once. Merging is the same idea with two sorted menus from two canteens: one finger on each menu, always copy the cheaper of the two pointed items to the new combined menu.

- sorted array = the menu card, prices from cheapest to costliest
- `i` = the left finger (starts at the cheapest item)
- `j` = the right finger (starts at the costliest item)
- `target` = the voucher amount (Rs 9)
- `a[i] + a[j]` = the bill for the two pointed items
- `i++` = "the cheapest item is hopeless, cross it out"
- `j--` = "the costliest item is hopeless, cross it out"
- `i < j` = the fingers have not met (two DIFFERENT items are still possible)
- merge = two canteens' sorted menus copied into one sorted menu; `i` on menu A, `j` on menu B, `k` on the new menu
- the leftover tail = when one menu is finished, copy the rest of the other menu as it is
- read index `r` and write index `w` (dedupe) = a clerk reading a sorted name list and rewriting it on the same sheet, skipping a name equal to the last one written
- container with most water = two walls of a tank: the water level is capped by the shorter wall, so move the shorter wall inwards

The three shapes of two pointers:

```
PATTERN          START                  MOVE RULE                                COST
opposite ends    i = 0, j = n - 1       sum < target: i++, sum > target: j--     O(n) time, O(1) space
                                        (water: move the shorter line)
same direction   w = 1, r = 1           if a[r] != a[w-1]: a[w++] = a[r]         O(n) time, O(1) space
(read / write)                          r++ every round
two arrays       i = 0 in A, j = 0 in B take the smaller (A when equal), advance  O(n + m) time,
(merge)                                 it, then copy the leftover tail          O(n + m) output
```

**🎬 What the program does, step by step**

Trace 1: `pairSum` on a = [1, 2, 4, 7, 11] with target 9.

```
start: i = 0, j = 4 (the two ends). While i < j, look at the sum a[i] + a[j]:
    equal to the target -> found it      too small -> i moves right      too big -> j moves left

ROUND   i   j   a[i] + a[j]     DECISION
1       0   4   1 + 11 = 12     12 > 9: 11 is too big for every partner -> j = 3
2       0   3   1 + 7  = 8      8 < 9: 1 is too small for every partner -> i = 1
3       1   3   2 + 7  = 9      equal -> return "1 3"
```

The same scan when there is no answer, a = [1, 2, 3, 4], target 100:

```
ROUND   i   j   a[i] + a[j]     DECISION
1       0   3   1 + 4 = 5       5 < 100 -> i = 1
2       1   3   2 + 4 = 6       6 < 100 -> i = 2
3       2   3   3 + 4 = 7       7 < 100 -> i = 3
4       3   3   i < j is false  -> loop stops, return "-1 -1"
```

Trace 2: `mergeSorted` on A = [1, 4, 9] and B = [2, 3, 10, 12].

```
each round: compare the two values the fingers point at, copy the smaller one (A when equal),
move only that finger. When one array is finished, copy the tail of the other.

ROUND   i   j   A[i] vs B[j]   TAKE      out AFTER
1       0   0   1 vs 2         A: 1      [1]
2       1   0   4 vs 2         B: 2      [1, 2]
3       1   1   4 vs 3         B: 3      [1, 2, 3]
4       1   2   4 vs 10        A: 4      [1, 2, 3, 4]
5       2   2   9 vs 10        A: 9      [1, 2, 3, 4, 9]
6       3   2   i < 3 is false -> main loop stops (A is finished)
tail A  3   2   nothing left in A        [1, 2, 3, 4, 9]
tail B  3   2   copy 10, then 12         [1, 2, 3, 4, 9, 10, 12]  -> j = 4, done
```

Trace 3: `dedupe` on a = [1, 1, 2, 3, 3, 3].

```
w = how many values are kept so far (a[0] is always kept, so w starts at 1)
each round reads a[r] and compares it with the last kept value, a[w-1]

ROUND   r   a[r]   LAST KEPT a[w-1]   ACTION              w    a AFTER
start                                                     1    [1, 1, 2, 3, 3, 3]
1       1   1      1                  same -> skip        1    [1, 1, 2, 3, 3, 3]
2       2   2      1                  new -> a[1] = 2     2    [1, 2, 2, 3, 3, 3]
3       3   3      2                  new -> a[2] = 3     3    [1, 2, 3, 3, 3, 3]
4       4   3      3                  same -> skip        3    [1, 2, 3, 3, 3, 3]
5       5   3      3                  same -> skip        3    [1, 2, 3, 3, 3, 3]
6       6          r < 6 is false     -> loop stops, k = 3: "3: 1 2 3"
```

Trace 4: `maxWater` on h = [1, 8, 6, 2, 5, 4, 8, 3, 7].

```
ROUND   i   j   h[i]  h[j]   AREA = min * (j - i)   best   MOVE (the shorter line)
1       0   8   1     7      1 * 8 = 8              8      h[i] < h[j] -> i = 1
2       1   8   8     7      7 * 7 = 49             49     h[j] is shorter -> j = 7
3       1   7   8     3      3 * 6 = 18             49     j = 6
4       1   6   8     8      8 * 5 = 40             49     equal: j = 5
5       1   5   8     4      4 * 4 = 16             49     j = 4
6       1   4   8     5      5 * 3 = 15             49     j = 3
7       1   3   8     2      2 * 2 = 4              49     j = 2
8       1   2   8     6      6 * 1 = 6              49     j = 1
9       1   1   i < j is false -> loop stops, answer 49
```

What if you loop with `while (i <= j)`? On a = [1, 5, 8] with target 10 the scan goes 1 + 8 = 9 (i++), 5 + 8 = 13 (j--), then reaches i = j = 1 and returns "1 1": the same Rs 5 item counted twice.
What if you forget the tail copy in the merge? Trace 2 would print `1 2 3 4 9` and lose 10 and 12.
What if dedupe compares `a[r]` with `a[w]` instead of `a[w - 1]`? On [1, 2, 2] round 1 compares a[1] = 2 with a[1] = 2 (itself), skips it, and the answer becomes "1: 1": the value 2 is lost.

## Learn
Here a **pointer** just means an index into the array (it can also be a real C++ pointer). Two pointers means you keep two indices and move them by rules, so together they visit each element a constant number of times. We build the idea from one problem, then reuse it.

### 1. The problem: a pair with a target sum
Given a **sorted** array (ascending) and a target, find indices i < j with a[i] + a[j] == target.

1. **Naive way.** Two nested loops over all pairs: n(n-1)/2 checks, O(n^2). With n = 10^5 that is about 5 * 10^9 checks: too slow.
2. **What we waste.** The naive loop never uses the fact that the array is sorted.
3. **Better idea.** Start with the smallest value (i = 0) and the largest value (j = n - 1). One comparison tells us which of the two can never be part of an answer, so we drop it and move inwards.

### 2. Pattern 1: opposite ends
`i = 0`, `j = n - 1`, move towards each other:

1. Compute `s = a[i] + a[j]`.
2. If `s == target`, done.
3. If `s < target`, the sum must grow. `a[i]` is too small to pair with anything (a[j] is already the largest left), so `i++`.
4. If `s > target`, `a[j]` is too big for every remaining partner, so `j--`.
5. Stop when `i >= j`: no pair.



**Why it never misses an answer.** Suppose the scan drops a[i] because a[i] + a[j] < target. Every element still left between i and j is at most a[j] (the array is sorted), so a[i] plus any remaining partner is also below the target: a[i] cannot be part of any answer that is still possible. The mirror argument covers dropping a[j] when the sum is too big. Every dropped element is provably useless.

**Cost.** Each step moves one index by one, and they meet after at most n - 1 steps, so it is O(n) time, O(1) space. Without sorting, you would need O(n^2) pairs (or a hash map). If the input is unsorted, sorting first costs O(n log n), and you lose the original indices.

Dry run: a = [1, 2, 4, 7, 11], target 9: (0, 4) 12 too big, (0, 3) 8 too small, (1, 3) 9 found. Trace 1 above shows every round.

### 3. The same scan in code: counting pairs
You write `pairSum` in the lab. Here is a neighbour that uses the same scan: how many pairs have a sum **below** the target?

```cpp
long long countPairsBelow(const std::vector<int>& a, long long target) {   // a is sorted
    int i = 0, j = (int)a.size() - 1;
    long long count = 0;
    while (i < j) {
        if ((long long)a[i] + a[j] < target) {
            count += j - i;      // a[i] also works with every smaller partner
            i++;                 // a[i] is finished
        } else {
            j--;                 // a[j] is too big, even for the smallest a[i]
        }
    }
    return count;
}
```

Dry run on a = [1, 2, 4, 7, 11], target 9:

```
i   j   a[i] + a[j]   DECISION
0   4   12            too big  -> j = 3
0   3   8             below 9  -> count += 3 (1 with 7, 4 and 2), i = 1
1   3   9             not below -> j = 2
1   2   6             below 9  -> count += 1 (2 with 4), i = 2
2   2   i < j is false -> stop, count = 4
```

The cast to `long long` matters: two big `int` values can add up to more than an `int` holds.

### 4. Container with most water
Heights `h`; the area between lines i and j is `min(h[i], h[j]) * (j - i)`. Start at both ends and always move the **shorter** line inwards. Moving the taller one can never help: the width shrinks and the height is still capped by the shorter line.

1. Start with i and j at the two ends and `best = 0`.
2. Work out the area for this i and j, and keep it if it beats `best`.
3. Move the shorter line one step inwards (when both are equal, move either).
4. Stop when i and j meet.

Trace 4 above shows all nine rounds for h = [1, 8, 6, 2, 5, 4, 8, 3, 7]: the best tank is 49, between the lines 8 and 7. You turn these four steps into `maxWater` in the lab.

O(n) time, O(1) space. With fewer than 2 lines the loop never runs and the answer is 0. Reversing an array or string is the same opposite-ends pattern: swap `a[i]` and `a[j]`, then `i++`, `j--`.

### 5. Pattern 2: same direction (read and write)
A **read** index scans every element; a **write** index marks where the next kept element goes. Everything before the write index is the finished answer. Remove duplicates from a sorted array in place:

1. `a[0]` is always kept, so start `w = 1`.
2. For every `r` from 1: if `a[r]` differs from the last kept value `a[w - 1]`, copy it to `a[w]` and add 1 to w.
3. At the end, `a[0..w-1]` holds each distinct value once, and w is the new length.

You write `dedupe` in the lab. Here is the same read and write pair on a neighbour problem: **move zeros** to the end while the other values keep their order.

```cpp
void moveZeros(std::vector<int>& a) {
    size_t w = 0;                          // nothing kept yet
    for (size_t r = 0; r < a.size(); r++)
        if (a[r] != 0) a[w++] = a[r];      // keep it: write, then move w
    while (w < a.size()) a[w++] = 0;       // the rest becomes zeros
}
```

On [0, 5, 0, 3] the kept part grows [5], then [5, 3], and the last two cells become 0: [5, 3, 0, 0]. Both jobs are O(n) time, O(1) space. Dedupe has two differences: the first value is always kept, and the test is "different from the last kept value". What is left after position w does not matter for dedupe.

### 6. Pattern 3: merging two sorted arrays
Index `i` in A, `j` in B.

1. While both have elements left, append the smaller of `A[i]` and `B[j]` and advance that index.
2. When one array runs out, append the rest of the other (its **tail**), which is already sorted.

You write `mergeSorted` in the lab. Here is the same two-finger walk on a neighbour problem: which values are in **both** sorted arrays?

```cpp
std::vector<int> inBoth(const std::vector<int>& a, const std::vector<int>& b) {
    std::vector<int> out;
    size_t i = 0, j = 0;
    while (i < a.size() && j < b.size()) {
        if (a[i] < b[j]) i++;              // a[i] is too small to be in the rest of b
        else if (a[i] > b[j]) j++;
        else { out.push_back(a[i]); i++; j++; }
    }
    return out;                            // no tails: a leftover value has no partner
}
```

`inBoth([1, 4, 9], [2, 4, 9, 12])` gives [4, 9]. A merge is different in two ways: every value goes to the output, and the tail must be copied.

Merging costs O(n + m) time, O(n + m) for the output. Taking from A when they are equal (`<=`) keeps the merge **stable**: equal values keep their original order. This exact loop is the "merge" step of merge sort.

### 7. When does two pointers work?
You need a reason to move one pointer safely without missing an answer. Usually that is **sorted input** (pair sum, merge, dedupe) or a **monotonic property** (moving the shorter line can only lose, never win). If the array is unsorted and order does not matter, sorting first costs O(n log n). If you must keep original indices, a hash map is often better.

| Problem | Time | Extra space |
|---|---|---|
| Pair sum in sorted array | O(n) | O(1) |
| Container with most water | O(n) | O(1) |
| Remove duplicates (sorted) | O(n) | O(1) |
| Merge two sorted arrays | O(n + m) | O(n + m) output |

### Edge cases
- Empty array (n = 0): pair sum sets j = -1, the loop never runs, returns {-1, -1}; dedupe returns 0; merge of two empty arrays is empty.
- One element: pair sum has i = j = 0, so no pair; dedupe returns 1; water returns 0.
- All equal: [2, 2, 2, 2] with target 4 returns "0 3" at once; dedupe keeps one value; water is height * (n - 1).
- Negatives: the rules only compare sums, so negative values and targets work the same way.
- Several answers: the scan returns the FIRST pair it meets (for [1, 3, 5, 5, 7, 9] with target 10 that is "0 5", not "2 3"); the lab's tests rely on this exact order.
- Overflow: 2 * 10^9 + 2 * 10^9 does not fit in int. Add as `long long`, and compute the water area as `(long long)min(...) * width`.

### Common mistakes
- Using `i <= j` for pairs: then i == j pairs an element with itself.
- Running pair sum on unsorted input.
- Forgetting to copy the leftover tail after a merge loop.
- `int` overflow in `a[i] + a[j]` or `min(h) * width`. Use `long long`.
- Dedupe comparing `a[r]` with `a[w]` instead of the last kept value `a[w - 1]`: on [1, 2, 2] it compares a[1] with itself and loses the 2.
- Moving the taller line in the water problem: you can skip the best container.
- Starting dedupe with `w = 1` without checking for an empty array first.

### Cheat sheet

```
opposite ends:   i = 0, j = n - 1, while (i < j)
                 pair sum: s < target -> i++, s > target -> j--     O(n), O(1)
                 water: area = min(h[i], h[j]) * (j - i), move the shorter line
read / write:    r reads all, w marks the kept part; keep a[r] if it differs from a[w - 1]   O(n), O(1)
merge:           take the smaller (A when equal), then copy both tails   O(n + m)
needs:           sorted input or a monotonic reason to drop one side
sums and areas:  long long
```

## Do it
Lab: **Two pointers drills**. One command-driven program: `pair_sum`, `dedupe`, `merge` and `water`, each solved with two pointers in O(n).
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 6-question quiz. Aim for 5/6 before moving on.

## Interview angle
- "Two sum on a sorted array", "remove duplicates in place", "merge sorted arrays" and "container with most water" are top OA and phone-screen questions.
- Interviewers listen for WHY moving a pointer is safe; prove it in one sentence.
- Always state O(n) time and O(1) extra space, and name the precondition (sorted).
- AI-pair angle: AI code often uses `<=` in the loop, forgets the merge tail, or moves the wrong pointer in the water problem.
- The interview questions of this lesson have model answers.
