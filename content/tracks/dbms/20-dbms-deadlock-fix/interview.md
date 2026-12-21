### Q: Two transfers between the same two accounts run at the same time. What can go wrong and how do you fix it?
**Mode:** no-ai

If each transfer locks the payer's row first and the receiver's row second,
then `transfer(Ravi -> Anu)` holds Ravi's row and waits for Anu's, while
`transfer(Anu -> Ravi)` holds Anu's row and waits for Ravi's: a cycle, a
deadlock. PostgreSQL notices after `deadlock_timeout` (1 s), aborts one of
them with `ERROR: deadlock detected` (40P01) and rolls it back fully, so the
money is still correct but one transfer failed. The fix is a single global
lock order: at the start of the transaction lock both rows in ascending id
order, `SELECT 1 FROM accounts WHERE id IN ($1, $2) ORDER BY id FOR UPDATE`,
then do the updates. Now both transfers want the smaller id first, the second
one simply waits, and no cycle can form, even with three or more accounts in
a circle. I would also keep the transaction short (no external calls inside)
and keep a retry on 40P01 in the app as a safety net.

**Follow-ups:**
- Why does the money stay correct even with the deadlock? (The victim's transaction is rolled back atomically.)
- Would a single UPDATE of both rows also work? (Usually: one statement locks rows in scan order, which is the same for both, but it relies on the plan; explicit ORDER BY FOR UPDATE states the order.)

### Q: How does PostgreSQL detect deadlocks, and how do you investigate one in production?
**Mode:** no-ai

A session that has to wait for a lock sleeps first. After `deadlock_timeout`
it builds the wait-for graph (who waits for whom) and searches for a cycle
through itself. If it finds one it aborts its own transaction. To
investigate I read the server log: the `ERROR: deadlock detected` block lists
each process, the lock it waited for, who blocked it, and each process's
statement, and `CONTEXT` shows the exact line. From that I draw the cycle and
find the two code paths that take the same locks in opposite orders. I turn
on `log_lock_waits` to see long waits too, and use `pg_stat_activity` with
`pg_blocking_pids()` for live blocking. Then I fix the order and test with a
concurrent reproduction.

**Follow-ups:**
- Why not check for deadlocks immediately on every wait? (Most waits are short and end on their own; the check costs work.)
- Should you lower deadlock_timeout to 100ms? (Rarely; it only makes detection faster and adds checking overhead. Fix the order instead.)

### Q: What is the difference between a deadlock, a lock wait and a lock timeout?
**Mode:** no-ai

A lock wait is normal: B wants a row A holds and waits until A commits. A
deadlock is a cycle: A waits for B and B waits for A, so neither can ever
proceed; PostgreSQL breaks it by aborting one. A lock timeout is a limit you
set (`lock_timeout`): if any wait lasts longer, the statement is cancelled,
whether or not there is a cycle. While waiting, all three look the same in
`pg_stat_activity` (`wait_event_type = Lock`). Deadlocks are fixed by lock
ordering; long waits and timeouts are fixed by finding the slow holder (a long
transaction, an idle-in-transaction session, a migration).

**Follow-ups:**
- What is "idle in transaction" and why is it dangerous? (A session that began a transaction and stopped sending commands, still holding locks; idle_in_transaction_session_timeout helps.)
- Why set lock_timeout before ALTER TABLE in production? (It waits for an exclusive lock and everything queues behind it.)

### Q: An AI assistant suggested this fix for our deadlocks. Review it.
**Mode:** ai-pair

The AI said: "Deadlocks happen because PostgreSQL detects them too fast.
Set `deadlock_timeout = 30s` so transactions have time to finish. Also wrap
every transfer in `SERIALIZABLE` isolation, and in the app catch any error
and return success to the user so they do not see failures."

Problems:
1. A deadlock never resolves by waiting: it is a cycle. A longer
   `deadlock_timeout` only means both transfers hang for 30 seconds before one
   fails anyway, holding locks that block everyone else.
2. SERIALIZABLE does not prevent deadlocks between row locks; it adds
   serialization failures (40001) that also need retries. It is the wrong
   tool here.
3. Catching any error and reporting success is the worst part: the
   transfer was rolled back, so the user is told money moved when it did not.
The real fix: lock both rows at the start in ascending id order
(`ORDER BY id FOR UPDATE`), move the slow fraud check out of the transaction,
retry the whole transaction on 40P01 a few times with jitter, and report a
real error if it still fails. Then prove it with a concurrent test including
a three-way circle and a total-balance check.

**Follow-ups:**
- What would you log when a retry happens? (The SQLSTATE, attempt number and both account ids, so a rise in retries is visible.)
- Is there a case where retry alone is acceptable? (Rare, low-contention paths where ordering is impossible to enforce, with a strict retry limit.)

### Q: Design the transfer so it is correct under concurrency, not just deadlock-free.
**Mode:** no-ai

In one short transaction: lock both accounts by ascending id with `FOR UPDATE`;
check the payer's balance after locking (so no other transfer can change it in
between) and fail cleanly if it is too low; update both balances; insert a
ledger row (transfer_log) in the same transaction; commit. Constraints back it
up: `CHECK (balance >= 0)`, a foreign key from the ledger to accounts, and an
idempotency key (a unique request id) on the ledger so a client retry after a
timeout does not move money twice. Slow work like fraud checks happens before
the transaction. I verify with a concurrent test and an invariant: the sum of
balances never changes and every transfer has exactly one ledger row.

**Follow-ups:**
- Why check the balance after taking the lock, not before? (Before the lock another transfer can spend it: a race.)
- What does the idempotency key protect against? (The app retries after a network timeout although the first attempt committed.)
