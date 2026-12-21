# Explanation style (owner's rule, 2026-12-21)

The owner wants a MASSIVE library with DETAILED steps and DETAILED "caveman" explanations.
Every lesson MUST include an "Understand it simply" section in exactly this spirit, placed
right after `## Picture` and before `## Learn`. It assumes the reader knows nothing.

Required parts:
1. `## 💡 Understand it simply`
2. `🏠 Real-life picture` - one everyday analogy (notebook, cupboard, post office, train ticket...)
   that maps every moving part of the concept. Then a short list mapping each term to the analogy
   (`term = thing in the picture (what it does)`).
3. Options/modes/variants as an aligned table in a code block: name, plain meaning, consequence.
4. `🎬 What the program/system does, step by step` - a trace in a code block. Left column: the
   command/line/event. Right column: the exact state after it (file contents, memory, packet,
   variables, queue). Show EVERY round of a loop, including the round where it stops.
5. One closing "what if" line showing the classic mistake and its effect
   (e.g. "Without ios::app in the second open, Ravi and Anu would be erased.").

Rules: plain short words, concrete names and numbers (Ravi 85, Anu 92), no hand-waving,
no skipping steps. Longer is fine here: completeness beats brevity in this section.

## Reference example (from the owner)

💡 Understand it simply

🏠 Real-life picture A file is a notebook kept in the cupboard — it stays even after you switch off the computer (variables vanish).

ofstream = a pen (write into the notebook).
ifstream = reading glasses (read from the notebook).
fstream = both.
open = take the notebook out · close = put it back.

Modes = how you open the notebook:

```
ios::out    tear out all old pages, write fresh      (old content erased)
ios::app    go to the last page, only ADD at the end (old content kept)
ios::in     open only to read
ios::ate    open at the last page, but you may flip anywhere
ios::binary raw bytes, not readable text
```

🎬 What the program does, step by step

```
ofstream fout("student.txt")     open for writing (file empty)
   write "Ravi 85", "Anu 92"     file: Ravi 85 / Anu 92
fout.close()

fout.open(..., ios::app)         open to ADD at the end
   write "Kumar 78"              file: Ravi 85 / Anu 92 / Kumar 78
fout.close()

ifstream fin("student.txt")      open for reading
while (fin >> name >> marks)     read one name + one number each round
   round 1: Ravi 85  -> "Ravi scored 85"
   round 2: Anu 92   -> "Anu scored 92"
   round 3: Kumar 78 -> "Kumar scored 78"
   round 4: nothing left -> loop stops
```

Without ios::app in the second open, Ravi and Anu would be erased.
