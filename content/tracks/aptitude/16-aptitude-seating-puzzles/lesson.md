---
id: aptitude-seating-puzzles
title: Seating arrangements and puzzles
track: aptitude
level: 2
minutes: 60
prerequisites: [aptitude-blood-relations-directions]
skills: [linear-seating, facing-direction-rules, circular-seating, floor-puzzles, scheduling-grids, case-splitting]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Seating and arrangement puzzles are the "big" questions of the logical
reasoning section. TCS NQT, Infosys (known for hard puzzles), Capgemini,
Cognizant, Wipro, Accenture and AMCAT-style tests usually give one or two
puzzle sets, each with 2-5 questions built on the same arrangement. That makes
one puzzle worth several marks: solve it once and correctly, and every
question on it is free; place one person wrongly, and you lose them all.
Product companies and interviews use the same skill as constraint reasoning:
"here are some rules, find the one state that satisfies all of them" is how
schedulers, type checkers and Sudoku solvers work.

## Picture
![diagram](diagram.d2)

Draw the shape first (row, circle, building, grid), place the sure clues, split
into cases only where a clue gives two choices, and kill a case the moment it
breaks a clue.

## 💡 Understand it simply

🏠 **Real-life picture.** The class is going to a film. The class
representative has a row of seats in the cinema hall, all facing the screen,
and a chit of rules from the friends: "Kumar wants the third seat", "Priya
wants to be two seats right of Kumar", "Anu wants an end seat"... The
representative writes six dashes on paper, fills in the rules that are
certain, pencils in the "maybe"s, and rubs out any pencil plan that breaks a
rule. When only one plan survives, that is the seating.

- arrangement = the final seating plan, one person per seat
- clue = one rule from the chit
- sure clue = a rule that pins a person to one seat ("Kumar sits third from the left")
- linked clue = a rule about someone already placed ("Priya is second to the right of Kumar")
- negative clue = a rule that only forbids ("Arjun does not sit next to Kumar"): use it to rub out plans
- case = one pencil plan when a clue allows two choices (Ravi at seat 4, or Ravi at seat 6)
- dead case = a pencil plan that breaks a clue: rub it out completely
- facing = which way the people look (screen = North, the camera, the centre of a table): it decides what "left" means
- immediate left = the very next seat on that person's left
- second to the left = skip one seat, take the next one

The words and the facing rules:

```
phrase / setup                    plain meaning                           how to draw it
--------------------------------  --------------------------------------  --------------------------------------
X immediate left of Y             X in the very next seat on Y's left     X Y   (when facing North)
X second to the right of Y        skip ONE seat to Y's right, then X      Y _ X
X third to the left of Y          skip TWO seats to Y's left              X _ _ Y
X next to Y / neighbour of Y      either side, touching                   X Y  or  Y X  (two cases)
X between Y and Z                 X somewhere between them (not always    Y . X . Z
                                  touching, unless it says "exactly")
at an end / extreme end           first or last seat of the row           two cases if it does not say which
opposite (circle of 6)            3 seats away                            seat + n/2
row facing North                  their left = West = left side of paper  draw as you see it
row facing South                  their left = East = RIGHT side of paper flip: their left is your right
circle facing the centre          their left = clockwise                  left goes round with the clock
circle facing outward             their left = anticlockwise              flip of facing the centre
floors (1 = ground)               "above" = higher number                 draw boxes stacked, top floor on top
"immediately above"               exactly one floor higher                touching boxes
```

🎬 **What you do, step by step.** Six friends, Ravi, Anu, Kumar, Priya, Meena
and Arjun, sit in a row of seats 1-6, all facing North (seat 1 is the left
end). Clues: (1) Kumar sits third from the left end. (2) Priya sits second to
the right of Kumar. (3) Anu sits at one of the ends. (4) Ravi sits next to
Priya. (5) Arjun does not sit next to Kumar. (6) Anu does not sit next to
Meena. Who sits second to the left of Ravi?

```
step you take                                    seats 1 2 3 4 5 6 after it
-----------------------------------------------  ------------------------------------------
draw six dashes, facing North                    _   _   _   _   _   _
clue 1 (sure): Kumar third from the left         _   _   K   _   _   _
clue 2 (linked): Priya second right of Kumar     _   _   K   _   P   _      (skip seat 4)
clue 4: Ravi next to Priya -> 2 choices          split into Case A (Ravi 4) and Case B (Ravi 6)
--- Case B ---
  Ravi in seat 6                                 _   _   K   _   P   R
  clue 3: Anu at an end -> only seat 1 free      A   _   K   _   P   R
  clue 5: Arjun not next to Kumar                free seats 2 and 4, BOTH touch Kumar
  Arjun has no seat                              Case B is DEAD, rub it out
--- Case A ---
  Ravi in seat 4                                 _   _   K   R   P   _
  clue 5: Arjun not in 2 or 4                    Arjun can be seat 1 or seat 6
  clue 3: Anu at an end                          Anu can be seat 1 or seat 6
  Anu and Arjun share seats 1 and 6              Meena takes the last free seat: 2
                                                 ?   M   K   R   P   ?
  clue 6: Anu not next to Meena                  Anu cannot be seat 1 (touches Meena) -> Anu 6
  Arjun takes seat 1                             Ar  M   K   R   P   A
check every clue once                            1 K=3 yes, 2 P=5 yes, 3 A end yes, 4 R next to P yes,
                                                 5 Ar not next to K yes, 6 A not next to M yes
answer: second to the left of Ravi (seat 4)      skip seat 3, take seat 2 -> MEENA
```

What if you read "second to the right of Kumar" as the very next seat? You put
Priya in seat 4, Ravi ends up in seat 5 next to Priya, and every answer that
follows (including "Meena") comes out wrong.

## Learn

### 1. The kinds of puzzles

1. **Linear**: people in a row, all facing North, all facing South, or some
   each way.
2. **Circular**: people around a round or square table, facing the centre,
   facing outward, or mixed.
3. **Floor / box**: people or boxes stacked one above the other (floor 1 is the
   ground floor unless the question says otherwise).
4. **Scheduling**: people matched to days, times or slots, often with a second
   attribute (company, subject, colour).

All four are solved with the same loop: draw, place sure clues, place linked
clues, split cases, kill dead cases, check every clue.

### 2. Reading the position words exactly

- "Immediate left/right" = touching. "Second to the left" = one seat in
  between. "Third to the left" = two seats in between.
- "Next to" or "neighbour" = touching, but either side: that is two cases.
- "Between X and Y" = somewhere between, not necessarily touching. "Exactly
  between" or "sits between X and Y" in a tight row usually means touching
  both; if unsure, try both readings and see which gives one arrangement.
- "To the left of" (without "immediate") = anywhere on that side.
- "At an end" = one of two seats: two cases.

### 3. Draw first, always

- Row: numbered dashes `_ _ _ _ _`, seat 1 on your left. Write the facing
  (N or S) above it.
- Circle: a circle with seat numbers going clockwise, like a clock. Fix the
  first sure person at the top: in a circle only the relative positions matter.
- Floors: stacked boxes, floor 1 at the bottom.
- Schedule: a grid, rows = days, columns = attributes. Put a tick for "yes"
  and a cross for "no".

### 4. Which clue to use when

1. **Sure clues** first (a fixed seat, an end with only one possibility, "the
   middle seat").
2. **Linked clues** about people already placed.
3. **Two-choice clues**: split into cases, write each case as its own row of
   dashes.
4. **Negative clues** last: they kill cases.
5. Re-read every clue against the final arrangement. This takes 15 seconds and
   saves the whole set.

### 5. Linear row facing North (worked)

Gopi, Hari, Indu, Jaya and Kavin sit in a row facing North. Indu sits in the
middle. Gopi sits second to the left of Indu. Kavin is not next to Indu. Hari
sits somewhere to the right of Jaya.
1. Seats 1-5. Middle = seat 3: Indu.
2. Second to the left of seat 3 = seat 1: Gopi.
3. Kavin not next to Indu: not seats 2 or 4. Free seats are 2, 4, 5: Kavin 5.
4. Seats 2 and 4 left for Hari and Jaya, Hari to the right of Jaya: Jaya 2,
   Hari 4.
5. Row: **Gopi, Jaya, Indu, Hari, Kavin**. Every clue checks out.

### 6. Row facing South: the flip

When people face South (towards you, like a photo taken from the front), their
left hand is on YOUR right. Safest method: number the seats in **their** own
left-to-right order and solve normally. Only at the end translate: their
leftmost seat is the East end, their rightmost seat is the West end.

Worked example: Ravi, Anu, Kumar and Priya sit in a row facing South. Anu sits
at the extreme right end. Kumar sits immediately to the left of Anu. Ravi does
not sit at an end. Who sits at the East end?
1. In their own order (left to right), seats 1-4: Anu at the right end = 4.
2. Kumar immediately left of Anu = 3.
3. Ravi not at an end: seat 2. Priya: seat 1.
4. Their order left to right: Priya, Ravi, Kumar, Anu.
5. Facing South, their left is East. So the East end is **Priya** (and the
   West end is Anu).

The trap option is "Anu", which you get by treating their right as East.

### 7. Circle facing the centre

Fix one person at the top. Facing the centre, a person's **left is clockwise**
and **right is anticlockwise**. (Imagine sitting at the bottom of the table
looking up: your left hand points to the West side, which is where a clock's
hand goes after 6 o'clock.)

Worked example: Gopi, Hari, Indu, Jaya and Kavin sit around a round table,
facing the centre. Hari is to the immediate left of Gopi. Indu is second to the
right of Gopi. Jaya is not next to Hari.
1. Seats 0-4 clockwise, Gopi at 0.
2. Immediate left of Gopi = clockwise: Hari at 1.
3. Second to the right of Gopi = 2 seats anticlockwise: 0 - 2 = seat 3 (in a
   circle of 5, seat -2 is seat 3): Indu.
4. Seats 2 and 4 left. Jaya not next to Hari (seat 1), so Jaya is not seat 2:
   Jaya 4, Kavin 2.
5. Clockwise from Gopi: **Gopi, Hari, Kavin, Indu, Jaya**.

Opposite seats exist only in circles with an even number of people: seat + n/2.

### 8. Circle facing outward, and mixed facing

Facing outward flips the rule: **left is anticlockwise, right is clockwise**.
In mixed puzzles ("A, C, E face the centre; B, D face outward") apply each
person's own rule: write a small arrow or "in"/"out" next to every name and
check the rule every time you move from that person.

Worked example (mixed): Ravi, Anu, Kumar and Priya sit around a round table.
Ravi and Kumar face the centre; Anu and Priya face outward. Anu sits to the
immediate right of Ravi. Kumar sits opposite Ravi.
1. Seats 0-3 clockwise, Ravi at 0.
2. Ravi faces the centre, so Ravi's right is anticlockwise: Anu is seat 3.
3. Opposite Ravi (4 people, 2 seats away): Kumar is seat 2. Priya takes seat 1.
4. Who is to the immediate right of Anu? Anu faces OUTWARD, so Anu's right is
   clockwise: from seat 3 clockwise is seat 0 = **Ravi**.
5. Who is to the immediate left of Kumar? Kumar faces the centre, so Kumar's left
   is clockwise: from seat 2 to seat 3 = **Anu**.

### 9. Floor puzzles

Floors are a column of boxes. "Above" means any higher floor; "immediately
above" means the next floor up. Number from the ground floor = 1 unless told
otherwise.

Worked example: Ravi, Anu, Priya and Meena live on floors 1-4, one each. Anu
lives on an even-numbered floor. Meena lives immediately above Ravi. Anu lives
immediately above Priya. Ravi does not live on floor 1.
1. Ravi is on 2 or 3 (not 1, and Meena must fit above Ravi).
2. Case Ravi 2: Meena 3. Floors 1 and 4 are left, but Anu and Priya must be
   next to each other: impossible. Dead.
3. Case Ravi 3: Meena 4. Floors 1 and 2: Priya 1, Anu 2 (even, yes).
4. Building from floor 1: **Priya, Anu, Ravi, Meena**.

### 10. Scheduling with a grid

Four interviews happen Monday to Thursday, one per day: Ravi, Anu, Kumar and
Priya, each with a different company: TCS, Infosys, Wipro, Zoho. Kumar is on
Wednesday. Ravi is on Monday. Priya is with TCS and not on Monday. Anu is with
Infosys. The Zoho interview is the day after Anu's.
1. Days: Ravi Monday, Kumar Wednesday. Anu and Priya share Tuesday and
   Thursday.
2. Zoho is the day after Anu. If Anu were Thursday there is no day after: so
   Anu Tuesday, Priya Thursday, and Zoho is Wednesday = Kumar.
3. Companies: Anu Infosys, Priya TCS, Kumar Zoho, so Ravi Wipro.
4. Grid: **Mon Ravi-Wipro, Tue Anu-Infosys, Wed Kumar-Zoho, Thu Priya-TCS**.

### 11. The questions that follow a puzzle

- "Who sits second to the right of X?" Use the facing rule again.
- "How many people sit between X and Y?" Count seats strictly between.
- "Which of these is true?" Check each statement against the final drawing.
- "Four of these pairs are alike in some way; find the odd one": check what
  makes the four alike, usually the same distance apart or the same side.
- "If X and Y swap seats, who is next to Z?" Copy the drawing, swap, read.

### 12. Traps examiners plant

- **Skipping the check.** One misplaced person spoils every question.
- **"Second to the right" as "next to the right".**
- **Facing South drawn as North.** Their right is your left.
- **Circle rules reversed.** Facing the centre: left = clockwise.
- **"Between" read as "touching".**
- **Two cases, one kept.** "Next to" and "at an end" always need both cases
  until a clue kills one.
- **Floor 1 vs floor 0.** Read how the floors are numbered.

### 13. The 60-second method (before you start a puzzle)

1. Read all clues once and draw the shape with its facing (N, S, in, out).
2. Mark sure clues with a star, two-choice clues with a "2", negative clues
   with a "x".
3. Place stars, then linked clues; split on the first "2" clue.
4. Kill cases with the "x" clues; keep going until one arrangement is left.
5. Check every clue once against the final drawing, then answer all the
   questions on the set from the same drawing.

A full 5-6 person puzzle usually takes 3-5 minutes; that is fine, because it
usually pays 3-5 marks.

## Do it
Open the practice set: **12 questions on 6 puzzles, about 20 minutes**. The
questions are in `/lab/questions.txt`; each question repeats its puzzle. Name
questions are option questions: save the letter, for example `answer 1 a`.
Number questions take the number: `answer 2 2`. Press Check to see which ones
pass.

## Check yourself
Take the quiz: 10 questions on the position words, the facing rules, circles,
floors and the solving order.

## Interview angle
In the OA, puzzles are where time goes, so the 60-second set-up and the final
check matter more than raw speed. In interviews, a small arrangement puzzle may
be asked aloud ("three people, three houses, three pets..."); the interviewer
wants to hear you state the cases and eliminate them out loud, not jump to an
answer. In technical rounds, the same idea is backtracking: try a choice, check
the constraints, undo when one breaks. Being able to say "this is a constraint
problem; I would brute-force all n! orders when n is small, or backtrack and
prune when it is large" connects the aptitude puzzle to real engineering.
