---
id: cpp-placement-drill
title: "Placement drill, against the clock"
track: cpp-basics
level: 0
minutes: 45
prerequisites: [cpp-problem-solving]
skills: [timed-coding, output-questions, test-strategy]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Knowing C++ is one thing. Showing it in 60 minutes, with a clock on the screen and no friend beside you, is another. Many good students fail their first online test because they spend 45 minutes on one question. This last lesson of the track trains the exam itself: the time plan, the usual kinds of questions, and the traps.

## Picture
![diagram](diagram.d2)
One hour with three coding questions. The first five minutes are for reading all of them, and the last five are only for checking.

## 💡 Understand it simply

**🏠 Real-life picture**
You are in a supermarket and have ten minutes before it closes. You do not walk along each shelf. You look at your list, take the things that are near and easy, then the ones that need a search. If the shop has no fresh mint, you do not stand there for five minutes. You go on. Two minutes before closing time you are at the cash desk, because a full basket is worth nothing if you did not pay.

- reading all questions = looking at the whole list first (you know what is easy)
- easy question = milk near the door (take it at once)
- hard question = the fresh mint (search for it when the rest is in the basket)
- time limit per question = "two minutes per shelf" (then go on)
- submitting = paying at the desk (work that is not submitted does not count)
- hidden tests = the cashier who checks each item (also the ones that you forgot)

Tests differ from company to company, but these parts come up again and again:

```
PART                 WHAT YOU DO                       TIME FOR EACH
output question      say what the code prints          1 to 2 minutes
find the error       name the wrong line               1 to 2 minutes
easy coding          digits, primes, count letters     10 minutes
medium coding        arrays, strings, matrix           20 minutes
```

**🎬 What the program does, step by step**

One hour, three coding questions A, B and C. This is how a good hour goes:

```
MINUTE     WHAT YOU DO                                       SUBMITTED
0 to 5     read all three; A is easy, C is medium, B is hard  nothing
5 to 15    solve A, test, submit                              A
15 to 35   solve C: example, steps, code, tests, submit       A C
35 to 50   work on B with the simple, slow method             A C
50 to 55   B passes the small tests, submit it                A C B (part)
55 to 60   check A and C: edge cases, types, output text      A C B (part)
60         the clock stops                                    2 full, 1 part
```

If you start with B because it is the first one that looks interesting, the hour can end with nothing submitted at all.

## Learn

### 1. Know the small number questions
They are the warm-up in most tests. You should write each of them in under ten minutes, without help: prime, factorial, Fibonacci, reverse a number, palindrome, sum of digits, leap year. You have done them all in this track.

One that is still missing is the **greatest common divisor** (gcd): the largest number that divides both. For 12 and 18 it is 6. There is an old and very fast trick.

```cpp
#include <iostream>
using namespace std;

int gcd(int a, int b) {
    while (b != 0) {
        int rest = a % b;
        a = b;
        b = rest;
    }
    return a;
}

int main() {
    cout << gcd(12, 18) << "\n";
    cout << gcd(17, 5) << "\n";
    cout << 12 * 18 / gcd(12, 18) << "\n";
}
```

Output:

```text
6
1
36
```

The boxes go 12, 18, then 18, 12, then 12, 6, then 6, 0. The last line is the smallest common multiple (lcm): the product divided by the gcd.

### 2. Know the array patterns
Most array questions are one of five patterns. Name the pattern first, and the code is half written.

| The text says | Pattern |
|---|---|
| largest, smallest, second largest | best so far |
| how often, most frequent, missing | counting array, or sort |
| pair with a sum, reverse, palindrome | two pointers |
| in a row, streak | current and longest |
| sum from place i to place j | running sums |

The last one is new. Make a second array in which each box holds the sum of everything before it.

```cpp
#include <iostream>
#include <vector>
using namespace std;

int main() {
    vector<int> a = {4, 2, 7, 1, 5};
    vector<int> before = {0};
    for (int x : a) {
        before.push_back(before.back() + x);
    }
    cout << before[4] - before[1] << "\n";
    return 0;
}
```

Output:

```text
10
```

`before` is 0 4 6 13 14 19. The sum of the places 1 to 3 is 2 + 7 + 1 = 10, and we get it with one subtraction. For many questions about the same array, that saves a whole loop each time.

### 3. Know the string patterns
Strings use the same few ideas: walk and build a new text, count letters, or compare from both ends. Here is a favourite that needs two walks: the first letter that appears only once.

```cpp
#include <iostream>
#include <string>
using namespace std;

int main() {
    string s = "swiss";
    int count[26] = {};
    for (char c : s) {
        count[c - 'a']++;
    }
    char answer = '-';
    for (char c : s) {
        if (count[c - 'a'] == 1) {
            answer = c;
            break;
        }
    }
    cout << answer << "\n";
    return 0;
}
```

Output:

```text
w
```

The first walk counts. The second walk goes through the text again, in its own order, and stops at the first letter with the count 1.

Before you start, look at the text of the task: only small letters? Spaces too? If it does not say, treat capital letters and spaces with care, because a hidden test may contain them.

### 4. Output questions: be the computer
"What does this print?" looks easy and costs many marks. The authors hide small traps. Never answer from a feeling. Write the boxes down.

```cpp
#include <iostream>
using namespace std;

int main() {
    int a = 5, b = 2;
    int c = a / b * 2;
    int d = a++ + b;
    cout << a << " " << c << " " << d << "\n";
    for (int i = 0; i < 5; i += 2) {
        if (i == 2) {
            continue;
        }
        cout << i;
    }
    cout << "\n";
    return 0;
}
```

Output:

```text
6 4 7
04
```

Trap one: `a / b` is 2, so `c` is 4 and not 5. Trap two: `a++` gives the old value 5 and then raises `a`, so `d` is 7. Trap three: `continue` jumps to the step, and the loop goes on with 4.

Go line by line. You have about 90 seconds for such a question, and a small table needs only 60.

### 5. The trap list for quick questions
Read this list once more on the morning of the test.

| You see | Think of |
|---|---|
| `/` between two `int` values | the decimals are dropped |
| `if (x = 5)` | assignment, always true |
| `;` right after `for ( )`, `while ( )` or `if ( )` | empty body |
| `case` without `break` | falls through |
| a parameter without `&` | the original does not change |
| `<=` with an array size | one step too far |
| `static` inside a function | the value stays between the calls |
| `'5'` and `5` | the character has the number 53 |
| a variable without a start value | the output is not known |

If none of the answers fits, look at the types again. And if a question asks "how many times", check the first and the last round, not the middle.

### 6. Your hour, minute by minute
**The first 5 minutes.** Read everything. Mark each question as easy, medium or hard. Start with the easiest, not with the first.

**While you work.** Set a limit: 10 minutes for easy, 20 for medium. If the time is over and you have no plan, go on to the next one. If you have a plan, take 5 more minutes.

**Partial points.** Many platforms give points for each hidden test that passes. So a simple method with two loops, which is right for small inputs, is worth much more than an empty page. Submit it, and improve it only if there is time.

**The last 5 minutes.** No new code. Check that everything is submitted, that there are no debug prints and no prompts, and that the big sums are `long long`.

Rules differ, so read the page with the instructions: is there a minus for wrong answers in the quick questions? May you go back to an earlier part? Which language version is used?

### 7. A plan for the two weeks before
Reading solutions feels like learning, but it is not enough. You learn by writing, with a clock.

- **Days 1 to 4**: the number questions from this track, two each day, from an empty file. Then one array question.
- **Days 5 to 9**: two arrays, one string and five output questions each day. Write down each mistake in a small notebook.
- **Days 10 to 12**: every day one full hour with three questions, no phone, no search.
- **Days 13 and 14**: only your notebook with the mistakes, and one easy question to stay warm. Sleep well.

Stuck for 30 minutes at home? Read the idea of the solution, close it, and write the code yourself. Do the same question again three days later. If you can write it then without help, it belongs to you.

## Do it
Lab: **One hour, six questions**. Set a clock to 60 minutes. The time next to each task is your limit. Read all six first, and start with the ones that you find easy. When the hour is over, stop, and look at what is missing. Then finish the rest without the clock.
Edit `main.cpp`, then run the tests.

## Check yourself
Take the 7-question quiz with a limit of 10 minutes. These are output questions and traps, like in the real test.

## Interview angle
- After the test comes the talk. Be ready to explain each line that you submitted: "Why did you choose this?"
- If you know a faster way that you did not write, say it. It counts.
- Be honest about what you do not know, and say how you would find out.
- The interview part of this unit has the full answers.
