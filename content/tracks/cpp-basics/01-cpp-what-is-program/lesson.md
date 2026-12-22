---
id: cpp-what-is-program
title: What a program is
track: cpp-basics
level: 0
minutes: 15
prerequisites: []
skills: [programs, compiler]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every app on your phone is a program that a person typed, line by line. Placement tests ask you to type small ones yourself. Before any rules, you need one clear idea: what a program is, and how the text you type becomes something that runs. You need no maths and no earlier coding for this.

## Picture
![diagram](diagram.d2)
Read it from top to bottom. You write text. The compiler checks it and translates it. The computer runs the result, and you see the output. If the compiler finds a mistake, you go back to the text and fix it.

## 💡 Understand it simply

**🏠 Real-life picture**
Your cousin Kumar has never made tea, and he follows orders without thinking. You write the steps on a paper in Tamil. Kumar reads only Hindi, so a translator turns the paper into Hindi first. Then Kumar does step 1, step 2, step 3, exactly as written. If you forget "switch off the stove", the stove stays on.

- program = the paper with the steps (a list of instructions)
- instruction = one step on the paper (one thing to do)
- source code = the paper in your language (the text you type)
- compiler = the translator (checks the text and turns it into the computer's language)
- machine code = the Hindi copy (what the computer can follow)
- running = Kumar doing the steps (one after another, top to bottom)
- output = the tea he hands you (what you see on the screen)

Three words that beginners mix up:

```
WORD       WHO DOES IT     WHAT HAPPENS
write      you             you type the source code
compile    the compiler    text is checked and translated
run        the computer    the steps are carried out
```

**🎬 What the program does, step by step**

This is a whole C++ program. You do not need to understand each symbol today. Look only at the three lines in the middle.

```cpp
#include <iostream>
using namespace std;

int main() {
    cout << "Boil water\n";
    cout << "Add tea\n";
    cout << "Pour in cup\n";
    return 0;
}
```

`cout << "..."` means "show this text on the screen". `\n` means "go to the next line".

```
STEP                       SCREEN AFTER IT
program starts             (empty)
cout << "Boil water\n";    Boil water
cout << "Add tea\n";       Boil water / Add tea
cout << "Pour in cup\n";   Boil water / Add tea / Pour in cup
return 0;                  the program ends, the text stays
```

What if you swap the first and last lines? The computer will not complain: it prints "Pour in cup" first, because it follows the order and not the meaning.

## Learn

### A program is a list of instructions
A **program** is a list of instructions for a computer. Each instruction is one small thing: show some text, add two numbers, remember a value. In C++ an instruction is called a **statement**, and it ends with a semicolon `;`, the way a sentence ends with a full stop.

```cpp
#include <iostream>
using namespace std;

int main() {
    cout << "Hello, I am a program\n";
    return 0;
}
```

Output:

```text
Hello, I am a program
```

Big programs such as a banking app are the same idea with more statements. Nobody writes them in one go. People write a few lines, run them, look at the result, and add a few more. You will work the same way from today.

### The computer goes from top to bottom
The computer runs the first statement, finishes it, then runs the next one. It never looks ahead, and it never goes back unless you tell it to. So the order of your lines is part of the meaning.

```cpp
#include <iostream>
using namespace std;

int main() {
    cout << "Wear shoes\n";
    cout << "Wear socks\n";
    return 0;
}
```

Output:

```text
Wear shoes
Wear socks
```

A person would say "socks first!". The computer does not know what socks are. It printed the shoes line first because you wrote it first. When a result looks strange, read your program from the top, one line at a time, and ask "what is on the screen after this line?".

### It does what you wrote, not what you meant
A friend guesses what you mean. A computer does not. It copies even your spelling mistakes.

```cpp
#include <iostream>
using namespace std;

int main() {
    cout << "Good mornin";
    cout << "Ravi\n";
    return 0;
}
```

Output:

```text
Good morninRavi
```

Two things went wrong. The letter g is missing, and there is no space or new line between the two texts. The computer added nothing, because nothing told it to. This is good news: the computer is never moody. The same program with the same input gives the same result, so every mistake has a reason you can find in the text.

### From your text to a running program
The computer's chip understands only **machine code**: long rows of numbers. You write **source code**: text that people can read, saved in a file such as `main.cpp`. A program called the **compiler** sits between them.

1. You write the source code.
2. The compiler reads all of it and checks the grammar of the language.
3. If the grammar is right, it writes a new file with machine code. This file is called the **executable**.
4. The computer runs the executable.

Steps 2 and 3 together are called **compiling** or building. Change the text and you must compile again, because the old executable still holds the old instructions. Forgetting this is a common first-week surprise: "I fixed it, but nothing changed!"

### Run code now, with nothing installed
You do not need to install anything today. An **online compiler** is a web page that compiles and runs your code on another computer and shows you the output.

1. Search for "online C++ compiler". OnlineGDB and Programiz both have free ones, and they work on a phone too.
2. If the page has a language menu, choose C++.
3. Delete the sample code, and type one of the programs above. Type it, do not paste it: your fingers learn the symbols.
4. Press **Run** and look at the output box.
5. Change the text inside the quotes and run it again.

The labs on this site work the same way: you edit a file and tests check it. In the next lesson you will also see how to install a compiler on your own computer, for later.

### Two kinds of mistakes
Mistakes in programs are called **bugs**, and everyone makes them, every day. There are two main kinds.

The first kind breaks the grammar, and the compiler stops you. Here the text has no closing quote:

```cpp
#include <iostream>
using namespace std;

int main() {
    cout << "Hello;
    return 0;
}
```

The compiler says:

```text
main.cpp:5:13: error: missing terminating " character
```

Read it as: file `main.cpp`, line 5, position 13, then the problem. No program was made, so nothing runs.

The second kind has perfect grammar but the wrong result, like socks after shoes. The compiler cannot see it. Only you can, by comparing the output with what you wanted.

## Do it
Lab: **Fix the instruction list**. The file has five small tasks: put lines in the right order, correct a text, remove a line, add a line, and fix the line breaks. You only move or change `cout` lines.
Edit `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main`

## Check yourself
Take the 6-question quiz. Aim for 5 out of 6 before you move on.

## Interview angle
- "What does a compiler do?" is a common first question in fresher interviews at service companies.
- A good answer has three words in the right order: write, compile, run.
- Interviewers like to hear the difference between a compile error and a wrong result.
- The interview part of this unit has the full answers.
