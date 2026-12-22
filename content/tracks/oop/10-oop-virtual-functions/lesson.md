---
id: oop-virtual-functions
title: "Virtual functions: the object decides"
track: oop
level: 1
minutes: 40
prerequisites: [oop-inheritance-types-diamond]
skills: [virtual-functions, vtable, virtual-destructor, overriding]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
This is the heart of OOP, and the topic with the most interview questions. One list holds many kinds of employees, one call says "calculate your pay", and each object does it in its own way. You will be asked what `virtual` does, how the vtable works, why destructors must be virtual, and how overriding differs from overloading. All four answers are in this lesson.

## Picture
![diagram](diagram.d2)

The pointer has type `Employee*`. The object behind it carries a hidden pointer to the table of its real class, and the table says which function to run.

## 💡 Understand it simply

**🏠 Real-life picture** Every table in a restaurant has a bell button with the same sign: "Call service". You press the same button everywhere. But each table has a small card underneath with the phone number of its own waiter. At table 1 Ravi comes, at table 2 Anu comes. The button does not know the waiter. It reads the card and calls the number on it.

- `base pointer` = the button (looks the same at each table)
- `virtual function` = "Call service" (the same request, a different person comes)
- `vptr` = the card under the table (hidden, one per table)
- `vtable` = the duty list the card points to (one per kind of waiter)
- `override` = writing your own name on the duty list
- `no virtual` = a button that always calls the manager, whoever is on duty

How a call is bound:

```
kind                 decided by                 decided when       word
non-virtual call     type of the pointer        compile time       static binding
virtual call         type of the real object    run time           dynamic binding
```

**🎬 What the program does, step by step**

This is the program from "virtual: ask the object" below.

```
step                              e points to    e's type      real class   screen
e = &m;                           m              Employee*     Manager
e->pay()  read the vptr of m                                   Manager
          vtable of Manager: pay = Manager::pay                             90000
e = &w;                           w              Employee*     Worker
e->pay()  read the vptr of w                                   Worker
          vtable of Worker: pay = Worker::pay                               30000
```

If you forget the word `virtual` in `Employee`, both calls run `Employee::pay`, and everybody gets the basic salary of 0.

## Learn

### The problem: the pointer decides
You want one list of all employees. So you store base pointers. A pointer to `Employee` may point to any child of `Employee`. But look what happens.

```cpp
#include <iostream>
using namespace std;

class Employee {
public:
    int pay() const { return 0; }
};
class Manager : public Employee {
public:
    int pay() const { return 90000; }
};

int main() {
    Manager m;
    Employee* e = &m;
    cout << m.pay() << "\n";
    cout << e->pay() << "\n";
}
```

Output:

```text
90000
0
```

It is the same object, but it gives two answers. When the compiler translates `e->pay()`, it knows only the type of `e`: a pointer to `Employee`. So it writes down a call of `Employee::pay` once and for all. This is **static binding**: which function runs is fixed at compile time, by the type of the pointer.

What we want is the opposite: look at the real object, and then decide.

### virtual: ask the object
Put the word `virtual` in front of the function in the base class. Now the choice is made while the program runs. This is **dynamic binding**, and its effect is called **run-time polymorphism**.

```cpp
#include <iostream>
using namespace std;

class Employee {
public:
    virtual int pay() const { return 0; }
    virtual ~Employee() {}               // explained below
};
class Manager : public Employee {
public:
    int pay() const override { return 90000; }
};
class Worker : public Employee {
public:
    int pay() const override { return 30000; }
};

int main() {
    Manager m;
    Worker w;
    Employee* list[2] = {&m, &w};
    for (Employee* e : list) cout << e->pay() << "\n";
}
```

Output:

```text
90000
30000
```

The loop does not know managers or workers. If you add a class `Intern` tomorrow, the loop stays the same. That is the big gain.

You need three things together: a virtual function, inheritance, and a call through a **pointer or a reference**. In Java, all ordinary methods are virtual, without any word.

### override: let the compiler check you
A child class **overrides** a virtual function when name, parameters and `const` are all the same. A small slip makes a new, unrelated function, and no error is shown. The word `override` turns this slip into a compile error.

```cpp
// does not compile
class Employee {
public:
    virtual int pay() const { return 0; }
    virtual ~Employee() {}
};
class Manager : public Employee {
public:
    int pay() override { return 90000; }   // const is missing: error
};
int main() {}
```

People mix up two words that look alike:

| | overloading | overriding |
|---|---|---|
| parameters | must differ | must be the same |
| classes | one is enough | base and derived |
| needs virtual | no | yes |
| chosen | at compile time | at run time |

A way to remember it: over**load** means many loads on one name. Over**ride** means the child takes the seat of the parent. Always write `override`. The word `final` in its place means: no class below may override this again.

### How it works: the vtable
For each class with virtual functions, the compiler makes one table, the **vtable**. It lists the addresses of the functions that this class really uses. Every object gets one hidden pointer, the **vptr**, to the table of its class.

```
object m (Manager)          vtable of Manager
+----------+                +-------------------------+
| vptr   --+--------------> | pay    -> Manager::pay  |
| id = 7   |                | name   -> Employee::name|   not overridden
+----------+                +-------------------------+
object w (Worker)           vtable of Worker
| vptr   --+--------------> | pay    -> Worker::pay   |
                            | name   -> Employee::name|
```

A call `e->pay()` does three steps: follow the vptr, take the entry for `pay`, call that address. The hidden pointer can be seen in the size:

```cpp
#include <iostream>
using namespace std;

class Plain { public: int id; void f() {} };
class Virt { public: int id; virtual void f() {} };

int main() {
    cout << sizeof(Plain) << " " << sizeof(Virt) << "\n";
}
```

Output:

```text
4 16
```

On a 64-bit machine: 8 bytes vptr, 4 bytes `id`, 4 bytes padding. Ten virtual functions cost the same 8 bytes, because the object holds one pointer to the table. The constructor sets the vptr.

### The virtual destructor
You often delete an object through a base pointer. Which destructor runs? The same rule applies: without `virtual`, the pointer type decides, and the child's destructor is skipped.

```cpp
#include <iostream>
using namespace std;

class Employee {
public:
    virtual ~Employee() { cout << "Employee gone\n"; }
};
class Manager : public Employee {
    int* reports = new int[100];
public:
    ~Manager() override {
        delete[] reports;
        cout << "Manager gone\n";
    }
};

int main() {
    Employee* e = new Manager;
    delete e;
}
```

Output:

```text
Manager gone
Employee gone
```

Now take away the word `virtual`. Most compilers then run only `~Employee`, and the 100 ints leak. Officially it is undefined behaviour, so anything may happen. g++ warns about some of these cases with `-Wall`.

The rule is easy: **a class with any virtual function gets a virtual destructor**. Note that the base destructor still runs after the child's one. A virtual destructor adds the child's part, it does not replace the parent's.

### Slicing kills polymorphism
You met slicing in the inheritance lesson. Here is its worst effect. A base object made by copy is a real base object, with the vptr of the base class.

```cpp
#include <iostream>
using namespace std;

class Employee {
public:
    virtual int pay() const { return 0; }
    virtual ~Employee() {}
};
class Manager : public Employee {
public:
    int pay() const override { return 90000; }
};

void byValue(Employee e) { cout << e.pay() << "\n"; }
void byRef(const Employee& e) { cout << e.pay() << "\n"; }

int main() {
    Manager m;
    byValue(m);
    byRef(m);
}
```

Output:

```text
0
90000
```

```
byValue:  m [vptr -> Manager]   copy   e [vptr -> Employee]   sliced
byRef:    m [vptr -> Manager] <------- e is only a second name
```

So `virtual` helps only through pointers and references. For the same reason, `vector<Employee>` cannot hold managers. Use `vector<Employee*>` or, better, `vector<unique_ptr<Employee>>`, where the smart pointer deletes the object for you.

### Small rules that get asked
Interviewers like short yes or no questions about `virtual`. Each has a one-line reason.

```
question                                   answer  reason
can a constructor be virtual?              no      the vptr is not set yet, the type must be known
can a destructor be virtual?               yes     and it should be, in a base class
can a static function be virtual?          no      it has no object, so no vptr to ask
can a private function be virtual?         yes     the child may still override it
does override need the word virtual?       no      it is already virtual from the base
```

One more trap: calling a virtual function **inside a constructor**. While the base constructor runs, the child part does not exist yet. So the base version is called, not the child's.

```cpp
#include <iostream>
using namespace std;

class A {
public:
    A() { hello(); }
    virtual void hello() { cout << "A\n"; }
    virtual ~A() {}
};
class B : public A {
public:
    void hello() override { cout << "B\n"; }
};

int main() {
    B b;
    b.hello();
}
```

Output:

```text
A
B
```

Java behaves differently here: it calls the child's version, although the child's fields are not set yet. Avoid it in both languages.

## Do it
Open the lab "Payday". You write three kinds of employees that override `pay()`, and one loop that pays them all through base pointers. The log shows whether your destructors work.

## Check yourself
Take the quiz in quiz.yaml. Aim for 6 right out of 7.

## Interview angle
Say each answer aloud in 30 seconds.

- **"What is a virtual function?"** "A member function that a child class can override, and that is chosen at run time from the real object when I call it through a base pointer or reference."
- **"How does it work inside?"** "Each class with virtual functions has a vtable with function addresses. Each object has a hidden vptr to the table of its class. A virtual call follows vptr, table, function."
- **"Why a virtual destructor?"** "If I delete a derived object through a base pointer and the destructor is not virtual, it is undefined behaviour. Usually the derived part is not cleaned."
- **"Overloading versus overriding?"** "Overloading: same name, different parameters, compile time. Overriding: same signature in a derived class, virtual, run time."
