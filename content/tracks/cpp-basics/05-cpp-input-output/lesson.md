---
id: cpp-input-output
title: "Input and output, talk with your program"
track: cpp-basics
level: 0
minutes: 25
prerequisites: [cpp-types]
skills: [cin, getline, formatted-output]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Until now your programs always did the same thing, because every value was written in the code. A useful program asks, listens and answers: how many tickets, which name, what amount. Every coding test works like this too. It gives your program some input and compares your output, letter by letter. One missing space can cost you the marks.

## Picture
![diagram](diagram.d2)
Text comes in from the keyboard through `cin` and lands in a variable. Text goes out through `cout` to the screen.

## 💡 Understand it simply

**🏠 Real-life picture**
Think of a counter at a railway station. You speak into the window, the clerk writes your answers into the boxes of a form, and later a printed ticket comes out. The clerk writes in the order in which you speak. If a box asks for a number and you say "banana", the clerk is stuck and writes nothing more.

- `cin` = the window where you speak (brings values in)
- `cout` = the slot where the ticket comes out (sends text to the screen)
- variable = one box on the form (keeps one value)
- `>>` = the clerk writing the next word into a box (stops at a space)
- `getline` = the clerk writing down your whole sentence (stops at Enter)
- prompt = the clerk's question (tells you what to say)

The tools of this lesson:

```
YOU WRITE                      PLAIN MEANING                 CONSEQUENCE
cin >> x                       read the next piece           stops at a space or Enter
cin >> a >> b                  read two pieces, in order     first into a, then into b
getline(cin, s)                read one whole line           spaces are kept
getline(cin >> ws, s)          skip empty space, then line   safe after cin >> x
fixed << setprecision(2)       two digits after the point    49.5 is shown as 49.50
```

**🎬 What the program does, step by step**

```
The user types:  Ravi 3 49.5

LINE                              BOXES                              SCREEN
string name = "";                 name=(empty)
int count = 0;                    name=(empty) count=0
double price = 0;                 name=(empty) count=0 price=0
cin >> name;                      name=Ravi count=0 price=0
cin >> count;                     name=Ravi count=3 price=0
cin >> price;                     name=Ravi count=3 price=49.5
cout << name << " wants ";        no change                          Ravi wants
cout << count << " pens\n";       no change                          Ravi wants 3 pens
```

If you swap the lines for `name` and `count`, the clerk tries to write "Ravi" into a number box, and all reading stops.

## Learn

### 1. cin waits for a value
`cout` sends text out. `cin` (say "see in") brings a value in.

```cpp
#include <iostream>
using namespace std;

int main() {
    int age = 0;
    cin >> age;
    cout << "Next year you will be " << age + 1 << "\n";
    return 0;
}
```

When you type `19`, you get:

```text
Next year you will be 20
```

Look at the arrows. In `cout <<` they point to the screen. In `cin >>` they point to your variable, because the value travels into the box.

At the line `cin >> age;` the program stops and waits. It goes on when you type a number and press Enter. If a program seems to hang and shows nothing, it is often just waiting for you.

Make the box first, with a type that fits. Then read into it.

### 2. Several values in one go
You can read more than one value with a chain of `>>`.

```cpp
#include <iostream>
using namespace std;

int main() {
    int pens = 0;
    int books = 0;
    cin >> pens >> books;
    cout << "pens: " << pens << "\n";
    cout << "books: " << books << "\n";
    cout << "together: " << pens + books << "\n";
    return 0;
}
```

When you type `4 9`, you get:

```text
pens: 4
books: 9
together: 13
```

The values are filled from left to right. The first number goes into `pens`, the second into `books`.

A space, a tab and Enter all mean the same to `>>`: here one piece ends. So you may type `4 9` on one line, or 4, Enter, 9, Enter. The result is the same. This is why you rarely need to care how a coding test splits its numbers over the lines.

Do not write `cin >> pens, books;`. It compiles, but only `pens` is filled.

### 3. Ask before you read
A person needs to know what to type. A line that asks for input is called a **prompt**.

```cpp
#include <iostream>
using namespace std;

int main() {
    int rooms = 0;
    cout << "How many rooms? ";
    cin >> rooms;
    cout << "Booked: " << rooms << "\n";
    return 0;
}
```

When you type `2`, you get:

```text
How many rooms? Booked: 2
```

On your own screen the typed 2 and your Enter appear after the question. Here you see only what the program itself wrote. There is no `\n` in the prompt, so that the answer stands next to the question.

Now the important part: a test program is not a person. It compares your whole output with the expected text. If the task says "print the sum", print only the sum. A friendly "Enter a number:" makes the answer wrong. In the labs here, never print a prompt unless the task asks for one.

### 4. One word at a time
Reading a name works the same way, with a `string`. But see what happens to a full name.

```cpp
#include <iostream>
#include <string>
using namespace std;

int main() {
    string name = "";
    cin >> name;
    cout << "Hello, " << name << "!\n";
    return 0;
}
```

When you type `Anu Kumar`, you get:

```text
Hello, Anu!
```

Where is Kumar? `>>` stops at the first space. So `name` gets only the first word. "Kumar" is not lost. It is still waiting in the line, and the next `cin >>` would pick it up.

That waiting place is called the **input buffer**. Think of a queue of letters. Each `>>` takes one piece from the front, and the rest stays in the queue.

If you know that there are exactly two words, read two strings: `cin >> first >> last;`. If you do not know how many words will come, you need the next tool.

### 5. getline takes the whole line
`getline(cin, text)` reads everything up to Enter, with all spaces.

```cpp
#include <iostream>
#include <string>
using namespace std;

int main() {
    int age = 0;
    string name = "";
    cin >> age;
    getline(cin >> ws, name);
    cout << name << " is " << age << "\n";
    return 0;
}
```

When you type `19` `Anu Kumar`, you get:

```text
Anu Kumar is 19
```

Here 19 is on the first line and the name on the second. Why the strange `cin >> ws`? After `cin >> age`, the Enter that you pressed behind 19 is still in the queue. A plain `getline(cin, name)` would meet that Enter at once, think that the line is over, and give you an empty name.

`ws` is short for white space: spaces, tabs and Enters. `cin >> ws` throws the waiting white space away. Then `getline` starts at the A of Anu.

Remember it as one rule: if there was a `cin >>` before, write `getline(cin >> ws, text)`.

### 6. Exactly two decimals
`cout` drops zeros at the end, so 49.50 is shown as 49.5. For money and averages, tasks often say "print with 2 decimals".

```cpp
#include <iomanip>
#include <iostream>
using namespace std;

int main() {
    double price = 49.5;
    cout << price << "\n";
    cout << fixed << setprecision(2);
    cout << price << "\n";
    cout << 2.0 << "\n";
    cout << 3.14159 << "\n";
    return 0;
}
```

Output:

```text
49.5
49.50
2.00
3.14
```

`setprecision(2)` means two digits. `fixed` means that we count them after the point. You need both, and you need `#include <iomanip>` at the top. The name is short for "input output manipulation".

You set it once, and it stays on for every `double` that follows. It changes only what is shown. The value in the box keeps all its digits. The last shown digit is rounded: 2.678 is shown as 2.68.

### 7. When the input does not fit
The program wants a number, and the user types letters.

```cpp
#include <iostream>
using namespace std;

int main() {
    int count = 5;
    int more = 7;
    cin >> count >> more;
    cout << count << " " << more << "\n";
    return 0;
}
```

When you type `ten 3`, you get:

```text
0 7
```

"ten" is not a number. `cin` puts 0 into `count` and switches to a **failed state**: from now on it refuses to read anything. So `more` keeps its old value 7, although the 3 looks fine.

There is no error message. If your program suddenly shows 0 or old values, check two things: does the type of each box fit, and is the order of the reads the same as the order of the input?

A decimal point does something similar. For `4.5`, an `int` takes the 4 and leaves `.5` in the queue.

## Do it
Lab: **The help desk**. The program reads a task number, and you write the rest: greet a person, add two numbers, read a full name, show a price with two decimals, and mix a number with a line of text. Print exactly what the task says, and no prompts.
Edit `main.cpp`, then run the tests.

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- "Why is my getline empty after cin?" is a very common question. Say: the Enter is still in the buffer.
- In online tests, print exactly the asked text. Most first failures are extra words or missing new lines.
- Know that `>>` skips white space and `getline` does not.
- The interview part of this unit has the full answers.
