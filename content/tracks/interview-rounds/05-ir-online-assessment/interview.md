### Q: Walk me through how you split 90 minutes in a two-problem OA.
**Mode:** no-ai

Minutes 0-5: read both problems fully and write the largest n and the target
complexity next to each, plus the edge cases I can see. Then the easier one,
with a deadline (about minute 30-45): code, run the samples, add my own edge
tests, submit. Then problem 2: brute force first and submit it as soon as the
samples pass, so the small tests are banked; then the fast version in a new
file, tested before I resubmit. I keep the last 5-10 minutes for re-reading
the statements and the edge-case list. I decide the switch time at minute 5,
not when I am already stuck.

**Follow-ups:**
- What do you do if problem 1 is still failing one test at your switch time?
- Does the order change if the platform counts your last submission, not your best?

### Q: The constraints say n <= 2 * 10^5 and values up to 10^9. What do these two numbers tell you before you write code?
**Mode:** no-ai

n tells me the time budget: an every-pair loop is about 4 * 10^10 steps,
hundreds of seconds, so I need O(n log n) or O(n): sorting, a hash map, two
pointers, a sliding window, or binary search. The values tell me the types:
a sum of 2 * 10^5 values up to 10^9 reaches 2 * 10^14, and a count of pairs
reaches about 2 * 10^10, both past the int limit of about 2.1 * 10^9, so I use
long long. Values up to 10^9 also mean I cannot use them as array indexes;
I need a hash map or sorting.

**Follow-ups:**
- What changes if n is at most 20?
- How do you test overflow before you submit?

### Q: Your submission passes 7 of 10 hidden tests. You cannot see them. How do you find what is failing?
**Mode:** no-ai

I look at the verdict per test first: TLE points at complexity on the big
tests; Wrong Answer at logic or overflow; Runtime Error at indexes, recursion
depth or division by zero. Then I build tiny inputs for the classic edges:
n = 1, all values equal, no valid answer, the maximum values, the boundaries
of the value range (0, the last minute of the day), and a case where a tie
matters. I run each against what I compute by hand. If I have a brute force,
I compare the two on many small random inputs, which finds most logic bugs
in a few minutes.

**Follow-ups:**
- How would you write a small random tester in the time an OA gives you?
- Why is "staring at the code" a bad debugging plan under a clock?

### Q: Is it okay to submit a brute-force solution in an OA?
**Mode:** no-ai

Yes, and usually it is the right move. OAs give marks per hidden test, and a
correct slow solution passes the small ones, often 40-60% of the problem.
Submitting it takes a minute and protects those marks if the fast version
never works. I keep the brute force in its own file, then work on the fast
one. On a platform where only the last submission counts, I only resubmit
when the new version passes the samples and my edge tests. The brute force
also helps later: it is a checker for the fast solution on small inputs.

**Follow-ups:**
- When would you NOT bother with a brute force?
- How do you use the brute force to test the fast solution?

### Q: You practise OAs with an AI assistant. How do you make sure it helps you for the real, No-AI test?
**Mode:** ai-pair

I use AI-pair only after a timed No-AI attempt on the same problem, because
real OAs are proctored and No-AI (TCS NQT is in-centre). In the AI-pair pass
I keep the plan mine: I state the constraints and my target complexity, then
ask small things. "Give me 5 edge-case inputs for these constraints", "is my
O(n log n) claim right for this loop?", "why does this input give the wrong
answer?". I run everything it suggests and check it against my brute force.
If it hands me a full solution, I close it and rewrite it from memory the
next day without help. The score that counts for me is the No-AI one.

**Follow-ups:**
- The assistant says your solution is O(n). You think it is O(n log n). How do you settle it?
- What would you never ask the assistant during practice, and why?
