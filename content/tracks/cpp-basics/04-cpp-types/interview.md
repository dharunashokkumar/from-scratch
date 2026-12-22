# Interview: Types

### Q: Which basic data types does C++ have, and what are their sizes?
**Mode:** no-ai

The usual ones on a 64-bit machine today:

| Type | Usual size | Holds |
|---|---|---|
| `bool` | 1 byte | true or false |
| `char` | 1 byte | one symbol |
| `int` | 4 bytes | about -2.1 billion to 2.1 billion |
| `long long` | 8 bytes | about 9 followed by 18 zeros, both signs |
| `float` | 4 bytes | decimals, about 7 correct digits |
| `double` | 8 bytes | decimals, about 15 correct digits |

I add one careful sentence: the C++ standard fixes only minimum sizes, so the exact size depends on the compiler and the machine. `sizeof(int)` tells you the size in bytes.

**Follow-ups:**
- Is `string` a basic type? (No. It is a class from the standard library.)
- What is `sizeof(char)`? (Always 1, by definition.)

### Q: What happens when you add 1 to the largest int?
**Mode:** no-ai

The result does not fit. This is called overflow. For a signed type such as `int`, the C++ standard says it is undefined behaviour: the language promises nothing. In practice you often see the smallest negative number, -2147483648, because the bits wrap around, but you must not rely on it.

To avoid it I choose `long long` when a sum or a product can pass about 2 billion. The conversion must happen before the operation: in `long long s = a + b;` with two `int` values, the addition is already done in `int` and overflows first.

**Follow-ups:**
- What about `unsigned int`? (There the wrap-around is defined: after the largest value comes 0.)
- How do you spot overflow in test results? (Large inputs give negative or strangely small answers.)

### Q: Why does this program print 98 and not b?
**Mode:** no-ai

```cpp
char c = 'a';
cout << c + 1 << "\n";
```

Output:

```text
98
```

A `char` is stored as a number, and on today's computers `'a'` is 97 (the ASCII table). When a `char` takes part in a sum, C++ first turns it into an `int`. So `c + 1` is the `int` 98, and `cout` shows a number. To see the letter, put the result back into a `char`:

```cpp
char c = 'a';
char next = c + 1;
cout << next << "\n";
```

Output:

```text
b
```

**Follow-ups:**
- How do you turn the symbol `'7'` into the number 7? (`'7' - '0'`, because the digits follow one another in the table.)
- What is the distance between `'a'` and `'A'`? (32 in the ASCII table.)

### Q: An AI assistant chose these types for a payment screen. Review them.
**Mode:** ai-pair

```cpp
int amount = 499.99;
int phone = 98765;
char customer = 'R';
bool is_paid = "false";
cout << amount << " " << is_paid << "\n";
```

Output:

```text
499 1
```

It compiles, but every line has a problem:

1. `amount` loses the paise. Real payment systems often store whole paise in a `long long`, 49999, because a `double` cannot hold every decimal value exactly.
2. A phone number is not a number to calculate with. A zero or a + at the front would be lost, and most ten-digit numbers do not fit in an `int`. A `string` is right.
3. `customer` can hold only one letter. A name needs a `string`.
4. `"false"` in quotes is text, and C++ turns it into `true`. It must be `false` without quotes.

I would check with real values: an amount with decimals, a full phone number, a long name and an unpaid bill.

**Follow-ups:**
- Why does `"false"` become true? (The text is turned into an address in memory, and an address that is not zero counts as true.)
- What would you ask the assistant for? (A list of each field with its type and the reason, before any code.)
