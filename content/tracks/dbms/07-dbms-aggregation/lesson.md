---
id: dbms-aggregation
title: Aggregation - COUNT, SUM, GROUP BY and HAVING
track: dbms
level: 1
minutes: 40
prerequisites: [dbms-select-basics, dbms-joins]
skills: [count, sum-avg-min-max, group-by, having, filter-clause, conditional-aggregation, rollup, fan-out]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Most questions a business asks are totals, not single rows: "revenue per
customer", "orders per city", "which customers ordered more than twice",
"how many orders were cancelled this month". Dashboards, reports and the
numbers on an admin page are all **aggregate queries**. They are also where
quiet bugs live: a COUNT that shows 1 instead of 0, an average that skips
missing values, a total that doubles after a join. Interviewers use GROUP BY
and HAVING questions to see whether you understand what the database does
row by row.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** At the end of the day the shop owner has a pile of
**order slips** on the counter, one slip per order, each with a customer name
and an amount. To answer "how much did each customer spend?" the owner puts
out **trays**, one tray per customer, drops every slip into its customer's
tray, and then writes a small **summary card** for each tray: "Ravi: 2 slips,
190 rupees".

- row = one order slip
- `WHERE` = throw slips in the bin **before** sorting (cancelled orders, say)
- `GROUP BY customer_id` = put out one tray per customer and sort the slips into them
- group = one tray with all its slips
- aggregate function = a calculator that runs over one tray and gives **one number**
- `COUNT(*)` = count the slips in the tray
- `COUNT(column)` = count only slips where that box is filled in (not NULL)
- `COUNT(DISTINCT column)` = count different values (how many different customers)
- `SUM`, `AVG`, `MIN`, `MAX` = add up, average, smallest, largest amount in the tray; blank (NULL) boxes are skipped
- `HAVING` = throw whole **trays** in the bin **after** counting ("only trays with more than 1 slip")
- `SELECT` = what you write on the summary card; only the tray's label or a calculator result fits on it
- `FILTER (WHERE ...)` = a calculator that only looks at some slips in the tray ("count only the cancelled ones")
- `ORDER BY` = arrange the summary cards; `LIMIT` = keep only the first few cards

The tools, and the classic surprise in each:

```
COUNT(*)               count rows                        counts a row even if all its columns are NULL
COUNT(col)             count non-NULL values of col      after a LEFT JOIN, unmatched rows count as 0
COUNT(DISTINCT col)    count different non-NULL values   (Ravi, Ravi, Anu) -> 2
SUM(col)               add non-NULL values               no rows at all -> NULL, not 0
AVG(col)               SUM / COUNT(col)                  NULLs are left out of BOTH top and bottom
MIN(col), MAX(col)     smallest / largest                works on numbers, text and dates
WHERE                  filter rows, before grouping      cannot use COUNT/SUM (no trays exist yet)
GROUP BY a, b          one group per (a, b) pair         every other SELECT column must be aggregated
HAVING                 filter groups, after grouping     can use COUNT/SUM
FILTER (WHERE ...)     aggregate only some rows          COUNT(*) FILTER (WHERE status = 'cancelled')
ROLLUP (a, b)          adds subtotal and grand total rows the total rows show NULL in the rolled-up column
```

🎬 **What the database does, step by step.** orders (6 slips):
101 Ravi 130 delivered, 102 Anu 400 delivered, 103 Ravi 300 cancelled,
104 Kumar 100 delivered, 105 guest (customer NULL) 50 delivered,
106 Ravi 60 new.

```
SELECT customer_id, COUNT(*) AS orders, SUM(total) AS spent
FROM orders
WHERE status <> 'cancelled'
GROUP BY customer_id
HAVING COUNT(*) > 1;

step                                    state after it
--------------------------------------  ----------------------------------------------
FROM orders: read slip 101 (Ravi, 130)  WHERE: delivered <> cancelled -> keep
   GROUP: tray 1                        tray 1 = [130]
read slip 102 (Anu, 400)                keep -> tray 2 = [400]
read slip 103 (Ravi, 300, cancelled)    WHERE false -> bin. Never reaches a tray
read slip 104 (Kumar, 100)              keep -> tray 3 = [100]
read slip 105 (guest, 50)               keep -> tray NULL = [50]  (NULLs share one tray)
read slip 106 (Ravi, 60, new)           keep -> tray 1 = [130, 60]
no slip 107 -> stop reading             4 trays
run the calculators on each tray        tray 1: COUNT 2, SUM 190
                                        tray 2: COUNT 1, SUM 400
                                        tray 3: COUNT 1, SUM 100
                                        tray NULL: COUNT 1, SUM 50
HAVING COUNT(*) > 1                     tray 1: 2 > 1 keep
                                        tray 2, 3, NULL: 1 > 1 false -> bin
SELECT writes the summary card          customer_id 1 | orders 2 | spent 190.00
                                        (1 row)
```

What if you try `WHERE COUNT(*) > 1` instead of HAVING? PostgreSQL stops with
`ERROR: aggregate functions are not allowed in WHERE`, because WHERE runs
while the slips are still loose and no tray has been counted yet.

## Learn

### 1. Aggregate functions on the whole table
An **aggregate function** takes many rows and returns one value. Without
GROUP BY the whole table is one big group, so you get one row back. Our shop:

```
orders
 id  | customer_id | ordered_on | status    | discount | total
-----+-------------+------------+-----------+----------+--------
 101 |           1 | 2026-12-01 | delivered |    10.00 | 130.00
 102 |           2 | 2026-12-02 | delivered |          | 400.00
 103 |           1 | 2026-12-05 | cancelled |          | 300.00
 104 |           3 | 2026-12-06 | delivered |    20.00 | 100.00
 105 |             | 2026-12-07 | delivered |          |  50.00   (guest order)
 106 |           1 | 2026-12-08 | new       |          |  60.00
customers: 1 Ravi Chennai, 2 Anu Madurai, 3 Kumar Chennai,
           4 Priya Coimbatore, 5 Meena Madurai
```

The three COUNTs answer three different questions:
```sql
SELECT COUNT(*) AS all_rows, COUNT(customer_id) AS with_customer,
       COUNT(DISTINCT customer_id) AS customers
FROM orders;
```
```
 all_rows | with_customer | customers
----------+---------------+-----------
        6 |             5 |         3
(1 row)
```
1. `COUNT(*)` counts rows: 6 orders.
2. `COUNT(customer_id)` skips the NULL of guest order 105: 5.
3. `COUNT(DISTINCT customer_id)` counts different customers: 1, 2, 3 -> 3.

### 2. NULLs inside SUM and AVG
Every aggregate except `COUNT(*)` **ignores NULL values**. Only two orders
have a discount:
```sql
SELECT SUM(discount) AS sum_disc, AVG(discount) AS avg_disc,
       AVG(coalesce(discount, 0)) AS avg_disc_zero, MIN(total), MAX(total)
FROM orders;
```
```
 sum_disc |      avg_disc       |   avg_disc_zero    |  min  |  max
----------+---------------------+--------------------+-------+--------
    30.00 | 15.0000000000000000 | 5.0000000000000000 | 50.00 | 400.00
(1 row)
```
`AVG(discount)` is 30 / 2 = 15: "average discount among orders that had one".
`AVG(coalesce(discount, 0))` treats a missing discount as 0 and gives
30 / 6 = 5: "average discount per order". `coalesce(a, b)` returns the first
value that is not NULL. Both are correct answers to different questions;
decide which one the business asked. One more trap: a SUM over **zero rows**
is NULL, not 0 (`SELECT SUM(total) FROM orders WHERE status = 'returned'`
prints an empty cell). Wrap it: `coalesce(SUM(total), 0)`.

### 3. GROUP BY: one result row per group
```sql
SELECT customer_id, COUNT(*) AS orders, SUM(total) AS spent
FROM orders
GROUP BY customer_id
ORDER BY customer_id;
```
```
 customer_id | orders | spent
-------------+--------+--------
           1 |      3 | 490.00
           2 |      1 | 400.00
           3 |      1 | 100.00
             |      1 |  50.00
(4 rows)
```
1. The database groups rows that have the same `customer_id`.
2. All NULLs go into **one** group (the empty last row is the guest).
3. The aggregates run once per group.
4. Customers 4 and 5 have no orders, so they have no group at all. To show
   them with 0 you need a LEFT JOIN from customers (section 7).

Group by several columns to get one group per **combination**:
```sql
SELECT c.city, o.status, COUNT(*)
FROM orders o JOIN customers c ON c.id = o.customer_id
GROUP BY c.city, o.status ORDER BY 1, 2;
```
```
  city   |  status   | count
---------+-----------+-------
 Chennai | cancelled |     1
 Chennai | delivered |     2
 Chennai | new       |     1
 Madurai | delivered |     1
(4 rows)
```

### 4. "must appear in the GROUP BY clause"
```
SELECT c.city, c.name, COUNT(*) FROM orders o JOIN customers c ON c.id = o.customer_id
GROUP BY c.city;
ERROR:  column "c.name" must appear in the GROUP BY clause or be used in an aggregate function
```
The Chennai group holds orders from Ravi **and** Kumar. One output row per
city has room for one name, and the database refuses to guess which. The
rule: every column in SELECT must be either in GROUP BY (same for the whole
group) or inside an aggregate (one value computed from the group). Fixes: add
`c.name` to GROUP BY (then you get one row per city and name), or aggregate
it (`string_agg(c.name, ', ')`, `MIN(c.name)`). One shortcut is allowed: if
you group by a table's **primary key**, PostgreSQL knows every other column
of that table is the same within the group, so `GROUP BY c.id` lets you
select `c.name`. MySQL in old modes silently picked a random name; that is a
bug factory, not a feature.

### 5. WHERE versus HAVING
- `WHERE` filters **rows** before grouping. It cannot use aggregates.
- `HAVING` filters **groups** after the aggregates are computed.

"Customers with more than one order that was not cancelled":
```sql
SELECT customer_id, COUNT(*) AS orders, SUM(total) AS spent
FROM orders
WHERE status <> 'cancelled'
GROUP BY customer_id
HAVING COUNT(*) > 1;
```
```
 customer_id | orders | spent
-------------+--------+--------
           1 |      2 | 190.00
(1 row)
```
Without the WHERE, Ravi would show 3 orders. Put a condition in WHERE
whenever it is about single rows: it removes rows early, so less work for the
grouping. A small PostgreSQL rule: HAVING cannot use the output name
(`HAVING orders > 1` fails with `column "orders" does not exist`); repeat
the aggregate instead.

### 6. The logical order of a query
You write SELECT first, but the database thinks in this order:
```
1. FROM / JOIN    gather the rows from the tables
2. WHERE          drop rows
3. GROUP BY       sort rows into groups
4. HAVING         drop groups
5. SELECT         compute the output columns (and aliases)
6. ORDER BY       sort the output        (may use SELECT aliases)
7. LIMIT          keep the first N rows
```
This one list explains many error messages. WHERE cannot see `COUNT(*)`
because groups do not exist yet at step 2. HAVING cannot see the alias
`orders` because aliases are born at step 5. ORDER BY **can** use aliases
because it comes after SELECT. Window functions (lesson 9) also run at step 5,
after HAVING.

How does the database build the trays for real? `EXPLAIN` (lesson 15) shows
one of two methods. A **HashAggregate** keeps a small in-memory table with
one entry per group and updates the running count and sum as each row
streams past, like trays on a counter. A **GroupAggregate** first sorts the
rows by the grouping column, so all of Ravi's rows sit next to each other,
then walks them once and closes a group each time the value changes. Hashing
is usually faster for few groups; sorting wins when the rows already come
sorted from an index or when there are too many groups to fit in memory.

### 7. Counting zero: LEFT JOIN plus COUNT(column)
"Orders per city, including cities with no orders". Start from customers so
every city exists, LEFT JOIN orders, and count a column from the **orders** side:
```sql
SELECT c.city, COUNT(*) AS count_star, COUNT(o.id) AS orders
FROM customers c LEFT JOIN orders o ON o.customer_id = c.id
GROUP BY c.city ORDER BY c.city;
```
```
    city    | count_star | orders
------------+------------+--------
 Chennai    |          4 |      4
 Coimbatore |          1 |      0
 Madurai    |          2 |      1
(3 rows)
```
Priya (Coimbatore) has no orders, but the LEFT JOIN still gives Priya one row
with `o.id` NULL. `COUNT(*)` counts that row: 1, wrong. `COUNT(o.id)` skips the
NULL: 0, right. Madurai shows the same bug: Meena's empty row makes
`COUNT(*)` say 2 when there was only 1 order.

### 8. FILTER and CASE: several counts in one pass
To count different kinds of rows side by side, give each aggregate its own filter:
```sql
SELECT c.name,
       COUNT(*) FILTER (WHERE o.status = 'delivered') AS delivered,
       COUNT(*) FILTER (WHERE o.status = 'cancelled') AS cancelled,
       SUM(o.total) FILTER (WHERE o.status <> 'cancelled') AS kept_value
FROM customers c JOIN orders o ON o.customer_id = c.id
GROUP BY c.id, c.name ORDER BY c.id;
```
```
 name  | delivered | cancelled | kept_value
-------+-----------+-----------+------------
 Ravi  |         1 |         1 |     190.00
 Anu   |         1 |         0 |     400.00
 Kumar |         1 |         0 |     100.00
(3 rows)
```
`FILTER` is standard SQL and PostgreSQL has it. Other databases often use
the older form `SUM(CASE WHEN o.status = 'delivered' THEN 1 ELSE 0 END)`,
which gives the same numbers. Interviewers accept both; know both.

### 9. Rounding and numeric
`AVG(total)` printed `173.3333333333333333`. Use `ROUND(x, 2)` for two
decimals (173.33) or `ROUND(x)` for a whole number (173). Watch integer
division: `7/2` is `3` because both sides are integers; `7/2.0` is `3.5`.
For money always use `numeric`, never `float`: `numeric` stores exact decimal
digits, while `float` stores a binary approximation, so 0.1 + 0.2 is not exactly 0.3.

### 10. ROLLUP: subtotals for free
`GROUP BY ROLLUP (c.city, o.status)` returns the normal groups plus a
subtotal per city plus one grand total:
```
  city   |  status   |  sum
---------+-----------+--------
 Chennai | cancelled | 300.00
 Chennai | delivered | 230.00
 Chennai | new       |  60.00
 Chennai |           | 590.00   <- Chennai subtotal
 Madurai | delivered | 400.00
 Madurai |           | 400.00   <- Madurai subtotal
         |           | 990.00   <- grand total
(7 rows)
```

### 11. Fan-out: totals that double after a join
Join orders to order_items and then sum `orders.total`:
```
 name  | wrong_total | rows
-------+-------------+------
 Ravi  |      680.00 |    5
```
Ravi has 3 orders worth 490, but orders 101 and 106 have 2 items each, so
the join produced 5 rows and order totals were added once per item. This is
**fan-out**. Fixes: sum at the item level (`SUM(oi.qty * oi.price)` = 490),
count orders with `COUNT(DISTINCT o.id)` = 3, or aggregate each table in a
subquery before joining (lesson 8). Never use `SUM(DISTINCT total)`: two
different orders with the same total would be counted once.

## Do it
Open the lab: on a real PostgreSQL 17 shop you will count orders three ways,
compute revenue per customer from order items, find frequent customers with
HAVING, count orders per city including zero, build a delivered/cancelled
report with FILTER, and fix a fan-out bug. Each answer is saved as a view.

## Check yourself
Take the quiz: COUNT(*) versus COUNT(col), WHERE versus HAVING, the logical
order of a query, NULLs in AVG, and spotting fan-out.

## Interview angle
Expect "what is the difference between WHERE and HAVING?", "count orders per
customer including customers with zero orders" (LEFT JOIN plus COUNT(o.id),
and say why COUNT(*) is wrong), and "why does this column need to be in GROUP
BY?". Strong answers name the logical order of a query and point out fan-out
before it bites ("this join will multiply the totals").
