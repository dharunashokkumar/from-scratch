# Interview: Stacks

### Q: Design a stack that supports push, pop, top and getMin, all in O(1).
**Mode:** no-ai

Store, next to each value, the minimum of everything at that height or below. Push computes `min(x, current min)` once. Pop removes the pair, and the pair below already holds the correct older minimum, so nothing has to be recomputed. Every operation is O(1) (push is O(1) amortized because the vector sometimes grows). Extra space is O(n).

```cpp
class MinStack {
    std::vector<std::pair<int,int>> st;   // {value, min so far}
public:
    void push(int x) { st.push_back({x, st.empty() ? x : std::min(x, st.back().second)}); }
    void pop()       { st.pop_back(); }
    int top() const    { return st.back().first; }
    int getMin() const { return st.back().second; }
};
```

**Follow-ups:**
- Reduce memory when most pushes are not new minimums. (Second stack, push only when x <= min. Why `<=`?)
- Add getMax too. What changes?
- What should pop do on an empty stack in production code: throw, return an optional, or assert?

### Q: Daily temperatures: for each day, how many days until a warmer day? (0 if never)
**Mode:** no-ai

Monotonic stack of indices whose answer is unknown. Temperatures on the stack never increase from bottom to top. For a new day i, pop every index with a colder temperature: its answer is `i - index`. Then push i. Each index is pushed once and popped at most once, so the time is O(n) and the space O(n).

```cpp
std::vector<int> dailyTemperatures(const std::vector<int>& t) {
    std::vector<int> ans(t.size(), 0), st;
    for (int i = 0; i < (int)t.size(); i++) {
        while (!st.empty() && t[st.back()] < t[i]) {
            ans[st.back()] = i - st.back();
            st.pop_back();
        }
        st.push_back(i);
    }
    return ans;
}
```
Example: 73 74 75 71 69 72 76 73 gives 1 1 4 2 1 1 0 0.

**Follow-ups:**
- Why is the brute force O(n^2), and when would it still be acceptable?
- Solve "previous smaller element" with the same idea. Which direction do you scan?

### Q: An AI assistant wrote this bracket checker. Review it.
**Mode:** ai-pair

```cpp
bool isValid(const std::string& s) {
    std::stack<char> st;
    for (char c : s) {
        if (c == '(' || c == '[' || c == '{') st.push(c);
        else {
            char t = st.top(); st.pop();
            if ((c == ')' && t != '(') || (c == ']' && t != '[') || (c == '}' && t != '{')) return false;
        }
    }
    return true;
}
```
How to verify: try the edge cases, not just "()[]{}". Two bugs show up:
1. `"(("` returns true. The function never checks that the stack is empty at the end. Fix: `return st.empty();`.
2. `")"` calls `top()` on an empty stack: undefined behaviour (often a crash). Fix: `if (st.empty()) return false;` before reading the top.

A good prompt back to the AI: "Handle a closer when the stack is empty and openers left at the end. Add tests for `((`, `)`, `([)]` and the empty string."

**Follow-ups:**
- What should the empty string return, and why?
- Only one bracket type exists. Can you solve it with O(1) space? (Yes, a counter that must never go negative and must end at 0.)

### Q: An AI assistant wrote a recursive function to count linked list nodes. It crashes on a list of 1,000,000 nodes. Why, and how do you fix it?
**Mode:** ai-pair

```cpp
int countNodes(Node* head) {
    if (head == nullptr) return 0;
    return 1 + countNodes(head->next);
}
```
Every call pushes a frame on the call stack, and none returns until the end of the list is reached, so the depth is n. The default thread stack is a few MB (often 8 MB on Linux), so a million frames overflow it: a segfault, a "stack overflow". The logic is right; the memory model is wrong for long inputs. Verify by building a long list in a test, or with `ulimit -s` to shrink the stack and reproduce it fast.
Fix: use a loop (O(1) extra space). For tree or graph DFS, keep your own `std::vector` as an explicit stack, which lives on the heap.

```cpp
int countNodes(Node* head) {
    int n = 0;
    for (Node* c = head; c != nullptr; c = c->next) n++;
    return n;
}
```

**Follow-ups:**
- Rewrite a recursive DFS on a graph with an explicit stack.
- Does tail call optimisation save you here? (Not reliably: `1 + countNodes(...)` is not a tail call, and C++ does not guarantee it anyway.)

### Q: Evaluate an expression in Reverse Polish (postfix) notation, for example ["2", "1", "+", "3", "*"].
**Mode:** no-ai

Scan the tokens. A number is pushed. An operator pops the right operand first, then the left one, computes `left op right`, and pushes the result. At the end the single value on the stack is the answer. The order matters for `-` and `/`. Time O(n), space O(n). The example gives (2 + 1) * 3 = 9.

```cpp
long long evalRPN(const std::vector<std::string>& tokens) {
    std::vector<long long> st;
    for (const auto& t : tokens) {
        if (t == "+" || t == "-" || t == "*" || t == "/") {
            long long b = st.back(); st.pop_back();
            long long a = st.back(); st.pop_back();
            if (t == "+") st.push_back(a + b);
            else if (t == "-") st.push_back(a - b);
            else if (t == "*") st.push_back(a * b);
            else st.push_back(a / b);   // C++ division truncates toward zero
        } else {
            st.push_back(std::stoll(t));
        }
    }
    return st.back();
}
```

**Follow-ups:**
- How do you detect an invalid expression (too few operands, leftovers at the end)?
- Convert an infix expression like 3 + 4 * 2 to postfix. (Shunting-yard: a stack of operators ordered by precedence.)
