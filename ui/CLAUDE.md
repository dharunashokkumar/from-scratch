# ui/ (builder)

Go html/template + htmx. No React, Tailwind, Node build or CDN.

- **No AI slop** (owner's standing rule): follow `.claude/skills/ui-design/SKILL.md`
  and `docs/requests/ui-design.md`. `python3 .claude/scripts/slop_check.py --changed`
  must show 0 errors, and `/ui-review` must PASS (screenshots at 1280 and 390 px).
- Pages compose partials; htmx requests get fragments only.
- Lesson pages render the `## 💡 Understand it simply` section prominently: it is the
  heart of each lesson (see docs/STYLE-EXPLAIN.md). Its code blocks stay monospace.
- Nothing scrolls sideways (owner's rule): code wraps, diagrams fit the column (the
  server re-lays wide ones top-down), and boxes and text share the same right edge.
- Wide pages (`--page`, `--page-text` in app.css), tinted neutrals, one accent, state colors
  for pass/fail and levels 0-4, visible focus states, contrast >= 4.5:1.
- Never mark user, learner or proposal text as `template.HTML`.
- Accessibility: one h1, labels on inputs, alt/title on diagrams, keyboard works.
