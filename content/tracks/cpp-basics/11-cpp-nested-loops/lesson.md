---
id: cpp-nested-loops
title: "A loop inside a loop, and patterns"
track: cpp-basics
level: 0
minutes: 25
prerequisites: [cpp-for]
skills: [nested-loops, patterns, counting-steps]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Print a triangle of stars" sounds like a game. It is one of the most common first questions in campus tests, because it shows in two minutes if you really understand loops. The same idea, a loop inside a loop, is also how programs walk through tables, seats in a cinema, and the dots of a picture.

## Picture
![diagram](diagram.d2)
The outer loop chooses the row. For each row, the inner loop runs through all columns. Then a new line starts.

## 💡 Understand it simply

**🏠 Real-life picture**
Look at a clock with an hour hand and a minute hand. For every single step of the hour hand, the minute hand makes a full round. The hour is 1, and the minutes run from 0 to 59. Then the hour becomes 2, and the minutes start again at 0. An outer loop is the hour hand. An inner loop is the minute hand.

- outer loop = the hour hand (moves slowly, one step at a time)
- inner loop = the minute hand (runs completely for each step of the hour)
- row = one line on the screen (made by one round of the outer loop)
- column = one place in that line (made by one round of the inner loop)
- `cout << "\n"` after the inner loop = turning to the next line of the page

The shapes differ only in the limit of the inner loop:

```
INNER LOOP                            SHAPE FOR 3 ROWS      STARS PER ROW
for (int c = 1; c <= n; c++)          square                3 3 3
for (int c = 1; c <= r; c++)          growing triangle      1 2 3
for (int c = 1; c <= n - r + 1; c++)  shrinking triangle    3 2 1
```

**🎬 What the program does, step by step**

```
for (int r = 1; r <= 3; r++) {
    for (int c = 1; c <= r; c++) {
        cout << "*";
    }
    cout << "\n";
}

ROW         INNER LOOP                                SCREEN, THIS LINE
r=1         c=1 star, c=2 stop                        *
            new line
r=2         c=1 star, c=2 star, c=3 stop              **
            new line
r=3         c=1 star, c=2 star, c=3 star, c=4 stop    ***
            new line
r=4         4 <= 3 is no, the outer loop stops
```

If you put `cout << "\n"` inside the inner loop, every star stands on its own line and the triangle is gone.

## Learn

### 1. The inner loop starts again each time
A loop body can contain any code, so it can contain another loop. That is called a **nested loop**.

```cpp
#include <iostream>
using namespace std;

int main() {
    for (int hour = 1; hour <= 2; hour++) {
        for (int minute = 0; minute <= 2; minute++) {
            cout << hour << ":" << minute << "  ";
        }
        cout << "next hour\n";
    }
    return 0;
}
```

Output:

```text
1:0  1:1  1:2  next hour
2:0  2:1  2:2  next hour
```

While `hour` stays at 1, `minute` goes through all its values. Then `hour` becomes 2, and the line `int minute = 0` runs again. So the minutes start at 0 again.

The two loops need two different names. If you use `i` in both, the inner one hides the outer one, and the code becomes very hard to read. For shapes, `r` for row and `c` for column are good names.

### 2. Rows and columns
Think of the screen as squared paper. You cannot go back up: you print line by line, from left to right.

```cpp
#include <iostream>
using namespace std;

int main() {
    int rows = 0, cols = 0;
    cin >> rows >> cols;
    for (int r = 1; r <= rows; r++) {
        for (int c = 1; c <= cols; c++) {
            cout << "#";
        }
        cout << "\n";
    }
    return 0;
}
```

When you type `3 5`, you get:

```text
#####
#####
#####
```

Say it in words before you write it: "For each row: print the signs of that row, then go to a new line."

That sentence is the plan for every pattern. The outer loop always counts the rows. The inner loop prints one row. Exactly one `"\n"` comes after the inner loop. From now on, only the inside of the row changes.

### 3. How many signs are in row r?
For a triangle, the rows are not equally long. Make a small table on paper first. Take the triangle with 1, 2, 3 and 4 stars:

| row r | stars |
|---|---|
| 1 | 1 |
| 2 | 2 |
| 3 | 3 |

So row `r` has `r` stars, and that is the limit of the inner loop. Now an upside-down triangle with n = 4:

```cpp
#include <iostream>
using namespace std;

int main() {
    int n = 4;
    for (int r = 1; r <= n; r++) {
        int stars = n - r + 1;
        for (int c = 1; c <= stars; c++) {
            cout << "*";
        }
        cout << "\n";
    }
    return 0;
}
```

Output:

```text
****
***
**
*
```

Row 1 has 4 stars, and row 4 has 1. The formula `n - r + 1` gives exactly that: 4 - 1 + 1 = 4 and 4 - 4 + 1 = 1. Always check your formula with the first row and with the last row.

### 4. First spaces, then stars
If a shape stands on the right side, the empty places on the left are signs too: spaces. You print them with their own loop.

```cpp
#include <iostream>
using namespace std;

int main() {
    int n = 4;
    for (int r = 1; r <= n; r++) {
        for (int s = 1; s <= n - r; s++) {
            cout << ".";
        }
        for (int c = 1; c <= r; c++) {
            cout << "*";
        }
        cout << "\n";
    }
    return 0;
}
```

Output:

```text
...*
..**
.***
****
```

We print dots here, so that you can see and count them. Change `"."` to `" "`, and they become invisible.

Now there are two inner loops, one after the other, in the same row. First all the spaces of the row, then all the stars. Row 1 has 3 spaces and 1 star. Row 4 has 0 spaces and 4 stars.

For a pyramid, keep the loop for the spaces and change the number of stars. Find the rule with the paper table: 1, 3, 5, 7. You need it in the lab.

### 5. Numbers in the pattern
Instead of a star, you can print `r`, `c`, or something that you calculate from both.

```cpp
#include <iostream>
using namespace std;

int main() {
    int n = 3;
    for (int r = 1; r <= n; r++) {
        for (int c = 1; c <= n; c++) {
            cout << r * c << " ";
        }
        cout << "\n";
    }
    for (int r = 1; r <= n; r++) {
        for (int c = 1; c <= r; c++) {
            cout << r << " ";
        }
        cout << "\n";
    }
    return 0;
}
```

Output:

```text
1 2 3
2 4 6
3 6 9
1
2 2
3 3 3
```

How do you choose? Look at one row of the wanted output. If all numbers in the row are equal, print `r`. If the row counts 1, 2, 3, print `c`. If the counting goes on from row to row, use a third box, `int next = 1;`, that you make before both loops. Print it and add 1 each time.

### 6. How much work is it?
Two loops inside each other multiply their rounds.

```cpp
#include <iostream>
using namespace std;

int main() {
    int steps = 0;
    for (int a = 1; a <= 100; a++) {
        for (int b = 1; b <= 100; b++) {
            steps++;
        }
    }
    cout << steps << "\n";
    return 0;
}
```

Output:

```text
10000
```

100 rounds outside times 100 rounds inside gives 10,000. With 1000 it is a million. With 100,000 it is ten billion, and that takes far too long for a test with a limit of one second.

A rough rule: a computer does about 100 million simple steps in a second. Look at the largest `n` in the task before you write a loop in a loop. For `n` up to a few thousand, two loops are fine. Above that, look for a smarter way.

### 7. break leaves only one loop
`break` ends the loop in which it stands, and not the one around it.

```cpp
#include <iostream>
using namespace std;

int main() {
    for (int r = 1; r <= 3; r++) {
        for (int c = 1; c <= 5; c++) {
            if (c == 3) {
                break;
            }
            cout << r << c << " ";
        }
        cout << "| ";
    }
    cout << "\n";
    return 0;
}
```

Output:

```text
11 12 | 21 22 | 31 32 |
```

In every row the inner loop stops at `c == 3`. But the outer loop goes on with the next row.

If you want to leave both, use a flag: a `bool found = false;` before the loops. Set it to `true` when you break, and ask `r <= 3 && !found` in the outer loop. When you learn functions in the next lessons, you will have an easier way: `return` leaves everything at once.

## Do it
Lab: **Star shapes**. You print a hollow square, a triangle, a pyramid, a triangle with running numbers, and a diamond. Draw each shape on squared paper first and write the number of signs next to each row.
Edit `main.cpp`, then run the tests. Spaces at the end of a line do not matter, but spaces at the front do.

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- For a pattern question, first say how many spaces and how many signs row `r` has. Then write the code.
- "How often does the inner body run?" Learn to answer with a formula such as n * n or n * (n + 1) / 2.
- Keep the plan: outer loop for rows, inner loop for one row, one new line at the end.
- The interview part of this unit has the full answers.
