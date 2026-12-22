---
id: oop-constructors-destructors
title: "Constructors and destructors: birth and death of an object"
track: oop
level: 0
minutes: 35
prerequisites: [oop-classes-objects]
skills: [constructors, initializer-list, destructors, raii]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
An object with random values in it is a bug waiting to happen, and an object that never gives back its memory or file is a leak. C++ solves both with two special functions: one runs by itself when an object is made, the other when it goes away. "In which order are constructors and destructors called?" is a favourite output question in written tests.

## Picture
![diagram](diagram.d2)

Follow the arrows: memory first, then the constructor, then the object's working life, then the destructor, then the memory is given back.

## 💡 Understand it simply

**🏠 Real-life picture** Think of a hotel room. When a guest checks in, the reception does its work without being asked: writes the name in the register and switches on the power. When the guest leaves, housekeeping comes, again without being asked: power off, key back on the hook. Guests who came last leave first, because they stand nearest the door.

- `constructor` = the check-in desk (runs once when the object is made, sets the first values)
- `destructor` = housekeeping (runs once when the object goes away, cleans up)
- `constructor arguments` = the details you give at the desk (name, number of days)
- `default constructor` = a walk-in guest who gives no details (standard values are used)
- `end of the block }` = check-out time
- `reverse order` = last guest in, first guest out

The kinds of constructor:

```
kind             looks like             runs when you write
default          Room()                 Room r;            (no details given)
parameterised    Room(string n)         Room r("Anu");     (details given)
copy             Room(const Room& o)    Room b = a;        (next lessons)
destructor       ~Room()                nothing: it runs by itself at the end
```

**🎬 What the program does, step by step**

This is the program from "The destructor cleans up" below. Watch the last three lines.

```
line                     objects alive         screen
Room a("Ravi");          a                     in  Ravi
{                        a
  Room b("Anu");         a, b                  in  Anu
  Room c("Kumar");       a, b, c               in  Kumar
}                        a, b                  out Kumar
                         a                     out Anu
cout << "after block"    a                     after block
}  (end of main)         none                  out Ravi
```

If you switch on something in the constructor with `new` and forget `delete` in the destructor, the guest leaves and the power stays on forever: that is a memory leak.

## Learn

### Why objects need a constructor
A local `int` without a starting value holds whatever was in that memory before. This is called a **garbage value**. An object with such members is just as unsafe. You could write a `setup()` function, but somebody will forget to call it.

A **constructor** is a member function with the same name as the class and **no return type**, not even `void`. It runs by itself when an object is made. Nobody can forget it.

```cpp
#include <iostream>
#include <string>
using namespace std;

class Room {
public:
    string guest;
    int days;
    Room() {              // constructor
        guest = "Walk-in";
        days = 1;
    }
};

int main() {
    Room r;               // the constructor runs here
    cout << r.guest << " " << r.days << "\n";
}
```

Output:

```text
Walk-in 1
```

### Give it details
A constructor may take parameters. A class can have several constructors, as long as their parameters differ. This is **constructor overloading**. The compiler picks one by looking at what you pass.

```cpp
#include <iostream>
#include <string>
using namespace std;

class Room {
public:
    string guest = "Walk-in";
    int days = 1;
    Room() {}
    Room(string g) { guest = g; }
    Room(string g, int d) { guest = g; days = d; }
};

int main() {
    Room a;
    Room b("Anu");
    Room c("Ravi", 3);
    cout << a.guest << a.days << " " << b.guest << b.days << " " << c.guest << c.days << "\n";
}
```

Output:

```text
Walk-in1 Anu1 Ravi3
```

One trap: if you write **no** constructor, the compiler gives you an empty default one. As soon as you write any constructor, that gift is gone. Then `Room a;` compiles only if you wrote `Room()` yourself or asked for it with `Room() = default;`.

### The initializer list
In `Room(string g) { guest = g; }` the string is first made empty and then given a value: two jobs. The **initializer list**, after a colon, gives the value at birth: one job.

```cpp
#include <iostream>
#include <string>
using namespace std;

class Room {
    const int number;       // const: can never be assigned later
    string guest;
public:
    Room(int n, string g) : number(n), guest(g) {}
    void show() { cout << number << " " << guest << "\n"; }
};

int main() {
    Room r(101, "Anu");
    r.show();
}
```

Output:

```text
101 Anu
```

Some members **must** use the list: `const` members, references, and members whose class has no default constructor. They cannot be filled in later. Members are built in the order they are **declared in the class**, not the order in your list, so keep both the same.

### The destructor cleans up
The **destructor** is named `~` plus the class name. It has no parameters and no return type, so a class has exactly one. It runs by itself when the object's life ends: for a local object, at the closing brace of its block.

```cpp
#include <iostream>
#include <string>
using namespace std;

class Room {
    string guest;
public:
    Room(string g) : guest(g) { cout << "in  " << guest << "\n"; }
    ~Room() { cout << "out " << guest << "\n"; }
};

int main() {
    Room a("Ravi");
    {
        Room b("Anu");
        Room c("Kumar");
    }
    cout << "after block\n";
}
```

Output:

```text
in  Ravi
in  Anu
in  Kumar
out Kumar
out Anu
after block
out Ravi
```

Local objects die in **reverse order** of birth. The reason: `c` was made last and might use `b`, so `b` must live longer.

### Objects made with new
A local object dies at the brace. An object made with `new` has no brace. It dies only when you write `delete`, and that is when its destructor runs.

```cpp
#include <iostream>
using namespace std;

class Room {
public:
    Room() { cout << "in\n"; }
    ~Room() { cout << "out\n"; }
};

int main() {
    Room* p = new Room;
    cout << "working\n";
    delete p;             // destructor, then the memory is returned
    Room* two = new Room[2];
    delete[] two;         // arrays need delete[]
}
```

Output:

```text
in
working
out
in
in
out
out
```

Compare with C: `malloc` only reserves bytes and `free` only returns them. **`malloc` does not call the constructor and `free` does not call the destructor.** This is a common question. The matching pairs are `new` with `delete`, `new[]` with `delete[]`, and `malloc` with `free`. Mixing them is undefined behavior: anything may happen.

### Let the object own the resource
Now combine the two. Take the resource in the constructor and give it back in the destructor. This habit has a clumsy name, **RAII** (Resource Acquisition Is Initialization). It means: if the object is alive, it has the resource, and when it dies, the resource is returned.

```cpp
#include <iostream>
using namespace std;

class Marks {
    int* data;
public:
    Marks(int n) : data(new int[n]()) { cout << "took " << n << "\n"; }
    ~Marks() { delete[] data; cout << "returned\n"; }
};

void exam(bool cancelled) {
    Marks m(60);
    if (cancelled) return;          // leaving early is safe
    cout << "exam held\n";
}

int main() {
    exam(true);
    exam(false);
}
```

Output:

```text
took 60
returned
took 60
exam held
returned
```

Even with an early `return`, the destructor ran. `vector`, `string`, `ifstream` and `unique_ptr` all work this way. Java has no destructors. It has a garbage collector for memory, and `try-with-resources` to close files.

## Do it
Open the lab "Hostel room log". You write three constructors and a destructor that print a log, and the tests check the exact order. `main()` is ready.

## Check yourself
Take the quiz in quiz.yaml. Aim for 6 right out of 7.

## Interview angle
Say each answer aloud in 30 seconds.

- **"What is a constructor?"** "A special member function with the class's name and no return type. It runs automatically when an object is created and gives it valid first values. It can be overloaded."
- **"In what order do they run?"** "Constructors run in order of creation, destructors in reverse. Inside one object the members are built first, in declaration order, and then the constructor body runs."
- **"new versus malloc?"** "`new` reserves memory, calls the constructor and returns a typed pointer. `malloc` only reserves bytes and returns `void*`. `delete` calls the destructor, `free` does not."
- **"Can a constructor be virtual? Private?"** "Virtual, no: the object is not ready yet. Private, yes: it stops outside code from creating objects, as in a singleton."
- **"When is an initializer list required?"** "For const members, references, and members or base classes without a default constructor."
