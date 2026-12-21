---
id: aptitude-reading-comprehension
title: Reading comprehension
track: aptitude
level: 1
minutes: 45
prerequisites: [aptitude-oa-strategy]
skills: [passage-mapping, rc-question-types, option-elimination, inference-vs-detail]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Reading comprehension (RC) gives you a passage of about 150-400 words and 3-5
questions on it. It is the biggest part of the verbal section in TCS NQT,
Infosys, Accenture, Wipro, Cognizant, Capgemini and AMCAT-style tests, and
product-company OAs sometimes include one passage too. Expect one or two
passages, so 3-10 questions, usually with about a minute per question
including reading time.

Many engineering students lose easy marks here, not because their English is
weak but because they answer from memory, pick an option that "sounds
right", or read the whole passage three times. RC is a method: read once with
small notes, know what each question type wants, and eliminate wrong options
for a reason. The same skill is what you use to read a design document, an
RFC or an incident report and answer "what does this actually say?"

## Picture
![diagram](diagram.d2)

Read the passage once and make a one-line note per paragraph, identify the
question type, go back to the exact lines, and remove options for a named
reason until one is left.

## 💡 Understand it simply

🏠 **Real-life picture.** Your hostel warden sends a long voice note to the
floor group about the new water timings. Your roommate missed it and asks you
four questions. You do not replay the note four times. You listen once and
jot quick notes ("morning: 6-8", "evening cut", "reason: tank repair"). Then
each question is answered from your notes and, if needed, by replaying the
exact part. "What is the note about?" is the main idea. "When does water
come in the morning?" is a detail. "Will tomorrow's bath be cold?" is an
inference: the warden never said it, but it follows. "Was the warden angry?"
is tone.

- passage = the voice note (the only source; your own opinions do not count)
- paragraph note = your one-line jotting for each part of the note
- main idea = what the whole note is about, in one line
- detail question = "what exactly did it say about X?" (replay the exact lines)
- inference = something not said in words but surely true from what was said
- tone = how the speaker sounds (neutral, critical, worried, enthusiastic)
- vocabulary in context = what a word means in that sentence, not in the dictionary
- title = a name that covers the whole note, not one part of it
- assumption = an unstated belief the writer needs for the argument to work
- elimination = crossing out options for a reason until one is left

Question types and where to look:

```
type             it asks                              where to look                  classic wrong option
---------------  -----------------------------------  -----------------------------  ------------------------------
main idea        what the whole passage says          first + last lines, all notes  one detail (too narrow)
primary purpose  why the author wrote it              verbs: explain/argue/compare   a purpose that is too strong
detail           what line X says                     the exact line (find keyword)  true elsewhere, not here
NOT / EXCEPT     which is not mentioned               tick each option in the text   an option you half-remember
inference        what must be true from the text      the lines on that topic        possible but not certain
tone / attitude  how the author sounds                adjectives, judgement words    too extreme (furious, ecstatic)
vocab in context meaning of a word in that sentence   the sentence + the contrast    the common dictionary meaning
title            a name for the whole passage         your notes, beginning to end   catchy but only one paragraph
assumption       unstated belief the argument needs   the conclusion and its reason  a restatement of the text
```

🎬 **What you do, step by step.** Passage (six sentences): *(S1) Solar panels
on homes have become common in many Indian towns. (S2) Their price has fallen
sharply over the past decade. (S3) Yet a panel produces power only when
sunlight reaches it, so homes still need the grid at night. (S4) Dust is a
hidden enemy: a dusty panel can produce noticeably less power. (S5) Owners who
clean their panels regularly get more from the same roof. (S6) Batteries can
store daytime power, but they add to the cost.*

```
step you take                          what you hold after it
-------------------------------------  ---------------------------------------------------------
read S1                                note: panels common now
read S2                                note: + cheaper
read S3 ("Yet" = turn)                 note: LIMIT 1: no sun -> need grid at night
read S4                                note: LIMIT 2: dust cuts power
read S5                                note: fix for dust: clean regularly
read S6 ("but" = turn)                 note: batteries help, cost more
end of passage                         one-line summary: "home solar: popular + cheap, but limits; fixes exist"

Q1 main idea?  (a) Solar panels are now cheap
                (b) Home solar is popular and cheaper but has limits that owners can manage
                (c) Dust destroys solar panels
                (d) Batteries make the grid unnecessary
  check (a)                            only S2 -> too narrow -> OUT
  check (b)                            covers S1-S6 -> KEEP
  check (c)                            "destroys" vs "less power" -> too extreme -> OUT
  check (d)                            S6 says batteries help, never "unnecessary" -> OUT
  answer                               (b)
Q2 detail: why do homes need the grid at night?
  find keyword "night"                 S3: power only when sunlight reaches the panel
  answer                               no sunlight at night -> no power from the panel
Q3 inference: in a dusty town, what most likely raises output from the same panels?
  lines on dust                        S4 + S5
  (a) buy a battery                    stores power, does not raise output -> OUT
  (b) clean them more often            S5 says cleaning gets more power -> KEEP
  (c) use them only at night           S3 says no power at night -> OUT
  (d) nothing can help                 S5 contradicts it -> OUT
  answer                               (b)
Q4 tone?                               no praise words, no blame words, gives facts + limits
  (a) enthusiastic (b) informative (c) critical (d) alarmed
  answer                               (b) informative
done: 4 questions, passage read ONCE, every answer tied to a sentence number
```

What if you answer Q1 with "Solar panels are now cheap" because it is the
first fact you remember? It is true, but it covers only sentence 2, so it is
too narrow and marked wrong: the main idea must cover the whole passage.

## Learn

### 1. What RC looks like in an OA

1. One or two passages, each 150-400 words, on neutral topics: science,
   history, economy, environment, technology, everyday life.
2. 3-5 questions per passage, with 4 (sometimes 5) options.
3. The passage stays on screen. You can go back; you cannot write on it, so
   keep notes on your rough sheet.
4. Time: about 2 minutes to read a 250-word passage with notes, then 30-60
   seconds per question.

### 2. Kinds of passages

1. **Factual (expository)**: explains how something works (monsoon
   forecasting, railway time). Questions: detail, main idea, purpose.
2. **Argument**: gives a claim and reasons (rooftop farming is a supplement,
   not a replacement). Questions: main point, assumption, weaken, tone.
3. **Two-sided**: supporters vs critics. Watch who says what; the author's
   own view often appears at the end ("then", "therefore", "in short").
4. **Narrative**: a short story or a person's experience. Questions: tone,
   inference about a character's feelings, sequence of events.

### 3. How to read (the one-pass method)

1. **Glance at the question stems** (not the options) for 10 seconds, so you
   know what to watch for.
2. **Read the passage once** at normal speed. Do not reread sentences you
   understood.
3. **Note one line per paragraph**: what it does (gives a fact, a reason, the
   other side, the conclusion).
4. **Circle signal words** in your mind:
   - turn words: *but, yet, however, although, on the other hand* (the next
     idea matters more);
   - conclusion words: *therefore, thus, so, then, in short*;
   - example words: *for example, such as* (support, not the main idea).
5. **Write a one-line summary** at the end. Most main-idea and title
   questions are answered by it.

### 4. Main idea, purpose and title

**Worked example 1.** (Passage 1 of the practice set, rooftop farming.)
Which states the main idea?

1. Notes: supporters' benefits; critics' limits; both agree planning decides
   it; conclusion: a supplement, not a replacement.
2. Summary: "rooftop farming helps but has limits; planning decides".
3. Check each option against the summary. "Rooftop farming can replace the
   market" goes against the last line: out. "Critics have shown it is unsafe"
   is too strong: out. "Roofs are too weak" is one caution: too narrow.
4. Answer: the option that keeps both sides and the planning point.

A **title** follows the same test, but a catchy title that names only one
paragraph ("Clocks With Two Hands") is the planted wrong answer.

### 5. Detail and NOT/EXCEPT questions

**Worked example 2.** Which is NOT mentioned as a benefit of rooftop farming?

1. Find the line with the benefits: "fresh vegetables ..., cooler rooms ...,
   and a use for kitchen waste".
2. Tick each option that appears: fresh vegetables (yes), cooler rooms (yes),
   kitchen waste (yes).
3. The one left, "a higher selling price for the house", is never mentioned.
4. Answer: that option.

Rule: for a detail question, **always go back to the line**. Memory mixes
paragraphs.

### 6. Inference questions

An inference must be **certainly true** from the passage, even though it is
not written in the same words. It is never a guess about the wider world.

**Worked example 3.** (Railway passage.) What can be inferred about station
clocks with two minute hands?

1. Find the line: "At first many towns resisted, and some station clocks
   showed two minute hands, one for local time and one for railway time."
2. Read what came after: "Over the following decades ... a single time won".
3. So the two-hand clocks existed during a period when both times were in use,
   and that period ended.
4. Answer: "They were a temporary compromise while both times were in use."
   Options like "they were required by law" are possible in real life but not
   supported by the text.

### 7. Tone and attitude

1. Look for judgement words: *unfortunately, remarkably, careless, quiet,
   dangerous, useful*.
2. Most OA passages are **informative/neutral**, **balanced**, **mildly
   critical** or **cautiously positive**.
3. Extreme tones (furious, ecstatic, contemptuous) are rarely right.

### 8. Vocabulary in context

**Worked example 4.** "...rooftop farming is best seen not as a replacement
for the market but as a useful supplement to it." What does "supplement" mean
here?

1. Read the whole sentence. It is built on a contrast: not X but Y.
2. X is "replacement", so Y must be something that is not a replacement but
   still helps: an addition.
3. Answer: "something that adds to what you already have".

Trap: the option with the word's most common meaning in another context (for
example "imitate" = "make fun of", when the passage uses it as "copy the
behaviour of").

### 9. Assumption questions (argument passages)

1. Find the conclusion and the reason given for it.
2. Ask: "what must the author believe for this reason to lead to this
   conclusion?"
3. Negation test: turn the option into its opposite. If the argument
   collapses, it is the assumption.

**Worked example 5.** Argument: "The college should move exams to the
morning, because students score better when they are fresh."

1. Conclusion: move exams to the morning. Reason: fresh students score better.
2. Missing link: students are fresher in the morning.
3. Negation: "students are NOT fresher in the morning". Then the reason no
   longer supports the conclusion. So that is the assumption.

### 10. How to eliminate options

Cross out an option only for a reason you can name:

1. **Too narrow**: true but about one part (for main idea or title).
2. **Too broad**: claims more than the passage covers.
3. **Extreme words**: *always, never, all, only, proves, destroys*.
4. **Out of scope**: a topic the passage never discusses.
5. **Opposite**: says the reverse of a line.
6. **True but irrelevant**: a real fact from the passage that does not answer
   this question.

### 11. One complete passage, start to finish

Passage: *Many town libraries now lend e-books as well as paper books. Readers
like the change: an e-book can be borrowed at midnight, and nobody pays a late
fine, because the file simply disappears when the loan ends. Librarians are
more divided. A library usually pays more for an e-book licence than for a
paper copy, and some licences expire after a fixed number of loans, so a
popular title must be bought again and again. Paper books, by contrast, can be
lent until they fall apart. For now, most libraries are keeping both, and
spending on each according to what their readers borrow.*

Notes, one line per idea:

1. Libraries lend e-books too.
2. Readers like it: any time, no fines.
3. Turn ("more divided"): e-book licences cost more and can expire.
4. Paper lasts.
5. Conclusion: keep both, spend by demand.

Summary: "E-books suit readers but cost libraries more, so libraries keep
both."

**Q1 (main idea).** Options: (a) E-books have no late fines. (b) Libraries
will soon stop buying paper books. (c) E-books please readers but are costly
for libraries, so most libraries keep both formats. (d) Librarians dislike
technology.

1. (a) one detail: too narrow. Out.
2. (b) opposite of "keeping both". Out.
3. (d) "dislike technology" is extreme and not stated ("divided"). Out.
4. Answer (c).

**Q2 (detail).** Why might a library buy the same popular e-book again?

1. Keyword "again": "some licences expire after a fixed number of loans, so a
   popular title must be bought again and again".
2. Answer: its licence runs out after a set number of loans.

**Q3 (inference).** Which can be inferred? (a) A paper copy of a popular book
can cost the library less over time than its e-book. (b) E-books are always
cheaper. (c) Readers prefer paper books. (d) Libraries will raise late fines.

1. (b) contradicts "pays more for an e-book licence". Out.
2. (c) the passage says readers like e-books. Out.
3. (d) not discussed. Out.
4. (a) follows: paper costs less to buy and can be lent until it falls apart,
   while the e-book may need buying again. Answer (a).

**Q4 (tone).** The author's tone: (a) balanced (b) alarmed (c) mocking
(d) enthusiastic. Both sides are given without judgement words. Answer (a).

### 12. Traps

- Answering from your own knowledge instead of the passage.
- Choosing the first fact you remember for a main-idea question.
- Missing a turn word ("Critics are less enthusiastic", "however") and
  mixing up whose view is whose.
- Treating "possible" as "can be inferred".
- Picking the dictionary meaning in a vocabulary question.
- Rereading the whole passage for each question (time sink).
- Choosing an extreme tone because one strong word appears.

### 13. The 60-second method (per question, after one reading)

1. (5 s) Name the question type.
2. (15 s) Go to the line or to your summary.
3. (30 s) Eliminate options for a named reason.
4. (10 s) Choose the survivor; if two remain, pick the one closer to the
   passage's own words and less extreme.

## Do it
Open the practice set: three original passages (rooftop farming, railway
time, monsoon forecasting) with four questions each, suggested time 15
minutes. Answer with the option letter, for example `answer 2 d`.

## Check yourself
Take the quiz: question types, signal words, the inference test and option
elimination.

## Interview angle
RC rarely appears by name in interviews, but the skill does: "read this short
design doc and tell me what it proposes", "summarise this incident report in
two lines", or a group discussion where you must restate someone's point
before answering it. Interviewers notice whether you separate what the text
says from what you assume, quote the exact part you rely on, and give a
one-line summary before the details. Practise saying "the passage says X; it
does not say Y" out loud.
