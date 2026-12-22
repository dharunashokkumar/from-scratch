# Interview: Composition versus inheritance

### Q: Why do people say "prefer composition over inheritance"?
**Mode:** no-ai

Inheritance binds a class to its parent for good. All public functions of the parent are open, and a change in the parent can break the child. With composition, a class holds other objects as private members. It shows only what it needs, it can exchange the parts, and each part can be tested alone. I still inherit when there is a true is-a and I want polymorphism, for example Circle and Shape.

**Follow-ups:**
- What does composition cost? (Small functions that pass calls on.)
- Is there an example in the standard library? (`std::stack` has a container inside, a `deque` by default. It does not inherit from it.)

### Q: Explain association, aggregation and composition with examples.
**Mode:** no-ai

Association: objects know and use each other, for example a doctor and a patient. Aggregation: a whole with parts that have their own life, such as a team and its players. Composition: the whole owns the parts, and they end together, such as a house and its rooms. In C++, I show composition with a member object or a `unique_ptr`, and aggregation with a plain pointer or a reference.

**Follow-ups:**
- How are they drawn in UML? (A simple line, an empty diamond, a filled diamond. The diamond is at the side of the whole.)

### Q: What is a unique_ptr and why do you use it for owned parts?
**Mode:** no-ai

A class that holds a pointer and deletes the object in its destructor. It cannot be copied, only moved, so there is always exactly one owner. It has the same size as a raw pointer in the normal case. I use it when the part is an object of an abstract class, or when it must be exchangeable. `shared_ptr` is for several owners. It counts them and deletes the object after the last one.

**Follow-ups:**
- What is the danger of `shared_ptr`? (Two objects that own each other are never deleted. `weak_ptr` breaks the circle.)

### Q: Design the classes of a car with exchangeable engine. Explain your choice.
**Mode:** no-ai

Car has an Engine. Engine is an interface with `start()` and `range()`. PetrolEngine and ElectricEngine implement it. Car holds `unique_ptr<Engine>` and delegates. A new engine type needs one new class, and Car stays as it is. I would not write PetrolCar and ElectricCar, because then each further feature doubles the number of classes.

**Follow-ups:**
- Which pattern is this? (Strategy.)

### Q: An AI assistant proposed this design. What do you say?
**Mode:** ai-pair

```cpp
class Address {
public:
    string city;
};
class Employee : public Address {
public:
    string name;
};
```

An employee is not an address, an employee has one. This inheritance was made only to save typing. With it, a function that takes an `Address&` would accept an employee, which makes no sense. And an employee with two addresses, home and office, is impossible. I would write `Address home;` as a member. Then a second address is one more line.

**Follow-ups:**
- How do you notice such mistakes quickly? (Say the sentence "an employee is an address" aloud.)
