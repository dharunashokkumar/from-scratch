# Interview: Copying objects

### Q: What is the difference between a shallow copy and a deep copy? Draw it.
**Mode:** no-ai

A shallow copy copies each member as it is. If a member is a pointer, only the address is copied, so both objects share one block. A deep copy makes a new block and copies the contents, so the objects are independent.

```
shallow:  a[5000] --> block 5000 <-- b[5000]
deep:     a[5000] --> block 5000      b[6000] --> block 6000
```

The shallow version is fine for numbers and strings. It is wrong when the class frees the block in its destructor, because it would be freed twice.

**Follow-ups:**
- Which one does the compiler give you? (Member-wise copy, so shallow for raw pointers.)
- Does a class with a `vector` member need its own copy constructor? (No. `vector` copies itself deeply.)

### Q: When is the copy constructor called?
**Mode:** no-ai

When a new object is made from an existing one: `T b = a;`, `T b(a);`, when an object is passed by value, and sometimes when a function returns by value. For returns, the compiler often leaves the copy out and builds the result directly in place. This is called return value optimisation. `b = a` for an existing `b` is not a copy construction, it is an assignment.

**Follow-ups:**
- Why must its parameter be a reference? (By value it would need itself, without end.)
- Why `const`? (The source must not change, and temporary objects can be copied too.)

### Q: Write operator= for a class that owns an int array, and explain each line.
**Mode:** no-ai

I check `this == &o` first, so that `a = a` is harmless. Then I allocate the new array and copy the elements. Only then do I `delete[]` the old array, store the new pointer and the size, and return `*this` by reference, so that `a = b = c` works. The order matters: if `new` throws, my object still has its old, valid data.

**Follow-ups:**
- What is copy-and-swap? (Take the parameter by value, swap members with it, and let its destructor free the old data.)

### Q: Explain the rule of three, five and zero.
**Mode:** no-ai

Three: if I need my own destructor, copy constructor or copy assignment, I need all three, because the class owns something. Five: since C++11 I add the move constructor and move assignment for speed. Zero: if all members manage themselves, such as vector, string or unique_ptr, I write none of them. In real projects I aim for zero.

**Follow-ups:**
- What does a move do with the source? (It takes the pointer over and leaves the source empty but valid.)

### Q: An AI assistant says this class is finished. A test crashes with "double free". Why?
**Mode:** ai-pair

```cpp
class Buffer {
    char* p;
public:
    Buffer(int n) : p(new char[n]) {}
    ~Buffer() { delete[] p; }
};
```

The destructor is there, but copying is still the shallow default. As soon as somebody passes a `Buffer` by value or stores one in a vector, two objects hold the same address and both delete it. I would either write the copy constructor and `operator=`, or delete both if copies make no sense. The best fix is a `std::vector<char>` member and no destructor at all. I confirm the bug and the fix with `-fsanitize=address`.

**Follow-ups:**
- Why did it work in the first test? (No copy was made there.)
- What would `unique_ptr<char[]>` change? (Copying would no longer compile, so the bug could not happen.)
