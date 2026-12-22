# Interview: Design patterns

### Q: Write a thread-safe singleton in C++ and explain each line.
**Mode:** no-ai

```cpp
class Logger {
    Logger() {}
public:
    Logger(const Logger&) = delete;
    Logger& operator=(const Logger&) = delete;
    static Logger& get() {
        static Logger one;
        return one;
    }
};
```

The private constructor stops others from creating objects. The deleted functions stop copies. `get()` holds a static local object, which is created at the first call. Since C++11, the language guarantees that this happens only once, even with several threads. I return a reference, so nobody can delete it by accident.

**Follow-ups:**
- What is wrong with `if (p == nullptr) p = new Logger;`? (Two threads can pass the check at the same time and create two objects.)
- How is it done in Java? (An enum with one value, or a private static holder class.)

### Q: What is the difference between factory and strategy?
**Mode:** no-ai

A factory answers "which object do I create?". It hides the constructor calls and returns a base pointer. A strategy answers "which method do I use now?". It is a member that can be exchanged while the program runs. They can be combined: the factory reads a word from the settings and returns the strategy.

**Follow-ups:**
- What is the difference between a simple factory and the factory method? (A simple factory is one function with a choice inside. In the factory method, the creating function is virtual, and child classes decide.)

### Q: Explain the observer pattern. Where have you seen it?
**Mode:** no-ai

A subject has a list of observers that share an interface. When its state changes, it calls `update` on each. Click listeners in a user interface, notifications in an app and a spreadsheet cell that others depend on work this way. The benefit is that the subject does not know the concrete classes. The risk is a dangling pointer when an observer dies without leaving the list.

**Follow-ups:**
- How do you avoid this risk? (Leave in the destructor, or keep `weak_ptr` in the list.)
- Push or pull? (Push sends the data in `update`. Pull sends only "I changed", and the observer asks for what it needs.)

### Q: Why do some people call the singleton an anti-pattern?
**Mode:** no-ai

Because it is global state. Functions depend on it without showing it in their parameters. Tests are no longer independent, because one test can leave changes for the next. And you cannot replace it by a fake. I would create one object in `main()` and pass it by reference. That gives "only one" in practice, without the hidden dependency.

**Follow-ups:**
- When would you still use one? (For something truly global and simple, such as a log.)

### Q: An AI assistant wrote this factory. Review it.
**Mode:** ai-pair

```cpp
class Shape { public: virtual double area() const = 0; };
class Square : public Shape {
    double s;
public:
    Square(double x) : s(x) {}
    double area() const override { return s * s; }
};
Shape* makeShape(string kind, double size) {
    if (kind == "square") return new Square(size);
}
```

Three problems. First, Shape has no virtual destructor, so deleting the result through a `Shape*` is undefined behaviour. Second, for an unknown word the function ends without a return, which is undefined behaviour as well. The compiler warns about it with `-Wall`. Third, a raw pointer does not say who must delete it. I would return `unique_ptr<Shape>`, return `nullptr` or throw for unknown words, and add a test with a wrong word.

**Follow-ups:**
- Return nullptr or throw? (nullptr if unknown words are normal input, an exception if they mean a broken file.)
