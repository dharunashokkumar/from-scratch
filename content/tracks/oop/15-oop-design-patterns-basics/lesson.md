---
id: oop-design-patterns-basics
title: "Four design patterns you will be asked"
track: oop
level: 1
minutes: 40
prerequisites: [oop-solid]
skills: [singleton, factory-pattern, observer-pattern, strategy-pattern]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A design pattern is a proven answer to a design problem that comes back again and again. You already built two of them without their names. "Which patterns do you know? Write a singleton" is a question that you should expect in every C++ or Java interview. Four patterns, understood well, are worth more than twenty names.

## Picture
![diagram](diagram.d2)

Four problems, four patterns. Learn to recognise the problem on the left first.

## 💡 Understand it simply

**🏠 Real-life picture** Think of a college campus. There is exactly one principal, and everyone who asks for the principal is sent to the same person. At the canteen counter you say "one tea", and somebody behind the counter knows how to make it. When an exam date changes, the office sends one message to the class group, and all members get it. And to reach the college you take the bus, the bike or walk: the goal is the same, only the way is exchanged.

- `singleton` = the principal (one object, one way to reach it)
- `factory` = the canteen counter (you say what, it knows how to make it)
- `observer` = the class group (one change, all members are told)
- `strategy` = the way to college (exchangeable method, same goal)

What to use when:

```
pattern     the problem                                 the core of the solution
singleton   there must be only one, reached anywhere    private constructor + static function
factory     which class to create is known only now     one function returns a base pointer
observer    many must react when one thing changes      a list of listeners, call each one
strategy    the method must be exchangeable             a member that points to an interface
```

**🎬 What the program does, step by step**

This is the program from "Observer: tell everybody who asked" below.

```
line                       list in the notice board    screen
Board b;                   empty
b.join(&anu);              anu
b.join(&ravi);             anu, ravi
b.post("Exam on Monday")   anu, ravi                   Anu reads: Exam on Monday
                                                       Ravi reads: Exam on Monday
b.leave(&anu);             ravi
b.post("Room 12")          ravi                        Ravi reads: Room 12
```

If a listener is destroyed without leaving the list, the board still holds its address, and the next `post` calls a dead object.

## Learn

### What a pattern is
In 1994 four authors collected 23 patterns in one book. People call them the **Gang of Four**. A pattern is not a library and not finished code. It is a description: the problem, the classes that take part, and the consequences. You write the code yourself each time.

The 23 patterns fall into three groups:

```
group         question it answers               from this lesson
creational    how are objects made?             singleton, factory
structural    how are objects put together?     (adapter, decorator, facade)
behavioural   how do objects work together?     observer, strategy
```

Why learn the names? They save words. "Use a strategy here" replaces ten minutes of drawing, because everybody in the team knows the picture.

One warning. A beginner with a new pattern sees it everywhere. Start with the problem, never with the pattern. If a plain function solves the problem, take the plain function.

In interviews, always give three things for a pattern: the problem in one sentence, a small piece of code, and one disadvantage. The third part is what most candidates leave out.

### Singleton: only one
The program should have exactly one object of a class, for example one settings object or one log file. The recipe: make the constructor private, forbid copies, and give out the one object through a static function.

```cpp
#include <iostream>
using namespace std;

class Settings {
    int volume = 50;
    Settings() { cout << "made once\n"; }          // private
public:
    Settings(const Settings&) = delete;
    Settings& operator=(const Settings&) = delete;
    static Settings& get() {
        static Settings one;                       // made at the first call
        return one;
    }
    void setVolume(int v) { volume = v; }
    int getVolume() const { return volume; }
};

int main() {
    Settings::get().setVolume(80);
    cout << Settings::get().getVolume() << "\n";
    cout << (&Settings::get() == &Settings::get()) << "\n";
}
```

Output:

```text
made once
80
1
```

The static local variable is made once, at the first call. Since C++11 this is safe even if two **threads**, two parts of a program running at the same time, call `get()` together. This form is called the Meyers singleton.

The disadvantage: a singleton is a global variable in good clothes. Every function can use it secretly, and tests influence each other. Often it is better to make one object in `main()` and pass it on.

### Factory: ask for it by name
A program reads the word "circle" from a file and needs a `Circle`. The choice of the class is known only at run time. Without a factory, the same if-else chain appears in many places. A **factory** puts it in one place.

```cpp
#include <iostream>
#include <memory>
#include <string>
using namespace std;

class Shape {
public:
    virtual double area() const = 0;
    virtual ~Shape() {}
};
class Square : public Shape {
    double s;
public:
    Square(double x) : s(x) {}
    double area() const override { return s * s; }
};
class Circle : public Shape {
    double r;
public:
    Circle(double x) : r(x) {}
    double area() const override { return 3.14 * r * r; }
};

unique_ptr<Shape> makeShape(const string& kind, double size) {
    if (kind == "square") return make_unique<Square>(size);
    if (kind == "circle") return make_unique<Circle>(size);
    return nullptr;                      // unknown name
}

int main() {
    for (string kind : {"square", "circle", "star"}) {
        unique_ptr<Shape> s = makeShape(kind, 2);
        if (s) cout << kind << " " << s->area() << "\n";
        else cout << kind << " unknown\n";
    }
}
```

Output:

```text
square 4
circle 12.56
star unknown
```

The caller knows only `Shape`. A new shape means one new class and one new line in the factory. This simple form is often called **simple factory**. In the Gang of Four's **factory method**, the creating function is virtual, and child classes decide what is made. Say this difference if the interviewer asks deeper.

### Observer: tell everybody who asked
One object changes, and several others must react. The changing one is the **subject**, the others are **observers**. The subject keeps a list of observers and calls each of them. It knows only an interface, not the real classes.

```cpp
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

class Reader {                               // the observer interface
public:
    virtual void update(const string& text) = 0;
    virtual ~Reader() {}
};
class Board {                                // the subject
    vector<Reader*> readers;
public:
    void join(Reader* r) { readers.push_back(r); }
    void leave(Reader* r) {
        readers.erase(remove(readers.begin(), readers.end(), r), readers.end());
    }
    void post(const string& text) {
        for (Reader* r : readers) r->update(text);
    }
};
class Student : public Reader {
    string name;
public:
    Student(string n) : name(n) {}
    void update(const string& t) override { cout << name << " reads: " << t << "\n"; }
};

int main() {
    Student anu("Anu"), ravi("Ravi");
    Board b;
    b.join(&anu);
    b.join(&ravi);
    b.post("Exam on Monday");
    b.leave(&anu);
    b.post("Room 12");
}
```

Output:

```text
Anu reads: Exam on Monday
Ravi reads: Exam on Monday
Ravi reads: Room 12
```

You see this pattern in every app: a button tells all its listeners that it was clicked. The board does not own the readers, so it holds plain pointers. That is aggregation. The disadvantage: from the code of `post`, you cannot see who will react, so finding mistakes is harder.

### Strategy: an exchangeable method
You know this one from the lesson on composition, without its name. An object has a task that can be done in several ways. Put each way in its own class behind an interface, and give the object a member that points to the current way.

```cpp
#include <iostream>
#include <memory>
using namespace std;

class Fare {                                 // the strategy interface
public:
    virtual int price(int km) const = 0;
    virtual ~Fare() {}
};
class DayFare : public Fare {
public:
    int price(int km) const override { return 20 + 10 * km; }
};
class NightFare : public Fare {
public:
    int price(int km) const override { return 40 + 15 * km; }
};

class Auto {
    unique_ptr<Fare> fare = make_unique<DayFare>();
public:
    void setFare(unique_ptr<Fare> f) { fare = move(f); }
    int ride(int km) const { return fare->price(km); }
};

int main() {
    Auto a;
    cout << a.ride(6) << "\n";
    a.setFare(make_unique<NightFare>());
    cout << a.ride(6) << "\n";
}
```

Output:

```text
80
130
```

`Auto` never asks "is it night?". You have used a small strategy often: `sort(v.begin(), v.end(), cmp)`. The compare function is an exchangeable method. In modern C++, a simple strategy may be just a function that you pass in.

### Tell them apart
Factory and strategy both have an interface with several classes, and so candidates mix them up. Look at the question that each one answers, not at the drawing.

```
sentence in the task                                   pattern
"only one connection to the printer may exist"         singleton
"the type of enemy is read from the level file"        factory
"when the score changes, update board, app and TV"     observer
"the user may choose how the list is sorted"           strategy
```

They also work together. A factory may read the word "night" and return the matching strategy. A singleton may be the subject of observers.

Know which SOLID rules they serve. Strategy and factory support open/closed: new kinds arrive as new classes. Observer supports dependency inversion: the subject knows only an interface. Singleton is the odd one. It takes on two jobs, its real work and the control of its own number, and so it hurts single responsibility.

When you are asked "where did you use a pattern?", take an example from your own project or a lab, even a small one. An honest small example is better than a big one from a book, because the next question will be about details.

## Do it
Open the lab "Live cricket score". One match, several displays that join and leave by name. You use a factory to make the displays and the observer pattern to keep them up to date.

## Check yourself
Take the quiz in quiz.yaml. Aim for 6 right out of 7.

## Interview angle
Say each answer aloud in 30 seconds.

- **"Write a singleton in C++."** "Private constructor, deleted copy, and a static function with a static local object that is returned by reference." Then name the disadvantage: hidden global state, hard to test.
- **"What is the factory pattern?"** "One function decides which concrete class to create and returns it as a base pointer. Callers depend only on the interface."
- **"Observer?"** "A subject keeps a list of observers and notifies all of them when it changes. Example: a button and its click listeners."
- **"Strategy?"** "A family of methods behind one interface, held as a member, so the method can be exchanged while the program runs."
