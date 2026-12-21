### Q: Here is a slow query's EXPLAIN ANALYZE. How do you read it and find the problem?
**Mode:** no-ai

```
 Aggregate  (actual time=190.002..190.004 rows=1 loops=1)
   ->  Nested Loop  (cost=0.42..3929.53 rows=1 width=0) (actual time=0.079..181.423 rows=199000 loops=1)
         ->  Seq Scan on shipments s  (cost=0.00..3925.09 rows=1 width=4) (actual rows=199000 loops=1)
               Filter: (status = 'delivered'::text)
         ->  Index Only Scan using orders_pkey on orders o  (actual rows=1 loops=199000)
```
I read bottom-up and compare estimated with actual rows. The lowest node,
the Seq Scan on shipments, expected 1 row and got 199,000: a 199,000x
misestimate. Because the planner believed one row, it chose a Nested Loop,
which then ran the inner index scan 199,000 times (loops=199000). The cause
is almost always stale statistics, for example after a bulk load with
autovacuum not yet run or disabled. Fix: `ANALYZE shipments`; the estimate
becomes about 199,000 and the planner switches to a Hash Join. Then I would
ask why the statistics were stale (autovacuum settings, bulk-load job not
running ANALYZE) so it does not come back.

**Follow-ups:**
- What if ANALYZE does not fix the estimate? (Correlated columns or skew: raise the column's statistics target, or CREATE STATISTICS for multi-column dependencies.)
- How do you see when a table was last analyzed? (pg_stat_user_tables: last_analyze, last_autoanalyze, n_mod_since_analyze.)

### Q: Explain nested loop, hash join and merge join. When does the planner pick each?
**Mode:** no-ai

Nested loop: for every outer row, run the inner side. Cheap when the outer
side is small and the inner side has an index on the join key; it is also the
only method for non-equality conditions. Hash join: build an in-memory hash
table on the smaller input's key, then stream the bigger input and probe it;
good for large unsorted inputs joined by equality, as long as the hash fits in
work_mem (otherwise it uses batches on disk). Merge join: both inputs sorted
on the key, often straight from indexes, then walked together like a zipper;
good when sorted input is cheap or the output must be sorted anyway. The
planner estimates the cost of each from row counts, so wrong row estimates
lead to the wrong method.

**Follow-ups:**
- Which method can start returning rows immediately? (Nested loop and merge join with presorted input; a hash join must build the hash first.)
- What does "Batches: 4" on a Hash node mean? (The hash table did not fit in work_mem and was split into batches written to disk.)

### Q: How do you find the queries that hurt a production PostgreSQL server the most?
**Mode:** no-ai

Enable `pg_stat_statements` (in `shared_preload_libraries`, then
`CREATE EXTENSION`). Sort by `total_exec_time` to find what consumes the most
server time overall, and also look at `mean_exec_time` for user-facing
latency and `shared_blks_read` / `temp_blks_written` for I/O and spills. For
the top entries, take a real parameter value and run
`EXPLAIN (ANALYZE, BUFFERS)` on a replica or in a transaction I roll back.
Fix one thing (index, ANALYZE, rewrite, work_mem for a role), then reset or
compare before and after numbers. `auto_explain` and `log_min_duration_statement`
help catch plans of slow queries as they happen.

**Follow-ups:**
- Why total time rather than slowest single query? (A fast query called millions of times can cost far more than one slow report.)
- What is a risk of running EXPLAIN ANALYZE in production? (It executes the statement: writes happen and a heavy query adds load.)

### Q: A report spills to disk ("external merge"). Would you raise work_mem globally?
**Mode:** no-ai

Not globally. `work_mem` is per sort or hash operation per session, so a
query with three sorts across 200 connections can use 600 x work_mem; setting
it to 256 MB globally can run the server out of memory. I would raise it only
where it is needed: `ALTER ROLE reporting SET work_mem = '128MB'`, or `SET`
inside the report's transaction. I would also check whether the sort is needed
at all: an index that returns rows in order, or a LIMIT with an index, can
remove the sort. `log_temp_files` shows how often and how big temp files are.

**Follow-ups:**
- Where else does work_mem matter? (Hash joins and hash aggregates; maintenance_work_mem covers CREATE INDEX and VACUUM.)
- How do you confirm the fix? (EXPLAIN (ANALYZE, BUFFERS): Sort Method quicksort and no temp read/written.)

### Q: An AI assistant explains this plan. Review its explanation.
**Mode:** ai-pair

Plan:
```
 Limit  (actual time=67.309..67.313 rows=10 loops=1)
   ->  Sort  (cost=22469.82..23719.82 rows=500000 width=74) (actual time=67.307..67.308 rows=10 loops=1)
         Sort Key: created_at
         Sort Method: top-N heapsort  Memory: 26kB
         ->  Seq Scan on orders  (actual time=0.006..32.147 rows=500000 loops=1)
```
The AI says: "The query is fast because it only reads 10 rows. The cost
22469 means it takes 22 seconds. The sort spilled to disk. Add more work_mem."

Review: three mistakes. It does not read 10 rows; the Seq Scan read all
500,000 rows and the Limit returned 10. Cost is in planner units, not seconds;
the real time is 67 ms. The sort did not spill: top-N heapsort kept only the
10 best rows in 26 kB of memory, so work_mem is irrelevant. The real
improvement is an index on `orders(created_at)`: then the plan becomes a Limit
over an Index Scan that reads 10 index entries and 10 rows, with no sort at
all. I would verify with EXPLAIN ANALYZE before and after.

**Follow-ups:**
- Would the index still help with ORDER BY created_at DESC? (Yes, B-trees can be scanned backwards.)
- When would the planner ignore the index for ORDER BY ... LIMIT 10 WHERE status = 'x'? (When it thinks matching rows are rare and scanning the index in order would read too many non-matching entries; check estimates.)

### Q: Why might the same query be fast in staging and slow in production?
**Mode:** no-ai

The plan depends on data size, statistics and settings, not just the SQL.
Staging may have 1,000 rows where production has 50 million, so a Seq Scan
that is instant in staging is slow in production. Statistics can differ
(production was just bulk-loaded and not analyzed). Settings can differ
(work_mem, random_page_cost, parallel workers). Data skew can differ (one
customer with 2 million orders). Cache state differs too: `shared hit` versus
`read` in BUFFERS. So I compare the EXPLAIN (ANALYZE, BUFFERS) output from
both environments, starting with estimated versus actual rows.

**Follow-ups:**
- How can one value make a prepared statement slow? (A generic plan chosen for average values performs badly for a skewed value; check plan_cache_mode.)
- How do you make staging closer? (Production-sized anonymized data, same settings, ANALYZE after loading.)
