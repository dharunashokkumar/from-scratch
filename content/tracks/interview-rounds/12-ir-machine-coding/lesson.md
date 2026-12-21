---
id: ir-machine-coding
title: The machine coding round - build a working system in 90 minutes, defend it, extend it live
track: interview-rounds
level: 2
minutes: 90
prerequisites: [ir-scripting-round, dsa-machine-coding]
skills: [round-mc-time-plan, round-mc-modelling, round-mc-validation, round-mc-demo-driver, round-mc-review-defence, round-mc-live-extension]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Indian product companies love one round that big tech rarely runs: machine
coding. You get a written spec for a small system (a parking lot, a
splitwise, a rate limiter, a "buy now pay later" ledger), 90 minutes and a
laptop, and you must hand back **working code** that runs from a driver with
sample data. Then an engineer reads your code with you, asks why each rule
sits where it sits, and gives you a new requirement on the spot. The round
tests what a team feels on your first sprint: can you turn a page of rules
into clean classes that run, validate bad input, and take a change without
a rewrite? Many strong DSA candidates fail it, because they never practised
building something whole under a clock.

## Picture
![diagram](diagram.d2)

Top: the 90-minute plan (model, build, demo, review, extension). Middle: the
shape of a good solution: small entity classes that own their rules, a
service that finds them, a driver that only parses text. Bottom: what each
rubric dimension looks at.

## 💡 Understand it simply

🏠 **Real-life picture.** Machine coding is **setting up a tiffin stall at a
college fest in 90 minutes while a judge watches**. You get a sheet: "sell
meals on credit to registered students, up to their limit, they pay back
within 15 days". You decide the stall's layout first: where the cash box
sits, who keeps the credit register, who talks to customers. Then you build
it and serve a few pretend customers to show it works. Then the judge walks
in, points at things and asks "why is the credit register at the counter
and not with the cashier?". Finally the judge says "new rule from today:
late payers pay a fine", and watches how much of the stall you must tear
down.

- spec = the judge's sheet of rules (must-haves, nice-to-haves)
- entity / class = one part of the stall with one job (a due slip, a customer's register, the stall manager)
- modelling / LLD (low-level design) = deciding the layout before building: which class holds which data and rules
- god class = one person doing everything: takes orders, keeps the register, counts cash, so every change touches them
- validation = refusing a torn note or a negative amount before it reaches the register
- driver / demo = serving pretend customers in front of the judge (a main() or a command runner with sample data)
- review = the judge asking "why is this here?" about your own code
- live extension = the new rule mid-fest ("late fees", "a second currency")
- extensibility = how few parts of the stall move when the new rule arrives

Three common shapes of a solution, and what a live extension does to each
(example: a parking lot, extension "add EV slots with their own fee"):

```
shape                          what it looks like                         at the live extension ("add EV slots")
-----------------------------  -----------------------------------------  -------------------------------------------------
one god class                  ParkingLot with dicts of dicts and         "elif type == 'ev'" in park, unpark, fee and
                               strings, every rule inside one 300-line    status: 4 places, one is missed and crashes;
                               class                                      extensibility 1-2
entities + one service         Slot, Floor, Ticket, ParkingLot, a         a new VehicleType value and one new fee entry;
(information expert)           runner; each rule in the class that        Floor and the runner do not change; about 10
                               holds its data                             lines; 3-4
entities + service + policies  as above, plus a FeeRule object per        the new rule is a new FeeRule class; best when the
(strategy pattern)             vehicle type passed in                     interviewer hints "rules will change often", but
                                                                          building it before any hint can be over-design
```

🎬 **What happens in the round, step by step.** Anu's 90-minute machine
coding round, No-AI, in person. Spec: "Kaveri Cloud office parking: 3
floors, car and bike slots, park (nearest free slot of the right type), unpark
with a fee of Rs 20 per started hour for cars and Rs 10 for bikes, a status
command, bad input rejected." Interviewer: Kumar. The right column is the
state after each event (demo | tests or runs | review notes | time left).

```
[mm:ss] what happened                                      state after it (demo | runs | notes | time left)
-------------------------------------------------------    -----------------------------------------------------
[00:00] Kumar hands the spec: 6 must-haves, 2 nice-to-     nothing yet | - | - | 90 min
        haves, "the driver reads commands from stdin"
[01:00] Anu starts coding a class ParkingLot at once        no model written; no questions asked | 89
[05:00] Kumar: "Any questions about the spec?"             -
[05:10] Anu: "No, it's clear." (did not ask: started       an ambiguity left open | 85
        hour means 61 min = 2 hours?)
[20:00] ParkingLot has floors as a list of dicts,          god class forming | not run once | 70
        slot type as the strings "car"/"bike", fee
        math inside park()
[35:00] park() and unpark() written; first run: KeyError   demo broken | 1 run, crash | 55
        in unpark (ticket id stored as int, looked up as
        str from the command line)
[42:00] fixed; park and unpark work for one car            demo partial | runs ok for happy path | 48
[50:00] fee: (minutes // 60) * 20: 61 minutes gives        wrong rule: "per started hour" means ceil | 40
        Rs 20, should be Rs 40
[55:00] status command printed as raw dict                 demo ugly but runs | 35
[62:00] validation: none yet; "BIKE" vs "bike" crashes     validation 1 so far | 28
[70:00] Kumar: "Let's demo." Runs his sample file:          demo: 5 of 7 commands right | 20
        unpark fee wrong, an unknown vehicle type crashes
        the whole run
[75:00] Kumar (review): "Where would a new slot type go,   review notes: "strings everywhere" | 15
        say EV with charging?"
[75:30] Anu: "I'd add elif branches in park, unpark and     extensibility 1: change in 4 places | 14
        status."
[78:00] Kumar: "Why is the fee inside park()?"             -
[78:20] Anu: "It was quicker." Kumar: "Is it tested?"      review defence 2: honest, no fix offered | 12
        Anu: "Only by the demo."
[80:00] Kumar: "Extension: EV slots, Rs 30 per hour,       -
        only on floor 1. 10 minutes."
[80:30] Anu adds "ev" strings in 4 places                  2 of 4 done | 10
[88:00] runs: status crashes on the new type               extension did not land | 2
[90:00] TIME UP                                            FINAL: demo 2, modelling 1, extensibility 1, code
                                                           quality 2, validation 1, review defence 2 -> 1.5
                                                           -> not yet
```

What if Anu had spent the first 8 minutes asking two questions ("does 61
minutes count as 2 hours?", "what happens to an unknown type?") and writing
four classes on paper (Slot with a type, Floor, ParkingLot, a FeeRule per
type), then run the driver every 15 minutes? The EV extension would have
been one new FeeRule and one new slot type in an enum: minutes, not a
rewrite.

## Learn

### 1. Where you meet this round

Machine coding is mostly an **Indian product-company** round:

- **Flipkart SDE-2, offline drive, January 2026** (one candidate report on
  LeetCode Discuss, a small sample): a 2-hour OA (two medium problems, a graph
  and a trie), then **machine coding for 90 minutes in person**, where the task
  was to build a Buy-Now-Pay-Later system in memory, then an **LLD round that
  reviews your own machine-coding code and adds a live extension**, then DSA,
  then system design and the hiring manager.

  ```
  Flipkart SDE-2 (Jan 2026, one candidate report)
    OA 2 h  ->  machine coding 90 min (in person)  ->  LLD review of YOUR code + live extension
            ->  DSA  ->  system design + hiring manager
  ```

- **Big tech's newer cousin.** Meta's AI-enabled coding round (piloted in
  October 2025 in CoderPad) gives a multi-file project where you debug and
  then add a feature (CoderPad blog, 2025-10-30). Canva's AI-assisted round
  (since June 2025) uses larger, ambiguous build problems, such as
  coordinating airport takeoffs and landings (Canva engineering blog,
  2025-06-11). Not called "machine coding", but scored on the same thing:
  working code on a real-sized task.
- **Startups.** Paid work trials and "build a small service" days test the
  same skill over longer time (Linear's 2-5 day trial, Linear blog
  2023-12-13; PostHog's SuperDay, PostHog handbook read 2026-12).

For a backend/DevOps candidate the systems change (a rate limiter, a job
queue, a tiny key-value store) but the round is the same.

### 2. What it tests and how it is scored

The learner kit's **machine-coding** rubric:

| Dimension | 1 looks like | 4 looks like |
|---|---|---|
| working demo | does not run | all must-haves run from a driver/main with sample data |
| modelling / LLD | one god class | clear entities, interfaces, single responsibility |
| extensibility | the extension needs a rewrite | the extension lands in minutes in the right place |
| code quality | duplication, magic values | readable, consistent naming, no dead code |
| validation / edge cases | crashes on bad input | validates input, clear errors, handles the concurrency question if asked |
| review defence | cannot explain choices | explains trade-offs, admits and fixes weak spots |

Scale: 1 not shown or wrong, 2 partial or prompted, 3 solid (hire bar), 4
strong. Overall is the mean; pass needs >= 3.0 with no dimension at 1.

What sinks people in practice:
- **Not running is the cap on everything.** Beautiful classes that do not
  run score 1 on the demo, and the interviewer cannot check the rest. Working
  code with a weak design beats a perfect design that does not run.
- **The extension is a test of your model**, not of your typing. If your
  model was right, it is 10-20 lines in the class that owns the data.
- **Validation is part of "done".** A demo that crashes on the
  interviewer's one bad command looks like a demo that does not work.

### 3. How the round runs, minute by minute

The kit's plan, with what you produce at each checkpoint:

```
00-10   clarify + model: 2-3 questions; write the classes and who owns which rule (paper or comments)
10-70   build the core flows, must-haves first; run the driver every ~15 minutes
          ~25  first must-have runs end to end from the driver
          ~45  all must-haves run on the spec's example
          ~60  validation and errors done; nice-to-haves only now
70-80   demo: run the interviewer's sample input; fix only what breaks
80-90   review: "why is this here?", "what would you change?"
+15     live extension (if time, or in a separate LLD round as at Flipkart)
```

**Model before you type.** Ten minutes of modelling saves thirty of
refactoring. Write it as a short list. For the parking lot from the trace
above:

```
Slot           id, floor, vehicle_type, ticket or None      rules: can it take this vehicle? is it free?
Floor          number, [Slot]                               rules: nearest free slot of a type on this floor
Ticket         id, vehicle_type, slot, entry_minute         rules: fee at exit (started hours x rate of its type)
ParkingLot     [Floor], {ticket_id: Ticket}                 rules: search floors in order, ticket ids unique
CommandRunner  text -> calls -> text                        rules: parsing, unknown commands
```

The test for each rule: "which class already holds the data this rule
needs?" (the "information expert" idea). "Is this slot free?" needs only
the slot. "Is this ticket id already used?" needs every ticket: the lot.
"How much for 61 minutes?" needs the ticket's type and entry time: the
ticket (or a fee rule it uses). Turning "61" into 61 is about text: the
runner.

**Build in thin slices.** Make one command work end to end (ADD, then BUY,
then REPAY) and run the driver after each. A half-built everything does not
demo; three working commands do.

### 4. In No-AI mode

The Flipkart-style round is in person and No-AI. What helps:
- **Know your language's toolbox cold**: classes, a small exception
  hierarchy, dicts and lists, sorting with a key, `enum`, dataclasses if you
  use them. No time to look things up.
- **Keep a driver from minute 10.** A function `run(lines)` that reads
  commands and prints results is your demo, your test harness and your
  safety net. Feed it the spec's example every time you finish a slice.
- **Magic numbers become named constants** (TERM_DAYS = 15). The extension
  often changes exactly those.
- **Say your trade-offs while you build**: "I keep dues as a list and sort
  when I repay; with thousands of dues per customer I'd keep them in a heap".

### 5. In AI-pair mode

AI-pair is realistic for this round in some companies (Meta's AI-enabled
round, Canva), and it is how you would build at work. Run `/mock-interview
machine-coding ai-pair` after a No-AI attempt. What is scored, on top of
the six dimensions:
- **You do the model.** Write the class list and who owns which rule, then
  ask the assistant for one class at a time with that context. "Write me a
  BNPL system" is problem breakdown 1.
- **You run everything it gives you** through your driver and the spec's
  example before you accept it.
- **You catch the typical AI slips** in this round: `isinstance(x, int)`
  that lets `True` through as an amount, a limit check after the state
  already changed (a rejected buy that still changes things), rounding down
  where the spec says "rounded up", a repay that sorts by insertion only and
  ignores due dates, an order id that is unique per customer instead of
  across all.
- **You can defend every line in the review.** The review questions are the
  same in both modes; "the AI put it there" scores 1 on review defence.

### 6. Common failure patterns

1. **Typing before modelling.** Looks like: code at minute 1, a god class by
   minute 20. Costs: modelling and extensibility. Fix: 10 minutes, four
   classes, one sentence each.
2. **Never running until the demo.** Looks like: the first run at minute 70
   crashes on a type mismatch. Costs: the demo, and the time to debug it in
   front of the interviewer. Fix: the driver from minute 10, run every slice.
3. **Spec rules read loosely.** Looks like: "per started hour" coded as
   `minutes // 60`; "more than available" coded as `>=`; "rounded up" coded
   as `int()`. Costs: correctness on the demo. Fix: underline every number
   and comparison word in the spec and write a one-line example for each.
4. **No validation.** Looks like: negative amounts accepted, unknown ids
   raise KeyError, "BIKE" vs "bike" crashes. Costs: validation 1. Fix: a
   small error hierarchy and one helper that checks numbers before any state
   changes.
5. **Changing state before checking.** Looks like: the due is added, then
   the limit is checked and an error raised, so the rejected buy still
   counts. Costs: correctness and validation. Fix: check everything, then
   change.
6. **Nice-to-haves before must-haves.** Looks like: a history feature while
   repay does not work. Fix: must-haves, then validation, then the rest.
7. **Defensive in the review.** Looks like: "it works, so it's fine". Costs:
   review defence. Fix: name one weakness before they do ("the 15-day term is
   a constant; if terms vary per customer it moves into Account"), and say how
   you would fix it.

### 7. A full worked round

Ravi, in person, No-AI, 90 minutes plus a 15-minute extension. Spec from
Priya (hiring manager): "CampusCart group orders. Members split the cost of
shared orders. add_member(name); add_expense(payer, amount, members) split
equally (rupees, any odd paisa goes to the payer's share); balance(name);
settle() prints who pays whom, as few payments as possible is a nice-to-have.
Bad input is rejected. A driver reads commands." Kumar reviews.

```
[00:00] I: Here's the spec. 90 minutes, then review. Questions?
[00:30] C: Three. Amounts in rupees with paise, or whole rupees? Can the payer be outside
           the members list? And if 100 is split three ways, who gets the extra paisa?
[01:30] I: Paise, so 2 decimals. The payer is always one of the members. The spec says the
           odd paisa goes to the payer's share.
[02:00] C: Then I'll keep money in integer paise everywhere: no floats. Model:
           Member: name, balance in paise (positive = is owed money).
           Expense: payer, amount, members, and a split() that returns paise per member.
           Group: members by name, adds expenses, owns "unknown member" and duplicates.
           Runner: parses text, prints OK or ERROR <Name>.
[05:00] C: Split rule: each share = amount // n; the remainder r = amount % n goes to the
           payer's share. Example: 10000 paise over 3 = 3333, 3333, 3334 (payer has 3334).
[08:00] C: (writes the class skeletons and run(lines) with ADD and BALANCE only)
[12:00] C: (runs) ADD Ravi / ADD Anu / BALANCE Ravi -> OK OK 0.00. Driver works.
[25:00] C: (EXPENSE command done) Ravi pays 300.00 for Ravi, Anu, Kumar.
           Balances: Ravi +200.00, Anu -100.00, Kumar -100.00. Sum is 0: I assert that.
[27:00] I: Why assert the sum?
[27:10] C: Money is conserved in a split; if the balances don't add to zero, a rounding
           rule is wrong. It catches my own bugs during the round.
[40:00] C: Validation: unknown member -> UnknownMember, duplicate name -> DuplicateMember,
           amount must be > 0 with at most 2 decimals ("10.005" -> BadAmount), members list
           not empty. All checked before any balance changes.
[52:00] C: settle(): debtors and creditors as two lists, match the biggest debtor with the
           biggest creditor, repeat. Greedy; at most n-1 payments. Not always the minimum
           possible, that one is a harder problem, but good and simple.
[60:00] C: (runs the spec example + my edge file: 100.00 over 3, an unknown member, a
           duplicate, "-5") all as expected.
[70:00] I: Demo with my file. (12 commands)
[71:00] C: (runs) 12 of 12 match.
[72:00] I: Review. Why is split() on Expense and not on Group?
[72:20] C: The split only needs the expense's own data: amount, payer, members. Group only
           needs the result. If a new split type comes, it changes Expense, not Group.
[73:30] I: Your balances are a dict on Group, not on Member. Inconsistent with your model.
[73:45] C: True: I started on Member and moved it for speed. It works, but Member is now a
           name only. With 5 minutes I'd either delete Member or move the balance back. I'd
           delete it; a name string is enough here.
[75:00] I: Two users add expenses at the same time on a server. What breaks?
[75:20] C: Two threads read and write the balances dict: lost updates. One lock around
           add_expense is enough at this size; in a database I'd do it in one transaction.
[77:00] I: Extension: percent splits. "EXPENSE Ravi 1000.00 PCT Ravi:50 Anu:30 Kumar:20".
           Percents must add to 100. 15 minutes.
[77:30] C: The split rule changes, so it lands in Expense: an EqualSplit and a PercentSplit,
           each with split(amount) -> paise per member; the odd paisa still goes to the payer.
           Group doesn't change. The runner learns the PCT form.
[86:00] C: (runs) 1000.00 -> 500.00 / 300.00 / 200.00; percents 50+30+21 -> BadSplit;
           99.99 at Ravi:50 Anu:25 Kumar:25 -> 50.01 (payer, gets the 2 odd paise), 24.99, 24.99.
           Old demo still 12/12.
[90:00] I: Time. Thanks.
```

The state at key moments: three questions that removed every ambiguity by
01:30; the model and the rounding rule written down by 05:00; the driver
running by 12:00; all must-haves with validation by 60:00; the demo 12 of
12 at 71:00; the extension landed in 9 minutes in one class with the old
demo still green.

| Dimension | Score | Evidence |
|---|---|---|
| working demo | 4 | 12 of 12 on the interviewer's file (71:00); driver from 12:00 |
| modelling / LLD | 3 | clear Expense/Group/runner split (02:00); balances drifted from Member to Group (73:30) |
| extensibility | 4 | percent split in Expense, Group untouched, landed in 9 minutes (77:30-86:00) |
| code quality | 3 | integer paise, named errors; a leftover near-empty Member class |
| validation / edge cases | 4 | all checks before any change (40:00); answered the concurrency question with a lock and a transaction (75:20) |
| review defence | 4 | admitted the Member drift before being pushed further and chose a fix (73:45) |

Overall (4 + 3 + 4 + 3 + 4 + 4) / 6 = 3.7 / 4 -> score 89 -> pass. Weak
spot: keep the model honest; when you move data for speed, say so and fix
the model or the code before the review.

### 8. How to prepare

This round uses DSA for the data structures and system design for the
habits:
- [Machine coding: LRU cache and rate limiter](/lessons/dsa-machine-coding): two classic machine-coding builds in C++
- [Hashing and unordered_map](/lessons/dsa-hashing), [Sorting](/lessons/dsa-sorting),
  [Heaps and priority queues](/lessons/dsa-heaps), [Queues and deques](/lessons/dsa-queues):
  the structures behind most of these systems
- [API design](/lessons/sd-api-design) for naming operations and errors
- [Rate limiting](/lessons/sd-rate-limiting) for a favourite build topic
- [Synchronization (race conditions, locks, semaphores, monitors)](/lessons/os-synchronization)
  and [Transactions and ACID - all or nothing](/lessons/dbms-transactions-acid) for the concurrency follow-up

Practice routine:
1. Once a week, a full 90 minutes on a classic (parking lot, splitwise,
   BNPL ledger, rate limiter, LRU cache service, elevator), timer on, No-AI,
   with the model written in the first 10 minutes.
2. Always build a driver first and run it after each slice.
3. After each attempt, ask "what would a late-fee / second-currency / new-
   type extension touch?" and count the files and lines. Fewer is better.
4. Run `/mock-interview machine-coding no-ai` (try the `flipkart` style),
   then the same task as `/mock-interview machine-coding ai-pair` to practise
   delegating one class at a time and checking it.

## Do it
Open the lab: build TiffinBox PayLater (credit limits, dues on day + 15,
repay oldest first) from a written spec against hidden tests, add validation,
a report and a command driver, answer Kumar's "which class owns this rule?"
review, then take the live late-fee extension without breaking anything.

## Check yourself
Take the quiz: the time plan, where a rule belongs, validation order,
rounding rules, and what the extension tells the interviewer.

## Interview angle
Working beats beautiful, and a clean model makes the extension cheap. Model
for 10 minutes, keep a driver running from minute 10, validate before you
change state, and in the review name your own weak spot first.
