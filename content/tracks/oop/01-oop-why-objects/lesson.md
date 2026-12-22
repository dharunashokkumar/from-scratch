---
id: oop-why-objects
title: Why objects exist
track: oop
level: 0
minutes: 25
prerequisites: []
skills: [oop-basics, class-vs-object, four-pillars]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Small programs live happily with a few variables and functions. Big programs do not: the data gets scattered, and nobody knows which function may change what. Object-oriented programming (OOP) fixes this by keeping data and its functions together. "What is OOP and why do we need it?" is often the very first technical question in a campus interview.

## Picture
![diagram](diagram.d2)

Left: loose variables that any function can touch. Right: each student is one box holding its own data and its own functions.

## 💡 Understand it simply

**🏠 Real-life picture** Think of a college office. In the bad office, all names are on one sheet, all fees on a second sheet and all marks on a third. To know about Anu, the clerk must find line 2 on every sheet. If one line is erased from one sheet, everybody's data shifts and Anu gets Kumar's fees. In the good office, there is one printed form. Every student gets a filled copy in their own folder, and the back of the form lists what may be done with it: "pay fees", "print marks".

- `class` = the blank printed form (says which lines exist, holds no student)
- `object` = one filled folder (Anu's folder, Ravi's folder)
- `data member` = one line on the form (name, fees due)
- `member function` = one job listed on the back (pay fees)
- `calling a.pay(500)` = asking the clerk to do that job on folder `a` only

Two ways to arrange the same program:

```
way                data lives            functions live     when data grows
loose variables    in many arrays        somewhere else     every function must be checked again
objects            inside each object    in the same class  only that class changes
```

**🎬 What the program does, step by step**

Two folders are made and then each one is asked to do a job. This is the program from "Put the functions inside too" below.

```
line                         ravi                 anu                  screen
Student ravi{"Ravi", 5000}   name Ravi due 5000   not made yet
Student anu{"Anu", 3000}     name Ravi due 5000   name Anu due 3000
ravi.pay(2000)               name Ravi due 3000   name Anu due 3000
anu.pay(3000)                name Ravi due 3000   name Anu due 0
ravi.print()                 name Ravi due 3000   name Anu due 0       Ravi owes 3000
anu.print()                  name Ravi due 3000   name Anu due 0       Anu owes 0
```

If you kept names and fees in two separate arrays and removed Ravi from only one of them, Anu would be shown Ravi's fees.

## Learn

### The problem with loose variables
Suppose you store students in two arrays: one for names, one for the fees they still owe. The only link between a name and its fee is the position. Position 0 in both arrays means Ravi, position 1 means Anu.

Now Ravi leaves the college. A tired programmer removes him from the names, and forgets the fees.

```cpp
#include <iostream>
#include <string>
#include <vector>
using namespace std;

int main() {
    vector<string> names = {"Ravi", "Anu"};
    vector<int> due = {5000, 3000};
    names.erase(names.begin());          // Ravi leaves
    cout << names[0] << " owes " << due[0] << "\n";
}
```

Output:

```text
Anu owes 5000
```

Anu owes 3000, but the program says 5000. The compiler cannot warn you, because it does not know that the two arrays belong together. That knowledge was only in the programmer's head.

### Keep the data together
The first repair is one you know from C++ basics: a **struct**. A struct groups several values into one new type. Now a name and its fee travel together. You cannot remove one and forget the other.

```cpp
#include <iostream>
#include <string>
#include <vector>
using namespace std;

struct Student {
    string name;
    int due;
};

int main() {
    vector<Student> all = {{"Ravi", 5000}, {"Anu", 3000}};
    all.erase(all.begin());              // Ravi leaves, with his fee
    cout << all[0].name << " owes " << all[0].due << "\n";
}
```

Output:

```text
Anu owes 3000
```

This is half of OOP: **related data lives in one place**. The other half is still missing. The functions that work on a student are spread all over the program, and any of them can write `all[0].due = -99`.

### Put the functions inside too
In C++ a struct can also hold functions. A function written inside is called a **member function** or **method**. It can use the data beside it directly, without parameters for name and due.

```cpp
#include <iostream>
#include <string>
using namespace std;

struct Student {
    string name;
    int due;
    void pay(int amount) { due -= amount; }
    void print() { cout << name << " owes " << due << "\n"; }
};

int main() {
    Student ravi{"Ravi", 5000};
    Student anu{"Anu", 3000};
    ravi.pay(2000);
    anu.pay(3000);
    ravi.print();
    anu.print();
}
```

Output:

```text
Ravi owes 3000
Anu owes 0
```

Read `ravi.pay(2000)` aloud as "Ravi, pay 2000". This is called **calling a method on an object**. The object before the dot is the one that does the work. Inside `pay`, the word `due` means the `due` of that object. Anu is not touched.

### Class and object are two different things
A **class** is a description. It says what data each object will have and what it can do. An **object** is a real thing made from that description. It takes memory and has its own values.

`Student` above is the class. `ravi` and `anu` are two objects of it. Another word for object is **instance**: "ravi is an instance of Student".

```
class Student            object ravi          object anu
-------------            -----------          ----------
name                     name = "Ravi"        name = "Anu"
due                      due  = 3000          due  = 0
pay(), print()           uses the same code   uses the same code
```

You write a class once and make as many objects as you want: 1, 60 or 10,000. The functions are not copied into each object. Only the data is. In C++ you can write a class with the word `struct` or with the word `class`. The next lesson shows the one difference.

### The four pillars in one line each
Interviewers love the words "four pillars of OOP". They are four ideas that every OOP language supports. You will learn each one slowly in this track. For now, remember one plain sentence for each.

| Pillar | Plain meaning | Example |
|---|---|---|
| Encapsulation | keep data and its functions together, and guard the data | only `pay()` may change `due` |
| Abstraction | show what it does, hide how it does it | you press a lift button, you do not see the motor |
| Inheritance | make a new class from an old one | `HostelStudent` is a `Student` with a room |
| Polymorphism | same call, different behaviour | `bill()` differs for day scholar and hosteller |

To recall them, use the word **A PIE**: Abstraction, Polymorphism, Inheritance, Encapsulation. A list of names alone earns few marks. Always add one example for each.

### When objects help and when they do not
The older style, where a program is a list of functions working on separate data, is called **procedural programming**. C works this way. OOP is not always better. Choose by the problem.

```
question                              procedural    OOP
a 30-line script to add numbers       good          too much ceremony
many things with their own state      painful       good
rules like "balance never negative"   easy to miss  one class guards it
five kinds of the same thing          long if-else  polymorphism
```

C++ allows both styles in one program, so people call it a **multi-paradigm** language (paradigm = style of programming). In Java nearly every line must sit inside a class, but it still has basic types like `int` that are not objects. That is why the common answer to "Is Java 100 percent object oriented?" is no.

## Do it
Open the lab "Canteen wallet". You complete one class that keeps a student's canteen balance. `main()` is ready and reads the commands. Fill in the TODOs in `main.cpp` and press Run, or use `g++ -std=c++20 -o main main.cpp && ./main < input.txt`.

## Check yourself
Take the quiz in quiz.yaml. Aim for 5 right out of 6.

## Interview angle
These are asked almost word for word. Practise saying each answer aloud in 30 seconds.

- **"What is OOP?"** "A way of building programs from objects. An object keeps its data and the functions that work on it together. For example, a BankAccount object has a balance and a withdraw function that refuses to go below zero."
- **"Why OOP over procedural programming?"** "Data and rules stay in one place, so a change touches one class. It suits programs with many things that have state. For a tiny script, procedural is simpler."
- **"Class versus object?"** "A class is the description, an object is one real thing made from it with its own memory. Student is a class, Ravi is an object."
- **"Name the four pillars."** Say all four with one example each, from the table above.

More questions with full answers are in interview.md.
