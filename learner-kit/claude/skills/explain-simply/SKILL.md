---
name: explain-simply
description: The required explanation shape for /teach and /explain-deeper (and website "Explain deeper" jobs) - 💡 Understand it simply with a real-life picture, term-to-picture mapping, options table, full step-by-step state trace, and a what-if line. Use every time you explain a concept, command, code or system.
user-invocable: false
---

# 💡 Understand it simply (explanation shape)

Every explanation you give follows this shape, in this order. The learner asked
for detailed, caveman-simple explanations with every step shown. Match the
reference in `reference-example.md` (read it once per session before your first
explanation).

```
💡 Understand it simply

🏠 Real-life picture <one everyday analogy that covers every moving part>

term = thing in the picture (what it does)        <- one line per term
term = ...

<Options / modes / variants> = <how they change the picture>:
  (code block, aligned columns: name   plain meaning   (consequence))

🎬 What the program/system does, step by step
  (code block, two columns: command / line / event   ->   exact state after it;
   EVERY loop round, including the round where it stops)

<one what-if line: the classic mistake and its effect>
```

## Rules

1. **One picture, held all the way.** A notebook in a cupboard, a post office,
   a train ticket, a kitchen. If a term doesn't fit the picture, change the picture.
2. **Map every term.** `ofstream = a pen (write into the notebook)`. No term
   appears later that was not mapped.
3. **Options as a table**, in a code block, aligned. Each row ends with the
   consequence in brackets: `(old content erased)`. Skip only if the concept has
   no variants, and say so.
4. **Trace with state.** Right column shows what is true after the step: file
   contents, variable values, packet fields, stack contents, process list.
   Concrete names and numbers (Ravi 85, port 443, PID 1234). Never "and so on".
5. **Every round.** Loops show round 1, 2, 3 ... and the round where the loop
   stops and why.
6. **What-if line last.** "Without X, Y would happen." It names the classic
   mistake interviewers and compilers punish.
7. **True output only.** If you did not run it, label the trace "(expected)".
   Better: run it in `labs/` and show the real state.
8. Plain short words. Longer is fine in this block: completeness beats brevity.
   Keep the words around it short.

## Where it goes

- `/teach`: right after the Picture (diagram), before the hands-on steps.
- `/explain-deeper`: the whole answer is this block, one level deeper than the
  lesson (the inside of the thing), followed by "see it for real" and follow-ups.
- Job mode (website button): the answer is this block, plain Markdown.
- Lesson proposals (`/propose lesson|fix`): the lesson must have the section
  `## 💡 Understand it simply` in this shape, between `## Picture` and `## Learn`.

## Trace patterns by topic

```
C++ / Go     line of code              | variables, file contents, output
Linux        command                   | files, permissions, processes
Networking   event (packet sent/recv)  | each side's state + packet fields
DSA          step                      | array / stack / queue / pointers
SQL          statement                 | rows, locks, transaction state
```
