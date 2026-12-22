---
id: cpp-functions
title: "Functions: give a job a name"
track: cpp-basics
level: 0
minutes: 25
prerequisites: [cpp-debugging]
skills: [functions, return-values, function-calls]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Until now all your code lived inside `main`. That works for 20 lines. At 200 lines you get lost, and you copy the same lines again and again. A **function** is a small piece of code with a name. You write it once and use it as often as you like. Almost every coding test says "complete the function", so this is a skill you need on day one.

## Picture
![diagram](diagram.d2)
Follow the arrows. `main` sends the number 4 to `square`. `square` does its job and sends 16 back. `main` was waiting, and now it continues.

## 💡 Understand it simply

**🏠 Real-life picture**
Think of a juice shop. The juice maker knows one job: make juice. You give a slip that says "2 oranges". He works behind the counter, and you wait. Then he hands you a glass. You do not need to know how he cut the fruit. Tomorrow you can come back with a slip that says "5 oranges", and the same man does the same job again.

- function = the juice maker (knows how to do one job)
- function name = his name on the counter (how you ask for him)
- definition = his recipe card (the steps, written once)
- call = handing over the slip (now the work really starts)
- parameter = the blank on the slip, "___ oranges" (a name for what will come in)
- argument = the number you write in the blank, 2 (the real value)
- return value = the glass he hands back (the answer)
- `void` = the shop's cleaner (does work, hands nothing back)

A function can take something or nothing, and give back something or nothing:

```
SHAPE                      PLAIN MEANING                  CONSEQUENCE
int square(int n)          takes a number, gives one      use the answer: int b = square(4);
void greet(string name)    takes a name, gives nothing    just call it:   greet("Anu");
int readAge()              takes nothing, gives a number  still needs the empty ( )
void line()                takes nothing, gives nothing   just call it:   line();
```

**🎬 What the program does, step by step**

```
int square(int n) {            int main() {
    int answer = n * n;            int a = 4;
    return answer;                 int b = square(a);
}                                  cout << b + square(3);
                               }

LINE                      STATE AFTER IT
program starts            it always starts in main, not at the top of the file
int a = 4;                main: a=4
square(a) is called       main waits.  square: n=4 (a copy of a)
int answer = n * n;       main waits.  square: n=4, answer=16
return answer;            16 goes back. n and answer are gone
int b = square(a);        main: a=4, b=16
square(3) is called       main waits.  square: n=3
int answer = n * n;       main waits.  square: n=3, answer=9
return answer;            9 goes back. n and answer are gone
cout << b + square(3);    16 + 9, the screen shows 25
end of main               program ends
```

What if you forget to call the function? Then nothing happens: a recipe card on the wall makes no juice.

## Learn

### 1. The problem: the same lines again and again
Say you want a line of stars above and below a title. Without functions you write the same loop twice.

```cpp
#include <iostream>
using namespace std;

int main() {
    for (int i = 0; i < 10; i++) cout << "*";
    cout << "\n";
    cout << "MY MARKS\n";
    for (int i = 0; i < 10; i++) cout << "*";
    cout << "\n";
}
```

Output:

```text
**********
MY MARKS
**********
```

It works, but now change 10 stars to 12. You must fix two places. If you forget one, you have a **bug** (a mistake in the program). With 20 copies you would surely forget one. We want to write the loop once, give it a name, and use the name.

### 2. Your first function
Here the loop gets the name `line`.

```cpp
#include <iostream>
using namespace std;

void line() {
    for (int i = 0; i < 10; i++) cout << "*";
    cout << "\n";
}

int main() {
    line();
    cout << "MY MARKS\n";
    line();
}
```

Output:

```text
**********
MY MARKS
**********
```

Two new things happened:

1. The **definition**: `void line() { ... }`. It teaches the computer the job. Nothing runs yet.
2. The **call**: `line();`. It says "do that job now".

`void` means "this function gives nothing back". The round brackets `( )` are needed even when they are empty. The brackets are how C++ knows you want to call a function.

### 3. Parameters: blanks that you fill in
A function that always draws 10 stars is a bit stiff. Let the caller choose. We put a blank in the brackets.

```cpp
#include <iostream>
using namespace std;

void line(int count, char symbol) {
    for (int i = 0; i < count; i++) cout << symbol;
    cout << "\n";
}

int main() {
    line(5, '*');
    line(8, '-');
}
```

Output:

```text
*****
--------
```

`count` and `symbol` are **parameters**: names for what will come in. The values `5` and `'*'` are **arguments**: the real things you send. They are matched by position. The first argument goes to the first parameter, the second goes to the second. Each parameter needs its own type, so `(int a, b)` is wrong and `(int a, int b)` is right.

### 4. return: hand the answer back
Most functions work something out and give it back. The keyword is `return`.

```cpp
#include <iostream>
using namespace std;

int add(int a, int b) {
    return a + b;
}

int main() {
    int total = add(10, 5);
    cout << total << "\n";
    cout << add(total, 1) * 2 << "\n";
}
```

Output:

```text
15
32
```

The word before the name, here `int`, is the **return type**: the kind of value that comes back. When the call finishes, imagine that the whole text `add(10, 5)` is rubbed out and `15` is written there. That is why you can store it, print it, or use it inside a bigger sum. In the second line, `add(15, 1)` becomes 16, and 16 * 2 is 32.

### 5. return also stops the function
When the computer reaches `return`, it leaves the function at once. Lines after it do not run.

```cpp
#include <iostream>
using namespace std;

string result(int marks) {
    if (marks >= 40) {
        return "pass";
    }
    return "fail";
}

int main() {
    cout << result(75) << "\n";
    cout << result(20) << "\n";
}
```

Output:

```text
pass
fail
```

For 75, the `if` is true, so "pass" goes back and the last line is never reached. For 20, the `if` is skipped, so "fail" goes back. We do not even need `else`.

Make sure that every path ends in a `return`. If a function promises an `int` but reaches its closing brace without one, the caller gets a value nobody chose. The compiler warns you about this when you use `-Wall`.

### 6. Printing is not returning
This is the most common mix-up for beginners. Look at both side by side.

```cpp
#include <iostream>
using namespace std;

void showDouble(int n) { cout << n * 2 << "\n"; }
int getDouble(int n) { return n * 2; }

int main() {
    showDouble(7);
    getDouble(7);
    int x = getDouble(7) + 1;
    cout << x << "\n";
}
```

Output:

```text
14
15
```

- `showDouble` puts 14 on the screen. The program cannot use that 14 again.
- `getDouble(7);` alone on a line gives 14 back, and nobody catches it. The screen stays quiet.
- `getDouble(7) + 1` uses the answer. This is the useful one.

When a coding test says "return the sum", do not `cout` it. The hidden tests look at the value you return.

### 7. Order in the file
C++ reads your file from top to bottom. It must have heard of a function before you call it. You have two choices: write the function above `main`, or write a **prototype** above `main`. A prototype is only the first line of the function, ending with a semicolon.

```cpp
#include <iostream>
using namespace std;

int cube(int n);

int main() {
    cout << cube(3) << "\n";
}

int cube(int n) {
    return n * n * n;
}
```

Output:

```text
27
```

The prototype says "a function like this exists, you will see the body later". Without it, and with `cube` below `main`, the compiler says `'cube' was not declared in this scope`. In small programs, just put your functions above `main`.

### 8. Small functions build bigger ones
A function may call another function. That is how large programs stay easy to read.

```cpp
#include <iostream>
using namespace std;

bool isEven(int n) {
    return n % 2 == 0;
}

int countEven(int from, int to) {
    int count = 0;
    for (int i = from; i <= to; i++) {
        if (isEven(i)) count++;
    }
    return count;
}

int main() {
    cout << countEven(1, 9) << "\n";
}
```

Output:

```text
4
```

The even numbers from 1 to 9 are 2, 4, 6 and 8. Notice `isEven`: it returns a `bool`, which is true or false, so it fits right inside an `if`.

Good habits: one function does one job, and its name says what the job is. If you need the word "and" to describe it, split it.

## Do it
Lab: **Four small functions**. You complete `square`, `isEven`, `bigger` and `sumTo`. `main` is already written: it reads commands, calls your functions and prints what they return. So do not print inside your functions.

## Check yourself
Take the quiz. If you mix up "print" and "return", read chunk 6 once more.

## Interview angle
- Freshers get asked "What is a function and why do we use it?", then "parameter or argument?".
- "What is `void`?" and "What does `main` return?" are common warm-up questions.
- In coding rounds, read the function's first line with care: it tells you what comes in and what must go back.
