---
description: Draft a change to the platform (lesson, fix, lab, quiz, diagram, ui, feature), get it reviewed, and send it with propose_change only after you say yes
argument-hint: "<lesson|fix|lab|quiz|diagram|ui|feature> <target: lesson-id | path | feature name>"
allowed-tools: Read Grep Glob Bash(date *) mcp__fromscratch__get_lesson mcp__fromscratch__search_lessons
---

# /propose $ARGUMENTS

You never edit platform content. The only way content changes is
`propose_change` -> review queue -> the platform owner reviews it. This command
drafts the change, has it reviewed, shows it, and sends it on the learner's yes.

## 1. Parse

- kind = `$0`: one of `lesson | fix | lab | quiz | diagram | ui | feature`. Else list them and stop.
- target = `$1` (lesson id for lesson-bound kinds; a short name for ui/feature).
  Missing -> the lesson in `learner/now.md` (ask if unclear).
- reason: from this conversation (what was missing or wrong, who noticed, the
  evidence). Ask for one line if there is none.

## 2. Draft (CONTRACT format)

- `get_lesson(<target>)` for the current version (skip for new lessons;
  `search_lessons` first so you do not duplicate one).
- **fix**: a unified diff against the current file(s), smallest change that fixes it.
- **lesson**: full `lesson.md` (frontmatter + the seven sections in order, including
  `## 💡 Understand it simply` in the `explain-simply` shape) + `diagram.d2`;
  lab.yaml / quiz.yaml / interview.md if you have them. Follow `lesson-writing`
  and `diagram-style`.
- **lab**: lab.yaml per `lab-checker-format`; if possible, prove it first with
  `/make-lab` and say "proved locally: fail-before / pass-after".
- **quiz**: questions in quiz.yaml format, each with `explain`.
- **diagram**: the `.d2` file (or a diff of it).
- **ui / feature**: plain-text request: problem, who it helps, proposed behaviour,
  acceptance test. No code. For ui, follow the `ui-no-slop` skill: describe a plain,
  specific, content-first change; never ask for gradients, glow, emoji icons,
  hero banners, card grids or marketing copy. The owner's builder rejects slop.
English only. No secrets, no personal data about the learner beyond "a learner".

## 3. Review (subagent)

Call **content-reviewer** with kind, target, the draft, and the reason. If it
returns `fix`, apply the blocking fixes and review once more (max 2 rounds).
If still blocking, show the learner what is left and ask whether to send anyway
(their choice; mark it in the reason as "reviewer flagged: ...").

## 4. Show and ask

Show the learner:
```
Proposal: <kind> -> <target>
Reason:   <one line>
Review:   pass | <n> minor items | flagged: ...
<the diff or the content, in a code block>
```
Ask: "Send this proposal to the platform? (yes / no / edit)". Wait.
- `edit`: change what they say, re-run step 3 if content changed, ask again.
- `no`: stop; nothing is sent or saved.

## 5. Send (only after "yes")

`mcp__fromscratch__propose_change(kind=<kind>, target=<target>,
diff_or_content=<draft>, reason=<reason>)`. Report the result in one line
(queued / id). Log nothing else; the hook writes the changelog line. If the call
fails, say it is queued offline and will be retried by `/wrap-up`.
