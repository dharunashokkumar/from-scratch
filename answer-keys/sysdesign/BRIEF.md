# Brief: System design track lessons (from-scratch learning platform)

You write lessons for the System design track of a self-evolving interview-prep site.
Repo (shared folder, many writers): /mnt/project-files/from-scratch
Your folder: content/tracks/system-design/NN-<lesson-id>/ for the lessons assigned to you ONLY.
Reference solutions: /mnt/project-files/sysdesign-verify/solutions/NN-<lesson-id>.yaml (outside the repo).

## Hard rules
- Do NOT run any git command. Do NOT edit files outside your lesson folders and your solution files.
  (If you think the track README, track.yaml or labcheck.py needs a change, say so in your final message.)
- Do NOT call any mcp__hearthbot__ tool. Your final message is your report to the session that started you.
- English only. Plain short words. No emoji except the required 💡 🏠 🎬 markers.
- The learner wants a MASSIVE, DETAILED library with "caveman" explanations. Never write short notes.
- No AI-slop phrasing: no "delve", "in today's fast-paced world", "it's important to note", "seamless",
  "robust" as filler, "Let's dive in", no rhetorical questions as headings. Plain, concrete, numbers.
- Every number stated as a fact must be correct (latency, defaults, limits). Label estimates as estimates.

## Read first (in this order)
1. /mnt/project-files/from-scratch/docs/CONTRACT.md (format, files per lesson)
2. /mnt/project-files/from-scratch/docs/STYLE-EXPLAIN.md (the required "Understand it simply" section)
3. /mnt/project-files/from-scratch/content/tracks/system-design/README.md (track + lab conventions)
4. The reference lesson, ALL five files: content/tracks/system-design/06-sd-caching/
   (lesson.md, diagram.d2, lab.yaml, quiz.yaml, interview.md) and its solution
   /mnt/project-files/sysdesign-verify/solutions/06-sd-caching.yaml. Copy its shape exactly.
5. /mnt/project-files/research/interview-trends-2026.md, section 3 (how SRE/backend design rounds are scored).
6. track.yaml in the same folder for the lesson ids and order.

## Each lesson = 5 files (+ solution)
- lesson.md: frontmatter (id, title, track: system-design, level, minutes, prerequisites (lesson ids
  of earlier sd- lessons; may also name lessons in other tracks: check ids with
  `grep -rh '^id:' /mnt/project-files/from-scratch/content/tracks/*/*/lesson.md`), skills, interview_modes: [no-ai, ai-pair]).
  Levels: 0 = lessons 01-03, 1 = 04-08, 2 = 09-14, 3 = 15-20.
  Sections in this order: `## Why it matters`, `## Picture` (with `![diagram](diagram.d2)`),
  `## 💡 Understand it simply`, `## Learn`, `## Do it`, `## Check yourself`, `## Interview angle`.
  - Understand it simply: `🏠 **Real-life picture.**` one everyday analogy mapping every moving part;
    then a list `- term = thing in the picture (what it does)` (at least 5 lines); an options/variants
    table in a code block; `🎬 **What the system does, step by step.**` a code-block trace with the event
    on the left and the EXACT state after it on the right (counters, queue contents, versions, cache
    contents, tokens left...), every round including the one where it stops, with concrete names
    and numbers; the section ENDS with one "What if ..." line (classic mistake and its effect).
  - Learn: 1200-2000 words. Numbered `### 1. ...` subsections, numbered walkthroughs, worked examples
    with real arithmetic, at least one trade-off table, and a closing subsection on how to talk
    about this topic in a design round. Cast: Ravi's food-delivery app TiffinBox (Bengaluru,
    2 million users), Anu's notes API, Kumar on the SRE team. Indian context where natural
    (UPI, IPL spikes, Diwali sales, Bengaluru to Mumbai latency ~20-30 ms RTT, to US ~200-250 ms).
- diagram.d2: must compile with d2 0.7: `d2 diagram.d2 /tmp/x.svg` (d2 is in /usr/local/bin).
- lab.yaml: env docker:ubuntu-24.04, kind terminal (Python code labs) or design (estimates + notes).
  Setup starts with the standard preamble copied from 06's lab.yaml (apt line, mkdir, the
  `cat > /usr/local/bin/labcheck <<'LABCHECK'` ... `LABCHECK` block, chmod). You may leave the
  heredoc body empty and run `python3 /mnt/project-files/sysdesign-verify/sync_labcheck.py <your lesson dir> [...]` to fill it
  (pass only YOUR lesson dirs; it touches only the LABCHECK block; never hand-edit the block).
  Then starter files in /lab (functions raising NotImplementedError with clear docstrings),
  hidden tests in /var/lib/lab-check/test_*.py with functions named test_step1_..., test_step2_...
  (assert messages explain what is wrong in plain words), and a visible copy in /lab/tests/.
  Checks: `labcheck test /var/lib/lab-check/test_x.py stepN`, `labcheck num FILE KEY MIN MAX`,
  `labcheck sections FILE HEAD...`, `labcheck has FILE TEXT...` (see labcheck.py for exact behaviour).
  Rules: 4-6 steps; Python 3.12 stdlib only; inject clocks / randomness, never really sleep;
  a check that needs a server starts the learner's file itself on a private port (e.g.
  `python3 /lab/app.py --port 18081 & pid=$!; sleep 1; curl ...; r=$?; kill $pid; exit $r`);
  steps are cumulative and EVERY check must still pass after ALL steps are done (later steps add,
  never change what earlier tests expect); every step has `prompt` and `hint`; design steps also
  have `rubric:` (list of strings: what a strong answer contains). Numeric answers: give a
  tolerance that accepts reasonable rounding (state the rounding rule in the prompt).
  No `solution:` in lab.yaml; put solutions in the solutions file as `steps: [bash, ...]`, one per step.
- quiz.yaml: 6-8 questions, types mcq/short/order. Every q, option, explain and short answer is a
  quoted string. MCQ correct answers spread over indices 0-3 (not all 1). Short answers must be one
  exact token (number or word) and the question says how to round/format.
- interview.md: 4-6 `### Q:` blocks; each has `**Mode:** no-ai` or `**Mode:** ai-pair`, a full model
  answer (numbers, trade-offs, failure handling), and `**Follow-ups:**` list with short answers in
  parentheses. At least one ai-pair question: review an AI-written design or code with planted flaws,
  name each flaw, give the fix and say how you would verify it.

## Verify before you report (all must pass)
1. `cd /mnt/project-files/from-scratch && python3 .claude/scripts/content_check.py --track system-design`
   -> zero errors for YOUR lessons (warnings about other lessons not written yet are fine).
2. `d2` compiles every .d2 file of yours.
3. `python3 /mnt/project-files/sysdesign-verify/run_lab.py -v <your lesson dirs>` -> PASS for each.
   It runs: setup (online), network off, per step: check FAILS, solution, check PASSES, then a
   final-state pass of all checks. Docker daemon is running already (if `docker info` fails,
   start it: `(dockerd > /tmp/dockerd.log 2>&1 &)`). Remove only containers you started.
4. Re-read each lesson.md once for: correct facts and arithmetic, trace states that really
   follow from each event, the closing "What if" line, no slop.

## Final message (report)
Per lesson: id, word count of lesson.md, lab kind and number of steps, run_lab result, anything you
could not verify (facts you were unsure of), and any change you think the README/labcheck needs.
