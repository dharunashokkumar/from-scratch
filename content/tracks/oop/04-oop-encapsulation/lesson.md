---
id: oop-encapsulation
title: "Encapsulation: guard your data"
track: oop
level: 0
minutes: 30
prerequisites: [oop-constructors-destructors]
skills: [encapsulation, access-specifiers, const-member-functions, friend]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A bank balance of minus 500 or a student with 900 marks out of 100 is not a wrong calculation. It is a missing guard. Encapsulation puts that guard inside the class, so no part of the program can get past it. "What is encapsulation, and how is it different from abstraction?" is asked in nearly every campus interview.

## Picture
![diagram](diagram.d2)

Outside code cannot reach `balance`. It can only call the functions at the door, and each function checks before it changes anything.

## 💡 Understand it simply

**🏠 Real-life picture** Think of a medicine shop. The medicines are on shelves behind the counter. You cannot walk in and take a strip. You ask at the counter, the pharmacist checks your prescription, and then gives it to you or says no. A price board on the wall tells you prices, but you cannot rub out a number. The health inspector is the one outsider with a key to the back room.

- `private data` = the shelves behind the counter (only the staff touch them)
- `public function` = the counter window (the one place to ask)
- `check inside the function` = the pharmacist reading your prescription
- `getter` = the price board (you can read, not change)
- `setter` = asking for a change at the counter (may be refused)
- `friend` = the inspector with a key (one named outsider)

The three access words:

```
word         who may use it                               medicine shop
public       everybody                                    the counter window
private      the class itself and its friends             the shelves
protected    the class, its friends, and child classes    a room for the owner's family too
```

**🎬 What the program does, step by step**

This is the program from "Put a guard at the door" below.

```
line                        check inside             balance   screen
Account a(1000);            none needed              1000
a.withdraw(300)             300 <= 1000, allowed     700       1
a.withdraw(5000)            5000 > 700, refused      700       0
a.withdraw(-50)             -50 is not above 0       700       0
cout << a.getBalance()      read only                700       700
```

If you make `balance` public, any line in the program can write `a.balance = -500`, and none of these checks will run.

## Learn

### The danger of open data
Here everything is public. The class has a good function, `withdraw`, that checks the balance. But nobody is forced to use it.

```cpp
#include <iostream>
using namespace std;

class Account {
public:
    int balance = 1000;
    void withdraw(int x) {
        if (x <= balance) balance -= x;
    }
};

int main() {
    Account a;
    a.withdraw(5000);        // refused, good
    a.balance = -500;        // walks past the guard
    cout << a.balance << "\n";
}
```

Output:

```text
-500
```

Think about finding this mistake in a program with 200 files. Any line in any file could have written the wrong number. You would have to read them all. With private data, you read one class, because only that class can change the balance.

### Put a guard at the door
**Encapsulation** means: keep the data and the functions that work on it together in one class, and let the outside reach the data only through those functions. In C++ you do it with `private` data and `public` functions.

```cpp
#include <iostream>
using namespace std;

class Account {
    int balance;             // private
public:
    Account(int start) : balance(start) {}
    bool withdraw(int x) {
        if (x <= 0 || x > balance) return false;
        balance -= x;
        return true;
    }
    int getBalance() const { return balance; }
};

int main() {
    Account a(1000);
    cout << a.withdraw(300) << "\n";
    cout << a.withdraw(5000) << "\n";
    cout << a.withdraw(-50) << "\n";
    cout << a.getBalance() << "\n";
}
```

Output:

```text
1
0
0
700
```

The rule "balance never goes below zero" now lives in one place. A rule that is always true for an object is called an **invariant**. Look at the third call: withdrawing -50 would have added money. Guards must think of negative numbers too.

### Getters and the word const
A **getter** is a small function that returns a private value. Reading is allowed, changing is not.

Look at the word `const` after the round brackets. It is a promise: "this function does not change the object". The compiler checks the promise.

```cpp
#include <iostream>
#include <string>
using namespace std;

class Medicine {
    string name;
    int price;
public:
    Medicine(string n, int p) : name(n), price(p) {}
    string getName() const { return name; }
    int getPrice() const { return price; }
};

void show(const Medicine& m) {     // read-only reference
    cout << m.getName() << " " << m.getPrice() << "\n";
}

int main() {
    Medicine m("Paracetamol", 20);
    show(m);
}
```

Output:

```text
Paracetamol 20
```

`show` takes a `const` reference, so it may call only `const` functions. If you forget `const` on `getPrice`, the compiler refuses the call inside `show`. So make every function that only reads a `const` function. Java has no such word for methods.

### Setters that say no
A **setter** changes a private value from outside. A setter without a check is almost the same as public data, so ask first whether you need one at all.

```cpp
#include <iostream>
using namespace std;

class Result {
    int marks = 0;
public:
    bool setMarks(int m) {
        if (m < 0 || m > 100) return false;
        marks = m;
        return true;
    }
    int getMarks() const { return marks; }
};

int main() {
    Result r;
    r.setMarks(85);
    if (!r.setMarks(900)) cout << "refused\n";
    cout << r.getMarks() << "\n";
}
```

Output:

```text
refused
85
```

The old value 85 is still there after the refused change. That is good behaviour: a failed call leaves the object as it was.

An account should have no `setBalance` at all. Money changes by `deposit` and `withdraw`. Name your functions after what happens in real life, not after the variables.

### The three access words
`public`, `private` and `protected` are called **access specifiers**. You know the first two. `protected` is private for the outside, but open for child classes. A child class is a class built on top of another one, which you meet in the inheritance lesson.

```cpp
// does not compile
class Exam {
public:
    int roll = 1;
protected:
    int seat = 2;
private:
    int secretCode = 3;
};

int main() {
    Exam e;
    e.roll = 10;          // fine, public
    e.seat = 20;          // error: protected
    e.secretCode = 30;    // error: private
}
```

A common trap: privacy is **per class, not per object**. A function of `Exam` may read the `secretCode` of another `Exam` object. That is why a function such as `bool same(const Exam& other)` can compare private members of both.

Java has a fourth level: with no word at all, a member is visible in its own package. In C++, no word in a class means private.

### friend: a key for one outsider
Sometimes one outside function really needs the private data of a class. The class can name it as a **friend**.

```cpp
#include <iostream>
using namespace std;

class Shop {
    int stock = 40;
    friend void inspect(const Shop& s);   // this function gets a key
};

void inspect(const Shop& s) {
    cout << "stock is " << s.stock << "\n";
}

int main() {
    Shop s;
    inspect(s);
}
```

Output:

```text
stock is 40
```

`inspect` is not a member. It is called without a dot, yet it can read `stock`. A whole class can be a friend too: `friend class Inspector;`.

Three rules for the interview. Friendship is **given**, not taken: the class itself must write it. It is **not mutual**: if A calls B a friend, A gets nothing from B. It is **not inherited** by child classes. Use it rarely, because each friend is one more place that can break your rules. Java has no friend.

### Encapsulation is not the same as abstraction
People mix these two up. **Abstraction** is about what you show: a simple set of actions, without the details. **Encapsulation** is about how you protect: data and code in one box, with a guard. A good class does both.

```cpp
#include <iostream>
using namespace std;

class Clock {
    int minutes = 0;                 // was: int hour, minute
public:
    void add(int m) { minutes = (minutes + m) % 1440; }
    int hour() const { return minutes / 60; }
    int minute() const { return minutes % 60; }
};

int main() {
    Clock c;
    c.add(135);
    cout << c.hour() << ":" << c.minute() << "\n";
}
```

Output:

```text
2:15
```

The user of `Clock` sees hours and minutes. Inside there is only one number. If the author changes the inside tomorrow, `main()` stays the same. That freedom is the second big gain of encapsulation, after safety.

## Do it
Open the lab "Mobile data pack". You write a class that never lets a user spend more data than is left and never grows above its limit. `main()` is ready.

## Check yourself
Take the quiz in quiz.yaml. Aim for 6 right out of 7.

## Interview angle
Say each answer aloud in 30 seconds.

- **"What is encapsulation?"** "Keeping data and the functions that use it in one class, and controlling access to the data. For example, an account has a private balance, and only deposit and withdraw can change it, with checks."
- **"Encapsulation versus abstraction?"** "Abstraction shows what an object does and hides how. Encapsulation bundles and protects the data. Abstraction is a design view, encapsulation is how I build it with access words."
- **"Are getters and setters encapsulation?"** "Only if they protect something. A setter without checks is nearly public data."
- **"Does friend break encapsulation?"** "It opens a small door, but the class decides who gets the key. I use it for things like the output operator."
