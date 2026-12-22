---
id: oop-this-static
title: "this and static: my own, and ours"
track: oop
level: 0
minutes: 30
prerequisites: [oop-encapsulation]
skills: [this-pointer, method-chaining, static-members]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A class has one copy of its code, but many objects. So how does `play()` know whose runs to change? The answer is a hidden pointer called `this`. The opposite idea is `static`: something that belongs to no single object, but to the whole class. "Can a static function use `this`?" is a short question that sorts out who has understood both.

## Picture
![diagram](diagram.d2)

Two student objects, each with its own marks. The counter `count` is not inside any of them. It exists once, beside the class.

## 💡 Understand it simply

**🏠 Real-life picture** Think of a classroom. Every student has a notebook, and all notebooks have the same layout. When the teacher says "write your name in your notebook", each student writes in their own. On the wall there is one blackboard for the whole class. If somebody changes the number on it, everybody sees the new number. The board is there even when the room is empty.

- `data member` = a line in a notebook (each student has one)
- `this` = the word "my" ("my notebook", whoever is speaking)
- `static data member` = the blackboard (one for all)
- `static function` = reading the blackboard (you need no student for that)
- `ClassName::` = "the board of class 10-A" (you name the class, not a person)

What belongs to whom:

```
kind                  copies            has this?    you write
data member           one per object    -            a.marks
member function       code once         yes          a.print()
static data member    one per class     -            Student::count
static function       code once         no           Student::howMany()
```

**🎬 What the program does, step by step**

This is the program from "One value for the whole class" below.

```
line                        a.name   b.name   Student::count   screen
(program starts)            -        -        0
cout << Student::count      -        -        0                0
Student a("Anu");           Anu      -        1
{  Student b("Ravi");       Anu      Ravi     2
   cout << Student::count   Anu      Ravi     2                2
}  b is destroyed           Anu      -        1
cout << Student::count      Anu      -        1                1
```

If you forget the word `static`, each student gets a private counter in their own notebook, and every one of them says 1.

## Learn

### The hidden pointer
When you write `ravi.pay(200)`, the compiler passes one more thing that you do not see: the address of `ravi`. Inside the function this address is called `this`. It is a pointer to the object before the dot.

```cpp
#include <iostream>
#include <string>
using namespace std;

class Student {
public:
    string name;
    int due = 1000;
    void pay(int x) { this->due -= x; }       // same as: due -= x
    bool isMe(const Student* p) const { return this == p; }
};

int main() {
    Student ravi{"Ravi"}, anu{"Anu"};
    ravi.pay(200);
    cout << ravi.due << " " << anu.due << "\n";
    cout << ravi.isMe(&ravi) << ravi.isMe(&anu) << "\n";
}
```

Output:

```text
800 1000
10
```

You can picture `pay` as an ordinary function with a first parameter: `pay(Student* this, int x)`. The call becomes `pay(&ravi, 200)`. Mostly you do not write `this`, because `due` alone already means `this->due`. The next two chunks show when you do need it.

### When two names collide
Sometimes a parameter has the same name as a member. Inside the function, the nearest name wins, and that is the parameter. The member is hidden.

```cpp
#include <iostream>
using namespace std;

class Exam {
    int marks = 0;
public:
    void wrong(int marks) { marks = marks; }        // parameter = parameter
    void right(int marks) { this->marks = marks; }  // member = parameter
    int get() const { return marks; }
};

int main() {
    Exam e;
    e.wrong(85);
    cout << e.get() << "\n";
    e.right(85);
    cout << e.get() << "\n";
}
```

Output:

```text
0
85
```

`wrong` copies the parameter into itself and forgets it. There is no error message, the marks simply stay 0. This is a favourite output question. `this->marks` says clearly: the one in the object.

In an initializer list the trap does not exist. `Exam(int marks) : marks(marks) {}` works, because the name outside the brackets is always the member.

### Return yourself: chaining calls
A function can return the object it was called on. `this` is the address, so `*this` is the object itself. The return type is a reference, `Bill&`, so that no copy is made.

```cpp
#include <iostream>
using namespace std;

class Bill {
    int total = 0;
public:
    Bill& add(int price) {
        total += price;
        return *this;
    }
    int get() const { return total; }
};

int main() {
    Bill b;
    b.add(40).add(25).add(10);
    cout << b.get() << "\n";
}
```

Output:

```text
75
```

Read it from left to right. `b.add(40)` runs and gives back `b`. So `.add(25)` is again a call on `b`, and so on. You have used this for months: `cout << a << b` works because each `<<` returns `cout`.

Forget the `&` and the function returns a copy. Then only the first `add` reaches the real `b`, the others go to copies that vanish, and the total is 40.

### One value for the whole class
Mark a data member `static` and there is exactly one of it, shared by all objects. A common use is counting objects.

```cpp
#include <iostream>
#include <string>
using namespace std;

class Student {
    string name;
public:
    static int count;                  // declaration only
    Student(string n) : name(n) { count++; }
    ~Student() { count--; }
};

int Student::count = 0;                // definition: here the memory is made

int main() {
    cout << Student::count << "\n";
    Student a("Anu");
    {
        Student b("Ravi");
        cout << Student::count << "\n";
    }
    cout << Student::count << "\n";
}
```

Output:

```text
0
2
1
```

The line outside the class is needed. If you leave it out, the compiler is happy, but the **linker**, the tool that joins all parts of a program, reports `undefined reference to Student::count`. Since C++17 you can write it in one place: `inline static int count = 0;` inside the class.

### Functions without an object
A **static member function** is called on the class, not on an object. It has no `this`. So it can use static members, but no ordinary ones: whose marks should it read?

```cpp
#include <iostream>
using namespace std;

class Ticket {
    inline static int next = 101;      // private and shared
    int number;
public:
    Ticket() : number(next++) {}
    int get() const { return number; }
    static int nextNumber() { return next; }
    // static int bad() { return number; }   error: no object here
};

int main() {
    cout << Ticket::nextNumber() << "\n";
    Ticket a, b;
    cout << a.get() << " " << b.get() << "\n";
    cout << Ticket::nextNumber() << "\n";
}
```

Output:

```text
101
101 102
103
```

`next` is private, so nobody outside can set it back. Static members still obey the access words. In Java it is the same idea: `static` fields and methods belong to the class. That is why `main` in Java is static: it must run before any object exists.

### Where static data lives
Static data is not inside the objects. It lives in the same area as global variables, from the start of the program to its end. So it does not change the size of an object.

```cpp
#include <iostream>
using namespace std;

class A { public: int x; };
class B { public: int x; inline static int shared = 0; };

int nextToken() {
    static int t = 0;      // made once, remembered between calls
    return ++t;
}

int main() {
    cout << sizeof(A) << " " << sizeof(B) << "\n";
    nextToken();
    nextToken();
    cout << nextToken() << "\n";
}
```

Output:

```text
4 4
3
```

The second half shows another meaning of the same word. A **static local variable** in a function is made at the first call and keeps its value for the next call. You will use it in the singleton pattern later.

Use static data with care. It is shared by the whole program, so a wrong change in one place is seen everywhere. Counters and constants are good uses.

## Do it
Open the lab "Coffee counter". You give each order its own number from a shared counter, add items in a chain, and keep the day's total for the whole shop.

## Check yourself
Take the quiz in quiz.yaml. Aim for 6 right out of 7.

## Interview angle
Say each answer aloud in 30 seconds.

- **"What is `this`?"** "A pointer to the object the member function was called on. The compiler passes it silently. I need it when a parameter hides a member, when I return the object for chaining, and to check for self-assignment."
- **"What is a static data member?"** "One copy for the whole class, shared by all objects. It exists even with no object. Example: a count of living objects."
- **"Can a static function use non-static members?"** "Not directly, because it has no `this`. It can if you pass it an object."
- **"Can a static function be virtual?"** "No. Virtual needs an object to choose the version, and a static function has none."
