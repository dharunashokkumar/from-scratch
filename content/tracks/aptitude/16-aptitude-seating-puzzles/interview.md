### Q: Solve this aloud. Ravi, Anu and Kumar live in hostel blocks A, B and C (one each) and each likes a different language: Go, C++ or Python. Kumar lives in block A. The Go programmer lives in block C. Ravi does not live in block C. Kumar does not like C++. Who likes what?
**Mode:** no-ai

Think in a small grid (people x block x language) and say each step:

1. Sure clue: Kumar is in block A.
2. Ravi is not in C, and A is taken, so Ravi is in B. Anu gets C.
3. The Go programmer lives in C, so Anu likes Go.
4. Kumar does not like C++, and Go is taken, so Kumar likes Python.
5. Ravi gets the last language: C++.
6. Check every clue: Kumar A (yes), Go in C (Anu, yes), Ravi not in C (B,
   yes), Kumar not C++ (Python, yes).

Answer: **Kumar A-Python, Ravi B-C++, Anu C-Go**. Every clue was used and
exactly one arrangement is left.

**Follow-ups:**
- What if the clue "Kumar does not like C++" were missing? (Kumar and Ravi could swap C++ and Python: two answers, so the puzzle would not have a unique solution.)
- How would you know you have enough clues? (After placing, if any cell still has two options with no clue left to decide it, the puzzle is under-specified.)

### Q: An AI solved a South-facing row puzzle. Check its answer.
**Mode:** ai-pair

Puzzle: Gopi, Hari, Indu, Jaya and Kavin sit in a row facing South. Hari is at
the extreme left end. Jaya is second to the right of Hari. Indu is immediately
to the right of Jaya. Kavin is not at an end. Who sits at the West end?

The AI wrote:

```
Seats 1-5 from left to right:
Hari 1, Jaya 3, Indu 4, Kavin 2 (not an end), Gopi 5
Row: Hari, Kavin, Jaya, Indu, Gopi
Left end is West, so the West end is Hari.
```

The placement is right: in the people's own left-to-right order the row is
Hari, Kavin, Jaya, Indu, Gopi. The mistake is the last line: "left end is West"
is only true when people face North. These people face South, so their left
hand points **East**. Hari, at their left end, is at the East end; the West end
is their right end: **Gopi**.

Check: stand facing South in your mind. Your right hand points West. The person
at your right end is Gopi.

**Follow-ups:**
- Who is second to the left of Indu? (Their own left: skip Jaya, then Kavin.)
- How do you avoid this in an exam? (Solve in the people's own left-right order, and convert to East/West only when the question asks, with the rule "facing South: left = East".)

### Q: How would you write a program that solves a seating puzzle like these?
**Mode:** no-ai

1. Represent an arrangement as a list: the index is the seat, the value is the
   person.
2. Write each clue as a small function that takes an arrangement and returns
   true or false ("Kumar is third from the left" -> `seat_of("Kumar") == 2`).
3. Brute force: try every permutation and keep the ones where all clues are
   true. For 6 people that is 6! = 720 arrangements, instant. For 10 people it
   is about 3.6 million, still fine.
4. For bigger puzzles, backtracking: place one person at a time and check only
   the clues that can already be decided; undo as soon as one fails. This
   prunes huge parts of the search, the same way a dead case is rubbed out on
   paper.
5. Assert that exactly one arrangement survives. Zero means the clues
   contradict each other; more than one means a clue is missing.

**Follow-ups:**
- How do you handle a circular table? (Fix one person in seat 0 to remove rotations: (n-1)! arrangements.)
- Where does this show up in real systems? (Timetable and shift scheduling, dependency resolution in package managers, register allocation; often solved with SAT or constraint solvers.)

### Q: In a timed OA you see a puzzle set with 5 questions. How do you decide whether to do it now or later?
**Mode:** no-ai

1. Read the clues once (30-40 seconds) and count the sure clues. Two or more
   sure clues usually means it will fall out quickly: do it now.
2. If there are many people with no sure clue and many negative clues, it is a
   heavy one. Do the quick single questions first and come back.
3. Once started, finish it: the drawing is the investment, and all 5 questions
   come from it. Stopping halfway wastes the time spent.
4. After solving, check every clue once before answering any question.
5. If two cases are still alive and a question's answer is the same in both,
   answer it; you do not always need the full arrangement.

**Follow-ups:**
- What do you do if you find the clues give two arrangements? (Answer the questions that are the same in both cases; for the others, re-read the clues once for a misread word like "immediate".)
- Why are puzzles high value? (One solved arrangement answers several questions.)
