---
id: ir-integrity-proctoring
title: In-person and proctored rounds - etiquette, integrity, and what is allowed
track: interview-rounds
level: 0
minutes: 45
prerequisites: [ir-modes-and-scoring]
skills: [round-integrity-rules, round-asking-what-is-allowed, round-proctored-setup, round-tech-failure-recovery]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Because so many candidates now cheat with AI, companies have changed how
rounds run. More rounds happen in a room again, online tests watch your
camera and your tabs, and interviewers are told what signs to look for.
For an honest candidate this is mostly good news, but only if you know the
rules. Two people can do the same thing, say, look down at a sheet of paper,
and one gets a nod while the other gets flagged. The difference is whether
the thing was allowed, and whether they said it out loud.

This lesson teaches the rules of the room: what counts as cheating when AI
is banned (No-AI), what is fine when AI is allowed (AI-pair), how to ask
what is allowed without sounding guilty, how to set up your room, camera and
ID, how to behave at a whiteboard or on paper, what to do when you are stuck
or your internet dies, and why one integrity problem costs far more than one
bad round.

## Picture
![diagram](diagram.d2)

Read it from the top: before the round you find out the mode and ask about
anything unclear; on the day you set up the room, ID and camera; during the
round you say out loud what you are doing; when something breaks you tell
them at once. The red boxes are the places where an honest candidate can
still get flagged.

## 💡 Understand it simply

🏠 **Real-life picture.** A proctored round is your **semester exam hall**.
There is a hall ticket with your photo (ID check). There is an invigilator
walking up and down (the proctor, a person or software). There is a list of
what you may bring: a pen, a calculator in some papers, never your phone
(the allowed-items list). Some papers are **open book** (AI-pair: you may
use the book, but you must still understand what you write). Most are
**closed book** (No-AI). If the invigilator sees a chit in your pocket, it
does not matter that you never opened it: you are now "the one with the
chit", and every answer on your sheet is doubted. If the fan is too loud or
your pen stops working, you raise your hand and say so; you do not borrow
your neighbour's sheet.

- No-AI round = closed-book exam (only your head, paper if allowed)
- AI-pair round = open-book exam (the named tool is allowed, but you must explain every line)
- proctor = the invigilator (a person in the room, or software watching camera, screen and tabs)
- proctoring flag = the invigilator writing your roll number on a slip (it is not a verdict, but it follows you)
- allowed-items list = the round invite or the interviewer's rules (paper, docs, which tool)
- asking first = raising your hand before you open anything not on the list
- ID check = the hall ticket check at the door (photo ID, admit card, sometimes biometric)
- impersonation = someone else writing your exam (the most serious case of all)
- disclosure = saying out loud "I am looking at my paper", "the assistant wrote this part"

What each kind of action is, and what it costs:

```
action                                    No-AI round                AI-pair round              what to do
----------------------------------------  -------------------------  -------------------------  ------------------------------------
your own head, typing it yourself          ok                         ok                         just do it
paper and pen for rough work               ok only if allowed         ok only if allowed         ask if the invite does not say
official docs (cppreference, man pages)    ask first                  usually ok, ask if unsure   ask: "may I check the docs for syntax?"
the AI tool the company named              NOT ok (may disqualify)    ok, and you are scored     use it, then read, run, explain it
some other AI tool in another tab          NOT ok                     ask first                  ask before the round or before using it
notes, a friend, a second phone, overlays  NOT ok                     NOT ok                     never; leave them out of the room
saying "the AI wrote this" when it did     -                          ok, and expected           say it; ownership is scored
saying "I wrote it" when the AI did        NOT ok                     NOT ok (misrepresenting)   never
someone else taking the test for you       NOT ok, can end in a ban   NOT ok                     never; companies pause whole drives for this
```

🎬 **What happens in the round, step by step.** Anu's remote No-AI live
coding round at CampusCart, 45 minutes on a video call with a shared editor.
Kumar interviews. The invite said: "No AI tools, no outside help. Blank
paper for rough work is fine." The right column is Kumar's notes, the flags
the proctoring tool raised, and the time left.

```
[mm:ss] what was said or done                               state after it (Kumar's notes | flags | time left)
--------------------------------------------------------   ----------------------------------------------------------
[00:00] I: Hi Anu, can you show me your desk with the       notes: empty | flags: 0 | 45:00 left
        camera, then share your whole screen?
[00:30] C: (turns the laptop) Just a notebook and a pen.    notes: desk clear, phone not visible | flags: 0 | 44:30
        Her phone is face-down under the notebook.
[01:10] I: Problem: given order ids in time order, return   notes: problem given | flags: 0 | 43:50
        the first id that appears twice, or -1.
[02:00] C: Talks it through: a set, scan left to right,     notes: good approach, O(n) stated | flags: 0 | 43:00
        first id already in the set is the answer. O(n).
[06:00] C: Types the loop.                                   notes: steady progress | flags: 0 | 39:00
[09:40] Her phone buzzes. She lifts the notebook, reads      notes: "looked at phone 09:40" | flags: 1 (gaze away 6 s)
        the screen for 6 seconds, puts it back. Says nothing.                                            | 35:20
[10:00] I: Everything okay?                                  notes: waiting for her answer | flags: 1 | 35:00
[10:05] C: Yes, yes, sorry.                                  notes: "phone on desk, not mentioned" | flags: 1 | 34:55
[14:30] C: A 22-line block with a main(), input parsing     notes: "FLAG: possible paste 14:30" | flags: 2 | 30:30
        and edge cases appears in the editor at once.
[14:45] I: That came in very fast. Did you paste that?       notes: asking for an explanation | flags: 2 | 30:15
[14:50] C: No, I typed it.                                   notes: "denied; editor log shows one paste event"
                                                              | flags: 2 | 30:10
[15:30] I: Walk me through line 14, the cin.tie line.        notes: probing ownership | flags: 2 | 29:30
[16:10] C: I... always put that at the top, it is a          notes: "cannot explain pasted line" | flags: 2 | 28:50
        template.
[17:00] I: Let's stop the coding here. Any questions?        ROUND ENDS EARLY | Kumar writes: "integrity concern:
                                                              paste denied, phone not disclosed; recommend no hire;
                                                              send to recruiter" | 28:00 unused
```

Her algorithm was right and she found it on her own at 02:00. The round
was lost at 14:50, by the denial, not at 14:30 by the paste. What if Anu
had said at 14:45 "Yes, I pasted my usual input template from a file; I'm
sorry, I didn't know that was not allowed, let me delete it and type it"?
It would still be noted, but as a candidate who broke a rule and owned it at
once, and the round could have gone on to the 45th minute.

## Learn

### 1. Where you meet this round

This lesson is not one round. It is the set of rules that wraps every
round, and those rules have changed fast since 2025, mostly because of AI.

**Rounds moved back into rooms.** Google, Cisco and McKinsey added
in-person interview rounds; at one staffing firm, requests for in-person
interviews went from 5% to 30% (Axios, 2025-08-12). Google said it adds at
least one in-person round to check fundamentals (Pichai, June 2025, as
reported by Axios).

**Indian mass tests are in a centre or heavily watched.** TCS NQT is taken
in-centre only, at TCS iON centres (tcs.com, read 2026-12). At IIT
placements, test venues use biometric entry and restricted Wi-Fi, with
proctoring that uses motion sensing and tab-switch detection (Mint,
2025-11-27). Infosys postponed online tests and evaluations for more than
20,000 applicants for its Specialist Programmer and Digital Specialist
Engineer roles after impersonation and malpractice cases, and added
verification controls (People Matters, 2026-06-09). A 2026 article says
campus recruiters are shifting back to offline, pen-and-paper tests, but it
names no sources and gives no data, so treat it as weak (CareerIndia,
2026-11-18).

**Why: cheating is measurable.** In Gartner's surveys, 39% of
candidates said they used AI in their applications (4Q 2024, 3,290 people)
and 6% admitted interview fraud (2Q 2025, 3,000 people); Gartner predicts
that by 2028 one in four candidate profiles will be fake (Gartner,
2025-07-31). About a third of FAANG interviewers had caught a cheater and
81% suspected AI use (interviewing.io, 2025). One assessment company catches 7-25% of candidates
using GenAI where it is banned (Woven, in the Pragmatic Engineer, December
2024).

**The rules split into two worlds.** Amazon's internal guidelines say no
GenAI during interviews unless explicitly allowed, and that using it may
lead to disqualification; interviewers are told to watch for a candidate
reading, typing while answering, and eyes wandering (ITPro citing Business
Insider, 2025-03-14). Anthropic's own guidance says take-homes and live
interviews are without AI "unless we indicate otherwise" (read 2026-12). On
the other side, Meta piloted an AI-enabled coding round in October 2025,
Canva expects backend candidates to use AI since June 2025, and Google
reported a pilot round with Gemini allowed (2H 2026). PostHog allows AI in
its build day but bans it in the debugging session (handbook, read
2026-12). One loop can contain both kinds of round.

### 2. What it tests and how it is scored

There is no "integrity round" with its own score. Integrity works like a
**gate**: if it fails, the other scores stop mattering. But it does show up
inside the rubrics of other rounds, in these cells (from the learner kit's
`round-rubrics`):

| Rubric cell (round) | 1 looks like | 4 looks like |
|---|---|---|
| honesty (rapid-fire) | bluffs | says "not sure, I would check X" |
| ownership + honesty (defend-project) | cannot separate own work from AI/teammates | clear what they built, what AI wrote, limits admitted |
| verifying output (AI-pair) | accepts output unread | runs tests, reads diffs, checks edge cases before accepting |
| explaining choices (AI-pair) | cannot explain the code they accepted | owns every line, explains trade-offs, says what the AI got wrong |

The scale is the same as everywhere in this track: 1 not shown or wrong,
2 partial or prompted, 3 solid (hire bar), 4 strong. Overall is the mean;
"pass" needs overall >= 3.0 and no dimension at 1.

Two rules sit on top of the table:
- In a **No-AI** round (the kit's default mode), a large block of code that
  appears at once is logged as `FLAG: possible paste` in the transcript and
  passed to scoring. The kit never accuses; it records. Real interviewers
  and proctoring tools do the same: a flag is a question you will be asked.
- In real loops a proven integrity breach is not "a low score". It can be
  disqualification (Amazon's guidelines say it may be), a revoked offer, or
  a block on applying again (how long is company policy, rarely published).
  On campus, the placement cell may be told, and your college's rules apply.

### 3. How the round runs, minute by minute

Every proctored or in-person round has the same shape around the
technical part. Here is a remote proctored live round; an in-person day is
the same with a reception desk instead of a camera check.

```
T-3 days     read the invite: mode (No-AI / AI-pair), tools, paper, docs, ID, platform
T-2 days     ask about anything unclear, in writing, to the recruiter
T-1 day      test the platform link, camera, mic, internet; charge the laptop; plan a backup
T-30 min     room ready: door closed, desk clear, phone switched off and out of reach
T-10 min     join early; keep your photo ID next to you
00:00-03:00  ID and room check: show your face, your ID, your desk, share your screen
03:00-05:00  the interviewer states the rules; ask your last question now
05:00-40:00  the round itself: think aloud, say when you look at your paper
40:00-45:00  your questions; thank them; leave the call only when they end it
after        if anything went wrong (drop, noise, a flag), send a short factual email
```

In person: carry the call letter, a government photo ID and two pens,
reach early, and follow the hall's own rule for phones.

### 4. In No-AI mode

No-AI means **only your head**, plus anything the company has explicitly
allowed (often paper; sometimes official docs). Things that count as
cheating in a No-AI round, even if you think they are small:
- Any AI tool: a chat tab, an editor assistant, an "interview helper"
  overlay that listens and suggests answers, a phone on your lap.
- Another person: a friend off-camera, someone typing for you, someone
  taking the test in your place (impersonation; the Infosys case).
- Notes: sticky notes on the monitor, a prepared answer file, your own old
  code pasted in. "It's my own code" does not make a paste allowed.
- Searching the web for the problem.

Things that are fine but must be **said out loud**: looking down at your
rough-work paper ("I'm sketching the tree on paper"), going quiet to think
("give me thirty seconds to think"), and checking the clock.

When something is not on the list, **ask, and ask before you do it**. Good
lines:
- "Is it okay if I use paper for rough work? I'll hold it up to the camera."
- "I don't remember the exact syntax for a custom comparator. Can I check
  cppreference, or should I write it as pseudo-code?"
- "Would you like me to keep my camera on the keyboard while I type?"

Asking is never a red mark.

**Whiteboard and paper etiquette.** Write big, say each line as you write it,
and draw the input example before the code. On a video call, hold the paper
to the camera when you finish a part. Never write a full solution silently
and then present it: a live round exists to see you think.

**When you are stuck.** Say what you know and where you are stuck: "I have
the O(n squared) version; I think a hash set removes the inner loop, but I'm
not sure how to handle the -1 case." Then ask: "Can I take a minute?" or
"Is a hint okay?" A hint costs a little; cheating costs everything.

**When the tech fails.** Internet drop, power cut, frozen editor: rejoin
fast, then say exactly what happened and where you were ("my connection
dropped for about two minutes; I was in the middle of the loop"). If you
cannot rejoin within a few minutes, email the recruiter at once with the
time and the problem, and ask for a new slot. A drop you report is
nothing; a drop you hide looks like a gap where anything could have
happened.

### 5. In AI-pair mode

AI-pair means the company has named a tool you may use (a built-in
assistant, or "any AI tool"). You are scored on how you use it: the five
AI-pair dimensions (problem breakdown, prompt quality, verifying output,
catching AI bugs, explaining choices). The integrity rules here are
different, not absent:
- Use the tool **they named**. If they said "the assistant in the editor",
  ask before you open another one.
- Be open about what the AI wrote. "The assistant wrote this parser; I
  changed the error handling because it ignored empty lines" is a strong
  answer. Claiming you wrote it is misrepresenting your work, which is an
  integrity problem in any mode.
- You still may not bring in a person. AI-pair is not "anything goes".
- Take-homes that allow AI: note in the README which parts the AI wrote,
  and be ready to explain every line live.

How to ask what is allowed, in writing, before the round: name the round,
ask one clear question, offer the two answers you can imagine, and thank
them. "For Round 2 (live coding with Kumar), may I use an AI assistant, and
if yes, only the one inside CoderPad, or any tool? And may I check language
docs such as cppreference?" You will write one of these in the lab.

### 6. Common failure patterns

1. **The undisclosed glance.** Looks like: eyes going to one spot off-screen
   again and again. Costs: exactly what Amazon's interviewers are told to
   watch for. Fix: clear the desk, and
   say "I'm looking at my rough paper" every time you do.
2. **The "it's only syntax" search.** Looks like: a quick tab switch to look
   up a function. Costs: a tab-switch flag in a proctored test, or a
   possible-paste flag in a live round. Fix: ask first; if docs are not
   allowed, write pseudo-code and say what you would look up.
3. **The template paste.** Looks like: your own saved code (fast input,
   a graph template) pasted into a No-AI editor. Costs: a paste flag, and
   if you cannot explain a line of it, an ownership problem. Fix: type it;
   it takes two minutes and shows you know it.
4. **The denial.** Looks like: "No, I typed it" when the editor log shows
   a paste. Costs: the denial is worse than the act; it turns a rule break
   into a lie. Fix: if you did it, say so in one sentence and fix it.
5. **The hidden AI in AI-pair.** Looks like: using a second, unnamed tool,
   or presenting AI code as yours. Costs: misrepresentation, and you score
   1 on explaining choices when they ask about a line. Fix: one named
   tool, and narrate what it gave you.
6. **The vanished candidate.** Looks like: internet drops, candidate
   rejoins ten minutes later and says nothing, or never rejoins and never
   writes. Costs: a failure now looks like a trick.
   Fix: rejoin or email within minutes, with the time and what happened.
7. **The proxy.** Looks like: a "senior" offers to sit the online test for
   you. Costs: this is impersonation, the case that made Infosys pause tests
   for 20,000+ people. An offer can be withdrawn if it comes out later.
   Fix: never; report the offer to your placement cell.

### 7. A full worked round

Ravi's remote No-AI live coding round at CampusCart, 45 minutes, video
call, shared editor, with Kumar. He emailed Meena (HR) two days earlier to
ask about paper and docs; the answer was "paper yes, docs no, no AI".

```
[00:00] I: Hi Ravi. Camera on your desk first, then share your whole screen, please.
[00:10] C: Sure. (turns the laptop) A blank notebook, one pen, water. My phone is switched
        off in the other room. I'm sharing the full screen now; only the editor and this call are open.
[00:45] I: Thanks. Rules: no AI, no search, paper is fine. Questions before we start?
[00:50] C: One: if my internet drops, should I rejoin this same link or call someone?
[00:55] I: Same link. If it fails for five minutes, email Meena.
[01:10] I: Problem: order ids arrive in time order. Return the first id that appears
        a second time, or -1 if none does. n up to 200,000.
[01:40] C: Let me check the example on paper. (holds the page up) 7, 3, 9, 3, 7: the answer is
        3, because the second 3 comes before the second 7. So "first" means the first repeat,
        not the first number that has a repeat.
[02:20] I: Correct.
[02:30] C: Brute force: for each index, look back at all earlier ones: O(n squared), 4 times 10
        to the 10 at 200,000, too slow. Better: one pass with an unordered_set. If the id is
        already in the set, return it; else insert. O(n) time, O(n) space.
[03:30] I: Go ahead.
[03:40] C: I'm typing it now. Edge cases I'll handle: n = 0 returns -1, all unique returns -1.
[09:00] C: (has typed the reading code and the loop) I'm looking down at my paper to check
        the example by hand against the loop.
[11:20] (Ravi's video freezes; he is gone from the call.)
[13:05] C: (rejoins) Sorry, my Wi-Fi dropped for about two minutes. I was about to trace the
        example; nothing on my screen changed. Should I continue?
[13:15] I: Yes, go on.
[13:20] C: Tracing 7, 3, 9, 3, 7: set {7}, {7,3}, {7,3,9}, then 3 is in the set: return 3. Good.
[15:00] C: I want to write the custom hash for speed, but I don't remember the exact syntax,
        and docs aren't allowed. I'll keep the default hash and say what I'd change.
[15:20] I: That's fine.
[16:00] I: What if the ids are up to 10 to the 18?
[16:20] C: Then I need long long, which I used. The set still works. For speed with big inputs
        I'd call reserve(n) so it doesn't rehash.
[17:00] I: Any other way without extra memory?
[17:20] C: Sort a copy with original positions, then find adjacent equal ids with the smallest
        second position: O(n log n) time, still O(n) for the copy. Without any extra memory
        I don't see an O(n) way.
[18:30] I: Run it on your tests.
[18:40] C: Runs: 7 3 9 3 7 gives 3; 1 2 3 gives -1; empty gives -1. All right.
[20:00] I: Good. Questions for me?
[20:05] C: How does the team decide which incidents get a postmortem?
[24:00] I: (answers) Thanks Ravi, we'll get back to you.
[24:30] (Ravi emails Meena: "My Wi-Fi dropped from 11:20 to 13:05 during the round; I told
        Kumar when I rejoined. Thank you for the interview.")
```

Kumar scores the dsa-oa dimensions for a live round. Integrity notes: no
flags; the drop was reported at once and in writing.

| Dimension | Score | Evidence |
|---|---|---|
| correctness | 4 | all three tests right, including empty input (18:40) |
| complexity | 4 | brute force O(n squared) rejected with numbers, O(n) set chosen (02:30); sort alternative O(n log n) (17:20) |
| edge cases | 4 | n = 0 and all-unique named before coding (03:40) |
| code quality | 3 | clear loop with long long and reserve; default hash kept, custom hash only described (15:00) |
| time management | 4 | done and tested by 18:40 of 45, despite a 2-minute drop |
| communication | 4 | checked the meaning of "first" on paper (01:40), narrated paper use (09:00), reported the drop (13:05) |

Overall (4 + 4 + 4 + 3 + 4 + 4) / 6 = 3.8 -> score 93 -> pass. Notice that
three of Ravi's integrity moves also earned points: asking early, saying
"I'm looking at my paper", and reporting the drop.

### 8. How to prepare

Integrity is a habit, so practise it inside timed, No-AI drills:
- Timed OA practice: [Patterns cheat sheet and timed OA](/lessons/dsa-patterns),
  [Big-O: how fast is fast enough](/lessons/dsa-big-o),
  [Hashing and unordered_map](/lessons/dsa-hashing) (the worked problem above)
- Drills with a timer and no help:
  [The SQL interview round](/lessons/dbms-interview-drill),
  [Docker interview drill](/lessons/docker-interview-drill),
  [Kubernetes interview drill](/lessons/k8s-interview-drill),
  [The mock design round](/lessons/sd-mock-round)
- If your connection is the weak spot, learn to check it fast:
  [Networking from the command line](/lessons/linux-networking-cmds)

A routine that works:
1. For every invite, write down the mode and the allowed items in one line.
   If anything is missing, send the "what is allowed" email (lab step 5).
2. Do one full dress rehearsal: same room, same laptop, camera on, phone in
   another room, 45-minute timer.
3. Practise the out-loud lines until they are automatic: "I'm looking at my
   paper", "can I take a minute?", "may I check the docs?".
4. Run `/mock-interview dsa-oa no-ai` or `/mock-interview rapid-fire no-ai` in
   your learner workspace. The kit logs any large paste as a flag, exactly
   like a real proctored editor, so you will see your own habits.

## Do it
Open the lab: classify 12 real situations as ok, not ok, or "ask first";
read a proctoring log and count what it flagged; write your pre-round
checklist; and write the email that asks a recruiter whether AI is allowed.

## Check yourself
Take the quiz: No-AI vs AI-pair rules, which facts about in-person and
proctored hiring are reported and which are weak, what to do when tech
fails, and why a denial costs more than the mistake.

## Interview angle
Nobody scores you on integrity directly, yet it can end a loop that every
other score would have passed. Know the mode of every round, ask about
anything unclear before you do it, say out loud what you look at, report
problems at once, and in AI-pair rounds be open about what the AI wrote.
Honest candidates almost never get in trouble for asking; they get in
trouble for guessing.
