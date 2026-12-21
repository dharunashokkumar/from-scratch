### Q: Explain ROW_NUMBER, RANK and DENSE_RANK with an example that has ties.
**Mode:** no-ai

All three number rows in the order given by `OVER (ORDER BY ...)`, restarting
in each `PARTITION BY` group. For salaries 90000, 80000, 80000, 70000:
`ROW_NUMBER` gives 1, 2, 3, 4 (unique; the two 80000 rows get 2 and 3 in an
unpredictable order unless I add a tie-breaker such as `id`). `RANK` gives
1, 2, 2, 4: ties share a rank and the next rank skips by the number of tied
rows. `DENSE_RANK` gives 1, 2, 2, 3: ties share and nothing is skipped. I use
ROW_NUMBER when I need exactly N rows or one row per key (dedupe, latest row
per customer), RANK for competition-style ranking, and DENSE_RANK for "nth
highest distinct value".

**Follow-ups:**
- Is ROW_NUMBER deterministic? (Only if the ORDER BY is unique; otherwise ties may swap between runs.)
- What does PERCENT_RANK or CUME_DIST give? (Relative position from 0 to 1; useful for percentiles.)

### Q: Find the second highest salary. Then the nth highest per department.
**Mode:** no-ai

```sql
SELECT DISTINCT salary
FROM (SELECT salary, DENSE_RANK() OVER (ORDER BY salary DESC) AS dr
      FROM employees) t
WHERE dr = 2;
```
DENSE_RANK because "second highest" means the second distinct value; with
ROW_NUMBER or `LIMIT 1 OFFSET 1`, a tie at the top would return the top
salary again. Alternative without windows:
`SELECT MAX(salary) FROM employees WHERE salary < (SELECT MAX(salary) FROM employees)`,
which only works for n = 2. Per department and for any n:
```sql
SELECT dept, salary
FROM (SELECT DISTINCT dept, salary,
             DENSE_RANK() OVER (PARTITION BY dept ORDER BY salary DESC) AS dr
      FROM employees) t
WHERE dr = 3;
```
If the interviewer wants NULL when no such salary exists, wrap the single-value
version as a scalar subquery: `SELECT (SELECT ...) AS nth_salary`.

**Follow-ups:**
- What if salary can be NULL? (In DESC order PostgreSQL puts NULLs first; add NULLS LAST or WHERE salary IS NOT NULL.)
- How fast is this on 10 million rows? (A sort per partition; an index on (dept, salary DESC) helps.)

### Q: Why can you not use a window function in WHERE, and how do you filter on one?
**Mode:** no-ai

Logical order: FROM, WHERE, GROUP BY, HAVING, then window functions are
computed together with SELECT, then DISTINCT, ORDER BY, LIMIT. At WHERE time
the numbers do not exist yet, so PostgreSQL raises "window functions are not
allowed in WHERE". (HAVING runs before them too.) To filter, compute the
window in a subquery or CTE and filter in the outer query:
```sql
WITH ranked AS (
  SELECT e.*, ROW_NUMBER() OVER (PARTITION BY dept ORDER BY salary DESC, id) AS rn
  FROM employees e)
SELECT * FROM ranked WHERE rn <= 3;
```
Because windows run after GROUP BY, they can also rank aggregated groups:
`RANK() OVER (ORDER BY SUM(total) DESC)` in a GROUP BY query. Some databases
(Snowflake, BigQuery, DuckDB) add a `QUALIFY` clause for this; PostgreSQL does not have it.

**Follow-ups:**
- Can ORDER BY use a window function? (Yes, it runs after the windows.)
- What is the PostgreSQL shortcut for "one row per group"? (`SELECT DISTINCT ON (dept) ... ORDER BY dept, salary DESC`.)

### Q: Write a running total of sales by day. What can go wrong?
**Mode:** no-ai

```sql
SELECT day, amount,
       SUM(amount) OVER (ORDER BY day
                         ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS running_total
FROM daily_sales;
```
Without a frame clause, an ORDER BY in OVER defaults to
`RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW`, which includes all
**peers** of the current row. If two rows share a day (per-order data rather
than per-day), both get the total including both, so the total jumps instead
of growing row by row. Writing `ROWS` and making the ORDER BY unique
(`ORDER BY day, id`) fixes that. For a running total per store add
`PARTITION BY store_id`. Missing days are not filled in: if the report needs a
row for every day, generate the dates with `generate_series` and LEFT JOIN
the sales to them first.

**Follow-ups:**
- How do you get a 7-day moving average that is correct when days are missing? (Fill the days first, or use RANGE BETWEEN INTERVAL '6 days' PRECEDING AND CURRENT ROW on a date column.)
- How would you reset the running total each month? (PARTITION BY date_trunc('month', day).)

### Q: An AI assistant wrote this to delete duplicate users, keeping the oldest row per email. Review it.
**Mode:** ai-pair

```sql
DELETE FROM users
WHERE id NOT IN (
  SELECT MIN(id) FROM users GROUP BY lower(email)
);
-- then: CREATE UNIQUE INDEX ON users (email);
```
It mostly works, but I would raise these points:
1. "Oldest" is assumed to mean lowest id. If ids are not in time order
   (UUIDs, imported data) it keeps the wrong row; order by `created_at, id`
   with ROW_NUMBER to say exactly which row survives.
2. It groups by `lower(email)` but the unique index is on `email`, so
   `Ravi@shop.test` and `ravi@shop.test` were treated as duplicates in the
   delete but would both be allowed later. Make them consistent:
   `CREATE UNIQUE INDEX ON users (lower(email))`.
3. Rows with a NULL email all fall into one group and all but one are deleted.
   That is probably not intended: exclude them (`WHERE email IS NOT NULL`).
4. Other tables (orders) may reference the duplicate users; the delete fails on
   the foreign key, or with CASCADE silently deletes their orders. Re-point
   those rows to the kept user first.
5. No preview and no transaction. Run the SELECT first, then `BEGIN`, check
   the row count, `COMMIT`.
```sql
BEGIN;
WITH ranked AS (
  SELECT id, ROW_NUMBER() OVER (PARTITION BY lower(email) ORDER BY created_at, id) AS rn
  FROM users WHERE email IS NOT NULL)
DELETE FROM users u USING ranked r WHERE u.id = r.id AND r.rn > 1;
-- check DELETE n, re-point children beforehand, then COMMIT
CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));
```

**Follow-ups:**
- How do you merge the duplicates' orders into the kept user? (UPDATE orders SET user_id = kept.id FROM (...) mapping before deleting.)
- How do you dedupe a 100-million-row table without locking it for an hour? (Batches by id range, or build a clean copy and swap.)

### Q: Show day-over-day change and flag days where sales dropped more than 20 percent.
**Mode:** no-ai

```sql
SELECT day, amount, prev,
       amount - prev AS change,
       ROUND(100.0 * (amount - prev) / NULLIF(prev, 0), 1) AS pct_change
FROM (SELECT day, amount, LAG(amount) OVER (ORDER BY day) AS prev
      FROM daily_sales) t
WHERE amount < prev * 0.8;
```
`LAG(amount)` reads the previous row by the window's ORDER BY. The first day
has no previous row, so `prev` is NULL and the comparison is unknown, which
correctly drops it. `NULLIF(prev, 0)` avoids division by zero. The filter has
to be outside, because the LAG value is not available in the same query's
WHERE. If a day can be missing, LAG compares with the last day that exists,
not the calendar day before; fill missing days first if that matters.

**Follow-ups:**
- Week over week? (`LAG(amount, 7)` on daily data with no gaps, or join on day - 7.)
- Compare each day with the same weekday's average? (AVG(amount) OVER (PARTITION BY extract(dow FROM day)).)
