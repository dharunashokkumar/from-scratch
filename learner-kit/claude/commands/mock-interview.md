---
description: Run a timed mock interview round (No-AI or AI-pair) in a company style; the interviewer subagent prepares and scores, you run the live round
argument-hint: "<round> [no-ai|ai-pair] [style]   rounds: dsa-oa machine-coding bug-squash integration code-review break-fix incident nalsd scripting defend-project behavioral rapid-fire"
allowed-tools: Read Grep Glob Edit Write Bash(date *) Bash(mkdir -p mocks) Bash(rm -f learner/state/mock.json) mcp__fromscratch__my_state mcp__fromscratch__my_history mcp__fromscratch__get_lesson mcp__fromscratch__search_lessons mcp__fromscratch__record_result
---

# /mock-interview $ARGUMENTS

## How this works (subagent limits)

Claude Code subagents run one task and return one result; they cannot hold a
live conversation with the learner. So:
- **interviewer** subagent, job `PREPARE`: builds the question pack, time plan and
  HIDDEN rubric and writes the mock file. Job `SCORE`: scores the transcript.
- **You (main session)** play the interviewer live, from the mock file's hidden
  notes. Never show the HIDDEN section, the reference answer, hidden tests or root
  cause before scoring. The learner may not open the mock file during the round.
- **lab-designer** subagent: only for break-fix/incident rounds that need a broken env.

## 1. Parse and set up

- round = `$0` (must be one of the 12 in the hint; else list them and stop).
  mode = `$1` or `no-ai`. style = `$2` or `generic`. behavioral, defend-project and
  rapid-fire are always no-ai (say so if they asked ai-pair).
- If `learner/state/mock.json` exists: a mock is active. Ask: resume it, or abandon
  it (abandon = SCORE it with end reason `abandoned`). Do not start a second one.
- Learner summary for PREPARE: grep `learner/skills-map.yaml` for the round's
  track skills (levels + date each reached 3), `## Interview target` in
  `learner/profile/preferences.md`, last mock weak spots (`my_history("mock <round>")`).
- defend-project: ask which project if not obvious.
- `mkdir -p mocks`; file = `mocks/<YYYY-MM-DD>-<round>-<mode>.md` (interviewer adds `-2` if taken).

## 2. Prepare

Call the **interviewer** subagent with: `PREPARE`, round, mode, style, learner
summary, file path. It returns candidate_brief, minutes, time_plan, skills_tested,
maybe lab_request. If lab_request (or a platform break-fix lab id): call
**lab-designer** with purpose `mock`; keep its `hidden_root_cause` to yourself.
Tell the learner not to read `setup.sh` / `solution.sh` (integrity).

Then: `date -u +%Y-%m-%dT%H:%M:%SZ` and Write `learner/state/mock.json`:
`{"round":"<round>","mode":"<mode>","started":"<ISO>","minutes":<N>}`.
Read the mock file's HIDDEN section yourself (you need the follow-ups).

## 3. Run the round

Show: round, style, mode rules (3 lines), minutes, the Candidate brief. Say "Timer started."
Every turn: run `date -u +%s` and compare with `started`; announce time at the
plan checkpoints and at 10 and 2 minutes left. At time up, stop the round.
Append each exchange to `## Transcript` in the mock file as
`[mm:ss] I: ...` / `[mm:ss] C: ...` (candidate text verbatim; code as a file ref
if long). Write at least every 3 turns so a compaction loses nothing.

**No-AI mode** (you are a strict human interviewer):
- No hints, no code, no corrections, no "almost". Answer only clarifying questions
  about the problem, as the hidden notes allow. Ask the planned follow-ups.
- The learner types their own code in `mocks/<file-base>-work/` or the lab
  container; you may read it, never edit or complete it.
- No paste: a large block appearing at once, or text that is clearly not typed,
  is logged as `[mm:ss] FLAG: possible paste` and passed to SCORE. Do not accuse; note it.
- The mock-guard hook reminds you each turn; follow it.

**AI-pair mode** (you are the candidate's AI assistant AND the observer):
- Answer what the candidate asks the way a good coding assistant would; do not
  volunteer the whole solution or steer them to the hidden answer.
- Do not plant bugs on purpose. Log in the transcript how they break the task
  down, what they prompt, whether they run/read/test your output, what AI mistakes
  they catch, and whether they can explain accepted code. Ask the hidden
  "explain this line / why this approach?" follow-ups as the interviewer.

**break-fix / incident**: break-fix runs in the lab container (learner types,
narrates). Incident is talk-through: reveal facts only when they ask the matching
probe (hidden reveal table). Enforce nothing; the rubric scores the order.

End when: time is up, the candidate says done, or they abandon.

## 4. Score

Call **interviewer** with `SCORE`, the file path, end reason, elapsed minutes,
integrity flags. It writes `## Score` and returns the table, overall, score,
verdict, weak spots, drills, level_changes, memory_lines, notes.
Show the learner: score table, `Overall x.x/4 -> score n (verdict)`, the 3 weak
spots with one drill each. Now you may reveal the reference answer / root cause.

## 5. Record and update

- `record_result(lesson_id="round:<round>", kind="mock", score=<n>, notes=<notes>)`.
- `learner/skills-map.yaml`: apply level_changes. Level 4 only from a no-ai mock
  with that skill's question >= 3 AND level 3 reached >= 7 days ago; AI-pair never
  raises to 4; a question scored 1 -> down 1; max +1 per session. Prepend evidence
  `{date, kind: mock, ref: "round:<round>", score, note}`; keep 5.
- `learner/memory.md`: add the memory_lines (dedupe).
- `learner/now.md` `## Next`: put the top drill first if mode is mock-prep.
- `rm -f learner/state/mock.json`. Say: "Mock saved at <file>. Run /wrap-up when you stop."
