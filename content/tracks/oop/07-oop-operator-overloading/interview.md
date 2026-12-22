# Interview: Overloading

### Q: What is function overloading? What counts and what does not?
**Mode:** no-ai

Several functions with the same name in the same scope but with different parameter lists. The number of parameters, their types and their order count. The return type and the parameter names do not. The compiler chooses at compile time, so it is static polymorphism.

**Follow-ups:**
- What happens if two versions fit equally well? (The call is ambiguous and does not compile.)
- How does the linker keep them apart? (The compiler builds the parameter types into the real name. This is called name mangling. C does not do it, so C has no overloading.)

### Q: Write operator<< for a Date class. Why is it a friend and why does it return a reference?
**Mode:** no-ai

```cpp
class Date {
    int d, m, y;
public:
    Date(int a, int b, int c) : d(a), m(b), y(c) {}
    friend ostream& operator<<(ostream& out, const Date& x) {
        return out << x.d << "-" << x.m << "-" << x.y;
    }
};
```

The left operand is the stream, so it cannot be a member of Date. It reads private members, so I make it a friend. If Date had public getters, no friend would be needed. It returns the stream by reference, because streams cannot be copied and the next `<<` needs it.

**Follow-ups:**
- Why is the Date a const reference? (No copy, and constants can be printed too.)

### Q: Difference between overloading and overriding?
**Mode:** no-ai

Overloading: same name, different parameters, same scope, chosen by the compiler from the types. Overriding: a child class writes its own version of a virtual function of the parent with the same parameters, and the choice is made while the program runs, from the real object. Overloading needs no inheritance, overriding does.

**Follow-ups:**
- Which one can be done with a static function? (Overloading only.)

### Q: Should operator+ be a member or a non-member?
**Mode:** no-ai

Both work for `a + b`. The difference shows when the left side is another type. With a constructor from `int`, a member allows `money + 5` but not `5 + money`, since `5` has no members. A non-member treats both sides equally. So a common style is: `+=` as a member, and `+` as a small non-member that uses `+=`.

**Follow-ups:**
- Which operators must be members? (`=`, `[]`, `()` and `->`.)

### Q: An AI assistant wrote this. It compiles with a warning and prints garbage. What is wrong?
**Mode:** ai-pair

```cpp
class Vec {
public:
    int x = 0, y = 0;
    Vec& operator+(const Vec& o) {
        Vec r;
        r.x = x + o.x;
        r.y = y + o.y;
        return r;
    }
};
```

It returns a reference to the local object `r`, which dies when the function ends. The caller gets a dangling reference. `+` must return a new object by value, so the type is `Vec`. The function should also be `const`, because it does not change the left side. The g++ warning "reference to local variable returned" said it already, so I would compile with `-Wall` and take warnings seriously.

**Follow-ups:**
- When is returning a reference right? (When the object lives on, as in `operator+=`, which returns `*this`.)
