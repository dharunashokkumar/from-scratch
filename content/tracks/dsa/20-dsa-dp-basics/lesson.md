---
id: dsa-dp-basics
title: Dynamic programming basics
track: dsa
level: 2
minutes: 55
prerequisites: [dsa-recursion, dsa-arrays]
skills: [memoization, tabulation, coin-change, knapsack, lcs]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Dynamic programming (DP) means "solve each small question once, save the answer, reuse it". Backend code uses the same idea as caching: diff tools compare files with an LCS table, and schedulers pick jobs that fit a budget like a knapsack. In campus OAs and big-tech rounds, at least one medium problem is often a DP: coin change, knapsack, grid paths or string matching.

## Picture
![diagram](diagram.d2)
Look at the red boxes: naive recursion computes fib(3) twice and fib(2) three times. The memo table at the bottom stores each answer once, so each value is computed one time.

![coin change table](diagram-table.d2)
The second picture fills the min-coins table for coins {1, 3, 4}. Each cell looks back at the cells one coin smaller.

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a student doing maths homework with a rough notebook beside them. Before solving any sum, they look in the notebook: if the answer is already written there, they copy it and move on. If not, they solve it, and then write the answer in the notebook so they never solve that sum again. Naive recursion is the student who throws the notebook away and solves "fib(2)" three separate times. DP is the student who keeps the notebook.

The coin version: a shopkeeper in Chennai has only 1, 3 and 4 rupee coins and wants to give change of 6 rupees with as few coins as possible. They work it out for 1 rupee, then 2, then 3, and so on, writing each best answer on a slate, and each new amount is worked out from the slate.

- subproblem = one small sum ("fib(3)", or "fewest coins for 4 rupees")
- memo / dp table = the rough notebook or slate (stores each answer once)
- base case = sums the teacher already wrote on the board (fib(0) = 0, fib(1) = 1, 0 rupees needs 0 coins)
- transition = the rule that builds a big answer from small ones (fib(n) = fib(n-1) + fib(n-2))
- state = what one page of the notebook means, in one sentence ("dp[x] = fewest coins for x rupees")
- memoization (top-down) = start at the big sum, ask smaller sums, write each answer as it comes back
- tabulation (bottom-up) = fill the slate from 0 upward with a loop, no recursion at all
- recursion call stack = a queue of friends, each waiting for the next friend's answer

The four ways to compute fib(n):

```
approach          plain meaning                                   cost for fib(n)
naive recursion   ask again every time, never write it down       O(about 1.6^n) time, O(n) stack
memoization       recurse, but check and fill memo[] first        O(n) time, O(n) memo + O(n) stack
tabulation        loop dp[0], dp[1], ... dp[n] from small to big  O(n) time, O(n) table
rolling variables tabulation that keeps only the last two cells   O(n) time, O(1) space
```

**🎬 What the program does, step by step**

Trace 1: naive `fibNaive(4)`. Each line is one call going down or one return coming up.

```
call fib(4)                       stack: fib(4)
  call fib(3)                     stack: fib(4) fib(3)
    call fib(2)                   stack: fib(4) fib(3) fib(2)
      call fib(1)  -> base        returns 1
      call fib(0)  -> base        returns 0
    fib(2) returns 1 + 0 = 1
    call fib(1)    -> base        returns 1
  fib(3) returns 1 + 1 = 2
  call fib(2)                     SECOND time we solve fib(2): wasted work
    call fib(1)    -> base        returns 1
    call fib(0)    -> base        returns 0
  fib(2) returns 1
fib(4) returns 2 + 1 = 3          total: 9 calls (fib(5) would need 15, fib(40) needs 331,160,281)
```

Trace 2: memo `fibMemo(5)`, memo[] starts as all -1 (means "not solved yet").

```
call fib(5)                       memo[2..5] = [-1, -1, -1, -1]
  call fib(4)
    call fib(3)
      call fib(2)
        call fib(1) -> base 1
        call fib(0) -> base 0
      memo[2] = 1                 memo[2..5] = [ 1, -1, -1, -1]
      call fib(1) -> base 1
    memo[3] = 1 + 1 = 2           memo[2..5] = [ 1,  2, -1, -1]
    call fib(2) -> memo hit 1     no recursion: copied from the notebook
  memo[4] = 2 + 1 = 3             memo[2..5] = [ 1,  2,  3, -1]
  call fib(3) -> memo hit 2       no recursion
memo[5] = 3 + 2 = 5               memo[2..5] = [ 1,  2,  3,  5]   answer 5, 9 calls (naive: 15)
```

Trace 3: `minCoins(6, {1, 3, 4})`. Infinity is amount + 1 = 7. `dp = [0, 7, 7, 7, 7, 7, 7]` at the start.

```
x = 1: coin 1 -> dp[0]+1 = 1; coin 3 skip (3 > 1); coin 4 skip    dp = [0,1,7,7,7,7,7]
x = 2: coin 1 -> dp[1]+1 = 2; coin 3 skip; coin 4 skip             dp = [0,1,2,7,7,7,7]
x = 3: coin 1 -> dp[2]+1 = 3; coin 3 -> dp[0]+1 = 1; coin 4 skip   dp = [0,1,2,1,7,7,7]
x = 4: coin 1 -> 2; coin 3 -> dp[1]+1 = 2; coin 4 -> dp[0]+1 = 1   dp = [0,1,2,1,1,7,7]
x = 5: coin 1 -> dp[4]+1 = 2; coin 3 -> dp[2]+1 = 3; coin 4 -> 2   dp = [0,1,2,1,1,2,7]
x = 6: coin 1 -> dp[5]+1 = 3; coin 3 -> dp[3]+1 = 2; coin 4 -> 3   dp = [0,1,2,1,1,2,2]
x = 7: 7 > amount -> loop stops. dp[6] = 2 (3 + 3), and 2 <= 6 so print 2
```

Without the memo check (`if (memo[n] != -1) return memo[n];`) the memo version is exactly as slow as the naive one: it writes in the notebook but never reads it.
If you swap the two loops in `countWays`, amount 4 with coins {1, 2} prints 5 (it counts 1+1+2, 1+2+1 and 2+1+1 as different) instead of 3.
If knapsack's capacity loop goes upwards, one item of weight 1 and value 1 with W = 3 gives 3 (the item is taken three times) instead of 1.

## Learn
### 1. The problem: the same question, asked again and again
Fibonacci numbers: `fib(0) = 0`, `fib(1) = 1`, and every next one is the sum of the two before it: 0, 1, 1, 2, 3, 5, 8, 13...

**Step 1, the naive way.** Write the definition as code:
```cpp
long long fibNaive(int n) {                 // O(about 1.6^n) time, O(n) stack
    return n < 2 ? n : fibNaive(n - 1) + fibNaive(n - 2);
}
```
**Step 2, why it is slow.** Every call makes two more calls. fib(4) makes 9 calls, fib(5) makes 15, fib(40) makes 331,160,281. Look at trace 1: fib(2) is solved twice inside fib(4). The tree almost doubles at every level, so the time grows like 1.6^n (the golden ratio, about 1.618). Space is O(n): the deepest chain of waiting calls is n frames.

**Step 3, the better idea.** There are only n + 1 different questions (fib(0) to fib(n)). If we save each answer the first time, every question is solved once. That is dynamic programming (DP): solve each small question once, save the answer, reuse it.

### 2. When DP works
A problem fits DP when it has both:
- **Overlapping subproblems**: the same smaller question is asked many times (fib(2) above). A subproblem is a smaller version of the same question.
- **Optimal substructure**: the best answer is built from best answers to smaller questions. Fewest coins for 6 = one coin plus the fewest coins for what is left.

Merge sort splits into halves that never overlap, so it is divide and conquer, not DP.

### 3. Memoization (top-down)
What it does: keep the recursion, add a cache called the memo.
1. Make an array `memo` filled with -1, meaning "not solved yet".
2. On each call, return the base case directly if n is small.
3. If `memo[n] != -1`, return the saved answer (a memo hit).
4. Otherwise compute it with recursion, store it in `memo[n]`, then return it.
```cpp
vector<long long> memo(91, -1);             // fib(90) still fits in long long
long long fibMemo(int n) {                  // O(n) time, O(n) space
    if (n < 2) return n;
    if (memo[n] != -1) return memo[n];
    return memo[n] = fibMemo(n - 1) + fibMemo(n - 2);
}
```
Cost: each `memo[n]` is filled once and each call does O(1) work, so O(n) time. Space O(n) for the memo plus O(n) for the call stack. Trace 2 shows 9 calls for fib(5) instead of 15.

### 4. Tabulation (bottom-up)
What it does: no recursion; fill a table from the smallest answer to the biggest with a loop.
1. Write the base cases into the table.
2. Loop i upwards; each cell reads cells that are already filled.
3. Read the answer from the last cell.

When a cell only needs the last one or two cells, keep just those in two variables ("rolling" variables):
```cpp
long long fibTab(int n) {                   // bottom-up, O(n) time, O(1) space
    long long a = 0, b = 1;                 // fib(0), fib(1)
    for (int i = 0; i < n; i++) { long long c = a + b; a = b; b = c; }
    return a;
}
```
Dry run for n = 5: (a, b) goes (0,1) -> (1,1) -> (1,2) -> (2,3) -> (3,5) -> (5,8), then i = 5 stops the loop and `a = 5`. Tabulation has no stack, so it cannot overflow the call stack on big n.

### 5. The recipe (use it on every DP problem)
1. **State**: what does `dp[i]` mean, in one sentence?
2. **Transition**: how is `dp[i]` built from smaller states?
3. **Base case**: the smallest states you know directly.
4. **Order**: fill so every cell you read is already filled.
5. **Answer**: which cell holds the final result?

Time = (number of states) x (work per state). Space = number of states you keep.

### 6. Two 1D warm-ups
- **Climbing stairs** (1 or 2 steps at a time, count the ways to reach step n): state `dp[i]` = ways to reach step i. `dp[i] = dp[i-1] + dp[i-2]`, `dp[0] = dp[1] = 1`. Same shape as Fibonacci. O(n) time, O(1) space with rolling variables.
- **House robber** (take money from houses, never two neighbours): state `dp[i]` = most money from houses 0..i. `dp[i] = max(dp[i-1], dp[i-2] + a[i])`: skip house i, or take it plus the best up to i-2. For `a = [2, 7, 9, 3, 1]` the table is `[2, 7, 11, 11, 12]`, answer 12 (2 + 9 + 1).

### 7. Coin change: fewest coins
You write this one in the lab (`minCoins`). Here is the idea, not the code.

State: `dp[x]` = fewest coins that make exactly x. Each coin can be used any number of times.

Think about the **last** coin you put down. If it was a coin of value c, then before it you had already made `x - c`, in the best possible way. You do not know which coin was last, so try every coin and keep the smallest:
`dp[x] = min over coins c <= x of (dp[x - c] + 1)`.

- **Base case**: `dp[0] = 0`, because zero rupees needs zero coins.
- **"Impossible" value**: start every other cell at `amount + 1`. No answer can need more than `amount` coins (the smallest coin is at least 1), so this number safely means "not possible yet", and adding 1 to it cannot overflow.
- **Order**: x from small to big, so `dp[x - c]` is always finished before you read it.
- **Answer**: `dp[amount]`, or -1 if it still holds an "impossible" value.

The full dry run is trace 3 above. One cell in slow motion, x = 6 with coins {1, 3, 4}:
```
last coin 1 -> needs dp[5] = 2, so 2 + 1 = 3 coins
last coin 3 -> needs dp[3] = 1, so 1 + 1 = 2 coins   <- smallest
last coin 4 -> needs dp[2] = 2, so 2 + 1 = 3 coins
dp[6] = 2
```
Cost: O(amount x coins) time, O(amount) space. **Greedy fails**: coins {1, 3, 4}, amount 6: greedy takes the biggest coin first, 4 + 1 + 1 = 3 coins; DP finds 3 + 3 = 2 coins (trace 3).

### 8. Coin change: number of ways
You write this one in the lab (`countWays`).

State: `ways[x]` = number of different coin multisets (order does not matter) that make x. Base `ways[0] = 1`: one way to make 0, take nothing.

Now you add instead of taking the smallest: every way to make `x - c` becomes a way to make x by adding one coin c, so `ways[x]` grows by `ways[x - c]`.

The trap is counting 1+2 and 2+1 as two ways. The cure is to let the coins in **one at a time**: finish the whole table for the first coin, then allow the second coin and update the table, and so on. A way can then only be built in coin order (1 before 2), so 2+1 never appears.

Dry run, amount 4, coins {1, 2}:
```
start (no coins allowed)     ways = [1, 0, 0, 0, 0]
allow coin 1: x = 1          ways = [1, 1, 0, 0, 0]   + ways[0]
              x = 2          ways = [1, 1, 1, 0, 0]   + ways[1]
              x = 3          ways = [1, 1, 1, 1, 0]   + ways[2]
              x = 4          ways = [1, 1, 1, 1, 1]   + ways[3]
allow coin 2: x = 2          ways = [1, 1, 2, 1, 1]   + ways[0]
              x = 3          ways = [1, 1, 2, 2, 1]   + ways[1]
              x = 4          ways = [1, 1, 2, 2, 3]   + ways[2]
```
Answer 3: 1+1+1+1, 1+1+2, 2+2. Do it the other way round (for each amount, try all coins) and you count **ordered** sequences: `[1,1,2,3,5]`, answer 5. Cost O(amount x coins) time, O(amount) space. Use `long long`: the lab's amount 2000 with 8 coins has 23,812,353,521 ways, more than `int` holds.

### 9. 0/1 knapsack
You write this one in the lab (`knapsack`).

Each item (weight w, value v) is used at most once. State `dp[i][cap]` = best value using the first i items with capacity cap. For item i you have two choices, and you keep the better one:
- **skip it**: the value stays `dp[i-1][cap]`
- **take it** (only if `w <= cap`): `dp[i-1][cap-w] + v`, the best for the space that is left, plus its value

Row i only reads row i-1, so one row is enough, as long as the cells you read are still the **old** ones. Both reads look at `cap` or to its left. If you fill the row from the right (big capacity first), everything to the left is still old. If you fill it from the left, `dp[cap-w]` may already contain this item, and you take it twice.

Dry run, W = 5, items (weight, value) = (1,1), (2,6), (3,10):
```
cap             0   1   2   3   4   5
start           0   0   0   0   0   0
item (1, 1)     0   1   1   1   1   1
item (2, 6)     0   1   6   7   7   7     cap 3: skip = 1, take = old dp[1] + 6 = 7
item (3, 10)    0   1   6  10  11  16     cap 5: skip = 7, take = old dp[2] + 10 = 16
```
Answer 16 (the items of weight 2 and 3). Cost O(n x W) time; O(n x W) space for 2D, O(W) for one row. An item with `w > W` changes nothing.

### 10. LCS (longest common subsequence)
You write this one in the lab (`lcsLength`).

A subsequence keeps the order but may skip characters ("ace" is in "abcde"). State `dp[i][j]` = LCS of the first i chars of a and the first j chars of b. Row 0 and column 0 are 0 (an empty string has nothing in common).

Look at the last character of both parts:
- **They match**: use the pair. The answer is one more than for both strings without it, the cell diagonally up-left: `dp[i-1][j-1] + 1`.
- **They differ**: at least one of the two is not used. Drop one from a (the cell above) or one from b (the cell to the left) and keep the bigger.

Careful with the index: row i is about character `a[i-1]`, because row 0 is the empty string.

Dry run, a = "abcde" (rows), b = "ace" (columns):
```
        ""  a  c  e
""       0  0  0  0
a        0  1  1  1     a = a: diagonal 0 + 1
b        0  1  1  1     no match: copy the bigger of up and left
c        0  1  2  2     c = c: diagonal 1 + 1
d        0  1  2  2
e        0  1  2  3     e = e: diagonal 2 + 1
```
The answer is the bottom-right cell, 3. Cost O(n x m) time and space.

### Edge cases
- Amount 0: `minCoins` returns 0, `countWays` returns 1 (base cases, loops do nothing).
- Impossible amount (coins {2}, amount 3): `dp[3]` stays 4 > 3, print -1; ways stays 0.
- One coin: works the same; amount 9 with coin 3 is 3 coins, 1 way.
- Knapsack W = 0, or every item too heavy: answer 0.
- Big values: knapsack sums of 10^9 values and big way counts need `long long`.
- Identical strings: LCS is the full length; no common character: 0.

### Complexity table
| Problem | Time | Space |
|---|---|---|
| Fib / stairs / robber | O(n) | O(1) rolling |
| Coin change (both) | O(amount * coins) | O(amount) |
| 0/1 knapsack | O(n * W) | O(n * W), or O(W) with 1 row |
| LCS | O(n * m) | O(n * m) |

### Common mistakes
- No clear sentence for the state, so the transition drifts. Write the sentence as a comment first.
- Forgetting the base case (`ways[0] = 1`, `dp[0] = 0`): every cell then stays 0 or infinity.
- Using `INT_MAX` as infinity, then `INT_MAX + 1` overflows to a negative number that wins every `min`. Use `amount + 1`.
- Wrong loop order: permutations instead of combinations, or knapsack items reused.
- `int` for counts that grow fast; use `long long`.
- Memo without the lookup line: it stores but never reads, so it stays exponential.
- Deep memo recursion (n around 10^5 or more) can overflow the stack; switch to tabulation.

### Cheat sheet
```
fib memo      memo[n] = f(n-1) + f(n-2), check memo first       O(n) time, O(n) space
fib rolling   a, b = b, a + b, n times                          O(n) time, O(1) space
min coins     dp[0]=0, rest amount+1; dp[x]=min(dp[x-c]+1)     O(amount*coins), O(amount)
ways          ways[0]=1; coins outside, x from c up             O(amount*coins), O(amount)
0/1 knapsack  for item: for cap = W down to w: max(dp[cap-w]+v) O(n*W), O(W)
LCS           match: diag + 1, else max(up, left)               O(n*m), O(n*m)
```

## Do it
Lab "DP drills": four functions, one per classic table: fewest coins, number of ways, 0/1 knapsack and LCS length. The program reads commands, one per line.
Fill in the TODOs in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`

## Check yourself
Take the 7-question quiz in quiz.yaml. Aim for 6/7 before moving on.

## Interview angle
- Say the recipe out loud: state, transition, base case, order, answer. Interviewers score the state sentence.
- Start from the brute-force recursion, point at the repeated calls, then add a memo. This shows you understand why DP is faster.
- Give the complexity as "number of states times work per state".
- Be ready to cut space: 2D to 1D, and explain the loop direction.
- AI-pair rounds: assistants often swap the coin loops or run knapsack upwards. Test with a tiny case you can count by hand.
- See interview.md for practice questions with model answers.
