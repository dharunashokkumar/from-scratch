---
id: dsa-recursion
title: Recursion and backtracking
track: dsa
level: 1
minutes: 40
prerequisites: [dsa-memory, dsa-big-o]
skills: [recursion, call-stack, backtracking, fast-exponentiation]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Recursion is how you walk anything shaped like a tree: a directory tree (`du`, `find`), JSON or YAML config, a DNS name hierarchy, a dependency graph. Trees, graphs, divide and conquer sorting and dynamic programming in the next lessons all build on it. Backtracking (try a choice, explore, undo it) is the standard tool for "generate all subsets / permutations / combinations" interview problems.

## Picture
![diagram](diagram.d2)
Each call to `fact` gets its own frame on the call stack. Frames are pushed going down until the base case, then values return upward as frames are popped.

![subsets decision tree](diagram-tree.d2)
The decision tree for the subsets of {1, 2, 3}: at each level you decide include or exclude for one element. The 8 leaves are the 8 subsets.

## 💡 Understand it simply

**🏠 Real-life picture**
You sit on the last bench of a long exam hall and want to know your bench number, but the numbers are painted only at the front. You cannot see that far. So you tap the student in front of you: "What is your bench number? I will add 1." That student does not know either, so they write "waiting for the answer, then +1" on a sticky note and tap the student in front of them. This goes on until it reaches bench 1. That student knows the answer straight away: "1". Now the answers travel back: 1, then 2, then 3, and each waiting student reads their sticky note, adds 1, and passes the answer back. That is recursion: the same small question passed to a smaller problem, a student who just knows (the base case), and answers coming back in reverse order.

A second picture for backtracking: packing a tiffin from three dishes (idli, dosa, vada) to list every possible combo. Put idli in, look at the combo, try adding more, then **take idli out** before you try the next dish. If you forget to take it out, every later combo wrongly has idli in it.

- recursive function = the question "what is my bench number?" asked by each student in turn
- recursive call = tapping the student in front (same question, smaller problem)
- base case = the bench-1 student who knows the answer without asking anyone
- stack frame = one student's sticky note (their own `n`, local variables, and what to do with the answer)
- call stack = the line of students all waiting with notes, newest on top
- return = passing the answer back to the student behind you; your note is thrown away (frame popped)
- depth = how many students are waiting at the same time (extra memory used)
- stack overflow = a hall so long that the notes do not fit, or a front bench that is never reached
- choose / explore / un-choose = put a dish in, try all combos with it, take it out again

The kinds of recursion, and what each costs:

```
kind                  calls per level            depth      time          example
linear                1 call on n - 1            O(n)       O(n)          fact(n), sum of a list
tree (2 calls)        2 calls, n - 1 and n - 2   O(n)       O(2^n)        naive fib(n)
halving               1 call on b / 2            O(log b)   O(log b)      fast power a^b
backtracking subsets  loop: choose each next one O(n)       O(2^n * n)    all subsets
backtracking perms    loop over unused items     O(n)       O(n! * n)     all permutations
no reachable base     calls forever              grows      crash         stack overflow
```

**🎬 What the program does, step by step**

`fact(4)` with `if (n <= 1) return 1; return n * fact(n - 1);`. Frames go down until the base case, then values come back up.

```
event                                   call stack (bottom ... top)                     value
main calls fact(4)                      [fact(4) n=4]
fact(4): 4 <= 1? no -> call fact(3)     [fact(4) waits] [fact(3) n=3]
fact(3): 3 <= 1? no -> call fact(2)     [fact(4) w] [fact(3) waits] [fact(2) n=2]
fact(2): 2 <= 1? no -> call fact(1)     [fact(4) w] [fact(3) w] [fact(2) w] [fact(1) n=1]   depth 4
fact(1): 1 <= 1 yes -> base case, stop going down, return 1
                                        [fact(4) w] [fact(3) w] [fact(2) w]             1
fact(2) resumes: 2 * 1 = 2, return      [fact(4) w] [fact(3) w]                         2
fact(3) resumes: 3 * 2 = 6, return      [fact(4) w]                                     6
fact(4) resumes: 4 * 6 = 24, return     [] (empty, back in main)                        24
```

Subsets of `v = [1, 2, 3]` with choose, explore, un-choose. Indent = depth of the call.

```
event                                         path        out (recorded so far)
call(start=0): record path                    {}          {}
  i=0: push 1                                 {1}
  call(start=1): record                       {1}         {} {1}
    i=1: push 2                               {1,2}
    call(start=2): record                     {1,2}       {} {1} {1,2}
      i=2: push 3                             {1,2,3}
      call(start=3): record                   {1,2,3}     ... {1,2,3}
        i=3 == n -> loop stops, return
      pop 3                                   {1,2}
      i=3 == n -> loop stops, return
    pop 2                                     {1}
    i=2: push 3                               {1,3}
    call(start=3): record                     {1,3}       ... {1,3}
      i=3 == n -> loop stops, return
    pop 3                                     {1}
    i=3 == n -> loop stops, return
  pop 1                                       {}
  i=1: push 2                                 {2}
  call(start=2): record                       {2}         ... {2}
    i=2: push 3                               {2,3}
    call(start=3): record                     {2,3}       ... {2,3}
      i=3 == n -> loop stops, return
    pop 3                                     {2}
    i=3 == n -> loop stops, return
  pop 2                                       {}
  i=2: push 3                                 {3}
  call(start=3): record                       {3}         ... {3}
    i=3 == n -> loop stops, return
  pop 3                                       {}
  i=3 == n -> loop stops, return to main      out = {} {1} {1,2} {1,2,3} {1,3} {2} {2,3} {3}
```

What if you forget `path.pop_back()`? The 3 pushed for {1,2,3} never leaves, so the output becomes {} {1} {1,2} {1,2,3} {1,2,3,3} {1,2,3,3,2} ... instead of {1,3}, {2} and so on.
What if the base case is never reached? `fact(0)` with a base case `if (n == 1)` calls fact(-1), fact(-2), ... until the stack is full and the program crashes (a segmentation fault).

## Learn
### 1. The problem
Some problems contain a smaller copy of themselves. 4! (four factorial) = 4 * 3 * 2 * 1, which is just 4 * 3!. A folder contains files and smaller folders, which contain files and smaller folders. Listing every subset of {1, 2, 3} means: subsets that use 1, plus subsets that do not use 1, and each of those is a smaller subset problem. Writing such things with plain loops gets messy. A function that calls itself matches the shape of the problem.

### 2. The two parts of every recursive function
A **recursive function** is a function that calls itself on a smaller input. It needs:
1. **Base case**: an input small enough to answer directly, with no further call. This is where the calls stop.
2. **Recursive case**: make the problem smaller, call yourself, combine the answer.
```cpp
long long fact(int n) {
    if (n <= 1) return 1;        // base case
    return n * fact(n - 1);      // smaller case, then combine
}
```
Check two things every time: every call moves toward the base case, and the base case covers every possible smallest input (here 0 and 1, which is why `n <= 1` and not `n == 1`).

### 3. The call stack
The **call stack** is a region of memory where every running function call gets a **frame**: its parameters, its local variables and the place to return to. A call **pushes** a frame on top; a return **pops** it. The trace above shows `fact(4)` with 4 frames at its deepest point.

Cost of `fact(n)`: n calls of O(1) work each, so **O(n) time**, and n frames alive at once, so **O(n) extra space**, even though you allocated nothing yourself. The stack is small: often 8 MB on Linux, about 1 MB on Windows. Recursion that is too deep (say 10^6 levels) or never reaches its base case crashes with a **stack overflow**.

### 4. Recursion trees and why naive fib is slow
```cpp
long long fib(int n) { return n < 2 ? n : fib(n - 1) + fib(n - 2); }
```
Draw each call as a node with its calls as children. `fib(5)` calls `fib(4)` and `fib(3)`; `fib(4)` calls `fib(3)` again; `fib(3)` is computed twice, `fib(2)` three times. The tree has about 2^n nodes, so time is **O(2^n)**. The depth is only n, so stack space is **O(n)**. Saving answers you already computed (memoization) makes it O(n); that is in the DP lesson.

### 5. Halving: fast power
You write this one in the lab (`power`). Here is the plan, not the code.

Problem: compute a^b mod m with b up to 10^18. A loop that multiplies b times is far too slow. Idea:
1. If b is even, a^b = (a^(b/2))^2.
2. If b is odd, a^b = (a^(b/2))^2 * a (b/2 rounds down).
3. Base case: a^0 = 1, written `1 % m` so that m = 1 gives 0.
```cpp
long long power(long long a, long long b, long long m) {
    // 1. base case: what is a^0, also when m = 1?
    // 2. solve the half problem ONCE and keep it in a variable
    // 3. square it with mulmod; if b is odd, multiply by a (mod m) once more
}
```
Dry run, 2^10 mod 1000: the calls go down b = 10, 5, 2, 1, 0. Coming back up: b = 0 gives 1; b = 1: 1 * 1 * 2 = 2; b = 2: 2 * 2 = 4; b = 5: 4 * 4 * 2 = 32; b = 10: 32 * 32 = 1024, mod 1000 = 24.
Each call halves b, so there are about log2(b) + 1 calls: **O(log b) time and O(log b) stack**. For b = 10^18 that is about 61 calls. Calling `power(a, b / 2, m)` twice instead of saving `half` makes the time O(b). Multiply with `__int128` because two values below 10^18 can multiply to 10^36, far beyond `long long` (about 9.2 * 10^18). The lab gives you `mulmod` for this.

### 6. Recursion or loop?
Every recursion can be written as a loop, using your own stack if needed. A loop avoids stack overflow and the small cost of each call. Recursion is clearer for trees, divide and conquer (merge sort, next lesson) and backtracking. Rule of thumb: if the depth can reach about 10^5 or more, use a loop.

### 7. Backtracking: choose, explore, un-choose
**Backtracking** builds answers one choice at a time, explores everything that follows from that choice, then undoes it to try the next one. Template:
1. Record or check the current partial answer (`path`).
2. For each possible next choice: **choose** (push it), **explore** (recurse), **un-choose** (pop it).

A full example on a different problem: every result of n coin flips, H or T.
```cpp
void flips(int n, string& path, vector<string>& out) {
    if ((int)path.size() == n) { out.push_back(path); return; }   // n flips made: record
    for (char side : {'H', 'T'}) {
        path.push_back(side);      // choose
        flips(n, path, out);       // explore
        path.pop_back();           // un-choose
    }
}
```
For n = 2 it gives HH, HT, TH, TT. Every backtracking function has this shape. Three questions change: when do I record, which choices are allowed now, and what must I undo?

**All subsets** (the trace above). You write this one in the lab (`subsetsRec`):
```cpp
void subsetsRec(const vector<long long>& v, int start, vector<long long>& path,
                vector<vector<long long>>& out) {
    // 1. record: every call is one subset, so record path before the loop
    // 2. for each index from start to the end: choose, explore, un-choose
    //    think: which start does the next call get, so no element is used twice?
}
```
`start` makes sure each element is used once and in increasing order, so {2,1} is never made after {1,2}. There are 2^n subsets and copying each costs up to n, so **O(2^n * n) time**; the depth is at most n, so **O(n) extra space** besides the output.

**All permutations**. You write this one in the lab (`permsRec`). The order matters, so at each depth try every element not used yet. A `used[]` array marks which ones are in `path`:
```cpp
void permsRec(const vector<long long>& v, vector<bool>& used, vector<long long>& path,
              vector<vector<long long>>& out) {
    // 1. record only when path is complete, then return
    // 2. try every index that is not used yet: choose, explore, un-choose
    //    think: choosing changes TWO things here, so un-choosing must undo both
}
```
There are n! permutations: **O(n! * n) time**, O(n) extra space. With sorted input and indices tried in increasing order, they come out in lexicographic (dictionary) order, which is what the lab prints.

| Algorithm | Time | Extra space (besides output) |
|---|---|---|
| fact(n) | O(n) | O(n) stack |
| naive fib(n) | O(2^n) | O(n) stack |
| fast power | O(log b) | O(log b) stack |
| all subsets of n | O(2^n * n) | O(n) |
| all permutations of n | O(n! * n) | O(n) |

### Edge cases
- `power(a, 0, m)`: returns `1 % m`, so 0^0 is 1, and any value with m = 1 is 0.
- `a` bigger than m: reduce with `a % m` before multiplying.
- Empty input (n = 0): subsets gives exactly one subset, `{}`; permutations gives one arrangement, `{}`.
- One element: subsets `{}` and `{x}`; permutations just `{x}`.
- Growth: n = 10 gives 1024 subsets; n = 7 gives 5040 permutations. n = 20 would already be over a million subsets.

### Common mistakes
- No base case, or one the input never reaches (`n == 1` when n can be 0 or negative).
- Forgetting to un-choose (`pop_back`, `used[i] = false`), so later branches see stale state.
- Passing big vectors by value at every call: each copy costs O(n). Pass by reference.
- Calling the smaller problem twice when once is enough (fast power becomes O(b)).
- Overflow in `half * half % m`: use `__int128` (the lab's `mulmod`).
- Returning `1` instead of `1 % m` when b = 0 and m = 1.

### Cheat sheet
```text
shape:        if (base) return answer;  smaller = f(smaller input);  return combine;
fact(n):      O(n) time, O(n) stack           naive fib: O(2^n) time, O(n) stack
power(a,b,m): half = power(a, b/2, m) ONCE; square; * a if b odd   O(log b)
backtrack:    record/check; for choice: push; recurse; pop   (choose, explore, un-choose)
subsets:      recurse with i + 1           2^n results, O(2^n * n)
permutations: used[] array, base at size n n! results,  O(n! * n)
deep input (~10^5+ levels): use a loop or your own stack
```

## Do it
Lab "Recursion drills": implement fast power recursively, then generate all subsets and all permutations with backtracking. This is an implement-it-yourself drill: no `std::next_permutation`.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz. Aim for 6/7 before moving on.

## Interview angle
- Say the base case and the "smaller case" first, then code. Interviewers listen for this structure.
- Always give both time and stack depth. "O(2^n) time, O(n) stack" is the expected answer for naive fib.
- For backtracking, name the template: choose, explore, un-choose. Mention how many results there are (2^n, n!).
- Know when to turn recursion into a loop: very deep inputs (a 10^6-node linked list) overflow the stack.
- AI-pair: AI-written backtracking often forgets to undo a choice, or overflows in modular power.
