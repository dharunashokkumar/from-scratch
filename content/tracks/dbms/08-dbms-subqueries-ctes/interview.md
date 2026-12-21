### Q: Find customers who have never placed an order. Why not NOT IN?
**Mode:** no-ai

```sql
SELECT c.id, c.name
FROM customers c
WHERE NOT EXISTS (SELECT 1 FROM orders o WHERE o.customer_id = c.id);
```
NOT EXISTS asks, for each customer, "is there no matching order?", and
PostgreSQL turns it into an anti join. `WHERE id NOT IN (SELECT customer_id
FROM orders)` looks equivalent but breaks as soon as one `customer_id` is
NULL (a guest order): `x NOT IN (1, 2, NULL)` means `x <> 1 AND x <> 2 AND
x <> NULL`, the last comparison is unknown, so no row is ever true and the
query returns zero rows without any error. If I had to use NOT IN, I would add
`WHERE customer_id IS NOT NULL` inside the subquery. The LEFT JOIN ...
`WHERE o.id IS NULL` version is also correct.

**Follow-ups:**
- Does IN (not NOT IN) have the same problem? (No: `1 IN (1, NULL)` is true; a NULL only stops a match from being false.)
- What index helps this query? (orders(customer_id).)

### Q: Find employees who earn more than the average salary of their own department.
**Mode:** no-ai

A correlated subquery compares each employee with their department's average:
```sql
SELECT e.name, e.dept, e.salary
FROM employees e
WHERE e.salary > (SELECT AVG(e2.salary) FROM employees e2
                  WHERE e2.dept = e.dept);
```
The inner query mentions `e.dept`, so logically it runs per employee. For big
tables it is often cheaper to compute each average once and join:
```sql
WITH dept_avg AS (SELECT dept, AVG(salary) AS avg_sal FROM employees GROUP BY dept)
SELECT e.name, e.dept, e.salary
FROM employees e JOIN dept_avg d ON d.dept = e.dept
WHERE e.salary > d.avg_sal;
```
A window function (`AVG(salary) OVER (PARTITION BY dept)` in a subquery,
lesson 9) does it in one pass. I would check EXPLAIN on real data rather
than assume which is fastest; PostgreSQL sometimes plans them similarly.

**Follow-ups:**
- What does a scalar subquery return when it finds no rows? (NULL; the comparison is then unknown and the row is dropped.)
- How do you show the average next to each row? (Window function, or the CTE join.)

### Q: What is a CTE, and does it make a query faster?
**Mode:** no-ai

A CTE (`WITH name AS (...)`) is a named subquery written before the main
query. Its main benefit is readability: a long report becomes a list of named
steps, and a step can be referenced more than once. It is not a performance
feature by itself. Before PostgreSQL 12, every CTE was materialized: computed
once into a temporary result, and filters from the outer query were not
pushed into it, which sometimes made queries slower. Since 12, a
non-recursive CTE that is referenced once and has no side effects is
inlined, so it performs like a subquery. You can control it with
`AS MATERIALIZED` (compute once, useful when it is expensive and used many
times) or `AS NOT MATERIALIZED`. Data-modifying CTEs (`WITH moved AS (DELETE
... RETURNING *) INSERT ...`) always run exactly once.

**Follow-ups:**
- When would you force MATERIALIZED? (An expensive CTE referenced several times, or to stop the planner from a bad inlined plan.)
- What is a data-modifying CTE good for? (Moving rows between tables atomically: DELETE ... RETURNING into INSERT.)

### Q: Print the org chart: every employee with their level under the CEO.
**Mode:** no-ai

```sql
WITH RECURSIVE chain AS (
  SELECT id, name, 0 AS depth, ARRAY[id] AS path
  FROM employees WHERE manager_id IS NULL            -- anchor: the CEO
  UNION ALL
  SELECT e.id, e.name, ch.depth + 1, ch.path || e.id -- step: next level
  FROM employees e JOIN chain ch ON e.manager_id = ch.id
  WHERE NOT e.id = ANY(ch.path)                      -- guard against loops
)
SELECT repeat('  ', depth) || name AS org, depth
FROM chain ORDER BY path;
```
The anchor returns the starting rows. The step joins the table to the rows
found in the previous round only, so each round adds one level. It stops when
a round adds nothing. Ordering by the path array prints each manager followed
by their whole subtree. The `ANY(ch.path)` check stops infinite recursion if
bad data contains a loop; PostgreSQL 14+ also has a `CYCLE` clause for this.

**Follow-ups:**
- How do you get only the people under one manager? (Anchor on that manager's direct reports.)
- How do you find someone's chain of managers up to the CEO? (Same CTE, but the step joins on `e.id = ch.manager_id`, walking upwards.)

### Q: An AI assistant wrote this to get each customer's latest order. Review it.
**Mode:** ai-pair

```sql
SELECT c.name, o.id, MAX(o.ordered_on) AS latest
FROM customers c JOIN orders o ON o.customer_id = c.id
GROUP BY c.name;
```
It does not run: `o.id` is neither grouped nor aggregated, so PostgreSQL
raises "must appear in the GROUP BY clause". The tempting fix, `GROUP BY
c.name, o.id`, makes every order its own group and returns all orders. Even
`MAX(o.id)` is wrong: the highest id is not necessarily the latest date.
Grouping by `c.name` also merges different customers with the same name.
Correct versions:
```sql
-- correlated subquery
SELECT c.name, o.id, o.ordered_on
FROM orders o JOIN customers c ON c.id = o.customer_id
WHERE o.ordered_on = (SELECT MAX(o2.ordered_on) FROM orders o2
                      WHERE o2.customer_id = o.customer_id);
-- exactly one row per customer, even with ties
SELECT DISTINCT ON (o.customer_id) c.name, o.id, o.ordered_on
FROM orders o JOIN customers c ON c.id = o.customer_id
ORDER BY o.customer_id, o.ordered_on DESC, o.id DESC;
```
The first returns two rows for a customer with two orders on the same latest
day; I would ask which behavior the business wants. An index on
`orders(customer_id, ordered_on DESC)` serves both.

**Follow-ups:**
- Show it with a window function. (ROW_NUMBER() OVER (PARTITION BY customer_id ORDER BY ordered_on DESC) = 1, lesson 9.)
- Show it with LATERAL for the latest 3 orders. (CROSS JOIN LATERAL (... ORDER BY ordered_on DESC LIMIT 3).)

### Q: What is the difference between a correlated and a non-correlated subquery?
**Mode:** no-ai

A non-correlated subquery does not refer to the outer query, so it has one
answer and runs once: `WHERE price > (SELECT AVG(price) FROM products)`. A
correlated subquery uses a column of the outer row (`WHERE o2.customer_id =
o.customer_id`), so its answer changes per row and logically it is evaluated
once per outer row. Correlated subqueries are natural for "per row"
comparisons, but on large tables they need an index on the correlated column,
or they become a scan per row (N x M work). The planner can often rewrite
EXISTS and IN forms into semi or anti joins, but scalar correlated
subqueries in SELECT usually stay per row (a SubPlan in EXPLAIN).

**Follow-ups:**
- How does EXPLAIN show a per-row subquery? (As a SubPlan under the node that calls it.)
- How would you rewrite a correlated scalar subquery as a join? (Aggregate per key in a derived table or CTE, then LEFT JOIN it.)
