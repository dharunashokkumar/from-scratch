---
id: cpp-first-program
title: Your first C++ program, line by line
track: cpp-basics
level: 0
minutes: 20
prerequisites: [cpp-what-is-program]
skills: [cpp-syntax, cout, reading-errors]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every C++ program you will ever write has the same frame around it. Once you know what each line of the frame does, code stops looking like magic. You will also meet your first error messages here, and learn to read them calmly. That skill saves more time than any other in a timed coding test.

## Picture
![diagram](diagram.d2)
The program is on the left, and the job of each line is beside it. Only the green line in the middle changes from program to program.

## 💡 Understand it simply

**🏠 Real-life picture**
Think of a letter that you post. Every letter has the same frame: an envelope, an address, a greeting, a signature. Only the message in the middle is yours. A C++ program is the same: a fixed frame, and your message inside.

- `#include <iostream>` = borrowing a pen from the shop (brings in the tools for showing text)
- `using namespace std;` = saying "call me Ravi" (lets you use the short name `cout`, not `std::cout`)
- `int main()` = the front door of the house (the computer always enters here)
- `{` and `}` = the start and the end of the message (they hold your statements together)
- `cout` = the loudspeaker (sends text to the screen)
- `;` = the full stop (ends one statement)
- `return 0;` = "all went well, bye" (ends the program and reports success)

Ways to move to a new line:

```
YOU WRITE       MEANING                      USE IT WHEN
\n              new line, inside the quotes  almost always
<< endl         new line, outside quotes     same look, a bit slower
(nothing)       stay on the same line        joining pieces of text
```

**🎬 What the program does, step by step**

```cpp
#include <iostream>
using namespace std;

int main() {
    cout << "Name: Anu\n";
    cout << "City: ";
    cout << "Madurai\n";
    return 0;
}
```

```
LINE                       SCREEN AFTER IT
int main() {               (empty, the program has started)
cout << "Name: Anu\n";     Name: Anu
                           (cursor is on line 2)
cout << "City: ";          Name: Anu
                           City:            (cursor waits here)
cout << "Madurai\n";       Name: Anu
                           City: Madurai
return 0;                  the program ends
```

If you forget the `\n` after Anu, the screen shows `Name: AnuCity: Madurai` on one line.

## Learn

### The frame around every program
Here is the smallest useful program. Type it once with your own fingers.

```cpp
#include <iostream>
using namespace std;

int main() {
    cout << "Hi!\n";
    return 0;
}
```

Output:

```text
Hi!
```

- `#include <iostream>` brings in a **library**, which is code that others wrote for you. This one handles input and output.
- `using namespace std;` tells the compiler that short names like `cout` come from the standard library, called `std`.
- `int main() { ... }` is the place where every program starts. A program has exactly one `main`.
- `return 0;` ends the program. Zero means "no problem".

For now, copy this frame every time. You will understand each word better as you go on.

### cout sends text to the screen
Say `cout` as "see-out". It is short for character output. The arrows `<<` point at the place where the text goes. Text in double quotes is called a **string**, and it is shown exactly as you typed it.

You can chain several pieces with more arrows:

```cpp
#include <iostream>
using namespace std;

int main() {
    cout << "Marks: " << 85 << "\n";
    cout << 2 + 3 << "\n";
    cout << "2 + 3" << "\n";
    return 0;
}
```

Output:

```text
Marks: 85
5
2 + 3
```

Look at the last two lines. Without quotes, `2 + 3` is a sum, so the computer works it out. With quotes it is only text, so the computer shows it as it is. Quotes mean "do not think, just show".

### New lines, tabs and quotes inside text
The backslash `\` inside a string starts a small code, called an **escape sequence**:

| Code | Shows |
|---|---|
| `\n` | a new line |
| `\t` | a tab, a jump to the next column |
| `\"` | a double quote |
| `\\` | one backslash |

```cpp
#include <iostream>
using namespace std;

int main() {
    cout << "Anu\t92\n";
    cout << "Ravi\t85\n";
    cout << "She said \"hello\"\n";
    return 0;
}
```

Output:

```text
Anu	92
Ravi	85
She said "hello"
```

Why does the quote need a backslash? A plain `"` ends the string, so the compiler would think your text is over.

### Comments and spacing are for people
A **comment** is a note for the person who reads the code. The compiler skips it. `//` starts a comment that ends with the line. `/*` and `*/` can wrap many lines.

```cpp
#include <iostream>
using namespace std;

int main() {
    // greet the user first
    cout << "Welcome\n";
    /* The next line is switched off:
    cout << "Old text\n"; */
    return 0;
}
```

Output:

```text
Welcome
```

The compiler also ignores extra spaces and empty lines between words. So why push lines to the right inside `{ }`? It is called **indentation**, and it shows your eye what belongs inside what. Use four spaces for each level. Interviewers read your code, and neat code looks like clear thinking.

### Reading the missing semicolon error
Everyone forgets a semicolon. Here it is missing after `"Hi\n"`:

```cpp
#include <iostream>
using namespace std;

int main() {
    cout << "Hi\n"
    return 0;
}
```

The compiler says:

```text
main.cpp:5:19: error: expected ';' before 'return'
```

Read it in three parts: the place (`line 5, position 19`), the word `error`, and the reason. It wanted a `;` before it met the word `return`. The word `return` is on line 6, but the hole is at the end of line 5.

A good habit: when the marked line looks fine, look at the end of the line above it. And always fix the **first** error only, then compile again. One missing symbol can cause ten messages, and nine of them vanish with the first fix.

### Two more errors you will meet today
C++ cares about capital letters. `Cout` and `cout` are different names, and only the second one exists:

```cpp
#include <iostream>
using namespace std;

int main() {
    Cout << "Hi\n";
    return 0;
}
```

The compiler says:

```text
main.cpp:5:5: error: 'Cout' was not declared in this scope
```

"Was not declared in this scope" means "I do not know this name here". Check three things: spelling, capital letters, and the two lines at the top. If you leave out `using namespace std;`, you get almost the same message for a correct `cout`, with a hint to write `std::cout`. If you leave out `#include <iostream>`, the hint tells you to add it.

### Later: a compiler on your own computer
The online compiler is enough for this whole track. When you want to work offline, install **g++**, a free C++ compiler.

- Windows: install MSYS2 from msys2.org, open its UCRT64 window and run `pacman -S mingw-w64-ucrt-x86_64-gcc`
- Ubuntu or Debian Linux: `sudo apt install g++`
- Mac: `xcode-select --install`, which gives you a compiler that answers to the name `g++`

Then open a terminal in the folder with your file and type two commands:

```
g++ main.cpp -o main      compile main.cpp, name the result "main"
./main                    run it
```

`-o` means "output name". If the first command prints nothing, that is good news: no errors.

## Do it
Lab: **Print a visiting card**. Six small tasks: one line, two lines, a tab table, quotes inside text, a small box of stars, and a sum that the computer adds for you.
Edit `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main`

## Check yourself
Take the 7-question quiz. Aim for 6 out of 7 before you move on.

## Interview angle
- "Explain each line of a Hello World program" is asked in real fresher interviews. Answer line by line, slowly.
- Know why `main` returns `int`, and what 0 means.
- `\n` against `endl` is a favourite small question. The interview part of this unit has the full answer.
