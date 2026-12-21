---
id: dbms-slow-query-fix
title: Fix a slow query - the debugging method (break-fix)
track: dbms
level: 3
minutes: 50
prerequisites: [dbms-indexes, dbms-query-plans, dbms-postgres-admin]
skills: [pg-stat-statements, explain-analyze, reading-query-plans, expression-index, composite-index, planner-statistics, autovacuum, index-write-cost]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"The API is slow, the database is at 90 percent CPU, what do you do?" is one
of the most common backend and SRE interview rounds, and one of the most
common real incidents. People who guess ("add more RAM", "add an index on
every column", "restart Postgres") make it worse. People who follow a method
(measure, read the plan, form one hypothesis, make the smallest fix, verify,
think about the cost) fix it in minutes and can explain why it happened. In
this lesson you learn that method and then use it on a shop with 1.5 million
orders where three endpoint queries are slow for three different reasons.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A railway booking office has three counters, and
the queue is out of the door. The station master does not shout at random
clerks. First they read the **daily counter log** that records how long each
counter spent on each kind of request: counter 3 spent 4 hours today on
"find the oldest waiting ticket" requests. Then they **stand behind that
clerk and watch** one request from start to end: the clerk opens the big
register at page 1 and reads every line, one by one, to find the waiting
tickets, which are all on the last pages. Why? The clerk has an old note that
says "about 1 in 200 tickets is waiting, so you will find 50 soon if you start
at the front". Nobody has counted the register for months. The fix is to
**count again** (fresh statistics) so the clerk knows waiting tickets are rare
and uses the "waiting" tab at the back. At counter 1, the clerk is asked to
find a passenger by name in any letter case ("RAVI", "ravi"), but the
register's alphabetical tab is case-sensitive, so the clerk reads the whole
register; the fix is a tab sorted by lower-case name. At counter 2, a
passenger asks for their own last 20 bookings, newest first, and the clerk
reads all 1.5 million lines and then sorts; the fix is a tab sorted by
passenger and then by date.

- pg_stat_statements = the daily counter log (calls, total time, mean time per kind of query)
- EXPLAIN (ANALYZE) = standing behind the clerk and watching one request (the real steps, rows and time)
- plan node (Seq Scan, Index Scan, Sort, Limit) = one action of the clerk (read all, use a tab, sort, stop early)
- Seq Scan = reading the register from page 1 to the end
- Rows Removed by Filter = lines the clerk read and threw away (wasted work)
- index = a tab at the back of the register (jump straight to the right lines)
- expression index = a tab sorted by lower-case names (matches `lower(email)`)
- composite index = a tab sorted by passenger, then date (find one passenger, already in date order)
- statistics (ANALYZE) = counting the register to know how common each value is
- estimate (rows=7500) vs actual (rows=300) = the clerk's guess versus the real count
- autovacuum = the night shift that recounts and tidies the register by itself
- write cost = every new tab must also be updated each time a line is added

Ways to fix a slow query, and what each costs:

```
fix                         plain meaning                          cost / risk
add an index                a new tab to jump to rows              disk space, every INSERT/UPDATE gets slower
expression index            a tab on lower(email), date(ts), ...   only used when the query uses the same expression
composite index (a, b)      tab by a, then b inside                order matters: helps WHERE a, a+b; not WHERE b alone
ANALYZE                     recount the data for the planner       cheap; stale again if data changes and nobody reruns it
rewrite the query           ask the same question another way      needs an app change and a deploy
drop an unused index        remove a tab nobody reads              faster writes; check idx_scan = 0 first
more memory (work_mem)      bigger desk for sorting                per sort, per connection: can run out of RAM
```

🎬 **What the database does, step by step.** Endpoint 3 is
`SELECT id, customer_id, total FROM orders WHERE status = 'pending' ORDER BY id LIMIT 50`.
1,500,000 orders; ids 1-1,499,700 are delivered, shipped or cancelled; the
300 pending ones are the newest, ids 1,499,701-1,500,000. Watch both plans.

```
BEFORE (no statistics: planner guesses 0.5% pending = 7500 rows,
        "walk the primary key in id order, I will meet 50 pending soon")

step                                         state after it
-------------------------------------------  ------------------------------------------
open orders_pkey at the smallest id          cursor at id 1, found 0 of 50
round 1: id 1 status delivered               filter fails, removed = 1
round 2: id 2 status delivered               filter fails, removed = 2
round 3: id 3 status delivered               filter fails, removed = 3
... every id up to 1,499,700 the same        removed = 1,499,700, read 21,143 pages
round 1,499,701: id 1,499,701 pending        keep -> found 1 of 50
round 1,499,702: id 1,499,702 pending        keep -> found 2 of 50
... 
round 1,499,750: id 1,499,750 pending        keep -> found 50 of 50
LIMIT has 50 rows -> stop                    result: ids 1,499,701..1,499,750
                                             time: 281 ms

AFTER ANALYZE (planner knows pending is about 0.02% = 300 rows)

use orders_status_idx, key = 'pending'       jump to the first 'pending' index entry
round 1: entry -> id 1,499,701               fetched 1 row
round 2: entry -> id 1,499,702               fetched 2 rows
... 
round 300: entry -> id 1,500,000             fetched 300 rows
round 301: next entry is 'shipped' -> stop   300 rows in memory
top-N sort by id, keep the smallest 50       result: ids 1,499,701..1,499,750
                                             time: 0.1 ms, same 50 rows
```

What if you "fix" endpoint 3 by adding yet another index but never run
ANALYZE or switch autovacuum back on? The planner keeps guessing, the next
query on the same table misbehaves in another way, and you have paid for one
more index on every insert without fixing the cause.

## Learn

### 1. The method, in seven steps
1. **Measure where the time goes**: `pg_stat_statements`, sorted by total time.
2. **Get the real plan** of the top query: `EXPLAIN (ANALYZE, BUFFERS)`.
3. **Read the plan**: which node takes the time, Seq Scan or index,
   rows thrown away, estimated rows versus actual rows.
4. **Say one hypothesis out loud**: "the index is on email but the query
   filters on lower(email)".
5. **Make the smallest fix** that tests it: one index, one ANALYZE, one rewrite.
6. **Verify**: same results, new plan, new time, on the real query.
7. **Watch the cost**: index size, write speed, and whether old indexes are
   still used.
In an interview, say these steps before you type anything. The interviewer
scores the method as much as the fix.

### 2. Step 1: pg_stat_statements
`pg_stat_statements` is an extension that records every query **shape**:
constants are replaced by `$1`, `$2`, so 10,000 lookups for different emails
count as one line. It must be in `shared_preload_libraries` (it is in the
lab) and then `CREATE EXTENSION pg_stat_statements;`. Real output from the
lab after the API ran four times:
```
lab=# SELECT calls, round(mean_exec_time::numeric, 1) AS mean_ms,
             round(total_exec_time::numeric, 1) AS total_ms, rows, query
      FROM pg_stat_statements WHERE query LIKE 'SELECT id%' ORDER BY total_exec_time DESC;
 calls | mean_ms | total_ms | rows | query
-------+---------+----------+------+-----------------------------------------------------------------------
     4 |   234.7 |    938.8 |  200 | SELECT id, customer_id, total FROM orders WHERE status = $1 ORDER BY id LIMIT $2
     4 |    58.2 |    232.7 |    4 | SELECT id, name, city FROM customers WHERE lower(email) = lower($1)
     4 |    50.8 |    203.1 |   20 | SELECT id, ordered_on, status, total FROM orders WHERE customer_id = $1 ORDER BY ordered_on DESC LIMIT $2
```
Sort by **total** time first: a 2 ms query called a million times hurts
more than a 2 second report run once a day. `mean_exec_time` tells you how
slow one call is. `SELECT pg_stat_statements_reset();` starts a fresh count
before and after a fix.

### 3. Step 2 and 3: EXPLAIN ANALYZE and how to read it
`EXPLAIN` shows the plan the **planner** (the part of PostgreSQL that picks
how to run a query) chose, with its guesses. `EXPLAIN ANALYZE` really runs
the query and adds what actually happened. `BUFFERS` adds how many 8 kB pages
were read. Endpoint 2 before the fix:
```
 Limit  (cost=25941.68..25944.01 rows=20 width=60) (actual time=35.987..40.585 rows=5 loops=1)
   ->  Gather Merge  (cost=25941.68..26670.90 rows=6250 width=60) (actual time=35.922..40.517 rows=5 loops=1)
         Workers Planned: 2
         ->  Sort  (cost=24941.66..24949.47 rows=3125 width=60) (actual time=34.207..34.209 rows=2 loops=3)
               Sort Key: ordered_on DESC
               ->  Parallel Seq Scan on orders  (cost=0.00..24858.50 rows=3125 width=60) (actual time=17.468..34.130 rows=2 loops=3)
                     Filter: (customer_id = 1)
                     Rows Removed by Filter: 499998
 Execution Time: 40.898 ms
```
How to read it, in order:
1. Read **from the innermost line outwards**: the deepest node runs first and
   feeds its parent. Here: Seq Scan -> Sort -> Gather Merge -> Limit.
2. `cost=a..b` is the planner's guess in made-up units: a = cost before the
   first row, b = cost for all rows. Only compare costs within one plan.
3. `rows=3125` (inside cost) is the **estimate**; `actual ... rows=2` is the
   truth. `loops=3` means the node ran 3 times (2 workers + the leader), so
   multiply: about 1.5 million rows were read, 6 kept.
4. `Rows Removed by Filter: 499998` per loop is the waste.
5. `Execution Time` is the real time inside the server.
Conclusion: a full table read plus a sort to return 5 rows. Hypothesis: no
index starts with `customer_id`.

### 4. Fault 1: a function on the column hides the index
```
lab=# \d customers
...
Indexes:
    "customers_pkey" PRIMARY KEY, btree (id)
    "customers_email_idx" btree (email)
```
The query says `WHERE lower(email) = lower($1)`. The index is sorted by
`email` as typed (`Ravi.Kumar@Shop.Example`), not by `lower(email)`, so the
planner cannot use it: it would be like using a case-sensitive phone book to
find a name in any case. The plan is a Parallel Seq Scan over 300,000
customers. The fix is an **expression index**, an index on the result of the
expression:
```sql
CREATE INDEX customers_lower_email_idx ON customers (lower(email));
```
```
 Bitmap Heap Scan on customers  (cost=52.05..2765.34 rows=1500 width=26) (actual time=0.032..0.033 rows=1 loops=1)
   Recheck Cond: (lower(email) = 'ravi.kumar@shop.example'::text)
   ->  Bitmap Index Scan on customers_lower_email_idx  (cost=0.00..51.67 rows=1500 width=0) (actual time=0.023..0.023 rows=1 loops=1)
         Index Cond: (lower(email) = 'ravi.kumar@shop.example'::text)
 Execution Time: 0.053 ms
```
From 50 ms to 0.05 ms. The same trap appears with `WHERE date(created_at) = ...`,
`WHERE amount + 0 > 10` or comparing a column to a value of another type.

### 5. Fault 2: filter plus sort needs a composite index
Endpoint 2 filters on `customer_id` and sorts by `ordered_on`. One
**composite index** (an index on two columns, sorted by the first, then by
the second inside each first value) serves both:
```sql
CREATE INDEX orders_customer_ordered_idx ON orders (customer_id, ordered_on);
```
```
 Limit  (cost=0.43..66.58 rows=20 width=60) (actual time=0.024..0.038 rows=5 loops=1)
   ->  Index Scan Backward using orders_customer_ordered_idx on orders  (cost=0.43..24807.68 rows=7500 width=60) (actual time=0.022..0.035 rows=5 loops=1)
         Index Cond: (customer_id = 1)
 Execution Time: 0.050 ms
```
"Backward" means it walks the index from the newest date of customer 1
towards older ones, so the rows come out already sorted and the `LIMIT`
can stop early. No Sort node at all. Column order matters: `(ordered_on, customer_id)`
could not jump to customer 1. Three separate one-column indexes would cost
three times the writes and still not give the order for free.

Look again at the estimate: `rows=7500` but actually 5. That number is a
default guess, and it is the clue to fault 3.

### 6. Fault 3: no statistics, so the planner guesses
The planner decides between plans using **statistics**: for each column, how
many distinct values, the most common values and how often they appear.
`ANALYZE` collects them by reading a sample (30,000 rows here). **Autovacuum**
normally runs ANALYZE by itself when enough rows change. Check:
```
lab=# SELECT relname, n_live_tup, last_analyze, last_autoanalyze
      FROM pg_stat_user_tables WHERE relname = 'orders';
 relname | n_live_tup | last_analyze | last_autoanalyze
---------+------------+--------------+------------------
 orders  |    1500000 |              |
lab=# SELECT relname, reloptions FROM pg_class WHERE relname = 'orders';
 relname |         reloptions
---------+----------------------------
 orders  | {autovacuum_enabled=false}
```
Never analyzed, and someone switched autovacuum off for this table (a common
"quick fix" during a big data load that nobody undid). With no statistics,
PostgreSQL assumes an equality filter matches 0.5 percent of rows: 7,500 of
1.5 million. For `status = 'pending' ORDER BY id LIMIT 50` it then thinks:
"walking the primary key, 1 row in 200 matches, so I need about 10,000 rows
to find 50; cheap". In reality the pending rows are the last 300 ids:
```
 Limit  (cost=0.43..739.72 rows=50 width=28) (actual time=280.983..280.998 rows=50 loops=1)
   Buffers: shared read=21143 written=5
   ->  Index Scan using orders_pkey on orders  (cost=0.43..110894.43 rows=7500 width=28) (actual time=280.979..280.989 rows=50 loops=1)
         Filter: (status = 'pending'::text)
         Rows Removed by Filter: 1499700
 Execution Time: 281.016 ms
```
Note: this plan **uses an index** and is still terrible. "It uses an index"
is not the same as "it is fast". The fix:
```sql
ALTER TABLE orders RESET (autovacuum_enabled);   -- back to the default: on
ANALYZE orders;
```
```
 Limit  (cost=180.74..180.86 rows=50 width=18) (actual time=0.087..0.093 rows=50 loops=1)
   ->  Sort  (cost=180.74..181.86 rows=450 width=18) (actual time=0.086..0.088 rows=50 loops=1)
         Sort Key: id
         Sort Method: top-N heapsort  Memory: 28kB
         ->  Index Scan using orders_status_idx on orders  (cost=0.43..165.79 rows=450 width=18) (actual time=0.019..0.054 rows=300 loops=1)
               Index Cond: (status = 'pending'::text)
 Execution Time: 0.110 ms
```
Estimate 450, actual 300: close enough, and the plan is now right. The
estimate for endpoint 2 also became `rows=5`.

### 7. Step 6: verify
1. Same results: run each endpoint query before and after and compare, for
   example `psql -tAXc "<query>" | md5sum`. An index never changes results,
   but a query rewrite can.
2. Same query text: the app was not changed, so test the exact SQL it sends.
3. Real times: in the lab, `./orders-api.sh` went from
   `50 ms / 48 ms / 265 ms` to about `1 ms` each (most of that is starting psql).
4. Reset `pg_stat_statements` and watch the mean time for a while in
   production, not one lucky run.

### 8. Step 7: the write side
Every index is updated on every INSERT, on every DELETE (later, by vacuum),
and on UPDATEs that change an indexed column. In the lab, `\di+ orders*`
shows each of the two big B-tree indexes on orders at 32 MB. Rules of thumb:
1. Prefer one composite index over several single-column ones.
2. Find indexes nobody uses: `SELECT indexrelname, idx_scan FROM pg_stat_user_indexes ORDER BY idx_scan;`
   An index with `idx_scan = 0` for weeks (and not backing a constraint) is
   pure write cost. In this lab, `customers_email_idx` may be one.
3. On a live production table, build indexes with
   `CREATE INDEX CONCURRENTLY`: a plain `CREATE INDEX` blocks all writes to
   the table until it finishes, which on a big table is an outage.
4. Never fix a planner problem by turning off autovacuum or by setting
   `enable_seqscan = off` for everyone. Those hide the cause.

## Do it
Open the break-fix lab. The orders API is slow and you may not change its
SQL. Use pg_stat_statements to rank the three endpoint queries, EXPLAIN
ANALYZE each one, find the three causes, fix each with the smallest change,
and prove the results are the same and every query is now fast. The checker
also looks at the table's health, not only the times.

## Check yourself
Take the quiz: reading estimate versus actual rows, which index a query can
use, the order of columns in a composite index, why an index scan can still
be slow, and what ANALYZE and autovacuum do.

## Interview angle
Say the method before you touch anything: pg_stat_statements, EXPLAIN
(ANALYZE, BUFFERS), one hypothesis, smallest fix, verify, cost. Read the plan
out loud: "Seq Scan, 1.5 million rows removed by filter, estimate 7,500
versus actual 5". Know the three classics in this lab (function on an indexed
column, missing composite index for filter plus sort, stale statistics), and
mention `CREATE INDEX CONCURRENTLY` and the write cost of every index.
Strong candidates also explain why a plan that uses an index can still be
the slow one.
