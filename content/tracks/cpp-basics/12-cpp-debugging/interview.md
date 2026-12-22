# Interview: Debugging

### Q: Your program gives a wrong answer. What do you do?
**Mode:** no-ai

1. I find a small input that fails, and I write down the right answer.
2. I do a dry run, or I print the important variables in the middle.
3. I look for the first moment when a value is not what I expect.
4. I change one thing there.
5. I run all tests again, also the ones that passed before.

I do not change lines at random. That can hide the bug or add a new one.

**Follow-ups:**
- What if it fails only on the server? (I compare the environment: the input, the compiler options, the sizes. Variables without a start value are a typical reason.)
- What is a debugger? (A tool, for example `gdb`, that stops the program at a line and lets you look at the variables there.)

### Q: What is the difference between a compile error, a runtime error and a logic error?
**Mode:** no-ai

A compile error breaks a rule of the language, so no program is built. A runtime error happens while the program runs, for example a division by zero, and it stops the program. A logic error gives no message at all: the program runs, but the answer is wrong. Logic errors are the hardest, because you must notice them yourself with tests.

**Follow-ups:**
- Which kind is an overflow of an `int`? (A silent one. It is undefined behaviour, so no result is promised. Usually you see only a wrong number.)

### Q: Find the error in this program.
**Mode:** no-ai

```cpp
int n = 5, fact = 1;
for (int i = 1; i <= n; i++);
{
    fact = fact * n;
}
cout << fact << "\n";
```

There are two errors. The semicolon after the `for` makes an empty loop body, so the block runs only once. And the block multiplies by `n`, not by `i`. The output is 5, but 5! is 120. With only the first fix it would show 3125, which is 5 to the power of 5.

**Follow-ups:**
- Does the compiler help? (Yes, `-Wall` warns about the empty body or the misleading spaces. Read the warnings.)

### Q: You paste a failing program into an AI assistant, and it returns a new version. How do you use it?
**Mode:** ai-pair

I do not simply copy it. First I give it the failing input, the output that I get and the output that I expect. Then I ask for the reason and the smallest change, not for a new program.

After that I check the reason myself with a dry run on the failing input. I run all my tests, including the edge cases. If the assistant changed other lines too, I ask why, or I leave them out.

If I cannot explain the fix in my own words, I am not finished. In an interview, and at work, I must be able to defend every line.

**Follow-ups:**
- What may you not paste? (Passwords, keys and tokens: never. Company code and customer data: only if the company allows that tool for it.)
