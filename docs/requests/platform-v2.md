# Platform v2: bite-size, playful, for a person who knows nothing

Owner's decision, 2026-12-22. This file wins over `docs/CONTRACT.md`,
`docs/requests/ui-design.md` and the `ui-design` skill where they differ.

Goal: someone with zero knowledge signs up, always knows the ONE next thing to
do, learns in small screens, and ends up ready for placement interviews.
Teaching, animation and smoothness like Duolingo, with our own look: never copy
its name, owl, art, icons, sounds or text.

## 1. Words

| Word | Meaning |
|---|---|
| path | an ordered list of tracks for one goal, `content/paths.yaml` |
| track, lesson | as today (`content/tracks/...`). A lesson is one unit on the map |
| part | a 2 to 6 minute piece of a lesson, one round node on the map |
| card | one screen inside a part: something to read, or one exercise |

## 2. How a lesson becomes parts (computed by the loader, no file edits)

1. `see`: why + picture + "Understand it simply", cut into cards (real-life picture, options table, trace, what-if). When that is over 700 words, the trace and the what-if become a second part, `see-2`.
2. `learn-1..n`: the `###` chunks of `## Learn`, outside code fences, grouped to about 350 to 600 words a part. One chunk = one or more cards of at most about 180 words, cut only between blocks (never inside a code block, table or list).
3. `do`: the lab. Optional: it earns a crown on the unit, it never blocks the path.
4. `quiz`: quiz.yaml, one question per card.
5. `interview`: interview.md as flip cards. Optional.

A unit is complete when every `see`, `learn-*` and `quiz` part is done (quiz >= 70).
Part ids are stable strings: `see`, `see-2`, `learn-1`, `do`, `quiz`, `interview`.

## 3. practice.yaml (new optional file per lesson, required in new tracks)

```yaml
exercises:
  - after: "The kernel and its four jobs"   # text of the ### heading in ## Learn, without its number; or: see
    type: mcq            # mcq | truefalse | fill | order | match | output
    q: "Who decides which program runs on the CPU?"
    options: ["The shell", "The kernel", "The terminal"]
    answer: 1            # index
    explain: "The kernel shares the CPU between programs."
  - after: see
    type: truefalse
    q: "A container has its own kernel."
    answer: false
    explain: "It uses the host's kernel."
  - after: "System calls: the order slips"
    type: fill           # ___ marks the blank; the learner taps a word
    q: "A program asks the kernel for help with a ___ call."
    options: ["system", "phone", "shell"]
    answer: 0
    explain: "..."
  - after: see
    type: order          # options in shuffled order, answer = indexes in the right order
    q: "Put the layers in order, from you to the hardware."
    options: ["Kernel", "You", "Shell"]
    answer: [1, 2, 0]
    explain: "..."
  - after: see
    type: match          # 3 to 5 pairs; the UI shuffles the right side
    q: "Match each part to its job."
    pairs: [["kernel", "owns the hardware"], ["shell", "reads your command"], ["terminal", "shows the text"]]
    explain: "..."
  - after: "Read the output"
    type: output         # like mcq, with code shown above the options
    q: "What does this print?"
    code: "int x = 3;\ncout << x + 1;"
    options: ["3", "4", "x + 1"]
    answer: 1
    explain: "..."
```
Rules: 5 to 10 per lesson, at least one for `see` and one for every `###` chunk that
teaches something; at least 3 different types; `explain` always says WHY in one or two
short sentences; answers spread over positions; wrong options are real beginner
mistakes. Exercises test only what was already shown. No question repeated from quiz.yaml.

## 4. paths.yaml
```yaml
paths:
  - id: placement
    title: Campus placement
    summary: "One line."
    sections:
      - {title: "Start from zero", tracks: [cpp-basics, git]}
```
Paths: `placement`, `backend`, `devops` (DevOps, cloud and SRE). New tracks: `cpp-basics`, `oop`, `git`, `cicd`.

## 5. XP, streak, goal, review

- XP is written once per (user, kind, ref): part 10, quiz pass 20, lab pass 30, interview part 10, review session 10 (once a day). No XP for repeating a part.
- Streak = days in a row (learner's timezone, default Asia/Kolkata) with any XP. One missed day in any 7 is forgiven automatically and shown as a rest day.
- Daily goal: 10, 20, 30 or 50 XP. Badges come only from real events.
- No hearts, no lives, no lock-out, no guilt messages, no leaderboard, no learner sees another learner.
- A wrong exercise goes to the review list and comes back after 1, 3, 7, 16 days; a right answer moves it on, a wrong one back to 1.

## 6. AI connector

Remote MCP at `/mcp`, by bearer token (Claude Code) or OAuth (claude.ai, paste one URL). It keeps the
learner's data up to date by itself through `record_result`. New tools beside the six existing ones:
`leave_message(message, lesson_id?)` puts a friendly note on the learner's home page (max 280 characters, plain text,
5 a day), `set_goal(daily_xp?, path?)`, and `my_state` also returns streak, XP today, goal, due reviews and weak skills.
Text from the AI is untrusted: always escaped, never HTML.

## 7. Look (replaces ui-design.md section 3; the bans in section 2 stay: no gradients, purple, glow, emoji icons, buzzwords, fake numbers)

- Friendly, chunky, bright and calm: one strong green-teal for "go", a warm yellow for XP and streak, clear state colours. Big rounded buttons (radius 14 to 16px) with a solid 4px darker bottom edge that presses down on click.
- Our own mascot, drawn as inline SVG with a few poses (hello, thinking, cheering, resting).
- The home page is the path: big round nodes on a winding line, unit banners, the current node bounces gently with a "Start" label.
- The part player is full screen: progress bar on top, one card in the middle, one big button at the bottom. Right or wrong slides up from the bottom with the explanation. Keyboard works (1 to 5, Enter).
- Motion is short (150 to 350 ms), on transform and opacity only, and off under `prefers-reduced-motion`. A springy ease is allowed on nodes, buttons and the finish screen.
- One friendly rounded typeface may be self-hosted if its licence allows (OFL); no CDN.
- Works at 360px wide and by keyboard, contrast >= 4.5:1, real light and dark themes.
- One clear next action on every page. Every empty page says what to do next.
- Words a 15-year-old knows. Any technical word on a non-lesson page gets a short explanation.
