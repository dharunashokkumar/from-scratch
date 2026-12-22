---
id: oop-operator-overloading
title: "Overloading: one name, many jobs"
track: oop
level: 1
minutes: 35
prerequisites: [oop-copy-shallow-deep]
skills: [function-overloading, operator-overloading, stream-operator]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
`2 + 3` adds numbers, and `"Ra" + "vi"` with strings joins text. The same sign does two jobs, and the compiler picks the right one. You can teach `+`, `==` and `<<` to work with your own classes too. Interviewers call this compile-time polymorphism, and they like to ask for `operator<<`, for `++a` versus `a++`, and for the operators that cannot be overloaded.

## Picture
![diagram](diagram.d2)

You write `a + b`. The compiler looks at the types and turns it into a normal function call.

## 💡 Understand it simply

**🏠 Real-life picture** Take the word "open". Open the door, open the book, open the shop. It is one word, but you do something different each time. Nobody is confused, because the thing after the word tells you what to do: turn a handle, turn a page, or lift a shutter. When you buy a new kind of thing, say an umbrella, somebody shows you once what "open" means for it.

- `overloaded name` = the word "open" (one word, many actions)
- `parameter types` = door, book or shop (they decide the action)
- `compiler` = the listener who picks the action before anything moves
- `operator+ for your class` = teaching what the word means for an umbrella
- `ambiguous call` = "open it" when nobody knows what "it" is

Which form of an operator function to write:

```
operator              usual form                       result
a + b   a * b         member const, or non-member      a new object
a == b  a < b         member const, or non-member      bool
a += b                member                           reference to a (*this)
cout << a             non-member, often a friend       reference to the stream
++a  /  a++           member                           a itself  /  a copy of the old value
a[i]                  member                           reference to the element
```

**🎬 What the program does, step by step**

This is the program from "Teach + to your class" below. 3 rupees 80 paise plus 2 rupees 50 paise.

```
line                     what really happens              total   screen
Money a(3, 80);          a.paise = 380                    -
Money b(2, 50);          b.paise = 250                    -
Money c = a + b;         a.operator+(b)
                         380 + 250 = 630, new Money       630
c.show();                630 / 100 = 6, 630 % 100 = 30    630     6.30
a.show();                a was not changed                380     3.80
```

If you change `a` inside `operator+`, then `c = a + b` silently makes `a` larger, and nobody who reads that line expects it.

## Learn

### Same name, different parameters
Before operators, look at ordinary functions. In C++ several functions may share one name if their **parameter lists** differ, in number or in types. This is **function overloading**.

```cpp
#include <iostream>
#include <string>
using namespace std;

int area(int side) { return side * side; }
int area(int w, int h) { return w * h; }
void print(int x) { cout << "int " << x << "\n"; }
void print(double x) { cout << "double " << x << "\n"; }
void print(string x) { cout << "string " << x << "\n"; }

int main() {
    cout << area(4) << " " << area(4, 5) << "\n";
    print(7);
    print(2.5);
    print("hi");
}
```

Output:

```text
16 20
int 7
double 2.5
string hi
```

The compiler chooses before the program runs. That is why people call it **compile-time polymorphism**, or static polymorphism. Polymorphism means "many forms".

The return type does **not** count. `int f(int)` and `double f(int)` together are an error: in the call `f(3);` nobody could tell which one you want. C has no overloading at all. Java has it, with the same rule.

### Teach + to your class
An operator is a function with a special name: the word `operator` and the sign. `a + b` is a short way to write `a.operator+(b)`. The left object is `this`, the right one is the parameter.

```cpp
#include <iostream>
using namespace std;

class Money {
    int paise;
public:
    Money(int rupees, int p) : paise(rupees * 100 + p) {}
    Money operator+(const Money& o) const {
        return Money(0, paise + o.paise);
    }
    void show() const {
        cout << paise / 100 << "." << paise % 100 << "\n";
    }
};

int main() {
    Money a(3, 80), b(2, 50);
    Money c = a + b;
    c.show();
    a.show();
}
```

Output:

```text
6.30
3.80
```

Three details make this version right. The parameter is a `const` reference, so nothing is copied. The function is `const`, because adding must not change the left side. It returns a **new object by value**. Never return a reference to a local object here, because that object dies at the closing brace.

### Compare with == and <
Comparison operators return `bool`. If you teach `<` to your class, `sort` can use it without any further help.

```cpp
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>
using namespace std;

class Student {
public:
    string name;
    int marks;
    bool operator==(const Student& o) const {
        return name == o.name && marks == o.marks;
    }
    bool operator<(const Student& o) const { return marks < o.marks; }
};

int main() {
    vector<Student> v = {{"Anu", 92}, {"Ravi", 85}, {"Meena", 88}};
    sort(v.begin(), v.end());
    for (const Student& s : v) cout << s.name << " ";
    cout << "\n" << (v[0] == Student{"Ravi", 85}) << "\n";
}
```

Output:

```text
Ravi Meena Anu
1
```

Without your own `operator==`, the line `v[0] == ...` does not compile. The compiler gives you `=` for free, but not `==`.

In Java, `==` on objects compares the references: "is it the same object?". To compare contents you override `equals()`. There, you cannot overload operators at all.

### Print with cout and a friend
You want `cout << m`. Now the left side is `cout`, not your object. A member function would have to live in the class of `cout`, and you cannot change that class. So write a function **outside**, and make it a friend if it needs private data.

```cpp
#include <iostream>
using namespace std;

class Point {
    int x, y;
public:
    Point(int a, int b) : x(a), y(b) {}
    friend ostream& operator<<(ostream& out, const Point& p) {
        out << "(" << p.x << ", " << p.y << ")";
        return out;
    }
};

int main() {
    Point a(1, 2), b(3, 4);
    cout << a << " to " << b << "\n";
}
```

Output:

```text
(1, 2) to (3, 4)
```

`ostream` is the type of `cout`. Streams cannot be copied, so you pass a reference. You return the same stream, so that the next `<<` in the chain has something to write to. Write to `out` and not to `cout`: then the same function also works for files. For input, `operator>>` takes an `istream&` and a Point without `const`, because reading changes it.

### ++a and a++
There are two versions of `++`. **Prefix** `++a` raises the value and gives back the object itself. **Postfix** `a++` raises the value and gives back the **old** value. To tell them apart, the postfix version has an unused `int` parameter.

```cpp
#include <iostream>
using namespace std;

class Counter {
    int n = 5;
public:
    Counter& operator++() {        // ++c
        n++;
        return *this;
    }
    Counter operator++(int) {      // c++
        Counter old = *this;
        n++;
        return old;
    }
    int get() const { return n; }
};

int main() {
    Counter c;
    cout << (++c).get() << "\n";
    cout << (c++).get() << "\n";
    cout << c.get() << "\n";
}
```

Output:

```text
6
6
7
```

The first line raises to 6 and shows 6. The second shows the old value 6 and raises to 7. Postfix must make a copy of the old object, so for big objects prefix is cheaper. This is why many people write `++it` in loops.

### Square brackets that return a reference
`operator[]` lets your class be used like an array. It returns a **reference**, so that you can read from it and also write to it.

```cpp
#include <iostream>
using namespace std;

class Week {
    int hours[7] = {};
public:
    int& operator[](int day) {
        if (day < 0 || day > 6) day = 0;     // a simple guard
        return hours[day];
    }
};

int main() {
    Week w;
    w[2] = 5;            // write
    w[2] += 1;
    cout << w[2] << " " << w[3] << "\n";
}
```

Output:

```text
6 0
```

With return type `int` in place of `int&`, the line `w[2] = 5` would not compile. You would be assigning to a copy that has no home. `vector` and `map` do exactly this: their `[]` is an overloaded operator.

### What you cannot do
You can only use operators that exist, and you cannot change their nature. `*` still comes before `+`, and `+` still has two sides. At least one side must be your own class type, so `1 + 1` stays 2.

These cannot be overloaded:

```
operator    name                  example
.           member access         a.x
.*          member pointer        a.*p
::          scope                 Student::count
?:          ternary               a ? b : c
sizeof      size of a type        sizeof(a)
```

Four can be written only as members: `=`, `[]`, `()` and `->`.

When should you overload? When the meaning is clear to a stranger: adding money, comparing dates, printing a point. `student1 + student2` means nothing, so give that action a real name. A good test: if you must explain the sign in a comment, use a function with a name.

## Do it
Open the lab "Fractions". You teach `+`, `*`, `==`, `<` and `<<` to a `Fraction` class that always keeps itself in lowest terms.

## Check yourself
Take the quiz in quiz.yaml. Aim for 6 right out of 7.

## Interview angle
Say each answer aloud in 30 seconds.

- **"What is operator overloading?"** "Giving an existing operator a meaning for my own class. `a + b` becomes a call of `operator+`. It is resolved at compile time."
- **"Can two functions differ only in the return type?"** "No. The call does not show the wanted type, so the compiler could not choose."
- **"Why is `operator<<` not a member?"** "The left operand is the stream, so it would have to be a member of `ostream`. I write it outside, often as a friend, and return the stream for chaining."
- **"Which operators cannot be overloaded?"** "Dot, dot-star, scope, ternary and sizeof."
- **"Prefix versus postfix?"** "Postfix has a dummy int parameter and returns a copy of the old value. Prefix returns a reference to the object."
