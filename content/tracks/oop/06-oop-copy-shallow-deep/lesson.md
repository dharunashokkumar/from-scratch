---
id: oop-copy-shallow-deep
title: "Copying objects: shallow and deep"
track: oop
level: 1
minutes: 40
prerequisites: [oop-this-static]
skills: [copy-constructor, deep-copy, copy-assignment, rule-of-three]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Copying an `int` is harmless. Copying an object that holds a pointer can make two objects share one piece of memory, and then the program changes the wrong data or crashes at the end. "Shallow copy versus deep copy", often with a request to draw the memory, is one of the most frequent C++ questions on campus.

## Picture
![diagram](diagram.d2)

Top: a shallow copy. Both objects hold the same address, so there is one array for two owners. Bottom: a deep copy. Each object has its own array.

## 💡 Understand it simply

**🏠 Real-life picture** You know the paper with a house address on it from the pointer lesson. Anu has such a paper, and the house on it is full of furniture. Ravi says "give me the same". Lazy way: photocopy the paper. Now two papers lead to one house. When Ravi paints the wall, Anu's wall is painted. When Ravi has the house pulled down, Anu's paper leads to rubble. Proper way: build a second house, copy every piece of furniture into it, and write the new address on Ravi's paper.

- `object` = a person holding a paper
- `pointer member` = the address on the paper
- `heap array` = the house with the furniture
- `shallow copy` = photocopy the paper (one house, two owners)
- `deep copy` = build a second house with the same furniture
- `destructor` = pulling the house down when the owner leaves

Who makes a copy, and when:

```
you write             what runs            why
Marks b = a;          copy constructor     b is being born
Marks b(a);           copy constructor     b is being born
show(a) by value      copy constructor     the parameter is being born
b = a;                copy assignment      b already exists and has old data
Marks& r = a;         nothing              r is only a second name
```

**🎬 What the program does, step by step**

This is the program from "Shallow copy: one house, two papers" below. The addresses are made up.

```
line                    a.data   b.data   memory at 5000   screen
Marks a;                5000     -        70 80
Marks b = a;            5000     5000     70 80
b.data[0] = 10;         5000     5000     10 80
cout << a.data[0]       5000     5000     10 80            10
a.clear();              5000     5000     returned
b.clear(); (if called)  5000     5000     returned twice: crash
```

If you forget to write a copy constructor for a class that owns memory, both destructors return the same block, and the program usually dies with "double free".

## Learn

### What a copy does by default
You never wrote a copy function, yet copying works. The compiler gives every class one that copies **member by member**. For numbers, strings and vectors this is exactly right.

```cpp
#include <iostream>
#include <string>
using namespace std;

class Student {
public:
    string name;
    int marks;
};

int main() {
    Student a{"Ravi", 85};
    Student b = a;          // copy every member
    b.name = "Anu";
    b.marks = 92;
    cout << a.name << " " << a.marks << "\n";
    cout << b.name << " " << b.marks << "\n";
}
```

Output:

```text
Ravi 85
Anu 92
```

`b` is a separate object. Changing it does not touch `a`. Here Java is different: `Student b = a;` copies only the reference in Java, so both names mean the same object. In C++ you get a real second object.

So where is the problem? It starts when one of the members is a pointer.

### Shallow copy: one house, two papers
A pointer member holds an address. "Copy every member" then means: copy the address. The data behind it is not copied. This is a **shallow copy**.

```cpp
#include <iostream>
using namespace std;

class Marks {
public:
    int* data = new int[2]{70, 80};
    void clear() { delete[] data; }
};

int main() {
    Marks a;
    Marks b = a;                 // copies the address only
    b.data[0] = 10;
    cout << a.data[0] << "\n";   // a changed too
    a.clear();                   // b.data now leads to nothing
}
```

Output:

```text
10
```

```
a [data: 5000] ----+
                   +--> [10][80]   at 5000
b [data: 5000] ----+
```

There are two bugs here. First, a change through `b` is seen in `a`. Second, after `a.clear()`, the pointer in `b` is dangling. If the class had a proper destructor, it would run for `b` and for `a`, and the same block would be deleted twice.

### Deep copy: write a copy constructor
The cure is to build a second house. You write your own **copy constructor**. It takes another object of the same class by `const` reference and makes new memory.

```cpp
#include <iostream>
using namespace std;

class Marks {
    int n;
    int* data;
public:
    Marks(int size) : n(size), data(new int[size]()) {}
    Marks(const Marks& o) : n(o.n), data(new int[o.n]) {   // copy constructor
        for (int i = 0; i < n; i++) data[i] = o.data[i];
    }
    ~Marks() { delete[] data; }
    void set(int i, int v) { data[i] = v; }
    int get(int i) const { return data[i]; }
};

int main() {
    Marks a(2);
    a.set(0, 70);
    Marks b = a;
    b.set(0, 10);
    cout << a.get(0) << " " << b.get(0) << "\n";
}
```

Output:

```text
70 10
```

```
a [data: 5000] ------> [70][0]   at 5000
b [data: 6000] ------> [10][0]   at 6000
```

Now each destructor deletes its own block. Why must the parameter be a reference? By value, the parameter itself would have to be copied. That needs the copy constructor, which needs a copy, and it would never end. The compiler refuses it.

### Assignment is a different moment
`Marks b = a;` gives birth to `b`. But `b = a;` on its own line happens when `b` already lives and already owns memory. That is the job of the **copy assignment operator**, a function named `operator=`.

```cpp
#include <iostream>
using namespace std;

class Log {
public:
    Log() { cout << "born\n"; }
    Log(const Log&) { cout << "copy born\n"; }
    Log& operator=(const Log&) {
        cout << "assigned\n";
        return *this;
    }
};

int main() {
    Log a;
    Log b = a;      // b is new: copy constructor
    b = a;          // b exists: assignment
}
```

Output:

```text
born
copy born
assigned
```

The sign `=` appears in both lines, and that is the trap. Do not look at the sign. Ask: **does the left object exist already?** If no, it is a constructor. If yes, it is an assignment. For a class with a pointer, the default `operator=` is as shallow as the default copy constructor.

### Write a safe operator=
Assignment has three more duties than the copy constructor: check for self-assignment, return the old memory, and give back `*this`.

```cpp
#include <iostream>
using namespace std;

class Cell {
    int* p;
public:
    Cell(int v) : p(new int(v)) {}
    Cell(const Cell& o) : p(new int(*o.p)) {}
    ~Cell() { delete p; }
    Cell& operator=(const Cell& o) {
        if (this == &o) return *this;   // a = a: nothing to do
        int* fresh = new int(*o.p);     // 1. copy first
        delete p;                       // 2. return the old memory
        p = fresh;                      // 3. take the new one
        return *this;                   // 4. allows a = b = c
    }
    int get() const { return *p; }
};

int main() {
    Cell a(1), b(2), c(3);
    a = b = c;
    c = c;
    cout << a.get() << b.get() << c.get() << "\n";
}
```

Output:

```text
333
```

Without the first check, a version that deletes first would destroy its own data in `c = c`, and then copy from memory that is already gone. Without the `delete`, the old block leaks. Making the new copy before deleting is safer, because `new` can fail.

### The rule of three, five and zero
If a class needs one of these, it nearly always needs all three: **destructor, copy constructor, copy assignment**. This is the **rule of three**. The reason is simple: you need any of them only when the class owns something by itself.

Since C++11 there are two more, the move constructor and the move assignment. **Moving** means taking over the memory of an object that is about to die, in place of copying it. With them it is the **rule of five**.

```
rule     what you write                                        when
three    destructor, copy constructor, copy assignment         you own a raw pointer
five     those three + move constructor, move assignment       same, and speed matters
zero     none of them                                          members clean up themselves
```

The best choice in daily work is the **rule of zero**. Use `vector` and `string` as members. They copy deeply and clean up alone, so the default versions of your class are already right. Write the three by hand in interviews and labs, to show that you understand them.

### Find the hidden copies, or forbid them
Copies also happen where you see no `=`. Passing by value makes one.

```cpp
#include <iostream>
using namespace std;

class Photo {
public:
    Photo() {}
    Photo(const Photo&) { cout << "copy\n"; }
};

void byValue(Photo p) { (void)p; }
void byRef(const Photo& p) { (void)p; }

class Door {
public:
    Door() {}
    Door(const Door&) = delete;             // no copies at all
    Door& operator=(const Door&) = delete;
};

int main() {
    Photo x;
    byValue(x);
    byRef(x);
    Door d;
    // Door e = d;      error: use of deleted function
    (void)d;
}
```

Output:

```text
copy
```

Only `byValue` made a copy. For big objects, pass a `const` reference.

Some things must never be copied: an open file, a lock, a network connection. `= delete` makes the compiler refuse every copy. `unique_ptr` works this way, so that a block always has exactly one owner.

## Do it
Open the lab "Two playlists". The class owns a raw array, and a counter watches every block that is taken and returned. You write the destructor, the copy constructor and `operator=`, and at the end no block may be left.

## Check yourself
Take the quiz in quiz.yaml. Aim for 6 right out of 7.

## Interview angle
Say each answer aloud in 30 seconds, and draw the two memory pictures while you speak.

- **"Shallow versus deep copy?"** "A shallow copy copies the members as they are, so a pointer member is shared by both objects. A deep copy makes new memory and copies the contents. Shallow copies of owning classes lead to shared changes and double delete."
- **"Copy constructor versus assignment?"** "The copy constructor makes a new object from an old one. Assignment replaces the content of an object that already exists, so it must handle self-assignment and free the old memory."
- **"Why is the parameter a reference?"** "By value it would need a copy of itself, which calls the copy constructor again without end."
- **"What is the rule of three?"** "If I write a destructor, a copy constructor or a copy assignment, I most likely need all three."
