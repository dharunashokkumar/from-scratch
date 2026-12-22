# Interview: Variables

### Q: Swap two numbers. Show it with a third variable and without one.
**Mode:** no-ai

With a third variable:

```cpp
int a = 4, b = 9;
int temp = a;
a = b;
b = temp;
cout << a << " " << b << "\n";
```

Output:

```text
9 4
```

`temp` keeps the old `a` safe while `a` is overwritten.

Without a third variable, using sums:

```cpp
int a = 4, b = 9;
a = a + b;   // 13
b = a - b;   // 13 - 9 = 4
a = a - b;   // 13 - 4 = 9
cout << a << " " << b << "\n";
```

Output:

```text
9 4
```

I would use the first version in real work. It is easier to read, and `a + b` can become too large for an `int` in the second. C++ also has a ready-made `swap(a, b)`.

**Follow-ups:**
- What goes wrong if you write only `a = b; b = a;`? (Both end up with the old b.)
- What does the sum version do with negative numbers? (It works the same, as long as the sum fits.)

### Q: What is the difference between declaring, initializing and assigning a variable?
**Mode:** no-ai

- Declaring gives the compiler the type and the name: `int marks;`
- Initializing gives the first value at the moment the variable is made: `int marks = 80;`
- Assigning replaces the value later: `marks = 90;`

You declare a variable once, and you may assign it many times. A `const` variable must be initialized, because it can never be assigned later.

**Follow-ups:**
- What does `const int x;` give? (A compile error: uninitialized const.)
- Can you declare two variables with the same name in the same block? (No, the compiler reports a redeclaration.)

### Q: What is the value of an uninitialized local variable in C++?
**Mode:** no-ai

It is unknown. The variable gets a place in memory, and that place still has whatever bits were there before. Reading it is **undefined behaviour**, which means that the language gives no promise at all about the result. Many beginners say "zero" because they once saw a zero, but that was luck.

I avoid it by giving every variable a value on the line where I declare it, and I compile with `-Wall` so the compiler warns me.

**Follow-ups:**
- Is it the same for a global variable, one that is declared outside `main`? (No, those start at zero.)
- Why does C++ not fill the variable for you? (Speed: you pay only for what you ask for.)

### Q: An AI assistant wrote this to show the total bill after a price change. The customer says that the total is wrong. Why?
**Mode:** ai-pair

```cpp
int pen = 10;
int book = 40;
int total = pen + book;
book = 60;
cout << "Total: " << total << "\n";
```

Output:

```text
Total: 50
```

`total` was worked out when `book` was 40. A variable stores a value, not a formula, so changing `book` later does not update `total`. The right answer is 70.

The fix is to move `int total = pen + book;` below the price change. To check it, I trace the three boxes on paper after each line, then run the program with one more price to be sure.

**Follow-ups:**
- How would you explain this to someone who knows spreadsheets? (A spreadsheet cell holds a formula and updates itself. A C++ variable does not.)
- What test would have caught it? (Change a price and compare with a total worked out by hand.)
