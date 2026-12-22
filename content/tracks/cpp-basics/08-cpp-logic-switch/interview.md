# Interview: Logic and switch

### Q: Write the leap year check and explain it.
**Mode:** no-ai

```cpp
bool leap = (year % 4 == 0 && year % 100 != 0) || year % 400 == 0;
```

Divisible by 4 is the base rule. Full hundreds are taken out, and hundreds that can be divided by 400 come back in. I test four years, one for each path: 2024 (leap), 2023 (not), 1900 (not), 2000 (leap).

**Follow-ups:**
- Do you need the brackets? (No, `&&` is worked out before `||`. I keep them for the reader.)

### Q: What is short circuit evaluation?
**Mode:** no-ai

C++ works out `&&` and `||` from left to right and stops when the result is known. If the left side of `&&` is false, the right side is not run. If the left side of `||` is true, the right side is not run.

It is useful for protection: `if (n != 0 && total / n > 5)` never divides by zero. It can also surprise you: in `if (a > 0 && ++count > 3)`, `count` does not grow when `a > 0` is false.

**Follow-ups:**
- Do `&` and `|` do the same? (No. They work on the bits of numbers and always use both sides.)

### Q: When do you prefer switch over if and else if?
**Mode:** no-ai

`switch` when one whole number or `char` is compared with many fixed values, such as a menu choice. It is easy to read, and the compiler can turn it into a direct jump. `if` when I need ranges, strings, decimals or several variables.

The danger of `switch` is a missing `break`: the program then falls through into the next case. Sometimes that is wanted, for example when two cases share the same code.

**Follow-ups:**
- Where may `default` stand? (Anywhere, but the end is normal. The switch jumps to it when no case fits. A case above it without `break` can also fall into it.)
- How do you mark a fall through that you really want? (With `[[fallthrough]];`, so that the compiler does not warn.)

### Q: An assistant wrote this check for a weekend. It says "weekend" every day. Why?
**Mode:** ai-pair

```cpp
if (day == 6 || 7) {
    cout << "weekend\n";
}
```

The condition is read as `(day == 6) || (7)`. The number 7 is not zero, so it counts as true, and the whole condition is always true. Fix: `day == 6 || day == 7`.

I would test a day that must not match, for example 3. A test with only 6 and 7 passes and hides the bug. I would also compile with `-Wall -Wextra` and read the warnings, and ask what day 0 or 9 should do.

**Follow-ups:**
- How would you write "not weekend"? (`day != 6 && day != 7`. The `||` becomes `&&` when you turn it around.)
