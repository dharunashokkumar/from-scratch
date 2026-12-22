---
id: oop-inheritance
title: "Inheritance: build on what you have"
track: oop
level: 1
minutes: 35
prerequisites: [oop-operator-overloading]
skills: [inheritance, protected-access, constructor-chaining, object-slicing]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A hostel student is a student with a room. A manager is an employee with a team. Without inheritance you would copy the whole `Student` class and add two lines, and then fix every bug twice. "In which order do constructors run?" and "what is object slicing?" are standard questions, and you will be able to draw both answers.

## Picture
![diagram](diagram.d2)

`HostelStudent` contains everything a `Student` has and adds its own part below. The arrow points from the child to the parent.

## 💡 Understand it simply

**🏠 Real-life picture** Think of a two-storey house. The ground floor is a normal home: hall, kitchen, door. A family builds a second floor on top of it. They do not build a second kitchen. They use the one below and add only new rooms. When building, the ground floor must be ready first. When pulling down, the top floor goes first. The family keeps some things in a locked cupboard on the ground floor, and even the people upstairs have no key for it.

- `base class` = the ground floor (everything common)
- `derived class` = the house with the second floor (common part plus its own part)
- `public member` = the front door (all guests may use it)
- `protected member` = the inner staircase (only the people of the house)
- `private member` = the locked cupboard (only the ground floor family)
- `slicing` = carrying away only the ground floor

What the child can use, and what the outside sees:

```
member in Student    inside HostelStudent    from main() on a HostelStudent
public               yes                     yes
protected            yes                     no
private              no (but it is there)    no
```

**🎬 What the program does, step by step**

This is the program from "Birth from the bottom up" below.

```
line                         object h now                 screen
HostelStudent h(...)         memory reserved
  Student constructor        base part ready              Student made
  HostelStudent constructor  base part + room ready       HostelStudent made
cout << "living\n"           complete                     living
} (end of main)
  ~HostelStudent             own part cleaned             HostelStudent gone
  ~Student                   base part cleaned            Student gone
```

If the base class has no default constructor and you forget to call the base constructor in the list, the compiler refuses to build the child: the ground floor cannot appear by itself.

## Learn

### A child class gets everything
**Inheritance** makes a new class from an existing one. The old one is the **base class** (parent), the new one is the **derived class** (child). Write a colon, the word `public` and the name of the base.

```cpp
#include <iostream>
#include <string>
using namespace std;

class Student {
public:
    string name = "Ravi";
    int due = 5000;
    void pay(int x) { due -= x; }
};

class HostelStudent : public Student {
public:
    int room = 12;
};

int main() {
    HostelStudent h;
    h.pay(2000);                 // written in Student
    cout << h.name << " owes " << h.due << ", room " << h.room << "\n";
}
```

Output:

```text
Ravi owes 3000, room 12
```

`HostelStudent` has three data members, although you wrote only one. If you fix a bug in `pay`, both classes are fixed.

The test for good inheritance is the phrase **is-a**. A hostel student *is a* student: fine. A car *is an* engine: wrong, a car *has an* engine. For has-a, use a member. Java writes `extends` in place of the colon.

### Birth from the bottom up
A child object contains a complete base part. That part is built **first**, by a constructor of the base class. The child passes the values on in its initializer list.

```cpp
#include <iostream>
#include <string>
using namespace std;

class Student {
    string name;
public:
    Student(string n) : name(n) { cout << "Student made\n"; }
    ~Student() { cout << "Student gone\n"; }
};

class HostelStudent : public Student {
    int room;
public:
    HostelStudent(string n, int r) : Student(n), room(r) {
        cout << "HostelStudent made\n";
    }
    ~HostelStudent() { cout << "HostelStudent gone\n"; }
};

int main() {
    HostelStudent h("Anu", 7);
    cout << "living\n";
}
```

Output:

```text
Student made
HostelStudent made
living
HostelStudent gone
Student gone
```

Constructors: base first, then derived. Destructors: the reverse. The reason: the child may use base members in its own code, so the base must exist before it and stay until after it.

If you do not write `Student(n)`, the compiler tries `Student()`. Here there is none, so that would be an error. Java does the same job with `super(n);`.

### protected: for the family
Private members of the base are inside the child object, but the child's code may not touch them. If the child really needs access, the base can make them `protected`.

```cpp
#include <iostream>
using namespace std;

class Employee {
    int secretRating = 5;        // private: not even for children
protected:
    int salary = 30000;          // for this class and its children
public:
    int getSalary() const { return salary; }
    int getRating() const { return secretRating; }
};

class Manager : public Employee {
public:
    void addBonus() { salary += 10000; }          // allowed
    // void cheat() { secretRating = 10; }        error: private
};

int main() {
    Manager m;
    m.addBonus();
    // m.salary = 1;                              error: protected
    cout << m.getSalary() << " " << m.getRating() << "\n";
}
```

Output:

```text
40000 5
```

Do not make everything protected. Each child class can then break your rules, just as the outside could with public data. A good habit: keep data private and give the children protected or public **functions**.

### Three ways to inherit
The word after the colon also has a meaning. It says how open the inherited members will be in the child.

```
in the base    : public Base      : protected Base    : private Base
public         stays public       becomes protected   becomes private
protected      stays protected    stays protected     becomes private
private        not usable         not usable          not usable
```

```cpp
// does not compile
class Engine {
public:
    void start() {}
};

class Car : Engine {      // no word: private for a class
public:
    void go() { start(); }    // fine inside
};

int main() {
    Car c;
    c.go();
    c.start();            // error: start is private here
}
```

`Car` forgot the word `public`. For a `class` the default is private inheritance, for a `struct` it is public. So `start()` works inside `Car` but is closed to `main()`.

In practice you write `public` in nearly every case, because only then is a child *really* a kind of its parent for the outside world. Java has only this kind.

### Replace a function, and reuse the old one
A child may write its own function with the name of a base function. On a child object, the child's version is used. You can still call the old one with `Base::`.

```cpp
#include <iostream>
#include <string>
using namespace std;

class Student {
    string name;
public:
    Student(string n) : name(n) {}
    void print() const { cout << "Name: " << name << "\n"; }
};

class HostelStudent : public Student {
    int room;
public:
    HostelStudent(string n, int r) : Student(n), room(r) {}
    void print() const {
        Student::print();              // do the common part
        cout << "Room: " << room << "\n";
    }
};

int main() {
    HostelStudent h("Meena", 21);
    h.print();
}
```

Output:

```text
Name: Meena
Room: 21
```

Without `Student::` in front, `print()` would call itself again and again until the program crashes.

This is called **hiding** or redefining. It is not yet overriding. The difference shows when you call through a base pointer, and that is the topic of the lesson on virtual functions.

### Slicing: only the ground floor
A child object can be used where a base object is expected, because it is-a base. With a **reference or pointer** it stays whole. With a **copy** something is lost.

```cpp
#include <iostream>
using namespace std;

class Student {
public:
    int due = 5000;
};

class HostelStudent : public Student {
public:
    int room = 12;
};

int main() {
    HostelStudent h;
    Student s = h;          // copy into a smaller box: room is cut off
    Student& r = h;         // no copy, second name for the base part
    r.due = 100;
    cout << sizeof(s) << " " << sizeof(h) << "\n";
    cout << s.due << " " << h.due << "\n";
}
```

Output:

```text
4 8
5000 100
```

```
h   [ due | room ]          8 bytes, whole
s   [ due ]                 4 bytes, room was sliced off
r   ---> due inside h       nothing copied
```

`s` is a real `Student` and has no place for a room. This is **object slicing**. It also happens when you pass a child by value to a function that wants a base, or store it in a `vector<Student>`. The cure: pass by `const` reference, or store pointers.

## Do it
Open the lab "College fee office". You build two child classes from `Student`: one with hostel rent, one with a scholarship. Each reuses the base in its own `total()`.

## Check yourself
Take the quiz in quiz.yaml. Aim for 6 right out of 7.

## Interview angle
Say each answer aloud in 30 seconds.

- **"What is inheritance and when do you use it?"** "A new class takes over the members of an existing one and adds its own. I use it only for a real is-a relation, such as Manager is an Employee."
- **"Order of constructors and destructors?"** "Base first, then members, then the body of the derived constructor. Destructors run in exactly the reverse order."
- **"Are private members inherited?"** "They are part of the object, but the derived class cannot access them directly."
- **"What is object slicing?"** "When a derived object is copied into a base object by value, only the base part is copied and the rest is cut off. I avoid it with references or pointers."
