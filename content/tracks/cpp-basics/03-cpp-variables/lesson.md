---
id: cpp-variables
title: Variables, boxes with names
track: cpp-basics
level: 0
minutes: 20
prerequisites: [cpp-first-program]
skills: [variables, assignment, const]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A program that can only show fixed text is a poster. A useful program remembers things: a score, a price, a balance. It remembers them in variables. "Swap two variables" is also one of the oldest interview questions there is, and by the end of this lesson you can answer it with a picture.

## Picture
![diagram](diagram.d2)
Each row is the memory after one line of code. Watch the box called `score`: the name stays, and the number inside changes. The old number is gone.

## 💡 Understand it simply

**🏠 Real-life picture**
In a kitchen there is a row of steel boxes. Each box has a label: sugar, rice, salt. You can look inside a box, or empty it and put something else in. The label stays the same. A box holds one thing at a time, so when you pour in rice, the old sugar must go.

- variable = one steel box (holds one value)
- name = the label on the box (how you find it)
- `int` = the kind of box (this kind holds only whole numbers)
- declare = buy a new box and stick a label on it (`int score;`)
- assign `=` = throw out the old content and put in a new one (`score = 10;`)
- read = look into the box (the content stays there)
- `const` = a sealed box (you fill it once and can never change it)

The ways to make a box:

```
CODE                   BOX AFTER IT        SAFE?
int a = 5;             5                   yes, do this
int a;                 unknown junk        no, fill it first
const int a = 5;       5, sealed           yes, for fixed values
```

**🎬 What the program does, step by step**

```cpp
#include <iostream>
using namespace std;

int main() {
    int score = 10;
    int best = score;
    score = 25;
    score = score + 5;
    cout << score << " " << best << "\n";
    return 0;
}
```

```
LINE                   score   best    WHAT HAPPENED
int score = 10;        10      -       new box, 10 goes in
int best = score;      10      10      10 is COPIED to best
score = 25;            25      10      10 thrown out, 25 in
score = score + 5;     30      10      look: 25, add 5, store 30
cout << ...            30      10      screen shows: 30 10
```

What if you think `best` follows `score`? It does not: `best` got a copy of 10 at that moment, and it stays 10 when `score` changes.

## Learn

### Make a box, give it a name
A **variable** is a named place in the computer's memory that holds a value. You **declare** it by writing the kind of value, then a name.

```cpp
#include <iostream>
using namespace std;

int main() {
    int age = 19;
    cout << "age" << "\n";
    cout << age << "\n";
    return 0;
}
```

Output:

```text
age
19
```

`int` is short for integer, a whole number such as 0, 19 or -7. `int age = 19;` says: make a box for a whole number, call it `age`, put 19 in it.

Look at the two `cout` lines. With quotes you get the word age. Without quotes the computer goes to the box and shows what is inside. This small difference causes many wrong outputs in the first week.

### The = sign means "put into"
In maths, `=` says that two sides are equal. In C++ it is an action, called **assignment**: work out the right side, then put the result into the box on the left.

```cpp
#include <iostream>
using namespace std;

int main() {
    int price = 40;
    price = 50;
    price = price + 5;
    cout << price << "\n";
    return 0;
}
```

Output:

```text
55
```

`price = price + 5` makes no sense in maths. In C++ it is normal. First the right side: look into `price`, find 50, add 5, get 55. Then store 55 in `price`.

Notice that `int` appears only once, when the box is made. Later you use the name alone. The box must be on the left, so `50 = price;` is an error.

### Copying is not linking
`b = a` copies the value that is in `a` right now. After that, the two boxes have nothing to do with each other.

```cpp
#include <iostream>
using namespace std;

int main() {
    int a = 7;
    int b = a;
    a = 100;
    cout << "a is " << a << "\n";
    cout << "b is " << b << "\n";
    return 0;
}
```

Output:

```text
a is 100
b is 7
```

Think of a photocopy. If you write on the original later, the photocopy does not change. Copying also does not empty `a`: after `b = a` both boxes hold 7.

This matters because lines run from top to bottom. A total that you worked out on line 3 does not update itself when you change a price on line 4.

### Good names, legal names
The compiler has a few rules for names:

- letters, digits and `_` only, and the first character is not a digit
- no spaces: write `total_marks` or `totalMarks`
- capital letters count: `Total` and `total` are two boxes
- words that C++ uses itself, such as `int` and `return`, are taken

| Name | Legal? | Good? |
|---|---|---|
| `x7` | yes | no, it says nothing |
| `total_marks` | yes | yes |
| `2nd_mark` | no, starts with a digit | |
| `total marks` | no, has a space | |

Choose names that say what is inside. `days_left` needs no comment. One-letter names are fine only in tiny examples. In an interview, clear names tell the interviewer what you are thinking.

### A box that was never filled
If you declare a variable and put nothing in, it holds junk: whatever was in that place of memory before. C++ does not clean the box for you. We say the variable is **uninitialized**.

```cpp
#include <iostream>
using namespace std;

int main() {
    int total;
    cout << total + 5 << "\n";
    return 0;
}
```

`-Wall` means "show the usual warnings". With it, the compiler warns:

```text
warning: 'total' is used uninitialized
```

A **warning** is not an error. The program is still built, but something smells. The result here can be 5 today and 32771 tomorrow. So make it a habit: give every variable a value on the line where you declare it. If you do not know the value yet, `int total = 0;` is a good start for a sum.

### Values that must not change
Some values are fixed: 7 days in a week, 60 seconds in a minute. Put `const` before the type and the compiler guards the box for you.

```cpp
#include <iostream>
using namespace std;

int main() {
    const int DAYS = 7;
    DAYS = 8;
    cout << DAYS << "\n";
    return 0;
}
```

The compiler says:

```text
main.cpp:6:10: error: assignment of read-only variable 'DAYS'
```

"Read-only" means that you may look but not change. Remove line 6 and the program works. Many people write constants in capital letters, so that everyone sees at once that they are fixed.

Why not simply type 7 everywhere? A name explains itself, and if the value ever changes, you edit one line.

### Swapping two boxes
You have tea in a red cup and milk in a blue cup, and you want them the other way round. You need a third, empty cup. Variables are the same.

```cpp
#include <iostream>
using namespace std;

int main() {
    int red = 1;
    int blue = 2;
    red = blue;
    blue = red;
    cout << red << " " << blue << "\n";
    return 0;
}
```

Output:

```text
2 2
```

That failed. After `red = blue`, the 1 was thrown out, and nobody had kept it. A safe swap has three steps: save one value in a temporary box, copy the second into the first, then put the saved value into the second. You will write those three lines yourself in the lab.

## Do it
Lab: **The two-cup swap**. You get two numbers in two variables. You swap them, keep a running score, and use a constant. The lines that read the numbers are already written: they are explained two lessons from now.
Edit `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main`

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- "Swap two numbers" comes up again and again for freshers. Give the temporary-variable version first, then talk about others.
- Know the words: declare, initialize, assign.
- "What is in an uninitialized variable?" The right answer is "an unknown value", not "zero".
- The interview part of this unit has the full answers.
