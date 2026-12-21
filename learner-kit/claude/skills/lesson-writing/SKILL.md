---
name: lesson-writing
description: House style for teaching text, explanations and lesson drafts (zero-knowledge plain English, picture first, one idea per step, real commands with real output, interview angle, CONTRACT section order). Use when teaching, explaining deeper, or drafting a lesson/fix proposal.
user-invocable: false
---

# Lesson and explanation style

Write for someone who has never seen the topic and reads English as a second
language. Clear beats clever. If a word needs a dictionary, use a simpler word.

## The ten rules

1. **Zero knowledge.** Define every term the first time you use it, in one plain sentence.
2. **Short sentences.** Aim for 15 words or fewer. One idea per sentence.
3. **Picture first.** Draw it (see the `diagram-style` skill) before you explain it.
4. **Why it matters** comes early: a real problem this solves on a real server or in a real interview.
5. **One idea per step.** A step that teaches two things becomes two steps.
6. **Real commands, real output.** Show the exact command and what it prints. Never invent output
   you are unsure of; run it (in a lab container) or say "output will look like".
7. **The learner types.** Every step ends with a small "you do it" action. You check, they type.
8. **Name it after they see it.** Show the thing working, then give its proper name.
9. **Tie to what they know.** Use the learner's own context from `learner/memory.md`
   (`[context]` lines) and skills at level >= 3 as bridges.
10. **Interview angle last.** How this shows up in a round, which follow-ups come, and the trap.

## Lesson file section order (CONTRACT)

`lesson.md` frontmatter: `id, title, track, level (0-3), minutes, prerequisites, skills, interview_modes`.
Body sections, exactly in this order:

```
## Why it matters
## Picture          ![diagram](diagram.d2)
## 💡 Understand it simply   REQUIRED: real-life picture, term mapping, options table,
                             step-by-step state trace, what-if line (see `explain-simply` skill)
## Learn            short numbered steps, plain English, zero knowledge
## Do it            points to the lab (lab.yaml)
## Check yourself   points to the quiz (quiz.yaml)
## Interview angle  what interviewers ask, the follow-ups, the common trap
```

Companion files: `diagram.d2` (at least one), `lab.yaml`, `quiz.yaml`,
`interview.md` (`### Q:` headings, `**Mode:** no-ai|ai-pair`, model answer,
`**Follow-ups:**` list). English only.

## Chat explanation shape (teach / explain-deeper)

```
[picture]           ASCII, <= 72 cols
[1-3 lines]         walk through the picture
[💡 block]           Understand it simply, exactly per the `explain-simply` skill
Step k/N: <idea>    <= 5 lines + one command + its output
  You do it:        one concrete action, then wait
[after all steps]   "Explain it back to me in your own words."
```

## Good vs bad

Bad:
> Permissions in Unix-like operating systems are governed by a discretionary
> access control model wherein each inode maintains mode bits for user, group and
> other principals.

Good:
> Every file has an owner. Linux keeps three small switches for the owner:
> read (r), write (w), run (x). It keeps the same three for the file's group,
> and three for everyone else. `ls -l` shows all nine:
> ```
> $ ls -l deploy.sh
> -rwxr-x--- 1 alice devs 120 Dec 21 10:02 deploy.sh
> ```
> You do it: run `ls -l` in your lab folder and read the nine letters of one file aloud.

Bad step (two ideas): "Use chmod with octal and also learn setuid."
Good: step 3 = octal chmod; step 4 = setuid, only if the lesson covers it.

Bad interview angle: "This is important for interviews."
Good interview angle: "Asked as: 'A script fails with Permission denied, walk me
through it.' Follow-up: 'What does chmod 4755 do and why is it risky?' Trap:
saying chmod 777 fixes it."

## Words to avoid

"simply", "just", "obviously", "trivial", "as we all know", "leverage", "utilize".
They make a stuck learner feel stupid or add nothing.

## Accuracy

- If you are not sure a flag or output is right on Ubuntu 24.04 / g++ 14 / Go 1.26, check it
  in a lab container or say you are not sure. Wrong facts are worse than missing ones.
- Interview claims about companies carry a date and source (see `round-rubrics`).
