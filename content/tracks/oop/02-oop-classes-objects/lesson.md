---
id: oop-classes-objects
title: Classes and objects in C++
track: oop
level: 0
minutes: 30
prerequisites: [oop-why-objects]
skills: [cpp-class, member-access, object-memory]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every later topic in this track is written with the `class` keyword, so this lesson gives you the grammar: how to write a class, make objects, reach their members and see what they look like in memory. "Difference between struct and class in C++" and "what is the size of an empty class" are two of the most repeated campus questions, and both answers are here.

## Picture
![diagram](diagram.d2)

One class at the top, two objects below. Each object has its own numbers. The function code exists once and is shared.

## 💡 Understand it simply

**🏠 Real-life picture** A builder has one printed plan for a flat. The plan says: one hall, one kitchen, one door. You cannot sleep in a plan. When the builder follows it, he gets real flats: A-101 and A-102. Painting the hall of A-101 blue does not change A-102. A visitor stands at a door, and may enter only the rooms the owner marks "guests welcome".

- `class` = the plan (no rooms you can use yet)
- `object` = one built flat (takes real space)
- `data member` = a room in that flat (what is in it belongs to that flat)
- `public:` = the "guests welcome" sign (code outside may use it)
- `private:` = the "family only" sign (only the class's own functions may use it)
- `dot operator` = walking into a flat you are standing in front of
- `arrow operator` = having only the address on a slip, going there, then walking in

The access words:

```
word        who may use what follows                consequence
public:     any code                                main() can write p.runs
private:    only member functions of the class      main() gets a compile error
(nothing)   class: private    struct: public        the only real difference between them
```

**🎬 What the program does, step by step**

This is the scorecard program from "Members and the dot" below. Two players bat.

```
line                       kohli               rohit               screen
Player kohli;              runs 0, balls 0     not made yet
Player rohit;              runs 0, balls 0     runs 0, balls 0
kohli.play(4);             runs 4, balls 1     runs 0, balls 0
kohli.play(6);             runs 10, balls 2    runs 0, balls 0
rohit.play(1);             runs 10, balls 2    runs 1, balls 1
cout << kohli.runs ...     runs 10, balls 2    runs 1, balls 1     10 off 2
cout << rohit.runs ...     runs 10, balls 2    runs 1, balls 1     1 off 1
```

If you forget the word `public:` in the class, every one of those calls from `main()` is refused by the compiler, because a class is private until you say otherwise.

## Learn

### Write your first class
A class definition has the word `class`, a name, a body in braces and a **semicolon at the end**. Forgetting that semicolon is the most common first error, and the compiler often reports it on the next line, not on the right one.

```cpp
#include <iostream>
using namespace std;

class Lamp {
public:                 // everything below may be used from outside
    bool on = false;    // data member with a starting value
    void press() { on = !on; }
};

int main() {
    Lamp desk;          // make an object: type, then name
    desk.press();
    cout << desk.on << "\n";
}
```

Output:

```text
1
```

`on = false` inside the class gives every new lamp a starting value. `press()` flips it, so after one press it is true, and `cout` shows true as 1. The class by itself did nothing. Only when `main()` made `desk` did a real lamp exist.

### Members and the dot
Use the **dot operator** to reach a member of an object: `object.member`. Data and functions are reached the same way. Functions need round brackets, data does not.

```cpp
#include <iostream>
using namespace std;

class Player {
public:
    int runs = 0;
    int balls = 0;
    void play(int r) { runs += r; balls++; }
};

int main() {
    Player kohli;
    Player rohit;
    kohli.play(4);
    kohli.play(6);
    rohit.play(1);
    cout << kohli.runs << " off " << kohli.balls << "\n";
    cout << rohit.runs << " off " << rohit.balls << "\n";
}
```

Output:

```text
10 off 2
1 off 1
```

Inside `play`, the plain word `runs` means "the runs of the object I was called on". For `kohli.play(4)` that is Kohli's `runs`. For `rohit.play(1)` it is Rohit's. Same code, different data.

### public and private
`private:` members can be used only by the class's own functions. This is a compile-time rule: the program is not even built if you break it.

```cpp
#include <iostream>
using namespace std;

class Locker {
    int code = 4321;    // no word above it, so in a class it is private
public:
    bool open(int c) { return c == code; }
};

int main() {
    Locker a;
    cout << a.open(1111) << a.open(4321) << "\n";
    // cout << a.code;  // error: 'int Locker::code' is private
}
```

Output:

```text
01
```

`main()` cannot read `code`, but it can ask `open()`, and `open()` can read it. A typical class has private data and public functions. Why this is worth the trouble is the whole of the encapsulation lesson.

### struct versus class
In C++ a `struct` can have functions, `private:` parts, constructors and inheritance, exactly like a `class`. The difference is only the **default**.

| | struct | class |
|---|---|---|
| members before any access word | public | private |
| inheritance when you write no word | public | private |

By habit, people use `struct` for plain data with no rules, such as a point with x and y. They use `class` when something must be guarded.

Two traps for interviews. First, a C struct cannot hold member functions, a C++ struct can. So "structs cannot have functions" is a C answer, wrong for C++. Second, Java has no `struct` keyword at all, and a member with no access word in Java is neither public nor private: it is visible inside the same **package** (a folder of related classes).

### Function bodies outside the class
Big classes get hard to read. You can write only the function's first line inside, and the body outside. Outside, you must say which class it belongs to with `::`, the **scope resolution operator**. Read `Player::average` as "the average that belongs to Player".

```cpp
#include <iostream>
using namespace std;

class Player {
public:
    int runs = 0;
    int outs = 0;
    double average();              // declaration only
};

double Player::average() {         // definition
    if (outs == 0) return runs;
    return double(runs) / outs;
}

int main() {
    Player p;
    p.runs = 95;
    p.outs = 2;
    cout << p.average() << "\n";
}
```

Output:

```text
47.5
```

In real projects the class goes in a header file (`player.h`) and the bodies in a source file (`player.cpp`). Without `Player::`, the compiler thinks you are writing an ordinary function and complains that `outs` is unknown.

### Pointers to objects and the arrow
You often hold only the **address** of an object. Then use the arrow: `p->play(4)`. It is a short way to write `(*p).play(4)`.

```cpp
#include <iostream>
using namespace std;

class Player {
public:
    int runs = 0;
    void play(int r) { runs += r; }
};

int main() {
    Player a;                 // on the stack, removed at the end of the block
    Player* p = &a;           // p holds the address of a
    p->play(4);
    Player* q = new Player;   // on the heap, stays until delete
    q->play(6);
    cout << a.runs << " " << q->runs << "\n";
    delete q;
}
```

Output:

```text
4 6
```

`p->play(4)` changed `a`, because `p` points at `a`. In Java, `Player a;` makes only a reference (a kind of safe pointer) that points to nothing. You must write `new Player()` to get an object, and there is no `delete`: a garbage collector frees memory.

### What an object looks like in memory
An object is its data members, one after another. Functions take no room inside it.

```cpp
#include <iostream>
using namespace std;

class Player { public: int runs; int balls; void play(int) {} };
class Empty {};
class Mixed { public: char grade; int marks; };

int main() {
    cout << sizeof(Player) << " " << sizeof(Empty) << " " << sizeof(Mixed) << "\n";
}
```

Output:

```text
8 1 8
```

```
Player   [runs 4 bytes][balls 4 bytes]                = 8
Mixed    [grade 1][unused 3][marks 4 bytes]           = 8
```

`Player` is two ints: 8 bytes on common machines. An empty class still takes **1 byte**, so that two objects never share an address. `Mixed` is 8, not 5, because an `int` likes to start at a multiple of 4. The 3 unused bytes are called **padding**.

## Do it
Open the lab "Cricket scorecard". You write the member functions of a `Player` class outside the class body, using `::`. `main()` is ready.

## Check yourself
Take the quiz in quiz.yaml. Aim for 6 right out of 7.

## Interview angle
Say each answer aloud in 30 seconds.

- **"struct versus class in C++?"** "Only the defaults differ. Members and inheritance are public by default in a struct and private in a class. Both can have functions and constructors. By habit, struct is for plain data."
- **"Size of an empty class?"** "One byte, so that every object has its own address."
- **"Do member functions increase the size of an object?"** "No. The code is stored once for the class. Only data members count, plus padding. Virtual functions add one hidden pointer, which we meet later."
- **"What is the scope resolution operator?"** "`::` says which class or namespace a name belongs to. I use it to define a member function outside its class."
