### Q: You must fix wrong prices for about 200 products on the production database. How do you run the UPDATE safely?
**Mode:** no-ai

First I make sure a recent backup exists and I know how to restore it. Then I
write the WHERE clause as a SELECT and check the row count and a sample of
rows: it should say about 200. I open a transaction with `BEGIN`, run the
UPDATE with exactly the same WHERE, and compare psql's `UPDATE n` with the
count I expected. I SELECT a few rows to look at the new values, then
`COMMIT`, or `ROLLBACK` if anything is off. I keep the transaction short,
because the updated rows stay locked until I commit and other sessions that
want to change them will wait. For big changes I would do it in batches
(`WHERE id BETWEEN ...`) and save the old values first
(`CREATE TABLE price_backup AS SELECT id, price FROM products WHERE ...`),
so I can put them back without a full restore.

**Follow-ups:**
- Why is an open transaction with an UPDATE dangerous if you go for lunch? (Row locks block other writers; long transactions also stop VACUUM from cleaning old row versions.)
- How do you run the same fix on 50 million rows? (Batches of a few thousand rows, each its own transaction, so locks and WAL stay small.)

### Q: What is the difference between DELETE, TRUNCATE and DROP?
**Mode:** no-ai

`DELETE` is DML: it removes rows that match a WHERE (or all rows), one by one.
It fires row triggers, respects foreign keys row by row, and leaves dead row
versions that VACUUM must clean, so deleting millions of rows is slow and
bloats the table until vacuumed. `TRUNCATE` removes all rows at once by giving
the table new empty storage; it has no WHERE, is very fast, resets nothing
else about the table's definition, and refuses if another table references it
(unless `CASCADE`, which empties those too). `DROP TABLE` removes the table
itself: columns, indexes, constraints and data. In PostgreSQL all three are
transactional, so inside `BEGIN` you can still `ROLLBACK`. TRUNCATE takes a
strong lock (ACCESS EXCLUSIVE), so it blocks even readers while it runs.

**Follow-ups:**
- Does TRUNCATE reset an identity column? (Only with TRUNCATE ... RESTART IDENTITY.)
- Which one would you use to clear a staging table before each nightly load? (TRUNCATE.)

### Q: How do you insert a row, or update it if it already exists, in one statement?
**Mode:** no-ai

PostgreSQL's upsert: `INSERT ... ON CONFLICT (key) DO UPDATE SET ...`. It needs
a unique constraint or primary key on the conflict column. Inside the
`DO UPDATE`, the table name refers to the existing row and `EXCLUDED` to the
row you tried to insert:
```sql
INSERT INTO stock (product_id, qty) VALUES (1, 50)
ON CONFLICT (product_id) DO UPDATE SET qty = stock.qty + EXCLUDED.qty;
```
`ON CONFLICT DO NOTHING` skips duplicates instead. Doing it in application code
as "SELECT, and if not found INSERT, else UPDATE" has a race: two sessions can
both see "not found" and both insert, so one fails with a duplicate key error.
`ON CONFLICT` handles that case atomically. One statement cannot touch the same
key twice ("cannot affect row a second time"), so de-duplicate the source first.
PostgreSQL 15+ also has the SQL standard `MERGE` for more complex
insert/update/delete logic.

**Follow-ups:**
- How do you update only when the new value is newer? (`DO UPDATE SET ... WHERE stock.updated_at < EXCLUDED.updated_at`.)
- How do you know whether a row was inserted or updated? (`RETURNING (xmax = 0) AS inserted` is a common PostgreSQL trick.)

### Q: An AI assistant wrote this to remove customers who closed their accounts. Review it.
**Mode:** ai-pair

```sql
DELETE FROM customers WHERE closed = true OR closed_at < now() - interval '1 year' AND id NOT IN (SELECT customer_id FROM orders);
```
Three problems. First, precedence: `AND` binds tighter than `OR`, so this
reads `closed = true OR (closed_at < ... AND id NOT IN (...))`. Every closed
customer is deleted, even ones with orders, which either fails on the foreign
key or, with `ON DELETE CASCADE`, silently deletes their orders too. Use
parentheses. Second, `NOT IN (SELECT customer_id FROM orders)`: if any order
has a NULL customer_id (guest orders), `NOT IN` is never true and the second
branch deletes nothing; use `NOT EXISTS`. Third, it is a hard delete of
customer data with no preview: I would first run it as a SELECT, wrap it in
`BEGIN`, check the count, and ask whether a soft delete (`deleted_at`) is what
the business really wants, since order history usually has to be kept.
```sql
BEGIN;
DELETE FROM customers c
WHERE (c.closed OR c.closed_at < now() - interval '1 year')
  AND NOT EXISTS (SELECT 1 FROM orders o WHERE o.customer_id = c.id);
-- check DELETE n, then COMMIT or ROLLBACK
```

**Follow-ups:**
- What does ON DELETE CASCADE do and when is it a good idea? (Deletes children with the parent; fine for owned data like order_items of an order, dangerous across business entities.)
- How do you keep deleted data recoverable? (Soft delete, an archive table filled with DELETE ... RETURNING, or backups with point-in-time recovery.)

### Q: When would you use a soft delete instead of DELETE, and what does it cost?
**Mode:** no-ai

Soft delete means adding `deleted_at timestamptz` and setting it instead of
removing the row. Use it when history matters (old orders must still show the
customer), when foreign keys point at the row, when users may want to undo,
or when audits need to see what existed. The costs: every query must add
`WHERE deleted_at IS NULL` (forgetting it shows "deleted" data), unique
constraints need care (a new signup with the same email as a soft-deleted
user collides; use a partial unique index `WHERE deleted_at IS NULL`), the
table keeps growing, and privacy laws may require really erasing personal
data. A view or a row-level security policy hides deleted rows in one place.

**Follow-ups:**
- How do you make email unique only among active users? (`CREATE UNIQUE INDEX ON users (email) WHERE deleted_at IS NULL`.)
- How would you purge soft-deleted rows after 90 days? (A scheduled batch DELETE with a WHERE on deleted_at.)

### Q: What does UPDATE ... FROM do, and what can go wrong with it?
**Mode:** no-ai

It updates rows of one table using values from another, joined by the WHERE:
```sql
UPDATE products p SET price = pl.new_price
FROM price_list pl WHERE pl.product_id = p.id;
```
Only target rows with a partner change. What goes wrong: if the source has
two rows for the same target (two prices for product 2), PostgreSQL updates
the row once using one of them, chosen unpredictably, and reports no error.
Forgetting the join condition in the WHERE makes every product match every
price-list row, so every product gets some arbitrary price. I check the source
is unique on the join key first (`GROUP BY product_id HAVING count(*) > 1`)
and compare the `UPDATE n` count with the number of rows I expected.

**Follow-ups:**
- How do you write the same thing in standard SQL? (A correlated subquery in SET plus WHERE EXISTS, or MERGE.)
- How is DELETE ... USING related? (Same idea for deletes: USING lists the other tables, WHERE joins them.)
