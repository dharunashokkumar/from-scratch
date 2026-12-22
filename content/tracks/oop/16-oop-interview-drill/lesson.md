---
id: oop-interview-drill
title: "Drill: a timed OOP interview"
track: oop
level: 1
minutes: 60
prerequisites: [oop-design-patterns-basics]
skills: [interview-practice, output-questions, class-design]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
You know the topics now. An interview tests something else: can you say them in 30 seconds, read tricky code without running it, and design a few classes while somebody watches? This lesson is a mock interview of 45 minutes. Set a timer, take paper and a pen, and do not run any code until a round is over.

## Picture
![diagram](diagram.d2)

Four rounds with a time for each. The design round has its own five steps.

## 💡 Understand it simply

**🏠 Real-life picture** An interview is like a driving test. You have practised every skill alone: turning, parking, braking. In the test, you do them in one drive, with a stranger beside you and a clock running. The examiner does not want a racing driver. He wants to see that you look first, say what you are going to do, and stay calm after a small mistake. Someone who parks slowly and talks clearly passes. Someone who drives fast and never looks does not.

- `theory questions` = the road signs (short, known answers)
- `output questions` = "what will this car do now?" (read, do not guess)
- `bug hunt` = finding the flat tyre before you start
- `design round` = planning a route (ask where to go first)
- `thinking aloud` = saying "I look left, then I turn"
- `the clock` = the end of the test, finished or not

How the points are usually given:

```
round        minutes   good                            weak
theory       10        definition + example            only a definition
output       10        trace on paper, then answer     a quick guess
bug hunt     5         name the bug, effect and fix    "it looks wrong"
design       20        asks questions, then draws      writes code at once
```

**🎬 What the program does, step by step**

This is the first output question from "Round 2" below, traced as you should do it on paper.

```
line                      what happens                                screen
B b;                      A constructor runs first                    A
                          its call of who() uses A's version          a
                          then the B constructor                      B
A& r = b;                 only a second name, no new object
r.who();                  virtual, the real object is a B             b
} (end of main)           ~B, then ~A                                 ~B ~A
```

If you skip the trace and guess, you will most likely write that the constructor of A calls the version of B, and that is the trap in this question.

## Learn

### The plan for 45 minutes
Do all four rounds in one go. Write your answers on paper, then check them. Give yourself one point for each correct answer.

```
round 1   theory, spoken aloud      10 questions    10 minutes
round 2   output, on paper           2 programs     10 minutes
round 3   bug hunt                   3 classes       5 minutes
round 4   small design               1 task         20 minutes
```

For theory, use the same shape every time: **what it is, an example, one detail**. For instance: "Encapsulation keeps data and its functions together and guards the data. In an Account, the balance is private, and only withdraw changes it, with a check. In C++ I do that with private and public." That is 25 seconds. Then stop. Silence is fine, the interviewer will ask on.

If you do not know something, say what you do know. "I have not used it, but I think it is related to..." is better than a wrong story. Never pretend. Follow-up questions will show it.

### Round 1: ten questions in ten minutes
Cover the right side with your hand. Say your answer aloud, then compare the key words.

```
question                                  key words that must appear
1. four pillars?                          encapsulation, abstraction, inheritance, polymorphism
2. class versus struct?                   only the default access
3. overloading versus overriding?         parameters, compile time / virtual, run time
4. shallow versus deep copy?              shared address, own memory, double delete
5. what is a vtable?                      one per class, vptr in each object
6. why a virtual destructor?              delete through a base pointer
7. abstract class versus interface?       data and bodies / only promises
8. diamond problem?                       two copies, virtual inheritance
9. can a static function use this?        no, there is no object
10. composition versus inheritance?       has-a, is-a, exchangeable
```

If a key word was missing, mark the number and open that lesson again. Do not learn the sentences by heart. Interviewers notice it, and one changed word in the question throws you off. Learn the key words and build the sentence fresh each time.

### Round 2: read the output
Trace these on paper. Write a line for each object: what is made, which function runs, what is printed.

```cpp
#include <iostream>
using namespace std;

class A {
public:
    A() { cout << "A "; who(); }
    virtual void who() const { cout << "a "; }
    virtual ~A() { cout << "~A "; }
};
class B : public A {
public:
    B() { cout << "B "; }
    void who() const override { cout << "b "; }
    ~B() override { cout << "~B "; }
};

int main() {
    B b;
    A& r = b;
    r.who();
}
```

Output:

```text
A a B b ~B ~A
```

The second one is about copies and static members. Count carefully.

```cpp
#include <iostream>
using namespace std;

class T {
public:
    inline static int alive = 0;
    T() { alive++; }
    T(const T&) { alive++; }
    ~T() { alive--; }
};
void byValue(T) { cout << T::alive << " "; }
void byRef(const T&) { cout << T::alive << " "; }

int main() {
    T a;
    T b = a;
    byValue(a);
    byRef(b);
    cout << T::alive << "\n";
}
```

Output:

```text
3 2 2
```

The parameter of `byValue` is a third object, and it is gone when the call ends. Method for all such questions: first look for `virtual`, then for copies by value, then for the order of destruction.

### Round 3: find the bug
You have a bit more than one minute for each class. Name the bug, its effect and the fix, in this order.

```cpp
// undefined behaviour
#include <iostream>
using namespace std;

class Name {                             // bug 1
    char* text;
public:
    Name() : text(new char[20]) {}
    ~Name() { delete[] text; }
};

class Base {                             // bug 2
public:
    virtual int size() { return 0; }
    ~Base() {}
};
class Kid : public Base {                // bug 3
public:
    int size() const { return 5; }
};

int main() {
    Kid k;
    Base* p = &k;
    cout << p->size() << "\n";
}
```

- **Bug 1**: a destructor but no copy constructor and no `operator=`. A copy shares the address, so the memory is deleted twice. Fix: the rule of three, or use `string`.
- **Bug 2**: virtual functions, but the destructor is not virtual. Deleting a `Kid` through a `Base*` is undefined behaviour. Fix: `virtual ~Base() {}`.
- **Bug 3**: `size() const` is not the same signature as `size()`, so nothing is overridden, and `p->size()` gives 0. Fix: make both `const` and write `override`.

A useful habit is to say how you would *prove* it: compile with `-Wall`, run with `-fsanitize=address`, or write a test that copies the object.

### Round 4: design in five steps
"Design a library system. You have 20 minutes." Many candidates start to type at once. Do these steps aloud instead.

```
step                       minutes   library example
1. ask questions           3         how many copies per book? is there a fine? a borrowing limit?
2. list nouns and verbs    3         nouns: Book, Member, Loan, Library   verbs: lend, take back
3. draw classes            5         Library has Books and Members, a Loan knows both
4. write the key function  7         Library::lend(member, book), with all checks
5. talk about change       2         "a new kind of fine would be a new class"
```

Nouns become classes or data members, verbs become member functions. For each class, ask: what does it know, what does it do, what must always be true?

In step 1, write down what you leave out: "I skip login and payment for now." A small design that is finished beats a large one that is half done.

In step 3, name the relations with the words you know: is-a, owns, only knows. A `Loan` is a class that beginners forget. It connects a member, a book and a date, and those three belong together.

### The key function of the library
Here is step 4 for the library, short enough for a whiteboard. The rule "at most 2 books per member" lives in one place.

```cpp
#include <iostream>
#include <map>
#include <string>
using namespace std;

class Library {
    map<string, int> free;           // book -> copies on the shelf
    map<string, int> borrowed;       // member -> number of books
    static const int LIMIT = 2;
public:
    void addBook(const string& b, int copies) { free[b] += copies; }
    string lend(const string& member, const string& book) {
        if (free.count(book) == 0) return "no such book";
        if (free[book] == 0) return "all copies are out";
        if (borrowed[member] >= LIMIT) return "limit reached";
        free[book]--;
        borrowed[member]++;
        return "ok";
    }
};

int main() {
    Library lib;
    lib.addBook("C++", 1);
    lib.addBook("DBMS", 5);
    cout << lib.lend("Anu", "Java") << "\n";
    cout << lib.lend("Anu", "C++") << "\n";
    cout << lib.lend("Ravi", "C++") << "\n";
    cout << lib.lend("Anu", "DBMS") << "\n";
    cout << lib.lend("Anu", "DBMS") << "\n";
}
```

Output:

```text
no such book
ok
all copies are out
ok
limit reached
```

`map` keeps pairs of key and value: `free["C++"]` is the number of copies of that book. All checks come first, and the data is changed only at the end. So a refused call leaves everything as it was. Say this sentence aloud, interviewers like to hear it.

### Think aloud, and count your points
The interviewer cannot see your thoughts. Speak in short sentences while you work: "I need the smallest free number, so I walk through the slots from the front." When you find a mistake, say "that is wrong, because..." and repair it. That earns points, it does not cost any.

After the mock, count honestly:

```
round 1   10 points   one for each answer with all key words
round 2    3 points   first program 1, second program 2
round 3    6 points   one for the effect and one for the fix of each bug
round 4   10 points   questions 2, classes 3, key function 4, change 1

22 to 29   ready: practise speaking with a friend
14 to 21   good base: repeat the topics that you marked
0 to 13    go back to two lessons per day, then do this drill again
```

Do the drill again after a week with another task: ATM, cinema booking, canteen. The four rounds stay the same.

If you use an AI assistant to practise, let it ask the questions. Do not let it write your answers. In the real room, you will be alone.

## Do it
Open the lab "Parking lot". This is the design round as a real task: 20 minutes on the clock. The classes are given as a skeleton, and you write the functions that keep the rules.

## Check yourself
Take the quiz in quiz.yaml. It mixes all topics of the track. Aim for 7 right out of 8.

## Interview angle
Say each answer aloud in 30 seconds. These come at the start or the end of the talk.

- **"Tell me about OOP in one minute."** "Programs are built from objects that keep data and functions together. Encapsulation guards the data, abstraction hides details, inheritance reuses a class, polymorphism lets one call do different things. Then I give one example with all four, such as employees and their pay."
- **"Design a parking lot."** Ask first: how many kinds of vehicles, how is the price made, one entrance or several?
- **"Which class would you test first?"** "The one with the most rules, so the parking lot itself: full, wrong ticket, leaving twice."
- **"Do you have a question for us?"** Always yes. "What does a new developer do in the first month here?"
