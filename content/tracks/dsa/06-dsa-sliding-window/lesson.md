---
id: dsa-sliding-window
title: Sliding window
track: dsa
level: 1
minutes: 35
prerequisites: [dsa-two-pointers]
skills: [fixed-window, variable-window, window-sum, longest-substring]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Sliding windows are how you answer "what happened in the last k items?" without redoing the work each time: a moving average of request latency, the error rate over the last 5 minutes, a rate limiter that counts requests in the last second. In interviews it is one of the most common patterns for array and string problems, and it turns an O(n^2) or O(n*k) brute force into O(n).

## Picture
![diagram](diagram.d2)
Look at how the window [l..r] moves one step: one value leaves on the left (subtract it), one value enters on the right (add it). The middle is never re-added.

![variable window on abcabcbb](diagram-variable.d2)
The second picture shows a window that grows and shrinks on the string "abcabcbb" while a `seen` set remembers which characters are inside.

## 💡 Understand it simply

**🏠 Real-life picture**
Think of a long street market. The stalls stand in one row, numbered 0, 1, 2, 3 and so on, and each stall gives you one item of a known weight. You walk down the street with one cloth bag. You only ever put in the item from the stall you are standing at now (the right end), and you only ever throw out the item you picked up first (the left end, the oldest one). You never empty the whole bag and start again. That bag is the sliding window.

Two kinds of rules can be given to you at home:
- "The bag holds exactly 3 items." At every new stall, one item goes in and the oldest item comes out. The weighing scale on the bag simply goes up by the new weight and down by the old weight; you never weigh all three again. This is the **fixed window**.
- "No two items of the same kind in the bag." When you pick up a second tomato, you keep throwing out the oldest items, one by one, until the old tomato is gone. Then the bag is fine again. This is the **variable window**.

- `v` or `s` = the row of stalls (position 0, 1, 2, ... in the array or string)
- window `[l..r]` = what is inside the bag right now (a block of neighbouring positions)
- `r` = the stall you are standing at (moves forward one step every round, never back)
- `l` = the stall the oldest item in the bag came from (also only moves forward)
- `r - l + 1` = how many items are in the bag (the window length)
- `sum` = the reading on the bag's scale (updated with one plus and one minus, never recounted)
- `seen` = the list of item kinds inside the bag (to notice a repeat at once)
- `best` = the best bag you have had so far (heaviest, or with the most items)
- slide = put in `v[r]` on the right and throw out `v[l]` (or `v[r-k]`) on the left

The kinds of windows, and what each costs:

```
kind                    how l and r move                         time      typical question
fixed size k            r +1 and l +1 every round (k wide)       O(n)      max sum of k in a row
grow, shrink on repeat  r +1; l moves right until valid again    O(n)      longest, no repeats
shrink while valid      r +1; l moves right while rule holds     O(n)      shortest sum >= target
brute force             rebuild every window from zero           O(n*k)    only to check answers
negatives in the array  shrink rule breaks: prefix sums + map    O(n) avg  count sum = k
```

**🎬 What the program does, step by step**

Fixed window: largest sum of k = 3 neighbours in `v = [2, 1, 5, 1, 3, 2]` (index 0..5, n = 6).

```
code                                 state after it
long long sum = 0;                   sum = 0
for (i = 0; i < k; i++) sum += v[i]  build the first window [0..2]
   round i = 0: add v[0] = 2         sum = 2
   round i = 1: add v[1] = 1         sum = 3
   round i = 2: add v[2] = 5         sum = 8      window [0..2] = 2 1 5
   round i = 3: i == k -> loop stops
long long best = sum;                best = 8
for (r = k; r < n; r++)              sum += v[r] - v[r-k]; best = max(best, sum)
   round r = 3: in v[3]=1, out v[0]=2   sum = 7   window [1..3] = 1 5 1   best = 8
   round r = 4: in v[4]=3, out v[1]=1   sum = 9   window [2..4] = 5 1 3   best = 9
   round r = 5: in v[5]=2, out v[2]=5   sum = 6   window [3..5] = 1 3 2   best = 9
   round r = 6: r == n -> loop stops
return best;                         9   (the lab sample "max_k 3 6 2 1 5 1 3 2" prints 9)
```

Variable window: longest substring with no repeated letter in `s = "abcabcbb"` (index 0..7), using a `seen` set.
A set has no order; the letters are listed here in window order so you can follow them.

```
start: l = 0, best = 0, seen = {}
each round: while s[r] is in seen { remove s[l]; l++ }   then add s[r], best = max(best, r - l + 1)

round r = 0 'a': not in seen              l = 0  window "a"    seen {a}      len 1  best 1
round r = 1 'b': not in seen              l = 0  window "ab"   seen {a,b}    len 2  best 2
round r = 2 'c': not in seen              l = 0  window "abc"  seen {a,b,c}  len 3  best 3
round r = 3 'a': in seen -> remove s[0]='a', l = 1, seen {b,c}
                 'a' not in seen now -> shrinking stops
                                          l = 1  window "bca"  seen {b,c,a}  len 3  best 3
round r = 4 'b': in seen -> remove s[1]='b', l = 2, shrinking stops
                                          l = 2  window "cab"  seen {c,a,b}  len 3  best 3
round r = 5 'c': in seen -> remove s[2]='c', l = 3, shrinking stops
                                          l = 3  window "abc"  seen {a,b,c}  len 3  best 3
round r = 6 'b': in seen -> remove s[3]='a', l = 4, seen {b,c}   'b' still there
                            remove s[4]='b', l = 5, seen {c}     'b' gone, shrinking stops
                                          l = 5  window "cb"   seen {c,b}    len 2  best 3
round r = 7 'b': in seen -> remove s[5]='c', l = 6, seen {b}     'b' still there
                            remove s[6]='b', l = 7, seen {}      shrinking stops
                                          l = 7  window "b"    seen {b}      len 1  best 3
round r = 8: r == n -> loop stops         answer 3 ("abc")
```

What if you forget the minus? Without `- v[r-k]`, the sum only grows: at r = 5 it reads 2+1+5+1+3+2 = 14, the weight of the whole street, not of 3 items, and the answer 14 is wrong (the real answer is 9).
What if you jump `l` without checking? In the `last[]` version, writing `l = last[c] + 1` without `if (last[c] >= l)` breaks "abba": at the final 'a' (last seen at 0) `l` goes back from 2 to 1, the window becomes "bba" with two b's, and you report 3 instead of 2.

## Learn
A **window** is a block of neighbouring positions `[l..r]` in an array or string. `l` is the left index and `r` is the right index, both **inclusive** (both ends are part of the window), so the window holds `r - l + 1` values. A block of neighbouring values is also called a **subarray** (for arrays) or a **substring** (for strings). Sliding window means: instead of looking at every block from scratch, we move the block one step and update a small summary of it (a sum, a count, a set).

### 1. The problem
Shop sales for 6 days are `v = [2, 1, 5, 1, 3, 2]`. Question: what is the best total over any 3 days in a row (k = 3)? The 3-day blocks are `[0..2]`, `[1..3]`, `[2..4]`, `[3..5]`, so there are `n - k + 1 = 4` windows. Their sums are 8, 7, 9, 6. The answer is 9.

### 2. The naive way, and why it is slow
Try every start, and add up its k values again:
```cpp
long long best = LLONG_MIN;
for (int start = 0; start + k <= n; start++) {
    long long sum = 0;
    for (int i = start; i < start + k; i++) sum += v[i];   // k additions
    best = max(best, sum);
}
```
That is `(n - k + 1) * k` additions: O(n*k) time. With n = 100000 and k = 50000 it is about 2.5 * 10^9 additions, far too slow for a 1 to 2 second limit.

### 3. The better idea: reuse the last window
Window `[0..2]` is `2 1 5` and window `[1..3]` is `1 5 1`. They share `1 5`. Moving one step right changes only two values: `v[r]` **enters** on the right and `v[r - k]` **leaves** on the left. So:
1. Sum the first k values once. That is window `[0..k-1]`.
2. For `r = k` up to `n - 1`: `sum += v[r] - v[r - k]`. Now `sum` is the sum of `[r-k+1..r]`.
3. After each step, keep the best sum seen.

```cpp
// lab rule: if k < 1 or k > n there is no window, return NO_WINDOW
long long sum = 0;
for (int i = 0; i < k; i++) sum += v[i];
long long best = sum;                 // start at a real window, not at 0
for (int r = k; r < n; r++) {
    sum += v[r] - v[r - k];           // one in, one out
    best = max(best, sum);
}
```
Cost: each value is added once and subtracted at most once, so **O(n) time** and **O(1) extra space** (two variables). The best average is `best / k`, divided once at the end.

### 4. Variable window: longest substring with no repeats
Now the window has no fixed size. The rule is "no letter twice inside the window". `r` grows the window every round. When the new letter breaks the rule, `l` shrinks the window from the left until the rule holds again.

Version A, with a set (this is the trace above):
```cpp
unordered_set<char> seen;             // letters inside the window
int l = 0, best = 0;
for (int r = 0; r < (int)s.size(); r++) {
    while (seen.count(s[r])) {        // repeat: shrink from the left
        seen.erase(s[l]);
        l++;
    }
    seen.insert(s[r]);                // grow on the right
    best = max(best, r - l + 1);
}
```

Version B, jump `l` in one step. Keep `last[c]`, the last index where letter `c` appeared (-1 if never):
```cpp
int last[256]; fill(last, last + 256, -1);
int l = 0, best = 0;
for (int r = 0; r < (int)s.size(); r++) {
    unsigned char c = s[r];           // unsigned: index 0..255, never negative
    if (last[c] >= l) l = last[c] + 1;   // repeat inside the window: jump past it
    last[c] = r;
    best = max(best, r - l + 1);
}
```
The check `last[c] >= l` matters: an old position that is already left of the window must not pull `l` backwards ("abba"). Cost: both versions are **O(n) time**. Version A does O(1) average set work per step; version B uses a fixed **O(256)** array, which counts as O(1) space for ASCII.

### 5. Shrink while valid: smallest subarray with sum >= target
All numbers are positive. Grow with `r`. As soon as the sum reaches the target, the window is valid: record its length, then remove from the left to look for a shorter one, and keep removing while it is still valid.
```cpp
long long sum = 0; int l = 0, best = INT_MAX;
for (int r = 0; r < n; r++) {
    sum += v[r];
    while (sum >= target) {           // valid: record, then try shorter
        best = min(best, r - l + 1);
        sum -= v[l++];
    }
}
return best == INT_MAX ? 0 : best;    // 0 means "no subarray reaches target"
```
Dry run, target 7, `v = [2, 3, 1, 2, 4, 3]`:

| r | add | sum | shrink steps | best |
|---|---|---|---|---|
| 0 | 2 | 2 | none | none |
| 1 | 3 | 5 | none | none |
| 2 | 1 | 6 | none | none |
| 3 | 2 | 8 | len 4 recorded, remove 2: sum 6, l = 1 | 4 |
| 4 | 4 | 10 | len 4, remove 3: sum 7, l = 2; len 3, remove 1: sum 6, l = 3 | 3 |
| 5 | 3 | 9 | len 3, remove 2: sum 7, l = 4; len 2, remove 4: sum 3, l = 5 | 2 |

The answer is 2 (`4 3`). Cost: **O(n) time, O(1) space**.

### 6. Why a while inside a for is still O(n)
It looks like two nested loops, which usually means O(n^2). But `r` moves right n times in total, and `l` also only moves right, so across the whole run `l` moves at most n times. Each element **enters the window once and leaves at most once**. Total work is at most about 2n steps: O(n). This "count the total moves, not the moves per round" argument is called **amortized** analysis.

| Problem | Time | Extra space |
|---|---|---|
| Max sum of k consecutive | O(n) | O(1) |
| Longest substring, no repeats | O(n) | O(256) array or O(k) set |
| Smallest subarray sum >= target | O(n) | O(1) |

### 7. When the window fails
Shrinking only works when the rule is **monotonic** (it changes in one direction): adding a value makes the sum bigger, removing one makes it smaller. With **negative numbers** that is false. Removing `-5` from the left makes the sum go up by 5, so "shrink while valid" can stop too early and miss answers. For sums with negatives, use **prefix sums + a hash map** (next lesson).

### Edge cases
- Empty array (n = 0): `max_k` prints `NONE` (no window), `min_len` prints `0`.
- `k > n`: no window of size k exists, return `NO_WINDOW`, which main prints as `NONE`. `k == n`: exactly one window, the whole array.
- All values negative, like `[-1, -2, -3, -4, -5]` with k = 2: the answer is -3. Starting `best` at 0 would wrongly print 0.
- One letter repeated, "aaaa": every round shrinks to a single letter, answer 1.
- "abba": `l` must stay at 2 when the last 'a' arrives (answer 2, not 3).
- Big values: two values of 10^9 sum to 2 * 10^9, more than the `int` maximum 2147483647. Use `long long`.

### Common mistakes
- Recomputing the whole window sum every step: back to O(n*k).
- Off by one: the window length is `r - l + 1`, and the value leaving a size-k window is `v[r - k]`, not `v[r - k + 1]`.
- Starting `best` at 0 when all sums can be negative.
- Moving `l` backwards when the repeated letter is already outside the window ("abba").
- Using `char` directly as an array index: letters above 127 become negative. Cast to `unsigned char`.
- Using the shrinking window on arrays with negative numbers.
- Forgetting the "no answer" case: `k > n`, or no subarray ever reaches the target.

### Cheat sheet
```text
fixed k:       sum first k; for r=k..n-1: sum += v[r]-v[r-k]; best=max  O(n) time, O(1) space
no repeats:    for r: while s[r] in seen: erase s[l++]; insert s[r]   O(n) time, O(alphabet)
  jump form:   if (last[c] >= l) l = last[c]+1; last[c] = r           O(n) time, O(256)
min len >= T:  for r: sum += v[r]; while sum >= T: best=min, sum -= v[l++]   O(n), O(1)
window length: r - l + 1          leaving value (size k): v[r - k]
negatives:     window breaks -> prefix sums + hash map
```

## Do it
Lab "Window drills": implement three functions, one per pattern: max sum of k consecutive, longest substring without repeats, and smallest subarray with sum >= target. The program reads commands, one per line.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 6-question quiz in quiz.yaml. Aim for 5/6 before moving on.

## Interview angle
- Signal words: "consecutive", "contiguous", "substring", "subarray", "last k", "at most / at least".
- Interviewers listen for why it is O(n): say "each element enters and leaves the window once".
- State the window invariant out loud: "the window [l..r] always has no repeated characters".
- Be ready to say when it breaks (negative numbers) and what to use instead (prefix sums + hashing).
- AI-pair rounds: AI often writes the "abba" bug or forgets `k > n`. Test those first.
- See interview.md for practice questions with model answers.
