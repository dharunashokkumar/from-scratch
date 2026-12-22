# Interview: Functions

### Q: What is a function, and why do we use functions?
**Mode:** no-ai

A function is a named block of code that does one job. It can take values in through parameters and give one value back with `return`, or give nothing back if its type is `void`.

We use functions for three reasons:
1. **No repetition.** Write the code once and call it many times. A fix in one place fixes every use.
2. **Easier to read.** `if (isEven(n))` says what it means.
3. **Easier to test.** You can check one small job at a time.

```cpp
int add(int a, int b) { return a + b; }   // definition
int total = add(2, 3);                    // call, total is 5
```

**Follow-ups:**
- What is the difference between a function's declaration and its definition? (The declaration, or prototype, gives only the name and types. The definition also has the body.)
- Can a function return two values? (Not directly. Return a struct, or use reference parameters.)

### Q: What is the difference between a parameter and an argument?
**Mode:** no-ai

A parameter is the variable name in the function's definition. An argument is the real value you pass when you call it. In `int square(int n)`, `n` is the parameter. In `square(4)`, `4` is the argument. Some books say "formal parameter" and "actual parameter" for the same two things.

**Follow-ups:**
- What are default arguments? (`void line(int count = 10)` lets you call `line()` and get 10. Defaults must be on the last parameters.)
- What happens if you pass a `double` to an `int` parameter? (It is converted and the part after the point is cut off.)

### Q: What does main return, and to whom?
**Mode:** no-ai

`main` returns an `int` to the operating system, the program that started yours. 0 means "everything went well". Any other number means "something went wrong". Scripts and build tools read this number. If you leave out `return 0;`, C++ adds it for you, but only in `main`.

**Follow-ups:**
- How do you see this number in a Linux terminal? (Run the program, then `echo $?`.)
- Is `void main()` correct C++? (No. The standard says `main` returns `int`.)

### Q: What is function overloading?
**Mode:** no-ai

Two or more functions may share one name if their parameter lists are different. The compiler picks the right one by looking at the arguments.

```cpp
int add(int a, int b) { return a + b; }
double add(double a, double b) { return a + b; }
```

`add(1, 2)` uses the first and `add(1.5, 2.5)` uses the second. The return type alone is not enough: `int f()` and `double f()` together is an error, because from the call `f();` the compiler could not tell which one you want.

**Follow-ups:**
- What does `add(1, 2.5)` do with these two? (It is an error, "ambiguous": both are equally good matches.)
- Is overloading possible in C? (No, it is a C++ feature.)

### Q: An AI assistant wrote this function for "return the largest of three numbers". Review it.
**Mode:** ai-pair

```cpp
int largest(int a, int b, int c) {
    if (a > b && a > c) return a;
    if (b > a && b > c) return b;
    if (c > a && c > b) return c;
}
```

Problem: when the largest value appears twice, no `if` is true. For `largest(5, 5, 1)` the function reaches the closing brace without a `return`, so the result is undefined. The compiler warns: "control reaches end of non-void function".

How to check: compile with `-Wall`, then test equal values such as 5 5 1 and 7 7 7.

Fix: carry the best value so far, which has only one way out.

```cpp
int largest(int a, int b, int c) {
    int best = a;
    if (b > best) best = b;
    if (c > best) best = c;
    return best;
}
```

**Follow-ups:**
- Which test values would you write first for this function? (All different in every position, two equal, all equal, negatives.)
- What would you ask the AI next? ("Handle ties and make sure every path returns a value.")
