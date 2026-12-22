# Interview: struct

### Q: What is the difference between struct and class in C++?
**Mode:** no-ai

Only the default access. In a `struct`, members and base classes are public by default. In a `class`, they are private. Both can have functions, constructors and private parts.

By custom, people use `struct` for simple data that belongs together, such as a point, and `class` when the object must protect its data with rules, such as a bank account.

**Follow-ups:**
- And in C? (There a struct has no member functions, and you write `struct Student s;`.)

### Q: Why can the size of a struct be larger than the sum of its members?
**Mode:** no-ai

Because of **padding**. The processor reads an `int` best from an address that can be divided by 4. So the compiler adds unused bytes between members.

```cpp
struct A { char c; int n; char d; };   // usually 12 bytes
struct B { int n; char c; char d; };   // usually 8 bytes
```

Both have the same members with 6 bytes of data. In A, 3 bytes are added after `c` and 3 after `d`. Ordering the members from large to small saves space.

**Follow-ups:**
- When does it matter? (With millions of objects in memory, or when you write the bytes to a file.)

### Q: Sort a list of students by marks, and by name if the marks are equal.
**Mode:** no-ai

```cpp
sort(all.begin(), all.end(), [](const Student& a, const Student& b) {
    if (a.marks != b.marks) return a.marks > b.marks;
    return a.name < b.name;
});
```

The third argument answers "does a come before b?". Here it is a **lambda**, a small function without a name, written in place. A normal function works as well.

**Follow-ups:**
- Why not `>=`? (`sort` needs a strict order. Two equal elements must give `false` both ways round. Otherwise the behaviour is undefined.)
- How do you keep the input order for equal marks? (Use `stable_sort` and compare only the marks.)

### Q: An assistant wrote a function that gives every student 5 bonus marks. Nothing changes. Why?
**Mode:** ai-pair

```cpp
void bonus(vector<Student> all) {
    for (auto s : all) {
        s.marks += 5;
    }
}
```

There are two copies too many. `vector<Student> all` is a copy of the list. And `auto s` is a copy of each student (`auto` means: the compiler finds the type). Both need `&`: `vector<Student>& all` and `auto& s`.

If I fix only one of them, it still does not work. So I would test by printing one student before and after the call. I would also ask what should happen above 100 marks, because the task does not say it.

**Follow-ups:**
- When is `auto` a bad idea? (When the reader cannot see the type, and the type matters.)
