---
id: cpp-if-else
title: "if and else, make a decision"
track: cpp-basics
level: 0
minutes: 25
prerequisites: [cpp-operators]
skills: [comparisons, if-else, else-if-ladder]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A program that always does the same thing is a poster. A program that decides is useful: enough money, or not enough? Pass or fail? Every app you use is full of such choices. "Print the larger of two numbers" and "print the grade for these marks" are the first questions in many placement tests.

## Picture
![diagram](diagram.d2)
The program comes to a question. The answer is yes or no. Only one of the two roads is taken, and then both roads meet again.

## 💡 Understand it simply

**🏠 Real-life picture**
A guard stands at a gate with a rule card. He asks one question: "Are you 18 or older?" If the answer is yes, you go through the left door. If not, you go through the right door. You never go through both. Behind the doors there is one common yard, and everybody ends up there.

- `if` = the guard (asks a question)
- condition = the question on the card (the answer is only yes or no)
- block `{ }` = the room behind a door (all lines in it belong together)
- `else` = the other door (taken when the answer is no)
- `else if` = a second guard behind the first (asked only if the first said no)
- the code after the block = the common yard (everybody comes here)

The six questions a guard can ask:

```
SIGN   PLAIN MEANING            5 ? 8     8 ? 8
<      smaller than             true      false
>      larger than              false     false
<=     smaller or equal         true      true
>=     larger or equal          false     true
==     equal                    false     true
!=     not equal                true      false
```

**🎬 What the program does, step by step**

```
int marks = 62;
if (marks >= 90)      { cout << "A"; }
else if (marks >= 60) { cout << "B"; }
else if (marks >= 40) { cout << "C"; }
else                  { cout << "F"; }
cout << " done";

LINE                       QUESTION        ANSWER    SCREEN
int marks = 62;
if (marks >= 90)           62 >= 90 ?      no
else if (marks >= 60)      62 >= 60 ?      yes       B
else if (marks >= 40)      not asked                 B
else                       skipped                   B
cout << " done";           always runs               B done
```

If you ask `marks >= 40` first, then 62 and even 95 get the grade C, because the first yes wins.

## Learn

### 1. if: do it, or skip it
After `if` comes a question in round brackets, called the **condition**. The lines in the curly braces run only if the answer is true.

```cpp
#include <iostream>
using namespace std;

int main() {
    int bill = 700;
    if (bill > 500) {
        cout << "You get free delivery\n";
    }
    cout << "Total: " << bill << "\n";
    return 0;
}
```

Output:

```text
You get free delivery
Total: 700
```

Change the bill to 300, and the first message disappears. The total is always shown, because that line stands after the closing brace.

A condition has the type `bool`, which you know: true or false. `bill > 500` is worked out first, and `if` looks at the result.

The lines inside the braces are pushed four spaces to the right. The computer does not care. But you and your interviewer see at once which lines belong to the `if`.

### 2. else: the other road
`else` gives the lines for the answer "no". It has no question of its own.

```cpp
#include <iostream>
using namespace std;

int main() {
    int n = 7;
    if (n % 2 == 0) {
        cout << n << " is even\n";
    } else {
        cout << n << " is odd\n";
    }
    return 0;
}
```

Output:

```text
7 is odd
```

You know `n % 2` from the last lesson: it is the rest after dividing by 2. For 7 the rest is 1. The question "is 1 equal to 0?" is answered with no, so the `else` block runs.

Exactly one of the two blocks runs, always. Never both, never none.

Do not write a condition behind `else`, as in `else (n % 2 == 1)`. "Otherwise" already covers everything that is left.

### 3. One = or two?
This is the most famous trap of the language. `=` puts a value into a box. `==` asks if two values are equal.

```cpp
#include <iostream>
using namespace std;

int main() {
    int lives = 3;
    if (lives = 0) {
        cout << "Game over\n";
    } else {
        cout << "Keep playing\n";
    }
    cout << "lives: " << lives << "\n";
    return 0;
}
```

The compiler gives only a warning: "suggest parentheses around assignment used as truth value". The program runs and prints:

Output:

```text
Keep playing
lives: 0
```

What happened? `lives = 0` stored 0 in the box. Then `if` looked at that 0. In C++ the number 0 counts as false, and every other number counts as true. So the player lost all lives, and the program says "Keep playing".

Read it aloud as "is equal to" when you type `==`. And always read the warnings.

### 4. More than two roads
For several cases, chain them with `else if`. The questions are asked from top to bottom. The first yes wins, and all the others are skipped.

```cpp
#include <iostream>
using namespace std;

int main() {
    int marks = 0;
    cin >> marks;
    if (marks >= 90) {
        cout << "Grade A\n";
    } else if (marks >= 60) {
        cout << "Grade B\n";
    } else if (marks >= 40) {
        cout << "Grade C\n";
    } else {
        cout << "Fail\n";
    }
    return 0;
}
```

When you type `75`, you get:

```text
Grade B
```

Why do we not ask "between 60 and 89"? When the program reaches the second question, it already knows that the marks are below 90. The first guard said no.

So the order matters. Start with the strictest rule. With the highest limit on top, every case lands in the right place.

### 5. Several ifs are not a ladder
Look what happens without `else`. Here are three separate guards, and each one asks you.

```cpp
#include <iostream>
using namespace std;

int main() {
    int marks = 95;
    if (marks >= 90) {
        cout << "A ";
    }
    if (marks >= 60) {
        cout << "B ";
    }
    if (marks >= 40) {
        cout << "C ";
    }
    cout << "\n";
    return 0;
}
```

Output:

```text
A B C
```

95 passes all three questions, so all three blocks run.

Which form is right? Ask yourself if more than one answer may be true at the same time. A student has only one grade, so use the `else if` ladder. A pizza can have cheese and also olives, so use separate `if` questions for the toppings.

### 6. Do not forget the braces
C++ allows you to leave out the braces. Then only the very next line belongs to the `if`.

```cpp
#include <iostream>
using namespace std;

int main() {
    int money = 20;
    if (money >= 100)
        cout << "You can buy it\n";
        cout << "Paid 100\n";
    cout << "Money: " << money << "\n";
    return 0;
}
```

The compiler gives a warning: "this 'if' clause does not guard". The output is:

Output:

```text
Paid 100
Money: 20
```

The second line looks as if it belongs to the `if`, because of the spaces in front. The computer does not see spaces. It paid without enough money.

Another small sign makes the same trouble: `if (money >= 100);`. The semicolon ends the `if` at once, and the block after it always runs.

Make it a habit: always write `{ }`, even for one line.

### 7. The largest of three
Now a real test question: read three numbers and print the largest. The trick is a box for "the best so far".

```cpp
#include <iostream>
using namespace std;

int main() {
    int a = 0, b = 0, c = 0;
    cin >> a >> b >> c;
    int best = a;
    if (b > best) {
        best = b;
    }
    if (c > best) {
        best = c;
    }
    cout << best << "\n";
    return 0;
}
```

When you type `4 9 7`, you get:

```text
9
```

Follow the box: `best` starts with 4. 9 is larger, so `best` becomes 9. 7 is not larger, so 9 stays.

Here two separate `if`s are right, because each number must have its chance to win. This idea works for three numbers and later, with a loop, for a million.

Always start with the first number and not with 0. If all the numbers are negative, 0 would win, although nobody typed it.

## Do it
Lab: **The ticket office**. You decide between even and odd, sign of a number, ticket price by age, the grade, and the smallest of three numbers.
Edit `main.cpp`, then run the tests. Look closely at the border values such as 60 or 5: most mistakes hide there.

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- "What is the difference between `=` and `==`?" is a sure question. Give an example with `if`.
- For every ladder, test the border values: 39, 40, 59, 60.
- Say the order of your questions aloud: "I check the highest limit first."
- The interview part of this unit has the full answers.
