---
id: dbms-nosql-vs-sql
title: NoSQL vs SQL - picking the right store
track: dbms
level: 2
minutes: 45
prerequisites: [dbms-indexes, dbms-transactions-acid, dbms-backup-replication]
skills: [nosql-families, acid-vs-base, cap-theorem, pacelc, sharding, partition-keys, jsonb, gin-index, upsert]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Why not just use MongoDB?" and "SQL or NoSQL for this?" come up in almost
every backend and system design interview. The weak answer is a fashion
opinion ("NoSQL scales, SQL does not"). The strong answer starts from the
**access patterns** (which reads and writes the app does, how often, how big)
and knows what each family of database is good at, what it gives up, and what
happens to your data when the network between two servers breaks. On top of
that, PostgreSQL itself can store JSON documents with indexes, so many "we
need a NoSQL database" problems are solved by one column type you already have.

## Picture
![diagram](diagram.d2)

What a network partition forces a distributed database to choose:

![diagram](diagram-cap.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of all the ways a big wedding hall keeps
track of things. The **accounts office** keeps a printed ledger with fixed
columns (date, name, amount) and every entry must balance: that is a
relational database. The **cloakroom** gives you a token number and hangs your
bag on hook 42; it never asks what is inside, it only finds hook 42 fast: that
is key-value. Each **guest family has a folder** with whatever papers they
brought (one has a gift list, one has a train ticket, one has nothing): that
is a document store. The **railway reservation chart** is split by train and
date, and inside each chart the seats are sorted: that is wide-column. The
**family tree on the wall** with strings between relatives is a graph. The
**index at the back of the wedding album** ("Anu: pages 3, 17, 40") is a
search engine. Now the hall opens a **second office in another town**, and
the phone line between the two offices goes dead. That dead phone line is a
network partition, and CAP is the question "what does each office do now?"

- relational (PostgreSQL) = the accounts ledger (fixed columns, joins, every entry must balance)
- key-value store (Redis) = the cloakroom (token in, bag out, nothing else)
- document store (MongoDB) = one folder per family (each folder can hold different papers)
- wide-column store (Cassandra) = the reservation chart (grouped by train and date, sorted inside)
- graph database (Neo4j) = the family tree with strings (follow the strings)
- search engine (Elasticsearch) = the index at the back of the album (word -> pages)
- replica = a second office with a copy of the ledger (more readers, survives a fire)
- shard = splitting the folders by surname, A-M in hall 1 and N-Z in hall 2 (more room)
- partition key = the surname letter that decides which hall a folder lives in
- network partition = the phone line between offices is dead (both still open, cannot talk)
- consistency (the C in CAP) = every office gives the same, latest answer
- availability (the A in CAP) = every office still answers, even if the answer may be old

The families and what they cost you:

```
family        product        read / write looks like                good at                      gives up
key-value     Redis          GET k  /  SET k v EX 600               fastest lookups by one key   no queries by value, no joins
document      MongoDB        find({"specs.color":"black"})          varied fields, one-shot read joins are weak, duplicated data
wide-column   Cassandra      SELECT ... WHERE customer_id=1         huge write rates, many nodes query must start with partition key
graph         Neo4j          MATCH (a)-[:FRIEND]->(b)               many-hop relationships       big scans and aggregates
search        Elasticsearch  match: "blue gel pen"                  ranked text search, filters  not a source of truth, lags
relational    PostgreSQL     SELECT ... JOIN ... WHERE              exact money, any question    harder to spread over 100 nodes
```

🎬 **What the database does, step by step.** Ravi has balance 500. The
store keeps two replicas, A in Chennai and B in Madurai, that copy every
write to each other. Watch what happens when the link between them breaks.

```
event                                         replica A (Chennai)   replica B (Madurai)   link
--------------------------------------------  --------------------  --------------------  -------
start                                         Ravi = 500            Ravi = 500            up
Ravi deposits 100 at A                        Ravi = 600            Ravi = 500            up
   A sends the change to B                    Ravi = 600            Ravi = 600            up
network cable cut                             Ravi = 600            Ravi = 600            DOWN
Ravi withdraws 300 at A                       Ravi = 300            Ravi = 600            DOWN
   A tries to send the change to B            change waits in A     never arrives         DOWN
Anu asks B "what is Ravi's balance?"
   CP system (choose Consistency):
     B cannot confirm it is up to date        -                     ERROR: unavailable    DOWN
     Anu gets no answer, but never a wrong one
   AP system (choose Availability):
     B answers from its own copy              -                     answers 600 (stale!)  DOWN
     Ravi withdraws 300 again at B            Ravi = 300            Ravi = 300            DOWN
     (B thinks 600 - 300 = 300)
link repaired                                 A and B swap changes                        up
   CP: B catches up                           Ravi = 300            Ravi = 300            up
   AP: two withdrawals of 300 from 600        conflict! real balance should be 0
       must be merged (last-write-wins would  keeps 300: 300 rupees created from nothing
       keep 300 and lose one withdrawal)
```

What if you put bank balances in a store tuned for availability (AP) with
last-write-wins? During a partition Ravi can spend the same 300 twice, and
the merge afterwards silently loses one of the withdrawals.

## Learn

### 1. What "NoSQL" really means
**NoSQL** is not one thing. It is a family name for databases that are not
relational: they do not store everything as tables joined by keys, and most
do not use SQL. They were built (around 2008-2012, by companies like Amazon,
Google and Facebook) for problems where one server was not enough: millions of
writes per second, data spread over hundreds of machines. To get that, each
family gave up something relational databases have: joins, a fixed schema,
or strong consistency. "NoSQL" today is better read as "not only SQL".

### 2. The five families, with one read and one write each
Below, every example stores the shop data you already know.

1. **Key-value (Redis).** A giant dictionary: key -> value. The value is opaque
   to the database (Redis also has lists, sets and hashes, but you still reach
   them by key). Lives in memory, answers in well under a millisecond.
   ```
   SET cart:ravi '{"items":[1,2]}' EX 600     # write, expires in 600 seconds
   GET cart:ravi                              # read by the exact key
   ```
   Use for sessions, carts, caches, rate-limit counters. You cannot ask "all
   carts that contain a Pen" without reading every key.
2. **Document (MongoDB).** Each record is a JSON-like **document**, and
   documents in one collection may have different fields. You can query and
   index fields inside the document.
   ```
   db.products.insertOne({name: "Bag", price: 400, specs: {color: "black"}})
   db.products.find({"specs.color": "black"})
   ```
   Use for catalogues and content where each item has different attributes.
3. **Wide-column (Cassandra).** Tables with a **partition key**: all rows with
   the same partition key live together on the same nodes, sorted by a
   clustering column. Writes are very cheap (append to a log).
   ```
   INSERT INTO orders_by_customer (customer_id, ordered_on, order_id, total)
   VALUES (1, '2026-12-01', 101, 130);
   SELECT * FROM orders_by_customer WHERE customer_id = 1;   -- must give the partition key
   ```
   Use for huge streams: events, messages, sensor readings, order history.
   You design one table per query; a query that does not start with the
   partition key is refused or very slow.
4. **Graph (Neo4j).** **Nodes** (people, products) and **edges**
   (FRIEND, BOUGHT). Following an edge is a pointer hop, not a join.
   ```
   CREATE (:Customer {name:'Ravi'})-[:FRIEND]->(:Customer {name:'Anu'})
   MATCH (:Customer {name:'Ravi'})-[:FRIEND*1..2]->(f) RETURN f.name
   ```
   Use for "friends of friends", fraud rings, recommendations.
5. **Search (Elasticsearch).** Builds an **inverted index**: for every word,
   the list of documents that contain it, plus scoring so the best match
   comes first.
   ```
   PUT /products/_doc/1  {"name": "blue gel pen"}
   GET /products/_search {"query": {"match": {"name": "gel pen"}}}
   ```
   Use for the search box. It is fed **from** your main database and is a
   little behind it, so it is not the source of truth.

### 3. ACID versus BASE
Lesson 12 taught **ACID**: Atomic, Consistent, Isolated, Durable. Many
distributed NoSQL stores instead promise **BASE**:
- **Basically Available**: the system answers, even during failures.
- **Soft state**: data may be changing in the background (replicas syncing).
- **Eventually consistent**: if writes stop, all replicas end up the same,
  but a read right after a write may see old data.
BASE is fine for a like counter or a product view count. It is not fine for
a bank balance or stock that must not go below zero. (Modern MongoDB and
others do offer multi-document transactions now; the question is always what
it costs at scale.)

### 4. CAP, then PACELC
The **CAP theorem** says: when a **network partition** happens (some nodes
cannot reach others, P), a distributed store must choose between
**Consistency** (every read sees the latest write, or gets an error) and
**Availability** (every request gets an answer, maybe stale). You cannot have
both during the partition. Note what CAP does not say: it does not say "pick
two of three" for normal days, because without a partition you can have both.
The trace above is exactly this choice.

**PACELC** finishes the story: if Partition, choose A or C; **E**lse (normal
days), choose **L**atency or **C**onsistency. Even with a healthy network,
waiting for a replica in another city to confirm each write costs time.
- PostgreSQL with synchronous replication: PC/EC (consistent, slower writes).
- PostgreSQL with async replicas (lesson 17): reads from a replica can be
  a little behind (EL for those reads).
- Cassandra: PA/EL by default, and you can ask for stronger consistency per
  query (QUORUM) and pay latency.

### 5. Replication versus sharding
Two different tools, often confused:
1. **Replication** = full copies of the same data on several servers. Helps
   reads and survival. Does **not** give more room for writes: every write
   still lands on every copy.
2. **Sharding** (also called partitioning) = splitting the data so each server
   holds a **part**. Helps writes and size. A **partition key** decides where
   each row goes, for example `hash(customer_id) % 4` -> shard 0-3.
3. A good partition key spreads load evenly and matches the main query
   (order history is always "for one customer", so customer_id is good).
4. A bad key makes a **hot partition**: one shard gets most of the traffic.
   Sharding orders by `ordered_on` sends all of today's writes to one shard;
   sharding by country sends 90 percent of an Indian shop to the "IN" shard.
5. Queries that do not include the partition key must ask every shard
   (scatter-gather) and are slow.

### 6. Schema-on-write versus schema-on-read
- **Schema-on-write** (relational): the table's columns and types are checked
  when you insert. Bad data is refused at the door. Changing the shape needs
  `ALTER TABLE`.
- **Schema-on-read** (document stores, data lakes): anything is accepted; the
  code that reads must cope with missing or oddly typed fields. Flexible, but
  the checking moved into every reader, and old records may silently have
  another shape ("price" as the string "55" in some documents).

### 7. How to choose: access patterns first
1. Write down the top queries and writes, with rough numbers ("show one
   customer's last 20 orders, 2,000 per second").
2. Ask what must be exact (money, stock) and what may lag (likes, search).
3. Ask about size: does it fit on one good server? (Most apps: yes, for years.
   A single PostgreSQL server handles many terabytes and thousands of
   queries per second.)
4. Start with PostgreSQL for the source of truth. Add a specialist store only
   for a pattern it clearly serves better: Redis for cache and sessions,
   Elasticsearch for search, Cassandra for an enormous write stream.

### 8. PostgreSQL as a document store: jsonb
The `jsonb` type stores JSON in a parsed binary form (key order is not kept,
duplicate keys keep the last one). Our products table has one `doc` column.
The operators:
- `->` gets a key and returns **jsonb**; `->>` returns **text**.
- `@>` means "contains": the left document contains the right one.
- `jsonb_set(doc, path, new_value)` returns a copy with one value replaced.

Real output from PostgreSQL 17:
```
lab=# SELECT id, doc->'name' AS name_json, doc->>'name' AS name_text,
          doc->'specs'->>'color' AS color FROM products WHERE id <= 3 ORDER BY id;
 id | name_json  | name_text | color
----+------------+-----------+-------
  1 | "Pen"      | Pen       | blue
  2 | "Notebook" | Notebook  | red
  3 | "Bag"      | Bag       | black
(3 rows)
```
The classic trap: `->>` gives text, and text compares letter by letter.
```
lab=# SELECT doc->>'name' AS name FROM products WHERE doc->>'price' < '100' AND id < 100;
 name
------
 Pen
(1 row)
```
Notebook (price 50) is missing because the text `'50'` sorts after `'100'`
(5 comes after 1). Cast first: `(doc->>'price')::numeric < 100` returns Pen
and Notebook.

Containment, step by step for `doc @> '{"tags":["travel"]}'`:
1. Take a row's document.
2. Does it have a `tags` key? Is `tags` an array?
3. Does that array contain the element `"travel"` (other elements allowed)?
4. If yes, the row matches. Bag and Umbrella match.

### 9. Indexing jsonb with GIN
A **GIN index** (Generalized Inverted iNdex) works like a search engine's
index: for every key and value inside the documents it keeps the list of rows
that contain it. It serves `@>`, `?` (has key) and friends, not `->>` equality.
Before and after, on 20,006 products:
```
 Seq Scan on products  (cost=0.00..716.08 rows=2 width=4) (actual time=0.007..4.362 rows=2 loops=1)
   Filter: (doc @> '{"specs": {"color": "black"}}'::jsonb)
   Rows Removed by Filter: 20004
 Execution Time: 4.376 ms

lab=# CREATE INDEX products_doc_gin ON products USING gin (doc);

 Bitmap Heap Scan on products  (cost=30.24..37.87 rows=2 width=4) (actual time=0.061..0.062 rows=2 loops=1)
   Recheck Cond: (doc @> '{"specs": {"color": "black"}}'::jsonb)
   ->  Bitmap Index Scan on products_doc_gin  (cost=0.00..30.24 rows=2 width=0) (actual time=0.053..0.053 rows=2 loops=1)
         Index Cond: (doc @> '{"specs": {"color": "black"}}'::jsonb)
 Execution Time: 0.082 ms
```
From 20,004 rows thrown away to a direct jump: about 50 times faster, and
the gap grows with the table. `USING gin (doc jsonb_path_ops)` makes a smaller
index that serves only `@>`. A filter written as `doc->'specs'->>'color' = 'black'`
would still be a Seq Scan; for that, use a B-tree **expression index** on
`((doc->'specs'->>'color'))` (lesson 10).

### 10. Updating inside a document, and a key-value table
`jsonb_set` needs the new value as JSON, so strings need inner quotes:
```
lab=# UPDATE products SET doc = jsonb_set(doc, '{price}', '"55"') WHERE id = 2
      RETURNING doc->'price' AS price, jsonb_typeof(doc->'price') AS type;
 price |  type
-------+--------
 "55"  | string
```
That stored a string: the bug from section 6. Without the inner quotes,
`'55'`, the type is `number`. Two more facts: `jsonb_set` does nothing if a
middle key on the path is missing (setting `{warranty,years}` on a document
with no `warranty` key returns it unchanged), and `doc || '{"on_sale": true}'`
merges keys in.

A Redis-style cache is one table plus an **upsert** (insert, or update if the
key exists):
```sql
CREATE TABLE cache (key text PRIMARY KEY, value jsonb NOT NULL, expires_at timestamptz NOT NULL);
INSERT INTO cache VALUES ('cart:ravi', '{"items":[1,2,3]}', now() + interval '10 minutes')
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, expires_at = EXCLUDED.expires_at;
SELECT value FROM cache WHERE key = 'cart:ravi' AND expires_at > now();
```
`EXCLUDED` is the row you tried to insert. Run the INSERT twice: both print
`INSERT 0 1` and the table still has one row. Expired rows are hidden by the
`WHERE` and deleted later by a periodic `DELETE ... WHERE expires_at < now()`.

## Do it
Open the lab: a product catalogue stored as jsonb documents. You will read
nested keys, avoid the text-comparison trap, query with `@>`, add a GIN index
and watch EXPLAIN switch from a Seq Scan to the index, edit a nested value
with `jsonb_set` without turning a number into a string, and build a small
key-value cache with an upsert and an expiry time.

## Check yourself
Take the quiz: which family fits which workload, what CAP really says during
a partition, replication versus sharding, hot partitions, `->` versus `->>`,
and which index serves `@>`.

## Interview angle
Answer "SQL or NoSQL?" with access patterns, not fashion: list the queries,
what must be exact, and the size, then pick. Be ready to trace a network
partition and say what a CP and an AP system do. Know that replication
copies and sharding splits, and name a bad partition key. Strong candidates
point out that PostgreSQL jsonb with a GIN index covers many document-store
needs while keeping transactions and joins, and that Redis or Elasticsearch
are added next to the main database, not instead of it.
