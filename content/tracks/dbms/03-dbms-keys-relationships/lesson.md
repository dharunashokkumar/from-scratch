---
id: dbms-keys-relationships
title: Keys and relationships
track: dbms
level: 0
minutes: 40
prerequisites: [dbms-tables-types]
skills: [primary-key, unique-constraint, composite-key, foreign-key, on-delete-actions, one-to-many, many-to-many, er-diagram]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A shop has customers, products, orders and the lines inside each order.
**Keys** are how a database tells rows apart and how it links one table to
another. A missing primary key lets the same customer be saved twice. A
missing foreign key lets an order point to a customer who does not exist, and
reports quietly lose money. Every schema review, every "design the tables for
X" interview question and every ER diagram is built from the few ideas in this
lesson: primary key, unique, foreign key, and the three shapes of a
relationship (one-to-one, one-to-many, many-to-many).

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A **school library**. Every student has a
**library card** with a card number printed on it; no two cards share a
number, and the number never changes even if the student moves house. Every
book has an **accession number** stamped inside the cover. When you borrow a
book, the librarian writes a line in the **issue register**: card number, book
number, date. The librarian will not write a card number that is not in the
card box (no borrowing for ghosts), and will not throw away a card while the
issue register still shows books on it. One student can borrow many books, and
one book is borrowed by many students over a year: the issue register is the
page in the middle that connects them.

- primary key = the card number (one per student, unique, never blank, never reused)
- natural key = using something real as the number, like the email address (it can change: risky)
- surrogate key = a meaningless number the library prints (`id`), used only to tell rows apart
- `UNIQUE` = "no two cards with the same email", even though email is not the card number
- foreign key = the card number written in the issue register; it must exist in the card box
- referenced table (parent) = the card box (`customers`); referencing table (child) = the register (`orders`)
- composite key = a key made of two columns together, like (order number, line number)
- junction table = the issue register that links students and books (many-to-many)
- `ON DELETE RESTRICT` = "you cannot throw away this card while books are out on it"
- `ON DELETE CASCADE` = "throwing away the order slip also throws away its lines"
- `ON DELETE SET NULL` = "keep the register line but erase the card number"

What a foreign key does when the parent row is deleted:

```
ON DELETE ...          plain meaning                                consequence for child rows
---------------------  -------------------------------------------  -----------------------------------------
NO ACTION (default)    refuse if any child still points here        ERROR ... is still referenced from table ...
RESTRICT               same, checked immediately                    ERROR, parent stays
CASCADE                delete the children too                      order 101 deleted -> its items deleted
SET NULL               keep children, blank their pointer           order keeps living, customer_id = NULL
SET DEFAULT            keep children, set pointer to the default    rarely used
```

Relationship shapes:

```
one-to-one     a customer has at most one profile      profile.customer_id is the PRIMARY KEY and a FK
one-to-many    a customer has many orders              orders.customer_id REFERENCES customers(id)
many-to-many   an order has many products, a product   junction table order_items (order_id, product_id)
               is in many orders                       with two FKs and a composite PRIMARY KEY
```

🎬 **What the database does, step by step.** Tables: `customers` (1 Ravi,
2 Anu, 3 Kumar), `products` (1 Pen, 2 Notebook, 3 Bag),
`orders (id PK, customer_id NOT NULL REFERENCES customers)`,
`order_items (order_id REFERENCES orders ON DELETE CASCADE, product_id
REFERENCES products, qty, PRIMARY KEY (order_id, product_id))`.

```
statement                                   what the database checks                       state after it
------------------------------------------  ---------------------------------------------  --------------------------------
INSERT INTO orders VALUES (101, 1, ...)     PK: is 101 already in orders? no                orders: 101->Ravi
                                            FK: look up customers.id = 1 -> Ravi found
INSERT INTO orders VALUES (102, 2, ...)     PK 102 free; FK customers.id = 2 -> Anu found   orders: 101->Ravi, 102->Anu
INSERT INTO orders VALUES (103, 99, ...)    PK 103 free; FK look up customers.id = 99       unchanged
                                            -> not found -> ERROR violates foreign key
                                            constraint "orders_customer_id_fkey"
INSERT INTO order_items VALUES              row (101,1,3): PK pair (101,1) free;            items: (101,Pen,3)
  (101,1,3),(101,2,2),(102,3,1)               order 101 found; product 1 found -> keep           (101,Notebook,2)
                                            row (101,2,2): pair free; 101 ok; 2 ok -> keep       (102,Bag,1)
                                            row (102,3,1): pair free; 102 ok; 3 ok -> keep
INSERT INTO order_items VALUES (101,1,5)    PK pair (101,1) already there -> ERROR          unchanged
                                            duplicate key "order_items_pkey"
DELETE FROM products WHERE id = 1           who points at product 1? item (101,1) does     unchanged
                                            -> default NO ACTION -> ERROR still referenced
DELETE FROM customers WHERE id = 1          who points at Ravi? order 101 -> ERROR          unchanged
DELETE FROM orders WHERE id = 101           who points at 101? items (101,1), (101,2)       orders: 102->Anu
                                            their FK says CASCADE -> delete both items      items: (102,Bag,1)
                                            then delete order 101 -> DELETE 1
```

What if `order_items.order_id` had no foreign key at all? Deleting order 101
would leave items (101, Pen) and (101, Notebook) pointing at nothing, and the
sales report would count pens that belong to no order.

## Learn

### 1. The primary key: how a row is told apart
A **primary key** (PK) is a column, or a set of columns, whose value is
**unique** and **never NULL** in every row. It is how you point at exactly one
row: "customer 2", "order 101". A table can have only one primary key.
```sql
CREATE TABLE customers (
  id    int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name  text NOT NULL,
  email text NOT NULL UNIQUE,
  city  text
);
```
Behind the scenes PostgreSQL builds a unique index (`customers_pkey`) so the
uniqueness check is fast even with millions of rows.

### 2. Natural key or surrogate key?
1. A **natural key** is a real-world value that is already unique: an email
   address, a PAN number, a phone number, an ISBN.
2. A **surrogate key** is a made-up number with no meaning (`id`), produced by
   an identity column or `gen_random_uuid()`.
Real values change: Ravi gets a new email, a phone number is recycled. If the
email is the primary key, every order that points to Ravi must be changed too.
So most teams use a **surrogate primary key** and put a `UNIQUE` constraint on
the natural key. You get a stable pointer *and* the rule "no two customers with
the same email".

Identity (`bigint`) or `uuid` for the surrogate?
- identity: small (8 bytes), ordered, easy to read ("order 101"); but guessable,
  and needs one central counter.
- uuid: 16 bytes, can be created anywhere without asking the database, not
  guessable; but harder to read, and random uuids spread inserts all over
  the index.

### 3. UNIQUE: other columns that must not repeat
`UNIQUE` says no two rows may share this value. Unlike a primary key, a table
can have many unique constraints, and the column may be NULL (many NULLs are
allowed, because two unknowns are not "equal").
```
lab=# INSERT INTO customers (name, email, city) VALUES ('Ravi K','ravi@example.com','Salem');
ERROR:  duplicate key value violates unique constraint "customers_email_key"
DETAIL:  Key (email)=(ravi@example.com) already exists.
```

### 4. Composite keys: two columns together
Sometimes one column is not unique, but a pair is. In `order_items` an order
appears many times and a product appears many times, but the **pair**
(order 101, product Pen) should appear once (change `qty` instead of adding
a second Pen line):
```sql
CREATE TABLE order_items (
  order_id   int REFERENCES orders(id) ON DELETE CASCADE,
  product_id int REFERENCES products(id),
  qty        int NOT NULL CHECK (qty > 0),
  PRIMARY KEY (order_id, product_id)
);
```
```
lab=# INSERT INTO order_items VALUES (101,1,5);
ERROR:  duplicate key value violates unique constraint "order_items_pkey"
DETAIL:  Key (order_id, product_id)=(101, 1) already exists.
```
A table-level `PRIMARY KEY (a, b)` also makes both columns NOT NULL.

### 5. Foreign keys: links that cannot break
A **foreign key** (FK) says: the value in this column must exist as a key in
that other table. `orders.customer_id REFERENCES customers(id)` means every
order points to a real customer. The table with the FK is the **child**
(orders); the table it points to is the **parent** (customers).

A foreign key blocks four things:
1. inserting a child that points to a missing parent;
2. updating a child's pointer to a missing parent;
3. deleting a parent that children still point to (unless ON DELETE says otherwise);
4. changing a parent's key while children point to it.
```
lab=# INSERT INTO orders VALUES (103, 99, '2026-12-03');
ERROR:  insert or update on table "orders" violates foreign key constraint "orders_customer_id_fkey"
DETAIL:  Key (customer_id)=(99) is not present in table "customers".
lab=# DELETE FROM customers WHERE id = 1;
ERROR:  update or delete on table "customers" violates foreign key constraint "orders_customer_id_fkey" on table "orders"
DETAIL:  Key (id)=(1) is still referenced from table "orders".
```
Two details people miss:
- The parent column must be a primary key or have a UNIQUE constraint.
- A NULL in the child column is **not checked**: an order with
  `customer_id NULL` is allowed unless the column is `NOT NULL`. Decide on
  purpose: a guest order may have no customer, an order line must have an order.

PostgreSQL indexes the parent key automatically, but **not** the child column.
Add `CREATE INDEX ON orders (customer_id);` on real tables, or every delete of
a customer scans the whole orders table (lesson 10).

### 6. ON DELETE: what happens to the children
You choose per foreign key:
1. `NO ACTION` / `RESTRICT` (default): refuse. Safe; good for money and history.
2. `CASCADE`: delete the children as well. Right for parts that make no
   sense alone: order lines without their order. Wrong for orders of a
   customer: one delete could wipe years of sales history.
3. `SET NULL`: keep the children, blank the pointer. Good for optional links,
   like "the support ticket's assigned agent left the company".
Real run of a cascade:
```
lab=# DELETE FROM orders WHERE id = 101;
DELETE 1
lab=# SELECT * FROM order_items;
 order_id | product_id | qty
----------+------------+-----
      102 |          3 |   1
(1 row)
```
`DELETE 1` counts only the order; its two items went with it silently. That
is the power and the danger of CASCADE. `\d order_items` shows the rules:
```
Foreign-key constraints:
    "order_items_order_id_fkey" FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE
    "order_items_product_id_fkey" FOREIGN KEY (product_id) REFERENCES products(id)
```

### 7. The three relationship shapes
1. **One-to-many** (the most common): one customer, many orders. Put the FK on
   the "many" side: `orders.customer_id`.
2. **One-to-one**: one customer, at most one profile. Make the child's FK
   also its primary key, so a second profile for the same customer is refused:
```sql
CREATE TABLE customer_profiles (
  customer_id int PRIMARY KEY REFERENCES customers(id),
  birthday    date
);
```
```
lab=# INSERT INTO customer_profiles VALUES (2, '2005-04-11');
ERROR:  duplicate key value violates unique constraint "customer_profiles_pkey"
DETAIL:  Key (customer_id)=(2) already exists.
```
   Why split at all? Rarely used or sensitive columns stay out of the main table.
3. **Many-to-many**: an order holds many products, and a product is in many
   orders. You cannot put one FK column on either side, so you add a
   **junction table** (also called a link, bridge or join table) with two FKs,
   one to each side, and a composite primary key on the pair. `order_items` is
   a junction table that also carries data about the link (`qty`). Students
   and courses, or products and categories, work the same way.

### 8. Reading an ER diagram
An **ER diagram** (entity-relationship diagram) draws each table as a box with
its columns, and each FK as a line from child to parent. The end of the line
shows how many: a single bar means "exactly one", a crow's foot (three
little lines) means "many", a circle means "zero allowed". Read the shop:
```
customers 1 ----< orders 1 ----< order_items >---- 1 products
```
1. one customer has zero or more orders; every order has exactly one customer;
2. one order has one or more items; every item belongs to exactly one order;
3. one product appears in zero or more items; every item names one product.
The `----<` side is the side that holds the FK column. The diagram at the top
of this lesson is this exact schema.

### 9. Building the shop schema, in the right order
Parents must exist before children can point to them, so create (and load)
in this order:
1. `customers` (points to nothing);
2. `products` (points to nothing);
3. `orders` (points to customers);
4. `order_items` (points to orders and products).
Dropping goes in the reverse order, or PostgreSQL refuses:
`DROP TABLE customers` fails while `orders` references it (unless you add
`CASCADE`, which drops the foreign key constraint, not the orders).

## Do it
Open the lab: you will add a UNIQUE rule on customer emails, create orders
with a foreign key and prove an orphan order is refused, build order_items with
a composite key and ON DELETE CASCADE, load real data and watch a product
delete get blocked, then model a one-to-one profile and a many-to-many
product-category link.

## Check yourself
Take the quiz: natural versus surrogate keys, what a foreign key blocks, which
ON DELETE action fits, junction tables, and reading crow's feet.

## Interview angle
"Design the tables for an online shop" is a classic. Name the entities, give
each a surrogate primary key, put UNIQUE on natural keys, put foreign keys on
the many side, add a junction table for many-to-many, and state the ON DELETE
choice for each link with a reason (CASCADE for order lines, RESTRICT for
orders of a customer). Mention indexing FK columns; that one line separates
people who have run a database from those who have only drawn one.
