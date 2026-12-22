# Interview: Arrays

### Q: Find the second largest number without sorting.
**Mode:** no-ai

One pass with two boxes is enough:

```cpp
int best = INT_MIN, second = INT_MIN;
for (int i = 0; i < n; i++) {
    if (a[i] > best) {
        second = best;
        best = a[i];
    } else if (a[i] < best && a[i] > second) {
        second = a[i];
    }
}
```

`INT_MIN` is the smallest `int`, from the header `climits`. When a new largest value comes, the old one moves down to second place. The check `a[i] < best` skips equal values.

Before I write, I ask: does 9 9 7 have the second largest value 7 or 9? And what should I return if all numbers are equal?

**Follow-ups:**
- What does it cost? (One loop over n elements and two extra variables.)
- What is the most common mistake? (To forget the `else if`. Then 9 3 7 gives 9 as the only value found, because 7 never becomes larger than 9.)

### Q: Why do array indexes start at 0?
**Mode:** no-ai

The elements lie next to each other in memory. The index is the distance from the start. The computer calculates: address of the start + index × size of one element. For the first element the distance is 0. That is also why reading `a[i]` takes the same time for every `i`.

**Follow-ups:**
- What does `int a[5]` need in memory? (5 × 4 = 20 bytes with a 4-byte `int`.)

### Q: What happens when you access an array out of range?
**Mode:** no-ai

It is undefined behaviour. C++ does not check. Reading gives junk, writing can damage other variables, and sometimes the program crashes with a segmentation fault. The same program can look fine today and fail tomorrow.

I prevent it with loops that go from 0 to `i < n`, and I test with a sanitizer. With `std::array` or `std::vector` I can use `.at(i)`, which does check.

**Follow-ups:**
- Why does C++ not check by itself? (Speed. The idea of the language is that you do not pay for what you do not ask for.)

### Q: An assistant wrote this function to count the elements of an array. It gives 2 for 10 elements. Why?
**Mode:** ai-pair

```cpp
int length(int a[]) {
    return sizeof(a) / sizeof(a[0]);
}
```

`sizeof(a) / sizeof(a[0])` works only where the array was made. As a parameter, `int a[]` is not an array. It is the address of the first element, called a pointer. An address has 8 bytes on most machines, and an `int` has 4, so the result is always 2.

Fix: give the size as a second parameter, or use `std::vector`, which knows its own size. The compiler warns about this code, so I would ask the assistant for a version without warnings and test it with 3 and with 10 elements.

**Follow-ups:**
- How do you get the size where the array was made? (`std::size(a)` in modern C++, from the header `iterator`.)
