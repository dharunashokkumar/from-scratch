# Expansion pass (owner's new rule): make every DSA lesson massive, detailed, "caveman simple"

Read first: /mnt/project-files/from-scratch/docs/STYLE-EXPLAIN.md (the owner's rule and his reference example) and
/tmp/dsa-tools/STYLE.md (original writing guide; still applies except where this file changes it).

You edit ONLY lesson.md in your lesson folders. Do NOT change lab.yaml, main.cpp, quiz.yaml, interview.md or any .d2.
(If you find a real factual error in those files, do not fix it: list it in your report.)

## 1. Add `## 💡 Understand it simply` right after `## Picture` (before `## Learn`)
Exact heading: `## 💡 Understand it simply`. Inside it, in this order:

a) `🏠 Real-life picture` as a bold lead line, then one everyday analogy that maps EVERY moving part
   (Indian everyday life works well: train coaches for a linked list, a plate stack in a canteen for a stack,
   a ticket queue, a dabbawala route, a phone contact list, a library shelf, an exam hall seating chart).
   Then a term-mapping list, one line each: `term = thing in the picture (what it does)`.
   Example for a linked list: `node = one train coach`, `next = the coupling to the next coach`, `head = the engine`...

b) A variants/options/operations table inside a ``` code block, aligned columns:
   name, plain meaning, consequence/cost. E.g. push_front / push_back / insert_after / delete with what happens and O().

c) `🎬 What the program does, step by step` as a bold lead line, then a trace in a ``` code block.
   Left column: the C++ line / command / event. Right column: the EXACT state after it
   (array cells with indices, every pointer's target like `head -> [3] -> [7] -> null`, prev/curr/next,
   i/j/l/r/lo/hi/mid values, stack and queue contents, the call stack frames, dp table row, dist[] array, heap array).
   Use concrete names and numbers (Ravi 85, marks [40, 72, 91]...). Show EVERY loop round, including the round
   where the loop condition fails, written as e.g. `round 4: curr == nullptr -> loop stops`.
   Trace the core algorithm of the lesson on a small input (5 to 8 elements). For recursion, show each call going
   down and each return coming up. You may add a second, shorter trace for a second key operation.
   ASCII only inside code blocks: use `->` and `<-`, never unicode arrows. Keep lines under ~100 chars.

d) One closing "what if" line with the classic mistake and its concrete effect, e.g.
   "Without saving `nxt` first, `curr->next = prev` cuts the list and nodes 7 and 9 are lost forever (a leak)."
   You may give 2 or 3 such lines if the topic has several classic mistakes.

The three emoji (💡 🏠 🎬) are the ONLY non-ASCII characters allowed. Still no em dashes.

## 2. Rewrite `## Learn` to be detailed, step by step (target 900 to 1500 words; minimum 800)
Keep everything correct that is there now, and expand:
- Build up from zero in numbered steps: what problem we have, the naive way, why it is slow or breaks,
  the better idea, the code, then a dry run.
- For every operation: what it does in one line, numbered steps of how it works, a small C++ snippet,
  the cost (time and space) with a one-line reason.
- Explain every term the first time. Give the edge cases as a list (empty, one element, duplicates, negative,
  overflow) and what the code does for each.
- Keep "Common mistakes" (expand it), and end Learn with a short "Cheat sheet" code block summarising
  operations and complexities.
- Snippets must compile when placed in a function with the obvious includes; complexities exact.
- Make sure nothing in Learn contradicts the lab's io/rules (read lab.yaml and main.cpp so names and formats match).

## 3. Verify every trace by running it
For each 🎬 trace, write a tiny C++ program in /tmp/scratch-<yourname>/ that runs the same code on the same input
and prints the state after each step; compile with g++ -std=c++20 and compare with your trace line by line.
Fix the trace, never the program, if they differ. Also re-check any numbers in the real-life picture.

## 4. Checks (all must pass for each lesson)
python3 /tmp/dsa-tools/validate.py <lesson_dir>      (now also requires the new section and Learn >= 800 words)
python3 /tmp/dsa-tools/run_lab.py <lesson_dir> /tmp/dsa-ref/<folder>/solution.cpp   (must still PASS: you changed no lab file)
grep -nP '[^\x00-\x7F]' <lesson_dir>/lesson.md   -> only lines with the three allowed emoji

Hard rules: no git commands; write only lesson.md in your folders and files in /tmp/scratch-<yourname>/;
never call any mcp__hearthbot__ tool; English only; no web copying; do not install anything.

Report back briefly: per lesson, the analogy used, what the main trace shows, Learn word count, Understand word count,
validate.py and run_lab.py result lines, and any problems found in files you were not allowed to edit.
