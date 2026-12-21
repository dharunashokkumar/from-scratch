---
name: ui-no-slop
description: Rules for any UI or feature proposal (propose_change kind ui or feature) - the platform owner rejects "AI slop" design. Use when the learner wants to suggest a change to how the site looks or works.
user-invocable: false
---

# UI proposals: no AI slop

The platform owner's standing rule: the site must be really good and must not
look AI-generated. Proposals that ask for slop are rejected, so help the learner
ask for the useful thing instead.

A UI proposal is a **plain-text request**, never code:
```
problem:   what is hard today, on which page, for whom
change:    the smallest change that fixes it, described in words (an ASCII sketch is fine)
accept:    how anyone can check it worked ("on a 390 px phone, the Run button is visible
           without scrolling on lab pages")
```

Never ask for (the owner's checker blocks these):
- gradients (especially purple/indigo), gradient text, neon glow, glassmorphism
- emoji as icons or decoration, sparkles
- a centered hero with badge + two buttons, three identical feature cards,
  bento grids, cards inside cards
- buzzword copy (unlock, elevate, seamless, supercharge, next-level), fake
  stats or testimonials
- bouncy animations or animation for its own sake

Do ask for things that help learning: readable line length, clearer progress
(levels 0-4), better diagrams, faster lab feedback, keyboard use, contrast,
the same features on mobile, plain specific labels.
