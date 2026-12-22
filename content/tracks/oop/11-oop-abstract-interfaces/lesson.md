---
id: oop-abstract-interfaces
title: "Abstract classes and interfaces"
track: oop
level: 1
minutes: 35
prerequisites: [oop-virtual-functions]
skills: [pure-virtual, abstract-class, interfaces]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
What is the area of "a shape"? Nobody can say. Of a circle or a square, yes. Some classes are only ideas, and it should be impossible to make an object of them. C++ lets you say that, and it lets you write pure promises that other classes must keep. "Abstract class versus interface" is asked for both C++ and Java, and the wrong answer costs marks in both.

## Picture
![diagram](diagram.d2)

The checkout only knows the promise at the top: `pay(amount)`. The classes below keep it, each in its own way.

## 💡 Understand it simply

**🏠 Real-life picture** Think of the socket in the wall. It is a promise: two or three holes at a fixed distance, 230 volts. The socket does not care if you plug in a fan, a charger or a lamp. Each device does something different with the power, but all have the same plug. A device with a different plug does not fit, and you notice it at once, before anything burns. And you cannot buy "a plug-in device" in a shop. You buy a fan or a lamp.

- `interface` = the rule for plug and socket (what must fit, nothing about how)
- `pure virtual function` = one line of the rule ("must have two pins")
- `concrete class` = a real fan (keeps the whole rule)
- `abstract class` = "device" on paper (a half-finished plan, not for sale)
- `code that uses the interface` = the socket (works with devices not yet invented)

The three kinds of class:

```
kind             has data?   functions with a body?   pure virtual?   can make objects?
concrete         yes         all                      none            yes
abstract         yes         some                     at least one    no
interface style  no          only the destructor      all others      no
```

**🎬 What the program does, step by step**

This is the program from "Promises only: the interface" below.

```
line                          p is really    what runs             screen
checkout(cash, 500)           Cash           Cash::pay(500)        500 in cash
checkout(upi, 500)            Upi            Upi::pay(500)         500 by UPI
Payment x;                    -              compiler refuses      (no program)
class Card without pay()      -              Card stays abstract   (no object possible)
```

If you forget one of the promised functions in a child class, the child is abstract too, and the compiler complains at the line where you try to make an object of it.

## Learn

### A function without a body
In the base class `Shape` you know that every shape has an area, but not how to compute it. Returning 0 would be a lie. Write `= 0` after the function: it becomes a **pure virtual function**. It says: every child must write this.

```cpp
#include <iostream>
using namespace std;

class Shape {
public:
    virtual double area() const = 0;      // pure virtual
    virtual ~Shape() {}
};

class Square : public Shape {
    double side;
public:
    Square(double s) : side(s) {}
    double area() const override { return side * side; }
};

class Circle : public Shape {
    double r;
public:
    Circle(double radius) : r(radius) {}
    double area() const override { return 3.14 * r * r; }
};

int main() {
    Square s(3);
    Circle c(2);
    const Shape* list[2] = {&s, &c};
    for (const Shape* x : list) cout << x->area() << "\n";
}
```

Output:

```text
9
12.56
```

The `= 0` is only a sign. Nothing is set to zero. Read it as "no body here".

### No objects of an idea
A class with at least one pure virtual function is an **abstract class**. You cannot make an object of it. A class of which you can make objects is called **concrete**.

```cpp
// does not compile
class Shape {
public:
    virtual double area() const = 0;
    virtual ~Shape() {}
};

class Triangle : public Shape {
public:
    void draw() {}              // area() was forgotten
};

int main() {
    Shape s;                    // error: Shape is abstract
    Triangle t;                 // error: Triangle is abstract too
}
```

g++ says: `cannot declare variable 't' to be of abstract type 'Triangle'`, and then it lists the functions that are missing. So a forgotten promise is found before the program runs.

Pointers and references to an abstract class are fine: `Shape*` is what you use all the time. A `vector<Shape>` is not possible, and that is a gift, since slicing cannot happen by accident.

An abstract class may have a constructor. The children call it to set up the common data.

### Shared parts and open parts
An abstract class can have data and finished functions beside its pure ones. This is useful when the children share most of their work and differ in one step.

```cpp
#include <iostream>
#include <string>
using namespace std;

class Report {
    string title;
public:
    Report(string t) : title(t) {}
    virtual ~Report() {}
    void print() const {                 // finished: the same for all
        cout << "== " << title << " ==\n";
        body();                          // open: each child fills it in
        cout << "-- end --\n";
    }
protected:
    virtual void body() const = 0;
};

class MarksReport : public Report {
public:
    MarksReport() : Report("Marks") {}
protected:
    void body() const override { cout << "Anu 92\n"; }
};

int main() {
    MarksReport r;
    r.print();
}
```

Output:

```text
== Marks ==
Anu 92
-- end --
```

`print()` is written once. It calls `body()`, which is virtual, so the child's version runs. This way of working has a name: the **template method** pattern. The base class fixes the order of the steps, the child fills the gaps.

### Promises only: the interface
If you take away all data and all bodies, only promises remain. Such a class is called an **interface**. C++ has no special word for it. You write a class in which every function is pure virtual, plus a virtual destructor.

```cpp
#include <iostream>
using namespace std;

class Payment {                             // an interface
public:
    virtual void pay(int amount) = 0;
    virtual ~Payment() {}
};

class Cash : public Payment {
public:
    void pay(int amount) override { cout << amount << " in cash\n"; }
};
class Upi : public Payment {
public:
    void pay(int amount) override { cout << amount << " by UPI\n"; }
};

void checkout(Payment& p, int amount) {     // knows only the promise
    p.pay(amount);
}

int main() {
    Cash cash;
    Upi upi;
    checkout(cash, 500);
    checkout(upi, 500);
}
```

Output:

```text
500 in cash
500 by UPI
```

`checkout` was written without knowing `Upi`. Next year somebody adds `Card`, and `checkout` does not change by a single letter. In Java you would write `interface Payment` and `class Cash implements Payment`.

### One class, many promises
A class can keep several promises. In C++ this is multiple inheritance, but the harmless kind: interfaces have no data, so nothing can exist twice.

```cpp
#include <iostream>
using namespace std;

class Playable {
public:
    virtual void play() = 0;
    virtual ~Playable() {}
};
class Chargeable {
public:
    virtual void charge() = 0;
    virtual ~Chargeable() {}
};

class Speaker : public Playable, public Chargeable {
public:
    void play() override { cout << "music\n"; }
    void charge() override { cout << "charging\n"; }
};

void party(Playable& p) { p.play(); }
void night(Chargeable& c) { c.charge(); }

int main() {
    Speaker s;
    party(s);
    night(s);
}
```

Output:

```text
music
charging
```

`party` sees only the playing side of the speaker, `night` only the charging side. Each function asks for the smallest promise that it needs. So `party` would also accept a guitar, which cannot be charged. Names of interfaces often end in "-able": Printable, Comparable, Runnable.

### Abstract class or interface?
Both cannot make objects, and both are used through pointers and references. The difference is what they bring along.

| | abstract class | interface |
|---|---|---|
| meaning | "is a kind of" | "can do" |
| data members | yes | no |
| finished functions | yes | no (Java: `default` methods) |
| constructor | yes | no (Java), not needed (C++) |
| how many per class | one is the usual rule | many |
| Java word | `extends` | `implements` |

How to choose: if the children share data and code, take an abstract class. If quite different classes only need the same ability, take an interface. A bird and a plane both can fly, but they share no code: `Flyable`.

A detail for Java questions: since Java 8, interfaces may have `default` and `static` methods with a body. Fields in a Java interface are always constants.

### Abstraction in daily code
**Abstraction** is the pillar behind this lesson: show what something does, hide how. You program against the promise, not against the concrete class. The gain is that parts can be exchanged, also for a test.

```cpp
#include <iostream>
#include <string>
using namespace std;

class Sender {
public:
    virtual void send(const string& text) = 0;
    virtual ~Sender() {}
};
class FakeSender : public Sender {      // for tests: sends nothing
public:
    int count = 0;
    void send(const string&) override { count++; }
};

void warnParents(Sender& s, int attendance) {
    if (attendance < 75) s.send("Low attendance");
}

int main() {
    FakeSender f;
    warnParents(f, 60);
    warnParents(f, 90);
    cout << f.count << " message\n";
}
```

Output:

```text
1 message
```

The real program uses an `SmsSender`. The test uses a fake one that only counts, so testing costs no money and no parent gets a false message. `warnParents` cannot tell the difference, and that is the point.

## Do it
Open the lab "Three ways to pay". You write an interface-style class and three payment classes with different rules. One checkout function serves them all.

## Check yourself
Take the quiz in quiz.yaml. Aim for 6 right out of 7.

## Interview angle
Say each answer aloud in 30 seconds.

- **"What is a pure virtual function?"** "A virtual function with `= 0`. It has no body in the base class, and every concrete child must write one. It makes the class abstract."
- **"Abstract class versus interface?"** "An abstract class can have data and finished functions, and children share them. An interface only promises functions. A class usually has one base class but can keep many interfaces."
- **"Can an abstract class have a constructor?"** "Yes. No object of it can be made alone, but the children call it to set up the common part."
- **"Does C++ have interfaces?"** "Not as a keyword. A class with only pure virtual functions and a virtual destructor does the job."
