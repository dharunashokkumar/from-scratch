---
id: dbms-isolation-levels
title: Isolation levels - when two transactions meet
track: dbms
level: 2
minutes: 45
prerequisites: [dbms-transactions-acid]
skills: [isolation-levels, lost-update, write-skew, repeatable-read, serializable, select-for-update, serialization-retry]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A real database serves hundreds of transactions at the same moment: two ATMs
take money from the same account, two doctors ask to go off call, a report adds
up balances while transfers run. Each transaction alone may be perfectly
correct, and the result together can still be wrong: money created from
nothing, money lost, a hospital with nobody on call. **Isolation levels** decide
how much one transaction can see of the others, and they are where the most
expensive bugs in backend code hide, because they only show up under load.
Interviewers love "what is a lost update and how do you prevent it?".

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** The bank hangs its ledger on a wall. Two clerks, A and
B, serve two customers at the same time. A clerk works with pencil slips and
pins a finished page onto the wall only at the end of the job (commit). How a
clerk *looks* at the wall decides what can go wrong:

- transaction = one clerk doing one job from start to finish
- uncommitted change = a pencil slip still on the clerk's desk
- dirty read = peeking at the other clerk's pencil slip (PostgreSQL never allows it)
- READ COMMITTED = look at the wall again every time you need a number (you may see newly pinned pages between two looks)
- REPEATABLE READ = take a photo of the wall at your first look and read only the photo until the job ends; if you try to change a line that was changed on the wall after your photo, the supervisor refuses (error 40001)
- SERIALIZABLE = the photo plus a supervisor who notes what every clerk read and wrote, and cancels one clerk whenever the result could not have happened with the clerks taking turns
- snapshot = the photo (which committed changes this transaction can see)
- `SELECT ... FOR UPDATE` = put your hand on the ledger line: the other clerk must wait until you finish
- serialization failure 40001 = the supervisor's "start the whole job again"

The things that can go wrong, and which level stops them in PostgreSQL:

```
anomaly              what happens                                     READ COMMITTED  REPEATABLE READ  SERIALIZABLE
dirty read           read another's uncommitted change                never           never            never
non-repeatable read  same row read twice, different values            possible        prevented        prevented
phantom read         same WHERE read twice, new rows appear           possible        prevented        prevented
lost update          two read 500, both write 400, one -100 is lost   possible        error 40001      error 40001
write skew           two read "2 on call", both leave different rows  possible        possible         error 40001
```

🎬 **What the database does, step by step.** Ravi has 500. Two ATMs call
`withdraw(1, 100)` at the same moment. The function reads the balance, waits
1 second for the bank network, then writes "balance I read - 100". Default level
READ COMMITTED.

```
time   ATM A (session 1)                      ATM B (session 2)                       Ravi on disk
-----  -------------------------------------  --------------------------------------  ------------------
0.00   SELECT balance -> 500 (v_balance=500)                                          500
0.05                                          SELECT balance -> 500 (v_balance=500)   500 (A not done)
0.05   pg_sleep(1) ...                        pg_sleep(1) ...                         500
1.00   UPDATE SET balance = 500-100           (sleeping)                              400 (A's lock)
1.00   COMMIT, returns 400                                                            400
1.05                                          UPDATE SET balance = 500-100            400
1.05                                          COMMIT, returns 400                     400
end    two withdrawals of 100 paid out, balance only went down by 100  -> 100 lost

Same race with the fix: SELECT balance ... FOR UPDATE
0.00   SELECT ... FOR UPDATE -> 500, row locked                                       500, locked by A
0.05                                          SELECT ... FOR UPDATE -> waits for A    500, locked by A
1.00   UPDATE SET balance = 400; COMMIT       (still waiting)                         400, lock released
1.00                                          lock granted, reads the NEW row -> 400  400, locked by B
2.00                                          UPDATE SET balance = 300; COMMIT        300
end    300 = 500 - 100 - 100: correct

Same race under REPEATABLE READ, no lock
0.00   BEGIN RR; SELECT -> 500 (photo at 0.00)                                        500
0.05                                          BEGIN RR; SELECT -> 500 (photo)         500
1.00   UPDATE -> 400; COMMIT                                                          400
1.05                                          UPDATE -> ERROR 40001 could not         400
                                              serialize access due to concurrent update
1.05                                          ROLLBACK, app retries: new photo -> 400,
                                              UPDATE -> 300; COMMIT                   300
```

What if you "fix" the lost update by switching to REPEATABLE READ but never add
a retry loop? Instead of losing money, every second concurrent withdrawal now
fails with error 40001 and the customer sees "transaction failed" at the ATM.

## Learn

### 1. Two sessions, one table
Every psql window is a separate **session** (a connection with its own
transactions). To see concurrency problems you need two sessions working on the
same rows at the same time. The bank for this lesson:
```
 id | owner | balance
----+-------+---------
  1 | Ravi  |  500.00
  2 | Anu   |  300.00
  3 | Kumar |  200.00
  4 | Priya |    0.00
```
An **anomaly** is a result that could never happen if the transactions ran one
after the other. An **isolation level** is a promise about which anomalies
cannot happen. The SQL standard names four levels: READ UNCOMMITTED, READ
COMMITTED, REPEATABLE READ, SERIALIZABLE. PostgreSQL's default is READ
COMMITTED:
```
 default_transaction_isolation
-------------------------------
 read committed
```

### 2. Dirty read: PostgreSQL never does it
A **dirty read** is reading data another transaction has not committed yet (it
may still roll back). Session A runs `BEGIN; UPDATE accounts SET balance = 0
WHERE id = 1;` and does not commit. Session B, even when it asks for the lowest
level, sees the committed value:
```
BEGIN TRANSACTION ISOLATION LEVEL READ UNCOMMITTED;
SELECT balance FROM accounts WHERE id = 1;
 balance
---------
  500.00
```
In PostgreSQL, READ UNCOMMITTED behaves exactly like READ COMMITTED.

### 3. Non-repeatable read
Session A reads Ravi twice in one READ COMMITTED transaction; between the two
reads, session B commits `UPDATE accounts SET balance = 400 WHERE id = 1`.
Real output of session A:
```
BEGIN;
BEGIN
SELECT balance FROM accounts WHERE id = 1;
 balance
---------
  500.00
(1 row)

SELECT balance FROM accounts WHERE id = 1;
 balance
---------
  400.00
(1 row)

COMMIT;
COMMIT
```
Same row, same transaction, two answers. Why: in READ COMMITTED **each
statement** takes a fresh **snapshot**, a picture of which transactions have
committed at that moment. The lab's `report.sh` prints the bank total twice and
gets `total=1000.00` and then `total=1001.00` when a deposit lands in between.

### 4. Phantom read
A **phantom** is a new row that appears when you repeat a query with the same
WHERE. Session A counts accounts with at least 100; session B inserts Meena
with 250 and commits; session A counts again:
```
SELECT count(*) FROM accounts WHERE balance >= 100;
 count
-------
     3
(1 row)

SELECT count(*) FROM accounts WHERE balance >= 100;
 count
-------
     4
(1 row)
```
Under REPEATABLE READ, the same experiment printed 3 both times.

### 5. REPEATABLE READ is snapshot isolation
`BEGIN ISOLATION LEVEL REPEATABLE READ` takes **one** snapshot at the first
statement and uses it until COMMIT. That removes non-repeatable reads and, in
PostgreSQL (more than the standard asks), phantoms too. This is called
**snapshot isolation**. Readers never wait for writers and writers never wait
for readers (lesson 14 shows how: MVCC).

There is a price. If your transaction tries to **update a row that someone else
changed and committed after your snapshot**, PostgreSQL cannot both keep your
photo and keep their change, so it stops you. Real output (session B committed
an update of Ravi's row in between):
```
BEGIN ISOLATION LEVEL REPEATABLE READ;
BEGIN
SELECT balance FROM accounts WHERE id = 1;
 balance
---------
  400.00
(1 row)

UPDATE accounts SET balance = balance - 50 WHERE id = 1;
ERROR:  could not serialize access due to concurrent update
```
The error code (SQLSTATE) is **40001**, `serialization_failure`. In psql, type
`\echo :LAST_ERROR_SQLSTATE` to see it. The only correct reaction is ROLLBACK
and run the whole transaction again.

### 6. Lost update, and the two standard fixes
A **lost update** is two transactions both reading a value, both computing a
new value from what they read, and the second write wiping out the first. Real
output of two concurrent `SELECT withdraw(1, 100)` calls from the lab, starting
from 500:
```
 withdraw
----------
   400.00
 withdraw
----------
   400.00
 id | owner | balance
----+-------+---------
  1 | Ravi  |  400.00
```
Two withdrawals paid, one recorded. Under READ COMMITTED the second UPDATE
waits for the first one's row lock, then simply writes its value. Fixes that
work at the default level:
1. **Let the database do the arithmetic.** `UPDATE accounts SET balance =
   balance - 100 WHERE id = 1 AND balance >= 100;` reads and writes in one
   statement under the row lock; when the second UPDATE gets the lock, it
   re-reads the latest row. Check that one row was updated (`NOT FOUND` in
   PL/pgSQL, `rowcount` in apps) to detect "insufficient funds".
2. **Lock the row when you read it.** `SELECT balance FROM accounts WHERE id = 1
   FOR UPDATE;` takes the row lock at read time; the second reader waits until
   the first commits, then reads the new value. Use this when the logic between
   read and write is too complex for one UPDATE.
3. Or run at REPEATABLE READ / SERIALIZABLE and retry on 40001.

### 7. Write skew: the anomaly snapshots miss
The hospital rule: at least one doctor stays on call per shift. Priya and Meena
are both on the night shift. Each runs: count the on-call night doctors; if 2 or
more, set **my own** row to off call. Both start at the same time, both count 2,
Priya updates Priya's row and Meena updates Meena's row. Different rows, so no
row lock collides and REPEATABLE READ sees no conflict. Real result after both
REPEATABLE READ transactions committed:
```
 name  | shift | on_call
-------+-------+---------
 Kumar | day   | t
 Priya | night | f
 Meena | night | f
```
Nobody on call. This is **write skew**: two transactions read overlapping data
and each writes a different part of it, based on a fact that the other one
changed. Fixes:
1. **SERIALIZABLE.** Same experiment, both at SERIALIZABLE; the second one got:
   ```
   ERROR:  could not serialize access due to read/write dependencies among transactions
   DETAIL:  Reason code: Canceled on identification as a pivot, during write.
   HINT:  The transaction might succeed if retried.
   ```
   Meena's retry then counts 1 doctor and is refused correctly.
2. **Make the transactions collide on purpose.** Lock all rows the decision
   depends on: `SELECT ... FROM doctors WHERE shift = 'night' FOR UPDATE;` before
   counting. Or lock one parent row (for example a `shifts` row) that every
   such transaction must lock first.

### 8. The standard table versus what PostgreSQL really does
```
level             SQL standard allows                 PostgreSQL 17 really
----------------  ----------------------------------  ------------------------------------------
READ UNCOMMITTED  dirty, non-repeatable, phantom      same as READ COMMITTED (no dirty reads)
READ COMMITTED    non-repeatable, phantom             new snapshot per statement (default)
REPEATABLE READ   phantom                             one snapshot per transaction; no phantoms;
                                                      40001 on concurrent update; write skew possible
SERIALIZABLE      nothing                             snapshot + SSI tracking; 40001 instead of anomalies
```
**SSI** (serializable snapshot isolation, PostgreSQL 9.1+) runs like
REPEATABLE READ but also records what each transaction read (as `SIReadLock`
entries in `pg_locks`). When it finds a dangerous pattern of "I read what you
then wrote, and you read what I then wrote", it aborts one transaction. It
never blocks extra; it cancels.

### 9. Choosing and setting the level
Three ways:
```sql
BEGIN ISOLATION LEVEL REPEATABLE READ;                 -- for this transaction
BEGIN; SET TRANSACTION ISOLATION LEVEL SERIALIZABLE;   -- must be the first statement
ALTER DATABASE lab SET default_transaction_isolation = 'serializable';  -- new sessions
```
Set it too late and PostgreSQL refuses:
```
ERROR:  SET TRANSACTION ISOLATION LEVEL must be called before any query
```
`SHOW transaction_isolation;` tells you the current one. A practical guide:
1. **READ COMMITTED** (default): fine when each write is a single atomic
   statement or uses `FOR UPDATE`. Most web apps live here.
2. **REPEATABLE READ** (often with `READ ONLY`): reports and exports that read
   many tables and must see one consistent moment. `pg_dump` uses it.
3. **SERIALIZABLE**: business rules that span several rows ("at least one on
   call", "no double booking of room 12") when you do not want to reason about
   every lock. Costs some throughput and needs retries.

### 10. The retry loop (mandatory at REPEATABLE READ and SERIALIZABLE)
A serialization failure is not a bug; it is the database asking you to run the
transaction again from the start. The lab's `bonus.sh` run twice at once prints
`ERROR:  could not serialize access due to concurrent update` for one of them.
The shape of the fix in any language:
1. Start the transaction, do all reads and writes, COMMIT.
2. If the error's SQLSTATE is `40001` (serialization failure) or `40P01`
   (deadlock), roll back, wait a short random time, and go to step 1.
3. Give up after a few tries (say 5) and report the error.
4. Never retry only the failed statement: the reads before it came from an old
   snapshot and must be repeated.

Keep transactions short so retries are cheap, and do not put side effects that
cannot be repeated (sending an email, calling a payment API) inside the retried
block.

## Do it
Open the lab: you will fix a report that prints two different totals, catch
SQLSTATE 40001 with your own hands in two terminals, fix an ATM function that
loses updates and overdraws, fix the on-call write skew, and give a REPEATABLE
READ script a correct retry loop. The checker runs two sessions at the same
time against your code.

## Check yourself
Take the quiz: name the anomaly from a story, what each level prevents in
PostgreSQL, which fix stops write skew, and what to do with error 40001.

## Interview angle
Expect "what isolation levels exist and what does each prevent?" Answer with
the standard table, then say what PostgreSQL really does (no dirty reads ever,
REPEATABLE READ is snapshot isolation, SERIALIZABLE is SSI). Then expect a
concrete race: "two requests withdraw at once" (atomic UPDATE or `FOR UPDATE`),
or "two doctors go off call" (write skew: SERIALIZABLE with retry, or lock the
rows the decision reads). Saying "and the app must retry on 40001" unprompted
is a strong signal.
