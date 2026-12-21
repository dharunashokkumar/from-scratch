### Q: How does a B-tree index find a row? Walk me through a lookup.
**Mode:** no-ai

A B-tree is a balanced tree of fixed-size pages (8 KB in PostgreSQL). Leaf
pages hold the indexed keys in sorted order, each with a pointer to the row in
the table (the ctid: page and item number). Inner pages hold one separator key
per child page, and there is one root page. To find id 4711 the database reads
the root, picks the child whose range contains 4711, repeats on the inner
level, binary-searches the leaf, and then reads the one table page the ctid
points to. Each page holds hundreds of entries, so a million rows is only 3
levels and a billion about 4-5: a lookup costs a handful of page reads
instead of reading the whole table. Leaf pages are linked to their neighbours,
so a range scan finds the first key with the tree walk and then reads leaves
left to right until the first key past the range.

**Follow-ups:**
- Why is it called balanced and why does that matter? (Every root-to-leaf path has the same length, so every lookup costs about the same.)
- What happens to the tree on an insert into a full leaf? (The page splits into two and a new separator goes into the parent; rarely the root splits and the tree grows one level.)

### Q: A query has WHERE customer_id = ? AND created_at > ? ORDER BY created_at. What index do you create?
**Mode:** no-ai

One composite index `(customer_id, created_at)`. Inside each customer_id the
entries are sorted by created_at, so the database jumps to the first entry
for that customer at the start of the date range and reads forward: both
conditions become the Index Cond and no Sort is needed. The column tested
with equality goes first; the range or sort column second. The reverse order
`(created_at, customer_id)` would scan all recent orders of all customers.
If the query only selects a few columns, adding them with `INCLUDE` can turn
it into an Index Only Scan. I would confirm with `EXPLAIN ANALYZE` and then
drop any now-redundant single-column index on customer_id.

**Follow-ups:**
- Does this index help WHERE created_at > ? alone? (No, leftmost-prefix rule; it would need its own index.)
- What does the index cost? (Slower writes, disk space, more to vacuum; worth it only for a query that runs often.)

### Q: Name reasons why PostgreSQL might not use an index that exists.
**Mode:** no-ai

1. A function or cast on the column (`lower(email)`, `created_at::date`,
   `int_col = 4711.0`), so the expression does not match the sorted key.
   Fix: make it sargable or build an expression index.
2. `LIKE '%text'` with a leading wildcard; needs a trigram GIN index.
3. Low selectivity: the condition keeps a large share of rows, and a Seq Scan
   is genuinely cheaper.
4. A tiny table, where one or two pages are faster to read in full.
5. Wrong statistics (never analyzed, or stale after a bulk load), so the
   planner thinks the condition keeps more rows than it does.
6. The query does not use the leftmost column of a composite index.
I check with `EXPLAIN (ANALYZE, BUFFERS)` and compare estimated and actual rows.

**Follow-ups:**
- How could you test whether the index would be faster at all? (In a session, SET enable_seqscan = off and compare EXPLAIN ANALYZE times; never leave it set.)
- How do you find indexes that are never used? (pg_stat_user_indexes where idx_scan = 0, after a representative period.)

### Q: What is an index-only scan and when does it not work as well as expected?
**Mode:** no-ai

If every column the query reads is stored in the index (as key columns or
`INCLUDE` columns), PostgreSQL can answer from the index alone without
visiting the table. But because of MVCC, an index entry may point to a row
version you are not allowed to see, and the index does not store visibility.
PostgreSQL consults the visibility map: pages marked all-visible can be
skipped; others still need a heap fetch. `EXPLAIN ANALYZE` shows this as
"Heap Fetches". On a table with heavy recent updates and no recent VACUUM, an
index-only scan can fetch almost every page and lose its advantage.

**Follow-ups:**
- What sets the all-visible bit? (VACUUM, including autovacuum.)
- Why not INCLUDE every column? (The index becomes as big as the table and every update has to maintain it.)

### Q: An AI assistant suggests these indexes for the orders table. Review them.
**Mode:** ai-pair

```sql
CREATE INDEX ON orders (status);
CREATE INDEX ON orders (created_at, customer_id);
CREATE INDEX ON orders (customer_id);
CREATE INDEX ON orders (customer_id, created_at);
CREATE INDEX ON orders (lower(note));
-- "and use WHERE date(created_at) = '2026-11-15' for the daily report"
```
Problems I see:
1. `(status)`: 98% of rows are 'delivered', so it only helps rare values. A
   partial index such as `(created_at) WHERE status = 'pending'` serves the
   real query and is tiny.
2. `(created_at, customer_id)` and `(customer_id, created_at)` are not the
   same; the second serves `customer_id = ? AND created_at > ?`, the first
   does not. Keep only those that match real queries.
3. `(customer_id)` is redundant next to `(customer_id, created_at)` (leftmost
   prefix), but it still costs on every insert.
4. `lower(note)`: is there any query that filters on it? Indexes nobody uses
   are pure write cost.
5. The report advice defeats the index: `date(created_at) = ...` is a function
   on the column. Use `created_at >= '2026-11-15' AND created_at < '2026-11-16'`.
I would ask for the real query list (pg_stat_statements), add indexes one by
one, and prove each with `EXPLAIN ANALYZE`.

**Follow-ups:**
- How do you measure the write cost? (Benchmark inserts before and after; watch insert latency and WAL volume.)
- How would you create an index on a busy production table without blocking writes? (CREATE INDEX CONCURRENTLY.)

### Q: When would you choose a GIN, GiST or BRIN index over a B-tree?
**Mode:** no-ai

A B-tree covers equality, ranges and sorting on scalar values, which is most
cases. GIN indexes values that contain many parts: JSONB keys
(`data @> '{"city":"Chennai"}'`), arrays, full-text search, and trigram
search for `LIKE '%text%'`. GiST handles geometric and range types and
nearest-neighbour searches ("closest shop to this point", overlapping
bookings). BRIN stores only min/max per block range, so it is tiny and fits
huge append-only tables where the value follows the physical order, such as
event timestamps in a log table. Hash indexes only do equality and are
rarely worth it over a B-tree.

**Follow-ups:**
- Why does BRIN fail on a table that is updated randomly? (Each block range then covers a wide min-max, so it cannot skip anything.)
- What does GIN cost? (Slow updates; it uses a pending list and fastupdate to batch them.)
