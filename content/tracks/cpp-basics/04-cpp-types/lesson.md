---
id: cpp-types
title: Types, the right box for each value
track: cpp-basics
level: 0
minutes: 20
prerequisites: [cpp-variables]
skills: [data-types, overflow, char-vs-string]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A price has a decimal part, a name is text, and a phone number has ten digits. If you put them in the wrong kind of box, the program does not stop. It quietly cuts, breaks or mixes the value, and a bank loses money. "Which data types do you know, and how big are they?" is asked in almost every fresher interview.

## Picture
![diagram](diagram.d2)
Five kinds of boxes, an example value for each, and the size in bytes. A **byte** is a small unit of memory. A bigger box can hold bigger or more exact values.

## 💡 Understand it simply

**🏠 Real-life picture**
Think of the containers in a kitchen. An egg tray has round holes: it holds whole eggs, never half an egg. A milk bottle has marks on the side, so it can hold 1.5 litres. A ring box holds one tiny thing. A long string bag holds a whole row of things. A light switch has only two positions. You choose the container by what goes in.

- type = the kind of container (decides what fits)
- `int` = egg tray (whole numbers only)
- `double` = milk bottle (numbers with a decimal part)
- `char` = ring box (exactly one letter or symbol)
- `string` = string bag (text of any length)
- `bool` = light switch (only true or false)

The boxes you need for this whole track:

```
TYPE        HOLDS               EXAMPLE          USUAL SIZE
int         whole number        -7               4 bytes
long long   big whole number    9876543210       8 bytes
double      decimal number      49.75            8 bytes
char        one symbol          'A'              1 byte
bool        true or false       true             1 byte
string      text                "Ravi"           depends on text
```

**🎬 What the program does, step by step**

```cpp
#include <iostream>
#include <string>
using namespace std;

int main() {
    double price = 49.75;
    int rupees = price;
    char grade = 'A';
    string name = "Ravi";
    bool paid = true;
    cout << name << " " << grade << "\n";
    cout << price << " " << rupees << "\n";
    cout << paid << "\n";
    return 0;
}
```

```
LINE                     WHAT IS IN THE BOX
double price = 49.75;    price  = 49.75
int rupees = price;      rupees = 49      (.75 was cut off)
char grade = 'A';        grade  = A
string name = "Ravi";    name   = Ravi
bool paid = true;        paid   = true
cout name, grade         screen: Ravi A
cout price, rupees       screen: 49.75 49
cout paid                screen: 1        (true is shown as 1)
```

If you put a price in an `int`, the paise are lost without any error message.

## Learn

### int, for whole numbers
`int` holds whole numbers: positive, negative and zero. Use it for things that you count: students, days, marks without decimals.

```cpp
#include <iostream>
using namespace std;

int main() {
    int students = 62;
    int temperature = -4;
    cout << students << "\n";
    cout << temperature << "\n";
    return 0;
}
```

Output:

```text
62
-4
```

Write numbers without commas: `100000`, not `1,00,000`. The compiler would read the commas as something else.

An `int` normally uses 4 bytes. That gives it a limit: it can hold values from about minus 2.1 billion to plus 2.1 billion. One billion is 1,000,000,000. That is plenty for marks, but not for a ten-digit phone number.

### double, for numbers with a decimal part
`double` holds numbers such as 3.5, 0.01 or 98.6. Use it for prices, heights and averages.

```cpp
#include <iostream>
using namespace std;

int main() {
    double height = 1.68;
    int cut = 9.99;
    double whole = 5;
    cout << height << "\n";
    cout << cut << "\n";
    cout << whole << "\n";
    return 0;
}
```

Output:

```text
1.68
9
5
```

Look at `cut`. An `int` cannot keep the decimal part, so the part after the point is thrown away. It is not rounded: 9.99 becomes 9 and not 10.

`whole` is still a `double`. `cout` simply does not show a decimal part when it is zero. In the next lesson you will learn how to show exactly two decimals.

There is also `float`, a smaller and less exact cousin. Prefer `double`.

### char, for exactly one symbol
`char` is short for character. It holds one letter, one digit or one sign, written in **single quotes**.

```cpp
#include <iostream>
using namespace std;

int main() {
    char grade = 'B';
    char sign = '+';
    int code = grade;
    cout << grade << sign << "\n";
    cout << code << "\n";
    return 0;
}
```

Output:

```text
B+
66
```

Why 66? Computers store only numbers, so every symbol has a number in a table called **ASCII**. `'A'` is 65, `'B'` is 66, `'a'` is 97 and `'0'` is 48. In a `char` box the number is shown as a letter. In an `int` box the same number is shown as a number.

So `'7'` and `7` are different: the first is a symbol with the code 55, the second is a number.

### string, for text
A `string` holds text of any length, in **double quotes**. Add `#include <string>` at the top when you use it.

```cpp
#include <iostream>
#include <string>
using namespace std;

int main() {
    string first = "Anu";
    string last = "Kumar";
    string full = first + " " + last;
    cout << full << "\n";
    string a = "10";
    string b = "20";
    cout << a + b << "\n";
    return 0;
}
```

Output:

```text
Anu Kumar
1020
```

With strings, `+` means "join". That is why `"10"` and `"20"` give `1020` and not 30: they are text, and the computer does not look inside.

A phone number can be a `string` too. You never add two phone numbers, and a string keeps a zero at the front.

### Single quotes or double quotes?
This mix-up gives scary messages. Here text is in single quotes:

```cpp
#include <iostream>
#include <string>
using namespace std;

int main() {
    string name = 'Ravi';
    cout << name << "\n";
    return 0;
}
```

The compiler says:

```text
main.cpp:6:19: warning: character constant too long for its type
main.cpp:6:19: error: conversion from 'int' to non-scalar type
```

Do not try to understand every word. Read the line number, go to line 6, and compare it with a line that works. Four letters sit in quotes that are made for one letter.

| You write | It is |
|---|---|
| `'A'` | a `char`, one symbol |
| `"A"` | text that has one letter |
| `A` | the name of a variable |

### bool, for yes or no
A `bool` has only two values, `true` and `false`. The name comes from the mathematician George Boole. Use it for questions with a yes or no answer: is the bill paid, is the user logged in.

```cpp
#include <iostream>
using namespace std;

int main() {
    bool is_paid = true;
    bool is_member = false;
    cout << is_paid << "\n";
    cout << is_member << "\n";
    return 0;
}
```

Output:

```text
1
0
```

`cout` shows true as 1 and false as 0. Do not put `true` in quotes: `"true"` would be text.

A good name for a `bool` sounds like a question, such as `is_paid`. You will use these values all the time when your programs start to make decisions, three lessons from now.

### When the number is too big
Every box has a limit. If a result does not fit in an `int`, we call it **overflow**. `long long` is a bigger box for whole numbers, up to about 9 followed by 18 zeros.

```cpp
#include <iostream>
using namespace std;

int main() {
    int a = 2000000000;
    int wrong = a + a;
    long long b = 2000000000;
    long long right = b + b;
    cout << wrong << "\n";
    cout << right << "\n";
    return 0;
}
```

Output:

```text
-294967296
4000000000
```

A negative total from two positive numbers is the typical sign of overflow. C++ does not promise any special result here, and it gives no error message. So think before you choose: money in paise, populations and big sums need `long long`. Coding tests love this trap.

## Do it
Lab: **Pick the right box**. The program reads five kinds of values into the wrong types, so they get damaged. You change the types until every value survives.
Edit `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main`

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- Say the usual sizes with care: "`int` is 4 bytes on most machines today". The C++ standard only promises a minimum.
- Overflow is a favourite follow-up: "What happens if you add 1 to the biggest `int`?"
- Know the difference between `'A'`, `"A"` and 65.
- The interview part of this unit has the full answers.
