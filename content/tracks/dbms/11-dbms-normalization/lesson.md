---
id: dbms-normalization
title: Normalization - one fact in one place
track: dbms
level: 1
minutes: 45
prerequisites: [dbms-keys-relationships, dbms-insert-update-delete, dbms-joins]
skills: [functional-dependency, update-anomaly, first-normal-form, second-normal-form, third-normal-form, bcnf, denormalization, schema-migration]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Most messy databases start life as one big spreadsheet: every order line
repeats the customer's name, city and phone and the product's name and price.
It works on day one. Then Ravi moves, a phone number is typed wrong in one
row, a product with no orders cannot be stored, and reports start to
disagree with each other. **Normalization** is the set of rules for splitting
such a table so that each fact is stored exactly once. Interviewers ask you to
explain 1NF, 2NF and 3NF, to spot the anomalies in a schema, and to say when
breaking the rules on purpose (denormalization) is the right call.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A small shop keeps one big **sales notebook**. On
every line the shopkeeper writes the bill number, the date, the customer's
name, city and phone, the item, its price and the quantity. Ravi has bought
three items, so Ravi's phone is written three times. When Ravi moves to
Madurai, the shopkeeper has to find and fix every line with Ravi on it; miss
one and the notebook now says Ravi lives in two cities. A tidier shop keeps
**four small registers**: a customer register (one line per customer), an
item price list (one line per item), a bill book (one line per bill, with only
the customer's number), and a bill-lines book (bill number, item number,
quantity). Ravi's city is now written once. Fixing it is one pen stroke.

- flat table `orders_flat` = the one big sales notebook
- normalized tables = the four small registers: customers, products, orders, order_items
- fact = one piece of truth, like "Ravi lives in Chennai"
- redundancy = the same fact written on many lines
- anomaly = the notebook disagreeing with itself, or refusing a change, because of redundancy
- functional dependency `A -> B` = "if you know A, there is only one possible B" (name -> city)
- key = what picks out exactly one line (bill number + item for the notebook)
- foreign key = the customer's number written on a bill, pointing to the customer register
- join = putting the registers side by side again to read the old big line back
- denormalization = copying a fact on purpose (a "total spent" box on the customer card) to read faster

The normal forms, each one a stricter rule:

```
1NF    every cell holds ONE value, no repeating     "Pen x3, Notebook x2" in one cell  -> one row per item
       columns (phone1, phone2, phone3)            phone1/phone2/phone3                -> a phones table
2NF    1NF + every non-key column depends on the   date, customer depend on order_id alone,
       WHOLE key, not part of a composite key      price on product alone              -> split them out
3NF    2NF + no non-key column depends on another  city depends on customer, customer on order
       non-key column (no transitive dependency)   (order -> customer -> city)          -> customers table
BCNF   every column that determines something      teacher -> subject in enrolment(student, subject,
       must be a key                               teacher)                             -> split teacher-subject
denormalized  facts copied on purpose              faster reads, but YOU keep the copies in sync
```

🎬 **What the database does, step by step.** Start from the flat notebook,
10 lines, key (order_id, product_name). Watch each change touch the rows.

```
event                                       state after it
------------------------------------------  ---------------------------------------------
orders_flat, Ravi's rows                    101 Pen / 101 Notebook / 103 Lamp
                                            all say: Ravi | Chennai | 98400 11111
UPDATE ... SET customer_city = 'Madurai'
  WHERE order_id = 101                      row 101 Pen      -> Madurai   (changed)
  (the clerk only fixed order 101)          row 101 Notebook -> Madurai   (changed)
                                            row 103 Lamp     -> Chennai   (MISSED)
ask "where does Ravi live?"                 two answers: Chennai, Madurai   (update anomaly)

INSERT a new product 'Lamp Pro', 900,
  nobody has bought it yet                  ERROR: null value in column "order_id"
                                            a product cannot exist without an order
                                                                        (insert anomaly)
DELETE order 105 (Priya's only order)       row 105 gone; Priya's city and phone gone too
                                            the shop forgot Priya exists (delete anomaly)

--- after normalizing into 4 tables ---
customers                                   1 Anu Madurai / 2 Kumar Chennai / 3 Meena Madurai /
                                            4 Priya Coimbatore / 5 Ravi Chennai   (5 rows)
UPDATE customers SET city = 'Madurai'
  WHERE name = 'Ravi'                       1 row changed; orders 101, 103 read it via the join
                                            every report now says Madurai, no row can disagree
INSERT INTO products ('Lamp Pro', 900)      OK: products has 5 rows, no order needed
DELETE order 105 + its order_items row      orders 6 rows; customers still has Priya
read the old notebook back                  orders JOIN customers JOIN order_items JOIN
                                            products -> the same 10 lines as orders_flat
```

What if you skip fixing Kumar's mistyped phone ('98400 3333' on one line)
before you copy customers out with `SELECT DISTINCT`? DISTINCT sees two
different Kumars, and the unique name rule stops you with
`duplicate key value violates unique constraint "customers_name_key"`;
without that rule you would quietly get two Kumar customers.

## Learn

### 1. The flat table and its three anomalies
Here is the lab's starting point, real psql output (`TABLE orders_flat;` is
short for `SELECT * FROM orders_flat;`):
```
 order_id | ordered_on | customer_name | customer_city | customer_phone | product_name | product_price | qty
----------+------------+---------------+---------------+----------------+--------------+---------------+-----
      101 | 2026-12-01 | Ravi          | Chennai       | 98400 11111    | Pen          |         10.00 |   3
      101 | 2026-12-01 | Ravi          | Chennai       | 98400 11111    | Notebook     |         50.00 |   2
      102 | 2026-12-02 | Anu           | Madurai       | 98400 22222    | Bag          |        400.00 |   1
      103 | 2026-12-05 | Ravi          | Chennai       | 98400 11111    | Lamp         |        300.00 |   1
      104 | 2026-12-06 | Kumar         | Chennai       | 98400 33333    | Pen          |         10.00 |  10
      104 | 2026-12-06 | Kumar         | Chennai       | 98400 3333     | Notebook     |         50.00 |   1
      105 | 2026-12-08 | Priya         | Coimbatore    | 98400 44444    | Notebook     |         50.00 |   4
      106 | 2026-12-09 | Meena         | Madurai       | 98400 55555    | Bag          |        400.00 |   1
      106 | 2026-12-09 | Meena         | Madurai       | 98400 55555    | Pen          |         10.00 |   2
      107 | 2026-12-10 | Kumar         | Chennai       | 98400 33333    | Lamp         |        300.00 |   2
(10 rows)
```
Its key is `(order_id, product_name)`: one line per product per order.
Storing facts many times causes three kinds of **anomaly** (a change that
leaves the data wrong, or a change you cannot make):
1. **Update anomaly**: Ravi's city is on 3 rows. An UPDATE that misses one
   (the trace above) leaves Ravi in two cities. Kumar's phone already shows
   this: one row says `98400 3333`, a typo nobody can fix "in one place".
2. **Insert anomaly**: you cannot record a product (or a customer) until
   someone orders it, because `order_id` is part of the key and cannot be NULL:
   `ERROR: null value in column "order_id" of relation "orders_flat" violates not-null constraint`.
3. **Delete anomaly**: deleting order 105, Priya's only order, also deletes
   the only copy of Priya's city and phone.

Find the conflicts with a GROUP BY (lesson 7):
```sql
SELECT customer_name, count(DISTINCT customer_city) AS cities,
       count(DISTINCT customer_phone) AS phones
FROM orders_flat GROUP BY customer_name
HAVING count(DISTINCT customer_city) > 1 OR count(DISTINCT customer_phone) > 1;

 customer_name | cities | phones
---------------+--------+--------
 Kumar         |      1 |      2
```

### 2. Functional dependency, in plain words
`A -> B` (read "A determines B") means: two rows with the same A must have
the same B. In our shop:
1. `order_id -> ordered_on, customer_name` (an order has one date and one customer)
2. `customer_name -> customer_city, customer_phone` (we assume names are unique here)
3. `product_name -> product_price`
4. `(order_id, product_name) -> qty` (only the pair decides the quantity)

Normalization is just: **every fact should depend on the key, the whole key,
and nothing but the key.** Each dependency gets a table whose key is its left side.

### 3. First normal form (1NF): one value per cell
A table is in 1NF when every cell holds a single value and there are no
repeating groups. Two classic violations:
1. A list in a cell: `items = 'Pen x3, Notebook x2'`. You cannot index it,
   join on it, or sum the quantities without string parsing.
2. Repeating columns: `phone1, phone2, phone3`. A fourth phone needs a schema
   change, and "who has phone 98400 11111?" must check three columns.
The fix: one row per value (our flat table already has one row per product per
order), or a separate table such as `customer_phones(customer_id, phone)`.
1NF is necessary, but our flat table shows it is not enough.

### 4. Second normal form (2NF): depend on the whole key
2NF matters when the key has more than one column. A **partial dependency** is
a column that depends on only part of the key. In `orders_flat`, key
`(order_id, product_name)`:
1. `ordered_on`, `customer_*` depend on `order_id` alone, so move them to an
   `orders` table with key `order_id`.
2. `product_price` depends on `product_name` alone, so move it to `products`.
3. `qty` depends on the whole pair, so it stays, in `order_items`.

### 5. Third normal form (3NF): nothing but the key
A **transitive dependency** is `key -> X -> Y`, where X is not a key.
After step 4, the orders table would be
`orders(order_id, ordered_on, customer_name, customer_city, customer_phone)`:
`order_id -> customer_name -> customer_city`. City depends on the customer, not
on the order. Move customer facts to `customers`, and keep only a pointer,
`customer_id`, in orders. The result:
```
customers(id PK, name UNIQUE, city, phone)
products(id PK, name UNIQUE, price)
orders(id PK, customer_id FK -> customers, ordered_on)
order_items(order_id FK -> orders, product_id FK -> products, qty,  PK (order_id, product_id))
```

### 6. BCNF, briefly
**Boyce-Codd normal form** is a slightly stricter 3NF: every column (or set of
columns) that determines another must be a key. It only bites in odd cases
with overlapping keys. School example: `enrolment(student, subject, teacher)`,
where each teacher teaches exactly one subject. `teacher -> subject`, but
teacher is not a key, so the same "teacher Rao teaches Maths" fact repeats per
student. Split into `teacher_subject(teacher PK, subject)` and
`enrolment(student, teacher)`. In practice, aiming for 3NF gives you BCNF
almost always.

### 7. Migrating the data, step by step
1. **Clean first.** Fix conflicts, or DISTINCT will create duplicates:
   `UPDATE orders_flat SET customer_phone = '98400 33333' WHERE customer_name = 'Kumar';`
2. **Parents first.** Tables that others point to must be filled first:
```sql
CREATE TABLE customers (
  id    int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name  text NOT NULL UNIQUE,
  city  text NOT NULL,
  phone text NOT NULL
);
INSERT INTO customers (name, city, phone)
SELECT DISTINCT customer_name, customer_city, customer_phone FROM orders_flat;
-- INSERT 0 5
```
   `GENERATED ALWAYS AS IDENTITY` makes PostgreSQL number the rows itself
   (1, 2, 3...). That number is a **surrogate key**: it means nothing outside
   the database, and it never changes even if a name does.
3. Same for `products` (INSERT 0 4).
4. **Children with lookups.** Orders need the new customer ids, so join back
   on the natural value:
```sql
INSERT INTO orders (id, customer_id, ordered_on)
SELECT DISTINCT f.order_id, c.id, f.ordered_on
FROM orders_flat f JOIN customers c ON c.name = f.customer_name;
-- INSERT 0 7
```
5. `order_items` the same way, joining `products` on name (INSERT 0 10).
6. **Prove it.** Join the four tables back into the flat shape and compare
   both directions with `EXCEPT` (rows in one result but not the other).
   Zero rows each way, and equal counts, means nothing was lost or invented:
```sql
(TABLE orders_flat EXCEPT TABLE q_rebuilt)
UNION ALL
(TABLE q_rebuilt EXCEPT TABLE orders_flat);
-- (0 rows)
```

### 8. After normalizing: keys and joins
Every question now needs joins (lesson 6), and every foreign key column used
in joins (`orders.customer_id`, `order_items.product_id`) should get an index
(lesson 10); PostgreSQL does not index foreign keys automatically. In return:
1. `UPDATE customers SET city = 'Madurai' WHERE name = 'Ravi';` changes 1 row,
   and every order of Ravi's reads Madurai.
2. `INSERT INTO products (name, price) VALUES ('Lamp Pro', 900);` works with
   no order.
3. Deleting order 105 leaves Priya in `customers`.
4. The foreign keys stop an order from pointing at a customer that does not exist.

### 9. Denormalization: breaking the rules on purpose
Normalized schemas are right for writing (OLTP: many small inserts and
updates). Sometimes you copy data on purpose:
1. **Read-heavy reports**: a nightly `sales_by_city` table or a materialized
   view, so dashboards do not join millions of rows every time.
2. **Caches and counters**: `customers.order_count` updated with each order,
   so a profile page does not count orders on every view.
3. **Search documents**: a JSON copy of a product page for a search engine.
The cost: two copies can disagree, so something (a trigger, the app, a
refresh job) must keep them in sync, and you must decide which copy wins.
One copy that is **not** denormalization: storing `unit_price` in
`order_items`. The price paid on 1 December is a different fact from today's
list price; when the Pen goes from 10 to 12, old bills must still say 10.

## Do it
Open the lab: you get `orders_flat`, the 10-line sales notebook above. You
will find the customer stored with conflicting data, fix it, create
customers, products, orders and order_items with proper keys, move the data
with `INSERT ... SELECT DISTINCT`, and save a view that joins everything back
so the checker can prove it matches the original line for line.

## Check yourself
Take the quiz: naming anomalies, spotting partial and transitive
dependencies, picking the normal form a table breaks, and when
denormalizing is fine.

## Interview angle
Expect "explain 1NF, 2NF, 3NF with an example" (use the orders and
customers example: one value per cell; depend on the whole key; nothing but
the key), "what is wrong with this table?" (find the repeated facts and name
the anomaly), and "when would you denormalize?" (read-heavy reporting, caches,
counters, with a plan to keep the copies in sync). Strong candidates mention
that the price on an order line is a historical fact, index the foreign keys,
and verify a migration with counts and an EXCEPT in both directions.
