### Q: Name the isolation levels and what each one prevents. What does PostgreSQL actually do?
**Mode:** no-ai

The SQL standard defines four levels by the anomalies they forbid: READ
UNCOMMITTED (allows dirty reads), READ COMMITTED (no dirty reads), REPEATABLE
READ (also no non-repeatable reads), SERIALIZABLE (result equals some one-at-a-time
order). PostgreSQL implements them with snapshots. READ UNCOMMITTED behaves as
READ COMMITTED, so dirty reads never happen. READ COMMITTED, the default, takes
a new snapshot per statement. REPEATABLE READ takes one snapshot for the whole
transaction (snapshot isolation), which also prevents phantoms, and raises
40001 when you update a row changed after your snapshot; it still allows write
skew. SERIALIZABLE adds SSI, which tracks read/write dependencies and aborts a
transaction with 40001 instead of letting an anomaly through.

**Follow-ups:**
- Do readers block writers in PostgreSQL? (No; MVCC gives readers a snapshot. Only writers of the same row wait for each other.)
- MySQL InnoDB's default is REPEATABLE READ: does it behave like PostgreSQL's? (Not exactly: plain reads use a snapshot, but locking reads and UPDATEs read the latest version and use gap locks instead of failing with 40001.)

### Q: Two requests withdraw money from the same account at the same time and one withdrawal is lost. Explain and fix.
**Mode:** no-ai

Both requests read the balance (500) before either writes, then each writes
"what I read minus amount" (400). The second write overwrites the first: a lost
update. Fixes at READ COMMITTED: do the arithmetic in one statement,
`UPDATE accounts SET balance = balance - $1 WHERE id = $2 AND balance >= $1 RETURNING balance`,
and treat 0 rows as insufficient funds; or read with `SELECT ... FOR UPDATE` so
the second request waits for the first and then reads the new value. Or use an
optimistic version column: `UPDATE ... SET balance = $new, version = version + 1
WHERE id = $id AND version = $read_version` and retry when 0 rows change. At
REPEATABLE READ or SERIALIZABLE the database detects it (40001) and the app
retries.

**Follow-ups:**
- When is optimistic locking better than FOR UPDATE? (Low contention, long think time between read and write, e.g. a form a human edits.)
- Does a CHECK (balance >= 0) constraint alone fix it? (It prevents overdraft but not the lost update: 500 - 100 written twice is 400, which is valid.)

### Q: What is write skew? Give an example and two fixes.
**Mode:** no-ai

Two transactions read the same set of rows, make a decision based on it, and
each write a different row, so no write conflict happens, but together they
break a rule that each alone respected. Example: two on-call doctors both see
"2 on call" and each sets their own row to off call; nobody is on call. Another:
two bookings both check "room 12 is free from 10 to 11" and both insert a
booking row. Fixes: run the transactions at SERIALIZABLE and retry on 40001;
or make them conflict explicitly by locking the rows the decision depends on
(`SELECT ... FOR UPDATE` on all doctors of the shift) or a parent row (the
shift, the room); or, for bookings, a constraint that enforces the rule in the
database, such as an exclusion constraint on (room, time range).

**Follow-ups:**
- Why does REPEATABLE READ not catch it? (Snapshot isolation only checks write-write conflicts on the same row; here the rows are different.)
- What does SERIALIZABLE cost? (Tracking memory, some false-positive aborts, and every caller needs a retry loop.)

### Q: An AI assistant suggested this fix for double-booking. Review it.
**Mode:** ai-pair

```sql
-- "Use SERIALIZABLE to stop double bookings"
BEGIN ISOLATION LEVEL SERIALIZABLE;
SELECT count(*) FROM bookings WHERE room = 12 AND slot = '2026-12-22 10:00';
-- app: if count = 0 then
INSERT INTO bookings (room, slot, guest) VALUES (12, '2026-12-22 10:00', 'Ravi');
COMMIT;
```
The level is right, but the advice is incomplete and partly wrong:
1. No retry. Under SERIALIZABLE, two concurrent bookings make one fail with
   40001 at INSERT or COMMIT; without a retry loop the user just sees an error.
   The loop must re-run the SELECT too.
2. Every transaction that touches bookings must also be SERIALIZABLE; SSI only
   protects transactions that run at that level.
3. The simplest real fix is a constraint: `UNIQUE (room, slot)` makes the second
   INSERT fail with a unique violation at any isolation level, no matter which
   code path inserts. For time ranges, an exclusion constraint
   (`EXCLUDE USING gist (room WITH =, during WITH &&)`).
4. Without an index on (room, slot), SSI predicate locks fall back to coarse
   relation-level locks and cause many false 40001 aborts.

**Follow-ups:**
- Would SELECT ... FOR UPDATE on the count fix it? (No: there is no existing row to lock when the room is free; lock a parent row such as rooms.id = 12 instead.)
- How would you handle the unique violation in the app? (Catch SQLSTATE 23505 and tell the user the slot was just taken.)

### Q: Why does code at REPEATABLE READ or SERIALIZABLE need a retry loop, and what must it look like?
**Mode:** no-ai

Because at those levels PostgreSQL resolves conflicts by aborting a transaction
with SQLSTATE 40001 instead of blocking or allowing an anomaly. That is
expected behaviour under concurrency, not a bug. The loop: begin, run all reads
and writes, commit; if any step raises 40001 (or 40P01 deadlock), roll back,
sleep a short random time, and start again from the beginning, with a maximum
number of attempts. Retrying a single statement is wrong because its inputs
came from the old snapshot. Side effects that cannot be repeated (emails,
payment calls) must happen after the commit, not inside the loop.

**Follow-ups:**
- How do you see how often it happens? (Count retries in app metrics; pg_stat_database has xact_rollback; log the 40001 errors.)
- Why add random jitter to the wait? (Two competitors retrying at the same instant collide again.)

### Q: Which isolation level would you choose for a nightly finance report, and why?
**Mode:** no-ai

`BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY`. The report runs many queries
over several tables, and they must all describe the same moment, or totals
will not add up (a transfer that lands between two queries is counted on one
side only). One snapshot for the whole transaction gives that, readers never
block writers, and a read-only transaction never gets an update conflict. If
the report must also match a serial order exactly, `SERIALIZABLE READ ONLY
DEFERRABLE` waits for a safe snapshot and then can never fail. I would also run
it on a replica to keep load off the primary, and watch that the long
transaction does not hold back VACUUM.

**Follow-ups:**
- What does DEFERRABLE do? (For SERIALIZABLE READ ONLY: waits until a snapshot that can never cause a serialization failure is available.)
- What is the risk of a 2-hour report transaction on the primary? (It holds back the xmin horizon, so dead rows pile up: bloat.)
