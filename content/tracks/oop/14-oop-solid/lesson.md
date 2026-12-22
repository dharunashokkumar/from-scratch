---
id: oop-solid
title: "SOLID: five rules for classes that last"
track: oop
level: 1
minutes: 40
prerequisites: [oop-templates-exceptions]
skills: [solid-principles, open-closed, dependency-inversion]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
You can write classes now. SOLID is about classes that are still easy to change after one year. It is five short rules, one for each letter. "Explain SOLID with examples" is a standard question for software roles, and most candidates can recite the names but show no code. You will have one small before and after for each letter.

## Picture
![diagram](diagram.d2)

One rule for each letter, with the question that you ask your class.

## 💡 Understand it simply

**🏠 Real-life picture** Think of a well-run kitchen in a restaurant. The cook cooks, the cashier takes money, nobody does both. When a new dish comes, the chef adds a page to the recipe book and does not rewrite the old pages. A stand-in cook can replace the usual one, and the guests notice nothing. The waiter gets the short drinks card and not the full book of the store room. And the kitchen orders "10 kg rice" from any supplier that delivers, not from one certain man.

- `S, single responsibility` = cook and cashier are two people (one job each)
- `O, open/closed` = add a page, do not rewrite old ones (extend, do not change)
- `L, Liskov substitution` = the stand-in cook (a child fits wherever the parent fits)
- `I, interface segregation` = the short drinks card (small promises)
- `D, dependency inversion` = ordering from any supplier (depend on the promise)

How to notice a broken rule:

```
rule   sign in the code                                      usual cure
S      "and" in the description of the class                 split it into two classes
O      a new kind means one more else-if in old code         interface + one class per kind
L      a child throws "not supported" or breaks a rule       another inheritance tree
I      empty functions, written only to please the compiler  several small interfaces
D      an important class creates its own database object    pass an interface in
```

**🎬 What the program does, step by step**

A new wish arrives: "add a festival discount". Two versions of the same shop.

```
step                      if-else version               open/closed version
wish arrives              open Bill.cpp                 make a new class Festival
change                    add else if (kind == 3)       write its one function
risk                      old discounts may break       old code is not touched
test again                all kinds                     only Festival
one month later: wish 9   the function has 9 branches   9 small classes
```

If you use all five rules on a 40-line script, you get ten files for nothing. The rules are for code that will grow.

## Learn

### S: one class, one job
**Single Responsibility Principle**: a class should have only one reason to change. Here is a class with three reasons.

```cpp
class Result {                       // before
    int total = 0;
public:
    void add(int m) { total += m; }
    void printHtml() const {}        // changes when the design changes
    void saveToFile() const {}       // changes when the storage changes
};
```

If the college wants another file format, you must open the class that calculates marks, and you may break it. After the split:

```cpp
#include <iostream>
using namespace std;

class Result {                       // after: only the marks
    int total = 0;
public:
    void add(int m) { total += m; }
    int getTotal() const { return total; }
};
class ResultPrinter {                // only the output
public:
    void print(const Result& r) const { cout << "Total: " << r.getTotal() << "\n"; }
};

int main() {
    Result r;
    r.add(85);
    r.add(92);
    ResultPrinter().print(r);
}
```

Output:

```text
Total: 177
```

A quick test: describe the class in one sentence. If you need the word "and", it probably has two jobs. One job does not mean one function.

### O: add, do not rewrite
**Open/Closed Principle**: classes should be open for extension but closed for modification. New behaviour comes as new code, and the old, tested code stays as it is.

```cpp
int price(int kind, int amount) {    // before: grows with every wish
    if (kind == 1) return amount - 50;
    else if (kind == 2) return amount * 90 / 100;
    return amount;
}
```

```cpp
#include <iostream>
using namespace std;

class Discount {                     // after
public:
    virtual int apply(int amount) const = 0;
    virtual ~Discount() {}
};
class Flat : public Discount {
public:
    int apply(int a) const override { return a - 50; }
};
class Percent : public Discount {
public:
    int apply(int a) const override { return a * 90 / 100; }
};

int price(int amount, const Discount& d) { return d.apply(amount); }

int main() {
    cout << price(1000, Flat()) << " " << price(1000, Percent()) << "\n";
}
```

Output:

```text
950 900
```

`Festival` is one more class, and `price` never changes again. Virtual functions are the usual tool here.

### L: a child must keep the promises
**Liskov Substitution Principle**, named after Barbara Liskov: wherever the program expects the base class, a child must work as well, without surprises. The well-known example is a square that inherits from a rectangle.

```cpp
#include <iostream>
using namespace std;

class Rect {                         // before
protected:
    int w = 1, h = 1;
public:
    virtual void setW(int x) { w = x; }
    virtual void setH(int x) { h = x; }
    int area() const { return w * h; }
    virtual ~Rect() {}
};
class Square : public Rect {
public:
    void setW(int x) override { w = h = x; }
    void setH(int x) override { w = h = x; }
};

void test(Rect& r) {
    r.setW(4);
    r.setH(5);
    cout << r.area() << "\n";        // everybody expects 20
}

int main() {
    Rect r;
    Square s;
    test(r);
    test(s);
}
```

Output:

```text
20
25
```

In mathematics a square is a rectangle. In code it is not, because it breaks the promise "width and height are independent". **After**: give both a common parent `Shape` with only `area()`, and no setters there. Another sign of a broken rule is a child that throws "not supported" for a function of its parent, such as `Penguin::fly()`.

### I: small promises
**Interface Segregation Principle**: nobody should be forced to promise functions that they do not need. Segregation means keeping apart.

```cpp
class Machine {                      // before: one big promise
public:
    virtual void print() = 0;
    virtual void scan() = 0;
    virtual ~Machine() {}
};
class OldPrinter : public Machine {
public:
    void print() override {}
    void scan() override {}          // a lie, it cannot scan
};
```

```cpp
#include <iostream>
using namespace std;

class Printer {                      // after: two small promises
public:
    virtual void print() = 0;
    virtual ~Printer() {}
};
class Scanner {
public:
    virtual void scan() = 0;
    virtual ~Scanner() {}
};
class OldPrinter : public Printer {
public:
    void print() override { cout << "print\n"; }
};
class OfficeMachine : public Printer, public Scanner {
public:
    void print() override { cout << "fast print\n"; }
    void scan() override { cout << "scan\n"; }
};

int main() {
    OldPrinter a;
    OfficeMachine b;
    a.print();
    b.scan();
}
```

Output:

```text
print
scan
```

Now a function that needs scanning asks for a `Scanner&`, and the old printer cannot be passed by mistake. The compiler found the lie.

### D: depend on the promise
**Dependency Inversion Principle**: important code should not depend on details. Both should depend on an interface. A **dependency** is anything a class needs to do its work.

```cpp
class MySqlDb {
public:
    void save(int) {}
};
class Admission {                    // before: tied to one database
    MySqlDb db;
public:
    void admit(int roll) { db.save(roll); }
};
```

```cpp
#include <iostream>
using namespace std;

class Storage {                      // after: the promise
public:
    virtual void save(int roll) = 0;
    virtual ~Storage() {}
};
class MemoryStorage : public Storage {
public:
    void save(int roll) override { cout << "kept " << roll << "\n"; }
};
class Admission {
    Storage& store;                  // given from outside
public:
    Admission(Storage& s) : store(s) {}
    void admit(int roll) { store.save(roll); }
};

int main() {
    MemoryStorage m;
    Admission a(m);
    a.admit(17);
}
```

Output:

```text
kept 17
```

Passing the needed object in, mostly through the constructor, is called **dependency injection**. The principle is the goal, injection is the way to get there. The greatest gain is testing: no real database is needed.

### Use them with sense
The five rules support each other. Small classes (S) are easy to put behind small interfaces (I). With interfaces you can add new kinds (O) and pass them in (D). And this works only if every child keeps the promise (L).

But each interface is also one more thing to read. Good judgement sounds like this:

```
situation                                   what to do
one kind of discount, no second in sight    a plain function is fine
the second kind arrives                     now make the interface
a class with 60 lines and one reader        do not split it
a class that five people change weekly      split it, S pays off
a part that is slow or costs money in tests pass it in, D pays off
```

In an interview, do not only say the names. Take one letter, give the bad code in one sentence, the fix in one sentence, and the gain in one sentence. If you are asked which one is most important to you, S and D are good answers, because you can defend them with testing. And say when you would *not* use them. That shows experience more than the five names do.

## Do it
Open the lab "Marks in three formats". A report must be written in different formats. You add the formats as classes, and the report code depends only on an interface.

## Check yourself
Take the quiz in quiz.yaml. Aim for 6 right out of 7.

## Interview angle
Say each answer aloud in 30 seconds.

- **"What does SOLID stand for?"** "Single responsibility, open/closed, Liskov substitution, interface segregation, dependency inversion." Then add one half sentence for each.
- **"Explain open/closed with an example."** "New discounts come as new classes that implement a Discount interface. The billing code is not changed, so it cannot break."
- **"Give a violation of Liskov."** "Square inherits from Rectangle and changes both sides in one setter. Code that sets width 4 and height 5 gets area 25 and not 20."
- **"Dependency inversion versus dependency injection?"** "Inversion is the principle: depend on interfaces. Injection is a technique: hand the object in from outside."
