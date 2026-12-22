---
id: cpp-debugging
title: "Find the bug, debugging step by step"
track: cpp-basics
level: 0
minutes: 25
prerequisites: [cpp-nested-loops]
skills: [debugging, dry-run, test-cases]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Nobody writes correct code all the time. People with twenty years of experience have bugs every day. The difference is that they have a method, and they do not guess. "Find the error in this program" is its own part in many placement tests. And in every coding test you will have to find your own mistakes, with a clock running.

## Picture
![diagram](diagram.d2)
Make the mistake appear again, make it small, look inside, change one thing, test again.

## 💡 Understand it simply

**🏠 Real-life picture**
The light in your room does not work. You do not break open all the walls. You check in order. Is there light in the other rooms? Yes, so the power is fine. Does this lamp work in another socket? Yes, so the lamp is fine. Now you know that it is the socket. Each check removes half of the possible reasons. Finding a bug works the same way.

- bug = the thing that is broken (the program does something else than you want)
- debugging = the search for the reason (check by check, no guessing)
- test case = one try with known input and known right answer
- dry run = you play the computer on paper (line by line, box by box)
- debug print = a small extra lamp in the wall (shows a value in the middle of the program)
- edge case = a strange but allowed input (0, 1, negative, very big, empty)

There are three kinds of trouble:

```
KIND            WHEN YOU SEE IT          EXAMPLE              WHAT TO DO
compile error   before the program runs  missing ;            read the first message
runtime error   the program crashes      divide by zero       find the last line that ran
wrong answer    it runs, result is bad   < instead of <=      dry run with a small input
```

**🎬 What the program does, step by step**

This program should add the even numbers from 1 to 4, so the right answer is 6. It shows 2. We play the computer:

```
int sum = 0;
for (int i = 1; i < 4; i++) {
    if (i % 2 == 0) { sum += i; }
}
cout << sum;

ROUND     i     i < 4 ?     even?     sum       WHAT WE WANTED
1         1     yes         no        0         0
2         2     yes         yes       2         2
3         3     yes         no        2         2
4         4     no, stop    -         2         4 should be added: sum 6
```

In round 4 the table and our wish are different for the first time, and there is the bug: `i < 4` should be `i <= 4`. Without the table you would change lines by luck and maybe add a second bug.

## Learn

### 1. Compile errors: the first one counts
A single missing sign can give ten messages. Start with the first one, because the others are often only a result of it.

```cpp
#include <iostream>
using namespace std;

int main() {
    int total = 0
    total = total + 5;
    cout << total << "\n";
    return 0;
}
```

This does not compile. The message says something like this:

```text
main.cpp:6:5: error: expected ',' or ';' before 'total'
```

Read it in pieces: file `main.cpp`, line 6, column 5, then what the compiler expected. Line 6 is `total = total + 5;`, and that line is fine. The `;` is missing at the end of line 5. The compiler noticed it only when it reached the next word. So always look at the named line and at the line above it.

Fix one thing, compile again, and read the new first message.

### 2. Warnings are free help
The option `-Wall` turns on the usual warnings. A program with warnings still runs, but a warning is often the bug you are looking for.

```cpp
#include <iostream>
using namespace std;

int main() {
    int apples = 7;
    int people = 2;
    double each = 0;
    each == apples / people;
    cout << each << "\n";
    return 0;
}
```

The compiler gives a warning: "statement has no effect". The output is:

Output:

```text
0
```

The fourth line compares with `==` and throws the answer away. It should store with a single `=`.

And after that fix the result is 3, not 3.5: there was a second bug behind the first one. You know it from the lesson on operators, because both sides are `int`. This happens often. So after every fix, run all your tests again.

### 3. A test case has a right answer
"It works" means nothing until you say for which input. A **test case** is an input together with the answer that you worked out yourself, before you run the program.

Take the task "largest of three numbers". One test is not enough:

| Input | Right answer | What it checks |
|---|---|---|
| 1 2 3 | 3 | the largest is last |
| 9 2 3 | 9 | the largest is first |
| 5 5 5 | 5 | equal values |
| -4 -2 -9 | -2 | all negative |

The last two are **edge cases**: allowed, but unusual. Most hidden tests in online exams are edge cases. For numbers, always think of 0, 1, a negative value, the largest allowed value, and the exact border in every condition.

### 4. The dry run: play the computer
Take a pencil. Make one column for each variable. Go through the code line by line, and write down each change. Do what the code says, not what you think it should do.

```cpp
#include <iostream>
using namespace std;

int main() {
    int n = 4;
    int result = 0;
    for (int i = 1; i <= n; i++) {
        result = result * i;
    }
    cout << result << "\n";
    return 0;
}
```

Output:

```text
0
```

The plan was the factorial of 4, so 24. The dry run shows the reason after one round:

```
          i    result
before    -    0
round 1   1    0 * 1 = 0
round 2   2    0 * 2 = 0
```

`result` can never leave 0. The start value must be 1.

Use a small input. A dry run with n = 4 takes one minute, and with n = 100 nobody finishes it. Interviewers often ask you to do this aloud.

### 5. Debug prints: look inside
When the program is too long for paper, let it tell you what is going on. Print the variables at important places.

```cpp
#include <iostream>
using namespace std;

int main() {
    int n = 352;
    int digits = 0;
    while (n > 0) {
        n /= 10;
        digits++;
        cout << "DEBUG n=" << n << " digits=" << digits << "\n";
    }
    cout << digits << "\n";
    return 0;
}
```

Output:

```text
DEBUG n=35 digits=1
DEBUG n=3 digits=2
DEBUG n=0 digits=3
3
```

Print the name and the value. A lonely 35 on the screen helps nobody.

Where to put the print? In the middle. If the values are right there, the bug is below. If they are wrong, it is above. Each print removes half of the program.

Remove all debug lines before you hand in your work, because extra output fails the test. Or use `cerr` instead of `cout`: it is a second way to the screen, and most test programs ignore it.

### 6. Crashes: find the last line that ran
A **runtime error** stops the program in the middle. For beginners the usual reasons are a division by zero, a position outside of an array, and a function that calls itself without end.

You can ask the compiler for a program that watches itself. Add this to the command:

```text
g++ -std=c++20 -g -fsanitize=address,undefined main.cpp -o main
```

This is called a **sanitizer**. The program gets slower, but it stops at the first bad action and tells you the line:

```text
main.cpp:7:18: runtime error: division by zero
main.cpp:9:15: runtime error: signed integer overflow
```

Without it, an overflow is silent, as you saw in the lesson on types. Use this option when you practise at home. Many online tests do not show you more than "runtime error", so train your eye for the usual reasons.

### 7. The list to check first
Nine out of ten beginner bugs are on this list. Go through it before you search for strange reasons:

| Sign | Usual reason |
|---|---|
| result is always 0 | whole-number division, or a product that starts with 0 |
| result is one off | `<` or `<=` mixed up |
| condition is always true | `=` in place of `==`, or `x == 1 \|\| 2` |
| huge or negative number | overflow, or a box without a start value |
| never ends | the loop has no step, or a `;` after `while ( )` |
| block always runs | a `;` after `if ( )`, or missing braces |
| old values from the round before | the box is not set back inside the outer loop |

One last rule: change only one thing at a time. If you change three things and it works, you do not know why. If it gets worse, you do not know which change was guilty. When you are stuck for more than 15 minutes, explain the code aloud to a friend, or even to a rubber duck. You will often hear the mistake yourself.

## Do it
Lab: **The repair shop**. Five small programs compile, but each one gives wrong answers. Find the reason with a dry run or debug prints, and change as little as possible.
Edit `main.cpp`, then run the tests. Remember to remove your debug prints.

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- When your code fails in an interview, stay calm and do a dry run aloud with a small input. That gives more points than fast guessing.
- Before you say "finished", name two edge cases and check them.
- "How do you debug?" Answer in steps: repeat it, make it small, look inside, fix one thing, test again.
- The interview part of this unit has the full answers.
