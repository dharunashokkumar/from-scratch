---
id: dbms-subqueries-ctes
title: Subqueries and CTEs - queries inside queries
track: dbms
level: 1
minutes: 40
prerequisites: [dbms-joins, dbms-aggregation]
skills: [scalar-subquery, in-subquery, exists, not-in-null-trap, correlated-subquery, derived-table, cte, recursive-cte, lateral]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Many real questions have two steps: "products priced above **the average**",
"each customer's **latest** order", "everyone who reports to Lakshmi,
**directly or through others**". The first step's answer feeds the second.
SQL lets you nest one query inside another (a **subquery**) or name a step
and use it below (a **CTE**). Interviewers love these questions: the nth
highest salary, customers with no orders (NOT EXISTS versus the NOT IN trap),
the latest row per group, and walking an org chart with a recursive CTE.
Knowing them also makes long reporting queries readable instead of one
unreadable wall.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You are the shop owner at the counter, and you have
a **helper** who fetches answers from the back room. Some questions need the
helper first. "Which products cost more than the average price?" You cannot
answer it until the helper walks to the price list, works out the average
(153 rupees) and shouts it back. Then you go through the products yourself.
Other questions keep the helper running: for **every** customer card you pick
up, you send the helper to the order register to find that customer's latest
order date. And sometimes you write a half-done answer on a **sticky note**
with a name on it ("spend = what each customer spent") and use that note in
the final answer.

- subquery = a question you hand to the helper, written inside brackets `( ... )`
- scalar subquery = the helper brings back **one** value (the average price: 153)
- `IN (subquery)` = the helper brings back a **list**; you check if a value is on it
- `EXISTS (subquery)` = the helper only says **yes or no**: "is there at least one such order?"; stops at the first one found
- `NOT EXISTS` = "is there **no** such order?"
- correlated subquery = the helper's question mentions the card in your hand (`o.customer_id = c.id`), so the helper runs **once per card**
- derived table = the helper brings back a whole small table, and you query it like a real table (`FROM (subquery) AS t`)
- CTE (`WITH name AS (...)`) = a named sticky note written at the top of the page and used below by its name
- recursive CTE = a sticky note that keeps growing: start with the boss, then again and again add "people who report to someone already on the note", until a round adds nobody
- `LATERAL` = a derived table that may look at the card in your hand, like a correlated subquery that returns rows

Kinds of subquery, and what each one hands back:

```
scalar   (SELECT AVG(price) ...)       one value        more than 1 row -> ERROR; 0 rows -> NULL
IN       x IN (SELECT ...)             a list           true if x is on the list
NOT IN   x NOT IN (SELECT ...)         a list           one NULL on the list -> never true -> 0 rows
EXISTS   EXISTS (SELECT 1 ...)         yes / no         stops at the first matching row
correlated  ... WHERE o.customer_id = c.id   re-runs per outer row   slow on big tables without an index
derived  FROM (SELECT ...) AS t        a table          needs a name (alias) in most databases
CTE      WITH t AS (SELECT ...)        a named table    readable; PostgreSQL 12+ may inline it
MATERIALIZED  WITH t AS MATERIALIZED   computed once    filters from outside are not pushed in
RECURSIVE     WITH RECURSIVE t AS (anchor UNION ALL step)   repeats the step until it adds no rows
LATERAL  JOIN LATERAL (SELECT ... c.id ...)  rows per outer row   "top N per group" in one query
```

🎬 **What the database does, step by step.** A correlated subquery, then a
recursive CTE. customers: 1 Ravi, 2 Anu, 3 Kumar, 4 Priya, 5 Meena. orders:
101 Ravi Dec 1, 102 Anu Dec 2, 103 Ravi Dec 5, 104 Kumar Dec 6,
105 guest Dec 7.

```
SELECT c.name, (SELECT MAX(o.ordered_on) FROM orders o
                WHERE o.customer_id = c.id) AS last_order
FROM customers c;

outer row (card in hand)      inner query runs with c.id =   inner result     output row
----------------------------  -----------------------------  ---------------  ----------------
1 Ravi                        1 -> finds 101 (Dec 1), 103    MAX = 2026-12-05  Ravi  2026-12-05
2 Anu                         2 -> finds 102                 MAX = 2026-12-02  Anu   2026-12-02
3 Kumar                       3 -> finds 104                 MAX = 2026-12-06  Kumar 2026-12-06
4 Priya                       4 -> finds nothing             MAX = NULL        Priya (empty)
5 Meena                       5 -> finds nothing             MAX = NULL        Meena (empty)
no row 6 -> stop              inner query ran 5 times        5 rows; guest order 105 never asked about

WITH RECURSIVE chain AS (
  SELECT id, name, 0 AS depth FROM employees WHERE manager_id IS NULL    -- anchor
  UNION ALL
  SELECT e.id, e.name, ch.depth + 1                                      -- step
  FROM employees e JOIN chain ch ON e.manager_id = ch.id )
employees: 1 Lakshmi (no manager), 2 Arjun -> 1, 3 Divya -> 1,
           4 Karthik -> 2, 5 Sneha -> 2, 6 Vijay -> 4

round                          rows used as "ch" this round   new rows added            chain so far
-----------------------------  -----------------------------  ------------------------  ------------
anchor                         (none)                         Lakshmi 0                 1 row
round 1: who reports to them?  Lakshmi                        Arjun 1, Divya 1          3 rows
round 2                        Arjun, Divya                   Karthik 2, Sneha 2        5 rows
round 3                        Karthik, Sneha                 Vijay 3                   6 rows
round 4                        Vijay                          nobody reports to Vijay   6 rows
no new rows -> stop            the final result is all 6 rows with their depth
```

What if you use `NOT IN` to find customers who never ordered?
`WHERE id NOT IN (SELECT customer_id FROM orders)` returns **zero rows**,
because guest order 105 puts a NULL on the list, and "4 is not equal to NULL"
is unknown, never true. Use `NOT EXISTS` instead.

## Learn

### 1. What a subquery is
A **subquery** is a complete SELECT written inside brackets inside another
statement. The outer statement uses its result. Our shop:

```
products: 1 Pen 10.00, 2 Notebook 50.00, 3 Bag 400.00, 4 Lamp 300.00, 5 Eraser 5.00
customers: 1 Ravi Chennai, 2 Anu Madurai, 3 Kumar Chennai, 4 Priya Coimbatore, 5 Meena Madurai
orders:  id  | customer_id | ordered_on | total
        -----+-------------+------------+--------
         101 |           1 | 2026-12-01 | 130.00
         102 |           2 | 2026-12-02 | 400.00
         103 |           1 | 2026-12-05 | 300.00
         104 |           3 | 2026-12-06 | 100.00
         105 |             | 2026-12-07 |  50.00   (guest order)
```

### 2. Scalar subquery: one value
"Which products cost more than the average price?"
```sql
SELECT name, price FROM products
WHERE price > (SELECT AVG(price) FROM products)
ORDER BY price DESC;
```
```
 name | price
------+--------
 Bag  | 400.00
 Lamp | 300.00
(2 rows)
```
1. The inner query runs once and returns one value: 153.
2. The outer WHERE becomes `price > 153`.
3. Bag and Lamp pass.

You cannot write `WHERE price > AVG(price)` directly: aggregates are not
allowed in WHERE (lesson 7). A **scalar** subquery must return one row and
one column. If it returns more, PostgreSQL stops:
```
SELECT name FROM products WHERE price > (SELECT price FROM products);
ERROR:  more than one row returned by a subquery used as an expression
```
If it returns no rows, its value is NULL. A scalar subquery can also sit in
the SELECT list: `price - (SELECT AVG(price) FROM products) AS above_avg`.

### 3. IN and EXISTS: is there a match?
"Customers who placed an order of 300 or more", two ways:
```sql
SELECT name FROM customers
WHERE id IN (SELECT customer_id FROM orders WHERE total >= 300);

SELECT c.name FROM customers c
WHERE EXISTS (SELECT 1 FROM orders o
              WHERE o.customer_id = c.id AND o.total >= 300);
```
Both return Anu and Ravi. Notes:
1. `IN` builds a list of customer ids (1, 2) and checks each customer against it.
2. `EXISTS` asks, for each customer, "is there at least one such order?" It
   does not care what the inner SELECT returns, so `SELECT 1` is the custom.
   It can stop at the first matching order.
3. Neither one multiplies rows. A JOIN to orders would show Ravi once per
   matching order; `IN` and `EXISTS` show each customer once. This is called a
   **semi join**.

### 4. NOT EXISTS, and the NOT IN trap
"Customers who never ordered":
```sql
SELECT c.name FROM customers c
WHERE NOT EXISTS (SELECT 1 FROM orders o WHERE o.customer_id = c.id);
```
```
 name
-------
 Meena
 Priya
(2 rows)
```
The tempting `NOT IN` version returns nothing:
```
SELECT name FROM customers WHERE id NOT IN (SELECT customer_id FROM orders);
 name
------
(0 rows)
```
Why: the list is (1, 2, 1, 3, NULL). `4 NOT IN (1, 2, 1, 3, NULL)` means
`4 <> 1 AND 4 <> 2 AND 4 <> 1 AND 4 <> 3 AND 4 <> NULL`. The last part is
**unknown** (comparing with NULL never gives true or false), and
"true AND unknown" is unknown. WHERE keeps only rows that are true. Real output:
```
SELECT 4 NOT IN (1, 2, 3, NULL) AS answer;
 answer
--------
            <- NULL, not true
```
Rule: use `NOT EXISTS`. If you must use `NOT IN`, add
`WHERE customer_id IS NOT NULL` inside the subquery. PostgreSQL plans
NOT EXISTS as a fast **anti join** (`Hash Right Anti Join` in EXPLAIN).

### 5. Correlated subqueries
A subquery is **correlated** when it refers to a column of the outer query.
It then has a different answer for each outer row, so logically it runs once
per outer row (the trace above shows all five runs). "Each customer's latest
order":
```sql
SELECT o.id, c.name, o.ordered_on
FROM orders o JOIN customers c ON c.id = o.customer_id
WHERE o.ordered_on = (SELECT MAX(o2.ordered_on) FROM orders o2
                      WHERE o2.customer_id = o.customer_id)
ORDER BY c.name;
```
```
 id  | name  | ordered_on
-----+-------+------------
 102 | Anu   | 2026-12-02
 104 | Kumar | 2026-12-06
 103 | Ravi  | 2026-12-05
(3 rows)
```
Step by step for order 101: the inner query looks at all of Ravi's orders
(101 on Dec 1, 103 on Dec 5), MAX is Dec 5, and Dec 1 is not equal, so 101 is
dropped. For order 103 the same MAX equals its own date, so it stays. Note the
two aliases `o` and `o2` for the same table: without them you could not say
"the outer order's customer". On big tables give the inner lookup an index
(`orders(customer_id, ordered_on)`), or the "once per row" turns into a full
scan per row. If a customer had two orders on the same latest day, both would
appear; lesson 9 shows ROW_NUMBER for exactly one.

### 6. Derived tables: a subquery in FROM
A subquery in FROM is treated like a temporary table:
```sql
SELECT t.customer_id, t.spent
FROM (SELECT customer_id, SUM(total) AS spent
      FROM orders GROUP BY customer_id) AS t
WHERE t.spent > 200;
```
```
 customer_id | spent
-------------+--------
           1 | 430.00
           2 | 400.00
(2 rows)
```
This is how you filter on an aggregate without HAVING, or join an already
aggregated table (the cure for fan-out in lesson 7). PostgreSQL 16+ accepts
it without the alias `AS t`, but most databases require one, so always name it.

### 7. CTEs: name your steps
A **CTE** (common table expression) moves the subquery to the top and gives
it a name. Several CTEs are separated by commas and each can use the ones
above it. "Customers who spent more than the average customer":
```sql
WITH spend AS (
  SELECT customer_id, SUM(total) AS spent
  FROM orders WHERE customer_id IS NOT NULL
  GROUP BY customer_id
), avg_spend AS (
  SELECT AVG(spent) AS avg_spent FROM spend
)
SELECT c.name, s.spent, ROUND(a.avg_spent, 2) AS avg_spent
FROM spend s
JOIN customers c ON c.id = s.customer_id
CROSS JOIN avg_spend a
WHERE s.spent > a.avg_spent
ORDER BY s.spent DESC;
```
```
 name | spent  | avg_spent
------+--------+-----------
 Ravi | 430.00 |    310.00
 Anu  | 400.00 |    310.00
(2 rows)
```
Read it top to bottom like a recipe: first each customer's spend (Ravi 430,
Anu 400, Kumar 100), then the average of those (310), then compare.
`CROSS JOIN avg_spend` attaches the single average row to every row.

**Performance.** Before PostgreSQL 12 every CTE was computed once and stored
(an "optimization fence"). Since 12, a CTE used once and without side effects
is **inlined**: merged into the main query so outer filters can be pushed in.
`AS MATERIALIZED` forces the old behavior, `AS NOT MATERIALIZED` asks for
inlining. Real plans for `WITH big AS (...) SELECT * FROM big WHERE customer_id = 1`:
```
inlined (default)                         MATERIALIZED
Seq Scan on orders                        CTE Scan on big
  Filter: ((total >= '100'::numeric)        Filter: (customer_id = 1)
           AND (customer_id = 1))           CTE big
                                              ->  Seq Scan on orders
                                                    Filter: (total >= '100'::numeric)
```
Inlined, both conditions are applied in one scan (and could use an index on
customer_id). Materialized, every big order is collected first and filtered after.

### 8. Recursive CTEs
`WITH RECURSIVE` has two parts joined by `UNION ALL`:
1. The **anchor**: the starting rows (the CEO, who has no manager).
2. The **recursive step**: a query that refers to the CTE itself and finds
   the next level from the rows found in the **previous round** only.
3. The engine repeats step 2 until a round adds no rows.

```sql
WITH RECURSIVE chain AS (
  SELECT id, name, manager_id, 0 AS depth, name AS path
  FROM employees WHERE manager_id IS NULL
  UNION ALL
  SELECT e.id, e.name, e.manager_id, ch.depth + 1, ch.path || ' > ' || e.name
  FROM employees e JOIN chain ch ON e.manager_id = ch.id
)
SELECT name, depth, path FROM chain ORDER BY path;
```
```
  name   | depth |               path
---------+-------+-----------------------------------
 Lakshmi |     0 | Lakshmi
 Arjun   |     1 | Lakshmi > Arjun
 Karthik |     2 | Lakshmi > Arjun > Karthik
 Vijay   |     3 | Lakshmi > Arjun > Karthik > Vijay
 Sneha   |     2 | Lakshmi > Arjun > Sneha
 Divya   |     1 | Lakshmi > Divya
(6 rows)
```
The same shape walks a category tree (Electronics > Lighting > Lamps) or
generates numbers: `WITH RECURSIVE n AS (SELECT 1 AS i UNION ALL SELECT i + 1
FROM n WHERE i < 5) SELECT i FROM n;` returns 1 to 5. The `WHERE i < 5` is
the brake: a step that always finds rows (or a loop in the data, A manages B
manages A) never stops. Guard with a depth limit (`WHERE ch.depth < 20`).
For plain number series PostgreSQL also has `generate_series(1, 5)`.

### 9. LATERAL, briefly
A normal derived table cannot see the outer row. `LATERAL` lets it, so you can
fetch "top N rows per outer row" with ORDER BY and LIMIT:
```sql
SELECT c.name, recent.id, recent.ordered_on
FROM customers c
CROSS JOIN LATERAL (SELECT o.id, o.ordered_on FROM orders o
                    WHERE o.customer_id = c.id
                    ORDER BY o.ordered_on DESC LIMIT 1) AS recent;
```
It returns Anu 102, Kumar 104, Ravi 103. Change `LIMIT 1` to `LIMIT 2` for
the latest two. Use `LEFT JOIN LATERAL (...) ON true` to keep customers with no orders.

## Do it
Open the lab: on a real PostgreSQL 17 shop you will find products priced
above the average, customers with a big order using EXISTS, products never
sold with NOT EXISTS (and watch NOT IN fail), each customer's latest order with
a correlated subquery, big spenders with a CTE, and an org chart with a
recursive CTE.

## Check yourself
Take the quiz: what each kind of subquery returns, the NOT IN NULL trap, how
many times a correlated subquery runs, and how a recursive CTE stops.

## Interview angle
Expect "find customers with no orders" (say why NOT EXISTS beats NOT IN),
"latest order per customer" (correlated subquery, then mention ROW_NUMBER and
LATERAL), "employees above their department's average salary", and "print an
org chart with levels" (recursive CTE: anchor, step, stop condition). Strong
candidates say when a CTE is inlined and how a correlated subquery can be slow.
