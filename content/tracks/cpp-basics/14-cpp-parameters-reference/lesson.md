---
id: cpp-parameters-reference
title: "Copies and references: can a function change my variable?"
track: cpp-basics
level: 0
minutes: 25
prerequisites: [cpp-functions]
skills: [pass-by-value, pass-by-reference, const-reference]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
You write a function that adds bonus marks. You call it. The marks do not change. Every beginner meets this surprise, and interviewers love to ask about it. The reason is simple: the function worked on a **copy**. In this lesson you learn when you get a copy, when you get the real thing, and how one small sign, `&`, switches between them.

## Picture
![diagram](diagram.d2)
On top, `byValue` has its own box `m`, so the 60 in `main` stays 60. Below, `byReference` has no box of its own. Its `m` is a second name for the box in `main`, so that box becomes 65.

## 💡 Understand it simply

**🏠 Real-life picture**
Anu has a mark sheet. She wants a teacher to add 5 bonus marks. She can do it in two ways. She can give the teacher a **photocopy**. The teacher writes 65 on the photocopy and throws it away, and Anu's own sheet still says 60. Or she can hand over the **original sheet**. The teacher writes 65 on it, and Anu sees 65.

- variable = Anu's mark sheet (one box in memory with a value)
- pass by value = give a photocopy (the function gets its own box)
- pass by reference = give the original (the function uses your box)
- `&` after the type = the note "original, not a copy"
- reference = a second name for the same sheet (like a nickname for a person)
- `const` reference = the original inside a glass frame (you can read it, you cannot write on it)

The three ways to write a parameter:

```
WRITTEN AS          PLAIN MEANING               CONSEQUENCE
int m               a photocopy                 caller's variable never changes
int& m              the original                caller's variable can change
const string& s     the original behind glass   no copying, and no changes allowed
```

**🎬 What the program does, step by step**

```
void byValue(int m)      { m = m + 5; }
void byReference(int& m) { m = m + 5; }

LINE IN main           BOXES IN MEMORY AFTER IT
int marks = 60;        marks: 60
byValue(marks);
   call starts         marks: 60     m: 60   (a new box, a copy)
   m = m + 5           marks: 60     m: 65   (only the copy changed)
   call ends           marks: 60     m is thrown away
byReference(marks);
   call starts         marks: 60     m is a second name for the box marks
   m = m + 5           marks: 65     (there is only one box, so it changed)
   call ends           marks: 65     the name m is gone, the box stays
cout << marks;         the screen shows 65
```

What if you forget the `&`? The program still compiles and runs, but the change is made on the photocopy and is lost without any error message.

## Learn

### 1. By value: the function gets a photocopy
This is what happens when you write a plain type such as `int`.

```cpp
#include <iostream>
using namespace std;

void addBonus(int m) {
    m = m + 5;
    cout << "inside: " << m << "\n";
}

int main() {
    int marks = 60;
    addBonus(marks);
    cout << "after:  " << marks << "\n";
}
```

Output:

```text
inside: 65
after:  60
```

When the call starts, C++ makes a new box called `m` and copies 60 into it. The function changes `m`. When the function ends, `m` is destroyed. `marks` was never touched. This is called **pass by value**. It is the normal way, and it is a good thing: a function cannot damage your variables by accident.

### 2. The same name does not mean the same box
Many beginners try to fix this by using the same name. It does not help.

```cpp
#include <iostream>
using namespace std;

void addBonus(int marks) {
    marks = marks + 5;
}

int main() {
    int marks = 60;
    addBonus(marks);
    cout << marks << "\n";
}
```

Output:

```text
60
```

There are two boxes here, and both happen to be called `marks`:

```
main:      marks [ 60 ]
addBonus:  marks [ 65 ]   <- thrown away at the end
```

Think of two students called Ravi in two different classes. If one Ravi cuts his hair, the other Ravi looks the same as before.

### 3. A reference is a second name
Before we use references in functions, look at one inside `main`.

```cpp
#include <iostream>
using namespace std;

int main() {
    int marks = 60;
    int& m = marks;
    m = 90;
    cout << marks << "\n";
    marks = 10;
    cout << m << "\n";
}
```

Output:

```text
90
10
```

Read `int& m = marks;` as "m is another name for marks". No new number box is made for you to fill. There is one box with two names:

```
marks, m  [ 90 ]
```

Write to one name, and you see it through the other. A **reference** must get its variable on the line where it is created. `int& m;` alone is an error, because a nickname must belong to somebody. And it stays with that variable for its whole life.

### 4. By reference: the function gets the original
Now put the `&` in the parameter. This one sign is the only change from chunk 1.

```cpp
#include <iostream>
using namespace std;

void addBonus(int& m) {
    m = m + 5;
}

int main() {
    int marks = 60;
    addBonus(marks);
    cout << marks << "\n";
    addBonus(marks);
    cout << marks << "\n";
}
```

Output:

```text
65
70
```

During the call, `m` is a second name for `marks`. So `m = m + 5` changes the box in `main`. This is **pass by reference**.

Look at the call: `addBonus(marks)` looks the same in both cases. You cannot see from the call whether your variable may change. You must look at the function's first line.

### 5. The classic: swap two values
"Write a function that swaps two numbers" is asked everywhere. To swap two full cups you need a third, empty cup.

```cpp
#include <iostream>
using namespace std;

void swapNumbers(int& a, int& b) {
    int temp = a;
    a = b;
    b = temp;
}

int main() {
    int x = 3, y = 8;
    swapNumbers(x, y);
    cout << x << " " << y << "\n";
}
```

Output:

```text
8 3
```

Follow the boxes:

```
start         x=3  y=8  temp=-
temp = a      x=3  y=8  temp=3
a = b         x=8  y=8  temp=3
b = temp      x=8  y=3  temp=3
```

Without `temp`, the 3 would be lost in the second step. Without the two `&` signs, only copies would be swapped, and `main` would print `3 8`.

### 6. Give back two answers
`return` gives back one value. With reference parameters, a function can fill in several boxes for you.

```cpp
#include <iostream>
using namespace std;

void divide(int a, int b, int& quotient, int& remainder) {
    quotient = a / b;
    remainder = a % b;
}

int main() {
    int q = 0, r = 0;
    divide(17, 5, q, r);
    cout << "quotient " << q << ", remainder " << r << "\n";
}
```

Output:

```text
quotient 3, remainder 2
```

`a` and `b` come in as copies, because we only read them. `quotient` and `remainder` are references, because we want to write into `q` and `r`. You make the empty boxes first, and the function fills them. People call these **output parameters**.

### 7. const reference: look, but do not touch
Copying an `int` is cheap. Copying a text with a million letters is slow. A reference avoids the copy. The word `const` (constant, "must not change") promises that you will only read.

```cpp
#include <iostream>
#include <string>
using namespace std;

void greet(const string& name) {
    cout << "Hello, " << name << "!\n";
}

int main() {
    string friendName = "Kumar";
    greet(friendName);
    greet("Anu");
}
```

Output:

```text
Hello, Kumar!
Hello, Anu!
```

If you write `name = "Ravi";` inside `greet`, the compiler stops you. That is useful: it finds the mistake before your users do. You will see `const string&` and `const vector<int>&` in almost every real C++ program.

### 8. Which one should I choose?
Ask two questions, in this order:

1. Must the function change the caller's variable? Then use `int&`.
2. If not, is it something big, like a `string`? Then use `const string&`. Is it small, like `int`, `double`, `char` or `bool`? Then use the plain type.

One rule to remember: a plain `int&` needs a real variable, because it needs a box to point at.

```cpp
#include <iostream>
using namespace std;

void addBonus(int& m) { m = m + 5; }

int main() {
    addBonus(60);
}
```

This does not compile. The number 60 on its own is not a variable, so there is no box to change. Store it first: `int marks = 60; addBonus(marks);`.

## Do it
Lab: **Change the real thing**. You complete four functions: `addBonus` (marks never go above 100), `swapNumbers`, `minMax` and `splitTime`. In some of them the `&` signs are missing on purpose, so look at the first line of each function too.

## Check yourself
Take the quiz. For each "what does this print" question, draw the boxes on paper first.

## Interview angle
- "Pass by value or pass by reference?" is one of the most asked fresher questions in C++. Explain it with `swap`.
- "Why `const string&`?" Say both halves: no copy, and no accidental change.
- Output questions often hide one missing `&`. Check every parameter before you trace.
