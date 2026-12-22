# Worker brief: Interview rounds track (from-scratch learning platform)

You write lessons for the "Interview rounds" track of a from-zero learning site.
Repo (shared folder, many writers): /mnt/project-files/from-scratch
Your track folder: content/tracks/interview-rounds/ (track.yaml and README.md exist; do not edit them)

## Hard rules
- Write ONLY inside your assigned lesson folders and their solution files
  /mnt/project-files/rounds-verify/solutions/<lesson-folder>.yaml. Nothing else in the repo.
- Never run git. Never call any mcp__hearthbot__ tool. English only.
- dockerd is already running in this machine (`docker ps` works); ubuntu:24.04 and postgres:17 are pulled.
  If `docker ps` fails, start it: `(nohup dockerd >/tmp/dockerd.log 2>&1 &); sleep 8`.
- d2 0.7 is at /usr/local/bin/d2: every .d2 must compile (`d2 file.d2 /tmp/x.svg`).

## Read first (in this order)
1. docs/CONTRACT.md and docs/STYLE-EXPLAIN.md (the owner's style rule: "massive library, detailed steps,
   detailed caveman explanations" with the notebook/ofstream example).
2. content/tracks/interview-rounds/README.md (THIS track's rules: Learn subsections 1-8, cast, scale, labs).
3. content/tracks/linux/06-linux-permissions/ (all 5 files): the reference lesson for tone and shape.
4. learner-kit/claude/skills/round-rubrics/SKILL.md and rubrics.md: the scale and the rubric for your rounds.
   Your rubric tables must use these dimensions and anchors.
5. learner-kit/claude/commands/mock-interview.md: how the practice command runs (No-AI vs AI-pair rules).
6. /mnt/project-files/research/interview-trends-2026.md: the ONLY source for company facts. Quote dates, and keep
   "small sample" / "unverified" labels where the research has them. Do not add company facts from memory.
7. /mnt/project-files/rounds-verify/LESSON-IDS.md: every lesson id + title in the other tracks. Link the lessons
   your round draws on as [Title](/lessons/<id>) (only ids from this list). Open a few of those lessons to stay
   consistent with what they teach.
8. A lab from the System design track for the design-lab shape: content/tracks/system-design/01-sd-rounds-framework/lab.yaml
   (we use our own helper `roundcheck` instead of `labcheck`).

## Each lesson = 5 files in content/tracks/interview-rounds/NN-<id>/
- lesson.md: frontmatter (id, title, track: interview-rounds, level per README, minutes, prerequisites
  (ir- lesson ids before it, or lesson ids from other tracks in LESSON-IDS.md), skills (kebab-case ids, start
  them with `round-` e.g. round-break-fix-scoping), interview_modes: [no-ai, ai-pair]).
  Sections exactly: ## Why it matters / ## Picture (![diagram](diagram.d2)) / ## 💡 Understand it simply /
  ## Learn / ## Do it / ## Check yourself / ## Interview angle.
  - Understand it simply: 🏠 **Real-life picture.** + term = thing list; options table in a code block;
    🎬 **What happens in the round, step by step.** a full trace in a code block (left: [mm:ss] + what
    was said/done, right: state after it: scorecard notes, time left, tests passing, open questions);
    EVERY exchange through the end of the round; closing "What if ..." line. Long is fine.
  - Learn: 1500-2500 words, the 8 numbered ### subsections from the README, in order. The worked round
    (subsection 7) is a realistic transcript with timestamps and the scorecard it earned, with evidence.
  - Use the cast: Ravi (candidate), Anu, Kumar (SRE interviewer), Priya (hiring manager), Meena (HR);
    invented companies TiffinBox, Kaveri Cloud, CampusCart. Indian context (campus drives, LPA, notice period).
- diagram.d2: one clear diagram of the round (flow, time plan, or scoring); d2 must compile.
- lab.yaml: see the README lab rules. Every lab: id `<lesson-id>-lab`, kind, env, title, setup that
  apt-installs what it needs and writes roundcheck with
      cat > /usr/local/bin/roundcheck <<'ROUNDCHECK'
      PLACEHOLDER
      ROUNDCHECK
      chmod 755 /usr/local/bin/roundcheck
  then run `python3 /mnt/project-files/rounds-verify/sync_roundcheck.py <lesson-dir>` to fill in the real helper
  (read /mnt/project-files/rounds-verify/roundcheck.py for its commands: num, eq, has, sections, order, words,
  count, io, test). Then scenario files under /lab, hidden tests under /var/lib/lab-check/, visible sample
  tests under /lab/tests/. 4-7 steps, each with prompt, hint, check (and rubric: list for design-ish steps).
  Mix: at least half the steps must have a real, machine check (numbers, exact answers, tests that run code);
  at most one rubric-only step (rubric, no check). Checks must not be passable by an empty or junk file
  where that is avoidable (e.g. require exact computed values, specific identified lines, passing tests).
  Checks must not leak the answer (the repo is public): compare with literal expected values, never run
  the reference solution inside the check.
- quiz.yaml: 6-8 questions, mcq/short/order mixed, MCQ answers spread over 0-3.
- interview.md: 4-6 `### Q:` with `**Mode:** no-ai|ai-pair`, model answer, `**Follow-ups:**` list; at least one ai-pair.

## Verify (all must be true before you report)
1. Reference solution in /mnt/project-files/rounds-verify/solutions/<lesson-folder>.yaml
   (`steps:` one bash string per step, `null` for a rubric-only step; break-fix adds top-level `solution:`).
2. `python3 /mnt/project-files/rounds-verify/run_lab.py <lesson-dir> -v` prints PASS: setup works, each check
   FAILS before its solution and PASSES after, and every check passes again in the final state.
   Also sanity-test one wrong answer by hand for checks that could be gamed.
3. `cd /mnt/project-files/from-scratch && python3 .claude/scripts/content_check.py --track interview-rounds`
   shows zero errors for your lessons (other workers' folders may still be missing; ignore their lines).
   Fix warnings for your lessons too.
4. d2 compiles each diagram.
5. Word count: lesson.md at least ~2500 words in total.

## Report back (your final message)
Per lesson: folder, lesson.md word count, lab kind + steps, run_lab result, anything unverified, and any new
lab field you used that is not in the contract (e.g. rubric, reveal tool, time_limit_minutes).
