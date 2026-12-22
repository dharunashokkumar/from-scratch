# Interview: What a program is

### Q: What is a compiler, and why do we need one?
**Mode:** no-ai

A compiler is a program that translates source code, which people can read, into machine code, which the processor can run. We need it because the processor understands only machine code, and writing that by hand is slow and full of mistakes. While it translates, the compiler also checks the grammar and the types, so many mistakes are caught before the program ever runs.

For C++ a common compiler is g++. It reads `main.cpp` and produces an executable file.

**Follow-ups:**
- What happens to the executable if you change the source code? (Nothing. You must compile again.)
- Name one mistake that a compiler cannot catch. (A wrong formula: the grammar is fine.)

### Q: What is the difference between a compiler and an interpreter?
**Mode:** no-ai

A compiler translates the whole program first and produces an executable. You run that file later, as many times as you like, without the source code. C and C++ work this way. An interpreter reads the program and carries it out directly, piece by piece, each time you run it. Python is usually described this way.

What follows from that: compiled programs normally run faster, and grammar mistakes show up before the run. Interpreted programs are quicker to try out, but some mistakes appear only when that line is reached.

A careful answer adds that many languages mix both. Java is compiled to bytecode, and then a virtual machine runs it.

**Follow-ups:**
- Is Java compiled or interpreted? (Both: compiled to bytecode, then run by the JVM.)
- Why might a team accept a slower language? (Faster to write and change.)

### Q: What is the difference between a compile-time error and a run-time error?
**Mode:** no-ai

A compile-time error is found by the compiler while it translates, for example a missing semicolon. No new executable is made. (If an older one is still in the folder, it is the old program: do not test with it.) A run-time error happens while the program is running, for example when it divides a whole number by zero, or when a file it needs is not there. The program may crash, or it may go on with wrong data: C++ does not stop by itself when a file cannot be opened, so the program has to check.

There is a third kind, the logical error: the program runs to the end, but the answer is wrong. The compiler does not report it. You find it by comparing the output with the expected result.

**Follow-ups:**
- Which of the three is the easiest to fix, and why? (Compile-time: the message gives the line number.)
- Which is the most dangerous in a banking app? (Logical: nobody notices until money is wrong.)

### Q: You asked an AI assistant for a program that prints the steps to make tea. It compiles and runs. Are you done?
**Mode:** ai-pair

```cpp
cout << "Boil water\n";
cout << "Pour in cup\n";
cout << "Add tea leaves\n";
```

No. "It compiles" only says that the compiler found no broken rule. It does not know what I wanted. I still run it and compare the output with the steps I expected. Here the last two lines are in the wrong order: the leaves must go in before pouring. No compiler reports that. (The three lines are only the part inside `main`.)

What I would do: write the expected output first, run the program, compare line by line, then either swap the two lines myself or tell the assistant exactly what is wrong: "Add tea leaves must come before Pour in cup".

**Follow-ups:**
- Why write the expected output before you run the program? (So you are not tempted to accept whatever appears.)
- What would you do if you did not understand a line the assistant wrote? (Ask what it does and test it alone before keeping it.)
