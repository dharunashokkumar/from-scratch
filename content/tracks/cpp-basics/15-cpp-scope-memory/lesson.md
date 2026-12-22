---
id: cpp-scope-memory
title: "Where variables live: scope and the call stack"
track: cpp-basics
level: 0
minutes: 25
prerequisites: [cpp-parameters-reference]
skills: [scope, call-stack, recursion-basics]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Variable was not declared in this scope" is one of the first errors every beginner sees. This lesson explains it. You will also see what the computer really does when one function calls another. That picture, the **call stack**, is needed for debugging, for recursion, and for half of the memory questions in interviews.

## Picture
![diagram](diagram.d2)
Read it from the bottom up. `main` started first, so its sheet lies at the bottom. `lunch` was called by `main`, and `tea` was called by `lunch`. Only the top sheet is being worked on.

## 💡 Understand it simply

**🏠 Real-life picture**
You are at a desk with a pile of rough sheets. For every function call you take a fresh sheet and put it on top of the pile. You write that function's variables on it. If the function calls another function, a new sheet goes on top, and the sheet below has to wait. When a function finishes, you throw the top sheet away. Everything written on it is gone. Then you continue on the sheet below.

- call stack = the pile of sheets (only the top one is active)
- stack frame = one sheet (the variables of one call)
- local variable = something written on a sheet (gone when the sheet is thrown away)
- scope = the part of the page where a name can be used (between its `{` and `}`)
- global variable = a notice board on the wall (every sheet can see it, until the program ends)
- `static` local variable = a small diary kept in the drawer (only one function uses it, but it is not thrown away)
- stack overflow = the pile touches the ceiling (too many calls inside calls, the program crashes)

Three places for a variable:

```
KIND             WRITTEN                 LIVES UNTIL               WHO CAN USE IT
local            int x; in a function    the closing } is reached  only that block
static local     static int x; inside    the program ends          only that function
global           int x; outside all      the program ends          everybody below it
```

**🎬 What the program does, step by step**

```
void tea()   { int cups = 2; cout << "tea "; }
void lunch() { int plates = 3; tea(); cout << plates << " "; }
int main()   { int money = 100; lunch(); cout << money; }

EVENT                     PILE, bottom to top                               SCREEN
main starts               [main: money=100]
lunch() is called         [main: money=100] [lunch: plates=3]
tea() is called           [main: money=100] [lunch: plates=3] [tea: cups=2]
tea prints                (same pile)                                       tea
tea ends                  [main: money=100] [lunch: plates=3]
lunch prints plates       (same pile)                                       tea 3
lunch ends                [main: money=100]
main prints money         (same pile)                                       tea 3 100
main ends                 (empty)
```

What if you try to use `cups` in `main`? The compiler refuses, because `cups` is written on a different sheet, and that sheet is already gone.

## Learn

### 1. A variable lives inside its braces
The part of the program where a name can be used is its **scope**. It starts at the line that creates the variable and ends at the closing `}` of the same block.

```cpp
#include <iostream>
using namespace std;

int main() {
    if (true) {
        int bonus = 5;
        cout << bonus << "\n";
    }
    cout << bonus << "\n";
}
```

This does not compile. The error is `'bonus' was not declared in this scope`. The variable was born inside the `if` block, and it died at that block's `}`. The last line is outside.

The fix is to create the variable before the block, in the bigger scope: write `int bonus = 0;` above the `if`, and only `bonus = 5;` inside. The same is true for `for (int i = 0; ...)`: that `i` does not exist after the loop.

### 2. An inner name can hide an outer one
You may use the same name again in an inner block. Then you have two boxes, and the inner one hides the outer one. This is called **shadowing**.

```cpp
#include <iostream>
using namespace std;

int main() {
    int total = 10;
    {
        int total = 99;
        cout << total << "\n";
    }
    cout << total << "\n";
}
```

Output:

```text
99
10
```

Inside the block, `total` means the nearest one, 99. After the `}`, that box is gone, and the outer 10 is visible again.

Shadowing is allowed, but it is a common cause of bugs. The mistake is one extra word: `int total = total_so_far;` makes a new box, while `total = total_so_far;` changes the old one. Write the type only once, when you create the variable.

### 3. The call stack: a pile of sheets
Each call gets its own sheet, called a **stack frame**. This program prints when it enters and leaves each function.

```cpp
#include <iostream>
using namespace std;

void tea() {
    cout << "  tea starts\n";
    cout << "  tea ends\n";
}

void lunch() {
    cout << " lunch starts\n";
    tea();
    cout << " lunch ends\n";
}

int main() {
    cout << "main starts\n";
    lunch();
    cout << "main ends\n";
}
```

Output:

```text
main starts
 lunch starts
  tea starts
  tea ends
 lunch ends
main ends
```

The last one to start is the first one to end. This order is called **LIFO**: last in, first out. A debugger shows you exactly this pile under the name "call stack". It tells you which function called which.

### 4. Global variables: the notice board
A variable created outside all functions is **global**. Every function below it can read it and change it.

```cpp
#include <iostream>
using namespace std;

int visitors = 0;

void enter() {
    visitors = visitors + 1;
}

int main() {
    enter();
    enter();
    cout << visitors << "\n";
}
```

Output:

```text
2
```

It looks handy, but use it rarely. In a program with 50 functions, any of them could change `visitors`, and you would have to search all 50 when the number is wrong. Passing values as parameters keeps the path clear. One place where a global is fine is a constant that never changes, such as `const int MAX_MARKS = 100;`.

Another difference: a global `int` starts at 0. A local `int` without a value starts with garbage, so always give it one.

### 5. static: a local that remembers
Sometimes one function must remember something between calls. The word `static` does that.

```cpp
#include <iostream>
using namespace std;

void count() {
    static int calls = 0;
    int normal = 0;
    calls++;
    normal++;
    cout << "calls " << calls << ", normal " << normal << "\n";
}

int main() {
    count();
    count();
    count();
}
```

Output:

```text
calls 1, normal 1
calls 2, normal 1
calls 3, normal 1
```

`static int calls = 0;` runs only the first time. After that the box stays alive, and each call continues with the old value. `normal` is on the sheet, so it is new in each call. Nobody outside `count` can touch `calls`. This makes it safer than a global.

### 6. A function can call itself
This is called **recursion**. It sounds strange, but on the pile it is simple: every call gets its own new sheet.

```cpp
#include <iostream>
using namespace std;

void countDown(int n) {
    if (n == 0) {
        cout << "Go!\n";
        return;
    }
    cout << n << "\n";
    countDown(n - 1);
}

int main() {
    countDown(3);
}
```

Output:

```text
3
2
1
Go!
```

There were four sheets: n=3, n=2, n=1 and n=0. Every recursive function needs two parts:

1. The **base case**: the point where it stops. Here it is `n == 0`.
2. The step that calls itself with a **smaller** problem. Here it is `n - 1`.

### 7. Recursion that gives back an answer
Factorial is the classic. 4! means 4 * 3 * 2 * 1. It is also 4 times 3!, so the function can ask itself for the smaller answer.

```cpp
#include <iostream>
using namespace std;

int factorial(int n) {
    if (n <= 1) return 1;
    return n * factorial(n - 1);
}

int main() {
    cout << factorial(4) << "\n";
}
```

Output:

```text
24
```

The sheets pile up first, and then the answers come back:

```
factorial(4) waits for factorial(3)
  factorial(3) waits for factorial(2)
    factorial(2) waits for factorial(1)
      factorial(1) returns 1
    factorial(2) returns 2 * 1 = 2
  factorial(3) returns 3 * 2 = 6
factorial(4) returns 4 * 6 = 24
```

### 8. When the pile gets too high
The stack has a limit, often 8 MB on Linux. Imagine `countDown` without its base case. It would call itself with 3, 2, 1, 0, -1, -2 and never stop. Each call adds one more sheet. After many thousands of sheets the space is full, and the program crashes. This is a **stack overflow**. On Linux you usually see `Segmentation fault`.

So when a recursive function crashes, check two things:

1. Is there a base case, and does it `return`?
2. Does each call really get closer to it?

There is a second, much larger area of memory called the **heap**. Things that grow, like the `vector` and the `string` you meet soon, keep their data there. You do not need to manage it yourself now.

## Do it
Lab: **Sheets, diaries and self-calls**. One function has a shadowing bug to fix, one needs `static`, and two need recursion.

## Check yourself
Take the quiz. For each recursion question, draw the pile of sheets.

## Interview angle
- "Local, global and static: what is the difference?" is asked in nearly every fresher C or C++ interview.
- "What is recursion? What happens without a base case?" Use the words base case and stack overflow.
- Output questions with a `static` counter are very common in written tests.
