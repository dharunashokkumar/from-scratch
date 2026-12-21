# Interview: How programs use memory

### Q: What is the difference between a pointer and a reference in C++?
**Mode:** no-ai

A pointer is its own variable that stores an address. It can be `nullptr`, it can be changed to point somewhere else, and you read the target with `*p`. A reference is an alias, a second name for an existing variable. It must be bound when it is declared, it cannot be null, and it cannot be re-bound later. You use it like the original variable, with no `*`.

When to use which: references for function parameters that must exist (`void grow(std::vector<int>& v)`), pointers when "no object" is a valid answer or when you need to re-point (linked list `next`, tree `left`/`right`).

```cpp
void incRef(int& x) { x++; }          // caller: incRef(a);
void incPtr(int* x) { if (x) (*x)++; } // caller: incPtr(&a);
```

**Follow-ups:**
- Can you have a pointer to a pointer? Where is that useful? (Yes, `int**`; for example a function that changes the caller's head pointer.)
- What does `const int* p` mean compared to `int* const p`?

### Q: What is wrong with this function, and how do you fix it?
**Mode:** no-ai

```cpp
int* makeArray() {
    int arr[3] = {1, 2, 3};
    return arr;
}
```

`arr` lives in the stack frame of `makeArray`. The frame is popped when the function returns, so the caller gets a dangling pointer. Reading it is undefined behaviour: it may "work" in a quick test and print garbage later.

Fixes, best first:
1. Return a `std::vector<int>` by value. It owns its heap memory and frees it automatically, and the return is cheap (move or copy elision).
2. Allocate on the heap with `new int[3]` and document that the caller must `delete[]` it. This is easy to leak, so avoid it in real code.

```cpp
std::vector<int> makeArray() { return {1, 2, 3}; }
```

**Follow-ups:**
- Would `static int arr[3]` fix it? What new problem does that bring? (It survives, but every caller shares one array.)
- How would AddressSanitizer (`-fsanitize=address`) help here?

### Q: What is a memory leak, and how would you find one in a long-running service?
**Mode:** no-ai

A leak is heap memory that is never freed and that no pointer refers to any more, so it can never be freed. In a short program it does not matter much. In a server that runs for weeks, a small leak per request grows until the process is killed by the OOM killer or the container hits its memory limit.

How to find it: watch resident memory (RSS) grow over time in metrics, reproduce with a load test, then run with Valgrind (`valgrind --leak-check=full`) or AddressSanitizer's LeakSanitizer to get the allocation stack trace. How to prevent it: RAII, meaning an object that frees its resource in its destructor, such as `std::vector`, `std::string`, `std::unique_ptr`.

**Follow-ups:**
- What is the difference between a leak and a dangling pointer?
- Why does `std::unique_ptr` make leaks much less likely?

### Q: An AI assistant wrote this code to collect user ids and remember the first one. Review it.
**Mode:** ai-pair

```cpp
std::vector<int> ids;
ids.push_back(readId());
int* first = &ids[0];
for (int k = 0; k < 1000; k++) ids.push_back(readId());
log(*first);
```

How to verify: run it with `-fsanitize=address` and enough pushes to force a reallocation; ASan reports a heap-use-after-free. Small tests may pass by luck, so do not trust "it printed the right value once".

Bug: `first` points into the vector's heap block. When `push_back` exceeds the capacity, the vector moves everything to a new block and frees the old one, so `first` dangles.

Fix: store the index (`size_t firstIdx = 0;` then `ids[firstIdx]`), or copy the value (`int first = ids[0];`), or call `ids.reserve(1001)` before taking the pointer if you truly need a pointer.

Prompt to the AI: "This keeps a pointer into a vector across push_back. Rewrite it to store an index instead, and explain when vector iterators are invalidated."

**Follow-ups:**
- Which other vector operations can invalidate pointers? (`insert`, `emplace_back`, `resize`, `reserve`, `erase` for elements at or after the erased position.)
- Does `std::deque` behave the same way for pointers to elements?

### Q: An AI wrote this helper to copy a buffer. Find every problem.
**Mode:** ai-pair

```cpp
int* cloneBuffer(const int* src, int n) {
    int* dst = new int[n];
    for (int i = 0; i <= n; i++) dst[i] = src[i];
    return dst;
}
// caller
int* c = cloneBuffer(data, n);
use(c);
delete c;
```

Problems:
1. `i <= n` reads and writes one element past the end (off by one). It must be `i < n`.
2. The caller uses `delete` instead of `delete[]` for memory from `new[]`. That is undefined behaviour.
3. Ownership is unclear: the raw pointer return makes leaks easy if `use(c)` throws before `delete`.

How to verify: a test with n = 0 and n = 1, plus a run under AddressSanitizer, which reports the heap-buffer-overflow at once.

Better version: return `std::vector<int>(src, src + n)`, which copies in O(n) and frees itself.

**Follow-ups:**
- What should happen when n is 0? Is `new int[0]` legal? (Yes, it returns a non-null pointer you must not dereference, and you still `delete[]` it.)
- How would you ask the AI to add tests that would have caught the off-by-one?
