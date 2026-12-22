# Interview: Tables and matrices

### Q: How do you multiply two matrices? When is it possible?
**Mode:** no-ai

It is possible when the number of columns of A is equal to the number of rows of B. The result has the rows of A and the columns of B.

```cpp
for (int r = 0; r < rowsA; r++)
    for (int c = 0; c < colsB; c++)
        for (int k = 0; k < colsA; k++)
            result[r][c] += a[r][k] * b[k][c];
```

For one box I walk along row `r` of A and down column `c` of B, multiply the pairs and add them. The result must start with zeros. For two n by n matrices it takes n × n × n steps.

**Follow-ups:**
- Is A times B the same as B times A? (Usually not. Sometimes only one of them is possible.)

### Q: Rotate a square matrix by 90 degrees without a second matrix.
**Mode:** no-ai

Two easy steps: first transpose it, then reverse each row.

```
1 2 3      1 4 7      7 4 1
4 5 6  ->  2 5 8  ->  8 5 2
7 8 9      3 6 9      9 6 3
```

For the transpose I swap `a[r][c]` and `a[c][r]` only for `c > r`. Then I call `reverse(row.begin(), row.end())` for each row.

**Follow-ups:**
- And to the left? (Transpose, then reverse the order of the rows, not the rows themselves.)

### Q: How is a 2D array stored in memory?
**Mode:** no-ai

Row after row, in one line. This is called **row-major order**. For `int a[3][4]`, the element `a[r][c]` has the position `r * 4 + c`.

That is why it is faster to walk along the rows than down the columns: the computer loads neighbouring values together. It is also the reason why a function parameter needs the number of columns: `void f(int a[][4], int rows)`.

**Follow-ups:**
- Is a `vector<vector<int>>` also one block? (No. Each row is a separate block, and the outer vector knows where the rows are.)

### Q: An assistant wrote a transpose for a 2 by 3 matrix. It crashes, or shows wrong numbers. Find the bug.
**Mode:** ai-pair

```cpp
vector<vector<int>> t(2, vector<int>(3));
for (int r = 0; r < 2; r++)
    for (int c = 0; c < 3; c++)
        t[c][r] = a[r][c];
```

The result has the wrong size. The transpose of 2 by 3 has 3 rows and 2 columns, but `t` has 2 rows. For `c = 2`, `t[2]` does not exist. It must be `t(3, vector<int>(2))`.

With a square matrix the bug cannot be seen, so I always test with a matrix that is not square. I would also ask the assistant to take the sizes from `a.size()` and `a[0].size()`, and I would use `.at()` or a sanitizer while testing.

**Follow-ups:**
- What about a matrix with 0 rows? (`a[0]` does not exist then. The function must check `a.empty()` first.)
