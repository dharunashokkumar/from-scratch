### Q: Explain 1NF, 2NF and 3NF with one example.
**Mode:** no-ai

Take a flat sales table `(order_id, product_name, ordered_on, customer_name,
customer_city, product_price, qty)` with key `(order_id, product_name)`.
1NF: one value per cell, no repeating groups; we already have one row per
product per order instead of a list in a cell. 2NF: every non-key column must
depend on the whole key. `ordered_on` and the customer columns depend only on
order_id, and `product_price` only on product_name, so they move to `orders`
and `products`; `qty` depends on the pair and stays in `order_items`. 3NF: no
non-key column may depend on another non-key column. In orders, city depends
on the customer, not the order (order -> customer -> city), so customer facts
move to `customers` and orders keep only `customer_id`. The short form: every
column depends on the key, the whole key, and nothing but the key.

**Follow-ups:**
- What is BCNF and when does 3NF not reach it? (Every determinant must be a key; breaks with overlapping candidate keys, e.g. teacher -> subject in enrolment(student, subject, teacher).)
- Is a surrogate id column required for normalization? (No; normal forms are about dependencies. Surrogate keys are a practical choice because names change.)

### Q: What problems does an unnormalized table cause? Give concrete examples.
**Mode:** no-ai

Three anomalies. Update anomaly: Ravi's city is on every order line, so a
move needs every line changed; miss one and Ravi lives in two cities. Insert
anomaly: a new product cannot be recorded until someone orders it, because
order_id is part of the key. Delete anomaly: deleting Priya's only order also
deletes the only record of Priya. On top of that the table is bigger, and
reports disagree depending on which copy they read. I would show it with a
`GROUP BY customer_name HAVING count(DISTINCT customer_city) > 1` query.

**Follow-ups:**
- How do you fix the existing bad data before migrating? (Decide the true value per customer, update, then re-run the conflict query until it is empty.)
- Which constraints stop it coming back? (Primary keys, UNIQUE on natural keys, foreign keys, NOT NULL, CHECK.)

### Q: How would you migrate a live flat table into normalized tables?
**Mode:** no-ai

1. Profile and clean: find conflicting copies and decide the truth.
2. Create parent tables with keys and constraints, fill them with
   `INSERT ... SELECT DISTINCT`.
3. Create child tables and fill them by joining the flat table back to the
   parents on the natural value to get the new ids.
4. Verify: counts per table, sums of quantities and money, and the four
   tables joined back compared with the original using EXCEPT in both
   directions.
5. Index the foreign key columns.
6. For a live system: write to both (or keep a compatibility view with the
   old table's name), switch reads, then drop the old table, each step with a
   rollback plan.
All of the fill steps can run in one transaction so a failure leaves nothing half done.

**Follow-ups:**
- Why use a view with the old name? (Old code keeps working while you move it to the new tables.)
- What if the table has 500 million rows? (Batch the copy by key ranges, avoid one giant transaction, keep up with new writes using a trigger or change data capture.)

### Q: When is denormalization the right call?
**Mode:** no-ai

When reads dominate and the joins or aggregations are too expensive to repeat:
reporting tables or materialized views refreshed on a schedule, counters such
as `order_count` on a customer, a cached JSON document for a product page, or a
star schema in a data warehouse. The price is consistency work: copies can
disagree, so I decide which copy is the source of truth and how the others are
kept in sync (trigger, application code, refresh job, or change data capture),
and how stale they may be. I would denormalize only after measuring that the
normalized query is the bottleneck. Storing the price paid on an order line is
not denormalization at all; it is a different, historical fact.

**Follow-ups:**
- Trigger or application code to keep a counter in sync? (Trigger is atomic with the write but adds hidden cost and lock contention on hot rows; app code is visible but can be bypassed.)
- What is a materialized view and how is it refreshed? (A stored query result; REFRESH MATERIALIZED VIEW, CONCURRENTLY with a unique index.)

### Q: An AI assistant proposed this schema for a shop. Review it.
**Mode:** ai-pair

```sql
CREATE TABLE customers (
  name text PRIMARY KEY, city text, phone1 text, phone2 text, phone3 text,
  total_spent numeric
);
CREATE TABLE orders (
  id serial PRIMARY KEY, customer_name text, customer_city text,
  items text,            -- e.g. 'Pen x3, Notebook x2'
  ordered_on date
);
```
Problems:
1. `items` holds a list in one cell: breaks 1NF. You cannot join to
   products, sum quantities or enforce prices. Use `order_items(order_id,
   product_id, qty, unit_price)` with a composite primary key.
2. `phone1..phone3` is a repeating group; use `customer_phones(customer_id, phone)`.
3. `orders.customer_city` copies a customer fact (transitive dependency):
   update anomaly. Remove it.
4. `customer_name` as the key: names are not unique and change. Use a
   surrogate `id` (identity) and keep name as a normal column.
5. `orders.customer_name` has no foreign key, so orders can point at nobody.
6. `total_spent` is a denormalized cache with no plan to keep it in sync;
   compute it with a query or document the trigger that maintains it.
7. Missing NOT NULL on columns that must have values.

**Follow-ups:**
- Would you ever keep total_spent? (Yes, if a hot page needs it and it is kept in sync by a trigger or job; say so explicitly.)
- serial or identity? (Identity is the SQL-standard way and avoids sequence ownership surprises.)

### Q: After normalizing, the team says "everything is slower because of joins". How do you respond?
**Mode:** no-ai

First measure: `EXPLAIN ANALYZE` the slow queries. The usual cause is missing
indexes on foreign key columns (PostgreSQL does not create them), so joins on
`orders.customer_id` or `order_items.product_id` scan whole tables. Joins on
indexed keys of an OLTP schema are cheap. If a specific report is still too
heavy, add a targeted denormalization for that read path (a summary table or
materialized view) instead of un-normalizing the core tables, which would bring
back the anomalies for every write.

**Follow-ups:**
- How do you find foreign keys without an index? (Compare pg_constraint foreign keys with pg_index columns.)
- What does fan-out have to do with this? (Joining items to orders multiplies rows; aggregate at the right level first.)
