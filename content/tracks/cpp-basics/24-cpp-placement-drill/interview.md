# Interview: The talk after the test

### Q: Walk me through a problem that you solved in the test.
**Mode:** no-ai

I use four short parts. What was asked, in one sentence. My first idea and why it was too slow or wrong. The final idea and its cost. One edge case that I had to handle.

Example: "I had to find the largest sum of neighbours. First I tried all start and end places: two loops, order n squared. Then I saw that a negative sum before a place never helps, so I start new there. That is one loop. The special case was a list with only negative numbers: there the answer is the largest single one."

**Follow-ups:**
- What would you do better today? (Have one honest point ready, for example "I would test the empty list earlier".)

### Q: What does this print, and why?
**Mode:** no-ai

```cpp
int i = 5;
while (i-- > 0) {
    if (i % 2) continue;
    cout << i << " ";
}
cout << i;
```

It prints `4 2 0 -1`. `i--` compares the old value and then lowers `i`. So inside the body, `i` is 4, 3, 2, 1, 0. The odd ones are skipped. At the last check, 0 > 0 is false, but `i` is lowered once more, to -1.

**Follow-ups:**
- What changes with `--i > 0`? (The value is lowered first, so the body sees 4, 3, 2, 1, and the end is 0. It prints `4 2 0`, where the last 0 comes from the final line.)

### Q: Swap two numbers without a third variable. Would you use it?
**Mode:** no-ai

```cpp
a = a + b;
b = a - b;
a = a - b;
```

With a = 3 and b = 8: a is 11, then b is 3, then a is 8. It works, but `a + b` can be too large for an `int`. In real code I write `swap(a, b);` from the library: it is clear, and safe for every type.

**Follow-ups:**
- Is there another trick? (Yes, with XOR: `a ^= b; b ^= a; a ^= b;`. It has no overflow, but it gives 0 if both names mean the same variable.)

### Q: In this round you may use an AI assistant. How do you show your own skill?
**Mode:** ai-pair

I lead, and the assistant helps. I say the plan first: input, example, method and cost. Then I let it write a part that I have described exactly, for example "a function that merges two sorted vectors, also if one of them is empty".

I read the result line by line and say what I check: the borders of the loops, the types, the copies. I run my own edge cases, and I tell the interviewer when I find a mistake. A typical one is a loop with `i <= v.size()`.

What I do not do: paste the whole task, copy the answer and hope. The next question is always "why does this line exist?", and I must have the answer.

**Follow-ups:**
- What if AI is not allowed? (Then I do not use it, also if nobody would notice. If they find out, it is the end of the process.)
