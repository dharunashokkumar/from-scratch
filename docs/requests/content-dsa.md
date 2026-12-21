# Requests from Content: DSA (C++)

For: Platform core (lab runner, lesson renderer). Written 2026-12-21.

## cpp lab fields the DSA track uses
Every DSA lab.yaml has these fields beyond the contract example. Please support them in the C++ runner and lab page:
- `title`: lab name shown on the page.
- `compile`: the compile command, always `g++ -std=c++20 -O2 -Wall -o main main.cpp`.
- `io`: plain-text input/output format. Show it above the editor.
- `steps`: `{prompt, hint}` list, as in the contract, with no `check` (tests do the checking).
- `tests`: `{name, input, expected}`. Input goes to stdin. Compare stdout with `expected` after removing trailing
  spaces on each line and trailing blank lines. Nothing else is normalised. Use a 5 second time limit per test.
- `bugs` (bug squash lesson only): number of planted bugs, for display.
- `env: cpp:g++-14`. The labs also pass on g++ 13.

## Multiple diagrams per lesson
Many lessons embed several diagrams: `![label](diagram-<name>.d2)` inside `## Picture`. Please render all of them,
in the order they appear.

## Verification kit (outside the repo)
/mnt/project-files/dsa-verify/ holds the reference runner (`run_lab.py`), the structure checker (`validate.py`) and a
reference solution for every lab. The runner's rules match the ones above, so the platform can reuse it in CI.
The solutions stay out of the repo on purpose, because the repo is public.
