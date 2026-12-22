# Interview: vector

### Q: What is the difference between an array and a vector?
**Mode:** no-ai

| | plain array | `vector` |
|---|---|---|
| size | fixed in the code | grows and shrinks while it runs |
| knows its size | no, not inside a function | yes, `size()` |
| copy with `=` | not possible | possible |
| passed to a function | only the address of the first element | copy, or reference with `&` |

Both keep their elements next to each other in memory, so `v[i]` is as fast as `a[i]`. My default is `vector`. A fixed small table can be a `std::array`.

**Follow-ups:**
- Where do the elements live? (Those of a vector are on the heap, a large free area of memory. A local array lives on the stack.)

### Q: How does a vector grow? What are size and capacity?
**Mode:** no-ai

`size` is the number of elements. `capacity` is the number of places that are already reserved. When `push_back` finds no free place, the vector gets a larger piece of memory, often twice as big or one and a half times, and moves all elements there. That single step is slow, but it happens rarely. On average `push_back` is cheap: we say constant time on average.

If I know the number of elements, I call `v.reserve(n)` first. Then no moving is needed.

**Follow-ups:**
- What is the difference between `reserve` and `resize`? (`reserve` only prepares memory, and the size stays. `resize` changes the number of elements.)

### Q: Find two numbers in a list with a given sum. Can you do it without two loops?
**Mode:** no-ai

The simple way tries every pair with two nested loops. That is about n × n / 2 steps.

If the list is sorted, I can use two pointers: one at the start, one at the end. If the sum is too small, I move the left one to the right. If it is too big, I move the right one to the left. That needs only one walk. If I need the original positions, I use a `unordered_map` that remembers for each value where I saw it.

**Follow-ups:**
- What about the same element used twice? (The two positions must be different, so the inner loop starts at `i + 1`.)

### Q: An assistant wrote this to remove all even numbers. Some even numbers survive. Why?
**Mode:** ai-pair

```cpp
for (int i = 0; i < (int)v.size(); i++) {
    if (v[i] % 2 == 0) {
        v.erase(v.begin() + i);
    }
}
```

After `erase`, all elements behind the gap move one place to the left. The next element now has the index `i`, but the loop goes to `i + 1` and skips it. So of two even numbers next to each other, one stays. The input 1 2 3 4 5 hides the bug, and 2 2 shows it.

Fix: increase `i` only if nothing was erased. Or build a new vector with the elements that stay, which is also faster. In C++20 there is a ready tool: `erase_if(v, [](int x) { return x % 2 == 0; });`.

**Follow-ups:**
- Why is `erase` in a loop slow? (Each call moves all the elements behind it.)
