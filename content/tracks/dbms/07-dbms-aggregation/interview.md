### Q: What is the difference between WHERE and HAVING?
**Mode:** no-ai

`WHERE` filters individual rows before they are grouped; `HAVING` filters
groups after the aggregates are computed. The logical order is FROM, WHERE,
GROUP BY, HAVING, SELECT, ORDER BY, LIMIT, so WHERE cannot use `COUNT` or
`SUM` (no groups exist yet) and HAVING can. Example: customers with more than
one non-cancelled order:
```sql
SELECT customer_id, COUNT(*)
FROM orders
WHERE status <> 'cancelled'     -- row condition
GROUP BY customer_id
HAVING COUNT(*) > 1;            -- group condition
```
A row condition can technically go in HAVING when it is on a grouped column,
but putting it in WHERE removes rows early and is clearer.

**Follow-ups:**
- Why can ORDER BY use a SELECT alias while HAVING cannot in PostgreSQL? (ORDER BY runs after SELECT; HAVING before it.)
- Can you have HAVING without GROUP BY? (Yes; the whole table is one group, so you get one row or none.)

### Q: Count orders per customer, including customers with zero orders.
**Mode:** no-ai

```sql
SELECT c.id, c.name, COUNT(o.id) AS orders
FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id
GROUP BY c.id, c.name
ORDER BY orders DESC;
```
Start from customers so everyone is present, LEFT JOIN so customers without
orders survive with NULL order columns, and count a non-null column from the
orders side. `COUNT(*)` would count the NULL row and show 1 for a customer
who never ordered. Group by the primary key, not only the name, so two
customers called Ravi are not merged. If I also need a condition on orders
(only delivered ones), I put it in the `ON` clause or use
`COUNT(o.id) FILTER (WHERE o.status = 'delivered')`; putting it in WHERE would
drop the zero-order customers again.

**Follow-ups:**
- How would you also show total spent with 0 instead of NULL? (`coalesce(SUM(o.total), 0)`.)
- How do you write it without a join? (A correlated subquery in SELECT: `(SELECT COUNT(*) FROM orders o WHERE o.customer_id = c.id)`.)

### Q: Why does PostgreSQL say a column "must appear in the GROUP BY clause or be used in an aggregate function"?
**Mode:** no-ai

Each group produces one output row. A column that is not grouped can have
several different values inside one group (the Chennai group has Ravi and
Kumar), and the database will not pick one at random. So every selected
column must be in GROUP BY or wrapped in an aggregate (`MIN`, `MAX`,
`string_agg`, `array_agg`). PostgreSQL makes one exception: when you group by
a table's primary key, all other columns of that table are functionally
dependent on it, so `GROUP BY c.id` lets you select `c.name`. Older MySQL
without ONLY_FULL_GROUP_BY returned an arbitrary value, which hid real bugs.

**Follow-ups:**
- How do you get the name of the biggest order's customer per city? (Window functions or DISTINCT ON, lesson 9; not MAX(name).)
- Is `GROUP BY 1, 2` good style? (Fine for quick queries; in code, names survive column reordering.)

### Q: A dashboard's revenue doubled after a change that added product details to the query. What happened?
**Mode:** no-ai

Fan-out: the change joined orders to order_items (to get products), so each
order now appears once per item, and `SUM(o.total)` adds an order's total
once per item. I would confirm it by comparing `COUNT(*)` with
`COUNT(DISTINCT o.id)` on the joined rows. Fixes: sum at the grain of the
join (`SUM(oi.qty * oi.price)`), or aggregate each child table to one row per
order in a subquery or CTE before joining. `SUM(DISTINCT o.total)` is not a
fix, because two different orders with the same total collapse into one.

**Follow-ups:**
- How do you join two child tables (items and payments) to orders without fan-out? (Aggregate each one per order first, then join the aggregates.)
- How would a test have caught it? (Assert totals against a known fixture, or check row counts per level.)

### Q: An AI assistant wrote this "average order value per city" query. Review it.
**Mode:** ai-pair

```sql
SELECT c.city, AVG(o.total) AS avg_order, COUNT(*) AS orders
FROM customers c LEFT JOIN orders o ON o.customer_id = c.id
WHERE o.status = 'delivered'
GROUP BY c.city
ORDER BY avg_order DESC;
```
Problems I would point out:
1. `WHERE o.status = 'delivered'` filters out the NULL rows of the LEFT
   JOIN, so cities without delivered orders vanish. If the report must list
   every city, move the condition into `ON` (or use FILTER).
2. Once those cities are kept, `COUNT(*)` counts their single NULL row as 1;
   use `COUNT(o.id)`.
3. `AVG` of a city with no orders is NULL, and `ORDER BY avg_order DESC`
   puts NULLs **first** in PostgreSQL; add `NULLS LAST`.
4. `AVG` on numeric returns many decimals; `ROUND(AVG(o.total), 2)` for display.
Corrected:
```sql
SELECT c.city, ROUND(AVG(o.total), 2) AS avg_order, COUNT(o.id) AS orders
FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id AND o.status = 'delivered'
GROUP BY c.city
ORDER BY avg_order DESC NULLS LAST;
```
I would check it on a city with no orders: it must show 0 orders and a NULL
(or coalesced 0) average.

**Follow-ups:**
- Should the average be per order or per customer? (Ask: they are different numbers.)
- Why not `AVG(coalesce(o.total, 0))`? (It would count the empty row as an order worth 0 and drag the average down.)

### Q: What is the FILTER clause, and how would you write the same thing without it?
**Mode:** no-ai

`FILTER (WHERE ...)` restricts which rows one aggregate sees, so several
different counts come out of one pass over the data:
```sql
SELECT customer_id,
       COUNT(*) FILTER (WHERE status = 'delivered') AS delivered,
       COUNT(*) FILTER (WHERE status = 'cancelled') AS cancelled
FROM orders GROUP BY customer_id;
```
Without FILTER (MySQL, older systems) use conditional aggregation:
`SUM(CASE WHEN status = 'delivered' THEN 1 ELSE 0 END)` or
`COUNT(CASE WHEN status = 'delivered' THEN 1 END)` (no ELSE, so non-matches
are NULL and not counted). This is how you pivot rows into columns: one
column per status.

**Follow-ups:**
- What does COUNT(CASE WHEN ... THEN 1 ELSE 0 END) return, and why is it wrong? (It counts every row, because 0 is not NULL.)
- How would you get one column per month for a year? (12 FILTER aggregates, or crosstab from the tablefunc extension.)
