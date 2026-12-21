---
id: dbms-interview-drill
title: The SQL interview round - classic problems, step by step
track: dbms
level: 3
minutes: 60
prerequisites: [dbms-joins, dbms-aggregation, dbms-subqueries-ctes, dbms-window-functions, dbms-indexes]
skills: [sql-interview-method, nth-highest, duplicates, self-join, top-n-per-group, gaps-and-islands, running-totals, anti-join, pivot-filter, period-over-period, schema-design]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Almost every backend, data and DevOps interview loop has a live SQL round:
a shared editor, a small schema, and "find the second highest salary", "top 3
per department", "users with a 3-day login streak". The questions repeat
across companies, and so do the traps: ties, NULLs, missing months, NOT IN.
Interviewers score more than the final query: did you ask about ties, did you
try it on sample rows, did you mention an index? This lesson gives you a
method to say out loud and walks through the classic problems one by one on
the employees, shop and logins data you will use in the lab.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** It is prize day at school and the class teacher
must read out the "second best mark" from the marks register. Two students,
Meena and Anu, both scored the top mark, and one student, Vijay, was absent
(no mark written). A careless teacher sorts the register, skips the first
line and reads the second: but the absent student's blank line was sorted to
the top, and the next line is Anu, who shares first place. So the teacher
announces a first-place mark as the "second best", wrong twice. A careful
teacher first **asks the principal** "if two students tie for first, is the
next one second or third?" and "do absent students count?", then **writes a
few lines on the board** with a tie and a blank, gives **positions**
(1, 1, 2, 3 ... the "dense" way), and only then reads out position 2.
Every classic SQL interview question is this teacher's job: ask, sketch,
rank or group, check on the sample, then answer.

- interview question = the principal's request ("second best mark")
- clarifying question = asking the principal about ties and absentees (before writing anything)
- sample data = the few lines on the board (with a tie and a blank on purpose)
- NULL = the absent student's blank (not zero, not a mark: unknown)
- `ORDER BY salary DESC` = sorting the register (PostgreSQL puts blanks FIRST when descending)
- `DENSE_RANK()` = positions where ties share a place and the next place is the next number (1,1,2)
- `RANK()` = positions where ties share a place and a number is skipped after them (1,1,3)
- `ROW_NUMBER()` = just counting lines 1,2,3,... (ties get different numbers, by chance)
- `PARTITION BY dept_id` = giving positions separately inside each class section
- island = a run of days in a row with no gap (a login streak)
- `EXISTS` / `NOT EXISTS` = "is there at least one such line?" / "is there none?"

Ranking tools and what they do to ties and blanks:

```
tool (NULL filtered out unless noted)  plain meaning                     answer on 150,150,130,120 + one NULL
ORDER BY x DESC OFFSET 1, NULL kept    skip one line, read the next      150: NULL sorts first, then a tie (wrong twice)
max(x) WHERE x < (SELECT max(x) ...)   biggest value below the top       130 (right, but only for n = 2)
ROW_NUMBER() OVER (...) = 2            the second line, whatever it is   150 (the other half of the tie)
RANK() OVER (...) = 2                  places with gaps after ties       no row at all (places are 1,1,3,4)
DENSE_RANK() OVER (...) = 2            second distinct value             130 (right)
DENSE_RANK() = 2, NULL kept            the NULL takes place 1            150 (wrong: NULL first when DESC)
```

🎬 **What the database does, step by step.** First, top 3 salaries per
department for Engineering, with
`DENSE_RANK() OVER (PARTITION BY dept_id ORDER BY salary DESC)` and
`WHERE rnk <= 3`. Then the login streaks of Ravi.

```
TOP 3 IN ENGINEERING (rows of partition dept_id = 1, sorted by salary DESC)

row looked at          salary     dense_rank   rnk <= 3 ?   result so far
---------------------  ---------  -----------  -----------  -------------------------------
1: Meena               150000     1            yes          Meena
2: Anu                 150000     1 (tie)      yes          Meena, Anu
3: Kumar               130000     2            yes          ... Kumar
4: Ravi                120000     3            yes          ... Ravi
5: Priya                90000     4            no           (dropped)
6: Arjun                90000     4 (tie)      no           (dropped)
partition ends -> next department starts again at rank 1
Engineering keeps 4 people for "top 3": ties share a place.
With ROW_NUMBER it would keep 3 and drop Ravi or Anu by chance.

RAVI'S LOGIN STREAKS (gaps and islands: date - ROW_NUMBER() is the same within a streak)

step                                 rows                                          note
-----------------------------------  --------------------------------------------  ------------------------------
raw logins                           12-01, 12-02, 12-02, 12-03, 12-05, 12-06, 12-09  12-02 twice
DISTINCT user_name, login_date       12-01, 12-02, 12-03, 12-05, 12-06, 12-09          duplicate gone
row 1: 12-01, row_number 1           12-01 - 1 day = 11-30                           island key 11-30
row 2: 12-02, row_number 2           12-02 - 2 days = 11-30                          same key: same island
row 3: 12-03, row_number 3           12-03 - 3 days = 11-30                          same island
row 4: 12-05, row_number 4           12-05 - 4 days = 12-01                          gap -> new key
row 5: 12-06, row_number 5           12-06 - 5 days = 12-01                          same island
row 6: 12-09, row_number 6           12-09 - 6 days = 12-03                          gap -> new key
no more rows -> GROUP BY key         11-30: 12-01..12-03 (3 days)
                                     12-01: 12-05..12-06 (2 days)
                                     12-03: 12-09..12-09 (1 day)
```

What if you skip the DISTINCT? The second 12-02 gets row number 3, so
12-02 and 12-03 get key 11-29 while 12-05 and 12-06 land on 11-30 next to
12-01 and the first 12-02, and you report a bogus 4-day streak that has a
gap in it.

## Learn

### 1. The method: say it out loud
1. **Clarify.** Ties: "second highest distinct salary, or second person?"
   NULLs: "ignore employees without a salary?" Scope: "per department or
   overall?" Output: "which columns, what order?" Empty case: "and if there
   is no second salary, NULL or no row?"
2. **Sketch sample data**: 4-6 rows that include a tie and a NULL.
3. **Name the pattern** (the diagram's map): ranking, duplicates, self join,
   islands, anti join, window over time.
4. **Write it in small CTEs** (`WITH step1 AS (...)`), one idea each.
5. **Test by hand** on your sample rows, and run it if you can.
6. **Talk cost**: which index helps, what happens at 100 million rows.

### 2. Second and nth highest salary
The naive answer is wrong twice on our data:
```
lab=# SELECT salary FROM employees ORDER BY salary DESC OFFSET 1 LIMIT 1;
  salary
-----------
 150000.00
```
Vijay's NULL sorts first (PostgreSQL treats NULL as larger than any value),
and Anu ties with Meena. Two right answers:
```sql
-- only for n = 2
SELECT max(salary) AS salary FROM employees
WHERE salary < (SELECT max(salary) FROM employees);                    -- 130000.00
-- any n: distinct values ranked
SELECT DISTINCT salary FROM (
  SELECT salary, DENSE_RANK() OVER (ORDER BY salary DESC) AS r
  FROM employees WHERE salary IS NOT NULL) t
WHERE r = 2;                                                           -- 130000.00
```
Changing `r = 2` to `r = 3` gives 120000.00. `max()` ignores NULLs on its own;
the window version needs the explicit `WHERE salary IS NOT NULL`.

### 3. Find duplicates, then delete them
"Same email" usually means same email in any letter case, and NULL is
missing data, not a duplicate:
```
lab=# SELECT lower(email) AS email, count(*) AS n FROM signups
      WHERE email IS NOT NULL GROUP BY lower(email) HAVING count(*) > 1 ORDER BY n DESC;
       email        | n
--------------------+---
 kumar@shop.example | 3
 ravi@shop.example  | 2
```
`HAVING` filters groups after `GROUP BY`, the way `WHERE` filters rows before
it. To **delete** duplicates and keep the oldest (smallest id) of each:
```
lab=# DELETE FROM signups s USING signups k
      WHERE lower(s.email) = lower(k.email) AND s.id > k.id RETURNING s.id, s.email;
 id |       email
----+--------------------
  6 | KUMAR@shop.example
  5 | kumar@shop.example
  3 | Ravi@Shop.Example
(3 rows)
```
Each row is deleted if some other row with the same email has a smaller id.
The NULL rows survive because `NULL = NULL` is not true. The other common
version numbers each group with `ROW_NUMBER() OVER (PARTITION BY lower(email) ORDER BY id)`
and deletes `rn > 1`. Say you would run it in a transaction, check the
count, and then add a unique index on `lower(email)` so it cannot happen again.

### 4. Employees who earn more than their manager
A **self join**: the same table twice, once as employee `e`, once as
manager `m`.
```
lab=# SELECT e.name, e.salary, m.name AS manager, m.salary AS manager_salary
      FROM employees e JOIN employees m ON m.id = e.manager_id
      WHERE e.salary > m.salary;
  name   |  salary   | manager | manager_salary
---------+-----------+---------+----------------
 Kumar   | 130000.00 | Ravi    |      120000.00
 Lakshmi | 115000.00 | Divya   |      110000.00
```
Edge cases to mention: Anu earns the same as Meena (not "more"), Hari's
manager Vijay has a NULL salary (`60000 > NULL` is unknown, so Hari is not
listed), and top managers have `manager_id` NULL (the inner join drops them).

### 5. Top N per group
The window functions side by side on the whole company:
```
  name   |  salary   | rnk | drnk | rn
---------+-----------+-----+------+----
 Anu     | 150000.00 |   1 |    1 |  1
 Meena   | 150000.00 |   1 |    1 |  2
 Kumar   | 130000.00 |   3 |    2 |  3
 Ravi    | 120000.00 |   4 |    3 |  4
 Lakshmi | 115000.00 |   5 |    4 |  5
```
For "top 3 per department" add `PARTITION BY dept_id`, filter NULL salaries
inside, and filter the rank **outside**, because a window function cannot
appear in its own query's `WHERE` (WHERE runs before windows are computed):
```sql
SELECT d.name AS dept, r.name, r.salary
FROM (SELECT e.*, DENSE_RANK() OVER (PARTITION BY dept_id ORDER BY salary DESC) AS rnk
      FROM employees e WHERE salary IS NOT NULL) r
JOIN departments d ON d.id = r.dept_id
WHERE r.rnk <= 3;
```
Engineering returns 4 people, Sales 4 (Karthik and Suresh tie), Support 3.
Ask which tie rule they want: DENSE_RANK (tied values share a place),
RANK, or ROW_NUMBER (exactly 3 rows, ties broken by another column).

### 6. Gaps and islands: streaks
The trick from the trace: in a run of consecutive dates, the date and the row
number both go up by 1, so `date - row_number` stays constant. Without
removing the duplicate login first, the keys are wrong:
```
 user_name | login_date | rn |    grp
-----------+------------+----+------------
 Ravi      | 2026-12-01 |  1 | 2026-11-30
 Ravi      | 2026-12-02 |  2 | 2026-11-30
 Ravi      | 2026-12-02 |  3 | 2026-11-29
 Ravi      | 2026-12-03 |  4 | 2026-11-29
 Ravi      | 2026-12-05 |  5 | 2026-11-30
 Ravi      | 2026-12-06 |  6 | 2026-11-30
 Ravi      | 2026-12-09 |  7 | 2026-12-02
```
12-05 and 12-06 now share 11-30 with 12-01, a bogus island across a gap.
With `SELECT DISTINCT user_name, login_date` first and then
`GROUP BY user_name, grp`, the result is correct:
```
 user_name | streak_start | streak_end | days
-----------+--------------+------------+------
 Anu       | 2026-12-01   | 2026-12-01 |    1
 Anu       | 2026-12-03   | 2026-12-06 |    4
 Kumar     | 2026-12-10   | 2026-12-10 |    1
 Ravi      | 2026-12-01   | 2026-12-03 |    3
 Ravi      | 2026-12-05   | 2026-12-06 |    2
 Ravi      | 2026-12-09   | 2026-12-09 |    1
```
"Users with a streak of 3 or more" is then `HAVING count(*) >= 3`.

### 7. Running totals
`SUM(total) OVER (ORDER BY ordered_on, id)` adds up every row up to the
current one:
```
 id  | ordered_on |  total  | running_total
-----+------------+---------+---------------
 101 | 2026-01-10 |  600.00 |        600.00
 102 | 2026-01-20 |  400.00 |       1000.00
 103 | 2026-02-05 | 1500.00 |       2500.00
```
Add a unique tie-breaker (`id`) to the `ORDER BY`: with only the date, rows
on the same date are summed together (the default frame is RANGE, which
treats equal dates as one step).

### 8. Bought A but not B
"Customers who bought a Pen but never a Notebook." Guest order 106 has no
customer and bought a Notebook, so a `NOT IN` list contains a NULL:
```
lab=# SELECT name FROM customers WHERE id NOT IN (
        SELECT o.customer_id FROM orders o JOIN order_items oi ON oi.order_id = o.id
        WHERE oi.product_id = 2);
 name
------
(0 rows)
```
`x NOT IN (3, NULL)` means `x <> 3 AND x <> NULL`, and the second part is
never true. Use `EXISTS (a Pen order of this customer) AND NOT EXISTS (a
Notebook order of this customer)`: it returns Anu and Priya, each once even
though Priya bought Pens twice, because EXISTS only asks "is there at least
one?".

### 9. Pivot with FILTER
`count(*) FILTER (WHERE ...)` turns rows into columns. The trap with a
LEFT JOIN: Legal has no employees, and its one NULL-filled row counted as an
"unknown salary" in the first try (`count(*) FILTER (WHERE e.salary IS NULL)`
gave Legal 1). Count a column of the right table instead:
```
    dept     | staff | high | low | unknown
-------------+-------+------+-----+---------
 Engineering |     6 |    4 |   2 |       0
 Legal       |     0 |    0 |   0 |       0
 Sales       |     4 |    2 |   2 |       0
 Support     |     4 |    0 |   3 |       1
```
(`staff` is `count(e.id)`, `unknown` is `count(e.id) FILTER (WHERE e.salary IS NULL)`.)

### 10. Month-over-month growth
`GROUP BY date_trunc('month', ordered_on)` silently skips April, which had
no orders, so "growth from March" would be computed against the wrong month.
Generate the months first, LEFT JOIN, then use `LAG()` (the previous row's
value) and guard the division:
```
   month    | revenue | growth_pct
------------+---------+------------
 2026-01-01 | 1000.00 |
 2026-02-01 | 1500.00 |       50.0
 2026-03-01 | 1200.00 |      -20.0
 2026-04-01 |       0 |     -100.0
 2026-05-01 |  800.00 |
 2026-06-01 | 1000.00 |       25.0
```
`NULLIF(prev, 0)` turns a zero into NULL, so May shows NULL instead of a
division-by-zero error.

### 11. "Design a schema": URL shortener in five steps
1. **Requirements**: create a short code for a long URL; redirect by code
   (100x more reads than writes); count clicks; optional expiry.
2. **Tables**:
   ```sql
   CREATE TABLE links (
     id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
     code       text NOT NULL UNIQUE,          -- base62 of id, e.g. 'aZ3x9'
     long_url   text NOT NULL,
     owner_id   bigint REFERENCES users(id),
     created_at timestamptz NOT NULL DEFAULT now(),
     expires_at timestamptz
   );
   CREATE TABLE clicks (link_id bigint NOT NULL REFERENCES links(id),
                        clicked_at timestamptz NOT NULL, country text);
   ```
3. **Hot path**: `SELECT long_url FROM links WHERE code = $1` uses the
   unique index on `code`; put a cache (Redis) in front, because the same
   popular links are read again and again.
4. **Writes**: clicks are a huge append-only stream. Do not
   `UPDATE links SET clicks = clicks + 1` on every redirect (one hot row,
   lock waits); insert into `clicks` or a queue and aggregate later,
   partitioning `clicks` by month.
5. **Edge cases**: duplicate long URLs (allowed?), code collisions (UNIQUE
   handles them), expired links, abuse.

### 12. "How would you scale reads and writes?"
Climb the ladder, cheapest first, and say what each costs:
1. Fix queries and indexes (lessons 10, 15, 19). Most "scale" problems end here.
2. Cache hot reads (Redis) with a clear expiry and invalidation rule.
3. Read replicas for reads that can be a little stale (lesson 17).
4. Connection pooling (PgBouncer), so thousands of app connections share a
   few server connections.
5. Partition big tables by time; archive old data.
6. Writes: batch them, move slow work to a queue, and only then shard by a
   key that matches the main query (lesson 18).

## Do it
Open the lab: seven classic problems on employees, signups, logins and the
shop, each saved as a view. The data hides the usual traps (a tie at the top,
a NULL salary, a NULL email, a duplicate login, a guest order, a month with no
orders), and the checker compares your exact rows.

## Check yourself
Take the quiz: RANK versus DENSE_RANK versus ROW_NUMBER, where NULLs sort,
why NOT IN returns nothing, why a window function cannot go in WHERE, and how
to spot a missing month.

## Interview angle
Start every question with two or three clarifying questions (ties, NULLs,
empty result), sketch sample rows with a tie and a NULL, name the pattern,
write it in readable CTEs, then test it on your sample out loud. Finish with
cost: "an index on (dept_id, salary DESC) helps the top-N query; at 100
million rows I would precompute it". In the AI-pair version, expect to review
a generated query and find the tie, NULL or NOT IN bug in it.
