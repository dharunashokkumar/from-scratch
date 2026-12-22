---
id: cpp-logic-switch
title: "And, or, not, and the switch"
track: cpp-basics
level: 0
minutes: 25
prerequisites: [cpp-if-else]
skills: [logical-operators, ranges, switch]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Real rules have more than one part: "You get the job if you have 60 percent and no failed exam." To write such a rule you join questions with and, or, not. The leap year question, which is in almost every beginner test, is exactly this. You also meet `switch`, a clean way to choose from a menu.

## Picture
![diagram](diagram.d2)
Two lamps in one line need both switches on: that is "and". Two switches side by side need only one: that is "or".

## 💡 Understand it simply

**🏠 Real-life picture**
You want to enter a cinema. The rule at the door says: "a ticket AND 18 years old". Both must be true. The rule at the snack bar says: "cash OR card". One is enough. The sign on the wall says: "NOT with your own food". It turns yes into no. And inside the lift there are buttons for the floors: you press 3, and you go straight to floor 3. That is a `switch`.

- `&&` = AND, the door rule (both must be true)
- `||` = OR, the snack bar rule (one is enough, both are fine too)
- `!` = NOT, the wall sign (turns true into false, and false into true)
- `switch` = the lift (jumps to the floor with your number)
- `case` = one button (one possible value)
- `break` = getting out of the lift (without it, you ride on to the next floor)
- `default` = the "wrong button" message (when no case fits)

All possible answers, called a **truth table**:

```
A       B       A && B     A || B     !A
true    true    true       true       false
true    false   false      true       false
false   true    false      true       true
false   false   false      false      true
```

**🎬 What the program does, step by step**

```
int day = 6;
switch (day) {
    case 1:  cout << "Monday ";   break;
    case 6:  cout << "Saturday "; break;
    case 7:  cout << "Sunday ";   break;
    default: cout << "Other ";
}
cout << "end";

STEP                     WHAT HAPPENS                      SCREEN
switch (day)             look at the value: 6
case 1                   6 is not 1, jump over it
case 6                   match, start here                 Saturday
break                    leave the switch                  Saturday
case 7, default          never reached                     Saturday
cout << "end";           the line after the }              Saturday end
```

If you forget the `break` in case 6, the program falls into case 7 and shows "Saturday Sunday end".

## Learn

### 1. && means both
`&&` stands between two questions. The whole thing is true only if both are true.

```cpp
#include <iostream>
using namespace std;

int main() {
    int percent = 72;
    int failed_exams = 0;
    if (percent >= 60 && failed_exams == 0) {
        cout << "Invited\n";
    } else {
        cout << "Sorry\n";
    }
    return 0;
}
```

Output:

```text
Invited
```

You type the sign with two `&` characters. Do not use only one: a single `&` does something different.

Each side must be a complete question. In speech we say "if marks are above 40 and below 60". In C++ you must repeat the name: `marks > 40 && marks < 60`.

You could write two nested `if`s for the same result, one inside the other. `&&` is shorter, and there is only one `else` to think about.

### 2. || means at least one
`||` is true if one side is true, or both. On most keyboards the bar `|` is near the Enter key.

```cpp
#include <iostream>
using namespace std;

int main() {
    char letter = 'e';
    if (letter == 'a' || letter == 'e' || letter == 'i' || letter == 'o' || letter == 'u') {
        cout << letter << " is a vowel\n";
    } else {
        cout << letter << " is a consonant\n";
    }
    return 0;
}
```

Output:

```text
e is a vowel
```

Here is the mistake that nearly everybody makes once: `if (letter == 'a' || 'e')`. It sounds right in English. But the right side is only `'e'`, which is the number 101 in the ASCII table. A number that is not 0 counts as true. So this condition is always true, even for `x`.

Repeat the full question every time: `letter == 'a' || letter == 'e'`.

### 3. Is it inside the range?
In maths you write 0 ≤ marks ≤ 100. In C++ the same line compiles, but gives nonsense.

```cpp
#include <iostream>
using namespace std;

int main() {
    int marks = 250;
    if (0 <= marks <= 100) {
        cout << "wrong test says: valid\n";
    }
    if (marks >= 0 && marks <= 100) {
        cout << "right test says: valid\n";
    } else {
        cout << "right test says: not valid\n";
    }
    return 0;
}
```

With `-Wall` you see a warning for the first `if`. The output is:

Output:

```text
wrong test says: valid
right test says: not valid
```

Why? C++ works from left to right. `0 <= 250` is true, and true counts as 1. Then it asks `1 <= 100`, which is true too. It is true for every number.

Inside a range: use `&&`. Outside a range: use `||`, as in `marks < 0 || marks > 100`. No number can be below 0 and above 100 at the same time.

### 4. ! turns the answer around
`!` stands in front of a question and means "not".

```cpp
#include <iostream>
using namespace std;

int main() {
    bool is_raining = false;
    if (!is_raining) {
        cout << "Go out and play\n";
    }
    int n = 7;
    if (!(n > 10)) {
        cout << "n is not above 10\n";
    }
    return 0;
}
```

Output:

```text
Go out and play
n is not above 10
```

Read `!is_raining` as "not raining". You see now why good names for a `bool` sound like a question.

Put brackets around the whole question that you want to turn around. `!n > 10` would turn around only `n`.

Often you can avoid the `!`. "Not above 10" is the same as "10 or less", so `n <= 10` is easier to read. The opposite of `<` is `>=`, and the opposite of `==` is `!=`.

### 5. The leap year rule
Now join them. A year is a leap year if it can be divided by 4. But full hundreds are not leap years, except if they can be divided by 400. So 2024 and 2000 are leap years, and 1900 is not.

```cpp
#include <iostream>
using namespace std;

int main() {
    int year = 0;
    cin >> year;
    if ((year % 4 == 0 && year % 100 != 0) || year % 400 == 0) {
        cout << "leap year\n";
    } else {
        cout << "normal year\n";
    }
    return 0;
}
```

When you type `1900`, you get:

```text
normal year
```

Check it in pieces, from the inside to the outside. 1900 % 4 is 0: true. 1900 % 100 is 0, so "not 0" is false. True && false is false. 1900 % 400 is 300, so the right side is false too. False || false is false.

`&&` is worked out before `||`. The inner brackets are not needed, but they make the rule clear.

### 6. It stops as soon as it knows
C++ reads the sides from left to right and stops when the answer is sure. This is called **short circuit**.

```cpp
#include <iostream>
using namespace std;

int main() {
    int people = 0;
    int cake = 12;
    if (people > 0 && cake / people >= 2) {
        cout << "Two pieces for everybody\n";
    } else {
        cout << "No sharing today\n";
    }
    return 0;
}
```

Output:

```text
No sharing today
```

`cake / people` would divide by zero and crash. But `people > 0` is false. "False and something" can never be true, so C++ does not even look at the right side.

For `||` it works the other way: if the left side is true, the right side is skipped.

So the order matters. Put the check that protects you on the left, and the dangerous part on the right.

### 7. switch: choose by value
When one variable is compared with many fixed values, `switch` is easier to read than a long ladder.

```cpp
#include <iostream>
using namespace std;

int main() {
    char op = '*';
    int a = 6, b = 7;
    switch (op) {
        case '+':
            cout << a + b << "\n";
            break;
        case '*':
        case 'x':
            cout << a * b << "\n";
            break;
        default:
            cout << "unknown\n";
    }
    return 0;
}
```

Output:

```text
42
```

The program jumps to the matching `case` and runs on until it meets `break`. Two cases can share the same lines, as `'*'` and `'x'` do here: there is nothing between them, so the first one falls into the second.

A `switch` has limits. It works with whole numbers and `char`, not with `string` or `double`. And it checks only for "equal", so you cannot write a range such as `case > 5`. For ranges, use the `else if` ladder.

## Do it
Lab: **Rules and menus**. You check a range, a vowel, a leap year, build a small calculator with `switch`, and find the number of days in a month.
Edit `main.cpp`, then run the tests. For the last task you need the leap year rule again.

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- Be able to write the leap year condition without help, and test it with 2024, 1900 and 2000.
- "What is short circuit evaluation?" Give the divide-by-zero example.
- "What happens if you forget `break`?" Say the word **fall through**.
- The interview part of this unit has the full answers.
