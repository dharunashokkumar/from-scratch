---
id: ir-sql-round
title: The SQL round - live queries, classic questions and the traps they hide
track: interview-rounds
level: 1
minutes: 60
prerequisites: [ir-screening-rapid-fire, dbms-window-functions]
skills: [round-sql-live, round-sql-null-traps, round-sql-window-classics, round-sql-verify-results]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Backend, data-heavy and SRE jobs all touch a database, so many loops include
a short live SQL part: an interviewer shows you a few tables and asks business
questions, and you write the query while they watch. The questions repeat
across companies: second highest, top N per group, duplicates, running totals,
gaps, "who never did X". What separates people is not syntax. It is whether
you look at the data first, ask about NULLs, ties and duplicates, check the
rows your query returns, and say why each row is there. A query that runs
but returns the wrong rows is a wrong answer, and these questions are built
so that the obvious query is wrong.

## Picture
![diagram](diagram.d2)

Left: the question. Middle: the five-step loop you run for every question,
with the arrow back when the rows look wrong. Right: the traps the classic
questions hide, and the dimensions the round is scored on.

## 💡 Understand it simply

🏠 **Real-life picture.** The database is a **shop's ledger book**, and SQL is
a list of instructions you hand to a very literal clerk. The clerk does
exactly what you write, row by row, and never guesses. A blank cell in the
ledger is NULL: it means "nobody wrote this down", not zero. When you ask the
clerk "is 3 different from a blank?", the clerk says "I can't tell", and a
row whose answer is "I can't tell" is never written into the result. In the
round, the interviewer is the shop owner asking questions about the ledger,
and you are judged on whether the clerk's answer is the true answer.

- table = one page of the ledger (orders, customers, riders, payments)
- row = one line on that page; column = one box on every line
- NULL = an empty box ("not written down"), never equal to anything, not even another NULL
- WHERE = "only look at lines that pass this test" (before grouping)
- GROUP BY = make one pile per value; aggregates (count, sum, avg) work on piles
- HAVING = "only keep piles that pass this test" (after grouping)
- window function (OVER) = look at the neighbours of each line without merging lines
- view = the answer, saved with a name so anyone can look at it again
- trap = a detail in the data that makes the obvious query wrong (NULLs, ties, duplicates, case)

The classic question families and the tool for each:

```
question family                      tool that answers it                       trap it hides
-----------------------------------  -----------------------------------------  -------------------------------------
second highest / Nth highest         DENSE_RANK() or max(...) WHERE < max      ties at the top, NULL sorts first in DESC
top N per group                      RANK/DENSE_RANK OVER (PARTITION BY ...)   ROW_NUMBER silently drops a tied row
duplicates                           GROUP BY key HAVING count(*) > 1          case/spaces differ; NULL is not a duplicate
who never did X                      NOT EXISTS / LEFT JOIN ... IS NULL        NOT IN with a NULL in the list -> 0 rows
averages and ratios                  avg(coalesce(x,0)), 100.0 * a / b         AVG skips NULL; int / int truncates
running totals                       sum(x) OVER (ORDER BY day)                equal ORDER BY values share a total
gaps and missing days                generate_series + LEFT JOIN               days with no rows simply vanish
latest row per group                 DISTINCT ON / ROW_NUMBER = 1               ties on the date pick a random row
```

🎬 **What happens in the round, step by step.** A 15-minute SQL part inside
a backend round at TiffinBox. Priya (hiring manager) asks, Ravi types in
psql. The table `orders(id, customer, city, placed_on, amount, status)` has 8
rows; order 5 (Meena, Chennai, 500) is cancelled. The right column is the
state after each exchange: rows on screen, what Priya noted, time left.

```
[mm:ss] what was said or typed                              state after it
----------------------------------------------------------  ----------------------------------------------------
[00:00] I: In each city, which delivered order has the      notes: empty | 15:00 left | open: ties? cancelled?
        second highest amount? If two orders tie, they
        share the place.
[00:20] C: Only delivered orders, so order 5 is out?        clarify 1 (status)          | 14:40
[00:25] I: Yes.
[00:30] C: Ties share the place: so if two orders have      clarify 2 (ties -> DENSE_RANK) | 14:30
        the top amount, the next amount is still
        "second"?
[00:40] I: Yes.
[00:50] C: TABLE orders;  (reads the 8 rows aloud)          screen: 8 rows; Bengaluru 250 400 400 180,
                                                            Chennai 300 300 500(cancelled) 450 | 14:10
[01:40] C: Step 1: FROM orders WHERE status = 'delivered'   7 rows (order 5 gone)       | 13:20
[02:30] C: Step 2: add dense_rank() OVER (PARTITION BY      rows + rnk:
        city ORDER BY amount DESC) AS rnk                     Bengaluru 2:400:1  6:400:1  1:250:2  8:180:3
                                                              Chennai   7:450:1  3:300:2  4:300:2 | 12:30
[03:30] C: Step 3: wrap it, keep WHERE rnk = 2              result: 1 Bengaluru 250 | 3 Chennai 300 |
        (a window cannot go in WHERE directly)              4 Chennai 300  (3 rows)     | 11:30
[04:00] C: Check by hand: Bengaluru amounts 400, 400, 250,  verified: 3/3 rows explained | 11:00
        180: the second value is 250. Chennai 450, then
        300 twice: both 300s. Matches.
[04:30] I: Why not ROW_NUMBER?                               open: probe
[04:40] C: ROW_NUMBER numbers 1, 2, 3 even on ties: in       probe answered with the wrong rows it gives
        Bengaluru one of the two 400s (order 2 or 6)
        would come out as "second", and in Chennai only
        one of the two 300s would survive.
[05:30] I: Next: how many customers placed delivered         notes Q1: correct, ties + filter handled | 9:30
        orders on two or more different days?
[05:45] C: Same day twice counts once?                       clarify 3                   | 9:15
[05:50] I: Yes, different days.
[06:00] C: GROUP BY customer HAVING count(DISTINCT           piles: Ravi {12-01,12-05}=2, Anu {12-01,12-12}=2,
        placed_on) >= 2, inside a count(*).                 Kumar {12-02,12-09}=2, Priya {12-02}=1
                                                            (Meena has no delivered order) | 8:30
[07:30] C: Result: 3. Ravi, Anu and Kumar.                   result 3, each named         | 7:30
[07:40] I: What if you had used count(*) instead?            open: probe
[07:50] C: Here the same, 3, but a customer with two orders  probe: names the case where they differ
        on one day would wrongly count as two days.
[08:30] I: Good, that's the SQL part.                        ROUND PART ENDS | 6:30 left for her next topic

Priya's notes: correctness 4 (both right, verified by hand), edge cases 4 (status,
ties, same-day asked before writing), communication 4 (rows read aloud),
code quality 3, time management 4 (two questions in 8.5 minutes).
```

What if Ravi had skipped the question at 00:20 and the WHERE at 01:40? The
cancelled 500 would rank first in Chennai, the 450 would come out as
"second", and the answer would be wrong in a way that looks perfectly
reasonable on screen.

## Learn

### 1. Where you meet this round

Our research (compiled 2026-12-21) found **no dated primary source that
describes one company's SQL round in detail**, so this section gives no
company claims about it; the format below is general practice. What the
research does show is where SQL sits:
- **Mass recruiters**: the TCS NQT is followed by a skill-based interview
  (tcs.com, read 2026-12); the research does not list that interview's topics.
  In this track's practice, DBMS basics come up as quick questions (WHERE vs
  HAVING, keys, joins) inside the rapid-fire.
- **SRE and DevOps loops** score practical work on real systems: troubleshooting,
  scripting, data in logs (techinterview.org, 2026-07-18; Razorpay DevOps
  topics, Dataford 2026-08-01, 4-5 reports, a small sample). A slow query or a
  wrong report is a common "real system" problem; the DBMS track's break-fix
  lessons cover that side.
- **Backend roles** at startups and product companies often fold 10-20 minutes
  of live SQL into a technical or hiring-manager round, as in the example above.

**Mock round:** there is no dedicated SQL round among the 12 mock rounds in the
learner kit. You practise SQL in two places: the `rapid-fire` mock (one-line
SQL questions with a probe) and the DBMS track's
[The SQL interview round - classic problems, step by step](/lessons/dbms-interview-drill),
which is a full timed drill. This lesson's lab adds six more questions on new
data.

### 2. What it tests and how it is scored

The learner kit has no separate SQL rubric. A live SQL question is a live
coding question in another language, so this track scores it with the
`dsa-oa` dimensions, read for SQL:

| Dimension | 1 looks like | 4 looks like |
|---|---|---|
| correctness | wrong rows, or does not run | exact rows, checked by hand against the data |
| complexity (query cost) | correlated subquery per row on a big table, cannot say why it is slow | one pass with a window or a join; knows which index would help |
| edge cases | never asks about NULLs, ties, duplicates | asks before writing: NULLs, ties, duplicates, case, empty groups |
| code quality | one long unreadable query | CTEs with names, one idea per step, aliases that mean something |
| time management | stuck on one question for the whole slot | answers every question, says "here's the simple version first" |
| communication | silent typing | says the plan, reads the result rows aloud, explains each row |

Same scale as every round: 1 not shown, 2 partial or prompted, 3 solid (hire
bar), 4 strong. A query you never ran and checked is at most a 2 on
correctness, whatever it looks like: in this round, checking results is part
of the answer.

### 3. How the round runs, minute by minute

A 45-minute SQL-heavy round, as practised in the lab:

```
00-03   Look at the schema and the data: \d table, TABLE small_table, SELECT DISTINCT status
03-10   Question 1 (warm-up): clarify, write, run, read the rows, explain
10-35   Questions 2-5: the same loop, 5-8 minutes each
35-42   The hard one (often a window function or a gaps question)
42-45   Follow-ups: "how would this run on 100 million rows?" "which index?"
```

For every question, the same five steps (the loop in the picture):
1. **Look**: which tables, which columns, any NULLs, odd values (`SELECT
   DISTINCT status`).
2. **Ask**: ties? NULL means what? cancelled rows in or out? case
   differences? empty days?
3. **Write in steps**: FROM and JOIN, then WHERE, then GROUP BY, then the
   window, then an outer filter. Use a CTE per step if it helps you talk.
4. **Run and read**: count the rows; check one or two by hand against the data.
5. **Say why**: "Gopi and Vijay are here because they have no order at all,
   not even a cancelled one."

### 4. In No-AI mode

The default. You type in psql or a shared editor, no assistant, no search.
What helps:
- Write the query in small steps and run each one. `TABLE q_name;` after you
  save a view.
- Say what you expect before you run: "I expect two rows, Bengaluru and
  Chennai." Then compare out loud.
- When the result is surprising, say so and look at the input rows, rather
  than changing the query at random.
- Syntax slips (a missing GROUP BY column) are fine if you read the error and
  fix it calmly; interviewers score reasoning, not memory of every function.

### 5. In AI-pair mode

Some backend rounds allow an assistant, and many teams use one daily. In this
track SQL is practised mostly No-AI, but an AI-pair pass is good training in
**reviewing** SQL, which is exactly what AI-assisted rounds score (verifying
output, catching AI bugs). The typical AI SQL bugs are the same traps as in
the picture: `NOT IN` against a column with NULLs, `AVG` over a nullable
column, `ROW_NUMBER` where ties must be kept, integer division in a percent,
a window over raw rows where daily rows were needed. When an assistant gives
you a query, run it, compare the rows with what the data says, and say which
trap it fell into. `/mock-interview rapid-fire no-ai` drills the one-liners;
for an AI-pair SQL review practice, take any query from the DBMS track's
interview drill, ask the assistant for its version, and review it like a
pull request.

### 6. Common failure patterns

1. **Writing before looking.** Looks like: a query typed from memory of "the
   second highest salary" answer. Costs: correctness and edge cases; the data
   always has a twist. Fix: `TABLE`, `\d`, `SELECT DISTINCT` on the columns
   you filter on, before writing anything.
2. **NOT IN with NULLs.** Looks like: "riders not in (select rider_id from
   orders)" returns nothing. Costs: a wrong empty answer that looks clean.
   Fix: NOT EXISTS, or filter NULLs inside the subquery.
3. **AVG and COUNT quietly skipping NULLs.** Costs: an average that is too
   high. Fix: decide what NULL means for the business (here "no tip" = 0) and
   say it; use coalesce.
4. **Losing ties.** Looks like: ROW_NUMBER for "top rider" or "second
   highest". Costs: a missing row. Fix: ask how ties work; RANK or DENSE_RANK.
5. **Integer division.** Looks like: 66 where 66.7 was expected, or 0.
   Costs: a wrong number. Fix: `100.0 *` before dividing; check that the
   percentages add up to 100.
6. **Never checking the rows.** Looks like: "it ran, so it's right." Costs:
   correctness at most 2. Fix: count the rows and verify one by hand, out loud.

### 7. A full worked round

TiffinBox backend round, the SQL part (Priya, 20 minutes, No-AI). Same
`orders` table as above.

```
[00:00] I: For each customer, their latest delivered order: id, date, amount.
[00:20] C: If two delivered orders share the latest date?
[00:25] I: Take the higher id.
[00:35] C: Customers with no delivered order (Meena) are left out?
[00:40] I: Yes.
[00:50] C: In Postgres, DISTINCT ON fits: one row per customer, the first by my ORDER BY.
        SELECT DISTINCT ON (customer) customer, id, placed_on, amount
        FROM orders WHERE status = 'delivered'
        ORDER BY customer, placed_on DESC, id DESC;
[02:30] C: (runs) Four rows: Anu 8 2026-12-12 180, Kumar 7 2026-12-09 450,
        Priya 4 2026-12-02 300, Ravi 6 2026-12-05 400. Meena absent, as agreed.
        Checking Ravi: orders 1 (12-01) and 6 (12-05); latest is 6. Correct.
[03:30] I: Portable version, without DISTINCT ON?
[03:40] C: ROW_NUMBER() OVER (PARTITION BY customer ORDER BY placed_on DESC, id DESC)
        in a CTE, keep rn = 1. Here ROW_NUMBER is right because we want exactly one row.
[05:00] I: Which customers reordered within 7 days of a previous delivered order?
[05:15] C: "Within 7 days": is exactly 7 days in?
[05:20] I: Yes, 7 counts.
[05:30] C: LAG(placed_on) OVER (PARTITION BY customer ORDER BY placed_on) gives the
        previous date; subtracting two dates gives days. Keep gap <= 7.
[07:30] C: (runs the CTE alone first) gaps: Anu 11, Kumar 7, Ravi 4; first orders NULL.
        Filter gap <= 7: Kumar and Ravi. NULL gaps drop out because NULL <= 7 is unknown.
[08:30] I: Good. Last: each city's share of delivered revenue, in percent, one decimal.
[08:45] C: Plan: GROUP BY city for sum(amount), and the total with sum(sum(amount)) OVER ()
        so I don't need a second query.
[10:30] C: (runs) Bengaluru 53, Chennai 46. That adds to 99, so I'm truncating:
        integer division somewhere. I cast the sum to int while testing. Using 100.0 *
        sum(amount) / sum(sum(amount)) OVER (), rounded to 1.
[12:00] C: (runs) Bengaluru 1230.00, 53.9; Chennai 1050.00, 46.1. Adds to 100.0.
        Check: 1230 / 2280 = 0.5395. Correct.
[12:40] I: This table will have 200 million rows. What would you index for the first query?
[12:50] C: An index on (customer, placed_on DESC, id DESC) with WHERE status = 'delivered'
        as a partial index, so the latest row per customer is the first index entry.
        I'd confirm with EXPLAIN ANALYZE rather than guess.
[14:30] I: That's all for SQL.
```

| Dimension | Score | Evidence |
|---|---|---|
| correctness | 4 | all three answers right and checked by hand (02:30, 07:30, 12:00) |
| complexity (query cost) | 3 | one-pass window for the total (08:45); partial index idea, "confirm with EXPLAIN ANALYZE" (12:50); no cost comparison of DISTINCT ON vs ROW_NUMBER |
| edge cases | 4 | asked about date ties, excluded customers and the 7-day boundary before writing (00:20, 00:35, 05:15) |
| code quality | 3 | readable, ran the CTE alone first (07:30); used an int cast while testing that caused the 99% |
| time management | 3 | three questions in 14.5 minutes; the percent detour cost about 2 minutes |
| communication | 4 | read every result aloud and explained why rows were absent (02:30, 07:30) |

Overall (4 + 3 + 4 + 3 + 3 + 4) / 6 = 3.5 / 4 -> score 83 -> pass. Weak
spot: type habits in arithmetic (int casts, division).

### 8. How to prepare

The lessons this round draws on:
- [SELECT basics - filtering, sorting and NULL](/lessons/dbms-select-basics)
- [Joins - combining tables](/lessons/dbms-joins)
- [Aggregation - COUNT, SUM, GROUP BY and HAVING](/lessons/dbms-aggregation)
- [Subqueries and CTEs - queries inside queries](/lessons/dbms-subqueries-ctes)
- [Window functions - ranks, running totals and top-N per group](/lessons/dbms-window-functions)
- [Indexes - finding rows without reading the whole table](/lessons/dbms-indexes) and
  [Query plans - reading EXPLAIN like a map](/lessons/dbms-query-plans) for the "100 million rows" follow-up
- [The SQL interview round - classic problems, step by step](/lessons/dbms-interview-drill): the full timed drill

Practice routine:
1. For each question family in the table above, solve one question on small
   data, then write down the trap it hides in one line.
2. Always run the five-step loop aloud, even alone: look, ask, write in steps,
   run and read, say why.
3. Do the lab below and the DBMS interview drill with a 45-minute timer.
4. Drill one-liners with `/mock-interview rapid-fire no-ai` (there is no
   separate SQL mock round). For review practice, ask an assistant for a query
   and find its trap before you run it.

## Do it
Open the lab: a TiffinBox database with customers, riders, orders and
payments. Answer six questions a hiring manager asks (idle riders, average
tip, double charges, top rider per city, a running total with a missing day,
late-delivery percentages), each saved as a view and checked row by row.

## Check yourself
Take the quiz: which trap each classic query hides, why NOT IN returns
nothing, RANK vs ROW_NUMBER, and checking a percentage.

## Interview angle
Say the data back before you query it, ask about NULLs, ties and duplicates,
build the query in steps, and read the rows aloud with a reason for each.
Interviewers remember the candidate who said "this adds up to 99, so I'm
truncating somewhere" far longer than the one who typed the right query
silently.
