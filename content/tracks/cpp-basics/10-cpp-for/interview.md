# Interview: for loops

### Q: Write FizzBuzz and explain the order of the checks.
**Mode:** no-ai

```cpp
for (int i = 1; i <= n; i++) {
    if (i % 15 == 0) cout << "FizzBuzz\n";
    else if (i % 3 == 0) cout << "Fizz\n";
    else if (i % 5 == 0) cout << "Buzz\n";
    else cout << i << "\n";
}
```

The case for both comes first, because the first true condition ends the ladder. A number that is divisible by 3 and by 5 is divisible by 15, so one check is enough. I test 3, 5, 15 and 1.

**Follow-ups:**
- Another way without the first case? (Build a text: add "Fizz" if divisible by 3, add "Buzz" if divisible by 5, and print the number if the text is empty.)

### Q: How do you check if a number is prime? How fast is it?
**Mode:** no-ai

Numbers below 2 are not prime. Then I try the divisors `d` from 2 while `d * d <= n`. If one divides `n`, it is not prime, and I stop.

It is enough to go up to the square root, because divisors come in pairs. If one is larger than the root, its partner is smaller and was already tried. So the loop needs about √n rounds: 1000 for a million.

**Follow-ups:**
- What if `n` is close to 2 billion? (`d * d` can get too big for an `int`, so I use `long long` for `d`.)
- And if you need all primes up to a million? (Then a sieve is better: write all numbers down and cross out the multiples.)

### Q: What is the difference between break, continue and return?
**Mode:** no-ai

`break` leaves the nearest loop or `switch`. `continue` ends only the current round: a `for` goes to its step, a `while` goes to its question. `return` leaves the whole function, and in `main` that ends the program.

**Follow-ups:**
- How do you leave two loops at once? (Use a flag that the outer loop checks, or put the loops in a function and `return`.)

### Q: An assistant wrote a loop for the sum of 1 to n. What happens for n = 100000?
**Mode:** ai-pair

```cpp
int sum = 0;
for (int i = 1; i <= n; i++) {
    sum += i;
}
cout << sum << "\n";
```

The loop is right, but the type is not. The result is 5000050000, and that does not fit in an `int`. That is undefined behaviour: usually you see a wrong number without any error message, but C++ promises nothing.

Fix: `long long sum = 0;`. There is also a formula: `n * (n + 1) / 2`, and there the multiplication must be done in `long long` too.

I would test n = 0, 1, 10 (55) and the largest n that the task allows. The largest input is the test that people forget.

**Follow-ups:**
- Loop or formula in an interview? (Give the loop first, then mention the formula and that it needs no loop at all.)
