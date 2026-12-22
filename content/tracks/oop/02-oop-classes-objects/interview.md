# Interview: Classes and objects in C++

### Q: Difference between struct and class in C++?
**Mode:** no-ai

Only the default access. In a struct, members and base classes are public unless you say otherwise. In a class they are private. Both can have member functions, constructors, private parts and inheritance. By convention I use a struct for simple data without rules, such as a coordinate, and a class when the data must stay valid.

**Follow-ups:**
- How is a C struct different? (No member functions, no access words, no constructors.)
- Can a struct inherit from a class? (Yes. The default access is then public, because the derived type is a struct.)

### Q: Why does an empty class have size 1?
**Mode:** no-ai

Every object must have its own address, so that `&a != &b` for two different objects and so that array elements are apart. With size 0, all elements of `Empty arr[10]` would sit at the same address. So the compiler gives the class one unused byte.

**Follow-ups:**
- Size of a class with one `char` and one `int`? (Usually 8: 1 + 3 bytes of padding + 4.)
- How can the order of members change the size? (`char, int, char` is usually 12, `int, char, char` is usually 8.)

### Q: What is the difference between creating an object as `Player p;` and as `Player* p = new Player;`?
**Mode:** no-ai

`Player p;` makes the object right there. A local one lives on the stack and is removed automatically at the end of its block. `new Player` makes it on the heap and returns its address. It lives until someone calls `delete`. If nobody does, the memory leaks. Prefer the first form, and when an object must outlive the block, prefer `std::unique_ptr`, which deletes for you.

**Follow-ups:**
- What does the arrow do? (`p->run()` is `(*p).run()`.)
- What does `Player p();` mean? (It declares a function named p that returns a Player. It is not an object. This is a known trap.)

### Q: An AI assistant gave you this class and says it "does not compile for no reason". Find both mistakes.
**Mode:** ai-pair

```cpp
// does not compile
class Counter {
    int n = 0;
    void up() { n++; }
}
int main() {
    Counter c;
    c.up();
}
```

First, the semicolon after the closing brace of the class is missing. Second, there is no `public:`, so `up()` is private and `main()` cannot call it. Fix both and compile again after each fix, because the first error can hide the second one. I would not make `n` public, since the fix needs only `up()` to be public.

**Follow-ups:**
- Why does the compiler report the first error near `int main`? (It is still reading a declaration, so it notices the problem only at the next word.)
- Would `struct` instead of `class` make it work? (The access problem would go away, but `n` would be open to everyone.)
