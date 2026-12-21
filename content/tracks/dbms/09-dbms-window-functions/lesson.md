---
id: dbms-window-functions
title: Window functions - ranks, running totals and top-N per group
track: dbms
level: 1
minutes: 45
prerequisites: [dbms-aggregation, dbms-subqueries-ctes]
skills: [window-functions, partition-by, row-number-rank-dense-rank, running-total, window-frames, lag-lead, ntile, top-n-per-group, deduplication]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
GROUP BY answers "one number per group" but throws away the rows. Many real
questions need the rows **and** a number computed from their neighbours:
"rank employees inside each department", "top 2 earners per department",
"running total of sales by day", "change from yesterday", "delete duplicate
signups but keep the first one". These are **window functions**, and they
are the single most asked advanced SQL topic in backend and data interviews:
the nth highest salary, ROW_NUMBER versus RANK versus DENSE_RANK, top-N per
group, de-duplication. Without them you write slow, fragile self-joins.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A school keeps a **marks register**: one line per
student, with the student's section and marks. The head teacher wants to
write a **rank** next to every student, inside their own section, without
rubbing anyone out. So the teacher tears the register into **one page per
section**, sorts each page from highest to lowest marks, and walks down the
page with a **cardboard window** (a frame with a hole) that shows the current
line and some lines around it. For each line the teacher looks through the
window, writes a number in a new column, and moves the window down one line.
The register keeps every student; it only gains columns. In our database the
register is the `employees` table: department plays the section and salary
plays the marks.

- window function = a number written next to **each row**, worked out from other rows; no row disappears
- `OVER (...)` = "this is a window function, and here is how to set up the window"
- `OVER ()` (empty) = the whole register is one page: every row sees every row
- `PARTITION BY dept` = tear the register into one page per department; pages never see each other
- `ORDER BY salary DESC` inside OVER = sort each page before walking down it
- frame = the hole in the cardboard: which rows around the current one are visible (`ROWS BETWEEN 2 PRECEDING AND CURRENT ROW`)
- `ROW_NUMBER()` = write 1, 2, 3, 4 down the page, never a repeat, even for a tie
- `RANK()` = ties share a rank, then skip: 1, 2, 2, **4** (sports-day style)
- `DENSE_RANK()` = ties share a rank, no gap: 1, 2, 2, **3**
- `SUM(...) OVER (ORDER BY day)` = a running total: add the current line to everything above it
- `LAG(col)` / `LEAD(col)` = peek at the line just above / just below
- `NTILE(3)` = cut the page into 3 nearly equal bands
- `FIRST_VALUE(col)` = read the top line of the page

The ranking functions side by side, for salaries 90000, 80000, 80000, 70000:

```
function       values            meaning                          use it for
-------------  ----------------  -------------------------------  ------------------------------------
ROW_NUMBER()   1, 2, 3, 4        unique position, ties split      top-N with exactly N rows, dedupe
                                 in an unpredictable order        (add a tie-breaker: ORDER BY salary, id)
RANK()         1, 2, 2, 4        ties share, then a gap           "Olympic" ranking
DENSE_RANK()   1, 2, 2, 3        ties share, no gap               nth highest DISTINCT salary
NTILE(2)       1, 1, 2, 2        split into 2 equal buckets       quartiles, salary bands
LAG / LEAD     previous / next   NULL when there is no neighbour  day-over-day change
SUM() OVER (ORDER BY ...)        running total                    default frame groups ties together
```

🎬 **What the database does, step by step.** employees: Lakshmi Engineering
90000, Arjun Engineering 80000, Divya Engineering 80000, Karthik Engineering
70000, Sneha Sales 60000, Vijay Sales 55000, Gopal Sales 50000.

```
SELECT name, salary,
       ROW_NUMBER() OVER w, RANK() OVER w, DENSE_RANK() OVER w
FROM employees
WINDOW w AS (PARTITION BY dept ORDER BY salary DESC);

step                                      ROW_NUMBER  RANK  DENSE_RANK   why
----------------------------------------  ----------  ----  ----------   ------------------------------
split into pages: Engineering (4 rows), Sales (3 rows); sort each page by salary DESC
page Engineering
  row 1: Lakshmi 90000                     1           1     1            first row of the page
  row 2: Arjun 80000                       2           2     2            lower than 90000 -> new rank
  row 3: Divya 80000                       3           2     2            tie with Arjun: RANK and
                                                                          DENSE_RANK repeat, ROW_NUMBER
                                                                          does not
  row 4: Karthik 70000                     4           4     3            RANK skips 3 (two people
                                                                          share 2); DENSE_RANK does not
  end of page -> counters reset
page Sales
  row 1: Sneha 60000                       1           1     1            new page starts again at 1
  row 2: Vijay 55000                       2           2     2
  row 3: Gopal 50000                       3           3     3
  end of page, no more pages -> stop       7 rows out: same 7 rows that went in, 3 new columns

Running total, SUM(amount) OVER (ORDER BY day), daily_sales:
  Dec 1  1000   window = Dec 1                    -> 1000
  Dec 2  1500   window = Dec 1..Dec 2             -> 2500
  Dec 3  1200   window = Dec 1..Dec 3             -> 3700
  Dec 4  1200   window = Dec 1..Dec 4             -> 4900
  Dec 5  2000   window = Dec 1..Dec 5             -> 6900
  no Dec 6 -> stop
```

What if you write `WHERE ROW_NUMBER() OVER (...) <= 2` to get the top 2?
PostgreSQL stops with `ERROR: window functions are not allowed in WHERE`,
because WHERE runs long before the window numbers exist. Compute the number in
a subquery and filter it outside.

## Learn

### 1. A window keeps the rows
Compare GROUP BY with a window function on the same table:
```sql
SELECT dept, AVG(salary)::int AS avg FROM employees GROUP BY dept;
```
```
    dept     |  avg
-------------+-------
 Engineering | 80000
 Sales       | 55000
(2 rows)
```
Seven employees went in, two rows came out. Now the window version:
```sql
SELECT name, dept, salary,
       AVG(salary) OVER () ::int               AS company_avg,
       AVG(salary) OVER (PARTITION BY dept)::int AS dept_avg
FROM employees ORDER BY id;
```
```
  name   |    dept     | salary | company_avg | dept_avg
---------+-------------+--------+-------------+----------
 Lakshmi | Engineering |  90000 |       69286 |    80000
 Arjun   | Engineering |  80000 |       69286 |    80000
 Divya   | Engineering |  80000 |       69286 |    80000
 Karthik | Engineering |  70000 |       69286 |    80000
 Sneha   | Sales       |  60000 |       69286 |    55000
 Vijay   | Sales       |  55000 |       69286 |    55000
 Gopal   | Sales       |  50000 |       69286 |    55000
(7 rows)
```
1. `OVER ()` makes the whole table one window: every row gets the company average.
2. `OVER (PARTITION BY dept)` gives each department its own window.
3. All 7 rows stay. Each row can now be compared with its group:
   `salary - AVG(salary) OVER (PARTITION BY dept)`.
`::int` is PostgreSQL's short way to convert a value to another type (a
**cast**), here to drop the decimals.

### 2. ORDER BY inside OVER, and the three ranks
Inside `OVER`, `ORDER BY` sorts the rows of each partition. The ranking
functions need it. Real output for the query in the trace:
```
  name   |    dept     | salary | row_number | rank | dense_rank
---------+-------------+--------+------------+------+------------
 Lakshmi | Engineering |  90000 |          1 |    1 |          1
 Arjun   | Engineering |  80000 |          2 |    2 |          2
 Divya   | Engineering |  80000 |          3 |    2 |          2
 Karthik | Engineering |  70000 |          4 |    4 |          3
 Sneha   | Sales       |  60000 |          1 |    1 |          1
 Vijay   | Sales       |  55000 |          2 |    2 |          2
 Gopal   | Sales       |  50000 |          3 |    3 |          3
(7 rows)
```
Arjun and Divya earn the same. `ROW_NUMBER` must still give them different
numbers, and **which one gets 2 is not guaranteed**: run it tomorrow and it
may flip. Whenever you use ROW_NUMBER, add a tie-breaker that is unique:
`ORDER BY salary DESC, id`. The `ORDER BY id` at the end of the whole query
only sorts the output; it does not affect the numbers.

The `WINDOW w AS (...)` clause in the trace is a way to name a window once
and reuse it in several functions.

### 3. Top-N per group
"Top 2 earners in each department". Step by step:
1. Number the rows per department: `ROW_NUMBER() OVER (PARTITION BY dept ORDER BY salary DESC, id)`.
2. Window functions are computed in the SELECT step, **after** WHERE, so you
   cannot filter them in the same query (see the what-if line).
3. Wrap the query in a subquery (or CTE) and filter outside.
```sql
SELECT name, dept, salary
FROM (SELECT name, dept, salary,
             ROW_NUMBER() OVER (PARTITION BY dept ORDER BY salary DESC, id) AS rn
      FROM employees) t
WHERE rn <= 2
ORDER BY dept, rn;
```
```
  name   |    dept     | salary
---------+-------------+--------
 Lakshmi | Engineering |  90000
 Arjun   | Engineering |  80000
 Sneha   | Sales       |  60000
 Vijay   | Sales       |  55000
(4 rows)
```
Divya earns the same as Arjun but is cut, because ROW_NUMBER returns exactly 2
per department. If ties should all be included, use `RANK() ... <= 2` or
`DENSE_RANK()`; say which one you chose and why. In the full logical order
from lesson 7, window functions run after FROM, WHERE, GROUP BY and HAVING,
and before ORDER BY and LIMIT. That also means a window can rank **groups**:
`RANK() OVER (ORDER BY COUNT(*) DESC)` in a GROUP BY query ranks departments by size.

### 4. The nth highest salary
The classic interview question. "Second highest salary" means the second
highest **distinct** value, so use DENSE_RANK:
```sql
SELECT DISTINCT salary
FROM (SELECT salary, DENSE_RANK() OVER (ORDER BY salary DESC) AS dr
      FROM employees) t
WHERE dr = 3;
```
It returns 70000 for the third highest. The shortcut
`ORDER BY salary DESC LIMIT 1 OFFSET 2` returns **80000**, wrong, because
it counts Arjun and Divya as two places. Add `PARTITION BY dept` for "nth
highest per department". If nobody has rank n, the query returns no rows; an
interviewer may ask you to return NULL instead (wrap it:
`SELECT (SELECT ...) AS third_highest`).

### 5. Running totals and frames
`SUM(amount) OVER (ORDER BY day)` gives a running total (see the trace). The
rows a window function sees for the current row are called the **frame**.
With ORDER BY and no frame written, the default is
`RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW`: from the first row up
to the current row **and all its peers**. **Peers** are rows with the same
ORDER BY value. That causes the ties surprise. Orders 102 and 103 are both
on Dec 2:
```sql
SELECT id, ordered_on, total,
  SUM(total) OVER (ORDER BY ordered_on) AS default_frame,
  SUM(total) OVER (ORDER BY ordered_on
                   ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS rows_frame
FROM orders ORDER BY ordered_on, id;
```
```
 id  | ordered_on | total  | default_frame | rows_frame
-----+------------+--------+---------------+------------
 101 | 2026-12-01 | 130.00 |        130.00 |     130.00
 102 | 2026-12-02 | 400.00 |        830.00 |     530.00
 103 | 2026-12-02 | 300.00 |        830.00 |     830.00
 104 | 2026-12-03 | 100.00 |        930.00 |     930.00
(4 rows)
```
With the default RANGE frame, both Dec 2 orders see each other, so both show
830. With `ROWS`, the frame stops at the current physical row, giving a true
row-by-row running total (but the order of 102 and 103 is again arbitrary
unless you add `id` to the ORDER BY). Rule: write the frame explicitly, or
make the ORDER BY unique.

Frames also give **moving averages**. A 3-day moving average looks at the
current day and the 2 rows before it:
```sql
SELECT day, amount,
  ROUND(AVG(amount) OVER (ORDER BY day
        ROWS BETWEEN 2 PRECEDING AND CURRENT ROW), 2) AS avg_3day
FROM daily_sales ORDER BY day;
```
```
    day     | amount  | avg_3day
------------+---------+----------
 2026-12-01 | 1000.00 |  1000.00
 2026-12-02 | 1500.00 |  1250.00
 2026-12-03 | 1200.00 |  1233.33
 2026-12-04 | 1200.00 |  1300.00
 2026-12-05 | 2000.00 |  1466.67
(5 rows)
```
The first two days have fewer than 3 rows in the frame, so they average what
they have. `ROWS` counts rows, not days: if a day is missing from the table,
the "3 days" silently cover a longer stretch.

### 6. LAG and LEAD: compare with the neighbour
```sql
SELECT day, amount,
       LAG(amount) OVER (ORDER BY day) AS prev,
       amount - LAG(amount) OVER (ORDER BY day) AS change,
       LEAD(amount) OVER (ORDER BY day) AS next
FROM daily_sales ORDER BY day;
```
```
    day     | amount  |  prev   | change  |  next
------------+---------+---------+---------+---------
 2026-12-01 | 1000.00 |         |         | 1500.00
 2026-12-02 | 1500.00 | 1000.00 |  500.00 | 1200.00
 2026-12-03 | 1200.00 | 1500.00 | -300.00 | 1200.00
 2026-12-04 | 1200.00 | 1200.00 |    0.00 | 2000.00
 2026-12-05 | 2000.00 | 1200.00 |  800.00 |
(5 rows)
```
`LAG` on the first row and `LEAD` on the last have no neighbour and return
NULL. `LAG(amount, 7)` looks 7 rows back (week over week), and
`LAG(amount, 1, 0)` returns 0 instead of NULL. LAG and LEAD ignore the frame;
they only need the ORDER BY.

### 7. NTILE and FIRST_VALUE
`NTILE(3) OVER (ORDER BY salary DESC)` splits 7 people into bands of 3, 2
and 2 (Lakshmi, Arjun, Divya in band 1; Karthik, Sneha in band 2; Vijay,
Gopal in band 3). `FIRST_VALUE(name) OVER (PARTITION BY dept ORDER BY salary
DESC)` writes the department's top earner on every row (Lakshmi for
Engineering, Sneha for Sales), so `salary - FIRST_VALUE(salary) OVER (...)`
is the gap to the top. Careful with `LAST_VALUE`: with the default frame
the "last" row is the current row, so you need
`ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING`.

### 8. Deleting duplicates with ROW_NUMBER
The `signups` table has the same email several times (ids 1, 3, 6 are
ravi@shop.test; 2 and 5 are anu@shop.test). Keep the lowest id per email:
1. Number each email's rows from the lowest id:
   `ROW_NUMBER() OVER (PARTITION BY email ORDER BY id) AS rn`.
2. Every row with `rn > 1` is a duplicate.
3. Delete those ids.
```sql
DELETE FROM signups
WHERE id IN (SELECT id
             FROM (SELECT id, ROW_NUMBER() OVER (PARTITION BY email ORDER BY id) AS rn
                   FROM signups) t
             WHERE rn > 1);
-- DELETE 3
```
Ids 1, 2 and 4 remain. Run the inner SELECT first and look at it (lesson 5's
safe habit), and afterwards add a unique constraint on email so duplicates
cannot come back.

## Do it
Open the lab: on a real PostgreSQL 17 database you will rank salaries per
department with DENSE_RANK, pick the top 2 per department, find the second
highest distinct salary, build a running total and a 3-day moving average,
compute day-over-day change with LAG, and delete duplicate signups keeping
the lowest id.

## Check yourself
Take the quiz: the three ranks with ties, where window functions run in the
logical order, the default frame surprise, and LAG at the first row.

## Interview angle
Expect "ROW_NUMBER vs RANK vs DENSE_RANK" with a tie example, "second (or
nth) highest salary", "top 3 per department", "running total", "delete
duplicates keeping one", and "why can I not use a window function in WHERE?".
Strong candidates add a unique tie-breaker without being asked, mention the
RANGE-versus-ROWS frame difference, and say whether ties should be included.
