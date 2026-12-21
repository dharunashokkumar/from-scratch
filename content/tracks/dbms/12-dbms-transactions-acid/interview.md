### Q: Explain ACID with a concrete example for each letter.
**Mode:** no-ai

Use a bank transfer of 100 from Ravi to Anu. **Atomicity**: the debit and the
credit are one unit; if the app crashes after the debit, the transaction is
rolled back and Ravi still has the 100. **Consistency**: the transaction moves the data from one valid state to
another; constraints such as `CHECK (balance >= 0)` and foreign keys are never
broken at commit, so a transfer that would overdraw is refused. **Isolation**:
concurrent transactions do not see each other's half-done work, so a report
never sees the money "in flight" and a total of 900; how strong this is depends
on the isolation level. **Durability**: once COMMIT returns, the change survives
a crash, because the WAL was flushed to disk before the reply.

**Follow-ups:**
- Is the C in ACID the same as the C in CAP? (No. ACID C is about constraints and invariants; CAP C is about replicas agreeing.)
- Which of the four does the application itself still have to get right? (Consistency of business rules not written as constraints, and choosing what goes in one transaction.)

### Q: What happens in PostgreSQL when one statement inside a transaction fails?
**Mode:** no-ai

The whole transaction becomes aborted. Every later statement fails with
"current transaction is aborted, commands ignored until end of transaction
block", and COMMIT ends it with a rollback (psql prints `ROLLBACK`). Nothing done
in the transaction is kept. To survive an expected error and continue, set a
`SAVEPOINT` before the risky statement and `ROLLBACK TO SAVEPOINT` after the
error; psql's `ON_ERROR_ROLLBACK` and PL/pgSQL `EXCEPTION` blocks do exactly
that automatically. MySQL/InnoDB behaves differently: by default only the
failed statement is rolled back and the transaction continues.

**Follow-ups:**
- What does the driver in your language do when COMMIT fails? (Raises an error; the app must treat the whole unit as not done.)
- Why are savepoints not free? (Each one is a subtransaction; thousands in one transaction cost memory and can slow down visibility checks.)

### Q: How does PostgreSQL make a commit durable without writing every changed page to disk at commit time?
**Mode:** no-ai

With the write-ahead log. Every change is first described in the WAL, an
append-only sequential log. At COMMIT, PostgreSQL flushes the WAL up to the
commit record with fsync and only then replies. The changed table pages stay in
shared buffers and are written later by the background writer and the
checkpointer. A checkpoint marks "all changes up to this WAL position are in
the data files". After a crash, recovery starts at the last checkpoint and
replays WAL records, so every committed change is redone; changes without a
commit record stay invisible. Sequential WAL writes are much cheaper than
random page writes, and many commits can share one flush (group commit).

**Follow-ups:**
- What does synchronous_commit = off change? (COMMIT returns before the flush; a crash can lose the last moments of commits but never corrupts data.)
- Why is fsync = off dangerous? (Pages and WAL can reach disk out of order; a power cut can leave the database corrupt.)
- What makes recovery after a crash slow? (A lot of WAL since the last checkpoint; checkpoint_timeout and max_wal_size control that.)

### Q: An AI assistant wrote this Python transfer endpoint. Review it.
**Mode:** ai-pair

```python
conn = psycopg.connect(DSN, autocommit=True)

def transfer(src, dst, amount):
    cur = conn.cursor()
    cur.execute("UPDATE accounts SET balance = balance - %s WHERE id = %s", (amount, src))
    try:
        cur.execute("UPDATE accounts SET balance = balance + %s WHERE id = %s", (amount, dst))
    except Exception as e:
        log.warning("credit failed: %s", e)
    notify_bank_api(src, dst, amount)   # HTTP call, can take seconds
    return {"status": "ok"}
```
Problems, most serious first:
1. `autocommit=True` makes each UPDATE its own transaction, so the debit
   commits even if the credit fails: money disappears. Use one transaction:
   `with conn.transaction():` around both UPDATEs.
2. The `except` swallows the error and still returns "ok". Errors must abort the
   whole transfer and reach the caller.
3. An UPDATE that matches no row is not an error: `dst` = 99 updates 0 rows.
   Check `cur.rowcount == 1` (or `RETURNING`) and raise otherwise.
4. The HTTP call must not sit inside the transaction (it would hold row locks
   for seconds). Commit first, then call the API, and handle its failure with a
   separate status update or an outbox table.
5. One global connection shared by all requests is not safe for concurrent
   requests; use a pool and one connection per request.
6. Concurrency: two transfers from the same account can both pass an app-side
   balance check; rely on the `CHECK (balance >= 0)` constraint or lock the row
   (lesson 13).

**Follow-ups:**
- How would you make the transfer idempotent if the client retries? (A unique transfer id from the client, stored in a transfers table with a UNIQUE constraint, inserted in the same transaction.)
- What is the outbox pattern? (Write the "send to bank" message into a table in the same transaction; a separate worker sends it and marks it sent.)

### Q: When would you use a savepoint in real code?
**Mode:** no-ai

When one step inside a larger transaction may fail and you have a planned way
to continue. Example: importing 1,000 orders in one transaction where a few rows
may violate a constraint: set a savepoint before each row, and on error roll
back to it, record the bad row, and go on, so the good rows still commit
together. ORMs use savepoints for nested transactions (Django's nested
`atomic()`, SQLAlchemy's `begin_nested()`). I would not use them for every
statement in a hot path, because each savepoint is a subtransaction with a cost.

**Follow-ups:**
- What is the difference between RELEASE SAVEPOINT and ROLLBACK TO SAVEPOINT? (RELEASE keeps the changes and forgets the marker; ROLLBACK TO undoes the changes after it.)
- Is a savepoint a nested commit? (No. Nothing is permanent until the outer COMMIT.)

### Q: Our app has many sessions in state "idle in transaction". Why is that bad and how do you fix it?
**Mode:** no-ai

"Idle in transaction" means the client ran BEGIN, did some work, and is now
doing something else without committing. Such a session keeps its row locks, so
other writers wait, and keeps an old snapshot, so VACUUM cannot remove dead row
versions created after it started: tables bloat. Find them with
`SELECT pid, now() - xact_start, query FROM pg_stat_activity WHERE state = 'idle in transaction'`.
Fix the code (commit or roll back on every path, no external calls inside a
transaction, return connections to the pool only after the transaction ends)
and set a safety net: `idle_in_transaction_session_timeout = '60s'` makes
PostgreSQL end such sessions.

**Follow-ups:**
- Which setting limits a whole transaction, not just idle time? (transaction_timeout, new in PostgreSQL 17, and statement_timeout for single statements.)
- How do you end one bad session by hand? (SELECT pg_terminate_backend(pid);)
