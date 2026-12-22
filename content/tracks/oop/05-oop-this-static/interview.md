# Interview: this and static

### Q: What is the this pointer? Name three uses.
**Mode:** no-ai

It is a hidden pointer that every ordinary member function gets. It holds the address of the object the function was called on. I write it myself in three cases: when a parameter has the same name as a member, `this->marks = marks`; when I return the object for chaining, `return *this`; and when I compare addresses, for example to detect self-assignment in `operator=`.

**Follow-ups:**
- What is its type in a const function? (`const Student*`, so the members cannot be changed.)
- Is `this` stored inside the object? (No. It is passed at each call.)
- How is it in Java? (There it is a reference, so you write `this.marks`.)

### Q: Explain static data members and static member functions.
**Mode:** no-ai

A static data member exists once per class and is shared by all objects. It lives from the start of the program to the end, even when there is no object. A static member function belongs to the class too. It is called as `Student::howMany()` and has no `this`, so it can use only static members directly. A typical example is a private counter of objects and a static function to read it.

**Follow-ups:**
- Where do you define a static data member? (Once outside the class, or inside with `inline static` since C++17.)
- Does it change `sizeof`? (No.)
- Are private static members possible? (Yes, access words work as usual.)

### Q: What are the meanings of the word static in C++?
**Mode:** no-ai

There are three. In a class: one member shared by all objects. In front of a local variable: it is made at the first call and keeps its value between calls. In front of a global variable or a free function: the name is visible only in its own source file.

**Follow-ups:**
- When is a static local variable destroyed? (After `main()` ends.)

### Q: How would you count how many objects of a class are alive?
**Mode:** no-ai

With a static counter. Every constructor adds one and the destructor subtracts one. I must not forget the copy constructor, because a copy is also a new object. If I leave it out, the compiler's version does not touch the counter, and the number becomes too small or even negative.

**Follow-ups:**
- How do you test it? (Pass an object by value to a function and print the counter before and after.)

### Q: An AI assistant wrote this setter. The test says the salary stays 0. Find the reason.
**Mode:** ai-pair

```cpp
class Employee {
    int salary = 0;
public:
    void setSalary(int salary) { salary = salary; }
    int getSalary() const { return salary; }
};
```

The parameter hides the member, so the line copies the parameter into itself. The fix is `this->salary = salary`, or a different parameter name. The compiler can help: with `-Wshadow`, g++ warns that the parameter hides a member. After the fix I run the test again and also check a second object, to see that only one employee changes.

**Follow-ups:**
- Would an initializer list have the same problem? (No. In `salary(salary)` the first name is always the member.)
