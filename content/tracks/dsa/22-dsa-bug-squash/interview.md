# Interview: Bug squash, debugging an existing C++ codebase

### Q: You get a repository you have never seen and one failing test. You have 45 minutes. Walk me through the first 15.
**Mode:** no-ai

1. Read the failing test and the spec (README, comments, the `io` description). Say the bug in one sentence: "top 2 prints three orders".
2. Build with warnings and sanitizers: `-g -O0 -Wall -Wextra -fsanitize=address,undefined`. Read every warning, some are the bug.
3. Run the whole test suite, not just the failing test, to see the full picture and which behaviour already works.
4. Reproduce with the smallest input: cut the test input down until it barely still fails.
5. Find the entry point for that command (`main` dispatches `top` to `OrderBook::top`) and read only that path.
6. State a hypothesis out loud and test it with a print, an `assert` or gdb (`break`, `run`, `next`, `print`).

I would not refactor or "clean up" anything before the failing test passes; unrelated changes make the diff hard to review and can add new bugs.

**Follow-ups:**
- The bug only shows up with optimisation on (-O2) and not with -O0. What does that suggest? (Undefined behaviour: uninitialised variable, out-of-bounds, signed overflow.)
- How do you decide you are done?

### Q: This should remove every order with qty below a limit. A test shows one small order survives. Find and fix the bug.
**Mode:** no-ai

```cpp
for (size_t i = 0; i < book.size(); i++)
    if (book[i].qty < minQty) book.erase(book.begin() + i);
```

When `book[i]` is erased, every later element shifts one slot left, so the next order moves into slot i. Then `i++` steps past it without checking it. Two small orders next to each other: the second survives. Fix 1: only move i when nothing was erased. Fix 2 (better): the erase-remove idiom, which is also O(n) instead of O(n^2), because each single erase shifts the tail.

```cpp
book.erase(remove_if(book.begin(), book.end(),
                     [&](const Order& o) { return o.qty < minQty; }),
           book.end());
```
In C++20 there is also `std::erase_if(book, pred)`.

**Follow-ups:**
- The same loop written with a range-for and an iterator: what changes? (Iterators after the erased one are invalidated: undefined behaviour.)
- Other code also keeps per-symbol totals. How do you keep them in sync with remove_if?

### Q: What is wrong here, and why does it sometimes print the right value?
**Mode:** no-ai

```cpp
vector<int> v = {1, 2, 3};
int& first = v[0];
v.push_back(4);
cout << first << "\n";
```

`first` is a reference to the vector's first slot. If `push_back` finds no spare capacity, the vector allocates a bigger buffer, copies the values and frees the old one. `first` still refers to the freed memory: reading it is undefined behaviour (use-after-free). It may "work" because the freed memory still holds 1 for a while, which is why tests can pass by luck. ASan reports it as heap-use-after-free. Fix: keep the index (`v[0]`) instead of a reference, or take the reference after the last `push_back`, or call `reserve` first if you know the final size.

**Follow-ups:**
- Which containers do not move existing elements on insert? (std::list and std::map never do. std::deque keeps references valid on push_back and push_front, but not iterators.)
- Your class stores `Order*` pointers into a `vector<Order>`. How would you redesign it?

### Q: An AI assistant suggests this fix for a negative notional total. Do you accept it?
**Mode:** ai-pair

```cpp
long long notional(const string& symbol) const {
    long long total = 0;
    for (const Order& o : book_)
        if (o.symbol == symbol) total += (long long)(o.price * o.qty);   // "cast to avoid overflow"
    return total;
}
```

Verify before accepting: run the failing test (price 2,500,000, qty 1000). The cast is applied to the result of `o.price * o.qty`, which is still computed in int and has already overflowed (signed overflow is undefined behaviour; in practice it wraps). The accumulator change is right, the cast is in the wrong place. Correct: `(long long)o.price * o.qty`, or give `Order` a `long long notional()` method and use it. To the assistant: "Your cast happens after the int multiplication. Test with price 2500000 and qty 1000 and show me the output." Scoring in AI-pair rounds rewards exactly this: running the failing case against the suggested fix rather than reading it and nodding.

**Follow-ups:**
- Could UBSan catch the original bug? Which flag?
- Prices can now be up to 10^12 and quantities up to 10^9. Is long long still enough? (10^21 > 9.2 * 10^18: no. Use __int128 or a decimal type.)

### Q: For "recent 10 prints nothing when 3 orders are open", the assistant proposes this patch. Review it.
**Mode:** ai-pair

```cpp
vector<Order> recent(int n) const {
    if (book_.empty()) return {};               // AI: "guard against underflow"
    vector<Order> out;
    size_t start = book_.size() - n;
    if (start < 0) start = 0;
    for (size_t i = start; i < book_.size(); i++) out.push_back(book_[i]);
    return out;
}
```

The guard only covers size 0. Rerun the failing test: with 3 orders and n = 10, `3 - 10` in size_t is still about 1.8 * 10^19, the loop runs zero times, and the output is still empty. `start < 0` can never be true for an unsigned type, which the compiler already says with `-Wextra`. Real fix: compare before subtracting, `size_t start = (size_t)n < book_.size() ? book_.size() - n : 0;`. Then rerun every test, including `recent 2` and the empty book. Ask the assistant for a counter-example check: "Show me the value of start for size 3 and n 10 with your patch."

**Follow-ups:**
- What if n can be negative?
- Would using `int` instead of `size_t` everywhere be a reasonable fix? What are the trade-offs?
