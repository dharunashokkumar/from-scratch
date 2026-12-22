---
id: cpp-while
title: "while, repeat until it is done"
track: cpp-basics
level: 0
minutes: 25
prerequisites: [cpp-logic-switch]
skills: [while-loop, accumulator, digit-loops]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Printing the numbers from 1 to 3 takes three lines. Printing them up to a million would take a million lines, unless you can say "repeat". That is a **loop**. Computers are strong because they repeat small steps without getting tired. Reverse a number, count digits, add up a list: all of these test questions are one small loop.

## Picture
![diagram](diagram.d2)
The program asks a question. While the answer is yes, it does the work and comes back to the question. When the answer is no, it goes on below.

## 💡 Understand it simply

**🏠 Real-life picture**
You climb stairs with your eyes closed. Before each step you feel with your foot: "Is there one more step?" If yes, you go up one step and count it. Then you feel again. When there is no step, you stop and walk on. You did not need to know at the start how many steps there are.

- loop = climbing the stairs (the same move again and again)
- condition = feeling with your foot (asked before every step)
- body `{ }` = going up one step (the work of one round)
- round = one step (also called an iteration)
- counter = the number that you say in your head (it changes in every round)
- infinite loop = stairs without an end (you never arrive)

The two kinds in this lesson:

```
WRITTEN AS               ASKS THE QUESTION     CONSEQUENCE
while (question) {...}   before each round     may run zero times
do {...} while (q);      after each round      runs at least once
```

**🎬 What the program does, step by step**

```
int i = 1;
int sum = 0;
while (i <= 3) {
    sum = sum + i;
    i = i + 1;
}
cout << sum;

MOMENT        QUESTION i <= 3 ?    BOXES AFTER THE ROUND    SCREEN
before        -                    i=1  sum=0
round 1       1 <= 3  yes          i=2  sum=1
round 2       2 <= 3  yes          i=3  sum=3
round 3       3 <= 3  yes          i=4  sum=6
stop          4 <= 3  no           i=4  sum=6
cout          -                    i=4  sum=6               6
```

If you forget the line `i = i + 1`, then `i` stays 1, the answer is always yes, and the program never ends.

## Learn

### 1. An if that comes back
`while` looks like `if`. The difference: after the closing brace, the program jumps back to the question.

```cpp
#include <iostream>
using namespace std;

int main() {
    int i = 1;
    while (i <= 3) {
        cout << "Round " << i << "\n";
        i++;
    }
    cout << "Finished\n";
    return 0;
}
```

Output:

```text
Round 1
Round 2
Round 3
Finished
```

Change the 3 to 1000, and you get a thousand lines from the same code.

The question is asked before every round, also before the first one. If `i` starts at 10, the first answer is no. Then the body runs zero times, and only "Finished" appears.

`i` is the usual name for a counter. It comes from "index". In small loops, everybody understands it.

### 2. Every loop needs three things
Look for these three parts in each loop that you write or read:

1. **Start**: give the counter its first value, before the loop.
2. **Question**: how long do we go on?
3. **Step**: change the counter inside the body, so that the answer becomes "no" one day.

```cpp
#include <iostream>
using namespace std;

int main() {
    int fuel = 10;
    while (fuel > 0) {
        cout << fuel << " ";
        fuel -= 3;
    }
    cout << "\n" << fuel << "\n";
    return 0;
}
```

Output:

```text
10 7 4 1
-2
```

The start is 10, the question is `fuel > 0`, and the step is "minus 3".

See that `fuel` ends at -2 and never hits 0. With the question `fuel != 0`, this loop would jump over 0 and run on. That is why `>` and `<` are safer than `!=` in a loop.

### 3. The loop that never ends
If the answer never becomes "no", you have an **infinite loop**. Here are two ways to get one. Do not run them.

```cpp
int i = 1;
while (i <= 3) {
    cout << i << "\n";
}

while (i <= 3); {
    i++;
}
```

The first loop has no step, so it shows 1 without end. In the second, the semicolon after the brackets is the body: an empty one. The program does "nothing" for ever and never reaches the braces.

If it happens on your own computer, press Ctrl and C together in the terminal. In an online test you see "time limit exceeded" (TLE). That means: your program took too long. An infinite loop is the first thing to look for.

### 4. Collect a result: the money box
Adding many values needs a box that lives outside the loop. Each round drops something into it. We call it an **accumulator**.

```cpp
#include <iostream>
using namespace std;

int main() {
    int n = 0;
    cin >> n;
    int sum = 0;
    int i = 1;
    while (i <= n) {
        sum += i;
        i++;
    }
    cout << sum << "\n";
    return 0;
}
```

When you type `5`, you get:

```text
15
```

That is 1 + 2 + 3 + 4 + 5.

Two places matter. `int sum = 0;` stands before the loop. If you put it inside, the box is emptied in every round. And `cout` stands after the loop. Inside, it would show every step on the way.

For adding, the start value is 0. For multiplying it must be 1, because anything times 0 is 0.

### 5. Walk through the digits
You know the pair `% 10` (last digit) and `/ 10` (remove it). In a loop, it handles a number of any length.

```cpp
#include <iostream>
using namespace std;

int main() {
    int n = 0;
    cin >> n;
    int sum = 0;
    while (n > 0) {
        int digit = n % 10;
        sum += digit;
        n /= 10;
    }
    cout << sum << "\n";
    return 0;
}
```

When you type `472`, you get:

```text
13
```

Follow the boxes:

```
            digit   sum   n
before      -       0     472
round 1     2       2     47
round 2     7       9     4
round 3     4       13    0
stop        n > 0 is false
```

The digits come from right to left. At the end `n` is 0: the number is used up. If you need it later, copy it first: `int copy = n;`.

### 6. Read until there is nothing left
Often you do not know how many numbers will come. There are two usual ways. In the first, a special value says "stop", for example 0.

The second way reads until the input ends. `cin >> x` can itself be the question: it counts as true if a value was read.

```cpp
#include <iostream>
using namespace std;

int main() {
    int x = 0;
    int count = 0;
    int sum = 0;
    while (cin >> x) {
        count++;
        sum += x;
    }
    cout << count << " numbers, sum " << sum << "\n";
    return 0;
}
```

When you type `4 9 7`, you get:

```text
3 numbers, sum 20
```

Round 4 finds nothing to read. So the condition is false, and the loop stops.

In a coding test the input ends by itself. On your own keyboard, you must say "the end": press Ctrl and D on Linux and Mac, or Ctrl and Z and then Enter on Windows.

### 7. do while: first act, then ask
Sometimes the work must be done at least once. `do` puts the question at the end.

```cpp
#include <iostream>
using namespace std;

int main() {
    int pin = 0;
    int tries = 0;
    do {
        cin >> pin;
        tries++;
    } while (pin != 1234);
    cout << "Open after " << tries << " tries\n";
    return 0;
}
```

When you type `1111 9999 1234`, you get:

```text
Open after 3 tries
```

You cannot check the PIN before somebody has typed one. So first read, then ask.

Look at the semicolon after `while (pin != 1234);`. Here it is needed, because it ends the whole `do` statement.

There is one more good use. How many digits does 0 have? One. A normal digit loop with `while (n > 0)` runs zero times for 0 and says zero digits. With `do`, the body runs once, and the answer is right.

## Do it
Lab: **Loops with numbers**. You write a countdown, count the digits of a number, reverse a number, check for a palindrome, and find the largest value in a list that ends with 0.
Edit `main.cpp`, then run the tests. If a test runs very long, look for a missing step.

## Check yourself
Take the 7-question quiz. Write a small table with the boxes for each "what does this print" question.

## Interview angle
- "Reverse a number" and "sum of digits" are the two most common loop questions for freshers.
- Say the three parts of your loop aloud: start, question, step.
- "What is the difference between while and do while?" Answer: zero rounds are possible, or at least one.
- The interview part of this unit has the full answers.
