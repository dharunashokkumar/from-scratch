---
id: dsa-bug-squash
title: "Bug squash: debug an existing C++ codebase"
track: dsa
level: 2
minutes: 60
prerequisites: [dsa-hashing, dsa-sorting, dsa-binary-search]
skills: [debugging-method, sanitizers, gdb-basics, cpp-pitfalls, verify-ai-output]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Most backend and DevOps work is reading and fixing code someone else wrote, often at 2 a.m. during an incident. Interviews have started to test this directly: rounds reported in 2025-2026 hand you an existing repository with failing tests (Stripe's "bug squash"), or a multi-file project to debug and then extend (Meta's AI-enabled round), and score how methodically you find the cause, not how fast you guess.

## Picture
![diagram](diagram.d2)
Follow the loop: you never touch the code until you can reproduce the failure, and every fix ends with a test that would catch it again.

![dangling pointer after push_back](diagram-iterator.d2)
The second picture shows why a pointer or iterator into a vector breaks after `push_back`: the vector moved to new memory.

## 💡 Understand it simply

**🏠 Real-life picture** Debugging is like the hostel electrician called because "the lights in room 214 go off when someone uses the iron". A bad electrician starts replacing random switches. A good one does it in order: first they plug in the iron themselves and watch the lights go off (reproduce). Then they unplug the fan, the charger and the kettle until only the iron is left and the lights still go off (smallest input). Then they check the wire halfway down the corridor with a line tester: if the power is already bad there, the fault is before that point, else after it (narrow down by halves). They say one guess out loud, "the socket wire is too thin", and test only that. They replace the thin wire instead of just fitting a bigger fuse (fix the cause, not the symptom). Finally they write "test with the iron after every repair" on the board (regression test).

- failing test = the complaint ("top 2 prints 3 lines", "lights go off with the iron")
- reproduce = make it fail in front of you, every time
- smallest failing input = only the iron plugged in, nothing else
- narrow down = the line tester at the halfway point (binary search over the code path)
- hypothesis = one guess you can test ("the loop runs one extra time")
- print / assert = the line tester: shows the real value at one point
- compiler warnings = the burnt smell you should not ignore
- sanitizer (ASan, UBSan) = the trip switch that cuts power at the exact faulty socket and tells you which one
- gdb = walking the wire inch by inch with a torch
- fix the cause = replace the thin wire, not install a bigger fuse
- regression test = the note on the board, so the same fault is caught next time

Your tools, from cheapest to most powerful:

```
tool                  plain meaning                              cost / what you get
print (cerr << ...)   show a value at one point                  seconds to add; noisy if overused
assert(cond)          stop when a belief is false                stops at the line; -DNDEBUG removes it
-Wall -Wextra         compiler lists suspicious lines            free; some warnings ARE the bug
-fsanitize=address    ASan: out-of-bounds, use-after-free        about 2x slower; prints the line
-fsanitize=undefined  UBSan: signed overflow, bad shift, null    small cost; prints the line
-g -O0                debug info, no optimisation                slower binary; gdb matches source
gdb                   pause, step, print, backtrace              slowest to drive; sees everything
```

**🎬 What the program does, step by step**

Trace 1: a full debugging session on a small function (not from the lab). It should return the longest run of present days ('P') in an attendance string.
```cpp
int bestStreak(const string& days) {
    int best = 0, run = 0;
    for (char d : days) {
        if (d == 'P') run++;
        else { best = max(best, run); run = 0; }
    }
    return best;
}
```

```
1. failing test       bestStreak("PPAPPP")  expected 3, got 2
2. other tests        "AAA" -> 0 ok   "PAP" -> 1 ok   "PPAP" -> 2 ok   "PPP" -> 0 WRONG (expected 3)
3. shrink the input   "APPP" -> 0 (wrong)  "PPP" -> 0 (wrong)  "P" -> 0 (wrong)  "" -> 0 (right)
                      smallest failing input: "P"  (expected 1, got 0)
4. hypothesis         "run is counted wrong"
5. add a print        cerr << "d=" << d << " run=" << run << " best=" << best;  (end of each round)
6. run on "PPAPPP"    round 1: d=P run=1 best=0
                      round 2: d=P run=2 best=0
                      round 3: d=A run=0 best=2
                      round 4: d=P run=1 best=2
                      round 5: d=P run=2 best=2
                      round 6: d=P run=3 best=2
                      round 7: no characters left -> loop stops, return best = 2
7. read the output    run DOES reach 3, so hypothesis 4 is false. best only changes on 'A'.
8. new hypothesis     "a run that reaches the END of the string is never compared"
                      fits every failure: "P", "PPP", "APPP" all end with a P run
9. fix the cause      if (d == 'P') { run++; best = max(best, run); } else run = 0;
10. re-run ALL tests  "PPAPPP" 3   "PPP" 3   "P" 1   "" 0   "AAA" 0   "PAP" 1   "PPAP" 2   all pass
11. regression test   add "PPP" -> 3: it fails on the old code and passes on the new code
```

Trace 2: size_t underflow. `size_t` is unsigned: it has no negative numbers, so 0 - 1 wraps around to 18446744073709551615 (2^64 - 1). Printing `marks = [40, 72, 91]` backwards with a size_t counter:
```cpp
for (size_t i = v.size() - 1; i >= 0; i--) cout << v[i] << "\n";
```

```
compile -Wextra       warning: comparison of unsigned expression in '>= 0' is always true
start                 i = 3 - 1 = 2
round 1: i = 2        2 >= 0 true -> prints 91, then i-- -> 1
round 2: i = 1        1 >= 0 true -> prints 72, then i-- -> 0
round 3: i = 0        0 >= 0 true -> prints 40, then i-- -> 18446744073709551615 (wrapped!)
round 4: i = 2^64-1   2^64-1 >= 0 is STILL true -> reads v[18446744073709551615]
                      ASan: heap-buffer-overflow, 4 bytes before the array -> program stops
fixed loop            for (size_t i = v.size(); i-- > 0; )   tests 3 > 0, then i = 2 ...
                      prints 91, 72, 40; then test 0 > 0 is false -> loop stops cleanly
```

Trace 3: erase while iterating. Remove every mark below 50 from `v = [40, 35, 30, 72, 20, 91]`:
```cpp
for (size_t i = 0; i < v.size(); i++)
    if (v[i] < 50) v.erase(v.begin() + i);
```

```
round 1: i = 0  v[0] = 40 < 50 -> erase   v = [35, 30, 72, 20, 91]   then i++ -> 1
                (35 slid into index 0, but i moves on: 35 is never checked)
round 2: i = 1  v[1] = 30 < 50 -> erase   v = [35, 72, 20, 91]       then i++ -> 2
round 3: i = 2  v[2] = 20 < 50 -> erase   v = [35, 72, 91]           then i++ -> 3
round 4: i = 3  3 < v.size() = 3 is false -> loop stops
result          [35, 72, 91]   WRONG: 35 survived
fixed (while)   i only moves when nothing was erased:
                i=0 erase 40, i=0 erase 35, i=0 erase 30, i=0 keep 72 i=1, i=1 erase 20,
                i=1 keep 91 i=2, 2 < 2 false -> loop stops     result [72, 91]
```

Without step 3 (shrinking the input) you would stare at "PPAPPP" and might "fix" the 'A' branch; "P" alone shows the bug has nothing to do with absences.
Fixing only the test you were looking at, and not re-running the rest, is how one fix quietly breaks another test.

## Learn
### 1. The problem: code you did not write is wrong somewhere
You get a repository, a spec and some failing tests. You did not write the code, and it is too long to read line by line in the time you have. Guessing ("maybe this line?") and editing until the test goes green is the naive way. It is slow, it often hides the bug instead of fixing it, and you cannot explain it to the interviewer. The better way is a fixed loop that shrinks the search every step.

### 2. The method, step by step
1. **Read the spec and the failing test first.** What should happen, what happens instead? Write it as one sentence: "top 2 prints 3 orders". Write down every failing test and the first wrong line of output for each, and every passing test too: your fix must keep those passing.
2. **Reproduce** with the smallest input that still fails. Delete input lines until the bug disappears, then put back the last one. Small inputs make the bug obvious, and they become your regression test later (trace 1, step 3).
3. **Narrow down.** Find the first place where the data is wrong. Binary search the code path: print the state halfway; if it is already wrong, the bug is earlier, else later. For a path of n steps this needs about log2(n) checks, not n. A path of 64 steps needs about 6 prints.
4. **One hypothesis at a time.** "The loop runs k + 1 times." Test it with a print or an `assert`. If the output says no, cross it out and form the next one (trace 1, steps 4 to 8).
5. **Fix the cause, not the symptom.** A symptom fix hides the wrong output (for example, skipping lines that look wrong when printing). A cause fix changes the line that made the data wrong. Then run every test, not just the one you fixed.
6. **Add a regression test**: a test that fails on the old code and passes on the new one. Small is best: three or four commands.

Print to `cerr`, not `cout`: `cerr` is a separate stream, so the debug lines do not mix into the output the tests compare, and it is not buffered, so you still see the lines if the program crashes right after.
```cpp
#include <cassert>
int sumFirstK(const vector<int>& v, int k) {
    assert(k >= 0 && k <= (int)v.size());          // stop here if a belief is false
    int sum = 0;
    for (int i = 0; i < k; i++) {
        sum += v[i];
        cerr << "i=" << i << " sum=" << sum << "\n";  // remove before you submit
    }
    return sum;
}
```
An `assert` costs one comparison when it runs; compiling with `-DNDEBUG` removes it.

### 3. Let the tools find bugs for you
```bash
g++ -std=c++20 -g -O0 -Wall -Wextra -fsanitize=address,undefined main.cpp -o main
./main < input.txt
```
- `-Wall -Wextra`: warnings. Read every one; some are bugs (`comparison of unsigned expression < 0 is always false`).
- `-fsanitize=address` (ASan): stops at out-of-bounds reads and use-after-free and prints the line.
- `-fsanitize=undefined` (UBSan): reports signed overflow, bad shifts, null dereference.
- `-g -O0`: debug info, no optimisation, so the debugger matches the source.

What a sanitizer report means: "heap-buffer-overflow ... READ of size 4" means you read 4 bytes (one `int`) outside a `vector`'s memory; the first line under it that names your file is where. "located 4 bytes before" the region usually means an index went below 0 and wrapped (trace 2). A sanitizer only catches bugs on paths that actually run, so feed it every test.

### 4. gdb in six commands
gdb is the GNU debugger: it pauses a running program so you can look inside.

| Command | Does |
|---|---|
| `gdb ./main` then `run < input.txt` | start the program with input |
| `break OrderBook::top` | stop when this function is entered |
| `next` | run one line, stepping over calls |
| `step` | run one line, stepping into calls |
| `print v.size()` | show a value |
| `bt` | backtrace: which calls led here (use after a crash) |

A typical session: `break bestStreak`, `run < input.txt`, then `next` a few times and `print run` and `print best` after each round. After a crash, `bt` alone often tells you the function and line.

### 5. The C++ bug checklist
| Bug | Looks like | Fix |
|---|---|---|
| Off-by-one | `i <= k`, `v[v.size()]` | count iterations for k = 1 by hand |
| int overflow | negative totals | `long long`, and cast BEFORE multiplying: `(long long)a * b` |
| size_t underflow | `v.size() - 1` when empty is about 1.8 * 10^19 | check sizes first, or use signed ints |
| Erase while iterating | skips the next element, or crashes | `i` only moves when nothing was erased; or `erase(remove_if(...))` |
| Dangling reference or iterator | garbage values after `push_back` | keep indices, not pointers, into a growing vector |
| Bad comparator | `<=` in `std::sort` is undefined behaviour; wrong tie-break gives wrong order | strict `<`, compare every key |
| Uninitialised variable | random results between runs | always initialise: `int sum = 0;` |
| Integer division | `3 / 2 == 1` | `3.0 / 2` or multiply first |
| `map[key]` on read | phantom keys with value 0 | `find` or `count` for reads |

Three of these, with the fix in code:
```cpp
// 1. Overflow: 2,000,000,000 + 2,000,000,000 does not fit in int (max 2,147,483,647).
int a = 2000000000, b = 2000000000;
long long good = (long long)a + b;          // 4000000000; the cast comes first

// 2. Erase while iterating: the safe O(n) way.
vector<int> marks = {40, 35, 30, 72, 20, 91};
marks.erase(remove_if(marks.begin(), marks.end(),
                      [](int m) { return m < 50; }), marks.end());   // [72, 91]

// 3. Dangling pointer: push_back may move the whole vector to new memory.
vector<int> v = {1, 2, 3};
int idx = 0;                                // keep an index, not &v[0]
v.push_back(4);
int first = v[idx];                         // still valid: 1
```
Erasing inside a loop costs O(n) per erase (every later element shifts left by one), so O(n^2) in total; `erase(remove_if(...))` moves each element once: O(n).

### 6. Edge cases to try when you reproduce
- Empty input or an empty container: watch `size() - 1` and `front()`.
- Exactly one element: loops that compare neighbours often skip it or read past it.
- Duplicates and ties: do equal keys keep the order the spec wants?
- The largest values: sums and products near 10^9 already overflow `int`.
- An ID or key that does not exist: does a read create it by accident?
- Asking for more items than exist: "give me 10" when there are 3.

### 7. Talking while you debug
Say what you expect before you run something: "I expect 2 lines; if I see 3, the loop bound is wrong." Interviewers score the method. Silence followed by a lucky fix scores lower than a clear wrong guess you then rule out.

### 8. AI-pair mode
Use the assistant for **hypotheses**, not answers: "Here is the failing test and the function. List three possible causes." Then check each one against the failing test yourself. Assistants often propose a fix that hides the symptom (filtering zero rows out of a report instead of stopping the phantom insert) or that only covers the example you showed them. Run the full test suite after every AI fix.

### Common mistakes
- Changing code before you can reproduce the bug.
- Fixing three things at once, so you do not know which one worked.
- Ignoring compiler warnings.
- Stopping at the first fix when the test file still has failures.
- Debug prints left in `cout`, so the output no longer matches and new tests "fail".
- Building only with `-O2`: some memory bugs stay silent until you add `-fsanitize=address`.
- Rewriting the whole function when one line is wrong: the interviewer wanted the one line.

### Cheat sheet
```
method      spec -> reproduce -> shrink input -> narrow by halves -> 1 hypothesis -> fix cause
            -> run ALL tests -> add a regression test
build       g++ -std=c++20 -g -O0 -Wall -Wextra -fsanitize=address,undefined main.cpp -o main
gdb         break f | run < in.txt | next | step | print x | bt
size_t      0 - 1 = 18446744073709551615; loop down with: for (size_t i = n; i-- > 0; )
erase       while loop, i++ only when kept; or erase(remove_if(...))   O(n^2) vs O(n)
overflow    (long long)a * b, not (long long)(a * b)
map read    m.find(k) / m.count(k), never m[k]
```

## Do it
Lab "Bug squash: the order book": `main.cpp` is a teammate's in-memory order book (about 190 lines) with 5 bugs. The tests show the symptoms; the steps describe them one at a time. Do not rewrite the program: find and fix the 5 lines.
Build with the debug flags above, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz in quiz.yaml. Aim for 6/7 before moving on.

## Interview angle
- Open with the method: "I will read the failing test, reproduce it, then narrow down." It frames everything that follows.
- Narrate hypotheses and how you will test each one.
- After a fix, run the whole suite and propose a regression test unprompted.
- No-AI rounds: expect `-fsanitize`, gdb and prints to be your only help. AI-pair rounds: you are scored on catching wrong AI fixes.
- See interview.md for practice questions with model answers.
