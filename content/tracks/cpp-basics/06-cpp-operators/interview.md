# Interview: Operators

### Q: What is the result of 5 / 2 in C++, and how do you get 2.5?
**Mode:** no-ai

`5 / 2` is 2, because both sides are `int`. Integer division drops the decimal part. To get 2.5, one side must be a floating-point number (a number with a decimal part) before the division: `5.0 / 2`, or with variables `double(a) / b`, or `static_cast<double>(a) / b`.

`double(a / b)` is wrong, because the division is done first.

**Follow-ups:**
- What is `-7 / 2`? (-3. C++ cuts towards zero.)
- What is `-7 % 2`? (-1, because -7 is -3 * 2 - 1. So test for odd with `n % 2 != 0`, not with `n % 2 == 1`.)

### Q: What is the difference between i++ and ++i?
**Mode:** no-ai

Both add 1 to `i`. The difference is the value of the expression itself. `i++` gives the old value, `++i` gives the new one.

```cpp
int i = 5;
int a = i++;   // a = 5, i = 6
int b = ++i;   // b = 7, i = 7
```

On a line of its own there is no difference. For larger objects, `++i` can be cheaper because it does not have to keep a copy of the old value.

**Follow-ups:**
- What is `i = i++ + ++i`? (Do not write it. The behavior is undefined, in C and in C++: i is changed twice and nothing says which change comes first, so anything may happen. I would split it into single steps.)

### Q: How do you check if a number is even without %?
**Mode:** no-ai

`n / 2 * 2 == n` works: for an odd number the division loses the half, so multiplying back gives another number. There is also a bit test, `(n & 1) == 0`, which looks at the last binary digit. In normal code I use `n % 2 == 0`, because everyone reads it at once.

**Follow-ups:**
- How do you split 1234 into its first two and last two digits? (`1234 / 100` is 12 and `1234 % 100` is 34.)

### Q: An assistant wrote this percentage code. It always shows 0. Find the problem.
**Mode:** ai-pair

```cpp
int got = 45, total = 60;
double percent = got / total * 100;
cout << percent << "\n";
```

`got / total` is `45 / 60` with whole numbers, which is 0. Then `0 * 100` is 0. The `double` box on the left does not change how the right side is calculated.

Two fixes: `got * 100.0 / total` gives 75, or cast first with `double(got) / total * 100`. I prefer the first, because it is short and does the division last.

I would test with 45 of 60 (75), 60 of 60 (100), 1 of 3 (33.33), and ask what should happen for a total of 0.

**Follow-ups:**
- Why did the test 60 of 60 look fine? (60 / 60 is 1, so the bug is hidden. One easy test is not enough.)
