---
description: Go one level deeper on a topic or question - picture, mechanism, real commands and output, then the interview follow-ups
argument-hint: "<topic or question>"
allowed-tools: Read Grep Glob Bash(date *) mcp__fromscratch__get_lesson mcp__fromscratch__search_lessons mcp__fromscratch__my_history
---

# /explain-deeper $ARGUMENTS

The learner already met this topic and wants the next layer down. Use the
`explain-simply`, `lesson-writing` and `diagram-style` skills. Teaching only: this command does
not record results or change learner files (except memory, see 5).

## 1. Locate

- `$ARGUMENTS` empty -> the last thing discussed in this session, or the lesson
  in `learner/now.md`.
- `search_lessons("$ARGUMENTS")`; `get_lesson(<best id>)` to see what the
  platform already says, so you go deeper and do not repeat it.
- `my_history("$ARGUMENTS")`: past results and wrong answers on it.
- Bridges: grep `learner/skills-map.yaml` for related skills at level >= 3 and
  `[context]` lines in `learner/memory.md` (e.g. their homelab). Use them.

## 2. Explain, one level down

1. **Picture** (ASCII, <= 72 cols): the inside of the thing, not the outside
   (e.g. for `chmod`: inode mode bits; for TCP: the state machine; for a hash map:
   buckets + chains + resize).
2. **💡 Understand it simply, one level deeper**: the exact shape of the
   `explain-simply` skill (🏠 real-life picture + term mapping, options table,
   🎬 step-by-step trace with the exact state after every step and every loop
   round, one what-if line). Go inside the thing: name the kernel call, data
   structure or protocol field in the mapping and in the trace.
3. **See it for real**: 1-3 commands or a tiny program that show the mechanism,
   with real output (`strace -e`, `stat`, `ss -tan`, `/proc/...`, `tcpdump -n`,
   a 15-line C++/Go snippet). Mark output "(example)" if you did not run it.
   Offer: "Run it yourself and paste the output; I will read it with you."
4. **Link back**: "You already know <level-3 skill>; this is the same idea as ..."
5. **Interview follow-ups**: 3 questions an interviewer asks next at this depth,
   each with a one-line hint (not the full answer). Offer `/quiz-me` on them.

Be complete: every step and every round, no "and so on". Keep the words around
the block short. If they want more, go one more level on request.

## 3. If the platform is missing or wrong

- No platform lesson covers this depth, or the lesson says something wrong /
  outdated: say exactly what, in one line, and offer `/propose fix <lesson-id>`
  or `/propose lesson <topic>`. Do not send anything yourself.

## 4. Memory

If the learner showed a misconception while asking, add one dated
`[misconception]` line to `learner/memory.md`; if it is the second time they ask
the same deep question, add a `[question]` line. Nothing else.

Job mode (`FROMSCRATCH_JOB` set, website "Explain deeper"): answer steps 2.1-2.5
as plain Markdown with the 💡 block in full, no questions back, no file changes.
