### Q: Explain INNER JOIN, LEFT JOIN and FULL JOIN with an example.
**Mode:** no-ai

Use customers and orders. An INNER JOIN on `orders.customer_id = customers.id`
returns only matched pairs: customers without orders and orders without a
customer are both dropped. A LEFT JOIN keeps every customer; customers with no
orders appear once with NULL order columns. A FULL JOIN keeps unmatched rows
from both sides, so you also see guest orders with no customer. A RIGHT JOIN
is a LEFT JOIN with the tables swapped. Each join produces one row per
matching pair, so a customer with 3 orders appears 3 times.

**Follow-ups:**
- When would you use a FULL JOIN in real work? (Reconciliation: payments vs invoices, two exports of the same data.)
- What does a CROSS JOIN do and when is it useful on purpose? (Every pair; e.g. generate every product x store combination.)

### Q: Write a query for customers who have never placed an order. Give two ways.
**Mode:** no-ai

```sql
-- 1. anti join
SELECT c.name FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id
WHERE o.id IS NULL;

-- 2. NOT EXISTS
SELECT c.name FROM customers c
WHERE NOT EXISTS (SELECT 1 FROM orders o WHERE o.customer_id = c.id);
```
Test `IS NULL` on a column that is never NULL in a real match, such as the
primary key. Avoid `NOT IN (SELECT customer_id FROM orders)`: if any
`customer_id` is NULL the whole `NOT IN` is unknown and returns zero rows.
PostgreSQL usually plans both correct versions as the same hash anti join.

**Follow-ups:**
- Why exactly does NOT IN fail with a NULL? (`x NOT IN (1, NULL)` means `x <> 1 AND x <> NULL`; the second part is unknown, so the row is never true.)
- How would you make it fast on 10 million orders? (An index on orders.customer_id; check EXPLAIN for an anti join.)

### Q: Our revenue report is double the real number after someone added a join to order_items. Why?
**Mode:** no-ai

Fan-out. The query joins orders to order_items, which returns one row per
item, and then sums `orders.total`. An order with 3 items has its total
counted 3 times. Fix it by summing at the right level: either sum the item
amounts (`qty * price`) instead of the order total, or aggregate items in a
subquery or CTE grouped by order first and then join that one row per order.
I would prove it by comparing `count(*)` with `count(DISTINCT o.id)` on the
joined result.

**Follow-ups:**
- Would COUNT(DISTINCT o.id) fix the sum too? (No, SUM(DISTINCT total) breaks when two orders have the same total.)
- How do you catch this kind of bug before it reaches a dashboard? (Row-count checks per level, tests on known totals.)

### Q: What is the difference between putting a condition in ON and in WHERE?
**Mode:** no-ai

For an INNER JOIN there is no difference in the result. For a LEFT JOIN there
is: a condition in `ON` only decides which right-side rows match, so left rows
with no match are still kept with NULLs. A condition in `WHERE` runs after the
join and removes whole rows; a filter on a right-side column then removes the
NULL rows too, which silently turns the LEFT JOIN into an inner join.

**Follow-ups:**
- Where would you put a filter on the LEFT table's own column, like c.city = 'Chennai'? (In WHERE; in ON it would not remove Ravi, it would only stop that row matching.)
- How do you check what you got? (Compare row counts with and without the filter.)

### Q: An AI assistant wrote this to list each customer with their number of orders. Review it.
**Mode:** ai-pair

```sql
SELECT c.name, COUNT(*) AS orders
FROM customers c LEFT JOIN orders o ON o.customer_id = c.id
GROUP BY c.name;
```
Two problems. First, `COUNT(*)` counts rows, and a customer with no orders
still has one row (with NULLs), so they show 1 instead of 0. Use
`COUNT(o.id)`, which skips NULLs. Second, `GROUP BY c.name` merges two
different customers who share a name; group by `c.id` (and select the name).
Corrected:
```sql
SELECT c.id, c.name, COUNT(o.id) AS orders
FROM customers c LEFT JOIN orders o ON o.customer_id = c.id
GROUP BY c.id, c.name;
```
I would verify on the data: a customer with no orders must show 0.

**Follow-ups:**
- Why can PostgreSQL accept `GROUP BY c.id` and still let you select c.name? (c.id is the primary key, so name is functionally dependent on it.)
- How would you also show the total spent, without fan-out from items?

### Q: How does the database execute a join? Name the algorithms.
**Mode:** no-ai

The planner picks one of three. A nested loop takes each row of the outer
side and looks up matches in the inner side; it is great when the outer side
is small and the inner side has an index on the join key. A hash join builds
an in-memory hash table from the smaller input and streams the larger input
past it; it suits large unsorted inputs with an equality condition. A merge
join sorts both inputs on the key (or reads them from an index in order) and
walks them together. `EXPLAIN` shows the choice and `EXPLAIN ANALYZE` shows
the real row counts and time.

**Follow-ups:**
- Which one can handle a non-equality join like a.start < b.end? (Nested loop; hash and merge need equality.)
- Why does a missing index on orders.customer_id hurt? (Nested loop becomes a full scan per outer row, or the planner falls back to hashing everything.)
