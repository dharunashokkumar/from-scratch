---
id: cpp-operators
title: "Operators, do the maths"
track: cpp-basics
level: 0
minutes: 25
prerequisites: [cpp-input-output]
skills: [arithmetic, integer-division, modulo]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Bills, averages, change at a shop, the last digit of a number: all of it is small maths. C++ does maths almost like school, with one big surprise. 7 / 2 gives 3, not 3.5. That single line breaks more beginner programs than anything else, and test makers know it.

## Picture
![diagram](diagram.d2)
17 sweets are shared by 5 children. `/` tells how many each child gets. `%` tells how many are left over.

## 💡 Understand it simply

**🏠 Real-life picture**
You have 17 sweets and 5 children. You give every child the same number, and you do not cut a sweet. Each child gets 3. Two sweets stay in your hand. The computer does exactly this when it divides two `int` values.

- `/` between whole numbers = sweets per child (3, never 3.4)
- `%` = sweets left in your hand (2)
- `/` with a `double` = sharing juice (you can pour 3.4 glasses)
- brackets `( )` = "do this first" (just as in school)
- `+=` = dropping more coins into the same money box (the old amount stays, more is added)

All the signs for this lesson:

```
SIGN   MEANING              EXAMPLE      RESULT
+      add                  17 + 5       22
-      subtract             17 - 5       12
*      multiply             17 * 5       85
/      divide               17 / 5       3     (whole numbers: the rest is dropped)
/      divide               17.0 / 5     3.4   (one double is enough)
%      remainder            17 % 5       2     (only for whole numbers)
```

**🎬 What the program does, step by step**

```
LINE                          WORK                 BOXES AFTER IT
int sweets = 17;                                   sweets=17
int children = 5;                                  sweets=17 children=5
int each = sweets / children; 17 / 5 = 3           each=3
int left = sweets % children; 17 - 3 * 5 = 2       each=3 left=2
sweets += 3;                  17 + 3 = 20          sweets=20
left = sweets % children;     20 - 4 * 5 = 0       sweets=20 left=0
cout << each << left;                              screen: 30
```

Look at `each`: it is still 3, although 20 / 5 is 4. If you want the new value, you must calculate it again.

## Learn

### 1. The four signs you know
`+` and `-` look as in school. Multiplication is `*`, and division is `/`.

```cpp
#include <iostream>
using namespace std;

int main() {
    int pens = 4;
    int price = 12;
    int total = pens * price;
    cout << total << "\n";
    cout << total - 8 << "\n";
    cout << "Pay " << total + 5 << " rupees\n";
    return 0;
}
```

Output:

```text
48
40
Pay 53 rupees
```

The signs are called **operators**. A piece of code that has a value, such as `pens * price`, is called an **expression**.

You must always write the `*`. In school, 4(12) means 4 times 12. In C++ it is an error. And there is no sign for "to the power of": `^` exists, but it does something very different. For a square, write `n * n`.

Notice that `total - 8` does not change `total`. It only calculates a value and shows it. A box changes only when you assign to it.

### 2. Whole numbers divide without decimals
If both sides of `/` are `int`, the result is an `int`. The decimal part is dropped, not rounded.

```cpp
#include <iostream>
using namespace std;

int main() {
    cout << 7 / 2 << "\n";
    cout << 99 / 100 << "\n";
    cout << 10 / 5 << "\n";
    double half = 1 / 2;
    cout << half << "\n";
    return 0;
}
```

Output:

```text
3
0
2
0
```

The last one hurts. `half` is a `double`, so why is it 0? Because the right side is worked out first. `1 / 2` has two whole numbers, so it is 0. Only then the 0 is put into the `double` box. The box comes too late to help.

Dividing by zero is worse. With whole numbers, `5 / 0` has no answer, and the program normally crashes. When the divisor comes from the user, you will soon learn to check it first.

### 3. Get the decimals back
One side must be a `double`. Then C++ turns the other side into a `double` too.

```cpp
#include <iostream>
using namespace std;

int main() {
    int total = 7;
    int count = 2;
    cout << 7.0 / 2 << "\n";
    cout << total / count << "\n";
    cout << double(total) / count << "\n";
    cout << double(total / count) << "\n";
    return 0;
}
```

Output:

```text
3.5
3
3.5
3
```

With fixed numbers you just write `7.0`. With variables you write `double(total)`: take the value of `total` as a decimal number. This is called a **cast**. The box `total` itself stays an `int`.

Look at the last line. The brackets are around the whole division. So the division happens first, with whole numbers, and only the 3 is converted. Convert before you divide.

You will also see the longer form `static_cast<double>(total)`. It does the same here.

### 4. The remainder sign %
`a % b` gives what is left after dividing `a` by `b`. Read it as "a mod b". It works only with whole numbers.

```cpp
#include <iostream>
using namespace std;

int main() {
    cout << 17 % 5 << "\n";
    cout << 20 % 5 << "\n";
    cout << 3 % 5 << "\n";
    cout << 135 / 60 << " h " << 135 % 60 << " min\n";
    return 0;
}
```

Output:

```text
2
0
3
2 h 15 min
```

20 divided by 5 leaves nothing, so the result is 0. For `3 % 5` the 5 does not fit even once, so all 3 are left.

What is it good for? Three uses come up all the time:

- `n % 2` is 0 for an even number and 1 for an odd positive number.
- `n % 5` is 0 when `n` can be divided by 5.
- `/` and `%` together split a number into units: minutes into hours and minutes, or paise into rupees and paise.

### 5. Take a number apart, digit by digit
Our numbers are built from tens. So `% 10` gives the last digit, and `/ 10` removes it.

```cpp
#include <iostream>
using namespace std;

int main() {
    int n = 472;
    int last = n % 10;
    int rest = n / 10;
    int middle = rest % 10;
    int first = rest / 10;
    cout << last << "\n";
    cout << rest << "\n";
    cout << first << " " << middle << " " << last << "\n";
    return 0;
}
```

Output:

```text
2
47
4 7 2
```

Follow the steps: 472 divided by 10 is 47, and 2 is left over. Then the same trick on 47 gives 7 and leaves 4.

Remember this pair well. Sum of digits, reverse a number, count the digits: all of these test questions use `% 10` and `/ 10` again and again. In a few lessons a loop will do the repeating for you.

### 6. Which one comes first?
C++ follows the school rule. `*`, `/` and `%` come before `+` and `-`. Signs of the same level go from left to right. Brackets win over everything.

```cpp
#include <iostream>
using namespace std;

int main() {
    cout << 2 + 3 * 4 << "\n";
    cout << (2 + 3) * 4 << "\n";
    cout << 20 / 2 * 5 << "\n";
    cout << (50 + 60 + 70) / 3 << "\n";
    cout << 50 + 60 + 70 / 3 << "\n";
    return 0;
}
```

Output:

```text
14
20
50
60
133
```

The third line goes from left to right: 20 / 2 is 10, and 10 * 5 is 50.

The last two lines are the classic mistake with averages. Without brackets, only the 70 is divided by 3.

When you are not sure, add brackets. They cost nothing, and the next reader is thankful.

### 7. Short forms: += and ++
Changing a box by using its old value is so common that there are short forms.

```cpp
#include <iostream>
using namespace std;

int main() {
    int score = 10;
    score += 5;
    score -= 3;
    score *= 2;
    cout << score << "\n";
    int count = 0;
    count++;
    count++;
    cout << count << "\n";
    return 0;
}
```

Output:

```text
24
2
```

| Short | Long |
|---|---|
| `x += 5;` | `x = x + 5;` |
| `x -= 3;` | `x = x - 3;` |
| `x *= 2;` | `x = x * 2;` |
| `x /= 10;` | `x = x / 10;` |
| `x++;` | `x = x + 1;` |
| `x--;` | `x = x - 1;` |

`x++` is called **increment**, `x--` is **decrement**. The language C++ got its name from this sign: one step after C.

A common slip is `x + 5;` alone on a line. It calculates a value and throws it away. The compiler gives a warning, and `x` does not change.

## Do it
Lab: **Shop maths**. You write a rectangle's area and perimeter, an average with two decimals, the sum of the digits of a three-digit number, a time split, and the fewest notes for an amount. All of it needs only the signs of this lesson.
Edit `main.cpp`, then run the tests.

## Check yourself
Take the 7-question quiz. Work out each value on paper before you choose.

## Interview angle
- "What is 5 / 2 in C++?" Say 2, and say why: both sides are `int`.
- `% 10` and `/ 10` are the base of all digit questions.
- `i++` or `++i`? As a line of its own there is no difference. Inside a bigger expression there is.
- The interview part of this unit has the full answers.
