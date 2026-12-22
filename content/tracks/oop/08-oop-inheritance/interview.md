# Interview: Inheritance

### Q: What is inheritance? What are its benefits and its dangers?
**Mode:** no-ai

A class takes over the data and functions of another class and extends them. The benefits: common code is written once, and code that works with the base also works with every child. The danger: the child depends strongly on the parent, so a change in the base can break all children. I use it only when the sentence "a child is a parent" is true. Otherwise I use a member.

**Follow-ups:**
- What is not inherited? (Constructors are not taken over automatically, and friends are not inherited. `using Base::Base;` brings the constructors in.)
- How do you forbid inheriting from a class? (`class X final`.)

### Q: Explain public, protected and private inheritance.
**Mode:** no-ai

The word sets an upper limit for how open the inherited members are. Public keeps them as they are. Protected turns public into protected. Private turns public and protected into private. Private members of the base are never usable in the child. Public inheritance means is-a. Private inheritance only means "built with the help of", and a member is usually the better choice for that.

**Follow-ups:**
- What is the default? (Private for `class`, public for `struct`.)

### Q: In which order are constructors and destructors called when a derived object with members is created?
**Mode:** no-ai

First the base class constructor, then the constructors of the members in the order they are declared, then the body of the derived constructor. Destruction is the exact reverse: body of the derived destructor, members, base. The reason is dependency: the upper part may use the lower part.

**Follow-ups:**
- How do you pass arguments to the base? (In the initializer list: `Derived(int x) : Base(x) {}`.)

### Q: What is object slicing? How do you prevent it?
**Mode:** no-ai

```
derived  [ base part | extra part ]
base  =  [ base part ]               extra part is cut off
```

It happens when a derived object is assigned or passed by value to a base object. Only the base part is copied. I prevent it with references and pointers, and I store `unique_ptr<Base>` in containers and not `Base`. If the base class is abstract, slicing cannot happen, because no base object can be made.

**Follow-ups:**
- Does slicing change the original object? (No, only the copy is incomplete.)

### Q: An AI assistant suggests this class for a queue. Do you accept it?
**Mode:** ai-pair

```cpp
class Queue : public vector<int> {
public:
    void join(int x) { push_back(x); }
    int leave() { int x = front(); erase(begin()); return x; }
};
```

No. With public inheritance every function of `vector` is open, so anybody can call `insert` in the middle or `clear`, and the queue rule is broken. A queue is not a vector, it uses one. I would keep a private `vector<int>` or `deque<int>` as a member and offer only `join`, `leave` and `size`. Also, `leave()` on an empty queue is undefined behaviour, so I would add a check and a test for it.

**Follow-ups:**
- What else is wrong with a standard container as a base? (Its destructor is not virtual.)
