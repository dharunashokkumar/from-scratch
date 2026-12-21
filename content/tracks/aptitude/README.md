# Aptitude track: authoring and lab conventions

The shared format is in docs/CONTRACT.md and the explanation style in
docs/STYLE-EXPLAIN.md. This file adds the aptitude-track rules. Builder Claude
Code: follow these when you add or edit an aptitude lesson.

## Lessons
- Folder `NN-<id>`, id starts with `aptitude-`, order in `track.yaml`.
- Sections: OA strategy and speed math (01-02), quantitative (03-12),
  logical reasoning (13-18), data interpretation (19), verbal (20-21),
  full mock OA (22).
- Levels: 0 = first steps (01-04, 13, 14), 1 = core OA topics (05-10, 15, 17, 20, 21),
  2 = harder OA topics (11, 12, 16, 18, 19), 3 = the timed mock (22).
- The learner is a B.Tech student starting from zero. Plain English, short
  sentences, every new word explained the first time, Indian everyday examples
  (rupees, kilometres, trains, mess bills, cricket). Concrete names and numbers
  (Ravi, Anu, Kumar, Priya, Meena).
- Every lesson has `## 💡 Understand it simply` right after `## Picture`:
  `🏠 **Real-life picture.**` with a `term = thing in the picture (what it does)`
  list, a shortcut/formula table in a code block, `🎬 **What you do, step by step.**`
  with one full worked problem traced line by line (left: the step you take,
  right: the numbers you hold after it, every round shown), and a closing
  "What if ..." line with the classic mistake and its wrong answer.
- `## Learn` is long and step by step (roughly 1300-2200 words): numbered `###`
  subsections, numbered steps inside every worked example, the fast OA shortcut
  next to the slow safe method, and a "Traps" list.
- Every lesson has `diagram.d2` (compiles with d2 0.7) embedded as
  `![diagram](diagram.d2)` under `## Picture`.
- `quiz.yaml`: 8-10 questions, mixed mcq/short/order, answers spread over the
  option positions. `interview.md`: 3-5 questions, at least one `ai-pair`
  (find the mistake in an AI's worked solution).
- Reading passages and sentences are original. Never copy from books, papers
  or prep sites.

## Labs (lab.yaml): practice sets
A practice set is a `terminal` lab on `docker:ubuntu-24.04`. One step = one
question. Setup writes the whole set to `/lab/questions.txt` and installs two
helpers:
- `answer <n> <value>` saves the learner's answer to `/lab/answers/qNN`.
- `lab-hash <n>` prints a salted SHA-256 fingerprint of the normalised answer.

Each step's `check` compares that fingerprint with the expected one, so the
public repo never contains the answers. Normalisation (same in bash and in the
builder): lowercase; drop spaces, commas and brackets; drop a leading `Rs`,
`Rs.` or the rupee sign, a trailing `%` and a leading `option`; drop leading
zeros; `12.50` -> `12.5`. Numeric answers are plain numbers without units,
fractions are `a/b` in lowest terms, option questions take the letter.

**Do not edit lab.yaml by hand.** Each lab is generated from a spec that holds
the real answers, worked solutions and a second, independent computation of
every answer. The specs and tools live outside the repo in the owner's verify
kit (`aptitude-verify/`: `labs/<folder>.yaml`, `tools/build_lab.py`,
`tools/run_lab.py`). To change a question: edit the spec, run `build_lab.py`
(it refuses a key that its independent check disagrees with), then
`run_lab.py` (empty answer fails, wrong answers fail, the key and its accepted
forms pass, all checks pass together at the end).

`time_limit_minutes` on a lab is the suggested time for the whole set (real OA
pace: about 1 minute per question). The mock OA (22) also names its sections in
the step prompts; section timers and negative marking need platform support,
requested in docs/requests/content-aptitude.md.
