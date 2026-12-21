---
id: dbms-joins
title: Joins - combining tables
track: dbms
level: 1
minutes: 35
prerequisites: [dbms-keys-relationships, dbms-select-basics]
skills: [inner-join, left-join, full-join, self-join, anti-join, multi-table-join]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Real data is split across many tables: customers in one, orders in another,
products in a third. Almost every useful question ("which customers never
ordered?", "what did order 101 contain?") needs a **join** to put the pieces
back together. Joins are also the most common SQL interview topic, and the
classic bugs (rows that silently vanish, rows that multiply) all come from
not knowing exactly what a join does row by row.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You run a small shop and keep two registers on the
counter. The **customer register** has one line per customer with a customer
number. The **order register** has one line per order, and on each line you wrote
the customer number of whoever placed it. To answer "who placed order 101?"
you put the two registers side by side, take the order line, read its customer
number, and run your finger down the customer register until the numbers match.
A join is exactly that finger, done for every line.

- table = one register on the counter (customers, orders)
- row = one line in a register (Ravi, Chennai)
- `customer_id` in orders = the customer number written on each order line (a foreign key)
- `ON o.customer_id = c.id` = the matching rule: "the numbers must be equal"
- `JOIN` (inner join) = keep only order lines that found their customer, and customers that have orders
- `LEFT JOIN` = keep **every** line of the left register; if no partner, write blanks (NULL)
- `FULL JOIN` = keep every line of **both** registers, blanks where there is no partner
- `CROSS JOIN` = pair every line with every line, no matching rule (4 x 5 = 20 pairs)
- alias `c`, `o` = a short nickname for a register so you do not write the full name each time

Kinds of join, and what happens to a line that has **no partner**:

```
JOIN / INNER JOIN   keep only matched pairs              unmatched lines from BOTH sides dropped
LEFT JOIN           every left line, matched or not      unmatched left line -> right columns NULL
RIGHT JOIN          every right line, matched or not     unmatched right line -> left columns NULL
FULL JOIN           every line from both sides           blanks (NULL) on whichever side is missing
CROSS JOIN          every left line x every right line   no ON at all; 5 rows x 4 rows = 20 rows
self join           a table joined to itself             give it two aliases: customers a, customers b
anti join           LEFT JOIN ... WHERE right.id IS NULL "lines with NO partner" (never ordered)
```

🎬 **What the database does, step by step.** Tables (shortened):
customers = 1 Ravi, 2 Anu, 3 Kumar, 4 Priya. orders = 101 -> customer 1,
102 -> customer 2, 103 -> customer 1, 104 -> no customer (NULL, a guest).

```
SELECT c.name, o.id
FROM customers c LEFT JOIN orders o ON o.customer_id = c.id;

step                                        result so far
------------------------------------------  -------------------------------------------
take left row 1: Ravi (id 1)
   look in orders for customer_id = 1       finds 101 and 103
   emit one row per match                   Ravi 101 / Ravi 103
take left row 2: Anu (id 2)
   look for customer_id = 2                 finds 102
   emit                                     ... / Anu 102
take left row 3: Kumar (id 3)
   look for customer_id = 3                 finds nothing
   LEFT JOIN keeps the row, right side NULL ... / Kumar NULL
take left row 4: Priya (id 4)
   look for customer_id = 4                 finds nothing
   keep, right side NULL                    ... / Priya NULL
no more left rows -> stop                   5 rows: Ravi 101, Ravi 103, Anu 102,
                                                    Kumar NULL, Priya NULL
order 104 (customer NULL) never matched     not in the result: LEFT keeps only
anyone because NULL = 1 is never true       unmatched LEFT rows

Same query with plain JOIN                  Kumar and Priya are dropped -> 3 rows
Same query with FULL JOIN                   adds one more row: NULL 104 -> 6 rows
Add WHERE o.id IS NULL to the LEFT JOIN     only Kumar NULL, Priya NULL survive
                                            = "customers who never ordered" (anti join)
```

What if you write `LEFT JOIN orders o ON ... WHERE o.total > 200`? The WHERE
runs after the join, the NULL rows for Kumar and Priya fail `NULL > 200`, and
your "left" join quietly turns back into an inner join. Put the filter in the
`ON` instead to keep everyone.

## Learn

### 1. Why the data is split in the first place
If you stored the customer's name and city on every order line, then Ravi's
city would be written once per order. When Ravi moves from Chennai to Madurai
you would have to fix every one of Ravi's orders, and if you miss one the data
disagrees with itself. So we store each fact **once**: the customer in
`customers`, and on each order only a small pointer, `customer_id`. (Lesson 11,
normalization, explains this properly.) The price of storing facts once is
that reading needs a join to bring them back together.

Our shop for this lesson:

```
customers                      orders
 id | name  | city              id  | customer_id | total
----+-------+-----------       -----+-------------+-------
  1 | Ravi  | Chennai           101 |           1 | 130.00
  2 | Anu   | Madurai           102 |           2 | 400.00
  3 | Kumar | Chennai           103 |           1 | 300.00
  4 | Priya | Coimbatore        104 |           3 | 100.00
  5 | Meena | Madurai           105 |        NULL |  50.00   (guest order)
```

### 2. Your first join, read slowly
```sql
SELECT o.id AS order_id, c.name
FROM orders o
JOIN customers c ON c.id = o.customer_id;
```
Read it in this order, because this is the order the database thinks in:
1. `FROM orders o` - start from the orders table, nickname `o`.
2. `JOIN customers c` - bring the customers table next to it, nickname `c`.
3. `ON c.id = o.customer_id` - a pair (one order, one customer) is kept only
   if the numbers match.
4. `SELECT o.id AS order_id, c.name` - from each kept pair, show two columns.
   `AS order_id` renames the column in the output.

Result: 101 Ravi, 102 Anu, 103 Ravi, 104 Kumar (4 rows). Order 105 is missing because
its `customer_id` is NULL, and NULL is never equal to anything (not even NULL).
`JOIN` and `INNER JOIN` mean the same thing.

Always prefix columns with the alias (`o.id`, `c.id`) once two tables are
involved. Both tables have an `id` column, and an unprefixed `id` gives
`ERROR: column reference "id" is ambiguous`.

### 3. LEFT JOIN: keep everyone on the left
"List every customer and their orders, including customers with no orders":
```sql
SELECT c.name, o.id AS order_id, o.total
FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id
ORDER BY c.id, o.id;
```
Real output from PostgreSQL 17:
```
 name  | order_id | total
-------+----------+--------
 Ravi  |      101 | 130.00
 Ravi  |      103 | 300.00
 Anu   |      102 | 400.00
 Kumar |      104 | 100.00
 Priya |          |
 Meena |          |
(6 rows)
```
Step by step:
1. Every customer row is taken in turn.
2. If it has matching orders, one output row per match (Ravi appears twice).
3. If it has none, it still appears once, with the order columns empty. psql
   prints NULL as an empty cell.

Which table is "left"? The one written **before** the word `JOIN`. `RIGHT JOIN`
is the mirror image; most people just swap the tables and use `LEFT JOIN`,
because it reads more naturally.

### 4. The anti join: rows with no partner
"Which customers have never ordered?" is asked in almost every SQL interview.
1. LEFT JOIN customers to orders.
2. Customers without orders come out with NULL order columns.
3. Keep only those rows: `WHERE o.id IS NULL`.
```sql
SELECT c.name
FROM customers c
LEFT JOIN orders o ON o.customer_id = c.id
WHERE o.id IS NULL;
```
Test the NULL on a column that can never be NULL in a real match, such as the
primary key `o.id`. The same question can also be written with
`WHERE NOT EXISTS (SELECT 1 FROM orders o WHERE o.customer_id = c.id)`
(lesson 8). Avoid `NOT IN (SELECT customer_id FROM orders)`: order 105 has a
NULL `customer_id`, and one NULL inside a `NOT IN` list makes the whole
condition unknown, so the query returns **zero rows**. Try it in the lab.

### 5. ON versus WHERE in a LEFT JOIN
This is the bug from the what-if line, and interviewers love it.
- `ON` decides which right-side rows **match**. A left row that matches
  nothing is still kept, with NULLs.
- `WHERE` runs **after** the join and throws away whole rows.

```
... LEFT JOIN orders o ON o.customer_id = c.id AND o.total > 200
    -> Ravi 103, Anu 102, Kumar NULL, Priya NULL, Meena NULL   (everyone kept)
... LEFT JOIN orders o ON o.customer_id = c.id WHERE o.total > 200
    -> Ravi 103, Anu 102                    (Kumar, Priya and Meena gone)
```
Rule of thumb: conditions on the **right** table of a LEFT JOIN go in `ON`,
unless you really want to drop the unmatched rows.

### 6. FULL JOIN and CROSS JOIN
- `FULL JOIN` keeps unmatched rows from both sides. With our data it returns
  7 rows: the 4 customer-order pairs, Priya and Meena with no order, and guest
  order 105 with no customer. Useful for reconciling two lists ("which
  payments have no invoice, and which invoices have no payment?").
- `CROSS JOIN` has no `ON` and pairs every row with every row. 5 customers x
  4 products = 20 rows. It is useful on purpose (every product in every store),
  and dangerous by accident: forgetting the `ON` in old-style
  `FROM customers, orders` syntax gives a cross join, and with 1 million x
  1 million rows it never finishes.

### 7. Joining three or more tables
An order has many items, and each item points to a product. To list what
order 101 contained, chain the joins one by one:
```sql
SELECT o.id AS order_id, p.name AS product, oi.qty
FROM orders o
JOIN order_items oi ON oi.order_id = o.id
JOIN products p     ON p.id = oi.product_id
WHERE o.id = 101
ORDER BY p.name;
```
```
 order_id | product  | qty
----------+----------+-----
      101 | Notebook |   2
      101 | Pen      |   3
(2 rows)
```
Each `JOIN` adds one table to the growing result, and each needs its own `ON`.
Follow the arrows of the foreign keys: orders <- order_items -> products.

### 8. Self join: a table with itself
"Which customers live in the same city?" needs to compare customers with
customers. Give the same table two nicknames:
```sql
SELECT a.name AS first, b.name AS second, a.city
FROM customers a
JOIN customers b ON a.city = b.city AND a.id < b.id;
```
Result: Ravi-Kumar (Chennai), Anu-Meena (Madurai). The `a.id < b.id` part
stops two kinds of junk: a customer paired with themselves (Ravi-Ravi) and
the same pair twice (Ravi-Kumar and Kumar-Ravi). Employee-manager tables
(`employees.manager_id -> employees.id`) are the classic self join.

### 9. Why joins multiply rows (and how to spot it)
A join returns one row **per matching pair**. If Ravi has 2 orders and each
order has 3 items, joining customers -> orders -> items gives Ravi 6 rows.
Summing `orders.total` over that result counts each order 3 times. This is
called **fan-out**. Symptoms: totals that are too big, `count(*)` higher than
expected. Fixes: aggregate in a subquery first, or count distinct keys
(lesson 7).

### 10. How the database actually runs a join
You write *what* you want; the planner picks *how*. Three methods (lesson 15
goes deeper):
1. **Nested loop**: for each left row, look up matches on the right (fast when
   the right side has an index and the left side is small).
2. **Hash join**: build a hash table of the smaller table in memory, then
   stream the bigger one past it (good for big, unsorted inputs).
3. **Merge join**: sort both sides by the key and walk them together like a
   zipper.
`EXPLAIN` shows the choice. On our tiny tables PostgreSQL 17 picks a hash join:
```
 Hash Join  (cost=29.12..58.21 rows=1510 width=36)
   Hash Cond: (o.customer_id = c.id)
   ->  Seq Scan on orders o
   ->  Hash
         ->  Seq Scan on customers c
```

## Do it
Open the lab: in a real PostgreSQL 17 shop database you will write an inner
join, a LEFT JOIN that keeps everyone, the "never ordered" anti join, a
three-table join, a self join, and fix the ON-versus-WHERE bug. Each answer is
saved as a view so the checker can read it.

## Check yourself
Take the quiz: predicting row counts, choosing the join type, the NOT IN NULL
trap, and ON versus WHERE.

## Interview angle
Expect "explain INNER vs LEFT JOIN" as a warm-up, then "find customers who
never ordered" written on the spot (show the LEFT JOIN ... IS NULL and the
NOT EXISTS versions, and say why NOT IN is risky). Strong candidates also
mention fan-out ("this join will double-count totals") and can say which join
algorithm the database is likely to pick and why.
