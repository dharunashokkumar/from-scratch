# Interview: SOLID

### Q: Explain the SOLID principles, each with one short example.
**Mode:** no-ai

Single responsibility: a Result class calculates, a ResultPrinter prints. Open/closed: a new discount is a new class, and the billing code stays. Liskov: each child must work where the parent is expected, so Square should not inherit from a Rectangle with setters. Interface segregation: Printer and Scanner in place of one big Machine. Dependency inversion: Admission depends on a Storage interface and not on MySQL. Together they keep the effect of a change small.

**Follow-ups:**
- Which one do you use most? (I take S, because it is a simple test in every review: can I describe the class without "and"?)

### Q: How do virtual functions help with the open/closed principle?
**Mode:** no-ai

The old code calls a function of an interface. A new kind is a new class that overrides this function. The old code does not see the difference, so it is not edited and not tested again. Without polymorphism, the old code would need an if for each kind.

**Follow-ups:**
- Is there still a place that must change? (Yes, the one that creates the objects. A factory keeps it in one spot.)

### Q: What is the difference between dependency inversion and dependency injection?
**Mode:** no-ai

Inversion is a principle: high-level code and details both depend on an interface. Injection is a technique: an object does not create what it needs but receives it, mostly in the constructor. I can inject a concrete class and still break the principle. Both together make testing easy, because I can pass in a fake.

**Follow-ups:**
- Do you need a framework for it? (No. In C++ a constructor parameter is enough. Spring does it automatically in Java.)

### Q: Give a real violation of the Liskov principle other than square and rectangle.
**Mode:** no-ai

Bird has `fly()`, and Penguin inherits from Bird and throws an exception there. A function that lets all birds fly now breaks because of one child. The repair is to move `fly()` out of Bird into its own interface, which only flying birds implement. The test is simple: can I replace the parent by the child everywhere, without an if for the child?

**Follow-ups:**
- May a child accept more than the parent? (Yes. It may accept more and promise more, but never less.)

### Q: An AI assistant refactored a 30-line program into 9 interfaces "to follow SOLID". Do you accept the change?
**Mode:** ai-pair

I would ask which change each interface makes easier. An interface with only one class behind it and no test version costs reading time and brings nothing yet. I would keep the split between calculation and output, since both can be tested alone. I would drop the rest until a second kind really arrives. I also check that the behaviour is the same, by running the old tests against the new code.

**Follow-ups:**
- What is the name for adding structure for a future that may never come? (Over-engineering. The short rule against it is YAGNI: you are not going to need it.)
