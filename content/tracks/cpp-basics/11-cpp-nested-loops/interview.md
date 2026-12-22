# Interview: Nested loops

### Q: How do you solve a pattern question you have never seen?
**Mode:** no-ai

I make a table before I write code. For each row `r` I count the spaces at the front and the signs. Then I look for a rule that gives those numbers from `r` and `n`. For a pyramid with n = 4:

| r | spaces | stars |
|---|---|---|
| 1 | 3 | 1 |
| 2 | 2 | 3 |
| 3 | 1 | 5 |
| 4 | 0 | 7 |

The rules are `n - r` and `2 * r - 1`. The code is then always the same: an outer loop for the rows, one inner loop for the spaces, one for the signs, and one new line.

**Follow-ups:**
- How do you check your rule? (With the first row, the last row and n = 1.)

### Q: How many times does the inner line run?
**Mode:** no-ai

```cpp
for (int i = 0; i < n; i++)
    for (int j = i + 1; j < n; j++)
        count++;
```

For `i = 0` the inner loop runs n - 1 times, then n - 2, and at last 0 times. The sum is n * (n - 1) / 2. For n = 5 that is 10. This is the number of pairs, for example handshakes between 5 people. We say it is of order n squared.

**Follow-ups:**
- If n doubles, how much longer does it take? (About four times as long.)

### Q: How do you leave two nested loops when you have found something?
**Mode:** no-ai

`break` leaves only the inner loop. Three ways:

1. A flag: `bool found = false;`, and the outer loop also asks `!found`.
2. Put the search in a function and use `return`. This is the cleanest.
3. `goto` can jump out, but most teams do not want it.

**Follow-ups:**
- Why is the function better? (It has a name that explains the search, and there is no extra variable to check.)

### Q: An assistant wrote a right-aligned triangle. The output looks wrong. Find the mistake.
**Mode:** ai-pair

```cpp
for (int r = 1; r <= n; r++) {
    for (int s = 1; s <= n - r; s++) {
        cout << " ";
        for (int c = 1; c <= r; c++) {
            cout << "*";
        }
    }
    cout << "\n";
}
```

The star loop stands inside the space loop, so the stars are printed again after every space. The two loops must stand one after the other. A brace is in the wrong place.

You can see it in the last row: there `n - r` is 0, so the space loop does not run, and no stars appear at all.

I would check with n = 3, print dots instead of spaces to make them visible, and look at the last row first.

**Follow-ups:**
- How can you avoid such mistakes? (Write the plan as comments first: spaces, stars, new line. Then fill in each part.)
