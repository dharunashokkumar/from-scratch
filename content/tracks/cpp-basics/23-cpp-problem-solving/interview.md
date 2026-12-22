# Interview: Solving a problem aloud

### Q: You get a problem that you have never seen. How do you start?
**Mode:** no-ai

I say what I do at each step:

1. I repeat the task in my own words and ask about the input: size, empty cases, negative values, equal values.
2. I solve a small example by hand.
3. I name the simplest method and its cost, for example "two loops, order n squared".
4. I ask if that is fast enough for the limits, and I look for something better.
5. I write the code in small parts and explain them.
6. I test it with my example and with two edge cases.

**Follow-ups:**
- What if you know the problem already? (I say so. It is honest, and I can still show that I understand it.)

### Q: What is time complexity? Explain it to a beginner.
**Mode:** no-ai

It tells how the number of steps grows when the input grows. If I look for a name in an unsorted list, I may have to look at every entry: twice the names, twice the work. That is O(n). If I compare each name with each other name, twice the names means four times the work: O(n²). In a sorted list I can halve the rest each time. A million names then need only about 20 looks: O(log n).

**Follow-ups:**
- Why do we ignore constants, such as 2n? (We care about growth. For large n, the shape decides more than the factor.)
- What does sorting cost? (About n log n with the library `sort`.)

### Q: Find the first number in a list that appears only once.
**Mode:** no-ai

Simple way: for each number, go through the whole list and count it. If the count is 1, stop. That is O(n²) and needs no extra memory.

Better: first count all numbers, in a counting array if the values are small, or in a map. Then go through the list a second time and take the first one with the count 1. That is about O(n).

For 4 5 4 7 5: 4 twice, 5 twice, 7 once, so the answer is 7. Edge cases: no such number, and a list with one element.

**Follow-ups:**
- Why a second walk through the list and not through the counts? (We want the first one in the order of the input.)

### Q: You may use an AI assistant in this round. The task: "Merge the bookings that overlap." How do you work?
**Mode:** ai-pair

I do steps 1 to 3 myself. I ask: do 1-3 and 3-5 overlap? Is the input sorted? I solve 1-3, 2-6, 8-10 by hand: the result is 1-6, 8-10. My plan: sort by start time, then join each booking with the last one if it starts before the last one ends.

Then I ask the assistant for exactly this plan in C++, not for "a solution". I read the code against my steps. I check the typical mistake: when joining, the end must be the larger of both ends, because 1-10 can contain 2-3.

At last I run my own tests: empty list, one booking, one inside another, and touching ones.

**Follow-ups:**
- Why not simply paste the task? (The result could answer the open questions in a way that nobody asked for, and I would not notice it.)
