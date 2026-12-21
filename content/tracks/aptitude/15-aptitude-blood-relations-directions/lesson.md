---
id: aptitude-blood-relations-directions
title: Blood relations and direction sense
track: aptitude
level: 1
minutes: 50
prerequisites: [aptitude-oa-strategy]
skills: [family-tree-drawing, photograph-puzzles, coded-relations, direction-turns, shortest-distance, shadow-direction]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Blood relations and direction sense are two of the most common logical
reasoning topics in Indian OAs: TCS NQT, Infosys, Wipro, Cognizant, Capgemini,
Accenture, AMCAT-style and bank-style tests usually have 1-3 questions on each,
sometimes mixed into a puzzle set. Both look like "common sense" but the
options are built from exactly the mistakes people make in their heads (a
left turn taken as West, a father's sister taken as a mother's sister). The fix
is the same for both: **draw it**. A 10-second sketch turns a confusing
sentence into a certain answer.

## Picture
![diagram](diagram.d2)

Left half: the family-tree symbols and how to read a relation sentence from its
far end. Right half: the compass, how a turn depends on the way you face, and
how a walk becomes a right triangle.

## 💡 Understand it simply

🏠 **Real-life picture.** It is a wedding in the village. At the entrance
there is a big chart of the family tree, so guests know who is who. After the
function your cousin from the city asks for the way to the temple, and you
explain the walk: "go straight towards the water tank, turn right at the
school..." Blood relations are reading that chart. Direction sense is
explaining that walk.

- family tree = the chart at the entrance: one row per generation, grandparents on top
- + (plus) = a male on the chart (man, boy, son, brother, father)
- - (minus) = a female on the chart (woman, girl, daughter, sister, mother)
- = (double line between two people) = a married couple
- vertical line = parent above, child below (one generation down)
- horizontal line = brothers and sisters on the same row (same generation)
- "my father's ..." = start at yourself on the chart and walk one line at a time
- North, East, South, West = the four roads leaving the village junction (on a map North is up, East is right)
- facing = the road you are looking down right now
- right turn = turning clockwise from the way you face; left turn = anticlockwise
- straight-line distance = cutting across the field instead of walking around its edges (Pythagoras)
- sunrise = the sun in the East, so shadows fall towards the West (evening: the opposite)

The tables to keep in your head:

```
FAMILY WORDS                                  DIRECTION AFTER A TURN
------------------------------------------    ---------------------------------------------
father's brother  = paternal uncle            facing   turn left ->   turn right ->   turn back ->
mother's brother  = maternal uncle            North    West           East            South
father's sister   = paternal aunt             East     North          South           West
uncle's/aunt's child = cousin                 South    East           West            North
brother's son     = nephew                    West     South          North           East
brother's daughter = niece
son's wife        = daughter-in-law           RIGHT TRIANGLES (straight-line distance)
wife's brother    = brother-in-law            3, 4 -> 5     6, 8 -> 10     5, 12 -> 13
sister's husband  = brother-in-law            8, 15 -> 17   9, 12 -> 15    7, 24 -> 25
father's father   = grandfather
"only son of my grandfather" = my father      SHADOWS
"only daughter of my mother" = me (if I am    morning (sun East)  -> shadow points West
 female) or my sister (if I am male)          evening (sun West)  -> shadow points East
```

🎬 **What you do, step by step.** Two short problems, one of each kind.

Part A. Pointing to a man in a photograph, Priya (a woman) says, "His father
is the only son of my mother's father." How is the man related to Priya?

```
step you take                                  what you hold after it (the chart)
---------------------------------------------  ---------------------------------------------
start at the FAR end of the sentence           "my mother's father"
round 1: Priya's mother                        Mother(-) drawn above Priya(-)
round 2: Priya's mother's father               Grandfather(+) drawn above Mother(-)
round 3: "the only son" of that grandfather    Son(+) on Mother's row: Mother's brother
                                               = Priya's maternal uncle
round 4: "his father is" that uncle            the man(+) drawn below the uncle
round 5: compare rows                          man and Priya are on the SAME row,
                                               children of a brother and a sister
round 6: nothing left in the sentence          answer: the man is Priya's COUSIN
```

Part B. Kumar leaves the hostel gate walking North. Kumar walks 9 km, turns right
and walks 4 km, turns right and walks 3 km, turns left and walks 4 km. How far
is Kumar from the gate, and in which direction?

```
step you take                     facing after it    position (East, North) after it
--------------------------------  -----------------  -------------------------------
start at the gate                 North              (0, 0)
walk 9 km                         North              (0, 9)
turn right                        East               (0, 9)
walk 4 km                         East               (4, 9)
turn right                        South              (4, 9)
walk 3 km                         South              (4, 6)
turn left                         East               (4, 6)
walk 4 km                         East               (8, 6)
no more moves                     -                  final spot (8, 6)
distance: across the field        sqrt(8^2 + 6^2) = sqrt(64 + 36) = sqrt(100) = 10 km
direction from the gate           East part + North part -> North-East
answer                            10 km, North-East of the gate
```

What if you forget that the second right turn starts from facing East, and
walk the 3 km East instead of South? Then the left turn sends you North, you
end at (7, 13), about 14.8 km away, and you pick a wrong option instead of 10 km.

## Learn

### 1. Blood relations: the words you must know

Every OA uses the same small set of English relation words. Paternal = on the
father's side, maternal = on the mother's side.

| Relation | Meaning |
|---|---|
| grandfather / grandmother | father's or mother's father / mother |
| uncle | father's or mother's brother (also an aunt's husband) |
| aunt | father's or mother's sister (also an uncle's wife) |
| cousin | child of your uncle or aunt (same generation as you) |
| nephew / niece | son / daughter of your brother or sister |
| brother-in-law | wife's or husband's brother, or sister's husband |
| sister-in-law | wife's or husband's sister, or brother's wife |
| son-in-law / daughter-in-law | daughter's husband / son's wife |
| father-in-law / mother-in-law | husband's or wife's father / mother |

### 2. Drawing the family tree

Draw every person as a name with + (male) or - (female). Use = for a couple,
a vertical line from parents to children, and put brothers and sisters on the
same row. One row = one generation.

```
     Raman(+) = Lakshmi(-)            generation 1
            |
     +------+--------+
     |               |
  Kumar(+) = Uma(-)  Meena(-)          generation 2 (Kumar and Meena are siblings)
     |
  Priya(-)                             generation 3
```

From this one picture: Meena is Priya's paternal aunt, Raman is Priya's
grandfather, Uma is Raman's daughter-in-law, and Meena is Raman's daughter.

If a person's gender is not stated, draw them with a "?" and do not guess it
from the name. Many options are built to catch that guess.

### 3. Reading a relation sentence: start from the far end

Sentences like "the son of the only daughter of my father" are read **from
the end that touches the speaker** ("my father"), one link at a time.

Worked example: pointing to a boy, Meena (a woman) says, "He is the son of the
only daughter of my father."
1. "my father": Meena's father.
2. "the only daughter of my father": Meena herself (she is a woman and he has
   only one daughter).
3. "the son of" Meena: the boy is Meena's **son**.

Worked example: Ravi (a man) says, "Anu's mother is the only daughter of my
mother."
1. "the only daughter of my mother": Ravi is a man, so this is Ravi's sister.
2. Anu's mother is Ravi's sister.
3. Ravi is Anu's mother's brother: Anu's **maternal uncle**.

Key phrases:
- "only son of my (paternal) grandfather" = my father. The word "only" means
  there is no other son, so it cannot be an uncle on that side.
- "only daughter of my mother", said by a woman = the speaker herself.
- "my father's wife" = my mother (unless the question mentions a stepmother).

### 4. Coded relations

The question invents symbols: "P + Q means P is the son of Q", and so on.
Decode one symbol at a time, left to right, and draw as you go.

Worked example: P + Q means P is the son of Q; P - Q means P is the wife of Q;
P x Q means P is the brother of Q; P / Q means P is the mother of Q. What does
M x N / O + K say about M and O?
1. M x N: M is the brother of N. Draw M(+) and N on one row.
2. N / O: N is the mother of O. N is female; draw O below N.
3. O + K: O is the son of K. O is male; K is O's other parent (N's husband).
4. M is the brother of O's mother: M is O's **maternal uncle**.

### 5. When the answer is "cannot be determined"

If no sentence fixes a person's gender, "brother or sister" type answers are
impossible to choose between. Example: "A is the father of B; B is the sister
of C." C's gender is never given, so C is A's **child**, and "son" or
"daughter" alone is not justified. OAs often include an option such as "child"
or "cannot be determined"; that is the correct choice here.

### 6. Directions: the compass and turns

On paper, North is up, South down, East right, West left. The four corners
are North-East (up-right), North-West, South-East and South-West.

A **right turn** is a quarter turn clockwise from the way you face; a **left
turn** is a quarter turn anticlockwise; **turning back** is a half turn. The
result depends on your facing (see the table in the section above). Turning
"90 degrees clockwise" is a right turn, "180 degrees" is turning back, "45
degrees" points to a corner.

Worked example: Ravi faces North, turns right, then right, then left. Which way
does Ravi face?
1. North, right -> East.
2. East, right -> South.
3. South, left -> East. Answer: **East**.

Quick check: count right turns as +1, left turns as -1. Here +1 +1 -1 = +1:
one net right turn from North = East.

### 7. Tracking position with two numbers

Keep two running totals: East (minus for West) and North (minus for South).
Write a small table, one line per move, as in the trace. Never try to hold a
four-turn walk in your head.

Worked example: Anu walks 3 km East, turns left and walks 4 km.
1. East 3: (3, 0). Facing East, left = North.
2. North 4: (3, 4).
3. Distance: sqrt(3^2 + 4^2) = **5 km**. Direction: East and North parts ->
   **North-East** of the start.

### 8. Shortest distance (Pythagoras)

If the final spot is (x, y) from the start, the straight-line distance is
sqrt(x^2 + y^2). If one of them is 0, the distance is just the other one.
Learn the common right triangles so you never need a square root by hand:
(3, 4, 5), (6, 8, 10), (5, 12, 13), (8, 15, 17), (9, 12, 15), (7, 24, 25).

### 9. "A from B" or "B from A"?

"Where is Kumar from the gate?" and "Where is the gate from Kumar?" are
opposite answers. If Kumar is North-East of the gate, the gate is South-West
of Kumar. Underline which point the question stands at.

Chained positions: "A is North of B, and B is East of C". Draw C, put B to its
right, put A above B: A is **North-East** of C.

### 10. Shadows

In the exam the sun rises exactly in the East and sets exactly in the West,
and a shadow always points away from the sun:
- morning: sun East -> shadow points **West**;
- evening: sun West -> shadow points **East**;
- noon: the sun is overhead, and OA questions avoid shadows at noon.

Worked example: one morning Kumar's shadow falls exactly to Kumar's left. Which
way is Kumar facing?
1. Morning shadow points West.
2. Kumar's left is West. Facing North, your left is West.
3. Answer: **North**.

Worked example: one evening Anu's shadow falls exactly to Anu's right. Which way
is Anu facing?
1. Evening shadow points East.
2. Anu's right is East. Facing North, your right is East.
3. Answer: **North**.

Facing the sun in the morning means facing East; with your back to the
morning sun you face West, and your shadow is in front of you.

### 11. Two OA-level problems, start to finish

**Problem A (relation).** Pointing to a girl, Kumar (a man) says, "She is the
daughter of the wife of my father's only son." How is the girl related to
Kumar?
1. Far end first: "my father's only son". Kumar is a man and his father has
   only one son, so that son is Kumar himself.
2. "the wife of" Kumar = Kumar's wife.
3. "the daughter of" Kumar's wife = Kumar's **daughter** (in OA questions a
   wife's daughter is taken as the couple's daughter unless a stepchild is
   mentioned).

**Problem B (directions with a shadow).** At 7 in the morning, Meena walks
straight towards Meena's shadow for 5 km. Meena turns right and walks 12 km, then
turns right again and walks 10 km. How far is Meena from the start, and in which
direction?
1. Morning: the sun is East, the shadow points West. Walking towards the
   shadow = walking West. Position (-5, 0), facing West.
2. Right turn from West = North. Walk 12: (-5, 12), facing North.
3. Right turn from North = East. Walk 10: (5, 12), facing East.
4. Distance: sqrt(5^2 + 12^2) = sqrt(169) = **13 km** (the 5-12-13 triangle).
5. Direction: East part (+5) and North part (+12): **North-East** of the start.

### 12. Traps examiners plant

- **Guessing gender from a name.** If the question does not say, you do not
  know. Watch for the "cannot be determined" or "child" option.
- **Paternal vs maternal.** Father's sister is not the same as mother's sister.
- **Reading a relation sentence from the front.** Start from "my ...".
- **Left/right without facing.** A right turn is East only when you face North.
- **Asked direction reversed.** "From the start" vs "from where they stand".
- **Forgetting a leg.** Count the moves in the question and the lines in your
  table: they must match.
- **Shadow side.** Morning shadow West, evening shadow East. Not the other way.

### 13. The 60-second method

Blood relations:
1. Draw the speaker first, then each link from the far end of the sentence.
2. Mark + and - only where the question states the gender.
3. Read the asked relation off the chart, in the direction asked (A to B).

Directions:
1. Make a table: facing, East total, North total. One line per move.
2. Turn using the facing table; update the totals on every walk.
3. Distance with a known right triangle; direction from the signs of the
   totals; check whether the question asks "from the start" or "from the end".

## Do it
Open the practice set: **12 questions, about 15 minutes**. The questions are in
`/lab/questions.txt`. Relation and direction-name questions are option
questions: save the letter, for example `answer 1 c`. Distances are plain
numbers without units: `answer 2 5`. Press Check to see which ones pass.

## Check yourself
Take the quiz: 10 questions on family words, photograph puzzles, coded
relations, turns, distances and shadows.

## Interview angle
In the OA these are short, draw-it questions: the sketch is your speed. In
interviews they show up as puzzles asked aloud ("A man looks at a portrait and
says: brothers and sisters I have none, but that man's father is my father's
son. Who is in the portrait?"). The interviewer listens for a calm, link-by-link
explanation and for you to say what is NOT known (gender, which side of the
family). Direction questions also come up as reasoning about maps, robot moves
on a grid or turning instructions, which is the same "facing plus position"
table you use here.
