---
id: dbms-locking-mvcc
title: Locking and MVCC - how many people share one table
track: dbms
level: 2
minutes: 45
prerequisites: [dbms-transactions-acid, dbms-isolation-levels]
skills: [mvcc, xmin-xmax, vacuum, row-locks, skip-locked, table-locks, lock-timeout, pg-blocking-pids]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Lesson 13 showed *what* each transaction may see. This lesson shows *how*
PostgreSQL does it: **MVCC** (multi-version concurrency control) keeps several
versions of a row so readers never wait for writers, and **locks** make writers
of the same row take turns. Both have side effects you will meet in production:
tables that grow forever because VACUUM cannot clean them, a forgotten
transaction that blocks every payment, and a one-line `ALTER TABLE` that takes
the whole site down. DevOps and backend interviews ask about all three.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The bank's ledger is written in ink, and nothing is
ever erased. To change Ravi's balance, the clerk does not rub out the old line:
the clerk writes "crossed out by job 805" next to the old line and writes a new
line further down, starting with "written by job 805". Anybody reading the
ledger carries a little card that lists which jobs had finished when they
started reading, and reads only the lines that are valid for their card. Old
crossed-out lines pile up, so a cleaner walks through now and then and whites
out the lines that no reader can need any more, making the space reusable. When
two clerks want the *same* line, the first one puts a clip on it and the second
waits. Rebinding the whole ledger (changing its columns) needs everybody to put
it down, so the rebinder waits for all readers, and every newcomer queues behind
the rebinder.

- row version (tuple) = one line in the ledger
- `xmin` = "written by job N" at the start of the line (the transaction that created it)
- `xmax` = "crossed out by job N" (0 = still current; set by an UPDATE, DELETE or row lock)
- `ctid` = where the line sits: (page number, line number on that page)
- snapshot = the reader's card: which transactions had committed when it was taken
- dead tuple = a crossed-out line that no running transaction can still see
- `VACUUM` = the cleaner that frees dead lines so new rows can reuse the space
- autovacuum = the cleaner on a timer, starting when enough lines are dead
- row lock (`FOR UPDATE`) = a clip on one line; another writer of that line waits
- `SKIP LOCKED` = "skip clipped lines and take the next free one" (job queues)
- `ACCESS EXCLUSIVE` lock = the ledger taken away to be rebound (`ALTER TABLE`, `DROP`)
- `lock_timeout` = "I wait at most 2 seconds for a clip, then give up"
- `pg_blocking_pids(pid)` = asking "whose clip am I waiting for?"

Lock levels you will actually use (row locks first, then table locks):

```
lock                    taken by                                   blocks
FOR UPDATE              SELECT ... FOR UPDATE, DELETE, UPDATE of   every other row lock on that row
                        a key column
FOR NO KEY UPDATE       ordinary UPDATE                            UPDATE/DELETE/FOR UPDATE/FOR SHARE (not FK checks)
FOR SHARE               SELECT ... FOR SHARE                       UPDATE and DELETE of that row
FOR KEY SHARE           foreign key checks (INSERT into a child)   DELETE or key change of the parent row
ACCESS SHARE            plain SELECT                               only ACCESS EXCLUSIVE
ROW EXCLUSIVE           INSERT, UPDATE, DELETE                     SHARE and stronger (CREATE INDEX, ALTER)
SHARE UPDATE EXCLUSIVE  VACUUM, CREATE INDEX CONCURRENTLY          itself and stronger
SHARE                   CREATE INDEX (no CONCURRENTLY)             all writes to the table
ACCESS EXCLUSIVE        ALTER TABLE, DROP, TRUNCATE, VACUUM FULL   EVERYTHING, even plain SELECT
```

🎬 **What the database does, step by step.** The ctid, xmin and xmax values
up to the COMMIT come from a real PostgreSQL 17 run. Ravi's row sits at line 9 of page 0. Session A updates it while session B reads.
The right column shows every version of Ravi's row on the page.

```
event                                         what B's SELECT returns   versions of Ravi on page 0
--------------------------------------------  ------------------------  --------------------------------------------
start                                         (0,9) xmin 804 xmax 0     (0,9)  450  xmin 804  xmax 0    live
A: BEGIN; UPDATE ... SET balance = 400        -                         (0,9)  450  xmin 804  xmax 805  old
   (A is transaction 805)                                               (0,10) 400  xmin 805  xmax 0    new, uncommitted
A: SELECT ctid, xmin, xmax, balance           A sees (0,10) 805 0 400   same two versions
B: SELECT ctid, xmin, xmax, balance           (0,9) 804 805 450         B's snapshot: 805 not committed -> old line
   (B is not blocked: no reader waits)
A: COMMIT;                                    -                         (0,9)  dead once no snapshot needs it
                                                                        (0,10) 400  xmin 805  xmax 0    live
B: SELECT again (new snapshot, READ COMM.)    (0,10) 805 0 400          same
VACUUM accounts                               -                         (0,9)  freed (space reusable)
                                                                        (0,10) 400  live
another UPDATE ... SET balance = 350          -                         new version in a free slot, xmin = new tx
```

What if a session runs `BEGIN`, touches a row, and is then forgotten ("idle in
transaction")? Its row lock makes every writer of that row wait forever, and
because its snapshot is old, VACUUM reports "dead but not yet removable" and the
tables keep growing until someone ends that session.

## Learn

### 1. The problem MVCC solves
With plain locking, a reader would have to wait while someone changes a row,
and a long report would block every payment. PostgreSQL instead keeps **more
than one version of a row**. A writer creates a new version; readers keep
reading the version that is right for their snapshot (lesson 13). Result:
1. Readers never block writers.
2. Writers never block readers.
3. Only two writers of the **same row** wait for each other.

### 2. Every UPDATE writes a new row version
Each row version (a **tuple**) carries hidden system columns. You only see them
when you name them:
```
SELECT ctid, xmin, xmax, id, owner, balance FROM accounts ORDER BY id;
 ctid  | xmin | xmax | id | owner | balance
-------+------+------+----+-------+---------
 (0,1) |  790 |    0 |  1 | Ravi  |  500.00
 (0,2) |  790 |  798 |  2 | Anu   |  300.00
 (0,3) |  790 |    0 |  3 | Kumar |  200.00
 (0,4) |  790 |    0 |  4 | Priya |    0.00
```
- `xmin` 790: all four rows were inserted by transaction 790.
- `xmax` 0: nobody has deleted, updated or locked the row. Anu's 798 is a
  transaction that is still open and has updated that row (more in section 9).
- `ctid` (0,1): page 0, item 1, the physical address.

Now one UPDATE:
```
SELECT ctid, xmin, xmax, owner, balance FROM accounts WHERE id = 1;
 ctid  | xmin | xmax | owner | balance
-------+------+------+-------+---------
 (0,1) |  790 |    0 | Ravi  |  500.00

UPDATE accounts SET balance = 450 WHERE id = 1;
UPDATE 1

SELECT ctid, xmin, xmax, owner, balance FROM accounts WHERE id = 1;
 ctid  | xmin | xmax | owner | balance
-------+------+------+-------+---------
 (0,9) |  804 |    0 | Ravi  |  450.00
```
New place (0,9), new `xmin` 804. The old version at (0,1) is still on the page,
now with `xmax` 804. An UPDATE in PostgreSQL is really "insert a new version +
mark the old one as ended". A DELETE only sets `xmax`.

### 3. Two sessions: the old version is still served
Real output. Session A (transaction 805) updates Ravi but has not committed;
session B reads at the same moment:
```
-- session A                                  -- session B
BEGIN;
UPDATE accounts SET balance = 400 WHERE id = 1;
SELECT ctid, xmin, xmax, balance ...          SELECT ctid, xmin, xmax, balance ...
  ctid  | xmin | xmax | balance                ctid  | xmin | xmax | balance
 (0,10) |  805 |    0 |  400.00               (0,9) |  804 |  805 |  450.00
```
A sees its own new version. B sees the old version, with `xmax` 805 showing
"someone is replacing me", and B did not wait at all. After A commits, B's next
statement shows `(0,10) | 805 | 0 | 400.00`.

### 4. Visibility in one paragraph
A **snapshot** records which transactions had committed when it was taken. A
row version is visible to you when its `xmin` committed before your snapshot
and its `xmax` is 0, or belongs to a transaction that aborted or had not
committed before your snapshot. That one rule gives READ COMMITTED (new
snapshot per statement) and REPEATABLE READ (one snapshot per transaction).

### 5. Dead tuples and VACUUM
Once no running transaction can still see an old version, it is a **dead
tuple**: garbage that still takes space. **VACUUM** scans the table, removes
dead tuples from pages and indexes, and records the free space for reuse. It
does not lock out readers or writers. The lab's `events` table had 10,000 rows
all updated once:
```
 n_live_tup | n_dead_tup
------------+------------
      10000 |      10000
```
First VACUUM, while an old transaction was still open:
```
VACUUM (VERBOSE) events;
INFO:  vacuuming "lab.public.events"
tuples: 0 removed, 20000 remain, 10000 are dead but not yet removable
removable cutoff: 798, which was 2 XIDs old when operation ended
```
Nothing removed: transaction 798 was older than the updates and might still
need the old versions. After ending that transaction:
```
tuples: 10000 removed, 10000 remain, 0 are dead but not yet removable
index scan needed: 55 pages from table (50.46% of total) had 10000 dead item identifiers removed
...
 n_live_tup | n_dead_tup | vacuumed
------------+------------+----------
      10000 |          0 | t
```
Words to know:
- **autovacuum**: a background worker that vacuums a table once dead tuples
  pass `autovacuum_vacuum_threshold` + `autovacuum_vacuum_scale_factor` x rows
  (defaults 50 + 0.2, so 20% of the table) and checks every
  `autovacuum_naptime` (60 s).
- **bloat**: a table or index much bigger than its live data, because dead
  space piled up faster than it was reused. Usual causes: long transactions,
  autovacuum too slow for a busy table.
- `VACUUM FULL` rewrites the table to give space back to the operating system,
  but takes an ACCESS EXCLUSIVE lock for the whole time. Avoid it on a live
  system.

### 6. Transaction ID wraparound in one paragraph
Transaction ids are 32-bit counters, about 4 billion values used in a circle, so
"older" is judged within a window of about 2 billion. VACUUM **freezes** old
rows (marks them visible to everybody forever) so their ids no longer matter.
If a table is not frozen for about 2 billion transactions, PostgreSQL first
forces aggressive anti-wraparound vacuums and, at the very end, refuses new
transactions to avoid data loss. Watch `SELECT datname, age(datfrozenxid) FROM pg_database;`
(the lab shows 74) and alert long before 1 billion.

### 7. Row locks
Writers of the same row take turns with **row locks**. An UPDATE locks the rows
it changes until COMMIT or ROLLBACK. You can lock rows you only read:
1. `FOR UPDATE`: "I will change or delete this row". Strongest.
2. `FOR NO KEY UPDATE`: what an ordinary UPDATE takes; does not block foreign
   key checks of child rows.
3. `FOR SHARE`: "nobody may change this row while I look".
4. `FOR KEY SHARE`: taken by foreign key checks, so inserting an order does not
   block updating the customer's city.

PostgreSQL stores row locks in the row itself (that is why Anu's `xmax` showed
798), not in a lock table, so locking a million rows costs no memory.

### 8. Job queues: SKIP LOCKED and NOWAIT
Workers that take jobs from a table must never take the same job twice and
should not wait for each other. Real output, two sessions at once:
```
-- worker A                                    -- worker B (one second later)
BEGIN;                                         BEGIN;
SELECT id, payload FROM jobs                   SELECT id, payload FROM jobs
WHERE status = 'queued'                        WHERE status = 'queued'
ORDER BY id LIMIT 1                            ORDER BY id LIMIT 1
FOR UPDATE SKIP LOCKED;                        FOR UPDATE SKIP LOCKED;
 id |          payload                          id |          payload
  1 | send invoice for order 101                 2 | send invoice for order 102
```
`SKIP LOCKED` jumps over rows another transaction has locked. Plain `FOR UPDATE`
would be correct but makes worker B wait until A commits. `NOWAIT` fails at once
instead of waiting:
```
SELECT id FROM jobs WHERE id = 1 FOR UPDATE NOWAIT;
ERROR:  could not obtain lock on row in relation "jobs"
```

### 9. Finding who blocks whom
A session ran `BEGIN; UPDATE accounts ... WHERE id = 2;` and never finished. A
teller now runs `UPDATE accounts SET balance = balance + 1 WHERE id = 2;` and it
hangs. In a second terminal:
```
SELECT pid, application_name, state, wait_event_type, wait_event,
       pg_blocking_pids(pid) AS blocked_by, query
FROM pg_stat_activity WHERE cardinality(pg_blocking_pids(pid)) > 0;
 pid | application_name | state  | wait_event_type |  wait_event   | blocked_by |                         query
-----+------------------+--------+-----------------+---------------+------------+--------------------------------------------------------
 414 | teller           | active | Lock            | transactionid | {394}      | UPDATE accounts SET balance = balance + 1 WHERE id = 2
```
1. `pg_blocking_pids(414)` says pid 394 blocks it.
2. Look at 394 in `pg_stat_activity`: `application_name` nightly_report,
   `now() - xact_start` shows how long its transaction is open.
3. `pg_locks` shows the details (the three rows that matter); the waiting lock
   has `granted = f`:
```
 pid | application_name |   locktype    |   relation    |       mode       | granted
-----+------------------+---------------+---------------+------------------+---------
 394 | nightly_report   | transactionid |               | ExclusiveLock    | t
 414 | teller           | transactionid |               | ShareLock        | f
 414 | teller           | tuple         | accounts      | ExclusiveLock    | t
```
   A row-lock wait shows up as "waiting for the other transaction's id to end".
4. End it: `SELECT pg_cancel_backend(394);` cancels the current query only;
   `SELECT pg_terminate_backend(394);` ends the whole session and rolls back its
   transaction. The teller's UPDATE finished at once (`UPDATE 1`).

### 10. Table locks and the ALTER TABLE queue
Every statement also takes a lock on the table (see the table in the picture
section). Plain SELECT takes ACCESS SHARE, which conflicts only with ACCESS
EXCLUSIVE. `ALTER TABLE` takes ACCESS EXCLUSIVE. Real three-session experiment:
a report holds a long transaction that read `customers`, a migration runs
`ALTER TABLE customers ADD COLUMN phone text`, then the website runs a normal
SELECT:
```
 pid | application_name | wait_event_type | blocked_by |                     query
-----+------------------+-----------------+------------+-----------------------------------------------
 479 | report           | Timeout         | {}         | BEGIN; SELECT count(*) FROM customers; SELECT
 482 | migration        | Lock            | {479}      | ALTER TABLE customers ADD COLUMN phone text
 485 | website          | Lock            | {482}      | SELECT name FROM customers WHERE id = 1

 application_name |        mode         | granted
------------------+---------------------+---------
 report           | AccessShareLock     | t
 migration        | AccessExclusiveLock | f
 website          | AccessShareLock     | f
```
The website's SELECT does not conflict with the report, but it queues **behind
the waiting ALTER** (locks are granted in order). Every new query on customers
joins that queue: the site is down until the report ends. The fix is to let the
migration give up quickly and retry later:
```sql
SET lock_timeout = '2s';
ALTER TABLE customers ADD COLUMN phone text;
```
When the lock is not granted in 2 seconds:
```
ERROR:  canceling statement due to lock timeout
```
`lock_timeout` limits waiting for a lock; `statement_timeout` limits the whole
statement.

### 11. Deadlocks in one section
A **deadlock** is two transactions each waiting for a lock the other holds:
A locks Ravi then wants Anu, B locks Anu then wants Ravi. Neither can move.
PostgreSQL checks for this after `deadlock_timeout` (1 s), kills one
transaction with `ERROR: deadlock detected` (SQLSTATE 40P01) and lets the other
continue. The cure is to always lock rows in the same order (for example by
id). Lesson 20 is a full break-fix lab on it.

## Do it
Open the lab: you will catch a row version changing its `xmin` and `ctid`, fix
a job queue so two workers never take the same job and never wait, find and end
a forgotten session that blocks Anu's account, vacuum 10,000 dead rows, and make
a migration give up instead of queueing the whole site.

## Check yourself
Take the quiz: what an UPDATE does to `xmin`/`xmax`/`ctid`, why VACUUM cannot
remove some dead rows, which lock ALTER TABLE takes, and SKIP LOCKED versus
NOWAIT.

## Interview angle
Expect "how does PostgreSQL let readers and writers work at the same time?"
(MVCC: UPDATE writes a new version, snapshots pick the version, VACUUM cleans
up). Then the production stories: "the table is 10x bigger than its data"
(bloat: long transactions or autovacuum tuning), "everything hangs after a
deploy" (ALTER TABLE behind a long transaction; use `lock_timeout` and retries),
"how do you find who is blocking?" (`pg_stat_activity` + `pg_blocking_pids`),
and "build a job queue in Postgres" (`FOR UPDATE SKIP LOCKED`).
