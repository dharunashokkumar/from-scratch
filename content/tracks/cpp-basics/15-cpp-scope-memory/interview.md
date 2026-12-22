# Interview: Scope and the call stack

### Q: What is the difference between local, global and static variables?
**Mode:** no-ai

| | Local | Static local | Global |
|---|---|---|---|
| Created | inside a block | inside a function, with `static` | outside all functions |
| Lives until | the block ends | the program ends | the program ends |
| Can be used in | that block | that function | every function below it |
| Starting value if you give none | garbage | 0 | 0 |

A static local is useful for a counter that one function owns. Use globals rarely, because any function can change them.

**Follow-ups:**
- Where are they stored? (Locals on the stack. Static and global variables in the data area of the program, not on the stack.)
- Is `static int n = 0;` run on every call? (No, only the first time.)

### Q: What happens in memory when one function calls another?
**Mode:** no-ai

A new stack frame is put on top of the call stack. It holds the parameters, the local variables and the place to return to. The caller waits. When the called function returns, its frame is removed, and the caller continues at the saved place. The last function called is the first one to finish: LIFO.

**Follow-ups:**
- Why is it dangerous to return a reference to a local variable? (Its frame is gone, so the reference refers to dead memory.)
- What is a stack trace? (The list of calls on the stack at the moment of a crash.)

### Q: What is recursion? Write factorial with recursion and with a loop.
**Mode:** no-ai

Recursion means a function calls itself on a smaller problem until a base case stops it.

```cpp
long long factRec(int n) {
    if (n <= 1) return 1;            // base case
    return n * factRec(n - 1);
}

long long factLoop(int n) {
    long long answer = 1;
    for (int i = 2; i <= n; i++) answer *= i;
    return answer;
}
```

Both do n multiplications. The recursive one also keeps n frames on the stack, so the loop uses less memory. Recursion is the better choice for things that are nested by nature, such as trees and folders.

**Follow-ups:**
- What does `factRec(0)` give? (1, because 0! is defined as 1.)
- For which n does `long long` overflow? (20! still fits, 21! does not.)

### Q: What is a stack overflow and how do you fix it?
**Mode:** no-ai

The stack has a fixed size, often 8 MB on Linux. Too many nested calls, or one huge local array, use it up and the program crashes. Fixes: check that the base case exists and is reached, make each call smaller, change deep recursion to a loop, and use a `vector` for big data, because it keeps its elements on the heap.

**Follow-ups:**
- Which is more likely to overflow: recursion 100 deep or 10 million deep? (10 million deep.)

### Q: An AI assistant wrote this function to count vowel-free words, and it always returns 0 or 1. Why?
**Mode:** ai-pair

```cpp
int countCall(bool noVowel) {
    int count = 0;
    if (noVowel) count++;
    return count;
}
```

`count` is a normal local variable. Every call makes a new one that starts at 0, so the function forgets the earlier calls.

Two fixes:
1. Quick: `static int count = 0;`. But then it can never be reset, and two different lists would share one counter.
2. Better: let the caller own the counter: `void countCall(bool noVowel, int& count)`.

How to check: call it three times with `true` and expect 1, 2, 3.

**Follow-ups:**
- Why is hidden state such as a static counter bad for tests? (The result depends on earlier calls, so the order of the tests matters.)
