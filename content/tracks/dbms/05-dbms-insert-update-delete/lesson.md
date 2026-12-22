---
id: dbms-insert-update-delete
title: Changing data - INSERT, UPDATE, DELETE and upsert
track: dbms
level: 0
minutes: 35
prerequisites: [dbms-tables-types, dbms-select-basics]
skills: [insert, insert-select, returning, update, update-from, delete, delete-using, truncate, upsert, soft-delete]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Reading data with SELECT cannot hurt anyone. Changing data can. One UPDATE
without a WHERE clause sets every price in the shop to zero, one DELETE in the
wrong database empties a customer table, and there is no "undo" button once
the change is committed. Every backend job writes data: signing up a user,
placing an order, restocking a shelf. Interviewers ask about upsert, about
TRUNCATE versus DELETE, and almost always "what do you do before running an
UPDATE on production?". This lesson gives you the commands and the safe
habits.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The shop keeps a **stock register**: a notebook on
the counter with one line per product, written in pencil. Every change to the
shop's data is something you do to that notebook.

- table = the stock register notebook
- row = one line in the notebook (Pen, stationery, 10 rupees)
- `INSERT` = write a **new line** at the bottom of the page
- `UPDATE` = rub out one box on a line and write the new value in it
- `WHERE` = your finger that points at **which lines** to change
- `UPDATE` with no `WHERE` = your finger points at **every** line: every price gets rubbed out
- `DELETE` = strike out whole lines; the rest of the notebook stays
- `TRUNCATE` = tear out every page in one go, but keep the empty notebook with its column headings
- `DROP TABLE` = throw the whole notebook in the fire, headings and all
- `BEGIN` = start writing on a **draft sheet** clipped over the page
- `COMMIT` = copy the draft into the notebook for real (now everyone sees it)
- `ROLLBACK` = crumple the draft sheet; the notebook was never touched
- `RETURNING` = after writing, read back out loud exactly what you just wrote
- upsert (`ON CONFLICT`) = "if the product already has a line, change its number; if not, write a new line"
- `EXCLUDED` = the slip of paper with the new number you **tried** to write
- soft delete (`deleted_at`) = instead of rubbing out Priya's line, you write "closed on 21 Dec" next to it; the line stays, you just skip it when reading

The ways to change the notebook, and what each one costs you:

```
INSERT ... VALUES         write new line(s)                 fails if a rule breaks (NOT NULL, duplicate key)
INSERT ... SELECT         copy lines from another register  as many new lines as the SELECT returns
UPDATE ... WHERE          change boxes on matching lines    no WHERE = EVERY line changes
UPDATE ... FROM           change using another register     lines with no partner are left alone
DELETE ... WHERE          strike out matching lines         no WHERE = every line gone (one by one)
DELETE ... USING          strike out using another register only lines that find a partner
TRUNCATE                  tear out all pages at once        very fast, no WHERE possible, table stays
DROP TABLE                burn the notebook                 table, columns, indexes all gone
ON CONFLICT DO NOTHING    "line exists? skip it"            the new row is silently thrown away
ON CONFLICT DO UPDATE     "line exists? change it"          existing row updated with EXCLUDED values
soft delete (deleted_at)  mark the line as closed           nothing is lost; reads must skip it
```

🎬 **What the database does, step by step.** The products table has five
lines. We raise the price of cheap stationery by 10 percent, safely, inside a
draft (transaction):

```
statement / event                              state after it
---------------------------------------------  -----------------------------------------------
BEGIN                                          draft sheet clipped on; nobody else sees changes
UPDATE products SET price = price * 1.10
WHERE category = 'stationery' AND price < 20;
  look at row 1: Pen, stationery, 10           both conditions true  -> draft: Pen 11.00
  look at row 2: Notebook, stationery, 50      50 < 20 is false      -> unchanged
  look at row 3: Bag, accessories, 400         not stationery        -> unchanged
  look at row 4: Lamp, electronics, 300        not stationery        -> unchanged
  look at row 5: Eraser, stationery, 5         both true             -> draft: Eraser 5.50
  no row 6 -> stop                             psql prints: UPDATE 2
SELECT ... (inside the draft)                  you see Pen 11.00, Eraser 5.50
  (another session looks now)                  it still sees Pen 10.00, Eraser 5.00
COMMIT                                         draft copied in: everyone sees 11.00 and 5.50

Now an upsert. stock = (1 Pen: 100), (3 Bag: 5). A delivery brings
Pen 50 and Lamp 7:
INSERT INTO stock VALUES (1,50),(4,7)
ON CONFLICT (product_id) DO UPDATE SET qty = stock.qty + EXCLUDED.qty;
  try row (1, 50): product 1 already has a line -> conflict
     stock.qty = 100, EXCLUDED.qty = 50        -> Pen line becomes 150
  try row (4, 7):  product 4 has no line       -> new line Lamp 7
  no more rows -> stop                         stock = (1: 150), (3: 5), (4: 7); INSERT 0 2
```

What if you forget the WHERE? `UPDATE products SET price = price * 1.10;`
prints `UPDATE 5`: the Bag goes from 400 to 440 and the Lamp from 300 to
330 along with everything else. If you typed it outside BEGIN, it is already
committed and the only way back is a backup.

## Learn

### 1. The words: DML, row count, commit
Commands that change rows are called **DML** (data manipulation language):
`INSERT`, `UPDATE`, `DELETE`. Commands that change the *shape* of the database
(`CREATE TABLE`, `DROP TABLE`, `TRUNCATE`) are **DDL** (data definition
language). After every DML command psql prints a **row count**: `INSERT 0 1`
(the `0` is an old leftover field, always 0 today; `1` is one row inserted),
`UPDATE 3`, `DELETE 2`. Read that number every time. It is your first warning
that you changed more (or fewer) rows than you meant.

In psql every command is **auto-committed**: it is saved for good the moment
it finishes, unless you started a transaction with `BEGIN`. A **transaction**
is a group of commands that are kept as a draft until `COMMIT` saves them or
`ROLLBACK` throws them away (lesson 12 explains transactions fully).

Our shop for this lesson:

```
customers                         products
 id | name  | city                 id | name     | category    | price
----+-------+------------         ----+----------+-------------+--------
  1 | Ravi  | Chennai               1 | Pen      | stationery  |  10.00
  2 | Anu   | Madurai               2 | Notebook | stationery  |  50.00
  3 | Kumar | Chennai               3 | Bag      | accessories | 400.00
  4 | Priya | Coimbatore            4 | Lamp     | electronics | 300.00
                                    5 | Eraser   | stationery  |   5.00
orders: 101 Ravi delivered, 102 Anu cancelled, 103 Ravi new, 104 Kumar cancelled
stock:  product 1 -> 100, product 2 -> 40, product 3 -> 5
```

### 2. INSERT one row
```sql
INSERT INTO customers (id, name, city) VALUES (5, 'Meena', 'Madurai');
```
1. `INSERT INTO customers` - which table gets the new line.
2. `(id, name, city)` - the columns you are filling, in this order.
3. `VALUES (5, 'Meena', 'Madurai')` - the values, in the same order.

Always write the column list. Without it, the values must match every column
in table order, and the day someone adds a column your insert breaks or, worse,
puts a value in the wrong column. Columns you leave out get their **default**
(NULL if no default was declared). Here `deleted_at` was left out, so it is NULL.

The table's rules (constraints, lessons 2 and 3) still guard every insert:
```
INSERT INTO customers (id, name) VALUES (6, 'Arjun');
ERROR:  null value in column "city" of relation "customers" violates not-null constraint
DETAIL:  Failing row contains (6, Arjun, null, null).

INSERT INTO customers (id, name, city) VALUES (1, 'Ravi', 'Chennai');
ERROR:  duplicate key value violates unique constraint "customers_pkey"
DETAIL:  Key (id)=(1) already exists.
```
A failed insert writes nothing at all.

### 3. INSERT many rows, and INSERT ... SELECT
Several rows go in one statement, separated by commas. It is one trip to the
server and all-or-nothing: if one row breaks a rule, none are inserted.
```sql
INSERT INTO products (id, name, category, price) VALUES
  (6, 'Ruler', 'stationery', 15),
  (7, 'Torch', 'electronics', 250);
-- INSERT 0 2
```
`INSERT ... SELECT` copies the result of a query into a table. "Give every
Madurai customer a welcome note":
```sql
INSERT INTO welcome_list (customer_id, note)
SELECT id, 'Free pen for ' || name FROM customers WHERE city = 'Madurai';
```
```
 customer_id |        note
-------------+--------------------
           2 | Free pen for Anu
           5 | Free pen for Meena
(2 rows)
```
The SELECT runs first; each row it returns becomes one new row. No `VALUES`.

### 4. RETURNING: see what you just wrote
Add `RETURNING` with column names and the command hands back the rows it
touched, including values the database filled in itself (defaults, generated ids):
```sql
INSERT INTO orders (id, customer_id, ordered_on, total)
VALUES (105, 5, '2026-12-08', 60) RETURNING id, status;
```
```
 id  | status
-----+--------
 105 | new
(1 row)
```
`status` was not in the insert; the default `'new'` filled it. Backend code
uses `RETURNING id` to get the id of a new order in the same round trip.
It works on UPDATE and DELETE too.

### 5. UPDATE with WHERE, and the safe habit
```sql
UPDATE products SET price = price * 1.10
WHERE category = 'stationery' AND price < 20;
```
1. `UPDATE products` - which table.
2. `SET price = price * 1.10` - the new value. The right side reads the
   **old** value of the same row.
3. `WHERE ...` - only rows where this is true change. Every other row is untouched.

The forgotten WHERE is the most famous accident in databases: `UPDATE
products SET price = 0;` changes every row. So professionals follow a habit:
1. Write the WHERE as a SELECT first and look at the rows:
   ```
    id |  name  |  category  | price
   ----+--------+------------+-------
     1 | Pen    | stationery | 10.00
     5 | Eraser | stationery |  5.00
     6 | Ruler  | stationery | 15.00
   (3 rows)
   ```
2. `BEGIN;` to open a draft.
3. Run the UPDATE with the **same** WHERE. Check the count: `UPDATE 3`
   matches the 3 rows you saw.
4. SELECT again to look at the new values.
5. `COMMIT;` if right, `ROLLBACK;` if not.

The same safety net catching a real accident:
```
BEGIN
UPDATE products SET price = 0;
UPDATE 7                  <- 7, not 3: something is wrong
ROLLBACK
SELECT id, name, price FROM products ORDER BY id;
 id |   name   | price
----+----------+--------
  1 | Pen      |  11.00
  2 | Notebook |  50.00
  3 | Bag      | 400.00
  ...                        every price is back
```
`UPDATE 0` is also a warning: your WHERE matched nothing (a typo in a name,
wrong case: `'chennai'` is not `'Chennai'`).

### 6. UPDATE ... FROM another table
The supplier sends a `price_list` table with new prices: product 2 -> 55,
product 4 -> 320, product 9 -> 99 (we do not sell product 9).
```sql
UPDATE products p
SET    price = pl.new_price
FROM   price_list pl
WHERE  pl.product_id = p.id;
-- UPDATE 2
```
`FROM price_list pl` brings the second table in, and the WHERE is the
matching rule, exactly like a join (lesson 6). Notebook becomes 55.00 and
Lamp 320.00. Products with no line in the price list keep their price, and
product 9 matches nothing, so it is ignored. Trap: if the price list had two
lines for the same product, PostgreSQL would use one of them and not tell you
which. Make the source unique first.

### 7. DELETE, DELETE ... USING, and foreign keys
`DELETE FROM orders WHERE id = 104;` strikes out one row. No WHERE means
every row. A foreign key protects rows that others still point to:
```
DELETE FROM customers WHERE id = 1;
ERROR:  update or delete on table "customers" violates foreign key constraint "orders_customer_id_fkey" on table "orders"
DETAIL:  Key (id)=(1) is still referenced from table "orders".
```
To delete rows based on another table, use `USING` (PostgreSQL's version of
a join in a DELETE). Remove the items of cancelled orders, then the orders:
```sql
DELETE FROM order_items oi
USING  orders o
WHERE  oi.order_id = o.id
  AND  o.status = 'cancelled';
-- DELETE 2
DELETE FROM orders WHERE status = 'cancelled' RETURNING id, customer_id, total;
```
```
 id  | customer_id | total
-----+-------------+--------
 102 |           2 | 400.00
 104 |           3 | 100.00
(2 rows)
```
The children (items) go first, then the parents (orders), or the foreign key
stops you.

### 8. TRUNCATE vs DELETE vs DROP
- `DELETE FROM t;` removes rows one by one, can have a WHERE, fires
  triggers, and leaves dead row versions that **VACUUM** (the cleanup job,
  lesson 16) must clear later. Slow on millions of rows.
- `TRUNCATE t;` throws away all rows at once by swapping in empty files.
  Very fast, no WHERE, the table and its columns stay. It refuses if another
  table's foreign key points at it, unless you add `CASCADE` (which empties
  those tables too, so read twice).
- `DROP TABLE t;` removes the table itself. After it, `TABLE t;` gives
  `ERROR: relation "t" does not exist`.

In PostgreSQL all three can be rolled back inside `BEGIN`.

### 9. Upsert: INSERT ... ON CONFLICT
"Insert this row, but if one with the same key exists, do something else" is
an **upsert** (update + insert). It needs a unique constraint or primary key
to detect the clash. A plain insert of an existing key fails:
```
INSERT INTO stock (product_id, qty) VALUES (1, 90);
ERROR:  duplicate key value violates unique constraint "stock_pkey"
```
`DO NOTHING` skips it quietly: `INSERT 0 0`. `DO UPDATE` changes the
existing row. Inside `DO UPDATE`, `stock.qty` is the value already in the
table and `EXCLUDED.qty` is the value you tried to insert. A stocktake
(counted numbers **replace** the old ones):
```sql
INSERT INTO stock (product_id, qty)
SELECT product_id, qty FROM stocktake          -- (1,90), (2,40), (4,12)
ON CONFLICT (product_id) DO UPDATE SET qty = EXCLUDED.qty;
-- INSERT 0 3
```
```
 product_id | qty
------------+-----
          3 |   5
          1 |  90
          2 |  40
          4 |  12
(4 rows)
```
Products 1 and 2 were updated, 4 was inserted, 3 was untouched. A delivery
(numbers **add** to the old ones) uses `SET qty = stock.qty + EXCLUDED.qty`.
Two traps: `ON CONFLICT DO UPDATE` without `(product_id)` fails with
"requires inference specification", and the same key twice in one statement
fails with "cannot affect row a second time". Upsert is also safe when two
sessions run it at once; "SELECT, then INSERT or UPDATE" in app code is not.

### 10. Soft delete
Priya closes the account, but Priya's old orders must stay for the tax records,
and the foreign key would block a real DELETE anyway. Mark the row instead:
```sql
UPDATE customers SET deleted_at = now() WHERE id = 4;
SELECT id, name, city FROM customers WHERE deleted_at IS NULL ORDER BY id;
```
```
 id | name  |  city
----+-------+---------
  1 | Ravi  | Chennai
  2 | Anu   | Madurai
  3 | Kumar | Chennai
  5 | Meena | Madurai
(4 rows)
```
Cost: every query must remember `WHERE deleted_at IS NULL`. A view
(`CREATE VIEW active_customers AS ...`) does that once for everyone. Laws on
personal data may still require a real delete later.

## Do it
Open the lab: in a real PostgreSQL 17 shop you will insert one and many rows,
run a bulk price change with an exact WHERE, mark orders shipped from a
courier's file with UPDATE ... FROM, upsert a delivery into the stock table,
delete with USING, and soft-delete a customer. The checker reads the row
values after each step.

## Check yourself
Take the quiz: what a missing WHERE does, TRUNCATE versus DELETE versus DROP,
EXCLUDED in an upsert, and reading the row count.

## Interview angle
Expect "how do you safely run an UPDATE on production?" (SELECT the WHERE
first, BEGIN, check the row count, COMMIT or ROLLBACK, have a backup), "what
is the difference between DELETE, TRUNCATE and DROP?", and "how do you insert
or update in one statement?" (ON CONFLICT with EXCLUDED, and why it beats
select-then-insert under concurrency). Mentioning RETURNING and soft deletes
shows you have written real backend code.
