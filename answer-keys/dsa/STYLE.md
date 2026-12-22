# DSA (C++) track: writing guide for every lesson

Platform: "from-scratch", a free English-only from-zero interview-prep site for backend/DevOps/cloud roles.
Read the format contract first: /mnt/project-files/from-scratch/docs/CONTRACT.md. This guide adds DSA-specific rules.

## Reader
Starts from zero. Knows basic arrays. Has a rough idea of linked lists and trees but cannot implement them.
Thinks in pictures: diagram first, then short plain English. Indian campus OA + big-tech + backend/DevOps roles.
Language: C++20 (g++ -std=c++20). Use std::vector, std::string, unordered_map, etc. No bits/stdc++.h in starters
(use explicit includes). No `using namespace std;` is NOT required; `using namespace std;` is allowed in labs.

## Writing rules (strict)
- English only. Plain words. Short sentences. Explain every term the first time (e.g. "pointer: a variable that holds an address").
- NO em dashes (the U+2014 character) anywhere. Use commas, colons or full stops. The validator rejects them.
- Learn section: 300 to 700 words. Small C++ snippets (under ~25 lines each). Use tables and numbered steps.
  Include a "Common mistakes" bullet list and the time/space complexity of every operation you teach.
- Facts must be correct. Complexities must be exact (say "amortized" / "average" where true).

## Folder and ids
content/tracks/dsa/NN-<lesson-id>/   e.g. content/tracks/dsa/03-dsa-arrays/
Lesson id = "dsa-<name>", kebab-case, unique. Lab id = "<lesson-id>-lab".
Files in each folder: lesson.md, diagram.d2 (+ optional diagram-<name>.d2), lab.yaml, main.cpp (lab starter), quiz.yaml, interview.md.

## lesson.md
```
---
id: dsa-arrays
title: Arrays and vectors
track: dsa
level: 0            # 0 zero-knowledge, 1 basic, 2 intermediate, 3 advanced
minutes: 30
prerequisites: [dsa-big-o]     # ids of earlier dsa lessons (empty list [] for the first)
skills: [array-indexing, vector, prefix-sum]   # kebab-case skill ids, 2-5
interview_modes: [no-ai, ai-pair]
---

## Why it matters
2-4 sentences: where this shows up in real backend/infra work AND in interviews.

## Picture
![diagram](diagram.d2)
One or two sentences telling the reader what to look at in the picture.
(Extra pictures: ![step by step](diagram-steps.d2) etc.)

## Learn
...

## Do it
Name the lab, say in one or two lines what they build, and how to run it:
"Fill in the TODO in `main.cpp`, then run the tests with the lab's Run button, or by hand:
`g++ -std=c++20 -O2 -Wall main.cpp -o main && ./main < input.txt`"
For "implement-it-yourself" drills say so.

## Check yourself
One line pointing to the quiz (quiz.yaml), e.g. "Take the 6-question quiz. Aim for 5/6 before moving on."

## Interview angle
3-6 bullets: how this is asked, what the interviewer listens for, the No-AI vs AI-pair angle. Point to interview.md.
```

## diagram.d2 (D2 language, must compile with `d2 diagram.d2 out.svg`)
- At least one per lesson; for linked lists, trees, graphs, heaps use 2-3 (diagram-<name>.d2) and show step-by-step pointer changes.
- Show MEMORY and POINTERS: boxes for cells/nodes, labels with values and (fake but consistent) addresses like 0x1000,
  arrows for pointers labelled `next`, `prev`, `left`, `head`, `i`, `j` etc.
- Keep syntax simple and valid. Allowed: `direction: right|down`, shapes (rectangle default, `shape: circle`, `shape: cylinder`, `shape: text`),
  containers (`stack: { label: "..." ; a; b }`), `grid-columns: N` / `grid-rows: N` inside a container for array cells,
  edges `a -> b: label`, `style.fill: "#e8f4ff"`, `style.stroke-dash: 3`, `near: top-center` on a text title.
  Quote labels that contain special chars: `a: "arr[0] = 7"`. Keys must be unique per container; use ids like c0, c1, n1, n2.
  Avoid: classes/vars/imports/layers/scenarios/animations/sql_table/markdown blocks, unicode arrows in keys.
- Keep each file under ~80 lines.
Tiny example:
```
direction: right
title: "Singly linked list: head -> 3 -> 7 -> null" {shape: text; near: top-center}
head: "head" {shape: text}
n1: "3 | next" 
n2: "7 | next"
nul: "nullptr" {shape: text}
head -> n1
n1 -> n2: next
n2 -> nul: next
```
If ~/go/bin/d2 exists, compile every .d2 you write: `~/go/bin/d2 file.d2 /tmp/x.svg` and fix errors.

## Lab: lab.yaml + main.cpp (stdin -> stdout programs)
```yaml
id: dsa-arrays-lab
kind: cpp
env: cpp:g++-14
compile: "g++ -std=c++20 -O2 -Wall -o main main.cpp"
starter: main.cpp
title: Running sum and range queries
steps:
  - prompt: "Implement prefixSum(v) so that p[i] is the sum of v[0..i-1]"
    hint: "p has n+1 entries; p[0] = 0"
  - prompt: "Answer each query l r with p[r+1] - p[l]"
    hint: "Indices are 0-based and inclusive"
io: |
  Input: first line n, then n integers, then q, then q lines "l r".
  Output: one line per query with the sum.
tests:
  - name: sample
    input: |
      5
      1 2 3 4 5
      2
      0 4
      1 2
    expected: |
      15
      5
  - name: single element
    input: ...
    expected: ...
```
Rules:
- 5 to 10 tests, including edge cases: empty / n=0 or n=1, duplicates, negatives, all same, largest/limits (use long long where sums can overflow int), already-sorted / reverse-sorted, no-answer cases. Name every test.
- Output comparison ignores trailing spaces and trailing blank lines only. Define output format precisely in `io`.
- Keep inputs small enough to write by hand, but add ONE "big-ish" test where useful only if you can generate it inside the YAML (avoid, prefer hand-written).
- main.cpp starter: complete, compiling program. All I/O is already written in main(). The learner fills in clearly marked
  `// TODO:` function(s) whose signatures are given, with a comment block above each explaining the contract,
  complexity target, and the edge cases. The TODO bodies return a placeholder (0, {}, "", false, -1) so the starter
  compiles (warnings OK) and FAILS at least one test.
- Implement-it-yourself drills (linked lists, trees, heaps, etc.): the program reads COMMANDS line by line
  (e.g. `push_front 5`, `delete 7`, `reverse`, `print`) and the learner implements the struct's methods by hand
  using raw pointers / new / delete (no std::list for that). main() parses commands and calls the methods.
- Reference solution: write it OUTSIDE the content folder at /tmp/dsa-ref/<NN-lesson-id>/solution.cpp
  (same I/O as the starter, TODOs implemented). Then run:
  `python3 /tmp/dsa-tools/run_lab.py <lesson_dir> /tmp/dsa-ref/<NN-lesson-id>/solution.cpp`
  It must print PASS. It also checks the starter compiles and fails at least one test.
  If expected outputs were hand-computed and the solution disagrees, re-derive carefully; never "fix" a test to match a buggy solution.

## quiz.yaml (5 to 8 questions)
```yaml
questions:
  - type: mcq
    q: "What is the time complexity of v[i] on a std::vector?"
    options: ["O(1)", "O(log n)", "O(n)", "O(n log n)"]
    answer: 0
    explain: "The address is base + i * sizeof(T), one calculation."
  - type: short
    q: "What does this print? ..."
    answer: "15"
    explain: "..."
  - type: order
    q: "Put the steps of reversing a linked list in order"
    options: ["save next", "point curr->next to prev", "move prev to curr", "move curr to saved next"]
    answer: [0, 1, 2, 3]     # option indices in correct order
    explain: "..."
```
Mix: mostly mcq, 1-2 short (code-tracing: "what does this print"), optional order. Answers must be unambiguous.
Use YAML block scalars (`q: |`) for multi-line code. Make sure the YAML parses (python3 -c "import yaml;yaml.safe_load(open('quiz.yaml'))").

## interview.md (4 to 6 questions)
```
# Interview: Arrays and vectors

### Q: Find the maximum subarray sum.
**Mode:** no-ai

Model answer in plain English (approach, why it works, complexity), then a short C++ solution in a ```cpp block when it is a coding question.

**Follow-ups:**
- What if all numbers are negative?
- Return the indices too.

### Q: An AI assistant wrote this function to ... Review it.
**Mode:** ai-pair

Show the AI-written snippet with a subtle bug or weak complexity. Model answer: how to verify (tests/edge cases to try),
the bug, the fix, and how you would prompt the AI to fix it.

**Follow-ups:**
- ...
```
Each lesson: at least one `no-ai` (classic whiteboard/OA problem or concept question) and at least one `ai-pair`
(review / verify / fix AI-written code, or prompt the AI then check it). Interviewers in 2025-2026: DSA is still the
gate for Indian campus OAs (TCS NQT 90 min coding, Flipkart OA) and big tech; Meta/Google/Stripe add rounds where you
debug or extend an existing codebase, sometimes with AI allowed and scored on how you verify AI output.
Mode line must be exactly `**Mode:** no-ai` or `**Mode:** ai-pair`.

## Validate before you finish
python3 /tmp/dsa-tools/validate.py /mnt/project-files/from-scratch/content/tracks/dsa/NN-*   (your folders)
python3 /tmp/dsa-tools/run_lab.py <lesson_dir> /tmp/dsa-ref/<NN-lesson-id>/solution.cpp   (each lesson)
Both must pass for every lesson you own.

## Do not
- Write outside your assigned lesson folders (and /tmp/dsa-ref/<your lessons>/, /tmp scratch).
- Run git commands. Touch track.yaml. Call any mcp__hearthbot__ tool.
- Copy text from websites. Write everything yourself.
