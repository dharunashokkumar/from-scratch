---
name: ui-design
description: Standing "no AI slop" UI rule for every change under ui/ (templates, CSS, htmx partials, page copy) and for learner UI proposals. Use before designing, editing or reviewing any page, component, style or UI text.
---

# UI design: useful, specific, no AI slop

The owner's rule (2026-12-21): the UI must be really good and must **not look
AI-generated**. "AI slop" = the default look generators fall back to: purple
gradients, glowing dark mode, a centered hero with a badge and two buttons,
three identical icon cards, emoji icons, glassmorphism, buzzword copy.

Platform design findings live in `docs/requests/ui-design.md` (written by the
platform workstream). When that file and this skill disagree, follow that file
and tell the owner which rule you followed.

## What the site is

A reading-and-doing tool: lessons, diagrams, code, labs, quizzes, a progress
view. It should feel like good technical documentation plus a terminal, not a
startup landing page. Content first, chrome last.

## Hard rules (the checker fails these)

| Don't | Do instead |
|---|---|
| gradient text, purple/indigo/violet gradients | solid text color; one accent with a clear job |
| neon glow, glowing dark mode by default | calm contrast; dark mode only as a real, tested theme |
| emoji as icons or decoration (✨🚀🔥) | one consistent SVG icon set, or none. Only 💡🏠🎬 lesson markers allowed |
| buzzword copy: unlock, elevate, seamless, supercharge, unleash, next-level, effortless, world-class | say the concrete thing: "Lesson 3 of 12: file permissions" |
| fake stats, fake testimonials, "Trusted by 10,000+" | real numbers from the database, or nothing |
| bouncy/elastic easing | short ease-out on `transform`/`opacity` only, or no animation |

## Soft rules (the checker warns; justify in the PR if you keep one)

- **Layout**: left-aligned reading column (`max-width` about 70ch), varied
  section weight, no bento grid, no "three feature cards", no cards inside cards.
  Group with spacing and headings before reaching for a box.
- **Type**: one readable text face with character plus a monospace for code
  only. Consistent scale (e.g. 1.25 ratio). No thin oversized headlines, no
  random italics, no all-caps eyebrow labels, no centered body text.
- **Color**: tinted neutrals (not pure #000/#fff), one accent, and state colors
  that mean something: pass, fail, in progress, level 0-4. Contrast >= 4.5:1.
- **Components**: one primary button per view; links look like links; no
  modal unless the task truly blocks the page (prefer inline expand with htmx).
- **Motion**: none by default. Never animate width/height/margin/padding.
- **Copy**: plain English, specific, short. No em dashes, no "not X, it's Y",
  no intro paragraph that repeats the heading, no explaining obvious UI.
- **Imagery**: real D2 diagrams, real terminal output, real screenshots. No 3D
  blobs, floating shapes, stock photos or placeholder avatars.
- **Mobile**: same features at 390 px wide; never hide a core control.

## Process for any UI change

1. Sketch the page as ASCII boxes first (what the learner needs to see, in order).
2. Build with Go templates + htmx partials (see CLAUDE.md "UI").
3. `python3 .claude/scripts/slop_check.py --changed` must show 0 errors.
4. Run `/ui-review`: screenshots at 1280 and 390 px, judged by the `ui-reviewer`
   subagent. A reject blocks the change until fixed.
5. The "AI slop test": if someone would look at the page and assume AI made
   it, iterate until they would instead ask how it was made.

Sources used for these rules (read 2026-12-21): supercharge.design "60 signs of
AI slop in UI design"; the impeccable anti-patterns catalog (mintlify.com/pbakaus/impeccable).
