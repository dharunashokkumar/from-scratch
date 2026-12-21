---
id: dbms-transactions-acid
title: Transactions and ACID - all or nothing
track: dbms
level: 2
minutes: 40
prerequisites: [dbms-tables-types, dbms-insert-update-delete]
skills: [transactions, begin-commit-rollback, savepoints, acid, write-ahead-log, crash-recovery, synchronous-commit]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Moving 100 rupees from Ravi to Anu is two changes: take 100 from Ravi, give
100 to Anu. If the server crashes, the network drops or a check fails between
the two, the bank must not end up with Ravi poorer and Anu no richer. A
**transaction** is the tool that makes several changes count as one: either all
of them happen or none of them do. Every payment system, order checkout and
signup flow depends on it, and "explain ACID" plus "what happens if the server
crashes after COMMIT?" are standard backend interview questions.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A clerk at a small village bank keeps a big **ledger**
with one line per customer and the balance next to it. The clerk never writes
straight into the ledger. For each job the clerk takes a **tray** and writes
every change on a **slip** in the tray. Nobody else can see the slips. When the
job is complete, the clerk first copies the slips into the **day book**, a
numbered book written in ink that is never erased, writes "DONE" under them
and closes the day book (that is the moment the job counts). The big ledger is
updated later, at leisure. If the clerk makes a mistake, the slips are torn up
and the ledger was never touched. If the power goes off at night, the next
morning the clerk opens the day book and redoes, in the ledger, every job that
has "DONE" under it, and ignores every job that has no "DONE".

- transaction = one tray of slips for one job (all the changes of one transfer)
- `BEGIN` = take an empty tray (start collecting changes)
- `UPDATE` inside a transaction = write a slip (only you can see it for now)
- `COMMIT` = copy the slips into the day book, write "DONE", close the book (the job now counts, forever)
- `ROLLBACK` = tear up all slips on the tray (nothing happened)
- `SAVEPOINT` = a paper clip between slips ("I may want to undo back to here")
- `ROLLBACK TO SAVEPOINT` = tear up only the slips after the paper clip
- WAL (write-ahead log) = the day book (written and flushed before the ledger)
- data files on disk = the big ledger (updated later by the checkpointer)
- crash recovery = the morning re-reading of the day book (redo every "DONE" job)
- autocommit = no tray: every single slip is its own job and is "DONE" at once
- aborted transaction = a tray with a red mark: the clerk refuses more slips until it is emptied

The commands and what happens to the work on the tray:

```
BEGIN / START TRANSACTION  start a transaction            later statements wait for COMMIT or ROLLBACK
COMMIT                     make all changes permanent     WAL flushed to disk, other sessions now see them
ROLLBACK                   throw away all changes         as if the transaction never ran
SAVEPOINT s                mark a point inside            nothing is saved yet, just a marker
ROLLBACK TO SAVEPOINT s    undo back to the marker        changes before s stay, transaction goes on
RELEASE SAVEPOINT s        forget the marker              changes kept, still not committed
(no BEGIN) = autocommit    each statement is its own      a crash between two statements keeps the first
error inside BEGIN         transaction is ABORTED         every next command fails; COMMIT answers ROLLBACK
```

🎬 **What the database does, step by step.** Accounts: Ravi 500, Anu 300,
Kumar 200. Total money in the bank: 1000. "Others see" is what a second session
reading the table sees at that moment.

```
statement                               your session sees      others see             WAL (day book)
--------------------------------------  ---------------------  ---------------------  --------------------------
BEGIN;                                  R 500 A 300 K 200      R 500 A 300 K 200      (nothing yet)
UPDATE ... -100 WHERE owner = 'Ravi'    R 400 A 300 K 200      R 500 A 300 K 200      heap update Ravi, tx 765
UPDATE ... +100 WHERE owner = 'Anu'     R 400 A 400 K 200      R 500 A 300 K 200      heap update Anu, tx 765
COMMIT;                                 R 400 A 400 K 200      R 400 A 400 K 200      COMMIT tx 765, flushed (fsync)
   -> psql prints COMMIT only after the flush; total still 1000

BEGIN;                                  R 400 A 400 K 200      R 400 A 400 K 200
UPDATE ... -50 WHERE owner = 'Ravi'     R 350 A 400 K 200      R 400 A 400 K 200      heap update Ravi
SELECT 1/0;                             ERROR: division by zero -> transaction ABORTED
UPDATE ... +50 WHERE owner = 'Anu'      ERROR: current transaction is aborted, commands ignored
COMMIT;                                 psql prints ROLLBACK   R 400 A 400 K 200      abort record, nothing kept
   -> Ravi's -50 is gone too: all or nothing

BEGIN;                                  R 400 A 400 K 200
UPDATE ... -50 WHERE owner = 'Ravi'     R 350 A 400 K 200      R 400 A 400 K 200
SAVEPOINT before_bonus;                 marker placed after the -50
UPDATE ... +1000 WHERE owner = 'Kumar'  R 350 A 400 K 1200     R 400 A 400 K 200      (mistake: money from nowhere)
ROLLBACK TO SAVEPOINT before_bonus;     R 350 A 400 K 200      R 400 A 400 K 200      only the +1000 is undone
UPDATE ... +50 WHERE owner = 'Anu'      R 350 A 450 K 200      R 400 A 400 K 200
COMMIT;                                 R 350 A 450 K 200      R 350 A 450 K 200      COMMIT, flushed; total 1000

server crashes one millisecond later    data files may still hold old pages
server starts again                     "automatic recovery in progress": replays the WAL
                                        R 350 A 450 K 200 (every committed change is back)
```

What if you run the two UPDATEs of a transfer without `BEGIN` (autocommit) and
the server crashes between them? The first UPDATE was already committed on its
own, so Ravi's 100 is gone for good and Anu never receives it.

## Learn

### 1. What a transaction is
A **transaction** is a group of SQL statements that the database treats as one
unit of work. It ends in exactly one of two ways:
1. **COMMIT**: every change in the group becomes permanent and visible to others.
2. **ROLLBACK**: every change in the group is thrown away, as if it never ran.

There is no third ending like "half of it". The bank for this lesson:

```
accounts
 id | owner | balance
----+-------+---------
  1 | Ravi  |  500.00
  2 | Anu   |  300.00
  3 | Kumar |  200.00
  4 | Priya |    0.00        total money: 1000.00
```
The table has `CHECK (balance >= 0)`, a rule that refuses any row with a
negative balance. Our goal everywhere: the total stays 1000.

### 2. Autocommit: the default
If you do not type `BEGIN`, PostgreSQL wraps **each statement** in its own
small transaction and commits it immediately. This is called **autocommit**.
A single statement is always all-or-nothing: an `UPDATE` that touches 10,000
rows either changes all 10,000 or none. But two statements in autocommit are two
separate transactions. A crash, a lost connection or an error between them
leaves the first one done. That is why a transfer needs an explicit transaction.

### 3. BEGIN, COMMIT and ROLLBACK, read slowly
```sql
BEGIN;
UPDATE accounts SET balance = balance - 100 WHERE id = 1;
UPDATE accounts SET balance = balance + 100 WHERE id = 2;
COMMIT;
```
1. `BEGIN` opens a transaction. psql answers `BEGIN`.
2. Each `UPDATE` answers `UPDATE 1` (one row changed). Other sessions still see
   the old balances, because nothing is committed yet.
3. `COMMIT` makes both changes permanent at the same instant. Other sessions now
   see Ravi 400 and Anu 400, never Ravi 400 with Anu still 300.

Replace `COMMIT` with `ROLLBACK` and both changes disappear. You can also check
that both rows were written by the same transaction: every row version has a
hidden column `xmin`, the id of the transaction that wrote it. After the
transfer, Ravi's and Anu's rows show the same `xmin` (lesson 14 explains it).

### 4. An error inside a transaction (PostgreSQL's special rule)
In PostgreSQL, once any statement inside a transaction fails, the **whole
transaction is aborted**. It refuses every further command until you end it.
Real output from PostgreSQL 17:
```
BEGIN;
BEGIN
UPDATE accounts SET balance = balance - 100 WHERE id = 1;
UPDATE 1
SELECT 1/0;
ERROR:  division by zero
UPDATE accounts SET balance = balance + 100 WHERE id = 2;
ERROR:  current transaction is aborted, commands ignored until end of transaction block
COMMIT;
ROLLBACK
```
Read the last two lines carefully: you typed `COMMIT`, and PostgreSQL answered
`ROLLBACK`. An aborted transaction cannot commit. Ravi's -100 is thrown away
together with everything else. (Some other databases, such as MySQL, only undo
the failed statement and let you carry on; PostgreSQL is stricter.)

The same happens when a constraint says no:
```
UPDATE accounts SET balance = balance - 600 WHERE id = 1;
ERROR:  new row for relation "accounts" violates check constraint "accounts_balance_check"
DETAIL:  Failing row contains (1, Ravi, -100.00).
```

### 5. Savepoints: undo part of a transaction
A **savepoint** is a named marker inside a transaction.
```sql
BEGIN;
UPDATE accounts SET balance = balance - 100 WHERE id = 1;
SAVEPOINT before_bonus;
UPDATE accounts SET balance = balance + 1000 WHERE id = 3;   -- mistake
ROLLBACK TO SAVEPOINT before_bonus;                          -- undo only the mistake
UPDATE accounts SET balance = balance + 100 WHERE id = 2;
COMMIT;
```
1. Changes made before the savepoint stay.
2. `ROLLBACK TO SAVEPOINT` undoes only what came after the marker, and also
   clears the "aborted" state if an error happened after it.
3. The transaction is still open; you still need `COMMIT`.

Two places where you meet savepoints without typing them:
- psql's `\set ON_ERROR_ROLLBACK on` puts a hidden savepoint before every
  statement, so a typo inside a long manual transaction does not abort it.
- In PL/pgSQL (the function language), a `BEGIN ... EXCEPTION ... END` block is
  a savepoint. If an error happens inside the block, only the block's changes
  are undone and the function carries on. That can silently break
  all-or-nothing. Real output from the lab's buggy `transfer` function, which
  debits first and "handles" the error of the credit:
```
SELECT transfer(1, 99, 100);
             transfer
-----------------------------------
 failed: account 99 does not exist
(1 row)

SELECT sum(balance) AS total FROM accounts;
 total
--------
 900.00
```
The credit to the missing account 99 was undone by the hidden savepoint, the
debit from Ravi was not, and 100 rupees vanished. Fixed version: let the error
escape (no EXCEPTION block, or `RAISE;` inside it). Then the whole statement
fails and nothing changes:
```
SELECT transfer(1, 99, 100);
ERROR:  account 99 does not exist
CONTEXT:  PL/pgSQL function transfer(integer,integer,numeric) line 9 at RAISE
```

### 6. ACID: four promises, each with the failure it prevents
- **A - Atomicity**: all or nothing. Prevents: Ravi debited, Anu never
  credited, because the app crashed between the two UPDATEs.
- **C - Consistency**: a transaction takes the data from one valid state to
  another valid state; constraints (`CHECK`, `FOREIGN KEY`, `UNIQUE`) are never
  broken at commit. Prevents: a negative balance, or a transfer row pointing to
  account 99 that does not exist.
- **I - Isolation**: transactions running at the same time do not see each
  other's half-done work. Prevents: a report that sees Ravi already debited but
  Anu not yet credited and prints a total of 900. (Lesson 13 shows how much
  isolation each level really gives.)
- **D - Durability**: once `COMMIT` returns, the change survives a crash or a
  power cut. Prevents: the customer sees "payment successful", the server
  reboots, and the payment is gone.

### 7. The write-ahead log (WAL)
How can PostgreSQL promise durability without writing every changed table page
to disk at every commit (slow, random writes all over the disk)? It keeps a
**write-ahead log**: an append-only file of every change, in order. The rule is
in the name: the log record is written **ahead** of the data page.

You can watch it. Note the WAL position (an LSN, "log sequence number") before
and after the transfer, then decode the records with `pg_waldump`:
```
 before_lsn |     pg_walfile_name
------------+--------------------------
 0/19BC470  | 000000010000000000000001
...
 after_lsn
-----------
 0/19BC528
```
```
rmgr: Heap        len (rec/tot):     70/    70, tx:        765, lsn: 0/019BC470, prev 0/019BC438, desc: HOT_UPDATE old_xmax: 765, old_off: 6, ...
rmgr: Heap        len (rec/tot):     70/    70, tx:        765, lsn: 0/019BC4B8, prev 0/019BC470, desc: HOT_UPDATE old_xmax: 765, old_off: 8, ...
rmgr: Transaction len (rec/tot):     34/    34, tx:        765, lsn: 0/019BC500, prev 0/019BC4B8, desc: COMMIT 2026-12-21 14:43:21.255695 UTC
```
Three records for transaction 765: Ravi's row, Anu's row, and the COMMIT. At
`COMMIT`, PostgreSQL flushes the WAL up to that COMMIT record to disk with
`fsync` (a system call that waits until the disk really has the bytes) and only
then answers `COMMIT`. The changed table pages stay in memory (shared buffers)
and are written later by the **checkpointer**, which every few minutes writes
all dirty pages and records "everything up to here is in the data files".

### 8. Crash recovery, step by step
1. Transfer committed: WAL has the COMMIT record on disk; the table pages are
   still only in memory.
2. Power cut. Memory is lost. The data files hold the old balances.
3. PostgreSQL starts, sees it was not shut down cleanly, reads the last
   checkpoint position and **replays** (redoes) every WAL record after it.
4. Committed transactions come back. Changes of transactions with no COMMIT
   record are never treated as committed, so they stay invisible.

Real log from a test server killed with `pg_ctl stop -m immediate` right after
the transfer:
```
LOG:  database system was interrupted; last known up at 2026-12-21 14:43:30 UTC
LOG:  database system was not properly shut down; automatic recovery in progress
LOG:  redo starts at 0/1500CF0
LOG:  invalid record length at 0/1533758: expected at least 24, got 0
LOG:  redo done at 0/1533730 system usage: CPU: user: 0.00 s, system: 0.00 s, elapsed: 0.00 s
LOG:  database system is ready to accept connections
```
"invalid record length ... got 0" is normal: it is just the end of the log.
Afterwards Ravi had 400 and Anu 400.

### 9. Durability knobs
- `synchronous_commit` (default `on`): COMMIT waits for the WAL flush. Set to
  `off` (per session or per transaction with `SET LOCAL synchronous_commit = off`)
  and COMMIT returns before the flush. A crash can then lose the last few
  hundred milliseconds of commits, but the database never becomes corrupt. Fine
  for click logs, wrong for payments. With replicas it has more values
  (`remote_write`, `remote_apply`, lesson 17).
- `fsync` (default `on`): never turn it off on a real server. With it off, a
  power cut can corrupt the whole database, not just lose recent commits.
- Disks that lie (a write cache with no battery) break durability below the
  database. Production servers use disks or controllers with power-loss
  protection.

### 10. Transactions in application code
1. **One transaction lives on one connection.** `BEGIN` on one connection and
   `COMMIT` on another does nothing useful. The lab's `pay.sh` runs three
   separate `psql` commands, so it has three connections and three
   transactions. Real output of `./pay.sh 3 99 10`:
   ```
   ERROR:  insert or update on table "transfers" violates foreign key constraint "transfers_to_id_fkey"
   DETAIL:  Key (to_id)=(99) is not present in table "accounts".
   exit code: 0
   ```
   Kumar went from 200 to 190, no transfer was recorded, and the script even
   reported success. Fix: one connection, one `BEGIN ... COMMIT` (for psql:
   `--single-transaction` with `ON_ERROR_STOP`).
2. **Keep transactions short.** Never wait for a user, an HTTP call or an email
   inside an open transaction. An open transaction holds row locks (others
   wait) and stops VACUUM from cleaning old row versions (lesson 14). A session
   that ran `BEGIN` and then went quiet shows as `idle in transaction` in
   `pg_stat_activity`.
3. **On error, roll back and retry the whole unit,** not just the failed
   statement. Lesson 13 shows the retry loop for serialization failures.
4. With a connection pool, always end the transaction before returning the
   connection, or the next user of that connection inherits it.

## Do it
Open the lab: you will make a transfer as one transaction and prove it with
`xmin`, watch PostgreSQL answer `ROLLBACK` to your `COMMIT`, undo a mistake with
a savepoint, fix a `transfer` function that loses money through a hidden
savepoint, make it record every transfer atomically, and fix a shell script
that splits one payment across three connections.

## Check yourself
Take the quiz: what COMMIT answers after an error, what each ACID letter
prevents, what the WAL holds at commit time, and what `synchronous_commit = off`
can lose.

## Interview angle
"Explain ACID" is the warm-up: give each letter with a concrete failure it
prevents, not just the words. Then expect "how does PostgreSQL make COMMIT
durable without writing every page?" (WAL, fsync at commit, checkpoints, redo
on crash recovery). Strong candidates add the practical side: one transaction
per connection, keep transactions short, never call external services inside
one, and the PostgreSQL rule that an error aborts the whole transaction.
