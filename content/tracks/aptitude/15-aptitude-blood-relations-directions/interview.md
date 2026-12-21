### Q: A man looks at a portrait and says, "Brothers and sisters I have none, but that man's father is my father's son." Who is in the portrait?
**Mode:** no-ai

Read it from the end that touches the speaker, one link at a time:

1. "my father's son": the speaker has no brothers, so the only son of his father
   is the speaker himself.
2. Replace it: "that man's father is ME".
3. So the man in the portrait is the speaker's **son**.

The usual wrong answer is "himself", which comes from stopping after step 1.
I would draw it: the speaker's father on top, the speaker below, the portrait
man below the speaker.

**Follow-ups:**
- Change it to "that man's son is my father's son". (Then the portrait man is the speaker's father.)
- Why draw it instead of reasoning in your head? (Each link is one line on the chart, so you cannot skip a generation by accident.)

### Q: An AI solved a direction question. Find and fix its mistake.
**Mode:** ai-pair

Question: Priya walks 10 m North, turns left and walks 6 m, turns left and
walks 4 m, then turns right and walks 2 m. How far is Priya from the start, and
in which direction?

The AI wrote:

```
North 10            -> (0, 10)
left = West, 6      -> (-6, 10)
left = South, 4     -> (-6, 6)
right = East, 2     -> (-4, 6)
distance = sqrt(16 + 36) = sqrt(52), about 7.2 m, North-West
```

The first three lines are right. The mistake is the last turn: the AI used
"right = East", which is only true when you face North. Priya was facing South
after the second left turn, and a right turn from South points **West**.

Fixed:
1. right = West, 2 -> (-8, 6).
2. Distance = sqrt(64 + 36) = sqrt(100) = **10 m**.
3. Direction: West part and North part -> **North-West** of the start.

The habit that prevents this: keep a "facing" column in the table and turn from
the current facing every time.

**Follow-ups:**
- In which direction is the start from Priya? (South-East.)
- How would you make this mistake impossible in code? (Store facing as a vector and rotate it: right turn (x, y) -> (y, -x), left turn (x, y) -> (-y, x).)

### Q: A robot on a grid starts at (0, 0) facing North and reads commands like F5 (forward 5), L and R. How would you compute where it ends?
**Mode:** no-ai

This is the direction-sense table written as code.

1. State: position (x, y) and facing as a unit vector, North = (0, 1).
2. L rotates the facing anticlockwise: (dx, dy) -> (-dy, dx). R rotates
   clockwise: (dx, dy) -> (dy, -dx).
3. Fn adds n x (dx, dy) to the position.
4. At the end, distance from the start is sqrt(x^2 + y^2) (straight line), or
   |x| + |y| if it can only move along the grid lines.

Example: F9, R, F4, R, F3, L, F4 gives (0, 9), (4, 9), (4, 6), (8, 6): 10 units
North-East, the same walk as the lesson's trace.

**Follow-ups:**
- What is |x| + |y| called? (Manhattan distance: the walking distance on a grid of streets.)
- How do you test it? (A square walk F1 R F1 R F1 R F1 must come back to (0, 0), facing West; one more R faces North again.)

### Q: "A * B + C - D": A is the husband of B, B is the mother of C, C is the brother of D. Is D the son of A?
**Mode:** no-ai

1. A * B: A and B are a couple, A is male.
2. B + C: B is C's mother, so A is C's father.
3. C - D: C is D's brother, so D is also a child of A and B.
4. Nothing anywhere says whether D is male or female.

So D is A's **child**, but "son" cannot be confirmed: the right answer is "cannot
be determined" (or "child" if that option is given). I would say this clearly
rather than guess from a name, because OA options are built to catch that
guess, and in real work assuming facts that were never stated is how bugs and
wrong reports happen.

**Follow-ups:**
- What one extra fact would settle it? (Any sentence that gives D's gender, like "D is the sister of E".)
- Why is "C is the brother of D" not enough? (It fixes C's gender, not D's.)
