---
id: dbms-select-basics
title: SELECT basics - filtering, sorting and NULL
track: dbms
level: 0
minutes: 45
prerequisites: [dbms-tables-types]
skills: [select, where-clause, boolean-precedence, like-ilike, null-three-valued-logic, order-by, limit-offset, distinct, case-expression, sql-evaluation-order]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
`SELECT` is the statement you will type more than any other, for the rest of
your career: to answer a manager's question, to check what an app wrote, to
debug a bug report, to feed a dashboard. Most wrong answers do not come from
hard SQL; they come from two tiny traps in easy SQL: a missing pair of
parentheses around an `OR`, and a `NULL` that quietly makes a row disappear.
Interviewers know this, so "why does this query return the wrong rows?" is a
favourite. This lesson makes you exact about what each part of a SELECT does
and in which order the database does it.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The shopkeeper keeps a **stock register**: one
line per product. A customer hands over a **request slip**: "show me
stationery or school items that cost more than 30, cheapest first, only the
first three". The shopkeeper takes a clean **answer sheet**, then goes down
the register **one line at a time**. For each line the shopkeeper tests the
condition and marks it with a **tick** (yes), a **cross** (no) or a
**question mark** (cannot tell, because a box in that line is blank). Only
ticked lines are copied to the answer sheet, and only the columns the slip
asked for. Then the sheet is sorted, repeated lines are crossed out if asked,
and the sheet is cut after the first three lines.

- `FROM products` = which register to open
- row = one line of the register (Pen, stationery, 10.00)
- `WHERE condition` = the test each line must pass; only a tick (true) is copied
- `NULL` = a blank box in the register; any test on it gives a question mark (unknown)
- `AND` / `OR` / `NOT` = combine tests; `AND` binds tighter than `OR` (like x before + in maths)
- `SELECT name, price` = which columns to copy onto the answer sheet
- expression (`price * 1.18`) = work the shopkeeper does while copying (new value, register unchanged)
- alias (`AS with_tax`) = the heading written on the answer sheet for that column
- `DISTINCT` = cross out lines that are exactly the same as one already written
- `ORDER BY price DESC` = sort the answer sheet (most expensive first)
- `LIMIT 3` / `OFFSET 3` = keep only 3 lines / skip the first 3 lines
- `CASE WHEN ... THEN ... END` = an if-else the shopkeeper applies while copying

Tests you can write in WHERE, and how they treat a blank (NULL) box:

```
test                       plain meaning                         on a NULL value
-------------------------  ------------------------------------  ------------------------------------
price < 100                compare (=, <>, <, <=, >, >=)         unknown -> row NOT kept
a AND b                    both must be true                     true AND unknown = unknown (dropped)
a OR b                     at least one true                     true OR unknown  = true   (kept)
NOT a                      flips true/false                      NOT unknown      = unknown (dropped)
city IN ('Chennai','Salem')  equal to any value in the list   unknown -> dropped
price BETWEEN 20 AND 200   20 <= price AND price <= 200          ends included; unknown -> dropped
name LIKE 'Pen%'           pattern, case sensitive, % any text   unknown -> dropped
name ILIKE '%book%'        pattern, ignores upper/lower case     unknown -> dropped
email IS NULL              "is the box blank?"                   TRUE (the only safe NULL test)
city IS DISTINCT FROM 'Chennai'  "different", blank counts as a value  NULL city -> TRUE (kept)
```

🎬 **What the database does, step by step.** Customers:
1 Ravi Chennai, 2 Anu Madurai, 3 Kumar Chennai, 4 Priya Coimbatore,
5 Meena (city blank = NULL), 6 Divya Salem. The request: "customers who do
not live in Chennai".

```
SELECT name, city FROM customers WHERE city <> 'Chennai';

row looked at               test city <> 'Chennai'           mark   answer sheet
--------------------------  -------------------------------  -----  -------------------------
1 Ravi   Chennai            'Chennai' <> 'Chennai' -> false  cross  (empty)
2 Anu    Madurai            'Madurai' <> 'Chennai' -> true   tick   Anu Madurai
3 Kumar  Chennai            false                            cross  Anu
4 Priya  Coimbatore         true                             tick   Anu, Priya
5 Meena  NULL               NULL <> 'Chennai' -> unknown     ?      Anu, Priya   (Meena lost!)
6 Divya  Salem              true                             tick   Anu, Priya, Divya
no row 7 -> stop                                                    3 rows: Anu, Priya, Divya

Fixed: WHERE city <> 'Chennai' OR city IS NULL
5 Meena  NULL               unknown OR true -> true          tick   4 rows: Anu, Priya, Meena, Divya
(same as WHERE city IS DISTINCT FROM 'Chennai')
```

The precedence trap, on products (category, price):
"stationery or school items that cost more than 30".

```
WHERE category = 'stationery' OR category = 'school' AND price > 30
is read as      category = 'stationery' OR (category = 'school' AND price > 30)

row                          stationery?  (school AND >30)?   kept?
---------------------------  -----------  ------------------  --------------------------
1 Pen        stationery  10  true         false               yes  <- wrong, 10 < 30
2 Notebook   stationery  50  true         false               yes
3 Bag        travel     400  false        false               no
4 Lamp       home       300  false        false               no
5 Bookmark   stationery  15  true         false               yes  <- wrong, 15 < 30
6 Water Bottle travel   250  false        false               no
7 Pencil Box school      35  false        true                yes
8 Story Book school     120  false        true                yes
9 Tiffin Box school     180  false        true                yes
no row 10 -> stop                                             6 rows, 2 of them wrong

With brackets: WHERE (category = 'stationery' OR category = 'school') AND price > 30
-> Pen and Bookmark now fail price > 30 -> 4 rows: Notebook, Pencil Box, Story Book, Tiffin Box
```

What if you write `WHERE email = NULL` to find customers with no email? Every
row gives unknown, nothing gets a tick, and the query returns 0 rows without
any error. Write `WHERE email IS NULL`.

## Learn

### 1. The shape of a SELECT
```sql
SELECT   columns or expressions      -- what to show
FROM     table                       -- where the rows come from
WHERE    condition                   -- which rows to keep
ORDER BY columns                     -- how to sort the result
LIMIT    n OFFSET m;                 -- how many rows, after skipping m
```
Only `SELECT` is required (`SELECT 1 + 1;` works); everything else is added
when needed, always in this written order. Our data for this lesson:
```
lab=# SELECT * FROM products;
 id |     name     |  category  | price  | stock
----+--------------+------------+--------+-------
  1 | Pen          | stationery |  10.00 |   100
  2 | Notebook     | stationery |  50.00 |    40
  3 | Bag          | travel     | 400.00 |     5
  4 | Lamp         | home       | 300.00 |     0
  5 | Bookmark     | stationery |  15.00 |    60
  6 | Water Bottle | travel     | 250.00 |    12
  7 | Pencil Box   | school     |  35.00 |    25
  8 | Story Book   | school     | 120.00 |     8
  9 | Tiffin Box   | school     | 180.00 |     0
(9 rows)
```
`customers` has id, name, city, email and joined_on; Meena's city is NULL,
and Kumar and Divya have no email.

### 2. Columns, expressions and aliases
You can compute while you read. Nothing in the table changes.
```
lab=# SELECT name, price, price * 1.18 AS with_tax, round(price * 1.18, 2) AS with_tax_rounded
lab-# FROM products WHERE price < 100;
    name    | price | with_tax | with_tax_rounded
------------+-------+----------+------------------
 Pen        | 10.00 |  11.8000 |            11.80
 Notebook   | 50.00 |  59.0000 |            59.00
 Bookmark   | 15.00 |  17.7000 |            17.70
 Pencil Box | 35.00 |  41.3000 |            41.30
(4 rows)
```
1. `price * 1.18` is an **expression**: a calculation per row.
2. `AS with_tax` is an **alias**: the column's name in the result. Without it
   PostgreSQL names the column `?column?`.
3. `round(x, 2)` is a **function**: it takes values and returns a value.
4. Notice the rows came back in id order here only by luck; without
   `ORDER BY` there is no promised order.

### 3. WHERE: keep only rows where the condition is true
Comparison operators: `=`, `<>` (not equal; `!=` also works), `<`, `<=`,
`>`, `>=`. Text values in single quotes, and comparison is **case
sensitive**: `'Ravi' = 'ravi'` is false. Combine conditions with `AND`, `OR`,
`NOT`:
```
lab=# SELECT name, stock FROM products WHERE NOT stock > 0;
    name    | stock
------------+-------
 Lamp       |     0
 Tiffin Box |     0
```

### 4. AND before OR: the precedence trap
**Precedence** is which operator is applied first. In SQL, `NOT` first, then
`AND`, then `OR`, just as multiplication comes before addition in
`2 + 3 * 4`. So `a OR b AND c` means `a OR (b AND c)`. Walkthrough with the
real output:
1. The intended question: stationery or school items costing more than 30.
2. Without brackets:
```
lab=# SELECT name, category, price FROM products
lab-# WHERE category = 'stationery' OR category = 'school' AND price > 30;
    name    |  category  | price
------------+------------+--------
 Pen        | stationery |  10.00
 Notebook   | stationery |  50.00
 Bookmark   | stationery |  15.00
 Pencil Box | school     |  35.00
 Story Book | school     | 120.00
 Tiffin Box | school     | 180.00
(6 rows)
```
   Pen (10) and Bookmark (15) are wrong: the `price > 30` only applied to school items.
3. With brackets the result is right (4 rows: Notebook, Pencil Box,
   Story Book, Tiffin Box):
```sql
WHERE (category = 'stationery' OR category = 'school') AND price > 30
```
4. Even better, write the list with `IN`, which cannot be mis-bracketed:
   `WHERE category IN ('stationery', 'school') AND price > 30`.
Rule: whenever a WHERE mixes `AND` and `OR`, add brackets.

### 5. IN, BETWEEN, LIKE and ILIKE
- `city IN ('Chennai', 'Madurai')` is short for `city = 'Chennai' OR city = 'Madurai'`.
- `price BETWEEN 300 AND 400` includes both ends (Bag 400 and Lamp 300 both
  match). For timestamps prefer `>= start AND < end` so midnight of the next
  day is not included.
- `LIKE` matches a **pattern**: `%` means "any text, even none", `_` means
  "exactly one character". `'Pen%'` = starts with Pen; `'%Box'` = ends with Box.
  `LIKE` is case sensitive; `ILIKE` (PostgreSQL) ignores case:
```
lab=# SELECT name, price FROM products WHERE name LIKE '%book%';
   name   | price
----------+-------
 Notebook | 50.00
(1 row)
lab=# SELECT name, price FROM products WHERE name ILIKE '%book%';
    name    | price
------------+--------
 Notebook   |  50.00
 Bookmark   |  15.00
 Story Book | 120.00
(3 rows)
```
`LIKE` missed Bookmark and Story Book because their "B" is a capital.

### 6. NULL and three-valued logic
In SQL a condition is not just true or false; it can also be **unknown**.
Any comparison with NULL is unknown, because "is a blank box equal to 1?"
cannot be answered. This is **three-valued logic**:
```
lab=# SELECT NULL = NULL AS a, NULL <> 1 AS b, (NULL = 1) OR true AS c, (NULL = 1) AND false AS d, NOT (NULL = 1) AS e;
 a | b | c | d | e
---+---+---+---+---
   |   | t | f |
```
(psql prints unknown as an empty cell.) Read it: unknown OR true is true,
unknown AND false is false, everything else with unknown stays unknown.
**WHERE keeps a row only when the condition is true**: false and unknown are
both dropped. Consequences:
1. `WHERE email = NULL` returns 0 rows, always. Use `IS NULL`:
```
lab=# SELECT name FROM customers WHERE email = NULL;
 name
------
(0 rows)
lab=# SELECT name FROM customers WHERE email IS NULL;
 name
-------
 Kumar
 Divya
(2 rows)
```
2. `WHERE city <> 'Chennai'` silently drops Meena (city NULL). If "not
   Chennai" should include unknown cities, write
   `WHERE city <> 'Chennai' OR city IS NULL` or
   `WHERE city IS DISTINCT FROM 'Chennai'` (a comparison that treats NULL as
   an ordinary value). Both return Anu, Priya, Meena, Divya.
3. `coalesce(city, 'unknown')` replaces NULL with a value of your choice,
   handy when showing data: `Meena from unknown`.

### 7. ORDER BY, NULLS FIRST/LAST, LIMIT and OFFSET
- `ORDER BY price` sorts ascending (`ASC`, the default); `DESC` reverses it.
- Sort by several columns: `ORDER BY city DESC, name` sorts by city, and by
  name inside the same city.
- In PostgreSQL, **NULLs sort as if larger than every value**: last in `ASC`,
  first in `DESC`. Override with `NULLS FIRST` or `NULLS LAST`:
```
lab=# SELECT DISTINCT city FROM customers ORDER BY city NULLS FIRST;
    city
------------

 Chennai
 Coimbatore
 Madurai
 Salem
(5 rows)
```
- `LIMIT 3` keeps the first 3 rows of the sorted result; `OFFSET 3` skips 3
  first. Page 2 of "3 per page, most expensive first":
```
lab=# SELECT name, price FROM products ORDER BY price DESC LIMIT 3 OFFSET 3;
    name    | price
------------+--------
 Tiffin Box | 180.00
 Story Book | 120.00
 Notebook   |  50.00
```
LIMIT without ORDER BY gives "some 3 rows", not "the top 3". Big OFFSETs are
slow (the skipped rows are still read); lesson 15 shows keyset paging.

### 8. DISTINCT
`SELECT DISTINCT city FROM customers` removes duplicate result rows:
Chennai appears once although Ravi and Kumar both live there. All NULLs count
as one value here. `DISTINCT` applies to the **whole row** of the result:
`SELECT DISTINCT city, name` keeps every different (city, name) pair.

### 9. CASE: if-else inside a query
```
lab=# SELECT name, price,
lab-#   CASE WHEN price < 50 THEN 'cheap' WHEN price < 300 THEN 'medium' ELSE 'premium' END AS band
lab-# FROM products ORDER BY price;
     name     | price  |  band
--------------+--------+---------
 Pen          |  10.00 | cheap
 Bookmark     |  15.00 | cheap
 Pencil Box   |  35.00 | cheap
 Notebook     |  50.00 | medium
 Story Book   | 120.00 | medium
 Tiffin Box   | 180.00 | medium
 Water Bottle | 250.00 | medium
 Lamp         | 300.00 | premium
 Bag          | 400.00 | premium
(9 rows)
```
The `WHEN`s are tried top to bottom and the **first** true one wins, so
Notebook (50) is not cheap (50 < 50 is false) and becomes medium. Without
`ELSE`, unmatched rows get NULL.

### 10. A few string and date functions
```
lab=# SELECT upper(name) AS shout, length(name) AS letters,
lab-#        name || ' from ' || coalesce(city, 'unknown') AS label FROM customers;
 shout | letters |         label
-------+---------+-----------------------
 RAVI  |       4 | Ravi from Chennai
 ANU   |       3 | Anu from Madurai
 ...
 MEENA |       5 | Meena from unknown
```
`||` joins text (and NULL || text is NULL, hence the coalesce). For dates:
`extract(year FROM joined_on)`, `date_trunc('month', joined_on)` (first day
of the month), `current_date - joined_on` (days between),
`joined_on >= '2026-01-01'` (a date filter, written as text in ISO format).

### 11. The order the database evaluates a SELECT
You **write** SELECT first, but the database **evaluates** the clauses in
this logical order:
1. `FROM` - pick the table (and joins, lesson 6);
2. `WHERE` - keep rows where the condition is true;
3. `GROUP BY` / `HAVING` - lesson 7;
4. `SELECT` - compute the output columns and aliases;
5. `DISTINCT` - remove duplicate result rows;
6. `ORDER BY` - sort;
7. `LIMIT` / `OFFSET` - cut.
This explains two errors that confuse everyone:
```
lab=# SELECT name AS customer_name FROM customers WHERE customer_name = 'Ravi';
ERROR:  column "customer_name" does not exist
```
The alias is made in step 4, but WHERE runs in step 2, so it does not exist
yet. Yet `ORDER BY with_tax DESC` works, because ORDER BY runs after SELECT.
(The planner may physically run things differently for speed, but the result
is always as if it followed this order.)

## Do it
Open the lab: a shop database with products and customers. You will save
each answer as a view: a filtered list with a computed tax column, the
precedence trap fixed, the NULL trap fixed, a pattern search, the top 3 by
price, price bands with CASE, and a distinct city list with the unknown city
first.

## Check yourself
Take the quiz: predicting rows with AND/OR, NULL comparisons, LIKE versus
ILIKE, BETWEEN ends, ORDER BY with NULLs, and the evaluation order.

## Interview angle
Interviewers love "this query returns the wrong rows, why?": look first for
an `OR` without brackets and for a comparison against a column that can be
NULL. Explain three-valued logic in one sentence ("WHERE keeps only true;
NULL comparisons are unknown"), and know why an alias cannot be used in WHERE
(evaluation order). Saying "LIMIT without ORDER BY is not top-N" shows care.
