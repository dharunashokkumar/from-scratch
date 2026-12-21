### Q: Find the second highest salary. Then generalise to the nth.
**Mode:** no-ai

First I clarify: second highest distinct value or second person? Ignore
NULL salaries? If there is no second value, return NULL or no row? Then:
```sql
-- n = 2, returns NULL if there is none
SELECT max(salary) FROM employees
WHERE salary < (SELECT max(salary) FROM employees);

-- any n, distinct values, ties share a place
SELECT DISTINCT salary
FROM (SELECT salary, DENSE_RANK() OVER (ORDER BY salary DESC) AS r
      FROM employees WHERE salary IS NOT NULL) t
WHERE r = :n;
```
I test it on 150, 150, 130, 120, NULL: the answer must be 130. I mention why
`ORDER BY salary DESC LIMIT 1 OFFSET 1` is wrong: NULLs sort first in DESC in
PostgreSQL and ties return 150 again. For a big table an index on `salary`
lets the max/subquery version read only the top of the index.

**Follow-ups:**
- Per department? (Add PARTITION BY dept_id and return dept with the salary.)
- RANK vs DENSE_RANK here? (RANK leaves a gap after the tie, so rank 2 does not exist on this data.)

### Q: Write "top 3 earners per department" and explain how you handle ties.
**Mode:** no-ai

```sql
WITH ranked AS (
  SELECT e.*, DENSE_RANK() OVER (PARTITION BY dept_id ORDER BY salary DESC) AS rnk
  FROM employees e
  WHERE salary IS NOT NULL AND dept_id IS NOT NULL
)
SELECT d.name AS dept, r.name, r.salary
FROM ranked r JOIN departments d ON d.id = r.dept_id
WHERE r.rnk <= 3
ORDER BY d.name, r.salary DESC, r.name;
```
The rank is filtered in the outer query because window functions are
computed after WHERE. I ask about ties first: DENSE_RANK keeps everyone in the
top 3 distinct salary levels (Engineering returns 4 people because Meena and
Anu tie), RANK keeps people whose position is at most 3, and ROW_NUMBER
returns exactly 3 with a tie-breaker such as `hired_on`. I filter NULL
salaries inside, otherwise NULL ranks first in DESC. Index: `(dept_id, salary DESC)`.

**Follow-ups:**
- How would you do it without window functions? (Correlated subquery: count distinct higher salaries in the same department < 3.)
- What about departments with no employees? (LEFT JOIN from departments if they must appear.)

### Q: Find users with a login streak of at least 3 consecutive days.
**Mode:** no-ai

This is gaps and islands. One row per user per day first (a user can log in
twice a day), then `login_date - ROW_NUMBER()` is constant within a run:
```sql
WITH days AS (SELECT DISTINCT user_name, login_date FROM logins),
g AS (SELECT user_name, login_date,
             login_date - (ROW_NUMBER() OVER (PARTITION BY user_name ORDER BY login_date))::int AS grp
      FROM days)
SELECT user_name, min(login_date) AS streak_start, max(login_date) AS streak_end, count(*) AS days
FROM g GROUP BY user_name, grp
HAVING count(*) >= 3;
```
I trace Ravi on the board: 12-01, 12-02, 12-03 all give 11-30, 12-05 gives
12-01, so the first island is 3 days. Without DISTINCT the duplicate 12-02
shifts the row numbers and merges islands across a gap.

**Follow-ups:**
- Another way? (LAG(login_date) and start a new group when the gap is more than 1 day, then a running SUM of the "new group" flags.)
- Timezones? (Convert login timestamps to the user's local date before taking the date.)

### Q: Customers who bought product A but never product B. Why not NOT IN?
**Mode:** no-ai

```sql
SELECT c.name FROM customers c
WHERE EXISTS (SELECT 1 FROM orders o JOIN order_items oi ON oi.order_id = o.id
              WHERE o.customer_id = c.id AND oi.product_id = :a)
  AND NOT EXISTS (SELECT 1 FROM orders o JOIN order_items oi ON oi.order_id = o.id
              WHERE o.customer_id = c.id AND oi.product_id = :b);
```
EXISTS returns each customer once even if they bought A many times, so no
DISTINCT is needed. `NOT IN (SELECT customer_id ...)` breaks as soon as one
order has a NULL customer_id (a guest order): `x NOT IN (..., NULL)` is never
true and the query returns zero rows. An alternative is
`GROUP BY customer HAVING bool_or(product = A) AND NOT bool_or(product = B)`.
Indexes: `order_items(product_id)` and `orders(customer_id)`.

**Follow-ups:**
- How does PostgreSQL run NOT EXISTS? (As an anti join, usually hash anti join.)
- Bought A and later bought B? (Compare order dates inside the EXISTS.)

### Q: An AI assistant wrote this month-over-month revenue query. Review it.
**Mode:** ai-pair

```sql
SELECT date_trunc('month', ordered_on) AS month,
       sum(total) AS revenue,
       (sum(total) - LAG(sum(total)) OVER (ORDER BY date_trunc('month', ordered_on)))
         / LAG(sum(total)) OVER (ORDER BY date_trunc('month', ordered_on)) * 100 AS growth_pct
FROM orders
GROUP BY 1;
```
Problems:
1. Missing months: a month with no orders produces no group, so LAG compares
   May with March and April never appears. Generate months with
   `generate_series` and LEFT JOIN orders, `coalesce(sum(total), 0)`.
2. Division by zero: once April is 0, May's growth divides by zero and the
   query errors. Use `NULLIF(prev, 0)`.
3. No rounding and no ORDER BY on the output; the result order is not
   guaranteed.
4. Cancelled or refunded orders may need to be excluded; ask.
5. `date_trunc('month', ...)` returns a timestamp with time zone even for a
   date column (the date is cast first), so month boundaries follow the
   session time zone; cast the result to date and be explicit about the zone.
Fixed version: months CTE, LEFT JOIN, revenue with coalesce, then
`round(100.0 * (revenue - LAG(revenue) OVER w) / NULLIF(LAG(revenue) OVER w, 0), 1)`
with `WINDOW w AS (ORDER BY month)`, ordered by month. I would test it on
data with an empty month on purpose.

**Follow-ups:**
- Year-over-year instead? (LAG(revenue, 12) on a complete monthly series, or join the series to itself on month - interval '1 year'.)
- How do you make it fast on 500 million orders? (Pre-aggregate daily revenue in a summary table or materialized view.)

### Q: Design the tables for a ride booking app, then say how you would scale it.
**Mode:** no-ai

Clarify scope: riders request rides, drivers accept, a ride has a status
history, a fare and a payment. Tables: `riders`, `drivers` (with
`vehicle` details), `rides (id, rider_id FK, driver_id FK NULL until
accepted, status, pickup point, drop point, requested_at, accepted_at,
completed_at, fare numeric, currency)`, `ride_events (ride_id, status,
at)` as an append-only history, and `payments (ride_id UNIQUE, amount,
status, provider_ref UNIQUE)`. Constraints: CHECK on status values, fare >= 0,
a partial unique index so a driver has at most one active ride:
`CREATE UNIQUE INDEX ON rides (driver_id) WHERE status IN ('accepted','ongoing')`.
Accepting a ride is a race: `UPDATE rides SET driver_id = $1, status = 'accepted'
WHERE id = $2 AND status = 'requested'` and check that 1 row changed.
Hot queries: rider's history `(rider_id, requested_at DESC)`, driver's history,
nearby drivers by location (PostGIS or a geo index in a separate service fed by
live location pings, not the main database). Scaling: indexes and a cache
first, read replicas for history pages, location pings in a fast store, and
shard by city if one primary is not enough, since rides almost never cross
cities.

**Follow-ups:**
- How do you stop two drivers accepting the same ride? (The conditional UPDATE above; only one sees 1 row updated.)
- Where would you store live driver locations? (Redis with geo commands or an in-memory service; the database stores only ride points.)
