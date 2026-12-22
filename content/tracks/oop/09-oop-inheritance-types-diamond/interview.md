# Interview: Types of inheritance and the diamond

### Q: Which types of inheritance does C++ support? Which of them does Java support?
**Mode:** no-ai

Single, multilevel, hierarchical, multiple and hybrid. C++ supports all five. For classes, Java supports single, multilevel and hierarchical. Multiple inheritance of classes is not allowed in Java, but a class can implement several interfaces. While I answer, I draw each shape with an example such as Person, Student, HostelStudent for multilevel.

**Follow-ups:**
- What is the difference between multilevel and multiple? (A chain of parents against two parents side by side.)

### Q: What is the diamond problem? Show the object in memory.
**Mode:** no-ai

Student and Teacher both inherit from Person, and Assistant inherits from both.

```
without virtual:  [Student [Person]] [Teacher [Person]]
with virtual:     [Student ->] [Teacher ->] [Person]
```

Without virtual inheritance the assistant contains Person twice. `a.name` is ambiguous, and the two copies can hold different values. With `virtual public Person` on Student and Teacher there is one shared part.

**Follow-ups:**
- Could you live without `virtual`? (With `a.Student::name` the access compiles, but the data is still there twice.)

### Q: With virtual inheritance, who calls the constructor of the shared base?
**Mode:** no-ai

The most derived class, so the class of the object that is really created. It builds the virtual base first, before all other parts. The calls in the middle classes are ignored for this object. If the most derived class does not name the base constructor, the default constructor is used, and if there is none, the code does not compile.

**Follow-ups:**
- Does it cost anything? (A hidden pointer or offset in each middle part, and one more step to reach the base data.)

### Q: Would you use multiple inheritance in a project?
**Mode:** no-ai

For interfaces, yes: classes that only promise functions and hold no data. A Printer that is Printable and Saveable is easy to understand. For two parents with data, I would first try to make one of them a member. That avoids name clashes and the diamond.

**Follow-ups:**
- Do you know a diamond in the standard library? (`iostream` inherits from `istream` and `ostream`, which share `ios` through virtual inheritance.)

### Q: An AI assistant "fixed" a diamond like this. The compiler still says that name is ambiguous. Why?
**Mode:** ai-pair

```cpp
class Person { public: string name; };
class Student : public Person {};
class Teacher : public Person {};
class Assistant : virtual public Student, virtual public Teacher {};
```

The word is in the wrong place. Virtual on Assistant shares Student and Teacher, but they are not duplicated. Person is, and it still comes in twice. The word belongs on Student and Teacher: `class Student : virtual public Person {}` and the same for Teacher. I would check it with a small test: set the name through one path and read it through the other.

**Follow-ups:**
- Is it enough to make only Student virtual? (No. Teacher would still bring its own Person.)
