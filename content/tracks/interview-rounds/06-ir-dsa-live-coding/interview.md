### Q: Find the longest stretch of consecutive deliveries in which no rider id repeats. Talk me through it.
**Mode:** no-ai

Clarify first: n up to 10^5, ids up to 10^9 (so a hash map, not an array),
consecutive means contiguous. Examples: 4 2 4 1 2 3 1 4 -> 4; 7 7 7 -> 1. Brute
force: from every start, extend until a repeat: O(n^2), 10^10 at the limit,
too slow. Better: a sliding window with a map from id to the last index I saw
it. For each i, if id x was last seen at an index inside the window, move the
left edge to that index + 1, never backwards; then update the map and the best
length. Each element enters and leaves the window once: O(n) time, O(n)
space. Tests: one element, all equal, all different, and a repeat whose last
position is already left of the window (3 1 2 1 3 4 -> 4).

**Follow-ups:**
- Why must left never move backwards? Give an input where that bug gives the wrong answer.
- Return the start of the first longest stretch too. What changes?
- What if at most one repeat is allowed inside the window?

### Q: You are 15 minutes in and you still don't see the optimal solution. What do you do?
**Mode:** no-ai

Say it, and offer a plan: "I have an O(n^2) solution I'm sure about. I can
code it now and improve it after, or spend two more minutes on the better
idea. Which do you prefer?" Meanwhile I keep thinking out loud about what the
brute force repeats (that is usually where the better idea is: something to
remember, sort, or binary-search). If the interviewer nudges me, I use the
hint quickly and say how it changes the plan. A hint costs points on that
dimension, but code plus tests plus a clear head can still pass; silence
until minute 45 cannot.

**Follow-ups:**
- How do you avoid sounding like you are asking for the answer?
- What do you do if the hint does not make sense to you?

### Q: How do you dry-run your code in an interview?
**Mode:** no-ai

On a small example that exercises the tricky part, I trace the actual code,
line by line, and keep the state visible: one row per loop round with the
variables (index, the element, what the map holds, the pointers, the answer
so far). I read what each line does, not what I meant it to do. I include the
round where the loop stops, because off-by-one bugs live there. Then I run the
edge cases the same way: empty or one element, all equal, the boundary values.

**Follow-ups:**
- Which example would you pick to dry-run a sliding window, and why?
- You find a bug during the dry run. What do you say?

### Q: Explain the time and space complexity of your solution, and what could make it slower in practice.
**Mode:** no-ai

For a hash-map sliding window: O(n) time on average, since each element is
inserted and looked up once and the left edge only moves forward; O(n) space
in the worst case (all ids different). In practice, unordered_map lookups can
degrade with bad hashing or many collisions, and allocation is slow, so I
reserve the map's size up front. If ids are small (say up to 10^6) an array of
last positions is faster and avoids hashing entirely.

**Follow-ups:**
- What is the worst case of unordered_map, and when does it happen?
- Would std::map change the complexity? To what?

### Q: In practice you use an AI assistant for DSA. How do you make sure that practice transfers to a No-AI live round?
**Mode:** ai-pair

I do the problem No-AI first with a timer and the full script out loud. Only
then I open AI-pair, and I use it like a reviewer, not a solver: "here is my
dry-run table, find the round where it goes wrong", "give me three edge cases
for these constraints", "is my O(n) claim right?". I run every suggestion and
check it against my brute force. If the assistant shows me a better idea, I
close it and re-solve the problem from scratch the next day, out loud, without
help. The skill that counts is the one the interviewer sees in a room with no
assistant.

**Follow-ups:**
- The assistant's solution passes your tests but you can't explain one line. What do you do?
- Name something you would never ask the assistant during practice.
