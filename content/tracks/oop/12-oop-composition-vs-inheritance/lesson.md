---
id: oop-composition-vs-inheritance
title: "Composition or inheritance?"
track: oop
level: 1
minutes: 35
prerequisites: [oop-abstract-interfaces]
skills: [composition, aggregation, unique-ptr, design-choice]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
After learning inheritance, beginners use it everywhere. Then a stack turns out to be a vector that anybody can push into the middle. Experienced programmers build most things by putting objects **into** other objects. "Composition over inheritance, why?" and "aggregation versus composition" are common questions in design rounds.

## Picture
![diagram](diagram.d2)

On the left, the stack inherits all functions of the vector, also the harmful ones. On the right, it holds a vector and shows only three functions.

## 💡 Understand it simply

**🏠 Real-life picture** Think of a food stall. The owner does not have to be the child of a cook to sell dosa. She hires a cook, she owns a stove, and she knows a delivery boy who works for five stalls. If the cook is ill, she hires another one the same day. She could never change her parents that way. When the stall closes for good, the stove goes with it. The delivery boy simply works on for the other four.

- `inheritance (is-a)` = being somebody's child (fixed for life)
- `composition (has-a, owns)` = the stove (belongs to the stall, goes with it)
- `aggregation (has-a, only knows)` = the delivery boy (shared, lives on)
- `delegation` = the owner passes the order to the cook (the member does the work)
- `swapping a member` = hiring another cook (possible while the stall is open)

The three relations in code:

```
relation       sentence             in the class              who destroys the part?
inheritance    a Dog is an Animal   class Dog : public Animal   together, one object
composition    a Car has an Engine  Engine engine;              the car, always
aggregation    a Team has Players   vector<Player*> players;    somebody else
```

**🎬 What the program does, step by step**

This is the program from "Owning or only knowing" below.

```
line                        coach   player ravi   team           screen
Player ravi("Ravi");        -       alive         -
{ Team t;                   alive   alive         no players     Coach comes
  t.add(&ravi);             alive   alive         knows ravi
  t.show();                 alive   alive         knows ravi     team of 1
}  t ends                   gone    alive         gone           Coach leaves
cout << ravi.name           gone    alive         -              Ravi still plays
```

If the team called `delete` on its players, Ravi would be destroyed although he does not belong to the team, and the last line would use a dead object.

## Learn

### has-a: an object inside an object
You did this from the first lesson on: a `Student` has a `string name`, and `string` is a class. Making a class out of other objects is called **composition**. The outer object passes work on to its parts. This passing on is called **delegation**.

```cpp
#include <iostream>
using namespace std;

class Engine {
    int power;
public:
    Engine(int p) : power(p) { cout << "engine built\n"; }
    void start() const { cout << "engine with " << power << " hp runs\n"; }
};

class Car {
    Engine engine;                    // has-a
public:
    Car(int p) : engine(p) { cout << "car built\n"; }
    void drive() const {
        engine.start();               // delegation
        cout << "car moves\n";
    }
};

int main() {
    Car c(90);
    c.drive();
}
```

Output:

```text
engine built
car built
engine with 90 hp runs
car moves
```

The parts are built before the body of the outer constructor runs. With several members, the order is the order of declaration. At the end, everything is destroyed in reverse: the body of `~Car` first, then the engine.

### The inheritance that hurts
A stack lets you add and take only at the top, like a pile of plates. A `vector` can do this, so why not inherit from it?

```cpp
#include <iostream>
#include <vector>
using namespace std;

class BadStack : public vector<int> {
public:
    void push(int x) { push_back(x); }
};

class Stack {
    vector<int> data;                 // private member
public:
    void push(int x) { data.push_back(x); }
    int top() const { return data.back(); }
    size_t size() const { return data.size(); }
};

int main() {
    BadStack b;
    b.push(1);
    b.push(2);
    b.insert(b.begin(), 99);          // under the pile: allowed!
    cout << b[0] << "\n";
    Stack s;
    s.push(1);
    s.push(2);
    // s.insert(...)                  error: no such function
    cout << s.top() << " " << s.size() << "\n";
}
```

Output:

```text
99
2 2
```

Public inheritance opens **every** public function of the parent. The rule of the stack is broken from the first day. With a private member, you decide what is visible. And tomorrow you can replace the vector by something else without any user noticing.

### Owning or only knowing
Has-a comes in two strengths. In **composition**, the outer object owns the part: the part is born with it and dies with it. In **aggregation**, the outer object only knows the part. The part exists before and lives on after.

```cpp
#include <iostream>
#include <string>
#include <vector>
using namespace std;

struct Player {
    string name;
};
struct Coach {
    Coach() { cout << "Coach comes\n"; }
    ~Coach() { cout << "Coach leaves\n"; }
};

class Team {
    Coach coach;                  // composition: owned
    vector<Player*> players;      // aggregation: only known
public:
    void add(Player* p) { players.push_back(p); }
    void show() const { cout << "team of " << players.size() << "\n"; }
};

int main() {
    Player ravi{"Ravi"};
    {
        Team t;
        t.add(&ravi);
        t.show();
    }
    cout << ravi.name << " still plays\n";
}
```

Output:

```text
Coach comes
team of 1
Coach leaves
Ravi still plays
```

In drawings of classes (UML), composition gets a filled diamond and aggregation an empty one. The word **association** covers any relation in which objects know each other. In Java, both look the same in code, because every member object is a reference.

### Own a part through unique_ptr
Sometimes the owned part is an object of an abstract class. You cannot write `Cook cook;` when `Cook` is abstract. You need a pointer, but one that cleans up. This is `unique_ptr` from the header `<memory>`: a pointer that deletes its object when it dies. There is only one owner, so it cannot be copied.

```cpp
#include <iostream>
#include <memory>
using namespace std;

class Cook {
public:
    virtual void cook() const = 0;
    virtual ~Cook() { cout << "cook goes home\n"; }
};
class DosaCook : public Cook {
public:
    void cook() const override { cout << "dosa\n"; }
};

class Stall {
    unique_ptr<Cook> cook;
public:
    Stall(unique_ptr<Cook> c) : cook(move(c)) {}
    void order() const { cook->cook(); }
};

int main() {
    Stall s(make_unique<DosaCook>());
    s.order();
}
```

Output:

```text
dosa
cook goes home
```

`make_unique<DosaCook>()` does the `new` for you. `move(c)` hands the ownership over, because a copy is forbidden. Nobody wrote `delete`, and nothing leaks. In interviews, use `unique_ptr` for owned parts and a plain pointer or reference for parts that you only know.

### Change the behaviour while it runs
An object cannot change its class. Once a `VegStall`, always a `VegStall`. But a member can be exchanged at any time.

```cpp
#include <iostream>
#include <memory>
using namespace std;

class Engine {
public:
    virtual int range() const = 0;       // km with a full tank or battery
    virtual ~Engine() {}
};
class Petrol : public Engine {
public:
    int range() const override { return 600; }
};
class Electric : public Engine {
public:
    int range() const override { return 350; }
};

class Car {
    unique_ptr<Engine> engine = make_unique<Petrol>();
public:
    void change(unique_ptr<Engine> e) { engine = move(e); }
    int range() const { return engine->range(); }
};

int main() {
    Car c;
    cout << c.range() << "\n";
    c.change(make_unique<Electric>());
    cout << c.range() << "\n";
}
```

Output:

```text
600
350
```

The old engine is deleted automatically when the new one moves in. Notice that inheritance is still here, for the engines. The two tools work together: a small family of classes behind an interface, and a member that points to one of them. This idea returns as the strategy pattern.

### Too many classes
Here is one more reason for composition. Suppose a car has 2 engines, 2 gearboxes and 3 colours, and you make a subclass for each combination.

```
inheritance:  PetrolManualRed, PetrolManualBlue, ...     2 x 2 x 3 = 12 classes
composition:  Car + Engine kinds + Gearbox kinds         1 + 2 + 2 classes,
              colour is just a string                    any combination possible
```

A third engine means 6 new classes in the first design, and 1 in the second. This growth is called **class explosion**.

Whenever two things vary independently of each other, do not put them into one inheritance tree. Give each its own member. And if the difference is only a value, such as a colour or a name, you need no class at all, just a data member.

Beginners often write `class RedCar : public Car`. Ask: does a red car *behave* differently? If not, the class is not needed.

### How to choose
Ask these questions in this order. Stop at the first clear answer.

```
question                                                     if yes
1. Is the difference only a value (colour, name, price)?     data member
2. Does the sentence "X has a Y" sound right?                composition or aggregation
3. Must the part be exchangeable while running?              member behind an interface
4. Is every X really a Y, with ALL functions of Y,           public inheritance
   and do I want to use X through a Y pointer?
```

"Prefer composition over inheritance" does not mean "never inherit". It means: inherit only when question 4 is a clear yes.

What composition costs: you write small functions that pass the call on, such as `size()` in our stack. That is a little typing. What inheritance costs: the child depends on the inside of the parent, and a change in the parent can break it. People call this the **fragile base class** problem. The first cost is paid once, the second again and again.

## Do it
Open the lab "Editor with undo". You build a small `History` class that owns a private vector, and an `Editor` that has a `History`. The editor delegates its undo work.

## Check yourself
Take the quiz in quiz.yaml. Aim for 6 right out of 7.

## Interview angle
Say each answer aloud in 30 seconds.

- **"Composition versus inheritance?"** "Inheritance is is-a, fixed at compile time, and opens the whole parent. Composition is has-a: the class holds parts, shows only what it wants and can swap them. I prefer composition and inherit only for a true is-a with polymorphism."
- **"Aggregation versus composition?"** "In composition the whole owns the part, and they end together, like a house and its rooms. In aggregation the part lives on its own, like a team and its players."
- **"Give an example of bad inheritance."** "Stack from vector. The user could insert in the middle, so the stack rule is broken."
- **"What is delegation?"** "An object passes a request on to one of its members, which does the work."
