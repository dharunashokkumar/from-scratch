# UI design: findings, never-do list, chosen direction

Written 2026-12-21 for the from-scratch web UI (`ui/templates`, `ui/static`).
This file wins over `.claude/skills/ui-design/SKILL.md` where they differ
(the skill says so). The checker `.claude/scripts/slop_check.py` enforces part
of it; the rest is for the `ui-reviewer` and for humans.

## 1. What "AI slop" means in UI (research, read 2026-12-21)

| Source | Main point for us |
|---|---|
| supercharge.design, "60 signs of AI slop in UI design" https://supercharge.design/blog/60-signs-of-ai-slop-in-ui-design | Seven families: colour (purple/indigo gradients, cream backgrounds, glow, coloured left borders, low-contrast dark mode), type (Inter, thin oversized headlines, random italics, centred text, light grey on white), layout (badge + centred headline + two buttons, bento grids, three identical feature cards, same emphasis everywhere), cards (containers with no job, cards in cards, same radius/shadow on everything), over-decoration (eyebrow labels, pills, decorative numbering, fake status dots, sparkles, emoji as icons, glassmorphism, scroll fade-ins), imagery (3D blobs, placeholder avatars), copy (buzzwords, em dashes, "not X, it's Y", fake stats and testimonials, describing self-explanatory UI). Their note: cards, badges and icons are fine when they have a job. |
| dev.to (Alan West), "How to fix the AI-generated look in your frontend" https://dev.to/alanwest/how-to-fix-the-ai-generated-look-in-your-frontend-1ahh | The look is the training-data average: indigo/slate tokens, centred hero then features/social proof/pricing/FAQ, `rounded-2xl shadow-lg` cards, Inter everywhere, "Empower your team" copy. Fix: remove the defaults from the toolchain so nobody can fall back on them; one component vocabulary for the whole site (borders and contrast instead of radius and shadow); lint for banned patterns in CI. |
| dev.to (Alan West), "Why every AI-built website looks the same: blame Tailwind's indigo-500" https://dev.to/alanwest/why-every-ai-built-website-looks-the-same-blame-tailwinds-indigo-500-3h2p | Purple is a leftover placeholder colour that fed back into training data. Fix: exact hex values, a named reference, an explicit font and an explicit layout. |
| Kosta Canatselis, "Spot the slop: a UI designer's guide to fixing AI defaults" https://world.hey.com/kostac/spot-the-slop-a-ui-designer-s-guide-to-fixing-ai-defaults-4c448c9c | Name colour tokens by job, not look. Break "uniform everything": the main element is bigger, the rest recedes. Design empty, loading and error states on purpose. Motion only where it helps. |
| yage.ai, "LLM UI smells: a two-step audit" https://yage.ai/share/llm-ui-smells-two-step-audit-en-20261212.md | Eight smells incl. uppercase mono labels above headings, emoji in navigation, developer instructions leaking into UI text, fake "verified" pills and always-green dots. Key warning, the "second-order taste trap": once purple is banned, generators converge on cream background + serif headings + mono subtext + terracotta/sage accent. Bans alone do not fix it; you need a positive direction. |
| refero design skill, "anti-ai-slop" reference https://raw.githubusercontent.com/referodesign/refero_skill/f78b4eccf112d7a179b92afeafdd7e8684560ac2/references/anti-ai-slop.md | Each banned pattern paired with an alternative: cards only for interactive containers, sections/dividers otherwise; left stripes only for status; pick one direction (technical, utilitarian, data-dense) and keep its traits instead of averaging references; no decorative one-word highlights in headlines. |
| Built In, "AI makes bad design look good enough" https://builtin.com/articles/ai-design-slop-era | Slop is "technically correct but generic": you cannot tell which product it is. Needs a point of view about this product and these users; vague error messages are part of it. |
| UX Collective, "How to de-slopify your designs" https://uxdesign.cc/how-to-de-slopify-your-designs-4c40c57c1dc9 | Diagnose specific elements, remove clutter first, then make deliberate choices (palette, type, one icon set), define the aesthetic with a reference. |
| UX Collective, "AI design isn't ugly, it's fluent" https://uxdesign.cc/ai-design-isnt-ugly-it-s-fluent-and-that-s-the-problem-131b2f4eb78c | Iterating with a generator converges on the template (centred hero, bold headline, two buttons, rounded cards on a soft gradient). Precision work needs a human design decision first. |

Takeaway: remove the defaults, and replace them with a direction that comes
from this product (a study tool for one kind of learner), not from "a nice
website".

## 2. Never do (enforced in this UI)

Hard (any one is a reject):
1. Gradients of any kind; gradient text; purple, indigo, violet or fuchsia anywhere.
2. Glow, neon, glassmorphism (`backdrop-filter`), floating blobs, 3D shapes.
3. Emoji as icons or decoration. Only the lesson markers 💡 🏠 🎬 appear, and only inside the "Understand it simply" block. Check marks are drawn in SVG/CSS, not ✓ ✗ characters.
4. Marketing copy: unlock, elevate, seamless, supercharge, empower, next-level, effortless, world-class, "your journey", "AI-powered".
5. Fake numbers: no "10,000+ learners", no testimonials, no star ratings, no sample dashboards. Every number on a page comes from the database or the content library.
6. Bouncy or decorative animation, scroll fade-ins, hover lifts.

Soft (reviewer flags; keep only with a reason):
7. Centred hero with badge + headline + two buttons. Pages start left-aligned with the content the learner came for.
8. Three (or N) identical icon cards; bento grids; cards in cards; boxes around every section. Group with rules, spacing and headings. The only boxed things: the "Understand it simply" block, the ask panel, forms that do something, code.
9. `text-transform: uppercase` eyebrow labels and pill badges. Breadcrumbs and labels are sentence case.
10. Thick coloured left borders as decoration. Colour on an edge only when it shows state.
11. Inter/Roboto/Poppins as the identity, thin giant headlines, random italics, mono for ordinary UI text.
12. Shadows on cards. Surfaces are separated by 1px rules and background tone only.
13. Em dashes and "not X, it's Y" sentences in UI copy; intro paragraphs that repeat the heading; explaining obvious controls.
14. Second-order trap: no cream/ivory background, no serif display headings with mono kickers, no terracotta/sage accent.
15. Status dots that do not reflect real state. The agent dot is real (online/offline from the server).

## 3. Direction: a technical reference you study from

Positive anchors (not copied, used for traits): a Unix man page / reference
manual (dense, ruled, honest), a good engineering notebook (one ink colour,
tables, traces), Julia Evans-style "picture first" teaching (the diagram is
the biggest thing on a lesson page).

Traits we keep:
- Content first. Every signed-in page shows learner data or lesson text above the fold. No marketing on any page except a short, factual landing.
- One ink-blue accent with one job: things you can press or follow (links, the primary button, focus ring, current item). State colours (done, started, failed) are separate and only mean state.
- Density where it helps: the dashboard is a table-like overview (skills matrix, per-lesson track paths, recent results), not a grid of cards.
- Reading pages are calm: wide column, 18px text, 1.7 line height, big diagram. (Owner, 2026-12-22: wide body, one shared right edge, nothing scrolls sideways.)

### Type

System sans for text (`-apple-system, BlinkMacSystemFont, "Segoe UI Variable Text", "Segoe UI", "Noto Sans", Ubuntu, Cantarell, "Helvetica Neue", Arial, sans-serif`), a mono stack for code and identifiers only (`"JetBrains Mono", "Cascadia Mono", "SF Mono", ui-monospace, Menlo, Consolas, "DejaVu Sans Mono", "Liberation Mono", monospace`). No web fonts, nothing downloaded. Tabular figures for numbers.

Scale, ratio 1.25 on a 16px root (body text is 17px):

| token | size | use |
|---|---|---|
| `--t-small` | 0.8125rem (13px) | meta, table headers, captions |
| `--t-ui` | 0.9375rem (15px) | buttons, nav, code |
| `--t-body` | 1.0625rem (17px) | body text (16px under 560px) |
| `--t-h3` | 1.25rem (20px) | sub-headings |
| `--t-h2` | 1.5625rem (25px) | lesson section headings |
| `--t-h1` | 1.953rem (31px) | page titles (2.441rem on the landing) |

Weights: 400 text, 600 labels, 700 headings. Headings tighten to -0.01em. No light weights.

### Colour (light / dark)

| token | light | dark | job |
|---|---|---|---|
| `--bg` | `#f4f5f6` | `#0f1114` | page |
| `--paper` | `#fcfcfd` | `#171a1e` | raised surfaces: ask panel, simply block, inputs |
| `--ink` | `#16181b` | `#e3e5e8` | text (15.8:1 / 13.9:1) |
| `--ink-2` | `#4f5660` | `#a1a8b2` | secondary text (6.9:1 / 7.4:1) |
| `--rule` | `#d8dce0` | `#2a2f35` | dividers |
| `--rule-strong` | `#b4bac2` | `#414850` | control borders |
| `--code-bg` | `#eceef1` | `#1d2126` | code blocks |
| `--accent` | `#1f4fb8` | `#8cb0ff` | links, primary button, focus, current item (7.3:1 / 8.6:1) |
| `--accent-bg` | `#e6ecf8` | `#1b2742` | selected/current backgrounds |
| `--ok` / `--ok-bg` | `#1b7a3c` / `#e2f1e7` | `#62c486` / `#13281b` | completed, passed |
| `--prog` / `--prog-bg` | `#8a5800` / `#f8edd5` | `#e2b257` / `#2c230f` | started, queued, partly |
| `--bad` / `--bad-bg` | `#b42318` / `#f9e5e3` | `#ff8a7a` / `#331814` | failed, wrong answer |

Dark mode is a real theme (same tokens, checked contrast), chosen by the
system setting or by the footer toggle (stored in `localStorage`, applied by
`theme.js` before first paint). No glow, no pure black.

### Layout

- Container: max 92rem (one-column pages 68rem, centred), side padding 2rem (1rem under 560px).
- Lesson: two columns from 1000px: main column (text, boxes and diagram all use its full width) and an 18.5rem sticky rail with "On this page" and the ask panel. One column below that; the rail moves under the lesson, TOC becomes a wrapped row under the title.
- Dashboard: "Continue" band across the top, then main (tracks as per-lesson paths, recent results) and a 22rem side column (skills matrix, learner agent, tutor requests). One column under 960px.
- Track page: a numbered vertical path, one stop per lesson.
- Spacing scale: 4, 8, 12, 16, 24, 32, 48, 64px.

### Components

- Radius 4px everywhere it is used (buttons, inputs, code, the two boxed panels). No shadows.
- Buttons: default = paper fill + `--rule-strong` border. Primary = accent fill, at most one per view. Danger = red text, red border on hover.
- Status: small rectangular label with text (done / started / not started / passed / failed), state colour on a tinted background. Never colour alone.
- Tables for anything with columns (results, tokens, tests). Hairline rules, no zebra.
- Code: wraps (`pre-wrap`), never scrolls sideways, 14px in lessons, line-height 1.6, tab-size 4. Inline code tinted, no border.
- "💡 Understand it simply": the one boxed reading block on the lesson page. Paper background, 1px border, its own heading bar, 18px text, line height 1.7, the 🏠 / 🎬 lines set as sub-heads, code traces that wrap.
- Focus: 2px accent outline with 2px offset on every interactive element. Skip link.
- Motion: none, apart from the browser's own smooth scroll when reduced motion is not requested.

### Copy

- Plain, specific, short. Say the concrete thing: "6 of 20 done", "Next: File permissions and ownership".
- Sentence case everywhere. No exclamation marks. No em dashes.
- Empty states say what to do next in one line.
- Errors say what happened and what to do.
- Never describe the product with adjectives; describe what a lesson contains.
