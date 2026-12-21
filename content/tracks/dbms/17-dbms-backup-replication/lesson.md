---
id: dbms-backup-replication
title: Backups, point-in-time recovery and replication
track: dbms
level: 2
minutes: 50
prerequisites: [dbms-transactions-acid, dbms-postgres-admin]
skills: [pg-dump, pg-restore, pg-basebackup, wal-archiving, point-in-time-recovery, streaming-replication, failover, rpo-rto]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Disks die. Someone runs `DROP TABLE orders` on the wrong server. Ransomware
encrypts the data directory. A deploy runs a migration that deletes the wrong
rows. On that day only two things matter: **how much data did we lose** and
**how long were we down**. Backups decide the first, replication and practised
restores decide the second. DevOps and SRE interviews always ask "how do you
back up PostgreSQL?", "what is PITR?" and "what happens to committed data when
the primary dies?".

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Go back to the village bank from lesson 12: a big
**ledger** (the data files) and a **day book** (the WAL) where every job is
written in ink before the ledger is touched.
There are three ways to protect the bank.
(1) Once a week a clerk **writes out a clean copy** of every account in plain
words ("Ravi 500, Anu 300") on fresh paper. Any bank, even one using a newer
kind of ledger, can read it back in. (2) A clerk **photocopies every page** of
the ledger exactly as it is, and every filled page of the day book is also put
in a safe cupboard. To get back to "Tuesday 10:41", take Sunday's photocopy and
redo the day book entries one by one until 10:41, just before somebody spilled
ink over the orders page. (3) A **branch office** gets every day book entry by
phone the moment it is written and copies it into its own ledger. The branch can
answer questions but may not take deposits. If the head office burns down, the
branch is told "you are the head office now".

- logical backup (`pg_dump`) = the clean copy in plain words (SQL or a dump file)
- `pg_restore` / `psql -f` = reading the clean copy into a new, empty ledger
- physical backup (`pg_basebackup`) = the photocopy of every page, byte for byte
- WAL archive = the cupboard with every filled day book page (WAL segment files)
- point-in-time recovery (PITR) = photocopy + redo day book entries up to a chosen moment
- primary = the head office (takes all writes)
- standby / replica = the branch office (read-only copy, kept up to date)
- streaming replication = day book entries sent by phone as they are written
- replication lag = how many entries the branch is still behind
- synchronous replication = head office waits for the branch to say "written" before telling the customer "done"
- promote / failover = telling the branch "you are the head office now"
- split brain = two offices both taking deposits; their ledgers drift apart
- RPO (recovery point objective) = how much recent work you can afford to lose
- RTO (recovery time objective) = how long the bank may stay closed

The tools and what they give you:

```
method                         what you get back                       data lost (RPO)          time to restore (RTO)
pg_dump (logical)              one database, as of the dump's start    since the last dump      long: replay SQL, rebuild indexes
pg_dumpall --globals-only      roles and tablespaces (no data)         -                        seconds
pg_basebackup (physical)       the whole cluster, byte copy            since the backup         copy files back, start
base backup + WAL archive      any moment after the base backup (PITR) seconds to one segment   copy + replay WAL
streaming replica (async)      a running copy, already started         the last moments of lag  seconds: promote
streaming replica (sync)       a running copy, no committed loss       zero committed loss      seconds: promote
replica alone                  NOT a backup: DROP TABLE replicates too  everything you dropped   -
```

🎬 **What the database does, step by step.** A real point-in-time recovery on
a test server with WAL archiving on. The right column is the state of the
`orders` table and the WAL archive.

```
event                                          orders / archive state
---------------------------------------------  ---------------------------------------------------
INSERT 101 Ravi 130, 102 Anu 400               orders: 101, 102
pg_basebackup -> /tmp/pitr/base                base backup holds 101, 102; archive gets segment ...02
INSERT 103 Ravi 300                            orders: 101, 102, 103 (in WAL only, not in base backup)
note the time: 14:54:53.47                     "good time" (last moment we want)
DROP TABLE orders  (transaction 741, 14:54:54)  orders: gone
pg_switch_wal()                                archive: ...01, ...02, ...02.backup, ...03

-- recovery --
copy base backup -> /tmp/pitr/restored         orders: 101, 102 (as at backup time)
set restore_command, recovery_target_time =
  14:54:53.47, touch recovery.signal, start
"restored log file ...02 from archive"         replaying: still 101, 102
"starting point-in-time recovery to 14:54:53"
"redo starts at 0/2000028"
"restored log file ...03 from archive"         replay INSERT 103 -> 101, 102, 103
"recovery stopping before commit of            next record is the DROP's commit, time 14:54:54.50,
 transaction 741, time 14:54:54.504735"        later than the target -> stop here
"archive recovery complete"                    server promoted, new timeline
SELECT * FROM orders                           101 Ravi 130 / 102 Anu 400 / 103 Ravi 300
```

What if you had only a streaming replica and no backup? The `DROP TABLE` would
have been streamed to the replica within milliseconds, and the orders would be
gone on both servers.

## Learn

### 1. What can go wrong, and why replication is not a backup
1. **Hardware**: a disk or the whole machine dies.
2. **Humans**: `DROP TABLE`, `DELETE` without WHERE, a bad migration.
3. **Software**: a bug writes wrong data for a week.
4. **Attackers**: ransomware encrypts or deletes the data.
A replica protects only against (1): it copies every change, including the
mistakes, instantly. Against (2), (3) and (4) you need copies of the past:
backups, kept for days or weeks, some of them where an attacker on the database
server cannot delete them.

### 2. RPO and RTO
- **RPO** (recovery point objective): the most data you may lose, measured in
  time. "RPO 5 minutes" means after a disaster at 10:00 you must at least get
  back to 09:55. A nightly `pg_dump` gives an RPO of up to 24 hours.
- **RTO** (recovery time objective): how long until the service works again.
  Restoring a 2 TB dump can take many hours; promoting a replica takes seconds.
Write both numbers down with the business first. They decide which methods you
need and how much they cost.

### 3. Logical backups with pg_dump
`pg_dump` connects like a normal client, opens a REPEATABLE READ transaction
(lesson 13), so every table is read from the same moment while the app keeps
writing, and writes out SQL or a dump file. Formats:
1. `-Fp` plain SQL (default): readable, restore with `psql -f`.
2. `-Fc` custom: compressed, one file, restore with `pg_restore`, can pick
   single tables, can restore in parallel.
3. `-Fd` directory: one file per table, can also *dump* in parallel (`-j 4`).
4. `-Ft` tar: rarely used.
```
pg_dump -d shop -Fc -f /lab/shop.dump
ls -l /lab/shop.dump
-rw-rw-rw- 1 root root 6529 Dec 21 14:54 /lab/shop.dump
pg_restore -l /lab/shop.dump | grep -v '^;'
217; 1259 24598 TABLE public customers postgres
...
3441; 0 24598 TABLE DATA public customers postgres
3444; 0 24622 TABLE DATA public order_items postgres
3443; 0 24612 TABLE DATA public orders postgres
3442; 0 24605 TABLE DATA public products postgres
3286; 2606 24604 CONSTRAINT public customers customers_pkey postgres
...
3293; 2606 24617 FK CONSTRAINT public orders orders_customer_id_fkey postgres
```
The table of contents shows the order a restore follows: create tables, load
data, then add primary keys, indexes and foreign keys (faster than checking
every row on load). A plain-format dump of one table looks like this (trimmed):
```
CREATE TABLE public.customers (
    id integer NOT NULL,
    name text NOT NULL,
    city text NOT NULL
);
COPY public.customers (id, name, city) FROM stdin;
1	Ravi	Chennai
2	Anu	Madurai
...
\.
ALTER TABLE ONLY public.customers
    ADD CONSTRAINT customers_pkey PRIMARY KEY (id);
GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.customers TO shop_app;
```
(Recent pg_dump versions also put a `\restrict` line with a random key at the
top of plain dumps, a safety measure for psql.)

### 4. Restoring, and the roles pg_dump does not save
```
createdb shop_restore
pg_restore -d shop_restore /lab/shop.dump
psql -d shop_restore -c "SELECT count(*) FROM orders"
 count
-------
     5
```
Useful options: `-t orders` (one table), `--data-only`, `--clean --if-exists`
(drop objects first), `-j 4` (parallel). A dump also says `GRANT ... TO
shop_app`, but the role itself lives in the cluster, not in the database. Save
roles with `pg_dumpall --globals-only`:
```
-- Roles
CREATE ROLE postgres;
ALTER ROLE postgres WITH SUPERUSER INHERIT CREATEROLE CREATEDB LOGIN REPLICATION BYPASSRLS;
CREATE ROLE shop_app;
ALTER ROLE shop_app WITH NOSUPERUSER INHERIT NOCREATEROLE NOCREATEDB LOGIN NOREPLICATION NOBYPASSRLS;
```
Strengths of logical backups: small, portable across major versions and CPU
types, can restore one table. Weaknesses: the restore is slow on big databases
(indexes are rebuilt), and you can only go back to the moment of the dump.

### 5. Physical backups with pg_basebackup
`pg_basebackup` copies the whole data directory of a running server over the
replication protocol, plus the WAL needed to make the copy consistent:
```
su postgres -c "pg_basebackup -h 127.0.0.1 -U postgres -D /lab/replica -R -X stream -c fast -P"
waiting for checkpoint
46813/46813 kB (100%), 1/1 tablespace
```
1. `-c fast` asks for an immediate checkpoint. Without it, pg_basebackup waits
   for a slow "spread" checkpoint and can sit on "waiting for checkpoint" for
   minutes.
2. `-X stream` streams the WAL generated during the copy, so the copy can be
   made consistent.
3. `-R` writes the replica settings (next sections). Leave it out for a pure
   backup.
4. `-P` shows progress.
The result is a complete data directory (`base/`, `global/`, `pg_wal/`,
`postgresql.conf`, `backup_label`, `backup_manifest`...). It restores fast (copy
and start), but only to the same major version and platform, and only the whole
cluster.

### 6. WAL archiving and point-in-time recovery
The WAL is written in 16 MB **segment** files. With `archive_mode = on` and an
`archive_command` (for example `cp %p /backup/archive/%f`, or a tool such as
pgBackRest or WAL-G that ships to object storage), PostgreSQL copies every
finished segment to the archive. A base backup plus all segments after it lets
you rebuild the database **at any moment** after the backup. That is
**point-in-time recovery (PITR)**:
1. Copy the base backup into a new data directory.
2. Add `restore_command = 'cp /backup/archive/%f %p'` and a target such as
   `recovery_target_time = '2026-12-21 14:54:53.47588+00'`
   (`recovery_target_action = 'promote'` opens it for writes at the end).
3. Create an empty `recovery.signal` file and start the server.
4. It replays archived WAL up to the target and stops.
Real log of the recovery traced in the section above:
```
LOG:  restored log file "000000010000000000000002" from archive
LOG:  starting point-in-time recovery to 2026-12-21 14:54:53.47588+00
LOG:  redo starts at 0/2000028
LOG:  restored log file "000000010000000000000003" from archive
LOG:  consistent recovery state reached at 0/2000120
LOG:  recovery stopping before commit of transaction 741, time 2026-12-21 14:54:54.504735+00
LOG:  archive recovery complete
LOG:  database system is ready to accept connections
```
```
 id  | customer | total
-----+----------+-------
 101 | Ravi     |   130
 102 | Anu      |   400
 103 | Ravi     |   300
```
Order 103 was not in the base backup; it came back from the WAL. The DROP was
not replayed. With archiving, the RPO is at most the segment that was not yet
archived (set `archive_timeout`, for example 60 s, to bound it).

### 7. Streaming replication
A **standby** (replica) is a server that is permanently in recovery: instead of
reading WAL from an archive, a **walreceiver** process connects to the primary,
and a **walsender** there streams WAL records as they are written. `-R` wrote
the connection string into `postgresql.auto.conf` and created `standby.signal`:
```
primary_conninfo = 'user=postgres ... host=127.0.0.1 port=5432 ... dbname=lab'
```
Start it on another port and read its log:
```
su postgres -c "pg_ctl -D /lab/replica -o '-p 5433' -l /tmp/replica.log start"
LOG:  entering standby mode
LOG:  redo starts at 0/3000028
LOG:  consistent recovery state reached at 0/3000120
LOG:  database system is ready to accept read-only connections
LOG:  started streaming WAL from primary at 0/4000000 on timeline 1
```
On the primary:
```
SELECT pid, application_name, client_addr, state, sync_state, sent_lsn, replay_lsn FROM pg_stat_replication;
 pid | application_name | client_addr |   state   | sync_state | sent_lsn  | replay_lsn
-----+------------------+-------------+-----------+------------+-----------+------------
 648 | walreceiver      | 127.0.0.1   | streaming | async      | 0/4000060 | 0/4000060
```
A row inserted on the primary (`INSERT INTO customers VALUES (6, 'Lakshmi', 'Salem')`)
appeared on port 5433 at once, and a write there failed:
```
ERROR:  cannot execute INSERT in a read-only transaction
```

### 8. Synchronous versus asynchronous
By default replication is **asynchronous**: COMMIT returns as soon as the WAL is
on the primary's disk. If the primary dies, the last commits that had not
reached the replica are lost after failover. **Synchronous** replication
(`synchronous_standby_names = 'FIRST 1 (replica1, replica2)'` or
`'ANY 1 (...)'`) makes COMMIT wait for a standby too. `synchronous_commit` says
how far:
```
synchronous_commit  COMMIT waits until                         lost if the primary dies
off                 nothing (not even local flush)             last moments, even locally
local               WAL flushed on the primary                 commits not yet on the standby
remote_write        standby received it (in OS memory)          only if both crash together
on (default)        standby flushed it to disk                  nothing committed
remote_apply        standby replayed it (visible to readers)   nothing; reads on standby see it
```
The price: every commit waits a network round trip, and if the only synchronous
standby is down, commits **hang**. That is why people run two standbys with
`ANY 1` or `FIRST 1`.

### 9. Replication lag and read replicas
Replicas can serve read queries (reports, search) to take load off the primary.
Measure the lag in bytes on the primary and in time on the replica:
```
   state   | sync_state | lag_bytes |   replay_lag
-----------+------------+-----------+-----------------
 streaming | async      |         0 | 00:00:00.000647
```
(`lag_bytes` = `pg_wal_lsn_diff(pg_current_wal_lsn(), replay_lsn)`; on the
replica, `now() - pg_last_xact_replay_timestamp()`.) The classic bug is
**read-your-writes**: a user saves their profile on the primary, the next page
reads from a lagging replica and shows the old data. Read from the primary for
a short time after a user's own write, or use `remote_apply` for those writes.

### 10. Failover, promotion and split brain
When the primary dies, **promote** a standby:
```
su postgres -c "pg_ctl -D /lab/replica promote"
waiting for server to promote.... done
server promoted
```
```
 pg_is_in_recovery
-------------------
 f
```
It now accepts writes and starts **timeline 2** (`SELECT timeline_id FROM
pg_control_checkpoint()` returned 2), a new branch of WAL history so it can
never be confused with the old primary's. Then point the application at it (a
virtual IP, DNS, or a proxy like PgBouncer/HAProxy). The danger is **split
brain**: the old primary was only unreachable, not dead, comes back and keeps
taking writes, and now two servers have different data. Prevent it with
**fencing** (make sure the old primary is stopped or cut off before promoting)
and use a tool that does leader election through a consensus store, such as
Patroni with etcd. The old primary can rejoin as a standby with `pg_rewind`.

### 11. A backup you never restored is not a backup
1. **3-2-1 rule**: 3 copies of the data, on 2 different kinds of storage, 1 of
   them in another place (another region, offline or immutable storage that the
   database server cannot delete).
2. Use a real tool for production: pgBackRest, WAL-G or Barman (full and
   incremental base backups, WAL archiving, retention, encryption, checksums).
3. Monitor that backups and archiving succeed (`pg_stat_archiver.failed_count`,
   the age of the last backup).
4. **Restore regularly** into a scratch server and run checks (row counts,
   application smoke tests). Time it: that number is your real RTO.

## Do it
Open the lab: you will dump the shop database in custom format, restore it into
a new database and compare row counts, save the roles with pg_dumpall, build a
streaming replica on port 5433 with pg_basebackup, watch a new customer arrive
there while writes are refused, measure the lag from the primary, and promote
the replica in a failover drill.

## Check yourself
Take the quiz: pick the method for a given RPO and RTO, read a PITR log, know
what is lost with async replication, and why a replica is not a backup.

## Interview angle
Expect "how do you back up PostgreSQL?": answer with layers (nightly logical
dumps for portability, physical base backups plus WAL archiving for PITR, a
streaming replica for fast failover) and tie each to RPO/RTO. Then "someone
dropped a table at 10:41, what do you do?" (PITR to 10:40 into a new server,
copy the table back), "sync or async replication?" (zero loss versus commit
latency and availability), and "what is split brain and how do you prevent
it?". Saying "and we test restores every week" is what interviewers want to
hear.
