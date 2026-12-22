# Interview: Abstract classes and interfaces

### Q: What is a pure virtual function and what is an abstract class?
**Mode:** no-ai

A pure virtual function is declared with `= 0`. It has no body in this class, and concrete child classes must write one. A class with at least one of them is abstract: no object of it can be created, but pointers and references to it are normal. I use it for ideas such as Shape, where `area()` makes sense only for a real shape.

**Follow-ups:**
- Can a pure virtual function have a body? (Yes, written outside the class. Children can call it with `Base::f()`, but they must still override it.)
- Can an abstract class have a constructor? (Yes. It runs for the base part of each child.)

### Q: Abstract class versus interface. Answer for C++ and for Java.
**Mode:** no-ai

An abstract class is a half-finished class: data, finished functions and some open ones. Children are a kind of it. An interface is only a list of abilities. In Java, a class extends one class and implements many interfaces. Interfaces there have constants and, since Java 8, default and static methods, but no instance fields. C++ has no keyword for it. I write a class with only pure virtual functions and a virtual destructor, and I can inherit from several.

**Follow-ups:**
- When do you choose which? (Shared code: abstract class. Shared ability of unrelated classes: interface.)

### Q: What is abstraction, and how is it done in C++?
**Mode:** no-ai

Showing what an object does and hiding how. A driver uses the pedals and does not see the engine. In C++ I do it with a small public part of a class, and with abstract classes: code works with `Payment&` and does not know if it is cash or UPI. The benefit is that I can change or add an implementation without touching the callers.

**Follow-ups:**
- How is it different from encapsulation? (Encapsulation protects the inside. Abstraction chooses the outside view.)

### Q: Can you create an object of an abstract class in any way?
**Mode:** no-ai

Not a separate one. It exists only as the base part inside a child object. A pointer or reference of the abstract type can point to such a child. The compiler checks this when it builds the program.

**Follow-ups:**
- What does a class need to become concrete? (A body for each pure virtual function that it inherits.)

### Q: An AI assistant wrote this interface. What would you change in the review?
**Mode:** ai-pair

```cpp
class Storage {
public:
    string path;
    virtual void save(string text) = 0;
    virtual string load() = 0;
    virtual void setS3Bucket(string name) = 0;
};
```

Three things. First, there is no virtual destructor, so deleting through a `Storage*` is undefined behaviour. Second, `path` is data and makes sense only for files, so it belongs in `FileStorage`. Third, `setS3Bucket` is a detail of one implementation. A file or memory storage would have to write a senseless function. I would keep only `save` and `load`, pass details in the constructors of the concrete classes, and test callers with a small in-memory version.

**Follow-ups:**
- Which design rule does the third point break? (Interface segregation: do not force a class to promise what it cannot do.)
