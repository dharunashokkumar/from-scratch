---
id: oop-templates-exceptions
title: "Templates and exceptions"
track: oop
level: 1
minutes: 40
prerequisites: [oop-composition-vs-inheritance]
skills: [templates, exceptions, stack-unwinding]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Two tools complete your C++ classes. Templates let you write a class once and use it for `int`, `string` or `Student`. Exceptions let a function say "I cannot do this" without inventing a magic return value. Both are standard interview topics: "what is a template?", "what happens to local objects when an exception is thrown?", and "why catch by reference?".

## Picture
![diagram](diagram.d2)

`throw` leaves the normal way. On the path back to `catch`, every local object is destroyed properly.

## 💡 Understand it simply

**🏠 Real-life picture** A sweet shop has a steel mould for laddus. The mould fixes the shape, but not what you fill in. Put besan in, and you get besan laddus. Put coconut in, and you get coconut laddus. One mould, many sweets. In the same shop there is a red emergency cord. If the oil catches fire, the cook pulls it. He does not finish the laddu first. On the way out, everybody switches off their stove, and downstairs somebody trained for fires takes over.

- `template` = the mould (a class or function with a gap for the type)
- `T` = the filling, not chosen yet
- `Stack<int>` = the mould with a filling (now a real class)
- `throw` = pulling the cord (stop here at once)
- `stack unwinding` = everybody switches off their stove on the way out (destructors run)
- `catch` = the trained person downstairs (decides what to do now)

The words of error handling:

```
word                   plain meaning                     consequence
throw x;               give up here, report x            the rest of the block is skipped
try { }                watch this block                  needs at least one catch behind it
catch (const E& e)     handle problems of type E         the program goes on after the catch
catch (...)            handle everything else            must be the last one
no matching catch      nobody feels responsible          the program is ended (terminate)
```

**🎬 What the program does, step by step**

This is the program from "What happens on the way out" below.

```
step                               objects alive     screen
try block starts                   none
work() starts, Log a("a")          a                 open a
step2() starts, Log b("b")         a, b              open b
throw runtime_error("no paper")    a, b
  leaving step2()                  a                 close b
  leaving work()                   none              close a
catch in main() matches            none              error: no paper
code after the catch               none              still running
```

If the function had opened something with plain `new` in place of an object with a destructor, the jump would skip the `delete`, and the memory would leak.

## Learn

### One function for many types
Look at two functions `bigger(int, int)` and `bigger(double, double)`. The bodies are the same, only the type differs. A **function template** leaves a gap for the type. The gap usually has the name `T`.

```cpp
#include <iostream>
#include <string>
using namespace std;

template <typename T>
T bigger(T a, T b) {
    return a > b ? a : b;
}

int main() {
    cout << bigger(3, 7) << "\n";
    cout << bigger(2.5, 1.5) << "\n";
    cout << bigger(string("Anu"), string("Ravi")) << "\n";
    cout << bigger<double>(3, 7.5) << "\n";
}
```

Output:

```text
7
2.5
Ravi
7.5
```

A template is not a function yet. It is a recipe. When the compiler sees `bigger(3, 7)`, it writes a real function with `int` in the gap. This is called **instantiation**.

`bigger(3, 7.5)` alone would not compile, because one value says `T` is `int` and the other says `double`. Then you name the type yourself, as in the last line. You may write `class` in place of `typename` there. It means the same.

### One class for many types
The same works for classes. `vector<int>` and `vector<string>` are the best-known example: you have used a **class template** for weeks.

```cpp
#include <iostream>
#include <string>
using namespace std;

template <typename T>
class Pair {
    T first, second;
public:
    Pair(T a, T b) : first(a), second(b) {}
    void swapThem() {
        T old = first;
        first = second;
        second = old;
    }
    void show() const { cout << first << " " << second << "\n"; }
};

int main() {
    Pair<int> p(1, 2);
    p.swapThem();
    p.show();
    Pair<string> q("tea", "coffee");
    q.show();
}
```

Output:

```text
2 1
tea coffee
```

`Pair<int>` and `Pair<string>` are two different classes. They have nothing in common except the recipe. You cannot assign one to the other.

A practical point for projects: write the bodies of templates in the header file. The compiler must see the full recipe wherever it fills the gap. With the body in a separate `.cpp` file, you get a linker error.

### The type must know the operations
The recipe says `a > b`. So `T` must be a type that has `>`. If it does not, you get an error, but only when you use the template with that type.

```cpp
// does not compile
#include <iostream>
using namespace std;

template <typename T>
T bigger(T a, T b) { return a > b ? a : b; }

struct Student { int marks; };

int main() {
    Student a{85}, b{92};
    cout << bigger(a, b).marks;    // error: no operator> for Student
}
```

The cure is an `operator>` in `Student`, which you can write since the lesson on overloading.

Templates are a kind of **compile-time polymorphism**: one name, many types, all decided before the program runs. Virtual functions are the run-time kind. Templates need no common base class and have no vtable, but the program gets larger, since each type brings its own copy of the code.

Java's **generics** look the same, `List<String>`, but work differently inside. Java keeps one version of the code and forgets the type after checking it. That is called type erasure.

### throw, try and catch
What should `divide(5, 0)` return? Any number would be a lie. An **exception** is an object that reports a problem. `throw` sends it, and `catch` receives it.

```cpp
#include <iostream>
#include <stdexcept>
using namespace std;

int divide(int a, int b) {
    if (b == 0) throw invalid_argument("division by zero");
    return a / b;
}

int main() {
    try {
        cout << divide(10, 2) << "\n";
        cout << divide(5, 0) << "\n";
        cout << "never printed\n";
    } catch (const invalid_argument& e) {
        cout << "error: " << e.what() << "\n";
    }
    cout << "goes on\n";
}
```

Output:

```text
5
error: division by zero
goes on
```

After `throw`, nothing more in that function runs. The program looks for a `catch` that fits, first here, then in the caller, then in the caller's caller. `invalid_argument` is a ready class from `<stdexcept>`, and `what()` returns its text. A plain `5 / 0` in C++ throws nothing. It is undefined behaviour, so you must check yourself.

### Your own error types
Exceptions are objects, so you can write your own classes for them. Derive from `runtime_error`, which stores the text for you. Extra data can go in too.

```cpp
#include <iostream>
#include <stdexcept>
#include <string>
using namespace std;

class LowBalance : public runtime_error {
public:
    int missing;
    LowBalance(int m) : runtime_error("balance too low"), missing(m) {}
};

void withdraw(int balance, int x) {
    if (x <= 0) throw invalid_argument("bad amount");
    if (x > balance) throw LowBalance(x - balance);
}

int main() {
    for (int x : {800, -1}) {
        try {
            withdraw(500, x);
        } catch (const LowBalance& e) {        // special one first
            cout << e.what() << ", missing " << e.missing << "\n";
        } catch (const exception& e) {         // general one last
            cout << "other: " << e.what() << "\n";
        }
    }
}
```

Output:

```text
balance too low, missing 300
other: bad amount
```

The first fitting `catch` wins, from top to bottom. `exception` is the base class of all standard errors, so it fits everything below it and must come last. Always catch by **const reference**. By value, a `LowBalance` caught as `exception` would be sliced and lose its text.

### What happens on the way out
Between `throw` and `catch`, the program leaves blocks and functions. All local objects in them are destroyed, newest first. This is **stack unwinding**.

```cpp
#include <iostream>
#include <stdexcept>
#include <string>
using namespace std;

class Log {
    string n;
public:
    Log(string s) : n(s) { cout << "open " << n << "\n"; }
    ~Log() { cout << "close " << n << "\n"; }
};

void step2() {
    Log b("b");
    throw runtime_error("no paper");
}
void work() {
    Log a("a");
    step2();
    cout << "not reached\n";
}

int main() {
    try {
        work();
    } catch (const exception& e) {
        cout << "error: " << e.what() << "\n";
    }
    cout << "still running\n";
}
```

Output:

```text
open a
open b
close b
close a
error: no paper
still running
```

This is why RAII matters so much. Memory in a `vector` or `unique_ptr` is returned even now. C++ has no `finally` as Java has. It does not need one, because destructors do that work.

A destructor must never throw. If it does so during unwinding, there are two errors at once, and the program is ended.

### When to throw, and when not
Exceptions are for problems that the function **cannot solve itself** and that are not part of the normal flow.

```
situation                                    better choice
the file is missing, the network is down     throw
a constructor gets impossible values         throw (it has no return value)
user types a wrong password                  normal if, return false
item not found in a list                     return -1, nullptr or optional
end of a loop                                never an exception
a bug in your own code (index too large)     fix it, use assert while testing
```

The constructor row is a good interview point. A constructor cannot return `false`. If it throws, the object was never born, so its destructor does not run. The members that were already built are destroyed.

Mark functions that never throw with `noexcept`: `int size() const noexcept`. Destructors are `noexcept` by default. If such a function throws anyway, the program ends at once.

And do not write an empty `catch (...) {}`. It hides the problem, and someone will search for days. Handle the error, or let it pass to someone who can.

## Do it
Open the lab "A stack that says no". You write a class template with a fixed capacity that throws your own exception classes. The same class is used with numbers and with words.

## Check yourself
Take the quiz in quiz.yaml. Aim for 6 right out of 7.

## Interview angle
Say each answer aloud in 30 seconds.

- **"What is a template?"** "A recipe for a function or class with the type left open. The compiler makes a real version for each type I use. `vector` is one."
- **"What is stack unwinding?"** "After a throw, the program leaves all blocks up to the matching catch, and the destructors of local objects run on the way. So RAII objects never leak."
- **"Why catch by const reference?"** "By value makes a copy and slices derived exceptions. By reference keeps the real object, and `what()` gives the right text."
- **"Can a constructor throw? A destructor?"** "A constructor yes, it is the right way to report failure. A destructor should not, because a second exception during unwinding ends the program."
