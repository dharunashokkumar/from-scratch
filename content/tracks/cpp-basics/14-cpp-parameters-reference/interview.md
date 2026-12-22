# Interview: Copies and references

### Q: What is the difference between pass by value and pass by reference?
**Mode:** no-ai

With pass by value the function gets a copy of the argument in a new variable. Changes inside the function do not affect the caller. With pass by reference the parameter is a second name for the caller's variable, so changes stay.

```cpp
void f(int n)  { n = 0; }   // the caller's variable is unchanged
void g(int& n) { n = 0; }   // the caller's variable becomes 0
```

Use a value for small things you only read. Use `T&` when the function must change the caller's variable. Use `const T&` for big things you only read.

**Follow-ups:**
- What is the default in C++? (By value, unless you write `&`.)
- How does C do this, since it has no references? (It passes an address, a pointer, by value.)

### Q: Write a function to swap two numbers. Why does the version without & fail?
**Mode:** no-ai

```cpp
void swapNumbers(int& a, int& b) {
    int temp = a;
    a = b;
    b = temp;
}
```

Without `&`, `a` and `b` are copies. The function swaps the copies correctly, then they are destroyed, and the caller sees no change. There is no error message, so this bug is easy to miss.

**Follow-ups:**
- Can you swap without a third variable? (Yes: `a = a + b; b = a - b; a = a - b;`, but `a + b` can be too big for an `int`. In real code use `std::swap(a, b)`.)
- What happens in that trick if both arguments are the same variable? (`a = a + b; b = a - b;` then leaves 0. The version with `temp` is safe.)

### Q: Why is const string& so common for parameters?
**Mode:** no-ai

Passing a `string` by value copies all its letters. That takes time and memory. `const string&` makes no copy, and `const` stops the function from changing the caller's text. It also accepts a text written directly in the call, like `greet("Anu")`, which a plain `string&` does not accept.

**Follow-ups:**
- Would you use `const int&` too? (Usually not. An `int` is as cheap to copy as to refer to.)

### Q: Can a function return a reference? What can go wrong?
**Mode:** no-ai

Yes, for example `int& first(vector<int>& v) { return v[0]; }` gives back the real element, so `first(v) = 9;` changes the vector. The vector must not be empty. The danger is returning a reference to a local variable. That variable is destroyed when the function ends, so the reference refers to nothing. Using it is undefined behaviour, which means that anything may happen.

**Follow-ups:**
- Is it safe to return a local variable by value? (Yes. The caller gets its own value.)

### Q: An AI assistant wrote this code to read two numbers. It prints 0 0. Find the bug.
**Mode:** ai-pair

```cpp
void readTwo(int& a, int b) {
    cin >> a >> b;
}
int main() {
    int x = 0, y = 0;
    readTwo(x, y);
    cout << x << " " << y;
}
```

First question the report. With the input `4 7` this program prints `4 0`, not `0 0`. `a` is a reference, so `x` is filled. `b` is a copy, so the 7 is lost. You see `0 0` only if the first number typed is 0, or if the input is empty or not a number.

Fix: `void readTwo(int& a, int& b)`.

How to check: run it with two different, non-zero numbers. With the input `0 0` the bug would stay hidden.

**Follow-ups:**
- What do you ask the AI for? ("List every parameter this function must change, and make each of those a reference.")
- How would you make the function report bad input? (Return a `bool`, for example `return bool(cin >> a >> b);`.)
