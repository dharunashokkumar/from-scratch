---
id: dsa-stacks
title: "Stacks"
track: dsa
level: 1
minutes: 40
prerequisites: [dsa-arrays, dsa-linked-lists]
skills: [stack, min-stack, balanced-brackets, monotonic-stack]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A stack is "last in, first out", and it is everywhere: the call stack that runs your functions (and overflows in deep recursion), undo in editors, the shell's `pushd`/`popd`, parsers for JSON and config files, and expression evaluation. In interviews, stack questions (brackets, min stack, next greater element) are short, so they are favourites in OAs and phone screens.

## Picture
![diagram](diagram.d2)
The stack is just an array plus a count `n`. The top is `data[n - 1]`. The second array `mins` remembers the smallest value at every height.

![brackets](diagram-brackets.d2)
Bracket checking: openers go on the stack, each closer must match the top.

![monotonic](diagram-monotonic.d2)
Next greater element: indices wait on the stack until a bigger value arrives and pops them.


## 💡 Understand it simply

**🏠 Real-life picture** A stack is the pile of steel plates at the college canteen counter. The washer puts each clean plate ON TOP of the pile. Every student takes the plate FROM THE TOP. Nobody pulls a plate out of the middle, because the whole pile would fall. So the plate that went on last comes off first. The plates sit in a metal rack with a fixed number of slots; when the rack is full, the canteen buys a rack twice as big and moves every plate across.

For the min stack, imagine every plate carries a token number, and when the washer puts a plate down he also clips a small chit to it: "smallest token from this plate down to the bottom". To know the smallest token in the whole pile, a student only reads the chit on the TOP plate.

- stack = the pile of plates
- `push(x)` = the washer puts plate x on top
- `pop()` = a student takes the top plate
- `top()` = look at the top plate without taking it
- LIFO (last in, first out) = the last plate put down is the first taken
- `data[]` = the rack slots, bottom slot is `data[0]`
- `n` = how many plates are in the rack now; the top plate is `data[n - 1]`
- `cap` = how many slots the rack has
- `grow()` = buy a rack with double the slots, move every plate, throw away the old rack
- `mins[]` = the chits; `mins[i]` = smallest token among `data[0..i]`
- `getMin()` = read the chit on the top plate, `mins[n - 1]`
- empty stack = no plates; taking one is an error (in C++, undefined behaviour)

The operations:

```
operation    plain meaning                                   cost
push(x)      plate on top; if rack full, grow first          O(1) amortized (grow is O(n), rare)
pop()        take the top plate (n--)                        O(1)
top()        look at data[n - 1]                             O(1)
getMin()     read the chit mins[n - 1]                       O(1)
size()       return n                                        O(1)
grow()       new arrays of 2 * cap, copy n values, free old  O(n), but only at n = 2, 4, 8, 16 ...
balanced(s)  openers on the stack, each closer must match    O(n) time, O(n) space
nextGreater  monotonic stack of waiting indices              O(n) total
```

**🎬 What the program does, step by step**

Trace 1: the lab's `MinStack`, starting with `cap = 2`. In the arrays, `_` is a slot never written, and `(5)` means the number 5 is still in memory but sits at or above `n`, so it is NOT on the stack (pop never erases, it just moves `n` down; the next push overwrites it).

```
line                      n  cap data                        mins
MinStack st;              0  2   [_ _]                       [_ _]
push(5):
  data[n] = x;            0  2   [(5) _]                     [_ _]
  mins[n] = x;            0  2   [(5) _]                     [(5) _]
  n++;                    1  2   [5 _]                       [5 _]
push(3):
  data[n] = x;            1  2   [5 (3)]                     [5 _]
  mins[n] = min(3, 5);    1  2   [5 (3)]                     [5 (3)]
  n++;                    2  2   [5 3]                       [5 3]
push(7):
  n == cap (2 == 2) -> grow first
  grow(): 2 -> 4, copy 2  2  4   [5 3 _ _]                   [5 3 _ _]
  data[n] = x;            2  4   [5 3 (7) _]                 [5 3 _ _]
  mins[n] = min(7, 3);    2  4   [5 3 (7) _]                 [5 3 (3) _]
  n++;                    3  4   [5 3 7 _]                   [5 3 3 _]
push(3):
  data[n] = x;            3  4   [5 3 7 (3)]                 [5 3 3 _]
  mins[n] = min(3, 3);    3  4   [5 3 7 (3)]                 [5 3 3 (3)]
  n++;                    4  4   [5 3 7 3]                   [5 3 3 3]
push(2):
  n == cap (4 == 4) -> grow first
  grow(): 4 -> 8, copy 4  4  8   [5 3 7 3 _ _ _ _]           [5 3 3 3 _ _ _ _]
  data[n] = x;            4  8   [5 3 7 3 (2) _ _ _]         [5 3 3 3 _ _ _ _]
  mins[n] = min(2, 3);    4  8   [5 3 7 3 (2) _ _ _]         [5 3 3 3 (2) _ _ _]
  n++;                    5  8   [5 3 7 3 2 _ _ _]           [5 3 3 3 2 _ _ _]
getMin(): mins[n-1] = mins[4] = 2
pop(): out = 2; n--;      4  8   [5 3 7 3 (2) _ _ _]         [5 3 3 3 (2) _ _ _]
getMin(): mins[n-1] = mins[3] = 3
pop(): out = 3; n--;      3  8   [5 3 7 (3) (2) _ _ _]       [5 3 3 (3) (2) _ _ _]
getMin(): mins[n-1] = mins[2] = 3
pop(): out = 7; n--;      2  8   [5 3 (7) (3) (2) _ _ _]     [5 3 (3) (3) (2) _ _ _]
getMin(): mins[n-1] = mins[1] = 3
pop(): out = 3; n--;      1  8   [5 (3) (7) (3) (2) _ _ _]   [5 (3) (3) (3) (2) _ _ _]
getMin(): mins[n-1] = mins[0] = 5
pop(): out = 5; n--;      0  8   [(5) (3) (7) (3) (2) _ _ _] [(5) (3) (3) (3) (2) _ _ _]
pop(): n == 0 -> return false ("error")
```

The min chits did the work: after popping 2, the min went straight back to 3 without any search, because `mins[3]` had remembered it since push(3). The copy cost was 2 values at the first grow and 4 at the second: 6 copies for 5 pushes. Doubling keeps the total copies under 2 per push on average, which is what O(1) amortized means.

Trace 2: `balanced("{[()]}")`. The stack is shown bottom to top. Loop: for each character, push an opener; for a closer, the stack must be non-empty and its top must be the partner, then pop.

```
round 1: '{' opener -> push                stack [{]
round 2: '[' opener -> push                stack [{ []
round 3: '(' opener -> push                stack [{ [ (]
round 4: ')' closer, top '(' matches -> pop   stack [{ []
round 5: ']' closer, top '[' matches -> pop   stack [{]
round 6: '}' closer, top '{' matches -> pop   stack []
round 7: no chars left -> loop stops. stack [] -> empty, YES
```

Two strings that fail, for contrast:

```
"([)]"
round 1: '(' opener -> push                stack [(]
round 2: '[' opener -> push                stack [( []
round 3: ')' closer, top is '[' not '(' -> NO, stop   stack [( []

"(("
round 1: '(' opener -> push                stack [(]
round 2: '(' opener -> push                stack [( (]
round 3: no chars left -> loop stops. stack [( (] -> not empty, NO
```

Without the `if (n == cap) grow();` line, push(7) would write `data[2]` into a 2-slot array: that is past the end of the memory you own (a heap buffer overflow), undefined behaviour that may crash now or corrupt other data silently.

Without the final "stack must be empty" check, `((` would be reported YES, because no closer ever failed.

If pop also tried to "fix" `mins` by searching for the new minimum, getMin would still be correct but pop would cost O(n); the chit per level is what makes every operation O(1).

## Learn

### 1. The problem
Many jobs only ever need the MOST RECENT item: undo the last edit, return from the function called last, match the bracket opened last. If you keep items in a plain list and search for "the newest" each time, every access costs O(n).

### 2. The idea
Keep items in arrival order and only ever touch one end, the **top**. Adding and removing at the end of an array is O(1): no shifting, no searching. That structure is a **stack**, and its rule is **LIFO**: last in, first out.

### 3. The operations

| Operation | Meaning | Time |
|---|---|---|
| push(x) | put x on top | O(1) amortized on a growing array, O(1) on a linked list |
| pop() | remove the top | O(1) |
| top() | read the top without removing it | O(1) |
| size(), empty() | how many items | O(1) |

### 4. A stack on an array
You write this one in the lab (class `MinStack`). Here is the plan, not the code.

Keep a pointer `data` to a block of `cap` ints and a count `n`. The top is `data[n - 1]`. A **raw dynamic array** is memory you get with `new int[k]` and must give back with `delete[]`.

push(x), one line: write at slot n, then count it.
1. If the array is full (`n == cap`), call `grow()` first.
2. Write x into the first free slot. Which index is that?
3. Count it.

pop(out), one line: copy the top out, then forget it.
1. If the stack is empty, return false ("error").
2. Copy the top value into `out`.
3. Lower `n` by one (the old value stays in memory, but it is above `n`, so it no longer counts).

top(out) is pop without step 3. size() is a value you already keep.
```cpp
bool pop(int& out) {
    // empty? report it
    // copy the top out, then forget it
}
bool top(int& out) const {
    // the same, but the value stays on the stack
}
```
Cost: O(1) each.

### 5. grow() and what "amortized" means
1. Allocate a new block of `cap * 2`.
2. Copy the `n` values across.
3. `delete[]` the old block.
4. Point `data` at the new block and store the new capacity.
```cpp
void grow() {
    // 1. new block, twice as big      2. copy the n values
    // 3. free the old block           4. switch data and cap to the new block
    //    (what goes wrong if you do step 3 before step 2?)
    // the lab has a second array, mins: it needs the same treatment
}
```
One grow costs O(n). But with doubling, starting from 2, grows happen only when n is 2, 4, 8, 16 ..., and the copies add up to 2 + 4 + 8 + ... which is less than 2n for n pushes. So the AVERAGE cost per push is O(1). **Amortized O(1)** means exactly this: a rare expensive step, paid for by many cheap ones. If you grow by +1 slot instead, every push copies everything: O(n) per push, O(n^2) total.

### 6. A stack on a linked list
Push is `push_front`, pop is `pop_front` from lesson 11. Always O(1) with no copying, but one `new` per push and nodes scattered in memory, so arrays are usually faster. `std::stack` sits on a `std::deque` by default, which is a chain of fixed-size array blocks.

### 7. std::stack, the library version
```cpp
std::stack<int> s;
s.push(4); s.push(9);
int t = s.top();   // 9
s.pop();           // returns nothing! read top() first
bool e = s.empty();
```
Calling `top()` or `pop()` on an empty `std::stack` is undefined behaviour. Always check `empty()` first.

### 8. The call stack
Every function call pushes a **frame** (its local variables and the address to return to); returning pops it. Infinite or very deep recursion keeps pushing frames until the stack memory (often 8 MB on Linux) runs out: a **stack overflow**, usually a crash with "Segmentation fault".

### 9. Min stack, getMin in O(1)
Problem: also answer "what is the smallest value on the stack?" instantly. Naive: scan `data[0..n-1]`, O(n). Better: a second array `mins` where `mins[i]` is the smallest of `data[0..i]`.
1. On push, also fill the `mins` slot of the new value: the smaller of x and the minimum just below it. The very first value has nothing below it, so it is its own minimum.
2. getMin reads the `mins` slot of the top.
3. pop needs nothing extra: the minimum of the levels below is already stored in their own slots.
```cpp
void push(int x) {
    // full? grow first
    // store x, store the minimum so far next to it, count it
    // careful: with an empty stack there is no "minimum below"
}
bool getMin(int& out) const {
    // empty? report it; otherwise the answer is already stored at the top
}
```
Cost: O(1) amortized push, O(1) everything else, O(n) extra space. A space-saving variant pushes to a separate min stack only when `x <= current min`, and pops it when the popped value equals the min. The `<=` matters: with `<`, pushing 3 twice stores the min once, and popping one 3 loses the other.

### 10. Balanced brackets
You write this one in the lab (`balanced`).
1. For each character: an opener `( [ {` is pushed.
2. A closer must find a non-empty stack whose top is its partner; pop it. Otherwise answer NO at once.
3. After the last character, the stack must be empty, or some opener was never closed.
```cpp
bool balanced(const std::string& s) {
    std::vector<char> st;            // openers still waiting for their partner
    // for each character:
    //     opener -> put it on the stack
    //     closer -> which opener does it need? is that one on top?
    //               (check that there IS a top before you read it)
    // all characters read: what must be true about the stack?
}
```
Cost: O(n) time, O(n) space (all openers in the worst case). Dry run: Trace 2.

### 11. Evaluate postfix
`3 4 + 2 *` means (3 + 4) * 2. Push numbers; on an operator pop two (the first popped is the RIGHT operand), apply, push the result. Dry run: push 3, push 4, `+` pops 4 then 3 and pushes 7, push 2, `*` pops 2 then 7 and pushes 14. Answer 14. O(n).

### 12. Monotonic stack, next greater element
You write this one in the lab (`nextGreater`).

For each `a[i]`, find the first value to its right that is strictly bigger, or -1. Naive: for each i scan right, O(n^2). Better: scan left to right and keep a stack of INDICES still waiting for an answer. Their values never increase from bottom to top, so it is called **monotonic**. When a new value arrives, every waiting index with a smaller value has just found its answer.
```cpp
std::vector<int> nextGreater(const std::vector<int>& a) {
    // result: start with -1 everywhere; stack: indices that still wait
    // for each index i, left to right:
    //     while the value waiting on top is smaller than a[i]:
    //         a[i] is its answer: write it down, take that index off
    //     now i waits too
    // indices still on the stack keep their -1
}
```
Dry run on `2 1 2 4 3` (stack shows indices):
```
i=0 a=2: push 0                        stack [0]    res [-1 -1 -1 -1 -1]
i=1 a=1: push 1                        stack [0 1]  res [-1 -1 -1 -1 -1]
i=2 a=2: pop 1 (res=2), push 2         stack [0 2]  res [-1 2 -1 -1 -1]
i=3 a=4: pop 2 (res=4), pop 0 (res=4), push 3   stack [3]  res [4 2 4 -1 -1]
i=4 a=3: push 4                        stack [3 4]  res [4 2 4 -1 -1]
i=5: i == n -> loop stops; indices 3 and 4 keep -1. Answer: 4 2 4 -1 -1
```
It looks nested, but each index is pushed once and popped at most once, so the total is O(n) time, O(n) space. "Daily temperatures" is the same loop with `i - st.back()` as the answer.

### Edge cases
- Empty stack: pop, top and getMin return false, printed as "error". size is 0.
- One element: it is both top and min.
- Duplicates: the min stack stores a chit per level, so popping one copy of the minimum leaves the other's chit intact.
- Negative values: no special case; `std::min` handles them.
- Overflow: values are `int`; the stack only stores them, it never adds them.
- Brackets: a closer first (`)(`) fails at round 1 on the empty check.

### Common mistakes
- Popping or reading the top of an empty stack.
- Expecting `std::stack::pop()` to return the value.
- Forgetting the final "stack must be empty" check in brackets.
- In `grow()`, copying `data` but forgetting `mins`, or forgetting `delete[]` (a leak), or using `delete` instead of `delete[]`.
- Growing by +1 instead of doubling: pushes become O(n) each.
- In the space-saving min stack, using `<` instead of `<=` for duplicates.
- In next greater, comparing with `<=` when the problem says "strictly greater".

### Cheat sheet
```
array stack   data[], n, cap; top = data[n-1]
push          if (n == cap) grow(); data[n++] = x          O(1) amortized
pop / top     check n == 0; out = data[n-1]; (pop) n--      O(1)
grow          new int[2*cap]; copy n; delete[] old          O(n), rare
min stack     mins[n] = n ? min(x, mins[n-1]) : x           getMin O(1)
brackets      push openers; closer must match top; end empty   O(n) time, O(n) space
postfix       numbers push; operator pops right then left       O(n)
next greater  stack of waiting indices; pop while a[top] < a[i] O(n) total
```

## Do it
Lab: **Build a min stack**. Implement-it-yourself drill: build `MinStack` on raw arrays you grow yourself with `new[]` and `delete[]` (no `std::vector` or `std::stack` inside the class), then use a stack to solve `balanced` and `next_greater`. Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz. Aim for 6/7 before moving on.

## Interview angle
- Min stack, valid parentheses and next greater element are classic warm-ups in campus OAs and phone screens.
- For monotonic stack answers, the interviewer wants the O(n) argument: each element is pushed once and popped once.
- Say the empty-stack cases out loud before coding.
- AI-pair: assistants often forget the final empty check in bracket matching, or use `<` instead of `<=` in the min stack. Test `((` and duplicate minimums.
- Know the call stack link: "why did my recursive DFS crash on a deep input?"
