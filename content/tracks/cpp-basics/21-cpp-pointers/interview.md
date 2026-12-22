# Interview: Pointers

### Q: What is the difference between a pointer and a reference?
**Mode:** no-ai

| | pointer `int* p` | reference `int& r` |
|---|---|---|
| can be empty | yes, `nullptr` | no |
| needs a value at the start | no, but it should have one | yes |
| can change its target | yes, `p = &other` | no |
| how to reach the value | `*p` | `r` |

I use a reference for parameters that must exist. I use a pointer when "nothing" is a valid answer, or when the target changes, as in a linked list.

**Follow-ups:**
- What does `r = other;` do for a reference? (It copies the value of `other` into the target. The reference stays with its variable.)

### Q: What are a dangling pointer, a null pointer and a memory leak?
**Mode:** no-ai

A **null pointer** holds no address (`nullptr`). You can check for it. A **dangling pointer** holds the address of something that no longer exists, for example after `delete`, or the address of a local variable whose function has ended. You cannot check for it. A **memory leak** is memory from `new` that nobody can reach or give back any more.

```cpp
int* bad() { int x = 5; return &x; }   // dangling: x is gone
void leak() { int* p = new int(5); }   // p is gone, the memory is not
```

**Follow-ups:**
- How do you avoid them? (I use `vector`, `string` and `unique_ptr`, which clean up by themselves, and I test with the address sanitizer.)

### Q: What does this print?
**Mode:** no-ai

```cpp
int a[] = {10, 20, 30};
int* p = a;
cout << *p++ << " ";
cout << *p << " ";
cout << ++*p << "\n";
```

It prints `10 20 21`. `*p++` means `*(p++)`: it gives the value at the old place, 10, and then moves the pointer. Now `*p` is 20. `++*p` raises the value itself to 21, so `a[1]` is changed.

In real code I would write this in separate lines.

**Follow-ups:**
- What is the difference between `const int* p` and `int* const p`? (In the first, the value may not be changed through `p`. In the second, `p` itself may not move. Read it from right to left.)

### Q: An assistant wrote this function to make a list of n squares. Review it.
**Mode:** ai-pair

```cpp
int* squares(int n) {
    int result[100];
    for (int i = 0; i < n; i++) result[i] = i * i;
    return result;
}
```

`result` is a local array. It is destroyed when the function ends, so the caller gets a dangling pointer. The compiler even warns: "address of local variable returned". It may look right in a small test, because the memory is not yet used again. Also, more than 100 elements write outside of the array.

The best fix is to return a `vector<int>`: it knows its size and cleans up. `new int[n]` would work too, but then every caller must remember `delete[]`.

I would run it with the address sanitizer and with n = 200.

**Follow-ups:**
- Is it slow to return a vector? (No. The compiler builds it directly at the caller or moves it, without copying the elements.)
