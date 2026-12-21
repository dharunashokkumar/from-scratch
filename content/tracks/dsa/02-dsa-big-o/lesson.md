---
id: dsa-big-o
title: "Big-O: how fast is fast enough"
track: dsa
level: 0
minutes: 30
prerequisites: [dsa-memory]
skills: [big-o, complexity-analysis, constraints-reading]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
An API endpoint that is O(n^2) works fine with 100 rows in testing and times out with 100,000 rows in production. Online assessments (OAs) give you input limits and a time limit of about 1 to 2 seconds; reading those limits tells you which algorithm you need before you write a line of code.

## Picture
![diagram](diagram.d2)
On the left, three loop shapes and the growth each one gives. On the right, how many steps each growth needs at n = 1000, and whether that fits in about one second.

## 💡 Understand it simply

**🏠 Real-life picture**
A teacher has a class of n students and a few jobs to do before the bell rings. The teacher can do about 10^8 small actions before the bell (that is the one-second time limit of an online test). Big-O asks one question: when the class gets bigger, how much more work does each job need?

- Opening locker number 17 directly: one action, whatever the class size. That is **O(1)**.
- Roll call, one name per student: a class of 60 takes 60 calls, a class of 600 takes 600. That is **O(n)**.
- Catching copying in an exam: compare every answer sheet with every other sheet. 60 students give 1,770 comparisons; 600 give 179,700. That is **O(n^2)**.
- Finding roll number 437 in a sorted register: open the middle page, throw away the wrong half, repeat. 1000 pages need only about 10 openings. That is **O(log n)**.
- Sorting the answer sheets by roll number with a smart method (merge sort, later in this track): **O(n log n)**.
- Trying every possible team you could pick from the class: each student is in or out, so 2^n teams. That is **O(2^n)**.

- n = the number of students (the input size)
- basic step = one action of the teacher (call one name, compare two sheets, read one value)
- step count = the total number of actions for the whole job
- Big-O = the shape of the growth when n grows (keep the biggest term, drop the constant)
- constant factor = how fast this teacher talks (a faster teacher does not change the shape)
- worst case = the student you search for is absent, so you check everyone
- 10^8 per second = how much the teacher can do before the bell
- space = the extra sheets of paper the teacher needs (not counting the students' own sheets)
- amortized = buying a cupboard twice as big only when the old one is full: rare big jobs, cheap on average

The growth shapes, slowest growing first:

```
GROWTH       PLAIN MEANING                         n = 1000 NEEDS    FITS n UP TO (about 1 second)
O(1)         same work for any n                   1                 anything
O(log n)     halve the problem each step           ~10               anything, even 10^18
O(n)         touch each item once                  1,000             10^7 to 10^8
O(n log n)   sort, then a pass                     ~10,000           10^5 to 10^6
O(n^2)       every pair                            1,000,000         about 5,000
O(n^3)       every triple                          10^9              about 500
O(2^n)       every subset                          way too many      about 20
```

**🎬 What the program does, step by step**

Trace 1: count the checks of the pair loop on a class of n = 5.

```
long long checks = 0;
for (int i = 0; i < n; i++)
    for (int j = i + 1; j < n; j++)
        checks++;                    // one comparison of sheet i with sheet j

ROUND          j TAKES THE VALUES      CHECKS THIS ROUND   CHECKS SO FAR
i = 0          1, 2, 3, 4 (j=5 stops)  4                   4
i = 1          2, 3, 4    (j=5 stops)  3                   7
i = 2          3, 4       (j=5 stops)  2                   9
i = 3          4          (j=5 stops)  1                   10
i = 4          none       (j=5 stops)  0                   10
i = 5          5 < 5 is false          -> outer loop stops, checks = 10 = 5 * 4 / 2
```

The rounds give 4 + 3 + 2 + 1 + 0 = n(n-1)/2. For n = 1000 that is 499,500 checks; for n = 10^5 it is about 5 * 10^9: far too slow for one second. That is O(n^2).

Trace 2: the halving loop on n = 40.

```
int steps = 0;
for (int k = n; k > 1; k /= 2) steps++;

ROUND        k BEFORE   k > 1 ?   steps AFTER   k AFTER k /= 2
round 1      40         yes       1             20
round 2      20         yes       2             10
round 3      10         yes       3             5
round 4      5          yes       4             2      (5 / 2 = 2, integer division)
round 5      2          yes       5             1
round 6      1          no        -> loop stops, steps = 5
```

log2(40) is about 5.3, and the loop ran 5 times. Doubling n to 80 adds only ONE more round. That is O(log n).

Trace 3: the lab's fast pair counter, `countPairsFast`, on a = [1, 5, 7, -1, 5] with k = 6.

```
long long ans = 0;  unordered_map<long long, long long> seen;
for (long long x : a) {
    auto it = seen.find(k - x);
    if (it != seen.end()) ans += it->second;
    seen[x]++;
}

ROUND   x    NEED k - x   seen BEFORE               FOUND   ans   seen AFTER
1       1    5            {}                        0       0     {1:1}
2       5    1            {1:1}                     1       1     {1:1, 5:1}
3       7    -1           {1:1, 5:1}                0       1     {1:1, 5:1, 7:1}
4       -1   7            {1:1, 5:1, 7:1}           1       2     {1:1, 5:1, 7:1, -1:1}
5       5    1            {1:1, 5:1, 7:1, -1:1}     1       3     {1:1, 5:2, 7:1, -1:1}
end     no more values    -> loop stops, answer 3: pairs (1,5), (7,-1), (1,5 at index 4)
```

Five rounds for five values: O(n) average time, O(n) extra space for the map.

What if you write `seen[x]++` BEFORE looking up `k - x`? With x = 3 and k = 6, the value pairs with itself, and four 2s with k = 4 give 10 instead of 6 (each element is counted as its own partner).
What if you keep `checks` or `ans` in an `int`? With n = 10^5 equal values the answer is 4,999,950,000, which is past the int limit of about 2.1 * 10^9, so you print a wrong negative number.

## Learn
We build Big-O from zero: what we count, how we simplify it, and how to use it to pick an algorithm before writing any code.

**Step 1. The problem: "is my code fast enough?"**
You cannot answer with seconds: the same code runs at different speeds on a laptop, a test server and the OA judge. So we count **basic steps** (a comparison, an addition, reading `a[i]`, one hash map lookup) as a function of the **input size** n (the number of elements, characters, rows). Then we ask how that count grows when n grows.

**Step 2. Count the steps of a loop.**
1. A loop that runs n times and does a fixed amount of work each round does about c * n steps, for some small constant c.
2. A loop inside a loop multiplies the counts.
3. A loop that halves its counter each round runs about log2(n) times.

```cpp
for (int i = 0; i < n; i++) sum += a[i];          // O(n)
for (int i = 0; i < n; i++)
    for (int j = i + 1; j < n; j++) check(i, j);   // O(n^2): n*(n-1)/2 pairs
for (int k = n; k > 1; k /= 2) steps++;           // O(log n): halves each time
```

For the pair loop the exact count is (n-1) + (n-2) + ... + 1 + 0 = n(n-1)/2. For n = 5 that is 10; for n = 1000 it is 499,500.

**Step 3. Simplify to Big-O.**
**Big-O** describes how the step count grows as n grows, keeping only the biggest term and dropping constant factors. `3n^2 + 5n + 20` is O(n^2):

1. Drop the smaller terms: at n = 1000, 3n^2 is 3,000,000 while 5n + 20 is only 5,020.
2. Drop the constant 3: it depends on the machine and the compiler anyway.
3. What is left, n^2, is the **growth rate**.

Formally, f(n) is O(g(n)) when f(n) <= c * g(n) for some constant c and all large enough n. In interviews you just need the "keep the biggest term" rule. Logs: the base does not matter (log2 n and log10 n differ by a constant factor), so we write O(log n).

| Growth | n = 10 | n = 1000 | n = 10^5 | n = 10^6 |
|---|---|---|---|---|
| O(1) | 1 | 1 | 1 | 1 |
| O(log n) | ~3 | ~10 | ~17 | ~20 |
| O(n) | 10 | 1000 | 10^5 | 10^6 |
| O(n log n) | ~33 | ~10^4 | ~1.7 * 10^6 | ~2 * 10^7 |
| O(n^2) | 100 | 10^6 | 10^10 | 10^12 |
| O(2^n) | 1024 | huge | huge | huge |

**Step 4. Read the constraints first (the rule of thumb).**
A C++ program does roughly **10^8 simple operations per second**. Before coding, plug the largest n from the problem into your complexity and compare with 10^8.

| Constraint on n | Usually fine | Example |
|---|---|---|
| n <= 20 | O(2^n), O(2^n * n) | try every subset |
| n <= 500 | O(n^3) | triple loop |
| n <= 5000 | O(n^2) | all pairs |
| n <= 10^5 to 10^6 | O(n log n) or O(n) | sort, hash map, two pointers |
| n up to 10^18 | O(log n) or O(1) | binary search, formula |

So with n = 10^5, an O(n^2) pair loop needs about 5 * 10^9 steps: too slow. O(n log n) needs about 1.7 * 10^6: fast.

**Step 5. Worked example: count pairs with sum k (the lab).**
Problem: count pairs i < j with a[i] + a[j] == k.

1. **Naive way.** Two nested loops, j starting at i + 1, check every pair. Exactly n(n-1)/2 checks: O(n^2) time, O(1) extra space.
2. **Why it breaks.** At n = 10^5 that is about 5 * 10^9 checks, roughly 50 seconds: the judge says "Time Limit Exceeded".
3. **Better idea.** Walk left to right. For the current value x, its partner must be k - x. If we remember how many times each value appeared to the LEFT, then the count of `k - x` seen so far is the number of new pairs ending here.
4. **Code.**

```cpp
long long countPairs(const std::vector<long long>& a, long long k) {
    std::unordered_map<long long, long long> seen;   // value -> times seen so far
    long long ans = 0;
    for (long long x : a) {
        auto it = seen.find(k - x);                   // O(1) average
        if (it != seen.end()) ans += it->second;
        seen[x]++;                                    // record x AFTER the lookup
    }
    return ans;
}
```

5. **Dry run.** a = [1, 5, 7, -1, 5], k = 6. Answers found: at 5 (partner 1), at -1 (partner 7), at the second 5 (partner 1). Total 3. The trace above shows every round.
6. **Cost.** O(n) average time (n lookups and n inserts, each O(1) on average), O(n) extra space for the map. We traded memory for time, a very common trade.

Using `seen.find` instead of `seen[k - x]` avoids inserting a zero entry for every missing partner (that would still be correct, just wasteful).

**Step 6. Best, average, worst case.**
Linear search for x: best case O(1) (x is first), worst case O(n) (x is last or missing). Interviews mean **worst case** unless they say otherwise. A hash map lookup is O(1) **on average** but O(n) in the worst case (when many keys land in the same bucket). Say "O(n) average" for the pair counter above.

**Step 7. Amortized cost.**
`vector::push_back` sometimes copies all n elements (when it grows), but growth doubles the capacity, so copies happen rarely. Over n pushes the total work is under 3n, so each push is **amortized O(1)**: cheap on average over a long sequence, even if one push is slow. Example: 1000 pushes into an empty vector with doubling (1, 2, 4, ..., 512) copy 1 + 2 + 4 + ... + 512 = 1023 elements in total, about one copy per push.

**Step 8. Space complexity.**
Extra memory used, not counting the input. Building a copy of the array is O(n) space. A hash map of n keys is O(n). Recursion uses stack space too: a recursion that goes n levels deep uses O(n) stack, even if it allocates nothing.

**Step 9. Adding vs multiplying.**
Two loops one after the other: O(n) + O(n) = O(n). A loop inside a loop: O(n) * O(n) = O(n^2). Sorting then scanning: O(n log n) + O(n) = O(n log n). Two different inputs keep two letters: merging lists of sizes n and m is O(n + m), a loop over n with an inner loop over m is O(n * m).

**Edge cases and what happens**
- n = 0: the loops do not run; the pair count is 0. Complexity talk is about large n, but the code must still return the right answer for 0.
- n = 1: no pair exists, the answer is 0 (j would start at 1 and stop at once).
- Duplicates: four 2s with k = 4 give 6 pairs (every i < j), so the map stores counts, not just "seen or not".
- Negatives and zero: k - x still works (x = -3, k = 0 needs 3).
- Overflow: values near 1.5 * 10^9 make `a[i] + a[j]` overflow an int, and the pair count can reach about 5 * 10^9. Use `long long` for values, k and the answer.

**Common mistakes**
- Calling something O(1) that hides a loop: `s.substr`, `v.erase(v.begin())`, `find` on a vector are all O(n).
- Forgetting the cost of sorting: sort is O(n log n), not O(n).
- Saying "O(2n)": drop constants, it is O(n).
- Ignoring recursion stack space.
- Using `int` for counts that can reach n^2 / 2; with n = 10^5 that is 5 * 10^9, which overflows. Use `long long`.
- Saying "O(1)" for a hash map without "average".
- Inserting x into `seen` before looking up `k - x`: then x pairs with itself.

**Cheat sheet**

```
single loop over n                 O(n)
loop in loop (all pairs)           O(n^2)      n(n-1)/2 checks
halve each round                   O(log n)    about log2(n) rounds
sort                               O(n log n)
hash map find / insert             O(1) average, O(n) worst
vector push_back                   amortized O(1)
sequential parts: add, keep biggest     nested parts: multiply
about 10^8 simple steps per second
n <= 20: 2^n | n <= 500: n^3 | n <= 5000: n^2 | n <= 10^6: n log n | huge n: log n
```

## Do it
Lab: **Make it fast**. Count pairs i < j with a[i] + a[j] == k. Step 1: write the O(n^2) version `countPairsSlow` to understand the problem. Step 2: write `countPairsFast` in O(n) average with a hash map (or O(n log n) with sorting). `main` prints the fast one.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz. Aim for 6/7 before moving on.

## Interview angle
- Every coding round ends with "what is the time and space complexity?" Say both, and say "average" or "amortized" when it is true.
- Interviewers listen for you reading the constraints first: "n is 10^5, so O(n^2) is too slow, I need O(n log n)".
- Brute force first, then optimise, is a good pattern if you say the brute force complexity out loud.
- In AI-pair rounds, AI code often hides an O(n) call inside a loop; you are scored on catching it.
- See interview.md for model answers.
