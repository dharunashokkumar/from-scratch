---
id: dsa-heaps
title: Heaps and priority queues
track: dsa
level: 2
minutes: 45
prerequisites: [dsa-trees, dsa-sorting]
skills: [binary-heap, priority-queue, top-k, heapify]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A heap always hands you the smallest (or largest) item in O(1) and lets you add or remove one in O(log n). Job schedulers, timer wheels, rate limiters, Kubernetes scheduling queues and "top 10 slowest endpoints" dashboards all need exactly that. In interviews, "top k", "k-th largest", "merge k sorted lists" and Dijkstra are heap questions.

## Picture
![diagram](diagram.d2)
The tree on top and the array below are the same heap. There are no pointers: the index formulas tell you where the children and the parent are.

![push and sift up](diagram-push.d2)
Push puts the new value at the end, then swaps it up while it is smaller than its parent.

![pop and sift down](diagram-pop.d2)
Pop removes the root, moves the last value to the root, then swaps it down toward the smaller child.

## 💡 Understand it simply

**🏠 Real-life picture** A min-heap is the emergency ward of a government hospital. Every patient gets a priority number: 1 = most serious, bigger numbers can wait. The beds are numbered 0, 1, 2, 3 ... in one long row, and the ward follows one rule: the patient on bed i must be at least as serious as the patients on beds 2i+1 and 2i+2 (the two beds "under" bed i). Because of that rule, the most serious patient is always on bed 0, so the doctor never searches the ward: the doctor just walks to bed 0.

- heap = the whole ward (the row of beds)
- array index i = the bed number
- a[i] = the priority number of the patient on bed i (smaller = more serious)
- children of i = beds 2i+1 and 2i+2 (the two beds this bed "watches over")
- parent of i = bed (i - 1) / 2, integer division (the bed that watches over this one)
- heap property = every bed is at least as serious as the two beds under it
- top = look at bed 0 (the most serious patient), O(1)
- push + sift up = a new patient takes the next free bed at the end, then swaps upward while more serious than the bed above
- pop + sift down = the doctor takes the bed 0 patient; the patient on the last bed moves to bed 0, then swaps downward with the MORE serious of the two beds below, until no bed below is more serious
- complete tree = beds are filled left to right with no empty bed in the middle, so no pointers are needed

The variants and operations (n = number of values):

```
name / operation     plain meaning                                       cost
min-heap             smallest on top: parent <= children                  -
max-heap             largest on top: parent >= children                   -
top                  read a[0]                                            O(1)
push x               append at the end, sift up                           O(log n)
pop                  take a[0], last -> a[0], pop_back, sift down         O(log n)
build heap           siftDown(i) for i = n/2 - 1 down to 0                O(n)
heap sort            build max-heap, swap root with end, shrink, repeat   O(n log n), O(1) space
top k largest        min-heap of size k, pop when size > k                O(n log k), O(k) space
search any value     no order between siblings: look at all               O(n)
priority_queue<int>  C++ default: MAX-heap                                same costs
pq<int, vector<int>, greater<int>>   min-heap                             same costs
```

**🎬 What the program does, step by step**

Trace 1: six pushes into an empty min-heap: 5, 3, 8, 1, 4, 2. `p = (i - 1) / 2` is the parent index.

```
command   event                                          array a after it
push 5    append at i = 0                                [5]
            round 1: i == 0 (root) -> loop stops         [5]
push 3    append at i = 1                                [5, 3]
            round 1: p = (1-1)/2 = 0, a[1]=3 < a[0]=5 -> swap, i = 0
                                                         [3, 5]
            round 2: i == 0 (root) -> loop stops
push 8    append at i = 2                                [3, 5, 8]
            round 1: p = (2-1)/2 = 0, a[0]=3 <= a[2]=8 -> loop stops
push 1    append at i = 3                                [3, 5, 8, 1]
            round 1: p = (3-1)/2 = 1, a[3]=1 < a[1]=5 -> swap, i = 1
                                                         [3, 1, 8, 5]
            round 2: p = (1-1)/2 = 0, a[1]=1 < a[0]=3 -> swap, i = 0
                                                         [1, 3, 8, 5]
            round 3: i == 0 (root) -> loop stops
push 4    append at i = 4                                [1, 3, 8, 5, 4]
            round 1: p = (4-1)/2 = 1, a[1]=3 <= a[4]=4 -> loop stops
push 2    append at i = 5                                [1, 3, 8, 5, 4, 2]
            round 1: p = (5-1)/2 = 2, a[5]=2 < a[2]=8 -> swap, i = 2
                                                         [1, 3, 2, 5, 4, 8]
            round 2: p = (2-1)/2 = 0, a[0]=1 <= a[2]=2 -> loop stops
```

The final heap as a tree (index in brackets):

```
            1 [0]
          /       \
      3 [1]        2 [2]
      /   \        /
  5 [3]  4 [4]  8 [5]
```

Trace 2: two pops. `l = 2i + 1`, `r = 2i + 2`, `n = a.size()` after the `pop_back`.

```
command   event                                                     array a after it
pop       out = a[0] = 1; a[0] = a.back() = 8; pop_back             [8, 3, 2, 5, 4]   n = 5
            round 1: i=0, l=1 (3), r=2 (2); smaller child is r=2;
                     2 < 8 -> swap, i = 2                           [2, 3, 8, 5, 4]
            round 2: i=2, l=5, r=6; 5 >= n and 6 >= n, no children
                     -> loop stops
          prints 1
pop       out = a[0] = 2; a[0] = a.back() = 4; pop_back             [4, 3, 8, 5]      n = 4
            round 1: i=0, l=1 (3), r=2 (8); smaller child is l=1;
                     3 < 4 -> swap, i = 1                           [3, 4, 8, 5]
            round 2: i=1, l=3 (5), r=4 (4 >= n, no right child);
                     5 is not < 4 -> loop stops
          prints 2
top       a[0]                                                      prints 3
```

Each push or pop did at most 2 swaps: the tree has only 3 levels (about log2(6) + 1).

What if sift down always swaps with the LEFT child instead of the smaller child? In the first pop, 8 swaps with 3 and then with 5, giving `[3, 5, 2, 8, 4]`. The root is 3 but 2 is still in the heap, so the next pop returns 3 instead of 2: wrong answer.
What if you read `a[2*i+1]` without checking `< n`? In round 2 of the first pop, index 5 is past the end (size 5): undefined behaviour, often a garbage value that triggers a wrong swap.
What if `pop` on a one-item heap calls `siftDown(0)` after `pop_back`? The vector is empty, so `a[0]` does not exist. Check `!a.empty()` first.

## Learn
### 1. The problem
A server keeps getting jobs, each with a priority, and must always run the most urgent one next. Options:
- Unsorted vector: push is O(1), but finding the minimum is O(n) every time.
- Sorted vector: the minimum is at the front, but each insert shifts elements: O(n).
- Balanced BST (`std::set`): both O(log n), but it uses pointers, extra memory, and keeps more order than we need.
We only ever need the smallest item. A **heap** keeps just enough order for that, in a plain array: top in O(1), push and pop in O(log n).

### 2. Complete binary tree
Every level is full except maybe the last, and the last level fills from the left. Because there are no gaps, the tree fits in an array with no pointers. Reading the array left to right is reading the tree level by level.

| You are at index i | Index |
|---|---|
| left child | 2i + 1 |
| right child | 2i + 2 |
| parent | (i - 1) / 2 (integer division) |

Check with the trace: the parent of index 5 is (5 - 1) / 2 = 2, and the children of index 1 are 3 and 4. A complete tree with n nodes has height about log2(n), so any root-to-leaf walk is O(log n).

### 3. Heap property
In a min-heap every parent is <= its children, so the smallest value is at `a[0]`. A max-heap is the mirror. Siblings have no order between them, so a heap is not sorted: `[1, 3, 2, 5, 4, 8]` is a valid heap but not a sorted array.

### 4. Top
Return `a[0]`. One line, O(1). On an empty heap there is no answer, so check first (the lab prints `error`).

### 5. Push (sift up)
You write this one in the lab (`siftUp` and `push`).

What it does: adds x and repairs the order along one path.
1. Append x at the end of the array, so x is at index i = size - 1. The tree is still complete, but x may be smaller than its parent.
2. While i > 0 and `a[i] < a[parent(i)]`, swap them and set i = parent.
3. Stop at the root or when the parent is <= x.

```cpp
void siftUp(int i) {
    // while i is not the root:
    //     find the parent index
    //     order already fine? stop
    //     otherwise swap with the parent and continue from there
}
void push(int x) {
    // append, then sift up: from which index?
}
```
Cost: O(log n) time, because each swap moves one level up and there are about log2(n) levels. O(1) extra space (amortized O(1) for `push_back`).

### 6. Pop (sift down)
You write this one in the lab (`siftDown` and `pop`).

What it does: removes the smallest value and repairs the order.
1. If the heap is empty, report an error. Otherwise save `a[0]`.
2. Copy the last value into `a[0]`, then `pop_back()`. The tree is complete again, but the root may be too big.
3. If the heap is not empty, from i = 0: find the smaller child. If it is smaller than `a[i]`, swap and move down to it.
4. Stop when no child is smaller or there is no child.

```cpp
void siftDown(int i) {
    // repeat:
    //     which of i, its left child and its right child holds the smallest value?
    //     (check that a child index is inside the array before you read it)
    //     it is i itself? the order is fine, stop
    //     otherwise swap with that child and continue from there
}
```
Why the SMALLER child: after the swap it becomes the parent of the other child, and only the smaller one is <= the other. The tree has height about log2(n), so both sifts make at most O(log n) swaps. Pop is O(log n) time, O(1) extra space.

### 7. Build a heap in O(n)
Given n values, do not push them one by one (O(n log n)). Copy them into the array, then call `siftDown(i)` for i from n/2 - 1 down to 0 (indices from n/2 up are leaves and are already fine). Most nodes are near the bottom and move only a little, so the total work is O(n).

### 8. Heap sort
Build a max-heap, then repeatedly swap the root with the last item and sift down on a shrinking range. O(n log n) time, O(1) extra space, not stable (equal values can change order).

### 9. std::priority_queue
```cpp
priority_queue<int> maxq;                              // max-heap (default)
priority_queue<int, vector<int>, greater<int>> minq;   // min-heap
auto cmp = [](const Job& x, const Job& y) { return x.cost > y.cost; };
priority_queue<Job, vector<Job>, decltype(cmp)> jobs(cmp);  // cheapest on top
```
Gotcha: the comparator answers "is x LESS important than y?". The top is the most important. So `>` gives a min-heap, which feels backwards. `pq.top()` and `pq.pop()` on an empty queue are undefined behaviour, so check `empty()` first.

### 10. Classic uses
- Top k largest of n values (you write this one in the lab, `topK`): keep a min-heap of size k. Push each value, pop when size exceeds k. O(n log k) time, O(k) space. The top is then the k-th largest. Popping everything gives the k values smallest first, so reverse for descending order (the lab wants descending).
- Merge k sorted lists: heap of (value, which list). Pop the smallest, push the next from that list. O(N log k) for N total items.
- Scheduling: always run the job with the earliest deadline.
- Dijkstra's shortest paths (lesson 19): a min-heap of (distance, node).

### Edge cases
- Empty heap: `top` and `pop` return false (the lab prints `error`), size is 0.
- One item: pop moves the item onto itself, `pop_back` empties the vector, and the `!a.empty()` check skips sift down.
- Duplicates: `<=` in sift up and strict `<` in sift down stop early on ties, which is correct and saves swaps.
- Negative values: nothing special, comparisons work the same.
- k = 0 in top k: the answer is empty. k > n: return all n values.
- Overflow: the heap only compares, never adds, so int values are safe.

**Complexity**

| Operation | Time | Extra space |
|---|---|---|
| top | O(1) | O(1) |
| push, pop | O(log n) | O(1) |
| build heap from n values | O(n) | O(1) in place |
| heap sort | O(n log n) | O(1) |
| top k of n | O(n log k) | O(k) |
| search for an arbitrary value | O(n) | O(1) |

### Common mistakes
- Reading `a[2i+1]` without checking it is < size.
- In sift down, swapping with the left child instead of the smaller child.
- Forgetting the one-item case in pop (after `pop_back` the heap is empty).
- Using a max-heap for "top k largest". You need a min-heap so you can throw away the smallest.
- Writing `<` in a priority_queue comparator and expecting a min-heap.
- Writing parent as `i / 2` (that formula is for 1-based arrays) with 0-based indices.
- Thinking a heap is sorted and printing the array directly instead of popping.

### Cheat sheet
```
0-based:  left = 2i+1   right = 2i+2   parent = (i-1)/2
min-heap: a[parent] <= a[child], smallest at a[0]
top       a[0]                                      O(1)
push      push_back, sift up (swap with parent)     O(log n)
pop       a[0] = back, pop_back, sift down (swap with SMALLER child)   O(log n)
build     siftDown(i) for i = n/2-1 .. 0            O(n)
heapsort  max-heap, swap root to end, shrink        O(n log n), O(1) space
top k     min-heap size k                           O(n log k), O(k)
priority_queue<int> = MAX-heap;  greater<int> = MIN-heap
```

## Do it
Lab: **Min-heap from scratch** (implement-it-yourself). The storage is a `std::vector<int>`, but you write `siftUp`, `siftDown`, `push`, `pop`, `top` and a `topK` that uses your own heap. No `std::priority_queue`.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz. Aim for 6/7 before moving on.

## Interview angle
- "K-th largest element" and "top k frequent" expect the size-k min-heap. Say O(n log k) and why it beats sorting when k is small.
- Know the index formulas cold and be able to write sift down on a whiteboard.
- Be ready for "why is build heap O(n)?" and "is a heap sorted?" (no).
- In C++, show you know the comparator direction of `priority_queue`.
- AI-pair: generated heap code often swaps with the wrong child or uses the wrong comparator. Test with duplicates, negatives and reverse-sorted input.
