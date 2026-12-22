---
id: aptitude-syllogisms
title: Syllogisms
track: aptitude
level: 1
minutes: 45
prerequisites: [aptitude-oa-strategy]
skills: [venn-diagrams, definite-conclusions, either-or-pairs, possibility-conclusions]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Syllogisms are the "All pens are books. Some books are bags. Which conclusion
follows?" questions. They sit in the logical reasoning part of almost every
service-company OA: TCS NQT reasoning, Infosys and Wipro reasoning sections,
Accenture and Cognizant cognitive rounds, Capgemini, AMCAT logical ability and
many bank-style tests. You usually get 1-3 of them, often bundled with other
"statement and conclusion" questions, and the expected pace is about 45-60
seconds each.

The good news: syllogisms are pure method. There is no formula to remember and
no arithmetic. Once you can draw three circles quickly and test every
conclusion against every way of drawing them, you get them right every time.
That makes them some of the cheapest marks in the whole paper.

## Picture
![diagram](diagram.d2)

The diagram is the whole method: draw the simplest picture, then try to break
each conclusion with another picture, then look for an either-or pair and the
possibility conclusions.

## 💡 Understand it simply

🏠 **Real-life picture.** Think of the WhatsApp groups in your hostel: a
coding club group, a gaming group, a singing group. A student can be in one,
two, all three or none of them. Each syllogism statement is a fact about who is
in which group. A Venn diagram is just the warden drawing each group as a
circle on the notice board and putting every student in the right part of the
circles. The examiner only gives you a few facts, so there are many different
hostels (many drawings) that fit the facts. A conclusion "follows" only if it
is true in every hostel that fits.

- term = one group (coders, gamers, singers) drawn as one circle
- statement = a fact the warden is sure about ("All coders are gamers")
- All A are B = the A circle sits fully inside the B circle (every coder is also in the gaming group)
- Some A are B = the two circles overlap and at least one student stands in the shared part
- No A is B = the two circles never touch (nobody is in both groups)
- Some A are not B = at least one A student stands outside the B circle
- drawing (case) = one possible hostel that obeys every statement
- definitely follows = true in every drawing you can make
- possibility = true in at least one drawing (the question says "...is a possibility")
- either-or = two opposite conclusions about the same two groups: in every drawing exactly one of them is true

The four statement types and what they give you:

```
statement          circles                    also true (free conversions)       never assume
-----------------  -------------------------  ---------------------------------  -------------------------
All A are B        A inside B                 Some A are B, Some B are A         All B are A
Some A are B       A and B overlap            Some B are A                       All A are B, Some A are not B
No A is B          A and B apart              No B is A, Some A are not B,       anything "Some A are B"
                                              Some B are not A
Some A are not B   part of A outside B        (nothing new)                      Some B are not A
Only a few A are B overlap + part of A out    Some A are B AND Some A are not B   All A are B
Only A are B       B inside A                 All B are A                        All A are B

Two statements joined through the middle group B (A-B then B-C):
All  + All  -> All A are C            All  + No  -> No A is C
Some + All  -> Some A are C           Some + No  -> Some A are not C
No   + All  -> Some C are not A       No   + Some -> Some C are not A
All  + Some -> nothing definite       Some + Some -> nothing definite
No   + No   -> nothing definite       any "Some ... not" premise -> usually nothing
```

🎬 **What you do, step by step.** Statements: *All coders are gamers. Some
gamers are singers.* Conclusions: *I. Some coders are singers. II. No coder is
a singer. III. All singers being gamers is a possibility.* We test every
conclusion by building small hostels with a few real students and checking the
facts in each one.

```
step you take                              what you hold after it
-----------------------------------------  -------------------------------------------------------
read statement 1: All coders are gamers    rule: every coder must also be a gamer
read statement 2: Some gamers are singers  rule: at least one student is gamer + singer
                                           (and every group has at least one member)

DRAWING 1 (the basic, simplest picture)
  Ravi  = coder + gamer                    coders {Ravi}, gamers {Ravi, Anu}, singers {Anu, Kumar}
  Anu   = gamer + singer
  Kumar = singer only
  check statement 1                        Ravi is a coder and a gamer          -> OK
  check statement 2                        Anu is a gamer and a singer          -> OK
  test I   (some coder is a singer?)       only coder is Ravi, not a singer     -> I FALSE here
  test II  (no coder is a singer?)         true here                            -> II true here
  test III (all singers are gamers?)       Kumar sings but is not a gamer       -> III false here

DRAWING 2 (try to break II: make a coder sing)
  Ravi  = coder + gamer + singer           coders {Ravi}, gamers {Ravi, Anu}, singers {Ravi, Kumar}
  Anu   = gamer only
  Kumar = singer only
  check statement 1                        Ravi coder and gamer                 -> OK
  check statement 2                        Ravi is a gamer and a singer         -> OK
  test I                                   Ravi is a coder who sings            -> I TRUE here
  test II                                  Ravi breaks it                       -> II FALSE here

DRAWING 3 (try to make III true: every singer inside gamers)
  Ravi  = coder + gamer                    coders {Ravi}, gamers {Ravi, Anu}, singers {Anu}
  Anu   = gamer + singer
  check statement 1, 2                     both OK
  test III                                 the only singer, Anu, is a gamer     -> III TRUE here

DECIDE (stop: every conclusion is settled)
  I    false in drawing 1                  -> does NOT definitely follow
  II   false in drawing 2                  -> does NOT definitely follow
  I+II same two groups, "Some" vs "No"     in every drawing exactly one is true -> EITHER I OR II
  III  true in drawing 3, no rule broken   -> the possibility FOLLOWS
answer: either I or II follows, and III follows
```

What if you trust only the first drawing? Drawing 1 shows no coder singing, so
you would tick "II follows", but drawing 2 is just as legal and breaks it: one
picture can only ever disprove a conclusion, never prove it.

## Learn

### 1. The words you will see

1. **Statement**: a fact you must accept as true, even if it sounds silly
   ("All cows are aeroplanes"). Never use outside knowledge.
2. **Conclusion**: a sentence you must judge. It follows only if the
   statements force it.
3. **Term**: each group word (cows, aeroplanes). Most questions have three
   terms; harder ones have four or five.
4. **Subject and predicate**: in "Some A are B", A is the subject, B is the
   predicate. The order matters for "All" and "Some ... not".
5. **Middle term**: the group that appears in both statements and links them
   (in "All A are B, All B are C" it is B).
6. **Existence**: every group named in a statement has at least one member.
   This is why "All A are B" lets you say "Some A are B".

### 2. Drawing the four statement types

1. **All A are B**: draw A completely inside B. Do not draw B inside A: that
   would claim "All B are A", which nobody said. (A and B could be the same
   circle, but you never assume it.)
2. **Some A are B**: draw A and B overlapping and put a dot in the overlap.
   The dot is the only thing you know for sure.
3. **No A is B**: draw A and B apart. They stay apart in every drawing.
4. **Some A are not B**: put a dot in A outside B. Nothing is known about B.

Special phrasings:

- **Only a few A are B** = two facts: some A are B and some A are not B. So
  "All A are B" is false here, and "Some A are not B" follows.
- **Only A are B** = only A people can be B = **All B are A** (B inside A).
- **At least some A are B** = Some A are B.
- **All A are not B** is usually read as **No A is B**.

### 3. The slow safe method (works for every question)

1. **Draw the basic diagram.** Use the minimum overlaps the statements demand.
   Keep everything else apart.
2. **Mark the sure dots.** A dot in a region means "someone is surely here".
3. **Test each conclusion against the basic diagram.** If it is false there,
   it cannot definitely follow. Cross it out (but keep it for step 5).
4. **Try to break the ones that look true.** Redraw: stretch a circle into a
   free region, or pull it away, without breaking any statement. If you can
   make the conclusion false in any legal drawing, it does not follow.
5. **Check for an either-or pair** among the conclusions that did not follow
   (section 6).
6. **Check possibility conclusions** last (section 7).

**Worked example 1.** Statements: All roses are plants. Some plants are
trees. Conclusions: I. Some roses are trees. II. Some plants are roses.

1. Draw roses inside plants. Draw trees overlapping plants.
2. Sure dots: one in roses (roses exist, and they are inside plants), one in
   plants and trees.
3. Test I: in the basic diagram trees touch plants outside the roses circle,
   so no rose is a tree. I is false in a legal drawing: I does not follow.
4. Test II: the roses dot is inside plants, so some plants are roses in every
   drawing. II follows.
5. I and II are about different pairs (roses-trees, plants-roses), so no
   either-or.
6. Answer: only II follows.

### 4. Free conversions (one statement alone)

Many conclusions are just one statement turned around. Learn these so you can
answer in seconds:

| Given | Always follows | Does NOT follow |
|---|---|---|
| All A are B | Some A are B; Some B are A | All B are A |
| Some A are B | Some B are A | All A are B; Some A are not B |
| No A is B | No B is A; Some A are not B; Some B are not A | Some A are B |
| Some A are not B | (nothing new) | Some B are not A |

**Worked example 2.** Statement: Some pilots are poets. Conclusion: Some poets
are not pilots.

1. Some A are B only gives "Some B are A".
2. Can every poet be a pilot? Draw poets inside pilots: still "some pilots
   are poets". Legal.
3. In that drawing "Some poets are not pilots" is false. It does not follow.

### 5. The fast OA shortcut: combine through the middle term

Line the statements up so the middle term touches: A-B then B-C. Then read
the result from this table (all checked against every possible drawing):

| A-B | B-C | Definite A-C result |
|---|---|---|
| All | All | All A are C (and Some C are A) |
| All | No | No A is C |
| Some | All | Some A are C |
| Some | No | Some A are not C |
| No | All | Some C are not A |
| No | Some | Some C are not A |
| All | Some | nothing |
| Some | Some | nothing |
| No | No | nothing |

Steps to use it:

1. If the middle term is not in the middle, **convert** one statement first
   (only Some and No can be turned around freely; All turns into Some).
2. Read the result.
3. If the conclusion matches the result or one of its conversions, it follows.

**Worked example 3.** Statements: Some files are bags. No bag is a box.
Conclusion: Some files are not boxes.

1. Order is already A-B (files-bags), B-C (bags-boxes).
2. Some + No = Some A are not C = Some files are not boxes.
3. It follows. (Check with the picture: the files that are bags are outside
   boxes.)

**Worked example 4.** Statements: No apple is a mango. All mangoes are fruits.
Conclusions: I. No apple is a fruit. II. Some fruits are not apples.

1. Order A-B (apples-mangoes), B-C (mangoes-fruits): No + All.
2. Result: Some C are not A = Some fruits are not apples. II follows.
3. I is the trap: apples could still sit inside fruits outside the mango
   part. I does not follow.
4. Answer: only II.

### 6. Either-or (complementary pairs)

Mark "either I or II follows" only when **all three** checks pass:

1. Neither conclusion follows on its own.
2. Both talk about the **same two terms**.
3. They are a true opposite pair: **Some A are B / No A is B**, or
   **All A are B / Some A are not B** (same subject).

Then in every drawing exactly one of them is true, so one of them must hold.

**Worked example 5.** Statements: Some trains are buses. Some buses are cars.
Conclusions: I. Some trains are cars. II. No train is a car.

1. Some + Some gives nothing definite, so neither follows alone.
2. Both are about trains and cars.
3. Some vs No: a true pair.
4. Answer: either I or II.

Not an either-or: "All A are B" with "No A is B". Both can be false together
(some A inside B, some outside), so they are not a complementary pair.

### 7. Possibility conclusions

Newer TCS and bank-style papers write conclusions like "Some A being B is a
possibility" or "All A being B is a possibility". The rule flips: you need
just **one** legal drawing where it is true.

1. If a definite fact says the opposite, the possibility is false. ("No A is
   B" given, so "Some A being B is a possibility" is false.)
2. Otherwise try to draw it. If the drawing breaks no statement, it follows.
3. Watch "All" possibilities: "All B being A is a possibility" fails when some
   B is surely outside A.

**Worked example 6.** Statements: Some fans are coolers. No cooler is a
heater. Conclusions: I. No fan is a heater. II. Some fans being heaters is a
possibility.

1. Basic drawing: fans overlap coolers, heaters apart from coolers.
2. The part of fans outside coolers is free: it may or may not touch heaters.
3. I: false in the drawing where fans touch heaters. Does not follow.
4. II: true in that same drawing, which breaks nothing. Follows.
5. Answer: only II.

### 8. Three or four statements

Chain them two at a time and keep the free regions in mind.

**Worked example 7.** Statements: Some keys are locks. All locks are doors.
No door is a window. Conclusions: I. Some keys are not windows. II. Some doors
are keys.

1. Some keys are locks + All locks are doors = Some keys are doors.
2. Some keys are doors + No door is a window = Some keys are not windows.
   I follows.
3. "Some keys are doors" turns around to "Some doors are keys". II follows.
4. Answer: both follow.

### 9. Traps

- **Real-world sense**: "All cows are aeroplanes" is true inside the question.
  Options that "sound right" in real life are planted.
- **Reversing All**: "All A are B" never gives "All B are A".
- **Picking either-or too early**: if one of the pair already follows, the
  answer is "only that one", not "either-or".
- **Either-or with the wrong pair**: "Some A are B" with "Some A are not B" is
  not an opposite pair; both can be true together.
- **Mixing definite and possibility**: a conclusion that says "is a
  possibility" is judged by one drawing; a plain conclusion needs all of them.
- **"Some A are not B" read backwards**: it says nothing about B.
- **Only a few**: it rules out "All A are B" because some A are surely not B.

### 10. The 60-second method

1. (0-10 s) Read the statements, write the terms as single letters.
2. (10-25 s) Draw the basic diagram with dots in the sure regions.
3. (25-40 s) For each plain conclusion: true in the basic diagram? Can you
   break it? Use the combine table to confirm.
4. (40-50 s) For the ones that failed, check the either-or rule (same terms,
   true opposites).
5. (50-60 s) Possibility conclusions: is there one legal drawing? Tick the
   option.

## Do it
Open the practice set: 12 questions, suggested time 14 minutes. Every question
uses the same five options, so answer with the letter, for example
`answer 3 b`. The set starts with two-statement questions and ends with "only a
few", possibility and four-term chains.

## Check yourself
Take the quiz: drawing the four statement types, the combine table, the
either-or rule and possibility conclusions.

## Interview angle
In the OA you only tick an option, but in HR or managerial rounds a syllogism
is sometimes asked aloud ("All managers are engineers, some engineers are
artists, are some managers artists?"). The interviewer wants to hear you say
"not necessarily" and then give a counter-example: "the artists could be only
the engineers who are not managers". Being able to explain why a conclusion
does not follow, with one concrete picture, is exactly the skill they look for
when you later reason about test cases, edge cases and requirements.
