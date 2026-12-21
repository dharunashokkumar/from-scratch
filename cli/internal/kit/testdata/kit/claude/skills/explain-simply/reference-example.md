# Reference example: "Understand it simply" (owner's own, 2026-12-21)

Copied from docs/STYLE-EXPLAIN.md. Match this depth, tone and layout.
In a lesson the first line is the heading `## 💡 Understand it simply`.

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
