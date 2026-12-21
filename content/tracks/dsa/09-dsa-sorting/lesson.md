---
id: dsa-sorting
title: Sorting
track: dsa
level: 1
minutes: 40
prerequisites: [dsa-recursion]
skills: [merge-sort, quicksort, stable-sort, custom-comparator, inversion-count]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Sorted data is what makes fast search, deduplication, merging and "top k" possible. Backend examples: `sort | uniq -c` on logs, ORDER BY in a database (which may use an external merge sort on disk), merging sorted SSTable files in Cassandra or RocksDB. In interviews you rarely write a sort from scratch, but you must know the costs, stability, and how to write a correct comparator. Merge sort also appears as a technique (counting inversions).

## Picture
![diagram](diagram.d2)
Merge sort splits [5,2,4,7,1,3,2,6] in halves until single elements, then merges sorted halves back together, level by level.

![partition step](diagram-partition.d2)
One Lomuto partition step: everything smaller than the pivot is moved to the left of index i.

## 💡 Understand it simply

**🏠 Real-life picture**
A teacher has a pile of 8 answer sheets with marks 5, 2, 4, 7, 1, 3, 2, 6 (out of 10) and must arrange them from lowest to highest. Sorting them alone, sheet by sheet, is slow. So the teacher splits the pile in half and hands each half to a helper. Each helper splits again and hands the halves on, until every helper holds a single sheet. One sheet is already "sorted". Now the piles come back: two helpers put their sorted piles face up, side by side, smallest mark on top. The person merging looks only at the two top sheets, takes the smaller one onto a new pile, and repeats until both piles are empty. That is **merge sort**.

A second way: the teacher picks one sheet as the **pivot** (marks 6) and walks through the rest: every sheet below 6 goes to the left pile, everything else to the right. The pivot sits in the middle, in its final place, and each side is sorted the same way. That is **quicksort**.

- array = the pile of answer sheets (index 0 is the top sheet)
- element = one sheet; its value = the marks on it
- sorted = lowest marks first, highest last
- split = give each half of the pile to a helper (merge sort's recursive calls)
- base case = a helper holding 0 or 1 sheet: nothing to do
- merge = compare the two top sheets, take the smaller, repeat
- `i`, `j` = the top sheet of the left pile and of the right pile while merging
- `tmp` = the new pile being built during a merge (extra space)
- inversion = a pair of sheets in the wrong order (a higher mark above a lower one)
- stable = two students with the same marks stay in their original order
- pivot = the sheet the others are compared with in quicksort
- comparator = the rule "should sheet x come before sheet y?"

The sorts you should know:

```
sort              plain meaning                                time avg / worst     space     stable
bubble            swap out-of-order neighbours, repeat         O(n^2) / O(n^2)      O(1)      yes
selection         find the smallest of the rest, put it next   O(n^2) / O(n^2)      O(1)      no
insertion         slide each new sheet left into its place     O(n^2) / O(n^2) *    O(1)      yes
merge sort        split in halves, sort each, merge            O(n log n) both      O(n)      yes
quicksort         partition around a pivot, sort both sides    O(n log n) / O(n^2)  O(log n)  no
counting sort     count each value in a small range [0, K)     O(n + K)             O(K)      yes
std::sort         introsort (quick + heap + insertion)         O(n log n) worst     O(log n)  no
std::stable_sort  merge based                                  O(n log n)           O(n)      yes
(* insertion sort is O(n) when the input is already nearly sorted)
```

**🎬 What the program does, step by step**

Merge sort on `a = [5, 2, 4, 7, 1, 3, 2, 6]`, counting inversions. The rule in every merge: if `a[j] < a[i]` (strictly), take `a[j]` from the right and add `mid - i` (how many sheets still wait in the left pile); otherwise take `a[i]` from the left.

```
split   [5 2 4 7 1 3 2 6]
        [5 2 4 7]            [1 3 2 6]
        [5 2]   [4 7]        [1 3]   [2 6]
        [5] [2] [4] [7]      [1] [3] [2] [6]     size 1 -> base case, splitting stops

merge [5] + [2]          compare      take           tmp            inversions
                         5 vs 2       2 (right)      [2]            +1   (5 > 2)
                         right empty  copy 5         [2 5]          total 1
merge [4] + [7]          4 vs 7       4 (left)       [4]
                         left empty   copy 7         [4 7]          total 1
merge [2 5] + [4 7]      2 vs 4       2 (left)       [2]
                         5 vs 4       4 (right)      [2 4]          +1   (5 > 4), total 2
                         5 vs 7       5 (left)       [2 4 5]
                         left empty   copy 7         [2 4 5 7]
merge [1] + [3]          1 vs 3       1 (left)       [1]
                         left empty   copy 3         [1 3]
merge [2] + [6]          2 vs 6       2 (left)       [2]
                         left empty   copy 6         [2 6]
merge [1 3] + [2 6]      1 vs 2       1 (left)       [1]
                         3 vs 2       2 (right)      [1 2]          +1   (3 > 2), total 3
                         3 vs 6       3 (left)       [1 2 3]
                         left empty   copy 6         [1 2 3 6]
merge [2 4 5 7] + [1 2 3 6]
                         2 vs 1       1 (right)      [1]            +4   (2,4,5,7 > 1), total 7
                         2 vs 2       2 (left, tie)  [1 2]          +0   equal is not an inversion
                         4 vs 2       2 (right)      [1 2 2]        +3   (4,5,7 > 2), total 10
                         4 vs 3       3 (right)      [1 2 2 3]      +3   (4,5,7 > 3), total 13
                         4 vs 6       4 (left)       [1 2 2 3 4]
                         5 vs 6       5 (left)       [1 2 2 3 4 5]
                         7 vs 6       6 (right)      [1 2 2 3 4 5 6]  +1 (7 > 6), total 14
                         right empty  copy 7         [1 2 2 3 4 5 6 7]
result  [1 2 2 3 4 5 6 7], 14 inversions (checking all 28 pairs by hand also gives 14)
```

One Lomuto partition on `a = [7, 2, 9, 4, 6]`, pivot = `a[4] = 6`, `i` = where the next small value goes.

```
start                        i = 0    [7 2 9 4 | 6]
round j = 0: a[0]=7, 7 < 6? no      i = 0    [7 2 9 4 | 6]
round j = 1: a[1]=2, 2 < 6? yes -> swap a[0], a[1], i = 1    [2 7 9 4 | 6]
round j = 2: a[2]=9, 9 < 6? no      i = 1    [2 7 9 4 | 6]
round j = 3: a[3]=4, 4 < 6? yes -> swap a[1], a[3], i = 2    [2 4 9 7 | 6]
round j = 4: j == hi -> loop stops
swap a[i=2] and a[hi=4]              [2 4 6 7 9]   pivot 6 is at index 2, its final place
left part [2 4] < 6, right part [7 9] >= 6: sort each side the same way
```

What if you take from the right on a tie (`a[j] <= a[i]`)? In the last merge the right 2 is taken before the left 2, the count becomes 15 instead of 14 (the equal pair is wrongly counted), and the sort is no longer stable.
What if you forget the final swap in the partition? The pivot 6 stays at the end, `[2 4 9 7 6]`, and the returned index 2 points at 9, so the next calls sort the wrong ranges.

## Learn
**Sorting** means putting elements in order (here: smallest first). A sort is **stable** if equal elements keep their original order. That matters when you sort records by one field after another, like students by marks after sorting them by name.

### 1. The problem, and the naive way
Given n numbers, put them in increasing order. The simple sorts compare and swap neighbours:
1. **Bubble sort**: walk the array, swap each neighbour pair that is out of order; repeat until nothing moves.
2. **Selection sort**: find the smallest of the unsorted part and swap it to the front.
3. **Insertion sort**: take the next element and slide it left until the element before it is not bigger.
```cpp
for (int i = 1; i < n; i++) {                    // insertion sort
    int x = a[i], j = i - 1;
    while (j >= 0 && a[j] > x) { a[j + 1] = a[j]; j--; }   // shift bigger ones right
    a[j + 1] = x;
}
```
All three do about n^2 / 2 comparisons in the worst case: **O(n^2) time**, O(1) extra space. For n = 10^5 that is about 5 * 10^9 steps, far too slow. Insertion sort is still useful: on nearly sorted input it runs in O(n), and it is fast for very small arrays.

### 2. The better idea: divide and conquer
Sorting 8 sheets is hard; merging two sorted piles of 4 is easy (look only at the two tops). So:
1. **Split** the range in two halves.
2. **Sort** each half recursively. Base case: 0 or 1 element is already sorted.
3. **Merge** the two sorted halves.

### 3. The merge step
We use **half-open** ranges: `a[lo..mid)` means lo is included and mid is not. Two indices walk the halves; we always copy the smaller front element into `tmp`, then copy back.
```cpp
// merge a[lo..mid) and a[mid..hi), both sorted, using tmp
int i = lo, j = mid, k = lo;
while (i < mid && j < hi) tmp[k++] = (a[j] < a[i]) ? a[j++] : a[i++];
while (i < mid) tmp[k++] = a[i++];   // right half used up: copy the rest of the left
while (j < hi)  tmp[k++] = a[j++];   // left half used up: copy the rest of the right
for (k = lo; k < hi; k++) a[k] = tmp[k];
```
On a tie (`a[j] == a[i]`) the condition is false, so we take from the left: that keeps the sort **stable**. Cost: every element of the range is copied once into `tmp` and once back: **O(hi - lo) time**.

### 4. Merge sort and its cost
```cpp
void mergeSort(vector<long long>& a, vector<long long>& tmp, int lo, int hi) {
    if (hi - lo <= 1) return;                 // base case
    int mid = lo + (hi - lo) / 2;
    mergeSort(a, tmp, lo, mid);
    mergeSort(a, tmp, mid, hi);
    // merge a[lo..mid) and a[mid..hi) as above
}
```
Each level of splitting halves the size, so there are about log2(n) levels (3 levels for 8 elements). Each level merges all n elements once in total. So: **O(n log n) time in every case** (best, average, worst), **O(n) extra space** for `tmp` plus O(log n) stack, and **stable**. Allocate `tmp` once outside the recursion, not inside every merge.

### 5. Counting inversions while merging
An **inversion** is a pair `i < j` with `a[i] > a[j]`. It measures how unsorted the array is: 0 for sorted, n(n-1)/2 for reverse sorted (6 elements give 15). Checking every pair is O(n^2). Merge sort counts them for free: when we take `a[j]` from the right because `a[j] < a[i]`, then `a[j]` is smaller than `a[i]` **and every element after it in the left half** (the left half is sorted). That is `mid - i` inversions at once. The trace above shows this: 1 + 0 + 1 + 0 + 0 + 1 + 11 = 14. Total cost stays **O(n log n)**. The count can reach about 5 * 10^9 for n = 10^5, so use `long long`.

### 6. Quicksort
1. Pick a **pivot** (Lomuto: the last element).
2. **Partition**: move every element smaller than the pivot to the left part, then put the pivot right after them. Now the pivot is in its final place.
3. Recurse on the left part and the right part. No merge needed.
```cpp
int partition(vector<int>& a, int lo, int hi) {   // pivot = a[hi], range [lo..hi]
    int i = lo;                                     // next place for a small value
    for (int j = lo; j < hi; j++)
        if (a[j] < a[hi]) swap(a[i++], a[j]);
    swap(a[i], a[hi]);
    return i;                                       // pivot's final place
}
void quickSort(vector<int>& a, int lo, int hi) {   // sorts a[lo..hi]
    if (lo >= hi) return;
    int p = partition(a, lo, hi);
    quickSort(a, lo, p - 1);
    quickSort(a, p + 1, hi);
}
```
Partition is O(n) for a range of n. If pivots split roughly in half, there are about log n levels: **average O(n log n)**. If the pivot is always the smallest or largest (a sorted array with "last element" pivot), each level removes just one element: **worst O(n^2)**. It sorts in place with **O(log n)** stack on average (O(n) in the worst case), and it is **not stable**. A random pivot makes the worst case very unlikely.

### 7. Counting sort
For integers in a small range [0, K): count how often each value appears, then write the values out in order. **O(n + K) time, O(K) space**, no comparisons at all. Useless when K is huge (values up to 10^9).

### 8. Sorting in C++
- `std::sort(v.begin(), v.end())`: **introsort**, a quicksort that switches to heapsort if the recursion gets too deep and to insertion sort for small parts. O(n log n) worst case, not stable.
- `std::stable_sort`: merge based, O(n log n), stable.
- Custom order: pass a **comparator** that returns true when `x` must come **before** `y`. This is the lab's people order:
```cpp
sort(people.begin(), people.end(), [](const Person& x, const Person& y) {
    if (x.score != y.score) return x.score > y.score;  // higher score first
    return x.name < y.name;                             // then name A to Z
});
```
The comparator must be a **strict weak ordering**: `comp(x, x)` is always false, and if `comp(x, y)` is true then `comp(y, x)` is false. Never use `<=` or `>=`: with equal elements it breaks these rules, and `std::sort` may loop wrongly or read out of bounds.

### Edge cases
- n = 1: nothing to sort, 0 inversions.
- Already sorted: 0 inversions; merge sort is still O(n log n), quicksort with last-element pivot hits its O(n^2) worst case.
- Reverse sorted: n(n-1)/2 inversions.
- Duplicates (`3 1 3 2 1`): equal values are not inversions (answer 6), so the merge uses strict `<`.
- Negative and large values (|v| up to 10^9): comparisons are fine, but counts need `long long`.
- Equal scores in the people mode: the name decides; two identical people must compare as false both ways.

### Common mistakes
- Comparator with `<=`, or one that is not consistent (says a before b and also b before a).
- Assuming `std::sort` is stable.
- Using `int` for inversion counts.
- Counting equal elements as inversions (`<=` instead of `<` in the merge).
- Computing `mid` as `(lo + hi) / 2` on huge indices (overflow); use `lo + (hi - lo) / 2`.
- Allocating a new temp vector in every merge call (slow); allocate once.
- Forgetting to copy `tmp` back into `a`.

### Cheat sheet
```text
merge:        take a[j] if a[j] < a[i] (strict), else a[i]; copy leftovers; copy tmp back   O(n)
merge sort:   O(n log n) always, O(n) extra, stable          inversions: += mid - i on a right take
quicksort:    partition O(n); avg O(n log n), worst O(n^2), in place, not stable
lomuto:       i = lo; for j in [lo, hi): if a[j] < pivot: swap(a[i++], a[j]); swap(a[i], a[hi])
insertion:    O(n^2), O(n) if nearly sorted, stable          counting sort: O(n + K)
std::sort:    introsort, O(n log n) worst, not stable        std::stable_sort: stable
comparator:   true iff x goes strictly BEFORE y; never <= or >=
```

## Do it
Lab "Merge sort by hand": implement merge sort yourself (no `std::sort` in that part) and count inversions while merging. Then write a comparator for `people` mode: score descending, then name ascending.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz in quiz.yaml. Aim for 6/7 before moving on.

## Interview angle
- Know the table: merge O(n log n) always and stable; quick average O(n log n), worst O(n^2), in-place; std::sort is introsort.
- "Sort first" is often the first step of a solution: say the O(n log n) cost out loud.
- Custom comparators are a common source of bugs in live coding. Say "strict weak ordering, never <=".
- Count inversions and "merge k sorted lists" are classic follow-ups that test the merge step.
- AI-pair: check comparators and merge indices first. See interview.md.
