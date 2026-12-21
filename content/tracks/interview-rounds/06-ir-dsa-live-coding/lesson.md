---
id: ir-dsa-live-coding
title: The live DSA round - 45 minutes of thinking out loud
track: interview-rounds
level: 1
minutes: 60
prerequisites: [ir-online-assessment, dsa-hashing, dsa-sliding-window]
skills: [round-live-clarify, round-live-brute-to-optimal, round-live-dry-run, round-hint-handling]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
In an OA a machine checks your output. In a live round a person watches you
get there. The same correct code can pass or fail depending on whether the
interviewer saw you clarify the problem, try examples, name a brute force,
improve it with a reason, write clean code, and test it yourself. Big product
companies still run this round, and with AI everywhere they now care even more
that the thinking is visibly yours. It is a skill separate from solving
problems alone, and it is learnable: the round has a script.

## Picture
![diagram](diagram.d2)

Top: the 45 minutes split into eight phases, left to right. If you stall
while optimising, the interviewer may hint, and the hint has a cost. Right:
the six dimensions you are scored on.

## 💡 Understand it simply

🏠 **Real-life picture.** A live DSA round is a **driving test with the
examiner in the passenger seat**. Passing is not only reaching the
destination. The examiner watches you adjust the mirrors and ask the route
(clarify), check the road before you pull out (examples), drive slowly but
safely first (brute force), then pick the better road when you see it
(optimise), drive it (code), and park and check the car (dry-run and tests).
You say what you are doing as you do it. If you freeze at a junction, the
examiner may say "what about the left lane?" (a hint): it gets you moving,
and it goes on the sheet.

- interviewer = the examiner (scores what they see and hear, not what you know)
- clarify = asking the route and the rules before starting (size of n, ranges, duplicates, empty input)
- examples = trying the road on a small map first (2-3 tiny inputs, one edge case)
- brute force = the slow, obviously safe road; you name it and its cost
- optimise = the better road, with a reason ("n is 10^5, so O(n^2) is too slow")
- dry-run = walking your OWN code line by line on an example, out loud
- hint = the examiner's nudge; it moves you, and it costs points on that dimension
- complexity = how the time and memory grow with n, said as O(...)
- scorecard = the sheet: correctness, complexity, edge cases, code quality, time management, communication

How much help you took, and what it costs (the kit's 1-4 scale, on the
dimension the help was about):

```
help level                    what the interviewer says                     cost on that dimension
----------------------------  --------------------------------------------  ----------------------------------
none                          (silence; you got there yourself)             can reach 4
clarifying answer             "n is up to 10^5" (you asked)                 free: asking is good
nudge (a question)            "what if you remembered what you've seen?"   prompted: at most 2
direction                     "think about a hash map here"                 prompted: at most 2
given away                    "use a hash map from value to index"          only after being told: 1
writes code for you           (types the loop)                              1, and other dimensions suffer
```

🎬 **What happens in the round, step by step.** Ravi, 45 minutes, Kumar
interviewing at CampusCart. Problem: "Delivery slots are given as [start, end]
pairs in minutes. Merge every set of overlapping slots and return the merged
list." The right column is the state after each exchange.

```
[mm:ss] what was said or done                                  state after it
-------------------------------------------------------------  -------------------------------------------------
[00:00] I: reads the problem, pastes it in the editor          sheet: empty | 45:00 left | open: everything
[00:45] C: Can slots come unsorted?                            clarify 1 | open: sizes, touching slots
[00:55] I: Yes, any order.
[01:05] C: Do [1,3] and [3,5] overlap? They touch at 3.        clarify 2 (a real edge) | communication +
[01:15] I: Yes, merge touching slots.
[01:25] C: How many slots, and how big are the numbers?        clarify 3 | open: none about the input
[01:35] I: Up to 10^5 slots, minutes 0 to 10^9.
[02:00] C: Example: [8,10] [1,3] [2,6] [15,18] ->               examples 1 | 43:00 left
        [1,6] [8,10] [15,18]. Edge: one slot -> itself;
        [1,5] [2,3] (one inside another) -> [1,5].             examples 2, 3 (edge cases before coding: +)
[03:30] I: Good.
[04:00] C: Brute force: keep merging any two overlapping slots  brute force named + O() | 41:00 left
        until nothing changes. Each pass is O(n^2) pairs,
        up to n passes: far too slow at 10^5.
[05:30] C: Better: sort by start. Then an overlapping slot       optimal idea, with reason, unprompted
        is always next to the current one, so one scan          complexity: heading for 4
        merges everything. O(n log n) for the sort, O(n) scan.
[06:30] I: Sounds right. Go ahead.                              plan agreed | 38:30 left
[07:00] C: (codes) sort with a comparator on start;             code: vector<pair<long long,long long>>
        result vector; for each slot: if result is empty or
        slot.start > back.end, push it; else back.end =
        max(back.end, slot.end). Narrates each line.
[18:00] C: Done. Dry-run on the example: sorted is              code written | 27:00 left
        [1,3] [2,6] [8,10] [15,18].
[18:40] C: [1,3]: result empty -> push. result [1,3]            dry-run round 1
[19:00] C: [2,6]: 2 > 3? no -> end = max(3,6) = 6. [1,6]        dry-run round 2
[19:20] C: [8,10]: 8 > 6? yes -> push. [1,6] [8,10]             dry-run round 3
[19:40] C: [15,18]: 15 > 10? yes -> push. 3 slots. Correct.     dry-run round 4 (loop ends) | tests 1/1
[20:30] C: Edge [1,5] [2,3]: 2 > 5? no -> end = max(5,3) = 5.   max() matters: without it end would
        Good thing I wrote max: plain end = 3 would shrink it.  become 3. tests 2/2
[21:30] C: Touching [1,3] [3,5]: 3 > 3? no -> merged [1,5].     tests 3/3 | uses ">" on purpose
[22:00] C: Empty input: loop does nothing, returns empty.       tests 4/4 | edge cases: 4 on the sheet
[22:45] I: Complexity?
[22:50] C: O(n log n) time for the sort, the scan is O(n).      complexity 4 | 22:00 left
        O(n) extra space for the result; the sort is in
        place on my copy.
[24:00] I: Follow-up: slots arrive one at a time, forever.      open: follow-up
        Keep the merged list up to date.
[24:30] C: Keep merged slots in a std::map from start to end.   follow-up answered with O()
        For a new slot, find the first slot that could
        overlap with lower_bound, merge all overlapping
        neighbours, erase them, insert one. O(log n) plus
        the slots it swallows.
[29:00] I: Nice. That's the problem. Questions for me?          ROUND ENDS on time | 16:00 left
[29:10] C: What does a new engineer work on in the first month?
[31:00] I: (answers) Thanks, Ravi.

Kumar's sheet: correctness 4 (all tests by hand), complexity 4 (unprompted, with reason),
edge cases 4 (listed before coding at 02:00), code quality 3 (clear, small; comparator
could be a lambda), time management 4 (done at 29:00 with follow-up), communication 4.
Overall 23 / 6 = 3.8 -> pass.
```

What if Ravi had written `back.end = slot.end` instead of `max(...)` and not
dry-run the "slot inside a slot" case? [1,5] [2,3] would become [1,3], a
wrong answer Kumar would find in seconds, and correctness and edge cases would
both drop to 2.

## Learn

### 1. Where you meet this round

- **Big product companies still run it.** In an interviewing.io survey
  (October 2025), none of 52 FAANG interviewers said their company had dropped
  algorithmic questions. What changed is that some loops now add a separate
  round on an existing codebase (covered in later lessons of this track).
- **It is moving back into rooms.** Google added at least one in-person round
  to check fundamentals (Axios, 2025-08-12, quoting Sundar Pichai in June 2025).
  Microsoft India's president said in-person sessions test unassisted skills,
  while AI may be used in some stages such as take-homes (Analytics India
  Magazine, 2025-08-23). Flipkart's January 2026 offline SDE-2 drive had a DSA
  round after the OA, machine coding and LLD rounds (one candidate report,
  small sample).
- **Interviewers probe more.** Our research notes (compiled 2026-12-21) list
  question variants and more follow-up probing as a main answer to AI cheating,
  with 58% of FAANG interviewers having changed their questions; the notes do
  not tie that figure to one named source, so treat it as indicative. Expect
  "why this?" and "what if n is 10^9?" after your first answer.
- **On Indian campus drives** the live DSA round usually comes right after the
  OA, often with an easier problem and more questions about your approach and
  your OA code.

The kit's live format: one problem in 45 minutes, with talking.

### 2. What it tests and how it is scored

The live round uses the `dsa-oa` rubric, and here every dimension counts,
including communication:

| Dimension | 1 looks like | 4 looks like |
|---|---|---|
| correctness | fails the samples | passes all tests including edge cases |
| complexity | brute force that times out, cannot state O() | optimal or near, states time and space and why |
| edge cases | none considered | lists empty, one, negative, overflow, duplicates before coding |
| code quality | unreadable, global mess | clear names, small functions, idiomatic C++ (vector, long long, const&) |
| time management | stuck on one problem to the end | finishes, tests, has time for the follow-up |
| communication | silent | states approach, checks with the interviewer before coding |

Scale 1 not shown, 2 partial or prompted, 3 solid (hire bar), 4 strong.
Overall is the mean; pass needs >= 3.0 and no 1.

**What a hint costs.** The scale defines 2 as "right idea, needed prompting"
and 1 as "only after the interviewer gave it away". So a nudge on the key idea
usually caps complexity (or whichever dimension it helped) at 2, and being
handed the data structure puts it at 1. A hint is still much better than 15
silent minutes: a 2 on one dimension with 3s and 4s elsewhere can still pass;
a round with no code at all cannot.

### 3. How the round runs, minute by minute

```
00-05   Clarify: size of n, value ranges, duplicates, negatives, empty input, output format, ties
05-08   Examples: 2-3 tiny inputs worked by hand, at least one edge case
08-11   Brute force: say it and its O(); do not code it unless asked
11-18   Optimise: the better idea, WHY it is better (from n), agree with the interviewer
18-32   Code: clear names, narrate the non-obvious lines
32-37   Dry-run: trace YOUR code on an example, line by line, out loud
37-41   Test + complexity: edge cases through the code; O(time) and O(space)
41-45   Follow-up or your questions
```

If the optimal idea does not come by about minute 15-18, say so and offer a
plan: "I can code the O(n^2) version now and improve it after, or keep
thinking for two minutes." Interviewers prefer that to silence, and many will
either nudge you or let you code the brute force.

### 4. In No-AI mode

The real live round is No-AI, nearly everywhere. Amazon's internal guidance
says GenAI may lead to disqualification and tells interviewers to watch for
reading, typing while answering and wandering eyes (ITPro citing Business
Insider, 2025-03-14); Anthropic's own candidate page says live interviews are
without AI unless stated (read 2026-12). Practically:
- Think out loud. Silence of more than about 30 seconds: say what you are
  trying ("I'm checking whether sorting breaks the indexes").
- Type your own code, in small steps, narrating. A big block appearing at once
  looks like paste.
- Ask clarifying questions freely; they are free and they score.
- When you take a hint, use it fast and say how it changes your plan.

### 5. In AI-pair mode

For DSA live rounds, AI-pair is **practice only**. AI-enabled coding rounds do
exist: Meta piloted one in October 2025 (60 minutes in CoderPad, a multi-file
project: debug first, then add a feature; AI use optional) and it replaces one
of the two onsite coding rounds (CoderPad blog, 2025-10-30). But that round is
about working in a codebase, not about a classic algorithm problem, and it has
its own lesson later in this track. Use `/mock-interview dsa-oa ai-pair` to
practise explaining and checking: ask the assistant for edge cases, for a
second opinion on your complexity, or to find the bug your dry run missed, and
then explain every line you accept. Your interview-ready level comes only from
No-AI mocks.

### 6. Common failure patterns

1. **Coding at minute 1.** Looks like: no questions, straight into code.
   Costs: communication and edge cases, and often the wrong problem solved.
   Fix: never type before you have asked about n and shown two examples.
2. **Silent thinking.** Looks like: five minutes of quiet. Costs:
   communication, and the interviewer cannot give partial credit for thoughts
   they never heard. Fix: narrate the idea you are testing, even if it fails.
3. **Skipping the brute force.** Costs: if the optimal idea never comes, you
   have nothing; and you lose the chance to show you can reason about O().
   Fix: always say the brute force and its cost in one or two sentences.
4. **Dry-running the plan instead of the code.** Looks like: "it stores x,
   then looks up..." while the code does the opposite. Costs: bugs stay in,
   correctness drops. Fix: put your finger on each line and read what it
   actually does.
5. **"It works" with no tests.** Costs: edge cases at 1-2. Fix: run at least
   empty or one element, all equal, and the case your idea finds hardest.
6. **Fighting the hint.** Looks like: the interviewer nudges, you keep pushing
   your idea. Costs: time and communication. Fix: say "good point, let me try
   that", and try it.

### 7. A full worked round

TiffinBox, Kumar interviewing Ravi. No-AI, 45 minutes. Problem: "Given today's
orders as a list of dish names, return the k most ordered dishes."

```
[00:00] I: Given today's orders as dish names, return the k most frequent dishes.
[00:30] C: How many orders, and how many different dishes?
[00:40] I: Up to 10^5 orders; dishes up to 10^4 different names.
[00:50] C: If two dishes have the same count, which comes first?
[01:00] I: Alphabetical, smaller name first.
[01:10] C: Can k be larger than the number of different dishes?
[01:20] I: No, 1 <= k <= number of different dishes.
[01:30] C: Output order: most frequent first?
[01:35] I: Yes.
[02:00] C: Example: idli dosa idli vada dosa idli, k = 2 -> idli (3), dosa (2).
        Tie example: dosa vada, k = 1 -> dosa (1 each, alphabetical). Edge: one order, k = 1.
[03:30] C: Brute force: count with a map, then sort all distinct dishes by (count desc,
        name asc) and take k. That's O(n + d log d), d = distinct dishes. Honestly that's
        already fine for 10^4 dishes. Better when k is small: a min-heap of size k,
        O(n + d log k).
[05:00] I: Which would you code?
[05:10] C: The heap, because it shows the better bound, and it still handles ties if the
        comparator orders by (count, then name reversed). I'll say it as I write it.
[05:40] I: Go ahead.
[06:00] C: (codes) unordered_map<string,int> cnt; a priority_queue of pair<int,string>
        with a custom comparator so the top is the WORST of the kept k: lowest count,
        and for equal counts the larger name.
[17:00] C: Dry run on idli dosa idli vada dosa idli, k = 2.
        cnt = {idli:3, dosa:2, vada:1}.
        push idli(3): heap [idli3]
        push dosa(2): heap [dosa2, idli3]  (size 2)
        push vada(1): heap [vada1, dosa2, idli3] -> size 3 > 2, pop top = vada1. Good.
        Then I pop into a vector and reverse: idli, dosa. Correct.
[19:30] C: Tie case dosa vada, k = 1: both count 1. Top must be the worst: for equal
        counts the larger name, vada. Push dosa, push vada, pop... my comparator pops
        dosa. Bug: I flipped the name order. For a min-heap on "worse", equal counts
        should put the LARGER name on top. Fixing the comparator.
[21:30] C: Again: push dosa, push vada, size 2 > 1, pop top = vada. Left: dosa. Correct.
[22:30] C: Tests: one order k = 1 -> that dish. All the same dish -> it. k = d -> all dishes,
        sorted. Long names fine, string compare.
[24:00] I: Complexity?
[24:10] C: Counting O(n) average with unordered_map, each insert O(L) for the string
        length. Heap: d pushes, each O(log k), so O(d log k). Space O(d) for counts,
        O(k) for the heap.
[25:30] I: Follow-up: orders stream in all day from 40 cities, too many to keep in one box.
[25:50] C: Count per city or per shard, then send each shard's counts to one place and
        merge, then top-k. If even counts don't fit, an approximate counter like a
        count-min sketch with a small heap, and say the answer is approximate.
[29:00] I: Good. That's time for the problem. Questions?
[29:10] C: How do you measure whether a new engineer is doing well after three months?
[31:00] I: (answers) Thanks.
```

| Dimension | Score | Evidence |
|---|---|---|
| correctness | 4 | correct on all traced cases after his own fix (21:30) |
| complexity | 4 | named O(n + d log d) and O(n + d log k), chose with a reason (03:30, 24:10) |
| edge cases | 3 | tie rule asked (00:50), tie and edge examples before coding (02:00); the tie bug was found only in the dry run (19:30) |
| code quality | 3 | clear structure; the comparator direction was easy to get wrong |
| time management | 4 | problem and follow-up done by 29:00 |
| communication | 4 | four clarifying questions, said the plan and checked before coding (05:10) |

Overall (4 + 4 + 3 + 3 + 4 + 4) / 6 = 3.7 / 4 -> score 89 -> pass. No hints
were taken. Weak spot: comparator direction in priority_queue (practise it).

### 8. How to prepare

The lessons this round draws on most:
- [Big-O: how fast is fast enough](/lessons/dsa-big-o)
- [Hashing and unordered_map](/lessons/dsa-hashing) and
  [Sliding window](/lessons/dsa-sliding-window) (the lab's problem)
- [Sorting](/lessons/dsa-sorting), [Two pointers](/lessons/dsa-two-pointers),
  [Heaps and priority queues](/lessons/dsa-heaps)
- [Binary search](/lessons/dsa-binary-search), [Graphs: BFS and DFS](/lessons/dsa-graphs)
- [Patterns cheat sheet and timed OA](/lessons/dsa-patterns) to recognise the pattern fast

Practice routine:
1. Do every practice problem with the eight-phase script out loud, even alone.
   Record one session a week and listen for silences.
2. Write the dry run as a table (one row per loop round), the way the lab asks.
3. Practise taking a hint: have a friend (Anu does this for Ravi) nudge you
   when you stall for two minutes, and practise using it in under a minute.
4. Run `/mock-interview dsa-oa no-ai` and ask for the live format; use
   `/mock-interview dsa-oa ai-pair` only as practice in checking and
   explaining.

## Do it
Open the lab: plan a live problem out loud in a file with the six headings,
code it in C++ against hidden tests, write a line-by-line dry run that is
checked value by value, answer the interviewer's follow-up, then score Anu's
real live round from its transcript.

## Check yourself
Take the quiz: the eight phases in order, what a hint costs, dry-running the
code instead of the plan, and the live scorecard math.

## Interview angle
Interviewers repeat one sentence in debriefs: "I could follow their thinking."
Clarify, examples, brute force with its cost, the better idea with a reason,
code, a dry run of the real code, tests, complexity. Do those out loud and a
small bug or one hint will not sink you.
