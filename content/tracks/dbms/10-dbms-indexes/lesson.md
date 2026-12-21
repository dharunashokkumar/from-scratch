---
id: dbms-indexes
title: Indexes - finding rows without reading the whole table
track: dbms
level: 1
minutes: 45
prerequisites: [dbms-select-basics, dbms-joins]
skills: [btree-index, composite-index, index-only-scan, expression-index, partial-index, unique-index, explain-basics]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A query that takes 0.1 ms on your laptop with 50 rows can take 2 seconds in
production with 50 million rows, and the only difference is whether the
database had an **index** to jump straight to the rows. "The site is slow" is
very often "a query is reading the whole table". Indexes are the first tool
you reach for, and also a trap: every index makes writes slower and takes disk
space, and many indexes are silently never used. Interviewers ask about
indexes in almost every backend and DevOps round: how a B-tree works, why a
query is not using an index, and how a two-column index is ordered.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A big library has one million books on shelves, in
the order they arrived (not sorted). You want the book with number 4711.
Without help you walk every shelf and look at every book: that is a **full
table scan**. So the library keeps a **card catalogue**: a cabinet of small
cards sorted by book number, each card saying "book 4711 is on shelf 56,
slot 57". The cabinet has a **signboard** on top ("drawers 1-104310 on the
left, 104311-208620 next..."), each drawer has **tabs** inside
("4393-4758 behind this tab"), and behind the tab are the **cards** in order.
You read the signboard, open one drawer, flip to one tab, find the card, walk
to one shelf. Four looks instead of one million.

- table (heap) = the shelves, books in arrival order (rows in no particular order)
- page = one shelf of 8 KB; PostgreSQL always reads a whole shelf at a time
- full table scan (Seq Scan) = walking every shelf and looking at every book
- index = the card catalogue: a separate, sorted copy of one column plus a pointer
- B-tree = the cabinet's layout: signboard (root page), drawer tabs (inner pages), cards (leaf pages)
- key = the number written on the card (the indexed column value, e.g. id 4711)
- ctid = the "shelf 56, slot 57" written on the card (where the row really lives)
- leaf pages linked = each tab section says "next section is in the next drawer", so you can keep reading in order
- index-only scan = the card itself already has the answer, so you never walk to the shelf
- write cost = every new book needs a new card in every catalogue, in the right sorted place

Kinds of lookup and index, and what they cost:

```
Seq Scan            read every page of the table           fine for small tables or "most rows"
Index Scan          walk the tree, then fetch each row     best for few rows (one id, ten orders)
Index Only Scan     walk the tree, answer from the index   no table visit at all (needs INCLUDE / VM)
Bitmap scan         collect all row places, then read      good for a few hundred to thousands of rows
                    each needed page once, in page order
composite (a, b)    cards sorted by a, then by b           helps WHERE a = ..., and a = ... AND b ...
                                                           NOT WHERE b = ... alone (leftmost prefix)
unique              no two cards may have the same key     duplicates rejected on INSERT
expression          cards keyed by lower(email)            only helps queries that use lower(email)
partial             cards only for status = 'pending'      tiny index, only for that filter
```

🎬 **What the database does, step by step.** Table `orders` has 1,000,000
rows on 12,344 pages. The primary key index `orders_pkey` is a B-tree with 3
levels (these page numbers are real, read with the `pageinspect` extension).

```
SELECT * FROM orders WHERE id = 4711;

step                                       state after it
-----------------------------------------  -------------------------------------------
read root page 412 (level 2)               10 entries: -inf ->p3, 104311 ->p411,
                                           208621 ->p698, ... 938791 ->p2700
  4711 < 104311                            go down to inner page 3
read inner page 3 (level 1)                286 entries: ... 4393 ->p14, 4759 ->p15 ...
  4393 <= 4711 < 4759                      go down to leaf page 14
read leaf page 14 (level 0)                366 sorted keys 4393 .. 4758
  binary search for 4711                   found: key 4711 -> ctid (56,57)
read table page 56, item 57                the row: 4711 | customer 6410 | ...
done                                       4 pages read (3 index + 1 table)

Same query with NO index                   Seq Scan: 12,344 pages read, 999,999
                                           rows looked at and thrown away

SELECT id FROM orders WHERE id BETWEEN 4750 AND 4765;   (range scan)

walk root -> inner -> leaf as above        land on leaf page 14 at key 4750
round 1: key 4750 <= 4765                  emit 4750
round 2..9: keys 4751 .. 4758              emit them, one per round
end of leaf 14 -> follow "next" link       jump to leaf page 15 (no climbing back up)
round 10..16: keys 4759 .. 4765            emit them
round 17: key 4766 > 4765                  first key past the range -> STOP
result                                     16 ids, 4 index pages + the table pages
```

What if you write `WHERE lower(email) = 'ravi4711@shop.test'` and the only
index is on `email`? The cards are sorted by the original `Ravi4711@Shop.Test`,
not by its lower-case form, so the catalogue is useless and the database walks
every shelf (Seq Scan), even though "there is an index".

## Learn

### 1. Why a full table scan is slow
PostgreSQL stores a table in **pages** (also called blocks) of 8 KB. A page is
the smallest unit it reads from disk or memory: to look at one row, it reads
the whole page that holds it. Our lab table `orders` has 1,000,000 rows and
96 MB, which is 12,344 pages (about 81 rows per page).

The rows are in no useful order. So without an index, the only way to find
"orders of customer 4711" is to read all 12,344 pages and test every row.
That is a **sequential scan** (Seq Scan). Real psql output:
```
EXPLAIN ANALYZE SELECT * FROM orders WHERE customer_id = 4711;

 Gather  (cost=1000.00..18553.33 rows=10 width=59) (actual time=4.077..17.993 rows=10 loops=1)
   Workers Planned: 2
   Workers Launched: 2
   ->  Parallel Seq Scan on orders  (cost=0.00..17552.33 rows=4 width=59) (actual time=3.740..14.238 rows=3 loops=3)
         Filter: (customer_id = 4711)
         Rows Removed by Filter: 333330
 Execution Time: 18.090 ms
```
Read it like this: three processes (the main one plus 2 **workers**) split
the pages, each threw away about 333,330 rows, and together they found 10.
18 ms sounds fast, but run it 1,000 times a second and the server is busy
doing nothing but reading pages. With 100 million rows it would take seconds.

### 2. What an index is
An **index** is a separate structure that stores the values of one or more
columns **in sorted order**, each with a pointer to the row. The pointer is
called the **ctid**: (page number, item number on that page), like
`(56,57)`. Create one:
```sql
CREATE INDEX orders_customer_id_idx ON orders (customer_id);
```
Same query again:
```
 Bitmap Heap Scan on orders  (cost=4.50..43.77 rows=10 width=59) (actual time=0.052..0.074 rows=10 loops=1)
   Recheck Cond: (customer_id = 4711)
   Heap Blocks: exact=10
   ->  Bitmap Index Scan on orders_customer_id_idx  (cost=0.00..4.50 rows=10 width=0) (actual time=0.043..0.044 rows=10 loops=1)
         Index Cond: (customer_id = 4711)
 Execution Time: 0.092 ms
```
From 18 ms to 0.09 ms: about 200 times faster, because it read a handful of
index pages and 10 table pages ("Heap Blocks: exact=10") instead of 12,344.
**Heap** is PostgreSQL's word for the table's own pages.

A **primary key** and a **UNIQUE** constraint create an index automatically.
That is why `WHERE id = 4711` was already fast: it used `orders_pkey`.

### 3. The B-tree, level by level
The default index type is the **B-tree** (balanced tree). It is made of pages too:
1. **Leaf pages** (bottom) hold the sorted keys and their ctids. Each leaf
   page has a link to the next leaf page and the previous one.
2. **Inner pages** hold one entry per page below them: "keys from 4393 are in page 14".
3. The **root page** is one page at the top that points to the inner pages.

Every path from root to leaf has the same length; that is the "balanced"
part. Because each page holds hundreds of entries, the tree is very flat: our
1,000,000-row primary key has only 3 levels, and even a billion rows needs
about 4 or 5. A lookup is therefore "read 3-5 index pages, then 1 table page",
whatever the table size. The trace above shows each level.

A **range scan** (`BETWEEN`, `>`, `<`, `ORDER BY ... LIMIT`) uses the leaf
links: find the first key with the tree walk, then read leaves left to right
until the first key past the end of the range. No need to climb back up.

### 4. Three ways to use an index
1. **Index Scan**: walk the tree, and for each match visit the table page.
   Chosen for a few rows.
2. **Bitmap Index Scan + Bitmap Heap Scan**: first collect all matching ctids
   into a bitmap (a list of pages), then read each table page once, in page
   order. Chosen for "some" rows (tens to many thousands), because it avoids
   jumping back and forth between pages. It may "recheck" the condition on
   the page.
3. **Index Only Scan**: if every column the query needs is inside the index,
   the table is not visited at all. You can store extra, non-key columns in
   an index with `INCLUDE`:
```sql
CREATE INDEX orders_cust_total_idx ON orders (customer_id) INCLUDE (total);
EXPLAIN (ANALYZE, COSTS OFF) SELECT customer_id, total FROM orders WHERE customer_id = 4711;

 Index Only Scan using orders_cust_total_idx on orders (actual time=0.028..0.030 rows=10 loops=1)
   Index Cond: (customer_id = 4711)
   Heap Fetches: 0
```
"Heap Fetches: 0" means it never touched the table. There is one catch:
because of MVCC (lesson 14) a row may be invisible to you, and the index does
not know. PostgreSQL keeps a **visibility map**, one bit per table page saying
"every row here is visible to everyone". VACUUM sets these bits. Pages not
marked all-visible still need a heap fetch, so a freshly loaded, never
vacuumed table gets less benefit.

### 5. Composite indexes and the leftmost-prefix rule
A **composite** (multi-column) index sorts by the first column, then by the
second inside each first-column value, like a phone book sorted by surname,
then first name.
```sql
CREATE INDEX orders_cust_created_idx ON orders (customer_id, created_at);
EXPLAIN SELECT id, created_at FROM orders
WHERE customer_id = 4711 AND created_at >= '2026-01-01' ORDER BY created_at;

 Index Scan using orders_cust_created_idx on orders  (cost=0.42..24.52 rows=5 width=12)
   Index Cond: ((customer_id = 4711) AND (created_at >= '2026-01-01 00:00:00'::timestamp without time zone))
```
Both conditions are inside "Index Cond", and there is no Sort node: the rows
come out of the index already ordered by `created_at`.

The **leftmost-prefix rule**: an index on `(a, b)` helps `WHERE a = ...` and
`WHERE a = ... AND b ...`, but not `WHERE b = ...` alone, just as a phone book
sorted by surname cannot find "everyone called Anu". Put the column you test
with `=` first, the range or sort column second. This index also makes a
separate index on `customer_id` alone redundant.

### 6. Unique indexes
`CREATE UNIQUE INDEX ... ON customers (lower(email))` rejects a second row
with the same key: `ERROR: duplicate key value violates unique constraint`.
That is how PostgreSQL enforces PRIMARY KEY and UNIQUE under the hood.

### 7. When the index is NOT used
1. **A function or cast on the column.** `WHERE created_at::date = '2026-11-15'`
   cannot use an index on `created_at`: the tree is sorted by `created_at`,
   not by its date. Rewrite it as a range on the bare column:
   `WHERE created_at >= '2026-11-15' AND created_at < '2026-11-16'`. Such a
   condition is called **sargable** (search-argument-able).
2. **LIKE with a leading %.** `name LIKE 'Ravi%'` can walk a sorted list;
   `name LIKE '%4711'` cannot (where would it start?). It needs a trigram
   GIN index instead. (In a non-C collation, `LIKE 'Ravi%'` also needs an
   index built with `text_pattern_ops`.)
3. **Type mismatch.** `WHERE customer_id = 4711.0` compares an int column
   with a numeric, so PostgreSQL casts the column: `Filter: ((customer_id)::numeric = 4711.0)`, Seq Scan.
4. **Low selectivity.** **Selectivity** is the share of rows a condition
   keeps. 98% of orders are `'delivered'`, so even with an index on
   `status`, `WHERE status = 'delivered'` is a Seq Scan: reading the whole
   table in order is cheaper than 979,067 random jumps.
5. **Tiny tables.** A 3-page table is read faster in full than through a tree.

### 8. Expression and partial indexes
An **expression index** stores the result of an expression:
```sql
CREATE INDEX customers_lower_email_idx ON customers (lower(email));
ANALYZE customers;
```
Run `ANALYZE` after creating it, so the planner gathers statistics on the
expression; without them it guessed 500 matching rows instead of 1.

A **partial index** only has entries for rows matching a WHERE:
```sql
CREATE INDEX orders_pending_idx ON orders (created_at) WHERE status = 'pending';
```
Only 5,000 of 1,000,000 orders are pending, so this index is 128 kB instead of
tens of MB, and it serves `WHERE status = 'pending' AND created_at >= ...`.

### 9. Indexes cost writes
Every INSERT must add an entry to every index; every UPDATE of an indexed
column and every DELETE must be handled too. Real numbers from the lab data:
inserting 200,000 rows into a table with no indexes took 123 ms; the same
insert into a copy with 6 indexes took 1,396 ms, more than 11 times slower.
Indexes also use disk and memory. So index the queries you really run, and
drop indexes that `pg_stat_user_indexes.idx_scan` shows are never used.

### 10. Other index types (briefly)
1. **Hash**: only `=`, no ranges or sorting. Rarely better than a B-tree.
2. **GIN**: for values with many parts: JSONB keys, arrays, full-text search, trigrams.
3. **GiST**: for "overlaps" and "near": geometry, ranges, nearest-neighbour.
4. **BRIN**: stores only min/max per block range. Tiny; great for huge
   append-only tables where values follow the physical order (log timestamps).

## Do it
Open the lab: a shop database with 100,000 customers and 1,000,000 orders.
You will watch a Seq Scan turn into an index scan, build a composite index for
a two-column filter with sorting, an expression index on `lower(email)`, a
partial index for pending orders, rewrite a date filter so it can use an
index, get an Index Only Scan with `INCLUDE`, and enforce unique emails
ignoring case. The checker reads `EXPLAIN` output and `pg_indexes`.

## Check yourself
Take the quiz: how many pages a lookup reads, the leftmost-prefix rule, why
a function on a column hides the index, and when a Seq Scan is the right
choice.

## Interview angle
Expect "how does a B-tree index work?" (root, inner, leaf pages, sorted keys,
linked leaves, 3-4 levels for millions of rows), "why is my query not using
the index?" (function on the column, leading `%`, type mismatch, low
selectivity, stale statistics) and "how would you index
`WHERE customer_id = ? AND created_at > ? ORDER BY created_at`?" (one
composite index, equality column first). Strong candidates mention the write
cost, check `EXPLAIN` instead of guessing, and know when not to add an index.
