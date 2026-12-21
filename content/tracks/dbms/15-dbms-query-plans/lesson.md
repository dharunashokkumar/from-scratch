---
id: dbms-query-plans
title: Query plans - reading EXPLAIN like a map
track: dbms
level: 2
minutes: 50
prerequisites: [dbms-joins, dbms-aggregation, dbms-indexes]
skills: [explain, explain-analyze, plan-reading, join-algorithms, planner-statistics, work-mem, pg-stat-statements]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
SQL says **what** you want, never **how** to get it. A part of PostgreSQL
called the **planner** (or optimizer) decides the how: which index, which join
method, in which order. When a query is slow, guessing ("add an index
somewhere") wastes hours. `EXPLAIN` shows the planner's decision, and
`EXPLAIN ANALYZE` shows what really happened, step by step, with row counts
and times. Reading plans is the core skill behind every "this endpoint got
slow" ticket, and interviews for backend, SRE and DBA roles almost always
hand you a plan and ask what is wrong with it.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A school canteen serves lunch. Before lunch the
canteen manager looks at the **attendance register** ("about 500 students
today") and writes a **work plan** on the board: "Team A cuts vegetables,
team B cooks rice, then both go to the serving counter." The plan is a tree:
the counter waits for rice and vegetables, which wait for the raw materials.
After lunch the manager writes the **real numbers** next to each line:
"planned 500, actually came 1,200, rice ran out, cooked a second batch on the
gas outside". If the register was old (last term's numbers), the plan was
wrong from the start.

- planner = the canteen manager who writes the plan
- query plan = the work plan on the board, a tree of steps
- node = one line of the plan ("Seq Scan on orders", "Hash Join")
- `EXPLAIN` = read the plan without cooking (the query is NOT run)
- `EXPLAIN ANALYZE` = cook for real and write actual numbers next to the plan (the query IS run)
- `BUFFERS` = also write how many bags of rice came from the store room (pages from memory or disk)
- cost = the manager's effort estimate, in made-up units (only good for comparing plans)
- estimated rows = "planned 500"; actual rows = "1,200 came"
- statistics = the attendance register the planner reads (`ANALYZE` refreshes it)
- `work_mem` = the space on the kitchen counter; too little and pots go on the floor (temp files on disk)
- `pg_stat_statements` = the canteen's monthly logbook: which dish took the most total time

Ways to ask, and the node names you will meet:

```
EXPLAIN q                    plan + estimates only       safe, instant, query not run
EXPLAIN ANALYZE q            runs q, adds actual rows,   an UPDATE/DELETE really happens:
                             time, loops                 wrap it in BEGIN ... ROLLBACK
EXPLAIN (ANALYZE, BUFFERS)   + pages hit (in memory)     shows where the I/O goes
                             and read (from disk)

Seq Scan          read every page                  Index Scan        tree walk + table visit
Index Only Scan   answer from the index alone      Bitmap Heap Scan  collect pages, read each once
Nested Loop       for each outer row, look up inner (small outer side, indexed inner side)
Hash Join         build a hash table of the smaller side, stream the bigger past it
Merge Join        both sides sorted on the key, walk them together like a zipper
Sort              order rows (quicksort in memory, external merge on disk, top-N heapsort)
HashAggregate     GROUP BY with a hash table       Limit             stop after N rows
```

🎬 **What the database does, step by step.** Tiny tables so every row shows:
customers = 1 Ravi Chennai, 2 Anu Madurai, 3 Kumar Chennai; orders =
101 -> 1, 102 -> 2, 103 -> 1, 104 -> 3, 105 -> 2. The query counts orders per city.

```
SELECT c.city, count(*) FROM customers c JOIN orders o ON o.customer_id = c.id
GROUP BY c.city;

plan (read from the deepest line up):
 HashAggregate  (Group Key: c.city)              4. group what arrives
   ->  Hash Join  (Hash Cond: o.customer_id = c.id)  3. match each order
         ->  Seq Scan on orders o                    2. stream the big side
         ->  Hash                                    1b. hash table in memory
               ->  Seq Scan on customers c           1a. read the small side

step                                    state after it
--------------------------------------  ------------------------------------------
BUILD: Seq Scan customers, row 1        hash table {1: Chennai}
  row 2 (Anu)                           {1: Chennai, 2: Madurai}
  row 3 (Kumar)                         {1: Chennai, 2: Madurai, 3: Chennai}
  no more customers                     Hash node done: 3 entries in work_mem
PROBE: Seq Scan orders, row 101 (c 1)   lookup 1 -> Chennai   groups: Chennai 1
  row 102 (c 2)                         lookup 2 -> Madurai   Chennai 1, Madurai 1
  row 103 (c 1)                         lookup 1 -> Chennai   Chennai 2, Madurai 1
  row 104 (c 3)                         lookup 3 -> Chennai   Chennai 3, Madurai 1
  row 105 (c 2)                         lookup 2 -> Madurai   Chennai 3, Madurai 2
  no more orders -> stop                HashAggregate emits 2 rows: Chennai 3, Madurai 2
EXPLAIN ANALYZE writes next to nodes    customers actual rows=3, orders rows=5,
                                        Hash Join rows=5, HashAggregate rows=2

The lab's stale-statistics trap (real numbers):
statistics say shipments has 1,000      planner: "status = 'delivered' -> rows=1"
rows, all 'new'                         picks Nested Loop: 1 index lookup planned
reality: 200,000 rows, 199,000          Nested Loop ran loops=199000 index lookups
delivered                               (estimate 1, actual 199,000)
ANALYZE shipments                       estimate rows=198947, planner picks Hash Join
```

What if you skip `ANALYZE` after loading 199,000 new rows into a table with
autovacuum turned off? The planner keeps believing the old register, plans
for 1 row, and runs one index lookup per row 199,000 times; on a big table
that is not in memory, this is how a query goes from seconds to hours.

## Learn

### 1. EXPLAIN, EXPLAIN ANALYZE, BUFFERS
The lab data: 50,000 customers, 500,000 orders. (The lab turns parallel query
off, `max_parallel_workers_per_gather = 0`, so plans stay short. On a real
server you will also see `Gather` and `Parallel Seq Scan`.)
```
EXPLAIN SELECT count(*) FROM orders WHERE customer_id = 4711;

 Aggregate  (cost=12915.02..12915.03 rows=1 width=8)
   ->  Seq Scan on orders  (cost=0.00..12915.00 rows=10 width=0)
         Filter: (customer_id = 4711)
```
Plain `EXPLAIN` only plans; nothing runs. Add `ANALYZE` to run it and
`BUFFERS` to count pages:
```
EXPLAIN (ANALYZE, BUFFERS) SELECT count(*) FROM orders WHERE customer_id = 4711;

 Aggregate  (cost=12915.02..12915.03 rows=1 width=8) (actual time=31.533..31.534 rows=1 loops=1)
   Buffers: shared hit=6665
   ->  Seq Scan on orders  (cost=0.00..12915.00 rows=10 width=0) (actual time=1.467..31.514 rows=10 loops=1)
         Filter: (customer_id = 4711)
         Rows Removed by Filter: 499990
         Buffers: shared hit=6665
 Planning Time: 0.087 ms
 Execution Time: 31.562 ms
```
1. `shared hit=6665`: 6,665 pages (8 KB each) found in PostgreSQL's memory
   cache. `read=` would count pages fetched from the operating system or disk.
2. `Rows Removed by Filter: 499990`: it looked at 500,000 rows to keep 10.
   That ratio is the clearest sign a better access path is missing.
3. **Warning:** `EXPLAIN ANALYZE DELETE ...` really deletes. Wrap it:
   `BEGIN; EXPLAIN ANALYZE DELETE ...; ROLLBACK;`

### 2. Reading the tree
1. Each `->` is a **node**; the indentation shows its parent.
2. Children run first and feed rows up to their parent. So read from the
   **deepest, innermost line up**, and among siblings, top to bottom.
3. A Hash Join has two children: the first is the **probe** side (streamed),
   the second, under `Hash`, is the **build** side (loaded into memory).
4. The top node produces the final result.

### 3. What the numbers mean
`(cost=0.00..12915.00 rows=10 width=0)`:
1. **startup cost** (0.00): effort before the first row can come out. A Sort
   has a high startup cost: it must read everything first.
2. **total cost** (12915.00): effort to return all rows. Units are arbitrary:
   reading one page in order costs 1 (`seq_page_cost`), checking one row 0.01
   (`cpu_tuple_cost`), one operator 0.0025. Here: 6,665 pages + 500,000 x 0.01
   + 500,000 x 0.0025 = 12,915. Costs only compare plans of the same query.
3. **rows**: estimated rows this node returns. **width**: average bytes per row.
4. With ANALYZE: `actual time=first..last` in milliseconds, real `rows`, and
   `loops`, how many times the node ran. The real total is rows x loops and
   time x loops: an inner node with `rows=1 loops=199000` returned 199,000 rows.

### 4. Estimated versus actual rows
The planner picks every method from its row estimates. When estimate and
actual differ by 10x or more, the plan was built for a different query than
the one that ran. Find the **lowest** node where they first disagree: that is
the root cause, and everything above it inherits the error.

### 5. Scan nodes
1. **Seq Scan**: every page. Right for big shares of a table or tiny tables.
2. **Index Scan**: tree walk, then the table page for each match. Few rows.
3. **Index Only Scan**: all needed columns are in the index; `Heap Fetches`
   counts the table visits it still needed (lesson 10).
4. **Bitmap Index Scan + Bitmap Heap Scan**: collect matching pages first,
   then read each once in page order. A medium number of rows, or combining
   two indexes with AND/OR.

### 6. Join nodes, and when each is picked
1. **Nested Loop**: for each row of the outer (first) child, run the inner
   child. Great when the outer side is small and the inner side has an index:
```
 Nested Loop  (cost=4.79..51.87 rows=10 width=19)
   ->  Index Scan using customers_pkey on customers c  (cost=0.29..8.31 rows=1 width=14)
         Index Cond: (id = 4711)
   ->  Bitmap Heap Scan on orders o  (cost=4.50..43.46 rows=10 width=13)
         Recheck Cond: (customer_id = 4711)
         ->  Bitmap Index Scan on orders_customer_id_idx  (cost=0.00..4.50 rows=10 width=0)
```
   It is the only method for non-equality joins (`a.start < b.end`).
2. **Hash Join**: build a hash table from the smaller input, probe it with
   each row of the bigger one. Large inputs, equality condition, no useful order.
   EXPLAIN ANALYZE shows `Buckets: 65536  Batches: 1  Memory Usage: 2700kB`;
   `Batches` above 1 means the hash did not fit in work_mem and spilled.
3. **Merge Join**: both inputs sorted on the key (often straight from two
   indexes), walked together:
```
 Merge Join  (cost=1.26..3346.25 rows=50000 width=8)
   Merge Cond: (c.id = o.id)
   ->  Index Only Scan using customers_pkey on customers c
   ->  Index Only Scan using orders_pkey on orders o
```

### 7. Sort, HashAggregate, Limit
1. **Sort** shows its method with ANALYZE: `quicksort  Memory: 27914kB`
   (fit in memory), `external merge  Disk: 11264kB` (spilled to temp files),
   or `top-N heapsort` when a Limit only needs the first few rows:
```
 Limit  (actual time=67.309..67.313 rows=10 loops=1)
   ->  Sort  (actual time=67.307..67.308 rows=10 loops=1)
         Sort Key: created_at
         Sort Method: top-N heapsort  Memory: 26kB
```
2. **HashAggregate** does GROUP BY with a hash table; **GroupAggregate** does
   it on input that is already sorted.
3. **Limit** stops pulling rows from its child once it has enough. With an
   index on `created_at`, `ORDER BY created_at LIMIT 10` reads 10 index
   entries instead of sorting 500,000 rows.

### 8. Statistics and ANALYZE
The planner estimates from **statistics** stored per column: the most common
values and their frequencies, a histogram, the number of distinct values, and
the table's row and page counts (see `pg_stats` and `pg_class.reltuples`).
`ANALYZE table` samples the table and refreshes them. Autovacuum runs ANALYZE
automatically after enough changes, but not instantly, and not at all when it
is disabled for the table. Right after a bulk load or a big delete, run
`ANALYZE` yourself. In the lab, `shipments` was analyzed with 1,000 'new' rows,
then 199,000 'delivered' rows arrived:
```
EXPLAIN SELECT * FROM shipments WHERE status = 'delivered';
 Seq Scan on shipments  (cost=0.00..3925.09 rows=1 width=16)       -- before ANALYZE
 Seq Scan on shipments  (cost=0.00..3773.00 rows=198947 width=21)  -- after ANALYZE
```

### 9. work_mem and sorts that spill to disk
`work_mem` (default 4MB) is the memory **each** sort or hash operation may use
before it writes temp files. The lab's 500,000-row sort needs about 28 MB:
```
 Sort Method: external merge  Disk: 11264kB
 Buffers: shared hit=6668, temp read=1408 written=1414
```
`temp read/written` are pages of temp files. After `SET work_mem = '64MB'` the
same sort says `Sort Method: quicksort  Memory: 27914kB` and no temp pages.
Three things to know:
1. `SET` lasts for your session only. `ALTER DATABASE lab SET work_mem = '64MB'`
   or `ALTER ROLE ... SET` applies to every new session there.
2. It is per operation, per session: 100 connections x 3 sorts x 64 MB can
   need 19 GB. Raise it for a reporting role, not blindly for everyone.
3. Spilling is not always slower when temp files stay in the OS cache (it was
   not in the lab), but on a busy server with real disk I/O, temp files are a
   classic cause of slow queries. `log_temp_files = 0` logs every one.

### 10. pg_stat_statements: find the worst queries first
Before reading any plan, find **which** query to read. The
`pg_stat_statements` extension records every query shape, with constants
replaced by `$1`:
```sql
SELECT query, calls, round(total_exec_time::numeric, 1) AS total_ms,
       round(mean_exec_time::numeric, 2) AS mean_ms
FROM pg_stat_statements ORDER BY total_exec_time DESC LIMIT 3;

                       query                        | calls | total_ms | mean_ms
----------------------------------------------------+-------+----------+---------
 SELECT count(*) FROM orders WHERE customer_id = $1 |    30 |    602.3 |   20.08
 SELECT name, city FROM customers WHERE id = $1     |   200 |      0.8 |    0.00
 SELECT id, total FROM orders WHERE id = $1         |    50 |      0.2 |    0.00
```
Sort by **total** time: a 20 ms query called a million times hurts more than
one 5-second report. Then EXPLAIN (ANALYZE, BUFFERS) the top one, fix it, and
watch its `mean_exec_time` and `min_exec_time` drop. After
`CREATE INDEX orders_customer_id_idx ON orders (customer_id);` the same query
became an Index Only Scan with `Execution Time: 0.050 ms`.

## Do it
Open the lab: 50,000 customers, 500,000 orders and a shipments table with
stale statistics, plus a recorded workload in `pg_stat_statements`. You will
find the worst query, read a plan tree bottom-up, fix a misestimate with
ANALYZE and watch the join method change, make a sort fit in memory for every
session, add an index that changes two plans, and prove the fix in
`pg_stat_statements`.

## Check yourself
Take the quiz: reading order of a plan, what `loops` multiplies, which join
method fits which case, what "external merge" means, and why sorting by total
time finds the real culprit.

## Interview angle
Expect a printed plan and "why is this slow?": find the node with the most
time or rows removed, compare estimated and actual rows, and name the fix
(index, ANALYZE, rewrite, more work_mem). Be ready to explain the three join
algorithms and when each wins, why EXPLAIN ANALYZE on a DELETE is dangerous,
and how you would find the worst queries on a production server
(pg_stat_statements by total time, then plans, then measure again).
