# Interview: Why objects exist

### Q: What is object-oriented programming? Explain it to someone who only knows C.
**Mode:** no-ai

In C you keep data in structs and write separate functions that work on them. Nothing says which functions may touch which data. In OOP the struct also holds its functions and can protect its data. So a `BankAccount` has a `balance` and a `withdraw` function, and `withdraw` is the only way to take money out. The program becomes a set of objects that ask each other to do things.

**Follow-ups:**
- Can you write object-oriented code in C? (Partly: a struct plus functions that take a pointer to it. C gives no private data and no built-in inheritance.)
- Give one case where you would not use OOP.

### Q: Explain the four pillars with one example that covers all of them.
**Mode:** no-ai

Take a payment app. **Encapsulation**: the balance is private and only `pay()` changes it. **Abstraction**: the shop calls `pay(100)` and does not know how the bank is contacted. **Inheritance**: `UpiPayment` and `CardPayment` are both made from `Payment`. **Polymorphism**: the same call `pay(100)` runs UPI steps or card steps depending on the object. One story for all four is easier to remember and sounds better than four definitions.

**Follow-ups:**
- Which pillar can you have without the others? (Encapsulation. A single class with private data needs no inheritance.)
- Is hiding data the same as abstraction? (Close, but no. Encapsulation guards the data, abstraction simplifies what the user sees.)

### Q: Difference between a class and an object?
**Mode:** no-ai

A class is a type: it lists the data members and member functions. An object is a variable of that type. In normal use, defining the class reserves no memory for the data, and creating an object does. Two objects of one class have separate data and share the same function code.

**Follow-ups:**
- Where is an object stored? (Wherever you create it: a local object on the stack, one made with `new` on the heap, a global one in static storage.)
- Is `int x;` an object? (In the C++ standard's words yes, any variable with storage is an object. In OOP talk we mean an instance of a class.)

### Q: An AI assistant wrote this for a fee register. What is the design problem?
**Mode:** ai-pair

```cpp
vector<string> names;
vector<int> due;
void removeStudent(int i) {
    names.erase(names.begin() + i);
}
```

It keeps one student's data in two vectors and removes from only one. After the first removal every later student gets the wrong fee. Adding `due.erase(...)` fixes today's bug but not the design: the next programmer who adds a `phone` vector must remember all of it again. Ask for one `Student` struct and one `vector<Student>`, then test it by removing the first student and printing the rest.

**Follow-ups:**
- Which test shows the bug fastest? (Two students, remove the first, print the second.)
- What else is missing? (A check that `i` is inside the vector.)
