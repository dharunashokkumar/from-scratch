### Q: How does PostgreSQL let readers and writers work at the same time?
**Mode:** no-ai

MVCC. Every row version carries xmin (the transaction that created it) and
xmax (the one that deleted, updated or locked it). An UPDATE never overwrites in
place: it writes a new version and sets xmax on the old one. Each statement or
transaction reads with a snapshot, the set of transactions committed when it
started, and sees only versions valid for that snapshot. So a reader keeps
reading the old version while a writer creates the new one; nobody waits. Only
two writers of the same row wait, through row locks. The cost is garbage: old
versions become dead tuples that VACUUM must clean, and transaction ids must be
frozen before they wrap around.

**Follow-ups:**
- How is this different from Oracle or MySQL InnoDB? (They update in place and keep old versions in an undo log; PostgreSQL keeps old versions in the table itself, hence VACUUM.)
- What is a HOT update? (Heap-only tuple: when no indexed column changes and the page has room, the new version stays on the same page and indexes are not touched.)

### Q: A table is 40 GB but holds only 4 GB of live data. What happened and what do you do?
**Mode:** no-ai

Bloat: dead tuples piled up faster than they were reused. Check
`pg_stat_user_tables` (n_dead_tup, last_autovacuum) and look for the usual
causes: a long-running or "idle in transaction" session or an abandoned
replication slot holding back the xmin horizon (VACUUM VERBOSE says "dead but
not yet removable"), or autovacuum too slow for the update rate. Fix the cause
first (end the session, drop the slot), then tune autovacuum for that table
(lower `autovacuum_vacuum_scale_factor`, raise cost limits). To give the space
back without downtime, use `pg_repack` (online rewrite); `VACUUM FULL` also
works but locks the table exclusively for the whole rewrite.

**Follow-ups:**
- Does plain VACUUM shrink the file? (Only empty pages at the very end; otherwise it makes space reusable inside the file.)
- How can a replica cause bloat on the primary? (hot_standby_feedback = on makes the primary keep rows the replica's queries still need.)

### Q: After a deploy, all requests touching the customers table hang. What do you suspect and how do you confirm it?
**Mode:** no-ai

A migration's `ALTER TABLE` waiting for ACCESS EXCLUSIVE behind a long
transaction, with every new query queued behind the ALTER. Confirm with
`SELECT pid, application_name, wait_event_type, pg_blocking_pids(pid), query FROM pg_stat_activity`
and `pg_locks` on that relation: one long holder with ACCESS SHARE granted, the
ALTER with AccessExclusiveLock not granted, and many sessions waiting on the
ALTER. Immediate fix: cancel the migration (or end the long holder if it is
safe). Prevention: `SET lock_timeout = '2s'` in migrations with retries, run
migrations when long jobs are not running, and use online forms (`CREATE INDEX
CONCURRENTLY`, add constraints `NOT VALID` then `VALIDATE`).

**Follow-ups:**
- Which ALTERs are fast once they get the lock? (ADD COLUMN without a default or with a constant default, DROP COLUMN; a type change usually rewrites the table.)
- Why do queued SELECTs not jump ahead of the ALTER? (Lock requests are granted in order to avoid starving the ALTER forever.)

### Q: An AI assistant wrote this job-queue worker. Review it.
**Mode:** ai-pair

```sql
-- each worker runs this in a loop
BEGIN;
SELECT id, payload FROM jobs WHERE status = 'queued' ORDER BY id LIMIT 1;
UPDATE jobs SET status = 'running' WHERE id = :id;
COMMIT;
-- process the job (can take minutes), then:
UPDATE jobs SET status = 'done' WHERE id = :id;
```
Problems:
1. Race: two workers read the same first queued job before either updates it;
   both process job 1. Add `FOR UPDATE SKIP LOCKED` to the SELECT so each worker
   locks a different row and nobody waits. (Or one statement:
   `UPDATE jobs SET status = 'running' WHERE id = (SELECT id FROM jobs WHERE
   status = 'queued' ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING id, payload;`)
2. Crash safety: if a worker dies after marking 'running', the job is stuck
   forever. Store `started_at` and `worker`, and requeue jobs whose worker has
   not reported for too long (or keep the transaction open during short jobs so
   a crash releases the lock).
3. Do not keep a transaction open for minutes of processing; that holds locks
   and blocks VACUUM on a hot table. The design above correctly commits before
   processing; keep it that way.
4. Index: `CREATE INDEX ON jobs (id) WHERE status = 'queued'` keeps the pick fast
   when the table has millions of done jobs, and delete or archive done jobs so
   the table does not bloat.

**Follow-ups:**
- Why not use SELECT ... FOR UPDATE without SKIP LOCKED? (Correct, but workers queue behind each other and throughput drops to one at a time.)
- When would you move to a real queue (RabbitMQ, SQS, Kafka)? (Very high rates, fan-out to many consumers, or when the database is already the bottleneck.)

### Q: What is transaction ID wraparound and how do you prevent an outage from it?
**Mode:** no-ai

Transaction ids are 32-bit, so they are compared in a circle of about 4
billion with a window of about 2 billion. Rows must be frozen by VACUUM before
their xmin becomes "too old", otherwise they would suddenly look like they are
in the future. PostgreSQL forces anti-wraparound autovacuums as a table's
`age(relfrozenxid)` passes `autovacuum_freeze_max_age` (200 million), and as a
last resort stops accepting new transactions near the limit. Prevent it by
keeping autovacuum healthy, never letting long transactions or abandoned
replication slots block it, and alerting on `age(datfrozenxid)` well before a
billion.

**Follow-ups:**
- Why can a big anti-wraparound vacuum surprise you? (It cannot be skipped or cancelled by lock conflicts in the usual way and reads the whole table.)
- What does freezing do to a row? (Marks it as visible to all transactions, so its xmin no longer matters.)

### Q: Explain the main row lock modes and when you would use FOR SHARE.
**Mode:** no-ai

FOR UPDATE locks a row for change or delete and blocks every other row lock on
it. FOR NO KEY UPDATE is what an ordinary UPDATE takes; it does not block
foreign-key checks. FOR SHARE prevents others from changing or deleting the row
while allowing other FOR SHARE readers. FOR KEY SHARE is what foreign-key checks
take, so inserting an order only stops the customer row from being deleted or
having its key changed. I would use FOR SHARE when my transaction's decision
depends on a row staying as it is but I will not change it, for example checking
that a product is still active while creating an order line.

**Follow-ups:**
- Where are row locks stored? (In the row's xmax and infomask bits, with a multixact when several transactions share a lock; not in the shared lock table.)
- What does NOWAIT do? (Fails immediately with "could not obtain lock on row" instead of waiting.)
