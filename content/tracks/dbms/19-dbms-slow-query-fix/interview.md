### Q: The orders API is slow. Walk me through how you would debug it in the database.
**Mode:** no-ai

First I scope it: which endpoint, since when, all users or some, did a deploy
or a data load happen. Then I measure instead of guessing. In PostgreSQL I
look at `pg_stat_statements` sorted by `total_exec_time` to see which query
shapes eat the time, and check `mean_exec_time` and `calls`. For the top
query I run `EXPLAIN (ANALYZE, BUFFERS)` with realistic parameters and read
it from the inside out: Seq Scan or index, `Rows Removed by Filter`, Sort
nodes, estimated rows versus actual rows, buffers read. Then I state one
hypothesis ("no index starts with customer_id, so it reads 1.5 million rows
and sorts them") and make the smallest change that tests it: one index, an
ANALYZE, or a query rewrite. I verify on the same query: same results, new
plan, new time, and I watch pg_stat_statements after the change. Finally I
think about the write cost of what I added and use `CREATE INDEX CONCURRENTLY`
in production.

**Follow-ups:**
- What if pg_stat_statements is not installed? (log_min_duration_statement, auto_explain, pg_stat_activity for what is running now.)
- What if the slow query is fast when you run it by hand? (Different parameters, cold cache, lock waits, a generic plan for a prepared statement, or load on the server.)

### Q: What does "estimate rows=7500, actual rows=5" in a plan tell you, and what do you do?
**Mode:** no-ai

The planner thought 7,500 rows would match, but only 5 did. Plans are
chosen from estimates, so a big gap means the plan was chosen for the wrong
situation: a nested loop chosen for "5 rows" that really gets 500,000, or a
primary-key walk chosen because "1 in 200 rows match" when only the last 300
do. 7,500 out of 1.5 million is exactly 0.5 percent, PostgreSQL's default
guess when there are no statistics. I check `pg_stat_user_tables.last_analyze`
and `last_autoanalyze`, and `reloptions` for `autovacuum_enabled=false`. The
fix is `ANALYZE` and making autovacuum handle the table again; for skewed
columns, a higher statistics target (`ALTER TABLE ... ALTER COLUMN ... SET STATISTICS 1000`);
for correlated columns, extended statistics (`CREATE STATISTICS`).

**Follow-ups:**
- When can ANALYZE alone make a query fast without any new index? (When the right index already exists and only the estimate was wrong, as with the pending queue.)
- Why might statistics go stale even with autovacuum on? (Huge bulk loads, or a table where new values like today's date are always outside the histogram.)

### Q: Why might an index not be used even though it exists?
**Mode:** no-ai

Common reasons: the WHERE applies a function or cast to the column
(`lower(email)`, `date(created_at)`, `id::text`), so the index on the bare
column does not match; the index columns are in the wrong order for the query
(an index on `(ordered_on, customer_id)` cannot jump to one customer); the
query matches a large share of the table, so a Seq Scan really is cheaper;
statistics are stale and the planner misjudges; a type mismatch between the
column and the parameter; `LIKE '%text'` with a leading wildcard; or `OR`
across different columns. I confirm with EXPLAIN, then fix with an
expression index, a better composite index, ANALYZE, or a rewrite.

**Follow-ups:**
- How do you index `WHERE email ILIKE 'ravi%'`? (An index on lower(email) with text_pattern_ops and query lower(email) LIKE 'ravi%', or pg_trgm.)
- Is forcing the index with enable_seqscan = off a fix? (No, it is a test tool; it hides the real cause and breaks other queries.)

### Q: An AI assistant suggested these fixes for our slow orders endpoint. Review them.
**Mode:** ai-pair

The AI said: "Your orders queries are slow. Run these:
`CREATE INDEX ON orders (customer_id); CREATE INDEX ON orders (ordered_on);
CREATE INDEX ON orders (status); CREATE INDEX ON orders (total);
CREATE INDEX ON customers (email);` Also set `enable_seqscan = off` in
postgresql.conf, and turn off autovacuum on orders because it slows down
inserts."

Review:
1. No measurement. It did not look at pg_stat_statements or a single plan,
   so it cannot know which query is slow or why.
2. Index spray: four single-column indexes on orders. `(customer_id)` and
   `(ordered_on)` separately do not give "customer's orders sorted by date";
   one `(customer_id, ordered_on)` does. `total` is probably never filtered.
   Every extra index slows every insert and uses disk.
3. `customers (email)` already exists and does not help `lower(email)`; it
   needs an expression index on `lower(email)`.
4. `enable_seqscan = off` globally forces bad plans for queries that really
   should scan, and hides stale statistics.
5. Turning off autovacuum is the cause of our pending-queue problem, not a
   fix: no ANALYZE means wrong estimates, and no VACUUM means bloat and,
   eventually, transaction ID wraparound danger.
6. Plain CREATE INDEX on a live big table blocks writes; use CONCURRENTLY.
My version: measure, then `(customer_id, ordered_on)`, `lower(email)`,
`ANALYZE` plus autovacuum back on, verified with EXPLAIN ANALYZE.

**Follow-ups:**
- How would you find which of the existing indexes are unused? (pg_stat_user_indexes.idx_scan over a few weeks, and check it does not back a constraint.)
- When is tuning autovacuum per table reasonable? (Lowering autovacuum_analyze_scale_factor on a huge, fast-changing table so it runs more often, not less.)

### Q: Your index fixed the read, but inserts got slower. Explain and decide.
**Mode:** no-ai

Every index is another structure that each INSERT must update, and each
UPDATE that changes an indexed column must update too; it also adds WAL
volume, replication traffic, vacuum work and memory pressure. Whether it is
worth it depends on the ratio: an endpoint read 2,000 times per second versus
a few hundred inserts per second is a clear win. I would measure insert
latency before and after, check index size with `\di+`, drop indexes that
are unused or covered by the new composite one (an index on `(customer_id)`
is redundant next to `(customer_id, ordered_on)`), and keep indexes narrow.

**Follow-ups:**
- Why is an index on (customer_id) redundant next to (customer_id, ordered_on)? (The composite index serves any query on its leading column.)
- What is a HOT update and how do indexes affect it? (An update that changes no indexed column can stay on the same page without touching indexes.)
