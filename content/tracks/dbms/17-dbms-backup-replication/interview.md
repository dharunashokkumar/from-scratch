### Q: How would you back up a production PostgreSQL database?
**Mode:** no-ai

In layers, sized to the RPO and RTO the business agreed on. First, physical
base backups (daily or weekly, incremental in between) plus continuous WAL
archiving with a tool like pgBackRest or WAL-G, stored in object storage in
another region with retention and immutability: this gives point-in-time
recovery with an RPO of about a minute (`archive_timeout`). Second, a streaming
replica (or two) for fast failover, giving an RTO of seconds for hardware
failure. Third, periodic logical dumps (`pg_dump -Fc` per database plus
`pg_dumpall --globals-only`) for portability, single-table restores and major
version upgrades. Finally monitoring (`pg_stat_archiver`, backup age) and a
scheduled restore test into a scratch server with checks, because a backup you
never restored is not a backup.

**Follow-ups:**
- What is the 3-2-1 rule? (3 copies, 2 kinds of storage, 1 offsite or offline.)
- How do you protect backups from ransomware? (A separate account that the database host cannot delete from, object lock / immutable buckets.)

### Q: Someone dropped the orders table at 10:41 on production. Walk me through the recovery.
**Mode:** no-ai

Do not touch the primary's other data and do not fail over (the replica has the
DROP too). Find the exact time or transaction of the DROP from the server log or
`pg_waldump`. Restore the latest base backup from before 10:41 into a new data
directory on a separate server, set `restore_command` and
`recovery_target_time = '... 10:40:59'` (or `recovery_target_xid`, or
`recovery_target_lsn`), create `recovery.signal`, start, and watch for
"recovery stopping before commit of transaction ...". Check the table there,
then copy it back to production with `pg_dump -t orders` from the recovered
server and `pg_restore` into the primary. Orders written after 10:41 by the app
(into a recreated table, if any) need to be merged by hand.

**Follow-ups:**
- Why not restore the whole cluster to 10:40? (Everything written by everyone else after 10:40 would be lost.)
- How do you avoid this next time? (No direct write access for humans on production, migrations reviewed, a delayed replica with recovery_min_apply_delay.)

### Q: Synchronous or asynchronous replication: what are the trade-offs?
**Mode:** no-ai

Asynchronous: COMMIT returns after the local WAL flush, so latency is low and a
down replica does not affect the primary, but a failover can lose the last
commits that had not been streamed (usually milliseconds to seconds of data).
Synchronous: COMMIT waits until a standby confirms (`remote_write`, `on`,
`remote_apply`), so committed data survives the loss of the primary, but every
commit pays a network round trip and commits hang if no synchronous standby is
available. In practice: synchronous with at least two candidate standbys
(`ANY 1 (a, b)`) in the same region for money, async for a cross-region
replica, and per-transaction `SET LOCAL synchronous_commit` for data that can
afford to lose a moment.

**Follow-ups:**
- What does remote_apply add over on? (The standby has replayed it, so a read on the standby right after the commit sees it.)
- Does synchronous replication stop a bad DELETE? (No, it replicates it faster and more reliably.)

### Q: An AI assistant proposed this backup plan. Review it.
**Mode:** ai-pair

> "Run `pg_dump -d shop > /var/lib/postgresql/backup.sql` from cron every
> night. You also have a streaming replica, so you are covered for disasters.
> To restore, run `psql -d shop -f backup.sql`."

Problems:
1. The backup sits on the same server (and disk) as the database: a disk
   failure or ransomware takes both. Ship it off the host, to another region,
   with retention and immutability.
2. RPO is up to 24 hours. With a replica only, a `DROP TABLE` or bad migration
   is replicated, so anything after last night's dump is lost. Add base backups
   and WAL archiving for PITR.
3. Plain format, one file overwritten every night: no history, no single-table
   restore, slow restore. Use `-Fc` (or `-Fd -j`) with dated files and a
   retention policy.
4. Roles are missing: add `pg_dumpall --globals-only`.
5. Restoring into the existing `shop` database collides with existing objects;
   restore into a new database (or use `--clean --if-exists` knowingly).
6. No monitoring and no restore test: cron failures are silent. Alert on backup
   age and restore it weekly into a scratch server with checks.

**Follow-ups:**
- What does pg_dump do to a busy database while it runs? (Holds a long REPEATABLE READ snapshot: blocks VACUUM cleanup for that time and takes ACCESS SHARE locks, so a concurrent ALTER TABLE waits.)
- Where would you run pg_dump instead? (On a replica, with care for hot_standby_feedback and query conflicts.)

### Q: What is split brain and how do you prevent it?
**Mode:** no-ai

After a failover, the old primary was only cut off (network partition), not
dead. If it comes back and clients still reach it, two servers accept writes
and their data diverges; merging it later is manual and painful. Prevention:
fence before promoting (power off or isolate the old primary, STONITH), have a
single source of truth for who is leader (Patroni with etcd or Consul holding a
leader lock with a TTL; the primary demotes itself when it loses the lock), and
route clients through something that follows the leader (DNS, virtual IP,
HAProxy with health checks). The promoted standby starts a new timeline, and
the old primary can rejoin as a standby with `pg_rewind`.

**Follow-ups:**
- Why does a new timeline help? (WAL from after the promotion is clearly a different history, so the old primary's later WAL can never be replayed by mistake.)
- How do you handle the commits the old primary took during the split? (Find them with pg_waldump or logical decoding and re-apply by hand.)

### Q: Users say "I saved my profile but the page still shows the old name." You use read replicas. Why?
**Mode:** no-ai

Replication lag. The write went to the primary; the next page read came from
an asynchronous replica that had not replayed that WAL yet. Measure it with
`pg_stat_replication` (`replay_lag`, or bytes with `pg_wal_lsn_diff`) and on the
replica with `now() - pg_last_xact_replay_timestamp()`. Fixes: read-your-writes
routing (send a user's reads to the primary for a few seconds after their own
write, or until the replica's replay LSN passes the LSN of that write),
`synchronous_commit = remote_apply` for those writes, and alerting when lag
grows (long queries on the replica, network, a slow disk).

**Follow-ups:**
- Why can a long query on a replica be cancelled? (Replay needs to remove row versions the query still sees: "canceling statement due to conflict with recovery"; max_standby_streaming_delay or hot_standby_feedback.)
- Can a replica accept any write at all? (No; not even temporary tables. It can run read-only queries only.)
