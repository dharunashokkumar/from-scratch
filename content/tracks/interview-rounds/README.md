# Interview rounds track: authoring and lab conventions

The shared format is in docs/CONTRACT.md and the explanation style in
docs/STYLE-EXPLAIN.md. This file adds the rules for this track. Builder Claude
Code: follow these when you add or edit a lesson here.

## Who it is for
A B.Tech CSE student in India aiming at backend, DevOps and SRE roles at Indian
IT companies (campus drives, TCS NQT style tests), startups, and big product
companies. The other tracks teach the subjects (Linux, DSA, networking, DBMS,
Docker, system design...). This track teaches **the rounds themselves**: what
each round tests, how it is scored, how it runs, how people fail it, and what a
strong performance looks like, minute by minute.

## Lessons
- Folder `NN-<id>`, id starts with `ir-`, order in `track.yaml`.
- Levels: 0 = lessons 01-04 (how hiring works, modes, integrity, screens),
  1 = 05-11 and 18 (single-skill rounds, stories, offers),
  2 = 12-16 (rounds on real code and broken systems), 3 = 17 and 19.
- Plain English, short sentences, picture first. Explain every new word the
  first time. The owner wants a massive, detailed library: no short notes.
- `## 💡 Understand it simply` right after `## Picture` (docs/STYLE-EXPLAIN.md):
  `🏠 **Real-life picture.**` with a term-to-picture list
  (`- term = thing in the picture (what it does)`), an options table in a code
  block (round variants, modes, or scoring levels), `🎬 **What happens in the
  round, step by step.**` with a full trace in a code block (left: minute and
  what was said or done, right: the state after it: what the interviewer has
  written on the scorecard, time left, tests passing, what is still open; every
  exchange, including the one where the round ends), and a closing "What if ..."
  line with the classic mistake and its cost.
- `## Learn` is long and step by step (roughly 1500-2500 words). Every round
  lesson uses these numbered `###` subsections, in this order:
  1. Where you meet this round (Indian campus, startups, big tech; company
     claims only from /mnt/project-files/research/interview-trends-2026.md, with
     the date and "small sample" / "unverified" where the research says so)
  2. What it tests and how it is scored: the rubric table (dimensions, what a
     1 and a 4 look like) taken from
     `learner-kit/claude/skills/round-rubrics/rubrics.md`, plus the round's caps
  3. How the round runs, minute by minute (time plan)
  4. In No-AI mode
  5. In AI-pair mode (or why this round is always No-AI)
  6. Common failure patterns: numbered, each with what it looks like, why it
     costs points, and the fix
  7. A full worked round: a realistic transcript with timestamps
     (`[mm:ss] I:` interviewer, `[mm:ss] C:` candidate) and a strong answer
     traced step by step, then the scorecard it earned with evidence
  8. How to prepare: links to the lessons in other tracks this round draws on,
     as `[title](/lessons/<lesson-id>)`, and the practice command
     `/mock-interview <round> no-ai|ai-pair` from the learner kit
- The scoring scale is the one in the learner kit's round-rubrics skill:
  1 not shown or wrong, 2 partial or prompted, 3 solid (hire bar), 4 strong.
  `overall` = mean of scored dimensions; verdict "pass" needs overall >= 3.0 and
  no dimension at 1; "borderline" >= 2.5. Never invent another scale.
- The 12 mock round names (keep these spellings): dsa-oa, machine-coding,
  bug-squash, integration, code-review, break-fix, incident, nalsd, scripting,
  defend-project, behavioral, rapid-fire.
- Cast, reused across the track: Ravi (the candidate in most examples, final-year
  B.Tech CSE), Anu (his friend, also interviewing), Kumar (an SRE who interviews
  people), Priya (a hiring manager), Meena (an HR partner). Companies in examples
  are invented (TiffinBox, a food-delivery startup in Bengaluru; Kaveri Cloud, a
  mid-size infra company; CampusCart). Real company names appear only in the
  "Where you meet this round" facts, with their source date.
- Every number stated as a fact must be right; label estimates as estimates.
- `diagram.d2` (d2 0.7) embedded as `![diagram](diagram.d2)` under `## Picture`.
- `interview.md` has at least one `ai-pair` question next to the `no-ai` ones.
  Here the questions are meta-questions about the round ("how would you use the
  AI in a bug-squash round?") and real questions from that round.
- Quiz: 6-8 questions, mixed types (mcq, short, order), MCQ answers spread over
  positions 0-3.

## Labs (lab.yaml)
Lab kinds and environments used in this track:

| kind | env | What the learner does | How it is checked |
|---|---|---|---|
| `design` | `docker:ubuntu-24.04` | Writes plans, scorecards, stories, reviews into `/lab/answers/` | `roundcheck` (numbers in range, exact answers, headings, order, word counts) + a `rubric` list per step for self-scoring |
| `terminal` | `docker:ubuntu-24.04` | Writes code (C++ or Python, stdlib only) for a round's task | `roundcheck io` (stdin/stdout tests with a time limit) or `roundcheck test` (hidden Python tests) |
| `sql` | `docker:postgres-17` | Writes queries saved as views | psql compares the view with literal expected rows (DBMS track rules) |
| `break-fix` | `docker:ubuntu-24.04` | Fixes a broken service under a timer and writes notes | user-side curl check + notes headings |

Rules:
- The learner's shell is root in a throwaway container, workdir `/lab`.
- `setup:` runs once as root with `bash -e` in `/lab`, online. It apt-installs
  what the lab needs (`python3`, plus `g++` for C++ labs, `curl` and `procps`
  for break-fix), then writes the `roundcheck` helper with
  `cat > /usr/local/bin/roundcheck <<'ROUNDCHECK' ... ROUNDCHECK` and
  `chmod 755` it. The helper text must be byte-identical in every lab (canonical
  copy and a sync script live outside the repo in /mnt/project-files/rounds-verify/).
  The container goes offline after setup.
- Hidden tests go to `/var/lib/lab-check/`; a visible copy of the sample tests
  goes to `/lab/tests/` so the learner can run the same command before asking
  for a check.
- `check:` runs as root with `bash -c` in `/lab`, 60 s timeout. Exit 0 = pass.
  Checks read files and run tests; they never read shell history.
- Steps are cumulative and every check must still pass in the FINAL state.
- Every step has `hint:`. Design steps also have `rubric:` (what a strong answer
  contains; field requested in docs/requests/content-interview-rounds.md).
- Labs that simulate a live round use a `reveal` tool written by setup
  (`/usr/local/bin/reveal <topic>`), which prints the fact an interviewer would
  give when asked (incident round, screening). A reveal never prints the answer.
- A step that is rubric-only (self-scored, nothing a script can check) has
  `rubric:` and no `check:`; keep these to at most one per lab.
- Reference solutions are NOT in the repo (it is public). They live in
  /mnt/project-files/rounds-verify/solutions/<lesson-folder>.yaml
  (`steps:` one bash string per step, `null` for a rubric-only step;
  `solution:` for break-fix).

## Test
`python3 /mnt/project-files/rounds-verify/run_lab.py content/tracks/interview-rounds/*/`
runs every lab in a fresh container: setup -> offline -> per step: check fails ->
solution -> check passes -> final-state pass.
`python3 .claude/scripts/content_check.py --track interview-rounds` must report
zero errors.
