# Interview: Virtual functions

### Q: What is polymorphism? Which two kinds do you know?
**Mode:** no-ai

It means "many forms": one call, different behaviour. Compile-time polymorphism is function and operator overloading, and templates. The compiler picks the version from the types. Run-time polymorphism uses virtual functions. The version is picked while the program runs, from the real object behind a base pointer or reference. Example: a list of `Shape*`, where `area()` does the right thing for circles and squares.

**Follow-ups:**
- What are static and dynamic binding? (The same two moments: call fixed by the compiler, or looked up at run time.)

### Q: Explain the vtable and the vptr. Draw them.
**Mode:** no-ai

```
Employee* e --> [ vptr | id ] --> vtable of Manager
                                  pay  -> Manager::pay
                                  name -> Employee::name
```

For each class with virtual functions, the compiler makes one table with the addresses of its versions. If a class does not override a function, the entry is the parent's address. Each object has a hidden pointer to the table of its class, set by the constructor. A virtual call reads the vptr, takes the entry and jumps there.

**Follow-ups:**
- What does it cost? (One pointer per object, one table per class, one more memory step per call, and the call can rarely be inlined.)
- Is the vtable written in the C++ standard? (No. It is how all common compilers do it.)

### Q: Why should a base class have a virtual destructor?
**Mode:** no-ai

Because people delete derived objects through base pointers. If the destructor is not virtual, that is undefined behaviour. In practice only the base destructor runs, and what the derived class owns is leaked. With a virtual destructor, the derived one runs first and the base one after it.

**Follow-ups:**
- Should every class have one? (No. Only classes meant as a base. It adds a vptr to each object.)
- Can a destructor be pure virtual? (Yes, but it still needs a body, because it is always called.)

### Q: Difference between overloading, overriding and hiding?
**Mode:** no-ai

Overloading: same name, different parameters, in one scope, chosen at compile time. Overriding: same signature as a virtual function of the base, chosen at run time. Hiding: a derived class writes a function with the name of a base function that is not virtual, or with other parameters. Then the base versions are not visible on the derived object without `Base::`.

**Follow-ups:**
- How do you make hidden overloads visible again? (`using Base::f;` in the derived class.)

### Q: What happens if you call a virtual function in a constructor?
**Mode:** no-ai

The version of the class whose constructor is running is used. While the base constructor runs, the object is still only a base object, and its vptr points to the base table. So the override of the derived class is not called. In a destructor it is the same.

**Follow-ups:**
- What does Java do? (It calls the overridden method, with fields that are not set yet. Both are reasons to avoid it.)

### Q: An AI assistant wrote this code for a zoo. It prints "..." for each animal. Find the cause.
**Mode:** ai-pair

```cpp
class Animal {
public:
    virtual string sound() const { return "..."; }
    virtual ~Animal() {}
};
class Dog : public Animal {
public:
    string sound() const override { return "wuff"; }
};
int main() {
    vector<Animal> zoo;
    zoo.push_back(Dog());
    for (const Animal& a : zoo) cout << a.sound() << "\n";
}
```

Output:

```text
...
```

The virtual parts are right. The container is wrong. `vector<Animal>` stores Animal objects by value, so each dog is sliced when it goes in. I would use `vector<unique_ptr<Animal>>` with `make_unique<Dog>()` and call `a->sound()`. If `sound()` were pure virtual, the compiler would have refused the vector's elements at once, so I would suggest that change too.

**Follow-ups:**
- Why not raw pointers? (They work, but somebody must delete each one.)
