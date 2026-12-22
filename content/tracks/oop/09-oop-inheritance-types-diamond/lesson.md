---
id: oop-inheritance-types-diamond
title: "Types of inheritance and the diamond"
track: oop
level: 1
minutes: 35
prerequisites: [oop-inheritance]
skills: [inheritance-types, multiple-inheritance, diamond-problem, virtual-inheritance]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Name the types of inheritance and draw them" is a question for two easy marks. The next one is harder: "What is the diamond problem, and how does C++ solve it?" Interviewers like it, because it shows if you understand what an object looks like in memory. Java programmers get it too, in the form "why does Java not allow two parent classes?".

## Picture
![diagram](diagram.d2)

Left: ordinary inheritance on both sides gives the assistant two `Person` parts. Right: with `virtual`, both parents share one.

## 💡 Understand it simply

**🏠 Real-life picture** Sara studies at a college and also teaches there. The student office has a form for her with name and phone number. The teacher office has its own form with name and phone number. Now Sara changes her phone. She tells the student office, and the teacher office still calls the old number. When someone asks "what is Sara's phone?", the honest reply is "which form?". The fix: one personal card in the main office, and both offices only keep a note "see the card".

- `Person` = the personal card (name, phone)
- `Student and Teacher` = the two offices (each needs personal data)
- `Assistant` = Sara, who belongs to both
- `diamond problem` = two copies of the card (which one is right?)
- `virtual inheritance` = one shared card, both offices point to it

The five types:

```
type            shape                          example
single          A <- B                         Student <- HostelStudent
multilevel      A <- B <- C                    Person <- Student <- HostelStudent
hierarchical    A <- B and A <- C              Student <- DayScholar, HostelStudent
multiple        A and B <- C                   Camera, Phone <- SmartPhone
hybrid          a mix, such as the diamond     Person <- Student, Teacher <- Assistant
```

**🎬 What the program does, step by step**

First without `virtual`, then with it. The number is a phone extension.

```
line                       without virtual                with virtual
Assistant s;               Student::ext 0, Teacher::ext 0   one ext 0
s.Student::ext = 55;       Student::ext 55, Teacher::ext 0  one ext 55
cout << s.Teacher::ext     prints 0                         prints 55
s.ext = 70;                error: ambiguous                 one ext 70
```

If you forget `virtual` on one of the two middle classes, the assistant again has two copies, and the compiler still complains that the name is ambiguous.

## Learn

### Five shapes and their names
You already know **single** inheritance: one parent, one child. The other names describe the drawing. An arrow goes from the child up to the parent.

```
single     multilevel    hierarchical     multiple      hybrid (diamond)

  A            A              A            A   B              A
  ^            ^             ^ ^           ^   ^             ^ ^
  |            |            /   \           \ /             /   \
  B            B           B     C           C             B     C
               ^                                            ^   ^
               |                                             \ /
               C                                              D
```

In the interview, draw the shape, say the name and give one real example. That takes one minute.

Two pairs are often mixed up. **Multilevel** is a chain: grandparent, parent, child. **Multiple** is one child with two parents side by side. **Hierarchical** is the opposite of multiple: one parent with several children.

**Hybrid** is any mix of the others. The diamond is the famous one: hierarchical at the top and multiple at the bottom. C++ allows all five. Java allows single, multilevel and hierarchical for classes, but not multiple.

### A chain of three
In multilevel inheritance, each constructor calls only its **direct** parent. The parent takes care of the grandparent.

```cpp
#include <iostream>
using namespace std;

class Person {
public:
    Person() { cout << "Person "; }
};
class Student : public Person {
public:
    Student() { cout << "Student "; }
};
class HostelStudent : public Student {
public:
    HostelStudent() { cout << "HostelStudent\n"; }
};

int main() {
    HostelStudent h;
}
```

Output:

```text
Person Student HostelStudent
```

The house has three floors, built from the ground up. The destructors would run in the order HostelStudent, Student, Person.

Everything that is public in `Person` can be used on `h`. A `HostelStudent` is a `Student`, and so it is a `Person` as well. Keep chains short. With five levels, nobody can say any more where a function comes from. Two or three levels are normal.

### Two parents at once
**Multiple inheritance** lists several bases, separated by commas. Each one needs its own access word.

```cpp
#include <iostream>
using namespace std;

class Camera {
public:
    void click() { cout << "photo\n"; }
    void on() { cout << "camera on\n"; }
};
class Phone {
public:
    void call() { cout << "ringing\n"; }
    void on() { cout << "phone on\n"; }
};
class SmartPhone : public Camera, public Phone {};

int main() {
    SmartPhone s;
    s.click();
    s.call();
    // s.on();          error: request for member 'on' is ambiguous
    s.Phone::on();
}
```

Output:

```text
photo
ringing
phone on
```

`s` has all functions of both parents. But both have an `on()`. **Ambiguous** means: there are two candidates, and the compiler will not guess. You must say which one with `Phone::on()`.

A cleaner cure is to write an own `on()` in `SmartPhone` that calls both. The parents are built in the order of the list after the colon: first `Camera`, then `Phone`.

### The diamond problem
Now let both parents have the same grandparent. `Student` contains a `Person`, and `Teacher` contains a `Person`. The `Assistant` contains both, so it has **two** `Person` parts.

```cpp
#include <iostream>
using namespace std;

class Person { public: int ext = 0; };       // phone extension
class Student : public Person {};
class Teacher : public Person {};
class Assistant : public Student, public Teacher {};

int main() {
    Assistant s;
    // s.ext = 55;       error: ambiguous, which Person?
    s.Student::ext = 55;
    cout << s.Student::ext << " " << s.Teacher::ext << "\n";
    cout << sizeof(Assistant) << "\n";
}
```

Output:

```text
55 0
8
```

```
Assistant  [ Student part: Person ext 55 ][ Teacher part: Person ext 0 ]
```

Eight bytes for one number: the proof that it is there twice. This is the **diamond problem**, named after the shape of the drawing. It causes two troubles. Names from the top class become ambiguous. And the data exists twice, so the copies can disagree.

### virtual inheritance: one shared top
The cure is the word `virtual` on the two **middle** classes. It tells them: do not bring your own `Person`, share one with the others.

```cpp
#include <iostream>
using namespace std;

class Person { public: int ext = 0; };
class Student : virtual public Person {};
class Teacher : virtual public Person {};
class Assistant : public Student, public Teacher {};

int main() {
    Assistant s;
    s.ext = 55;                    // clear now, only one
    cout << s.Student::ext << " " << s.Teacher::ext << "\n";
    s.Teacher::ext = 70;
    cout << s.ext << "\n";
}
```

Output:

```text
55 55
70
```

```
Assistant  [ Student part ]--+
           [ Teacher part ]--+--> [ Person ext 70 ]
```

Note where the word goes: on `Student` and `Teacher`, not on `Assistant`. That is a problem in practice, because the author of `Student` must think of it before anybody writes `Assistant`.

The price is small: each middle part stores a hidden pointer to find the shared part, so objects grow a little.

### Who builds the shared part?
With one shared `Person` and two middle classes, which of them should call its constructor? Neither. The **most derived class**, the one you really create, does it.

```cpp
#include <iostream>
#include <string>
using namespace std;

class Person {
public:
    string name;
    Person(string n) : name(n) { cout << "Person " << n << "\n"; }
};
class Student : virtual public Person {
public:
    Student() : Person("from Student") { cout << "Student\n"; }
};
class Teacher : virtual public Person {
public:
    Teacher() : Person("from Teacher") { cout << "Teacher\n"; }
};
class Assistant : public Student, public Teacher {
public:
    Assistant() : Person("Sara") { cout << "Assistant\n"; }
};

int main() {
    Assistant a;
}
```

Output:

```text
Person Sara
Student
Teacher
Assistant
```

`Person` is made once and first of all. The calls `Person("from Student")` and `Person("from Teacher")` are skipped for an `Assistant`. They count only when you create a plain `Student` or `Teacher`. If `Assistant` does not call `Person(...)` itself and `Person` has no default constructor, you get a compile error.

### Why Java says no, and what to do
The designers of Java saw this trouble and decided: a class has **one** parent class. But it can **implement** many **interfaces**. An interface is a list of functions that a class promises to have, without data. Two promises of the same function are no problem: one function fulfils both. And without data, nothing can exist twice.

```
language   two parent classes     two interfaces
C++        yes, use virtual       yes: classes with only pure virtual functions
Java       no                     yes: implements A, B
```

Java interfaces may have `default` methods with a body since Java 8. If two interfaces bring the same default method, the class must write its own version. So the ambiguity can appear there too, but the compiler forces you to solve it.

A practical rule for C++: inherit from at most one class with data, and from as many pure interfaces as you like. If you meet a diamond in your own design, first ask if one of the parents could be a **member** instead. You will learn both, interfaces and members, in the coming lessons.

## Do it
Open the lab "Student and teacher in one". You turn a broken diamond into one with a single shared `Person`, and the tests check the order of the constructors.

## Check yourself
Take the quiz in quiz.yaml. Aim for 6 right out of 7.

## Interview angle
Say each answer aloud in 30 seconds, with a drawing.

- **"Types of inheritance?"** "Single, multilevel, hierarchical, multiple and hybrid." Draw each one with one example.
- **"What is the diamond problem?"** "Two parents share one grandparent, so the lowest class gets two copies of it. Access becomes ambiguous and the data is there twice."
- **"How do you solve it in C++?"** "Virtual inheritance on the middle classes. Then there is one shared base part, and the most derived class constructs it."
- **"How does Java avoid it?"** "Only one parent class. Several interfaces are allowed, and a conflict of default methods must be resolved in the class."
