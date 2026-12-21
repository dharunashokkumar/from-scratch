---
id: aptitude-permutations-combinations
title: Permutations and combinations
track: aptitude
level: 2
minutes: 55
prerequisites: [aptitude-number-system]
skills: [counting-principle, factorial, npr-arrangements, ncr-selections, repeated-letters, restricted-arrangements, circular-arrangements, at-least-one-selections, distribution-stars-bars]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Counting questions ("in how many ways...") show up in almost every campus OA:
TCS NQT numerical ability, Infosys and Wipro quant sections, Accenture and
Capgemini cognitive rounds, AMCAT and eLitmus. Usually you get 1-3 counting
questions, and probability questions (the next lesson) are built on top of
them, so this lesson pays twice. Product companies also ask counting in
disguise: "how many substrings does a string of length n have?" or "how many
pairs must this loop compare?" is the same nC2 you learn here. Each question
gets about a minute, so you need to recognise the type fast, not derive it.

## Picture
![diagram](diagram.d2)

The whole topic is one question asked first: **does the order matter?** Yes
means you are arranging (permutation). No means you are choosing
(combination). Every other rule is a small change on top of one of those two.

## 💡 Understand it simply

🏠 **Real-life picture.** Kumar is organising the hostel cricket match. First
Kumar **picks** who plays (a group: order does not matter). Then Kumar **writes the
batting order** (a list: order matters, opener and number 11 are different
jobs). Everything in this topic is one of those two jobs, or both one after the
other.

- counting = finding how many different ways something can be done, without writing every way down
- AND rule = Kumar does job 1 and then job 2 (pick a bat AND a ball): multiply the counts
- OR rule = Kumar does job 1 or job 2, only one of them (travel by bus OR by train): add the counts
- n! (n factorial) = every possible batting order for all n players: n x (n-1) x ... x 1
- nPr (permutation) = batting order for only the first r spots, filled from n players (order matters)
- nCr (combination) = picking r players out of n for the squad (order does not matter)
- identical items = two players in the same jersey with no names: swapping them changes nothing you can see, so divide it out
- bundle = players who must stand together are tied with a rope and moved as one person
- circle = players sitting around the mess table: there is no "first seat", so fix one person and arrange the rest
- at least one = all ways minus the ways with none

The shortcuts, all in one place:

```
rule / case           plain meaning                        formula               example
--------------------  -----------------------------------  --------------------  ------------------------------
AND rule              do this, then that                   multiply              4 snacks x 3 drinks = 12
OR rule               do this, or that (only one)          add                   3 buses + 2 trains = 5
n!                    line up ALL n things                 n x (n-1) x ... x 1   5! = 120
nPr                   line up r out of n (order matters)   n! / (n-r)!           7P3 = 7 x 6 x 5 = 210
nCr                   pick r out of n (no order)           n! / (r! (n-r)!)      8C3 = 336 / 6 = 56
repeated items        n items, p alike, q alike            n! / (p! q!)          LEVEL = 120 / (2 x 2) = 30
always together       tie them into one bundle             (units)! x (inside)!  ORANGE vowels = 4! x 3! = 144
not all together      total minus together                 n! - together         ORANGE = 720 - 144 = 576
no two together       place others, drop them in gaps      others! x gapsPk      4B 3G = 24 x 5P3 = 1440
round table           no first seat                        (n-1)!                6 people = 5! = 120
garland / necklace    circle that can be flipped over      (n-1)! / 2            6 flowers = 120 / 2 = 60
at least one          all minus none                       total - none          2^6 - 1 = 63 non-empty picks
identical to people   stars and bars (each >= 1)           (n-1)C(r-1)           6 sweets, 3 kids = 5C2 = 10
handshakes / lines    every pair once                      nC2                   10 people = 45
diagonals             pairs minus sides                    n(n-3) / 2            10 sides = 35
```

🎬 **What you do, step by step.** Kumar's 5 friends are Ravi, Anu, Priya,
Meena and Arjun. (a) How many ways can Kumar choose a captain AND a vice-captain?
(b) How many ways can Kumar choose a 2-person team to buy snacks?

```
step you take                                      what you hold after it
-------------------------------------------------  -------------------------------------------------
read (a): captain and vice are different jobs      order MATTERS -> arrangement (permutation)
slot 1 = captain: who can it be?                   5 choices (Ravi, Anu, Priya, Meena, Arjun)
slot 2 = vice: anyone except the captain           4 choices
AND rule: multiply the slots                       5 x 4 = 20
check by listing, one round per captain:
  round 1: captain Ravi                            Ravi-Anu, Ravi-Priya, Ravi-Meena, Ravi-Arjun      running 4
  round 2: captain Anu                             Anu-Ravi, Anu-Priya, Anu-Meena, Anu-Arjun         running 8
  round 3: captain Priya                           Priya-Ravi, Priya-Anu, Priya-Meena, Priya-Arjun   running 12
  round 4: captain Meena                           Meena-Ravi, Meena-Anu, Meena-Priya, Meena-Arjun   running 16
  round 5: captain Arjun                           Arjun-Ravi, Arjun-Anu, Arjun-Priya, Arjun-Meena   running 20
  round 6: no captain left                         listing stops; total = 20 = 5P2  (answer a)
read (b): a team of 2 has no jobs inside it        order does NOT matter -> selection (combination)
look at the 20 pairs from (a)                      Ravi-Anu and Anu-Ravi are the SAME team
how many times is each team counted?               2 times (2! orders of 2 people)
divide                                             20 / 2 = 10 = 5C2
the 10 teams, each once:                           Ravi+Anu, Ravi+Priya, Ravi+Meena, Ravi+Arjun,
                                                   Anu+Priya, Anu+Meena, Anu+Arjun,
                                                   Priya+Meena, Priya+Arjun, Meena+Arjun
count them                                         4 + 3 + 2 + 1 = 10  (answer b)
```

What if you use nPr for "choose a 2-person team"? You get 20 instead of 10,
because every team (Ravi+Anu) is counted twice, once as Ravi-Anu and once as
Anu-Ravi.

## Learn

### 1. The two rules everything is built on

**AND rule (multiply).** If one job can be done in m ways and, after it, a
second job can be done in n ways, both jobs together can be done in m x n ways.

Worked example: Anu has 3 shirts and 4 pants. How many outfits (one shirt AND
one pant)?
1. Job 1, shirt: 3 ways.
2. Job 2, pant: 4 ways, for each shirt.
3. Both jobs: 3 x 4 = **12 outfits**.

**OR rule (add).** If you do exactly one of two jobs that cannot happen
together, add the counts.

Worked example: Ravi goes from Phagwara to Jalandhar by one of 3 buses or one
of 2 trains. Ways = 3 + 2 = **5**. If Ravi also returns, and must use a
*different* vehicle on the way back: 5 ways to go AND 4 ways to come back =
**20**.

Key words: "and", "then", "both", "each" -> multiply. "Or", "either", "one of"
-> add.

### 2. Factorial: lining everyone up

n! means n x (n-1) x (n-2) x ... x 1. It counts the ways to put n different
things in a line. Learn this table, it saves time in every question:

```
0! = 1      1! = 1      2! = 2      3! = 6      4! = 24
5! = 120    6! = 720    7! = 5040   8! = 40320
```

Why is 0! = 1? There is exactly one way to arrange nothing: do nothing.

Worked example: 5 students stand in a line for a photo.
1. First place: 5 choices. Second: 4 left. Third: 3. Fourth: 2. Fifth: 1.
2. 5 x 4 x 3 x 2 x 1 = **120**.

### 3. Permutations (nPr): order matters

nPr = the number of ways to fill r places in order from n different things =
n x (n-1) x ... (r numbers multiplied). Formula: n! / (n-r)!.

**Slow safe method: draw the slots.** Write one dash per place and put the
number of choices on each dash, filling the most restricted place first.

Worked example 1: how many 3-digit numbers from 1-7, no repeats?
1. Slots: _ _ _ (hundreds, tens, units).
2. 7, 6, 5 choices.
3. 7 x 6 x 5 = **210** = 7P3.

Worked example 2: how many 3-digit EVEN numbers from 1, 2, 3, 4, 5, no repeats?
1. The units place is restricted (must be 2 or 4): fill it first, 2 ways.
2. Hundreds: 4 digits left, 4 ways. Tens: 3 ways.
3. 2 x 4 x 3 = **24**.

Worked example 3 (repetition allowed): how many 4-digit PINs from 0-9?
1. Every slot has all 10 digits, because repeats are fine.
2. 10 x 10 x 10 x 10 = **10000**. With repetition there is no nPr, just
   choices to the power of slots.

### 4. Combinations (nCr): order does not matter

nCr = the number of ways to *choose* r things from n when the order does not
matter. Count the ordered ways (nPr) and divide by r!, the number of orders
of each group: nCr = nPr / r! = n! / (r! (n-r)!).

**Fast OA method:** write r numbers counting down from n on top, r numbers
counting down from r at the bottom, cancel, multiply.

```
8C3 = (8 x 7 x 6) / (3 x 2 x 1) = 336 / 6 = 56
10C2 = (10 x 9) / (2 x 1) = 45
```

Two facts that save time:
- nCr = nC(n-r). Choosing 8 players to play from 10 is the same as choosing the
  2 who sit out: 10C8 = 10C2 = 45.
- nC0 = nCn = 1, nC1 = n.

Worked example (mixed group): choose 2 men from 5 AND 2 women from 4.
1. Men: 5C2 = 10. Women: 4C2 = 6.
2. AND rule: 10 x 6 = **60**.

### 5. Letters with repeats (word arrangements)

If some letters are the same, swapping them makes no new word, so divide by the
factorial of each repeat count: n! / (p! q! ...).

Worked example: arrangements of BANANA.
1. 6 letters: B once, A three times, N twice.
2. 6! / (3! x 2!) = 720 / 12 = **60**.

Worked example: of those, how many start with B?
1. Fix B in front. Arrange A N A N A: 5 letters, A three times, N twice.
2. 5! / (3! x 2!) = 120 / 12 = **10**.

### 6. Restrictions: together, apart, fixed places

**Always together (bundle method).**
1. Tie the special items into one bundle.
2. Arrange the bundle with the other items: (number of units)!.
3. Arrange inside the bundle: (bundle size)!.
4. Multiply.

ORANGE, vowels O, A, E together: units = [OAE], R, N, G = 4 -> 4! = 24. Inside:
3! = 6. Total **144**.

**Not all together** = total - together. ORANGE: 720 - 144 = **576**.

**No two together (gap method).** Place the others first; they make gaps,
including both ends; drop the special items into different gaps.

5 boys and 3 girls in a row, no two girls next to each other:
1. Boys: 5! = 120. Five boys make 6 gaps: _B_B_B_B_B_.
2. Put 3 girls into 3 of the 6 gaps, in order: 6P3 = 120.
3. 120 x 120 = **14400**.

**Fixed places.** COMPUTER, vowels only in even places (2, 4, 6, 8):
1. 3 vowels into 4 even places: 4P3 = 24.
2. 5 consonants into the 5 places left: 5! = 120.
3. 24 x 120 = **2880**.

### 7. Circular arrangements

Around a round table there is no "first seat": turning everyone one seat to the
left gives the same seating. Fix one person, arrange the rest: **(n-1)!**.

Worked example: 8 people at a round table: 7! = **5040**.

Worked example: 6 people at a round table, Ravi and Anu must sit together.
1. Bundle Ravi+Anu: 5 units around the table: (5-1)! = 24.
2. Inside the bundle: 2! = 2.
3. 24 x 2 = **48**.

Garland or necklace (can be flipped over, so clockwise and anticlockwise are
the same): (n-1)! / 2. Six different flowers: 120 / 2 = **60**. Use /2 only
for garlands, necklaces and keys on a ring, never for people at a table.

### 8. "At least" selections

"At least one" almost always means: **all ways - ways with none**.

Worked example: committee of 4 from 5 men and 4 women with at least one woman.
1. All committees: 9C4 = 126.
2. Committees with no woman: 5C4 = 5.
3. 126 - 5 = **121**.

"At least 2" with small numbers: add the cases. Committee of 3 from 6 men and
4 women with at least 2 women:
1. Exactly 2 women: 4C2 x 6C1 = 6 x 6 = 36.
2. Exactly 3 women: 4C3 = 4.
3. 36 + 4 = **40**.

Choosing any non-empty set of things from n different things: each thing is in
or out (2 ways each), minus the empty choice: 2^n - 1. Six fruits: **63**.

### 9. Distributing things

**Identical things to people (stars and bars).** n identical sweets to r
children:
- any child may get zero: (n+r-1)C(r-1). 10 sweets, 4 children: 13C3 = **286**.
- every child gets at least one: (n-1)C(r-1). 10 sweets, 4 children: 9C3 = **84**.

**Different things into boxes.** Each of n different letters goes into any of
r post boxes: r x r x ... = r^n. 3 letters, 4 boxes: 4^3 = **64**. (Each
letter chooses a box. Not 3^4: the boxes do not choose the letters.)

### 10. Handshakes, lines, diagonals, triangles

- 10 people, everyone shakes hands once with everyone: 10C2 = **45**.
- 10 points, no three in a line, straight lines through 2 points: 10C2 = **45**.
- Diagonals of an n-sided shape: nC2 - n = n(n-3)/2. Hexagon: 6 x 3 / 2 = **9**.
- Triangles from 10 points where 4 lie on one line: 10C3 - 4C3 = 120 - 4 =
  **116** (three points on one line make no triangle).

### 11. Traps examiners plant

- **Order confusion.** "Team", "committee", "group", "selection" -> nCr.
  "Arrange", "line", "numbers", "words", "captain and vice-captain", "first,
  second, third prize" -> nPr. The wrong option is always the other one.
- **Forgetting the inside arrangement** of a bundle (ORANGE: 24 instead of 144).
- **Forgetting the repeats** (LEVEL: 120 instead of 30).
- **Using n! for a circle** (6 people: 720 instead of 120).
- **Dividing by 2 for people** at a round table (60 instead of 120).
- **"At least one" by adding cases badly**: 1/6 + 1/6 style double counting.
  Use all - none.
- **Leading zero.** Numbers cannot start with 0. Digits 0-5, 3-digit numbers
  without repeats: hundreds 5 ways (not 6), then 5, then 4 = 100, not 120.
- **"Not together" vs "no two together"** mean different things. Read twice.

### 12. The 60-second method

1. Underline the object: arrange (order) or choose (no order)?
2. Note every restriction: together, apart, fixed place, at least, identical,
   circle, repetition allowed.
3. Handle the most restricted part first (units digit, bundle, gaps, fixed
   person on the circle).
4. Write slots or nCr pieces, then multiply (AND) or add (OR) the cases.
5. Sanity check: is the answer smaller than the no-restriction total? Is it a
   whole number? If an option equals your answer x 2 or / 2, ask yourself
   about order once more.

## Do it
Open the practice set: **12 questions, about 16 minutes**. The questions are in
`/lab/questions.txt`. Save each answer with `answer <question-number> <value>`,
for example `answer 3 210`. Numbers only, no units. Option questions take the
letter: `answer 6 b`. Press Check to see which ones pass.

## Check yourself
Take the quiz: 10 questions mixing "which formula?" choices, short numeric
answers and one ordering question on the method.

## Interview angle
In the OA these are pure speed questions, so you need the formula table in your
head. In interviews the same idea comes up aloud: "How many handshakes if 20
people meet?" or "How many pairs does a nested loop compare?". The interviewer
wants to hear you say "order does not matter, so it is 20C2 = 190" and why,
not a memorised number. In technical rounds, counting shows up as complexity:
all subsets of n items is 2^n, all orderings is n!, all pairs is n(n-1)/2. If
you are asked to check an AI's or a friend's counting, look first for the order
mistake and for a missing "inside the bundle" step.
