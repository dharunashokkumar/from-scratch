# Aptitude verify kit (outside the public repo on purpose: holds the answers)

- labs/<folder>.yaml   answer specs: question, options, answer, accepted forms, hint,
                       worked solution, and `verify` (a second, independent computation)
- tools/build_lab.py   spec -> content/tracks/aptitude/<folder>/lab.yaml (hashed checks);
                       refuses a key its verify expression disagrees with
- tools/run_lab.py     runs setup + every check like the platform: blank fails, wrong
                       fails, key and accepted forms pass, all pass in the final state
- tools/aptlib.py      answer normalisation + hash (same rules as the bash helper)
- blind/               independent re-solve (2026-12-21): set-*.md questions without
                       answers, answers-*.json from four checkers that never saw the keys,
                       key.json. Result: 495/496 matched (282 lab + 214 quiz); the one miss and
                       nine other flagged items were "order" quiz questions with two valid
                       orders. Those 10 were rewritten (not re-solved blind).
