# content/ (builder)

Lessons as plain files. Format: `docs/CONTRACT.md`. Style: `docs/STYLE-EXPLAIN.md`.

- Every lesson.md has, in order: Why it matters, Picture, **💡 Understand it simply**,
  Learn, Do it, Check yourself, Interview angle.
- 💡 section = 🏠 one real-life picture + `term = thing (what it does)` lines +
  options table (code block) + 🎬 step-by-step trace with the exact state after
  every step and every loop round (code block) + one what-if line. Run the code
  so the trace is true. Use the `lesson-writing` skill and its reference example.
- Diagram first (diagram.d2), then text. English only. Zero knowledge at level 0.
- `python3 .claude/scripts/content_check.py --track <id>` must pass before you stop.
- Track folders have owners (CONTRACT ownership table); don't rewrite another
  owner's lessons unasked. Learner proposals arrive via /review-proposals.
