# Interview: Constructors and destructors

### Q: What is a constructor and which kinds do you know?
**Mode:** no-ai

A member function with the class's name and no return type that runs when an object is made. The kinds: **default** (callable without arguments), **parameterised**, **copy** (makes an object from another one of the same class) and **move** (takes over the contents of an object that is about to die). A constructor can also call another one of the same class, which is called a **delegating** constructor: `Room() : Room("Guest", 1) {}`.

**Follow-ups:**
- When does the compiler write a default constructor for you? (Only when you wrote no constructor at all.)
- What does `explicit` do? (It stops a one-argument constructor from being used as a silent conversion, such as `Room r = "Anu";`.)

### Q: Three local objects a, b, c are created in that order. In which order are they destroyed, and why?
**Mode:** no-ai

c, b, a. Later objects may use earlier ones, so the earlier ones must live longer. The same rule holds inside one object: members are built in declaration order and destroyed in reverse.

**Follow-ups:**
- When is a global object destroyed? (After `main()` ends.)
- And an object made with `new`? (Only at `delete`. Without it, never.)

### Q: Difference between new/delete and malloc/free?
**Mode:** no-ai

`new` is an operator: it reserves the right size, calls the constructor, returns a typed pointer and throws `std::bad_alloc` when memory is out. `malloc` is a C function: you give it a byte count, it returns `void*`, or a null pointer on failure, and it calls no constructor. `delete` calls the destructor first and then returns the memory. `free` only returns it. They must not be mixed.

**Follow-ups:**
- What if you use `delete` on something made with `new[]`? (Undefined behavior. Use `delete[]`.)
- Do you need either in modern C++? (Rarely. `vector` and `unique_ptr` do it for you.)

### Q: An AI assistant wrote this class for a config file. Review it.
**Mode:** ai-pair

```cpp
class Config {
    char* buffer;
public:
    Config(int n) { buffer = new char[n]; }
    void close() { delete[] buffer; }
};
```

The cleanup depends on somebody calling `close()`. An early `return` leaks the buffer, and calling `close()` twice frees it twice. The work belongs in `~Config()`. Better still, use `std::vector<char>` or `std::string` as the member, and then no destructor is needed. I would check it with the address sanitizer: `g++ -fsanitize=address`.

**Follow-ups:**
- After you add the destructor, what goes wrong when a `Config` is copied? (Both copies hold the same address and free it twice. The copying lesson explains the cure.)
- What is the name of the idea "take it in the constructor, return it in the destructor"? (RAII.)
