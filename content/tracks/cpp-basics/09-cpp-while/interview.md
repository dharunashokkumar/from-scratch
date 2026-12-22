# Interview: while loops

### Q: What is the difference between while and do while?
**Mode:** no-ai

`while` asks before each round, so the body may run zero times. `do while` asks after each round, so the body runs at least once. I use `do while` when the first action must happen before I can check anything: show a menu, or read a PIN.

**Follow-ups:**
- Which one needs a semicolon at the end? (`do { } while (x);` needs it. After a normal `while (x)` it would be a bug.)

### Q: Reverse a number. What can go wrong?
**Mode:** no-ai

```cpp
long long reversed = 0;
while (n > 0) {
    reversed = reversed * 10 + n % 10;
    n /= 10;
}
```

In each round I take the last digit with `% 10`, push it into the result, and remove it from `n`. For 472: 2, then 27, then 274.

Three things can go wrong. The loop destroys `n`, so I keep a copy if I need it. A result such as 9999999991 does not fit in an `int`, so `reversed` is a `long long`. And negative numbers skip the loop, so I must ask how to treat them.

**Follow-ups:**
- What is the reverse of 1200? (21, because a number has no zeros at the front. If zeros matter, treat the input as text.)

### Q: How many times does this loop run?
**Mode:** no-ai

```cpp
int n = 100;
while (n > 1) {
    n /= 2;
}
```

The values are 100, 50, 25, 12, 6, 3, 1. So it runs 6 times. Halving is very fast: for a million it is only 19 rounds. We say the number of rounds grows with the **logarithm** of `n`.

**Follow-ups:**
- What happens with `while (n > 0) { n -= 2; }` and n = 5? (5, 3, 1, -1: it runs 3 times.)

### Q: An assistant wrote a loop to average numbers until 0 is typed. The average is wrong. Find it.
**Mode:** ai-pair

```cpp
int x = 1, sum = 0, count = 0;
while (x != 0) {
    cin >> x;
    sum += x;
    count++;
}
cout << sum / count << "\n";
```

The 0 that means "stop" is also counted. For `4 8 0` the sum is 12, but `count` is 3, so it shows 4 instead of 6. The question is asked only at the start of the next round.

There is a second bug: `sum / count` drops the decimals.

Fix: read once before the loop, and read again as the last line of the body. Then the 0 never reaches `sum` or `count`. Divide with `double(sum) / count` (and make `sum` a `long long` if the numbers can be big), and check that `count` is not 0. I test with `4 8 0`, `5 0` and only `0`.

**Follow-ups:**
- Another way to write it? (`while (cin >> x && x != 0)`. It also stops when the input ends.)
