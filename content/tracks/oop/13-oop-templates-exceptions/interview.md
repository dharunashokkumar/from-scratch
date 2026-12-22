# Interview: Templates and exceptions

### Q: What are templates, and how do they differ from function overloading?
**Mode:** no-ai

A template is a recipe with an open type. The compiler creates a real function or class for each type that is used. With overloading, I write each version by hand, and the bodies may differ. So: same steps for many types, template. Different steps for different types, overloading. The standard containers such as `vector<T>` are class templates.

**Follow-ups:**
- What is template specialisation? (A special version for one type, for example `template <> class Box<bool>`.)
- How do Java generics differ? (One version of the code, the type is erased after checking, and only object types are allowed.)

### Q: Explain exception handling in C++.
**Mode:** no-ai

A function that meets a problem it cannot solve throws an object. Normal execution stops. The program goes back through the callers until it finds a `catch` with a fitting type. On the way, the destructors of all local objects run. After the catch block, the program continues behind it. If nothing fits, `std::terminate` ends the program.

**Follow-ups:**
- What does `throw;` alone do in a catch block? (It throws the same exception again to the next level.)
- What is `noexcept`? (A promise that the function never throws. If it does, the program ends.)

### Q: What happens if a constructor throws?
**Mode:** no-ai

The object counts as never created, so its own destructor does not run. The base part and members that were already finished are destroyed. If I had stored a raw `new` in the constructor before the throw, that memory would leak. With `unique_ptr` or `vector` members this cannot happen.

**Follow-ups:**
- And if a destructor throws? (Destructors are `noexcept` by default, so the program ends. Handle the error inside.)

### Q: What are the advantages of exceptions over error codes?
**Mode:** no-ai

An error code can be ignored without a sound. An exception cannot: it is handled or the program ends. The normal code stays readable, because it is not mixed with checks after every line. Constructors and operators, which have no place for an error code, can report problems too. The price: a throw is slow compared with a return, so I use it only for rare problems.

**Follow-ups:**
- What would you return for "not found"? (`-1`, `nullptr`, or `std::optional`, since it is a normal result.)

### Q: An AI assistant wrote this. Bugs in production are never reported. Why?
**Mode:** ai-pair

```cpp
void saveMarks(int roll, int marks) {
    int* copy = new int[2]{roll, marks};
    try {
        if (marks > 100) throw runtime_error("bad marks");
        delete[] copy;
    } catch (...) {
    }
}
```

The empty `catch (...)` swallows every error, so the caller believes that all is well. In addition, the memory leaks when the throw happens, because the `delete[]` is skipped. I would remove the try block, use a `vector<int>` or no copy at all, and let the exception go to the caller, who can show a message. Then I write a test that passes 150 and expects the exception.

**Follow-ups:**
- When is `catch (...)` fine? (At the outermost level, to log the problem and stop in an orderly way.)
