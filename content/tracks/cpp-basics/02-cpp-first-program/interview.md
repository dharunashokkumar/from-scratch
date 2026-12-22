# Interview: Your first C++ program

### Q: Explain every line of a Hello World program in C++.
**Mode:** no-ai

```cpp
#include <iostream>
using namespace std;

int main() {
    cout << "Hello, World!\n";
    return 0;
}
```

1. `#include <iostream>` brings in the standard input and output library, which defines `cout`. Lines that start with `#` are handled by the preprocessor, a step that runs before the real compiling.
2. `using namespace std;` lets me write `cout`; the full name is `std::cout`.
3. `int main()` is the entry point. `int` says that it gives a whole number back to the operating system.
4. `cout << "Hello, World!\n";` sends the text to the screen, and `\n` moves to a new line.
5. `return 0;` ends the program and reports success.

**Follow-ups:**
- What if you leave out `return 0;`? (In C++, `main` then returns 0 by itself. Other functions do not get this favour.)
- Why do many teams avoid `using namespace std;`? (In a big project your own names can clash with names in `std`.)

### Q: What is the difference between "\n" and endl?
**Mode:** no-ai

Both move to a new line. `endl` also **flushes** the output, which means that it forces the text waiting in memory out to the screen right now. Doing that once is nothing, but doing it a hundred thousand times in a loop is slow. So in coding tests with a lot of output I use `"\n"`.

**Follow-ups:**
- When is a flush useful? (When you want the text to appear before a long calculation or a possible crash.)
- Does the output look different? (No, if the program ends normally. If it crashes, text that was not flushed can be lost.)

### Q: Why does main return int and not void?
**Mode:** no-ai

The operating system, or the script that started the program, wants to know if it worked. The number that `main` returns is that report: 0 means success, any other number means a problem. `void` would mean "gives nothing back". The C++ standard requires `int main`, and g++ rejects `void main()` with an error.

**Follow-ups:**
- Where can you see the returned number on Linux? (Type `echo $?` right after the program ends.)
- Who uses it in real life? (Automatic build tools: they stop when a step returns something other than 0.)

### Q: An AI assistant gave you this program and says "it prints the menu". It does not compile. Find the mistakes.
**Mode:** ai-pair

```cpp
// not real C++: this one has mistakes on purpose
#include <iostream>
using namespace std;

int main() {
    cout << "1. Tea\n"
    cout << '2. Coffee\n';
    return 0
}
```

I compile it and read the first error, not the whole list. There are three mistakes:

1. No semicolon after `"1. Tea\n"`.
2. Single quotes around `2. Coffee\n`. Text needs double quotes. Single quotes are only for one character. The compiler may give only a warning here and print a strange number, so this one is easy to miss.
3. No semicolon after `return 0`.

I fix one, compile again, and go on until it builds. Then I run it and check that the menu really shows two lines, because "it compiles" is not the same as "it is right".

**Follow-ups:**
- Why fix only one mistake at a time? (The first mistake can cause the later messages.)
- What would you tell the assistant so that it does better next time? (Paste the exact error text and ask it to explain the cause, not only to send new code.)
