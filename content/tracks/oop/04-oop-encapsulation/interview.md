# Interview: Encapsulation

### Q: What is encapsulation? Give a real example.
**Mode:** no-ai

It means that a class keeps its data and the functions on that data together, and controls who may touch the data. My example is a bank account. The balance is private. Outside code can only call deposit and withdraw, and withdraw refuses more than the balance. So the rule "never below zero" sits in one place, and if it breaks, I know which class to read.

**Follow-ups:**
- What do you gain besides safety? (The inside can change without changing the code that uses the class.)
- Is a class with private data and a plain getter and setter for each member well encapsulated? (Hardly. It lets everything through.)

### Q: What is the difference between abstraction and encapsulation?
**Mode:** no-ai

Abstraction is about the view from outside: show what the object does, leave out how. Encapsulation is about the inside: keep data and code in one unit and protect the data with access words. When I drive a car, the pedals and the wheel are the abstraction. The closed bonnet over the engine is the encapsulation.

**Follow-ups:**
- Which C++ features support each one? (Abstract classes and simple public functions for abstraction. private and protected for encapsulation.)

### Q: Explain public, private and protected in C++.
**Mode:** no-ai

Public members can be used by any code. Private members can be used only by the class's own functions and by its friends. Protected is like private, but child classes may use the members too. In a class the default is private, in a struct it is public. The check happens at compile time.

**Follow-ups:**
- Can one object read the private data of another object of the same class? (Yes. Access is per class.)
- What is Java's default? (Package access: visible inside the same package.)

### Q: What is a friend function, and does it break encapsulation?
**Mode:** no-ai

It is a function outside the class that may use its private and protected members, because the class declared it with `friend`. The class decides, so I see it as a small and controlled exception. The usual case is the output operator, where the left side is `cout` and the function cannot be a member of my class. Too many friends would be a sign of a bad design.

**Follow-ups:**
- Is friendship mutual or inherited? (Neither.)

### Q: An AI assistant wrote this class and says "it is fully encapsulated". Do you agree?
**Mode:** ai-pair

```cpp
class Team {
    vector<int> scores;
public:
    vector<int>& getScores() { return scores; }
    int total() { int s = 0; for (int x : scores) s += x; return s; }
};
```

No. `getScores()` returns a reference to the private vector, so outside code can write `t.getScores().clear()` and the class never notices. I would return `const vector<int>&`, make both functions `const`, and add a function such as `addScore(int)` that checks the value. I would then try the bad line again and make sure that it no longer compiles.

**Follow-ups:**
- Why is a const reference better here than a copy? (No copying of a long list, and still read only.)
- What does the reference depend on? (The Team object must live longer than the reference.)
