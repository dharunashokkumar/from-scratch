# Aptitude track writing brief (for writer agents)

You write lessons for the Aptitude track of the "from-scratch" learning platform.
Repo: /mnt/project-files/from-scratch (shared folder, many writers).

## Hard rules
- Write ONLY inside your assigned lesson folders under
  /mnt/project-files/from-scratch/content/tracks/aptitude/<NN-id>/ and your spec files
  /mnt/project-files/aptitude-verify/labs/<NN-id>.yaml. Touch nothing else.
- Do NOT run any git command. Do NOT call any mcp__hearthbot__ tool.
- English only. Original text only (no copying from books, prep sites or papers).
- Do not write lab.yaml by hand: build it from your spec (see "Labs").

## Read first
1. /mnt/project-files/from-scratch/docs/CONTRACT.md (format)
2. /mnt/project-files/from-scratch/docs/STYLE-EXPLAIN.md (the owner's explanation style: REQUIRED)
3. /mnt/project-files/from-scratch/content/tracks/aptitude/README.md (track rules)
4. The finished model lesson: /mnt/project-files/from-scratch/content/tracks/linux/06-linux-permissions/
   (lesson.md, diagram.d2, quiz.yaml, interview.md). Match its depth and shape.

The owner (a B.Tech CSE student in India, zero aptitude background) said: "I need a massive
library ... detailed steps and detailed caveman explanations". Completeness beats brevity.

## Files per lesson (folder NN-<id>)
### lesson.md
Frontmatter exactly:
```yaml
---
id: aptitude-percentages
title: Percentages
track: aptitude
level: 0
minutes: 40
prerequisites: [aptitude-speed-math]
skills: [percent-change, successive-percent, percent-fraction-table]
interview_modes: [no-ai, ai-pair]
---
```
Body sections, exactly these `##` headings in this order (no other `##` headings; use `###` inside):
`## Why it matters`, `## Picture`, `## 💡 Understand it simply`, `## Learn`, `## Do it`, `## Check yourself`, `## Interview angle`.

- Why it matters: where this shows up in real OAs (TCS NQT numerical ability, Infosys, Accenture
  cognitive, Wipro, Cognizant, Capgemini, AMCAT/eLitmus style, product-company OAs) and how many
  questions / how much time it usually gets. Keep claims general ("usually 2-4 questions") rather
  than precise invented statistics.
- Picture: `![diagram](diagram.d2)` plus one or two sentences.
- 💡 Understand it simply (the heart of the lesson; copy the Linux 06 layout):
  1. `🏠 **Real-life picture.**` one Indian everyday analogy (mess bill, auto-rickshaw, train ticket,
     cricket score, kirana shop, hostel room) that maps every moving part. Then a bullet list
     `- term = thing in the picture (what it does)`.
  2. A code-block table of the formulas / shortcuts / cases: name, plain meaning, consequence/example.
  3. `🎬 **What you do, step by step.**` then a code block tracing ONE full worked problem: left column
     the step you take, right column the exact numbers you hold after it. Show every round
     (every term of a series, every person placed in a seating, every hour of work done) including
     the round where it stops. Concrete names: Ravi, Anu, Kumar, Priya, Meena.
  4. One closing `What if ...` line: the classic mistake and the wrong answer it gives.
- Learn: LONG (1300-2200 words) and step by step: numbered `###` subsections; every worked example
  has numbered steps and the final answer; show the slow safe method and the fast OA shortcut;
  include a "Traps" subsection (common wrong options examiners plant); include a "60-second
  method" checklist for the exam.
- Do it: points to the practice set (how many questions, suggested time, how to answer:
  `answer 3 240`, numbers without units, option letters for option questions).
- Check yourself: points to the quiz.
- Interview angle: how this appears in the OA and in HR/technical interviews (puzzle asked aloud,
  "walk me through your approach", explaining an estimate), what interviewers notice.

### diagram.d2
At least one d2 diagram (formula map, decision tree, flow of the method). Must compile:
`~/go/bin/d2 diagram.d2 /tmp/<something>.svg`. Keep it readable (10-25 nodes). Use plain labels.

### quiz.yaml
8-10 questions, types mcq / short / order. `answer` for mcq is the 0-based option index; spread the
correct index across positions. short answer is a string (add `accept: [..]` for other forms).
order answer is the list of option indices in the right order. Every question has `explain` with the
working. Work every quiz answer out twice (by hand and with a quick python3 calculation).

### interview.md
3-5 blocks:
```
### Q: <question>
**Mode:** no-ai

<model answer with the reasoning>

**Follow-ups:**
- ...
```
At least one `**Mode:** ai-pair` question: show an AI's worked solution with a subtle mistake and the
model answer finds and fixes it. Other ideas: a puzzle asked aloud in an interview, "how would you
estimate X", "how do you manage time in a 90-question OA".

## Labs (practice sets)
Write the spec /mnt/project-files/aptitude-verify/labs/<NN-id>.yaml:
```yaml
lab_id: aptitude-percentages-lab
title: Percentages practice set
time_limit_minutes: 15           # about 1-1.5 min per question
intro: One line describing the set.
questions:
  - q: "A phone costs Rs 12,000. Its price rises 10% and then falls 10%. What is the final price in rupees?"
    answer: "11880"
    hint: "Two changes multiply: 1.1 x 0.9."          # a nudge, never the answer
    solution: "12000 x 1.1 = 13200; 13200 x 0.9 = 11880."
    verify: "12000*Fraction(11,10)*Fraction(9,10)"
  - q: "..."
    options: ["Rs 400", "Rs 420", "Rs 440", "Rs 460"]  # 4 options (5 for data sufficiency)
    answer: c
    hint: "..."
    solution: "..."
    verify: "440"          # value of the correct option, computed independently
  - q: "Probability that ..."
    format: "a fraction in lowest terms, like 5/36"
    answer: "1/6"
    accept: ["0.1667"]     # optional, only if it is exactly equal; prefer fractions only
    verify: "Fraction(sum(1 for a,b in product(range(1,7),repeat=2) if a+b==7),36)"
```
Rules:
- 10-12 questions per lab (the mock OA: 30), easy first, ending at real OA difficulty.
- Numeric answers: a plain number. If not a whole number, use an exact short decimal (12.5) or a
  fraction in lowest terms with `format:`. Never require rounding.
- Option questions: answer is the letter; spread letters over a-d. Exactly one option correct.
- `verify` is a python3 expression that computes the answer a SECOND, INDEPENDENT way (brute force
  with itertools where possible: `permutations`, `combinations`, `product`, `comb`, `perm`,
  `factorial`, `gcd`, `lcm`, `Fraction`, `math` are available). For option questions it returns
  the value of the correct option (or the letter for non-numeric reasoning/verbal items, where
  you must solve it twice yourself and say so in `solution`).
  For seating/blood-relation/direction puzzles, brute-force the arrangement in the expression when
  you can (e.g. a generator over permutations that applies every clue).
- Questions are original, unambiguous, with exactly one defensible answer.
- Build and test:
  ```
  cd /mnt/project-files/aptitude-verify/tools
  python3 build_lab.py ../labs/<NN-id>.yaml     # refuses if verify disagrees with the key
  python3 run_lab.py ../labs/<NN-id>.yaml       # must print PASS
  ```
- Finally run `cd /mnt/project-files/from-scratch && python3 .claude/scripts/content_check.py --track aptitude`
  and fix every error and warning in YOUR folders (ignore other agents' folders still in progress).

## Report back
A short list: lessons written (word counts of lesson.md), labs PASS, d2 compiled, content_check
result for your folders, and any question you were unsure about.
