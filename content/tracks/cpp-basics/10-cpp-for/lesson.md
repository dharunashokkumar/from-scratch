---
id: cpp-for
title: "for, count with one line"
track: cpp-basics
level: 0
minutes: 25
prerequisites: [cpp-while]
skills: [for-loop, break-continue, prime-check]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
With `while` you must write three parts in three places, and it is easy to forget one. `for` puts all three in one line. It is the loop that you will write most often in your life. FizzBuzz, factorial and "is this number prime" are the classic placement questions, and each is one `for` loop.

## Picture
![diagram](diagram.d2)
Start runs once. Then the circle turns: question, body, step, and back to the question. When the answer is no, the loop is over.

## 💡 Understand it simply

**🏠 Real-life picture**
A runner has to run 3 rounds on a track. The coach holds a card with three lines: "Start with round 1. Go on while the round is 3 or less. After each round, add one." The runner looks at the card before every round. If the coach shouts "stop!", the runner leaves the track at once. If the coach shouts "skip!", the runner gives up this round and starts the next one.

- `for` = the training plan (all three rules on one card)
- first part = "start with round 1" (done once)
- second part = "while the round is 3 or less" (asked before every round)
- third part = "add one" (done after every round)
- `break` = "stop!" (leave the loop at once)
- `continue` = "skip!" (go to the next round)

The usual ways to count:

```
WRITTEN AS                       i GOES                 ROUNDS
for (int i = 1; i <= 5; i++)     1 2 3 4 5              5
for (int i = 0; i < 5; i++)      0 1 2 3 4              5
for (int i = 5; i >= 1; i--)     5 4 3 2 1              5
for (int i = 0; i <= 10; i += 5) 0 5 10                 3
```

**🎬 What the program does, step by step**

```
for (int i = 1; i <= 3; i++) {
    cout << i * 7 << " ";
}
cout << "end";

STEP         PART OF THE LOOP     BOX i     SCREEN
start        int i = 1            i=1
question     1 <= 3  yes          i=1
body         cout << 1 * 7        i=1       7
step         i++                  i=2       7
question     2 <= 3  yes          i=2       7
body         cout << 2 * 7        i=2       7 14
step         i++                  i=3       7 14
question     3 <= 3  yes          i=3       7 14
body         cout << 3 * 7        i=3       7 14 21
step         i++                  i=4       7 14 21
question     4 <= 3  no           i is gone 7 14 21
after        cout << "end"                  7 14 21 end
```

If you write `i < 3` instead of `i <= 3`, the last line 21 is missing.

## Learn

### 1. Three parts in one line
Here is the same loop twice, first with `while`, then with `for`.

```cpp
#include <iostream>
using namespace std;

int main() {
    int k = 1;
    while (k <= 3) {
        cout << k << " ";
        k++;
    }
    cout << "\n";
    for (int i = 1; i <= 3; i++) {
        cout << i << " ";
    }
    cout << "\n";
    return 0;
}
```

Output:

```text
1 2 3
1 2 3
```

Inside the brackets of `for` there are three parts with two semicolons between them: start; question; step. The step stands at the front, but it runs at the end of each round, after the body.

One small difference: `i` was made inside the `for`, so it lives only there. After the closing brace the name `i` is unknown. That is good, because the next loop can use the name `i` again.

### 2. Count in your own way
You decide where to start, when to stop, and how big the step is.

```cpp
#include <iostream>
using namespace std;

int main() {
    for (int i = 5; i >= 1; i--) {
        cout << i << " ";
    }
    cout << "\n";
    for (int even = 2; even <= 10; even += 2) {
        cout << even << " ";
    }
    cout << "\n";
    for (int x = 1; x <= 100; x *= 3) {
        cout << x << " ";
    }
    cout << "\n";
    return 0;
}
```

Output:

```text
5 4 3 2 1
2 4 6 8 10
1 3 9 27 81
```

When you count down, the question must turn around too: `i >= 1`. With `i <= 1` the first question for 5 is answered with no, and nothing happens at all.

Count down with the same care as up. Look at the last value and ask: should it be included? If yes, you need the `=` in `<=` or `>=`.

### 3. Multiply up: the factorial
The **factorial** of 5 is 1 × 2 × 3 × 4 × 5 = 120. People write it as 5!. It is a loop with a money box, but now we multiply.

```cpp
#include <iostream>
using namespace std;

int main() {
    int n = 0;
    cin >> n;
    long long result = 1;
    for (int i = 2; i <= n; i++) {
        result *= i;
    }
    cout << result << "\n";
    return 0;
}
```

When you type `5`, you get:

```text
120
```

Two details make this right. The box starts with 1, because 0 would keep everything at 0. And the type is `long long`, because factorials grow very fast: 13! no longer fits in an `int`, and 21! no longer fits even in a `long long`.

What about 0? By definition, 0! is 1. Our loop then runs zero times, and the answer is already 1. A good start value handles the special case for you.

### 4. One too many, one too few
The most common loop mistake has its own name: the **off-by-one error**.

```cpp
#include <iostream>
using namespace std;

int main() {
    int count = 0;
    for (int i = 0; i <= 5; i++) {
        count++;
    }
    cout << count << "\n";
    count = 0;
    for (int i = 0; i < 5; i++) {
        count++;
    }
    cout << count << "\n";
    return 0;
}
```

Output:

```text
6
5
```

From 0 to 5 there are six numbers, because 0 counts too. It is like a fence: for 5 gaps you need 6 posts.

Two safe habits for "do it n times":

- `for (int i = 1; i <= n; i++)` when you need the numbers 1 to n
- `for (int i = 0; i < n; i++)` for everything else

Programmers love the second form. You will see why when you learn arrays, because positions there start at 0. If in doubt, test the loop with n = 1 in your head: does it run exactly once?

### 5. break and continue
`break` leaves the loop at once. `continue` skips the rest of this round and goes to the step.

```cpp
#include <iostream>
using namespace std;

int main() {
    for (int i = 1; i <= 10; i++) {
        if (i % 3 == 0) {
            continue;
        }
        if (i == 8) {
            break;
        }
        cout << i << " ";
    }
    cout << "\n";
    return 0;
}
```

Output:

```text
1 2 4 5 7
```

3 and 6 are skipped by `continue`. At 8 the loop ends, so 9 and 10 are never reached.

`break` is made for searching: when you have found the thing, stop looking. You know the word from `switch`, where it also means "get out".

Be careful with `continue` in a `while` loop. If the step stands at the end of the body, `continue` jumps over it too, and the loop never ends. In a `for` loop the step always runs.

### 6. Is it a prime number?
A **prime** number is larger than 1 and can be divided only by 1 and itself: 2, 3, 5, 7, 11. To check a number, try to divide it by smaller ones. One clean division is enough to say no.

```cpp
#include <iostream>
using namespace std;

int main() {
    int n = 0;
    cin >> n;
    bool is_prime = n > 1;
    for (int d = 2; d * d <= n; d++) {
        if (n % d == 0) {
            is_prime = false;
            break;
        }
    }
    if (is_prime) {
        cout << n << " is prime\n";
    } else {
        cout << n << " is not prime\n";
    }
    return 0;
}
```

When you type `91`, you get:

```text
91 is not prime
```

91 is 7 × 13. The box `is_prime` is a **flag**: we start with "yes" and change it when we find a reason.

Why stop at `d * d <= n`? If 91 has a divisor larger than 10, then its partner is smaller than 10, and we have already met it. For a number near a million, that is about 1000 rounds and not a million.

### 7. for or while?
Both can do the same work. Choose the one that says best what you mean.

| Situation | Loop |
|---|---|
| I know the number of rounds: 10 times, from 1 to n | `for` |
| I stop when something happens: input ends, number is used up | `while` |
| It must run at least once | `do while` |

All three parts of a `for` are optional. `for (;;)` is a loop without a question, so it runs until a `break`. You will see it in other people's code, just like `while (true)`.

Do not change `i` inside the body of a `for`. The step in the first line already does it. Two places that change the counter are hard to follow, and one of them is usually a mistake.

## Do it
Lab: **Classic loops**. You print a multiplication table, FizzBuzz, all divisors of a number, count the primes up to n, and print the Fibonacci numbers.
Edit `main.cpp`, then run the tests. These five are real test questions, so try each one on paper first.

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- FizzBuzz is still asked. The trap is the order: the case "3 and 5" must come first.
- For the prime check, explain why you stop at the square root. That one sentence separates you from many others.
- Test every loop with n = 0 and n = 1.
- The interview part of this unit has the full answers.
