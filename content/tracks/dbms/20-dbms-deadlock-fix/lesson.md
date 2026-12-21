---
id: dbms-deadlock-fix
title: Fix a deadlock - money transfers that fail at random (break-fix)
track: dbms
level: 3
minutes: 45
prerequisites: [dbms-transactions-acid, dbms-locking-mvcc, dbms-postgres-admin]
skills: [deadlocks, row-locks, wait-for-graph, lock-ordering, select-for-update, deadlock-timeout, retry-on-deadlock, lock-timeout]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Deadlocks are the classic concurrency bug in any system that moves money,
stock or seats. They never show up when one developer tests alone; they show
up in production, at random, under load, as `ERROR: deadlock detected`. The
interview question "two transfers between the same two accounts at the same
time: what can go wrong and how do you fix it?" tests whether you understand
locks, transactions and ordering, not just SQL syntax. In this lesson you
reproduce a real deadlock in PostgreSQL, read the server's report, and fix
the transfer function so it can never happen again.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A small bank keeps every customer's passbook in
its own locked drawer, one key per drawer, and a clerk must hold the key of a
drawer to write in that passbook. Clerk 1 is doing "Ravi pays Anu 100": they
take the key to Ravi's drawer, write "-100", then go to get the key to Anu's
drawer. At the same moment Clerk 2 is doing "Anu pays Ravi 50": they take
the key to Anu's drawer, write "-50", then go to get the key to Ravi's
drawer. Clerk 1 waits for Anu's key, which Clerk 2 holds. Clerk 2 waits for
Ravi's key, which Clerk 1 holds. Neither will ever let go, because each one
only returns keys when their whole job is done. That is a **deadlock**. Once
a second has passed, the bank manager walks around, sees the circle, and tells
one clerk "stop, undo what you wrote and give your key back". The other
clerk finishes. The fix is a bank rule: **always take drawer keys in drawer
number order**. Then both clerks first ask for drawer 1; one gets it, the
other simply waits in line, and a circle can never form.

- transaction = one clerk's whole job (all of it happens, or none of it)
- row lock = holding the key to one drawer (others who want to write there must wait)
- `UPDATE` / `SELECT ... FOR UPDATE` = taking a key (kept until COMMIT or ROLLBACK)
- lock wait = standing in line for a key that someone else holds (normal, ends when they finish)
- deadlock = two clerks each holding the key the other needs (never ends by itself)
- wait-for graph = the manager's drawing of "who waits for whom" (a circle means deadlock)
- `deadlock_timeout` = how long the manager lets someone wait before checking for a circle (1 second)
- deadlock victim = the clerk who is told to undo their work (gets `ERROR: deadlock detected`)
- lock ordering = the rule "take keys in drawer number order" (no circle possible)
- `pg_sleep(0.5)` in the function = the clerk stopping to phone the fraud-check office while holding a key

Ways to deal with it:

```
fix                                  plain meaning                                   effect
lock in one global order             always lock the smaller account id first         circle impossible; the second session just waits
lock all rows up front               one SELECT ... ORDER BY id FOR UPDATE first        same, and you hold all keys before doing any work
shorter transactions                 no phone calls (API calls) while holding keys     waits are shorter, deadlocks rarer, not impossible
retry on deadlock (SQLSTATE 40P01)   if you are the victim, start the job again        hides the symptom; still needed as a safety net
lock_timeout = '2s'                  give up if you wait too long                      a long wait becomes an error, not a hang
NOWAIT / SKIP LOCKED                 do not wait at all / take a free row instead      good for job queues, not for transfers
advisory lock                        an app-defined key, e.g. per account pair         works, but every code path must use it
```

🎬 **What the database does, step by step.** Balances: Ravi (1) 1000,
Anu (2) 1000. Session 1 runs `transfer(1, 2, 100)`, session 2 runs
`transfer(2, 1, 50)`, both at time 0.

```
time    session 1: transfer(1,2,100)            session 2: transfer(2,1,50)             locks held / waiting
------  --------------------------------------  --------------------------------------  -----------------------------------
0.00 s  BEGIN (the function call)               BEGIN                                   -
0.00 s  UPDATE accounts ... WHERE id = 1        UPDATE accounts ... WHERE id = 2        S1 holds row 1, S2 holds row 2
        row 1 -> 900 (only S1 sees it)          row 2 -> 950 (only S2 sees it)
0.00 s  pg_sleep(0.5) (fraud check)             pg_sleep(0.5)                           S1: row 1   S2: row 2
0.50 s  UPDATE ... WHERE id = 2                 -                                       S1 WAITS for row 2 (S2 has it)
0.50 s  (waiting)                               UPDATE ... WHERE id = 1                 S2 WAITS for row 1 (S1 has it)
0.50 s  (waiting)                               (waiting)                               cycle: S1 -> S2 -> S1
1.50 s  S1 has waited deadlock_timeout (1 s):   (waiting)                               S1 builds the wait-for graph
        checks the graph, finds the cycle
1.50 s  ERROR: deadlock detected                (waiting)                               S1 rolls back: row 1 back to 1000,
        whole transaction rolled back                                                   row 1 lock released
1.50 s  -                                       gets row 1, row 1 -> 1050               S2 holds rows 1 and 2
1.50 s  -                                       INSERT transfer_log, COMMIT             no locks
result                                          Ravi 1050, Anu 950, total 2000           transfer(1,2,100) LOST, client got an error

Which session is the victim depends on who checks first; either one can lose.

AFTER THE FIX (lock both rows first, in id order)
0.00 s  SELECT ... id IN (1,2) ORDER BY id      SELECT ... id IN (2,1) ORDER BY id      both ask for row 1 first
        FOR UPDATE: locks row 1                 FOR UPDATE: WAITS for row 1             S1: rows 1,2   S2: waiting
        then locks row 2                        (holds nothing yet)
0.00 s  UPDATE id 1 -> 900                      (waiting)                               plain lock wait, no cycle
0.50 s  UPDATE id 2 -> 1100, log, COMMIT        (waiting)                               S1 releases rows 1 and 2
0.50 s  -                                       locks row 1, then row 2                 S2: rows 1,2
0.50 s  -                                       UPDATE id 2 -> 1050, sleep 0.5
1.00 s  -                                       UPDATE id 1 -> 950, log, COMMIT         no locks
result                                          Ravi 950, Anu 1050, total 2000           both transfers done, no error
```

What if you only add a retry loop and keep the slow call between the two
updates? Transfers stop failing, but every collision now costs a full
second of waiting plus a redo, and under real load the retries pile up into
a slowdown that is harder to see than the original error.

## Learn

### 1. Row locks: who holds a key and for how long
When a transaction changes a row (`UPDATE`, `DELETE`) or reads it with
`SELECT ... FOR UPDATE`, PostgreSQL takes a **row lock** on it. Other
transactions can still **read** the old version (that is MVCC, lesson 14),
but anyone else who wants to **change or lock** that row must wait. The lock
is held until the transaction ends with `COMMIT` or `ROLLBACK`, not until
the statement ends. A plpgsql function called with `SELECT transfer(...)`
runs inside one transaction, so every row it touched stays locked until the
function returns and the statement commits.

### 2. A plain lock wait is normal
Session A runs `BEGIN; UPDATE accounts SET balance = balance - 10 WHERE id = 1;`
and then does slow work. Session B runs `UPDATE accounts ... WHERE id = 1` and
hangs. Real output while B waits:
```
lab=# SELECT pid, state, wait_event_type, wait_event, pg_blocking_pids(pid) AS blocked_by,
             left(query, 50) AS query FROM pg_stat_activity
      WHERE datname = 'lab' AND pid <> pg_backend_pid() ORDER BY pid;
 pid | state  | wait_event_type |  wait_event   | blocked_by |                       query
-----+--------+-----------------+---------------+------------+----------------------------------------------------
 292 | active | Timeout         | PgSleep       | {}         | SELECT pg_sleep(3)
 295 | active | Lock            | transactionid | {292}      | UPDATE accounts SET balance = balance + 0 WHERE id
```
Read it: process 295 is waiting on a `Lock`, and `pg_blocking_pids` says the
blocker is 292. Why "transactionid"? A row lock is recorded on the row itself;
a waiter waits for the **transaction** that holds it to finish. With
`log_lock_waits = on`, the server log says so after `deadlock_timeout`:
```
LOG:  process 295 still waiting for ShareLock on transaction 817 after 1000.264 ms
LOG:  process 295 acquired ShareLock on transaction 817 after 2503.919 ms
```
When A commits, B continues. This is **not** a deadlock: the waiting line
has an end, because A is not waiting for anyone.

### 3. A deadlock is a circle of waiting
A **deadlock** happens when transactions wait for each other in a circle, so
no one can ever continue. Draw a **wait-for graph**: one dot per transaction,
an arrow from X to Y when X waits for a lock Y holds.
1. Session 1 holds row 1 and waits for row 2: arrow S1 -> S2.
2. Session 2 holds row 2 and waits for row 1: arrow S2 -> S1.
3. S1 -> S2 -> S1 is a **cycle**. A cycle means deadlock.
Circles can be bigger. In the lab check, transfers 3->4, 4->5 and 5->3 run
together: each locks its payer, then waits for the next one's payer, giving
S3 -> S4 -> S5 -> S3. Any fix must handle that too, not just pairs.

Two conditions make a deadlock possible: sessions **hold** one lock while
**waiting** for another, and they take locks in **different orders**.
Remove either one and deadlocks are impossible.

### 4. How PostgreSQL finds and breaks it
Checking for cycles is not free, so PostgreSQL is optimistic:
1. A session that has to wait first just sleeps.
2. If it is still waiting after `deadlock_timeout` (default `1s`), it builds
   the wait-for graph and looks for a cycle that includes itself.
3. If it finds one, it **cancels its own transaction** with
   `ERROR: deadlock detected` (SQLSTATE `40P01`). The whole transaction is
   rolled back, every lock it held is released, and the other session
   continues.
4. If there is no cycle, it keeps waiting (and with `log_lock_waits` logs a
   "still waiting" line).
```
lab=# SHOW deadlock_timeout;
 deadlock_timeout
------------------
 1s
```
That is why the lab's broken run takes about 1.5 seconds: 0.5 s of sleep,
then 1 s of waiting before the check. Because of rollback, the money is still
correct (no half transfer), but a transfer the customer asked for did not
happen and the app got an error.

### 5. Reading the deadlock report
The client sees a short version. The server log (here in `$PGDATA/log/`) has
the full report. Real output from the lab:
```
LOG:  process 165 detected deadlock while waiting for ShareLock on transaction 778 after 1000.184 ms
DETAIL:  Process holding the lock: 166. Wait queue: .
CONTEXT:  while updating tuple (0,1) in relation "accounts"
        SQL statement "UPDATE accounts SET balance = balance + amount WHERE id = to_id"
        PL/pgSQL function transfer(integer,integer,numeric) line 8 at SQL statement
STATEMENT:  SELECT transfer(2, 1, 50)
ERROR:  deadlock detected
DETAIL:  Process 165 waits for ShareLock on transaction 778; blocked by process 166.
        Process 166 waits for ShareLock on transaction 779; blocked by process 165.
        Process 165: SELECT transfer(2, 1, 50)
        Process 166: SELECT transfer(1, 2, 100)
```
Read it in this order:
1. The two `Process ... waits for ... blocked by` lines are the cycle:
   165 waits for 166 and 166 waits for 165.
2. `Process 165: ...` and `Process 166: ...` give each side's statement:
   the two opposite transfers.
3. `CONTEXT` shows where the victim was stuck: line 8 of `transfer`, the
   second UPDATE, on tuple `(0,1)` (page 0, item 1: Ravi's row).
4. Conclusion: both sessions run the same function, but with the arguments
   swapped, so they lock the same two rows in opposite orders.

### 6. Fix 1: one global lock order
Take both locks at the start, always in the same order:
```sql
PERFORM 1 FROM accounts WHERE id IN (from_id, to_id) ORDER BY id FOR UPDATE;
```
Step by step: the rows are found, **sorted by id**, and then locked one by
one in that order. You can see the order in the plan: `LockRows` sits on top
of `Sort`.
```
 LockRows  (cost=9.52..9.54 rows=2 width=14)
   ->  Sort  (cost=9.52..9.52 rows=2 width=14)
         Sort Key: id
         ->  Bitmap Heap Scan on accounts  (cost=4.17..9.51 rows=2 width=14)
               Recheck Cond: (id = ANY ('{1,2}'::integer[]))
```
Now `transfer(1,2)` and `transfer(2,1)` both ask for row 1 first. One gets it,
the other waits holding **nothing**, so no circle can form. The same works
for any circle (3->4->5->3): everyone climbs the ids in the same direction,
and a circle would need someone to go back down. In the lab, after the fix,
`./run-transfers.sh` prints both transfers succeeding and Ravi 950, Anu 1050.

### 7. Fix 2: keep transactions short
The `pg_sleep(0.5)` stands for a call to a fraud-check service in the middle
of the transaction. While it runs, the row locks are held and everyone else
waits. Do slow work **before** `BEGIN` (check fraud, then open a short
transaction that only moves the money). Short transactions make waits short
and make deadlocks rarer, but only a lock order makes them impossible.

### 8. Fix 3: retry, as a safety net
Even with careful ordering, a big app has many code paths, so treat
`40P01` (and `40001`, serialization failure) as "retry the whole
transaction", with a small random delay and a limit. Inside plpgsql it looks
like this (tested in the lab, passes the check too):
```sql
LOOP
  BEGIN
    -- the two UPDATEs and the INSERT
    RETURN;
  EXCEPTION WHEN deadlock_detected THEN
    tries := tries + 1;
    IF tries >= 5 THEN RAISE; END IF;
    PERFORM pg_sleep(random() * 0.2);
  END;
END LOOP;
```
The `BEGIN ... EXCEPTION` block is a **savepoint**: on error, only its work
is rolled back, its locks are released, and the loop tries again. In app code
you retry the whole transaction from `BEGIN`.

### 9. Other tools you should name
- `SET lock_timeout = '2s'`: give up waiting after 2 s with
  `ERROR: canceling statement due to lock timeout`. Protects against long
  waits behind a stuck session (and is essential before `ALTER TABLE` in
  production).
- `FOR UPDATE NOWAIT`: fail at once if the row is locked
  (`ERROR: could not obtain lock on row in relation "accounts"`).
- `FOR UPDATE SKIP LOCKED`: skip locked rows; perfect for job queues where
  any free job will do.
- Advisory locks (`pg_advisory_xact_lock(key)`): a lock on a number you
  choose, released at commit. Works if every code path uses it.

### 10. Deadlock versus lock wait versus lock timeout
1. **Lock wait**: B waits for A; A finishes; B continues. Normal.
2. **Deadlock**: A waits for B and B waits for A. Never ends alone;
   PostgreSQL kills one after `deadlock_timeout`. Fix the order.
3. **Lock timeout**: B waited longer than `lock_timeout`; B gives up. There
   may be no cycle at all, just a slow holder. Fix the holder.
In `pg_stat_activity` all three look the same while waiting
(`wait_event_type = Lock`); the log and the error tell them apart.

## Do it
Open the break-fix lab. Run `/lab/run-transfers.sh` to see "deadlock
detected", read the report in `$PGDATA/log/`, draw the cycle, then fix
`transfer()` with `CREATE OR REPLACE FUNCTION` so that pairs and the
three-way circle all succeed and the money adds up. Keep the `pg_sleep`: the
checker wants a fix that is correct even when transactions are slow.

## Check yourself
Take the quiz: lock wait versus deadlock, what `deadlock_timeout` does, which
transaction is rolled back, why ordering removes cycles, and which error code
to retry on.

## Interview angle
Draw the two transfers on a timeline and the cycle in the wait-for graph.
Say how PostgreSQL detects it (after `deadlock_timeout`, the waiter checks
for a cycle and aborts itself with 40P01) and that the victim's transaction
is fully rolled back. Give the real fix, one global lock order (lock both
accounts by ascending id with `FOR UPDATE`), then the supporting ones: short
transactions with no network calls inside, retries on 40P01 in the app, and
`lock_timeout`. Strong candidates explain why a retry alone is not a fix
and can tell a deadlock from a plain lock wait in `pg_stat_activity` and
the logs.
