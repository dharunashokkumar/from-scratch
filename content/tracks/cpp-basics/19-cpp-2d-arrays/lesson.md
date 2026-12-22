---
id: cpp-2d-arrays
title: "Tables, arrays with rows and columns"
track: cpp-basics
level: 0
minutes: 30
prerequisites: [cpp-strings]
skills: [2d-arrays, matrix-operations, nested-loops]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A class has 30 students and 5 subjects. A cinema has rows and seats. A photo is a grid of dots. All of these are tables. "Add two matrices", "sum of the diagonal" and "transpose" are standard questions in placement tests and in the lab exam of nearly every college. You only need what you know: arrays, and a loop inside a loop.

## Picture
![diagram](diagram.d2)
A table with 3 rows and 4 columns. You name a box with two numbers: first the row, then the column.

## 💡 Understand it simply

**🏠 Real-life picture**
You have a cinema ticket: "row 1, seat 2". First you walk to the row, then you walk along the row to the seat. If you mix up the two numbers, you sit in front of a stranger. The rows and the seats are numbered from 0 here. To clean the hall, you walk along all seats of row 0, then of row 1, until the last row.

- 2D array = the whole cinema hall (rows and columns under one name)
- first index = the row on your ticket (up and down)
- second index = the seat on your ticket (left and right)
- `seat[1][2]` = row 1, seat 2 (one single box)
- outer loop = going from row to row (slow)
- inner loop = walking along the seats (fast)
- diagonal = the line from corner to corner (row number equal to seat number)

Which boxes do you want? For a square table with n rows:

```
YOU WANT              CONDITION          BOXES FOR n = 3
one full row r        r stays fixed      [r][0] [r][1] [r][2]
one full column c     c stays fixed      [0][c] [1][c] [2][c]
main diagonal         r == c             [0][0] [1][1] [2][2]
other diagonal        r + c == n - 1     [0][2] [1][1] [2][0]
border                r or c is 0 or n-1 all except [1][1]
```

**🎬 What the program does, step by step**

```
int a[2][3] = { {5, 1, 4},
                {2, 8, 3} };
int sum = 0;
for (int r = 0; r < 2; r++)
    for (int c = 0; c < 3; c++)
        sum += a[r][c];

ROUND    r    c    a[r][c]    sum
start    -    -    -          0
1        0    0    5          5
2        0    1    1          6
3        0    2    4          10
         c = 3 stops, next row
4        1    0    2          12
5        1    1    8          20
6        1    2    3          23
         c = 3 stops, r = 2 stops: the sum is 23
```

If you mix up the limits and write `r < 3` and `c < 2`, the loop reads row 2, which does not exist.

## Learn

### 1. Rows first, then columns
Two pairs of brackets make a table. The first number is always the row.

```cpp
#include <iostream>
using namespace std;

int main() {
    int marks[2][3] = {
        {70, 85, 60},
        {90, 45, 77}
    };
    cout << marks[0][1] << "\n";
    cout << marks[1][0] << "\n";
    marks[1][1] = 50;
    cout << marks[1][1] << "\n";
    return 0;
}
```

Output:

```text
85
90
50
```

`marks[1][0]` is the second student in the first subject.

Write `[1][0]`, never `[1, 0]`. The version with the comma means something else, and the compiler will complain.

The maths name for such a table is **matrix**. This one is a 2 by 3 matrix: 2 rows (students) and 3 columns (subjects).

### 2. Read and print a table
The plan is the one from the star patterns: the outer loop goes through the rows, the inner loop through one row.

```cpp
#include <iostream>
using namespace std;

int main() {
    int rows = 0, cols = 0;
    cin >> rows >> cols;
    int a[10][10] = {};
    for (int r = 0; r < rows; r++) {
        for (int c = 0; c < cols; c++) {
            cin >> a[r][c];
        }
    }
    for (int r = 0; r < rows; r++) {
        for (int c = 0; c < cols; c++) {
            cout << a[r][c] * 10 << " ";
        }
        cout << "\n";
    }
    return 0;
}
```

When you type `2 3` `1 2 3` `4 5 6`, you get:

```text
10 20 30
40 50 60
```

We build a table of 10 by 10 and use only the part we need.

The new line comes after the inner loop, once per row. Use the names `r` and `c`, not `i` and `j`. Then you see at once if you wrote `a[c][r]` by mistake.

### 3. Sum of each row, sum of each column
For the sum of a row, the row stays and the column moves. For a column it is the other way round, so the loops change places.

```cpp
#include <iostream>
using namespace std;

int main() {
    int a[2][3] = {{5, 1, 4}, {2, 8, 3}};
    for (int r = 0; r < 2; r++) {
        int sum = 0;
        for (int c = 0; c < 3; c++) {
            sum += a[r][c];
        }
        cout << "row " << r << ": " << sum << "\n";
    }
    for (int c = 0; c < 3; c++) {
        int sum = 0;
        for (int r = 0; r < 2; r++) {
            sum += a[r][c];
        }
        cout << "column " << c << ": " << sum << "\n";
    }
    return 0;
}
```

Output:

```text
row 0: 10
row 1: 13
column 0: 7
column 1: 9
column 2: 7
```

Look where `int sum = 0;` stands: inside the outer loop, before the inner loop. Each row needs a fresh box. If you make it before both loops, row 1 shows 23, because the 10 from row 0 is still in it.

A check for free: the sum of all rows (23) must be equal to the sum of all columns (23).

### 4. The two diagonals
In a square table, the **main diagonal** goes from the top left to the bottom right. There the row and the column are equal. One loop is enough.

```cpp
#include <iostream>
using namespace std;

int main() {
    int n = 3;
    int a[3][3] = {{1, 2, 3}, {4, 5, 6}, {7, 8, 9}};
    int main_sum = 0;
    int other_sum = 0;
    for (int i = 0; i < n; i++) {
        main_sum += a[i][i];
        other_sum += a[i][n - 1 - i];
    }
    cout << main_sum << " " << other_sum << "\n";
    return 0;
}
```

Output:

```text
15 15
```

The main diagonal has 1, 5 and 9. The other one has 3, 5 and 7. When the row goes down by one, the column goes left by one: 2, 1, 0. The formula `n - 1 - i` gives exactly that.

A common question: "Add both diagonals." If n is odd, the middle box belongs to both. Count it only once: here 15 + 15 - 5 = 25. Interviewers wait to see if you notice it.

### 5. Transpose: swap rows and columns
The **transpose** of a matrix turns its rows into columns. The box `[r][c]` moves to `[c][r]`.

```cpp
#include <iostream>
using namespace std;

int main() {
    int a[2][3] = {{1, 2, 3}, {4, 5, 6}};
    int t[3][2] = {};
    for (int r = 0; r < 2; r++) {
        for (int c = 0; c < 3; c++) {
            t[c][r] = a[r][c];
        }
    }
    for (int r = 0; r < 3; r++) {
        for (int c = 0; c < 2; c++) {
            cout << t[r][c] << " ";
        }
        cout << "\n";
    }
    return 0;
}
```

Output:

```text
1 4
2 5
3 6
```

The new table has 3 rows and 2 columns, so its size is turned around too.

For a square table you can do it without a second table: swap `a[r][c]` with `a[c][r]`. But only for the boxes above the diagonal, with `c` starting at `r + 1`. If you swap all boxes, each pair is swapped twice, and nothing has changed. You know that trap from reversing an array.

### 6. A vector of vectors
A table that gets its size while the program runs is a vector in which each element is a row, again a vector.

```cpp
#include <iostream>
#include <vector>
using namespace std;

int main() {
    int rows = 2, cols = 3;
    vector<vector<int>> g(rows, vector<int>(cols, 0));
    g[1][2] = 8;
    cout << g.size() << " rows, " << g[0].size() << " columns\n";
    for (const vector<int>& row : g) {
        for (int x : row) {
            cout << x << " ";
        }
        cout << "\n";
    }
    return 0;
}
```

Output:

```text
2 rows, 3 columns
0 0 0 
0 0 8 
```

Read the long line from the inside. `vector<int>(cols, 0)` is one row with zeros. The outside says: take `rows` copies of that row.

A function with the parameter `const vector<vector<int>>& g` needs no sizes, because `g.size()` is the number of rows and `g[0].size()` is the number of columns. In online tests, tables almost always come in this form.

### 7. Look at the neighbours
In games and pictures you often need the boxes next to a box. At the border, some neighbours do not exist. Check before you look.

```cpp
#include <iostream>
#include <vector>
using namespace std;

int main() {
    vector<vector<int>> g = {{1, 0, 1}, {0, 0, 1}, {1, 1, 0}};
    int rows = g.size(), cols = g[0].size();
    int r = 0, c = 1;
    int count = 0;
    if (r > 0 && g[r - 1][c] == 1) { count++; }
    if (r < rows - 1 && g[r + 1][c] == 1) { count++; }
    if (c > 0 && g[r][c - 1] == 1) { count++; }
    if (c < cols - 1 && g[r][c + 1] == 1) { count++; }
    cout << count << "\n";
    return 0;
}
```

Output:

```text
2
```

The box `[0][1]` is in the top row, so it has no neighbour above. The left and the right neighbour are 1, and the one below is 0.

Here the short circuit of `&&` protects you. If `r > 0` is false, C++ does not look at `g[r - 1][c]`. The check must stand on the left side. This small pattern is the base of many harder questions, such as finding islands on a map.

## Do it
Lab: **The matrix**. You write four functions: the sum of both diagonals, add two matrices, multiply two matrices, and rotate a square matrix by 90 degrees to the right.
Edit `main.cpp`, then run the tests. Draw a 2 by 2 example for each task before you write.

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- Say "row r, column c" aloud while you write. It prevents the most common mistake.
- For both diagonals, mention the middle box of an odd size without being asked.
- Matrix multiplication needs three loops. Know when it is allowed: columns of A equal rows of B.
- The interview part of this unit has the full answers.
