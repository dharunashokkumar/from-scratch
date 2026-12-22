# Interview: if and else

### Q: What is the difference between = and ==?
**Mode:** no-ai

`=` is assignment: it stores the right value in the left variable. `==` is a comparison: it gives `true` or `false` and changes nothing.

In `if (x = 5)` the variable gets 5, and the value 5 counts as true, so the block always runs. The compiler accepts it and only gives a warning with `-Wall`. Some people write `if (5 == x)`, because the typing mistake `5 = x` is then a real error.

**Follow-ups:**
- What does `if (x = 0)` do? (It sets `x` to 0 and never runs the block, because 0 counts as false.)
- Which numbers count as true? (All except 0, also negative ones.)

### Q: Find the largest of three numbers. Explain your way.
**Mode:** no-ai

```cpp
int best = a;
if (b > best) best = b;
if (c > best) best = c;
```

I keep the best value so far. It starts with the first number, then each other number may replace it. This needs only two comparisons, and it grows easily to more numbers. The version with nested conditions, such as `if (a > b) { if (a > c) ...`, is longer, and equal numbers often break it.

**Follow-ups:**
- What happens with equal numbers, such as 5 5 5? (`best` stays 5, which is right.)
- Is there a ready tool? (Yes: `std::max({a, b, c})` from the header `algorithm`.)

### Q: When do you use else if, and when separate ifs?
**Mode:** no-ai

`else if` when the cases exclude each other: one student has one grade. After the first match the rest is skipped. Separate `if`s when several things can be true at once, for example two discounts that can be added.

A mix-up is easy to see in tests: with separate `if`s, the mark 95 prints several grades.

**Follow-ups:**
- What is the "dangling else"? (Without braces, an `else` belongs to the nearest `if` above it, even if the spaces suggest another one. Braces make it clear.)

### Q: An assistant wrote this grading code. It compiles. Which marks get a wrong grade?
**Mode:** ai-pair

```cpp
if (marks > 90) cout << "A";
else if (marks > 75) cout << "B";
else if (marks > 40) cout << "C";
else cout << "F";
```

The rule for this task is: 90 or more is A, 75 or more is B, 40 or more is C. So the borders are wrong: 90 gets B, 75 gets C and 40 fails. All other marks are right, so a quick test with 95, 80 and 20 looks fine.

Fix: use `>=` in all three lines. Then I test each border and its neighbour: 39, 40, 74, 75, 89, 90. I also ask what should happen with -5 or 150, because the code gives them F and A.

**Follow-ups:**
- What do you tell the assistant next time? (Give the rule with clear words such as "90 and above", and ask for tests at the borders.)
