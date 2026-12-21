---
id: dbms-postgres-admin
title: PostgreSQL administration - processes, config, roles, connections
track: dbms
level: 2
minutes: 50
prerequisites: [dbms-transactions-acid, dbms-locking-mvcc]
skills: [postgres-architecture, postgresql-conf, pg-hba, alter-system, roles-and-grants, least-privilege, default-privileges, search-path, connection-pooling, pg-stat-activity, pg-terminate-backend]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Writing SQL is half the job. The other half is keeping the server healthy:
who may connect and from where, what each application user may touch, which
setting needs a reload and which needs a restart, why the server falls over
at 500 connections, and how to find the one forgotten session that is
blocking everybody. DevOps, SRE and backend interviews ask exactly these:
"what processes does PostgreSQL run?", "how do you give an app least
privilege?", "what is idle in transaction and why is it dangerous?", "why
use PgBouncer?".

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** PostgreSQL is a **bank branch**. At the door stands
the **branch manager**, who never serves customers. When a customer walks
in, the manager checks the **entry list** (who may come in, from where, and
which ID they must show) and then assigns them **their own clerk**, who serves
only them until they leave. All clerks share one big **ledger table** in the
middle of the hall, holding the pages they are working on. Before a clerk
changes any ledger page, the change is first written in the branch **daybook**
(a journal), so nothing is lost if the power fails. Now and then a senior
clerk copies all changed ledger pages back to the strongroom (a checkpoint).
A **cleaner** walks around removing old, crossed-out entries. Each staff
member wears a **badge** that opens only certain cabinets.

- postmaster (PID 1 in the lab container) = the branch manager at the door; starts everything, serves no queries
- backend process = the personal clerk; one process per client connection
- `pg_hba.conf` = the entry list: which user, which database, from which address, which proof
- shared buffers = the shared ledger table: the cache of 8 KB pages all backends use
- WAL (write-ahead log) = the daybook: every change is logged before the page is written
- walwriter = the clerk who keeps flushing the daybook to disk
- checkpointer = the senior clerk who writes all changed pages to the data files at intervals
- background writer = a helper who writes some changed pages early so clerks rarely wait
- autovacuum workers = the cleaners: remove dead row versions, refresh statistics
- role = a badge; a role with LOGIN is what people call a "user"
- `GRANT` / `REVOKE` = add / remove a cabinet from a badge
- idle in transaction = a customer who opened a ledger page, then left the counter for tea, still holding it
- `pg_terminate_backend` = security escorts that customer out; their half-done work is undone
- PgBouncer = a token machine: 1,000 people wait in the hall, only 20 counters are open

How a setting change takes effect (the `context` column in `pg_settings`):

```
context      example                       how to apply                         who
user         work_mem                      SET in a session, or ALTER ROLE/DB   anyone
superuser    log_min_duration_statement    SET by superuser, or ALTER SYSTEM    superuser
             (also: reload for everyone)   + SELECT pg_reload_conf()
sighup       log_line_prefix, pg_hba.conf  edit file or ALTER SYSTEM, reload   superuser
postmaster   max_connections,              ALTER SYSTEM, then a full RESTART    superuser
             shared_buffers                (reload only marks pending_restart)
```

🎬 **What the database does, step by step.** A client connects and updates
order 101, while a forgotten session holds the same row.

```
event                                         state after it
--------------------------------------------  --------------------------------------------
psql connects to port 5432                    postmaster receives it
postmaster checks pg_hba.conf                 line "local all all trust" matches -> allowed
postmaster forks a backend                    new process, e.g. PID 148, serves only you
backend checks the role can LOGIN             session open, search_path = "$user", public

nightly-report: BEGIN; UPDATE order 101       its backend (PID 92) holds a row lock on 101,
                                              its transaction id is 747
nightly-report sends nothing more             state = 'idle in transaction'; lock still held

you: UPDATE shop.orders SET total = 140
  WHERE id = 101;                             backend reads page 0 of orders into shared
                                              buffers (or finds it there), finds row 101
  row 101 locked by PID 92                    you WAIT (pg_stat_activity: wait_event
                                              transactionid); everyone else on 101 waits too
  with lock_timeout = '2s'                    after 2 s: ERROR canceling statement due to
                                              lock timeout
you: pg_terminate_backend(92)                 PID 92 gets FATAL: terminating connection due
                                              to administrator command; its transaction is
                                              rolled back; lock on 101 released
you: UPDATE ... WHERE id = 101 again          gets the lock; new row version in the buffer
                                              page (page marked dirty); WAL record written
COMMIT                                        WAL flushed to disk -> commit is durable
later: checkpointer                           writes the dirty page to the data file
later: autovacuum worker                      removes the old, dead version of row 101
```

What if nobody sets `idle_in_transaction_session_timeout` and the report job
crashes between `BEGIN` and `COMMIT` with its connection still open? The row
lock is held for hours, every update of order 101 queues behind it, and
autovacuum cannot remove dead rows newer than that open transaction, so the
tables slowly bloat.

## Learn

### 1. One process per connection
Run `ps` in the lab container (real output, trimmed):
```
    PID    PPID USER     CMD
      1       0 postgres postgres -c shared_preload_libraries=pg_stat_statements ...
     64       1 postgres postgres: logger
     65       1 postgres postgres: checkpointer
     66       1 postgres postgres: background writer
     68       1 postgres postgres: walwriter
     69       1 postgres postgres: autovacuum launcher
```
1. PID 1 is the **postmaster**, the parent of everything. It listens on port
   5432, checks each new connection, and starts (forks) a **backend** process for it.
2. Every client connection gets its own backend process. Ten psql windows =
   ten more processes.
3. The helpers: **logger** (writes `$PGDATA/log/`), **checkpointer**,
   **background writer**, **walwriter**, **autovacuum launcher** (starts
   autovacuum **workers** when a table needs cleaning).
4. **Shared buffers** (`SHOW shared_buffers;` -> 128MB here) is shared memory
   that caches table and index pages for all backends.
`pg_stat_activity` shows the same from inside SQL, one row per process, with
`backend_type` such as `client backend`, `checkpointer`, `walwriter`.

### 2. Config files and how changes apply
```
SHOW config_file;   -- /var/lib/postgresql/data/postgresql.conf
SHOW hba_file;      -- /var/lib/postgresql/data/pg_hba.conf
```
1. **postgresql.conf**: the main settings file.
2. **postgresql.auto.conf**: written by `ALTER SYSTEM`; read after
   postgresql.conf, so it wins. Do not edit it by hand.
3. **pg_hba.conf** (host-based authentication): one rule per line, checked top
   to bottom, first match wins: `type  database  user  address  method`.
   The lab container allows everything with `trust` (no password), which is
   fine only for a throwaway lab. Production uses `scram-sha-256` and narrow
   addresses, for example `host shop app 10.0.0.0/24 scram-sha-256`.

Changing a setting, step by step:
```sql
ALTER SYSTEM SET log_min_duration_statement = '250ms';  -- writes postgresql.auto.conf
SELECT pg_reload_conf();                                 -- tells the postmaster: re-read
SHOW log_min_duration_statement;                         -- in a new session: 250ms
```
`log_min_duration_statement = '250ms'` logs every statement slower than
250 ms, a cheap way to catch slow queries. Some settings need a restart. Real
output after `ALTER SYSTEM SET max_connections = 200` and a reload:
```
      name       | setting | pending_restart
-----------------+---------+-----------------
 max_connections | 100     | t
```
The log says `parameter "max_connections" cannot be changed without
restarting the server`. Check `pg_settings.context` before you promise
anyone a change without downtime.

### 3. Roles, users, privileges
In PostgreSQL, users and groups are both **roles**. A role with `LOGIN` can
connect; a role without it is a group you grant to others. A new role can do
almost nothing until you **GRANT** it rights. Least privilege for the shop app:
```sql
CREATE ROLE app LOGIN PASSWORD 'change-me';
GRANT USAGE ON SCHEMA shop TO app;                       -- may look inside the schema
GRANT SELECT, INSERT, UPDATE ON shop.orders TO app;      -- no DELETE
GRANT SELECT ON shop.customers, shop.products TO app;    -- read only
```
1. **USAGE** on the schema is needed first: without it, every table inside
   says `permission denied for schema shop`.
2. Table rights: SELECT, INSERT, UPDATE, DELETE, TRUNCATE, REFERENCES, TRIGGER.
3. Never make an app role a superuser or the owner of the tables: an owner
   can drop them.
4. `REVOKE DELETE ON shop.orders FROM app;` takes a right away.

Test it without a new login, using `SET ROLE` (only a superuser or a member
can do this):
```
SET ROLE app;
INSERT INTO shop.orders (id, customer_id, total) VALUES (106, 4, 250);
INSERT 0 1
DELETE FROM shop.orders WHERE id = 106;
ERROR:  permission denied for table orders
CREATE TABLE shop.hack (x int);
ERROR:  permission denied for schema shop
RESET ROLE;
```
`\dp shop.*` shows the rights as letters: `app=arw/postgres` means a
(append = INSERT), r (read = SELECT), w (write = UPDATE), granted by postgres.

### 4. A read-only role and default privileges
```sql
CREATE ROLE reporting LOGIN;
GRANT USAGE ON SCHEMA shop TO reporting;
GRANT SELECT ON ALL TABLES IN SCHEMA shop TO reporting;
ALTER DEFAULT PRIVILEGES IN SCHEMA shop GRANT SELECT ON TABLES TO reporting;
```
`GRANT ... ON ALL TABLES` covers tables that exist **now**. Next month someone
adds `shop.refunds` and the report fails with permission denied. **Default
privileges** fix that: tables that postgres creates in schema shop from now on
get SELECT for reporting automatically (`\ddp` lists them). They apply to
objects created by the role that ran the command (here postgres), so run it
as the role your migrations use.

### 5. Schemas and search_path
A **schema** is a folder of tables inside a database (`shop.orders`).
`search_path` is the list of schemas PostgreSQL searches when you write a
name without a schema. Default: `"$user", public`. So as app, `SELECT * FROM
orders` fails with `relation "orders" does not exist`. Fix per role:
```sql
ALTER ROLE app SET search_path = shop, public;
```
New sessions of app now find `orders` in shop. (Since PostgreSQL 15, ordinary
users can no longer create tables in `public` by default.)

### 6. Connections, max_connections and PgBouncer
`max_connections` (default 100) caps backends. Each one is a whole process
with its own memory (several MB, more with big `work_mem` sorts), and many
active backends fight over CPU and locks. 1,000 connections that are idle
95% of the time still cost memory and make snapshots and lock checks slower.
Raising it needs a restart and rarely helps. The fix is a **connection
pooler** such as **PgBouncer**: apps open many cheap connections to PgBouncer,
which shares a small pool of real server connections (say 20). In
`transaction` pooling mode a server connection is lent to a client only for
the length of one transaction.

### 7. Finding and ending a stuck session
```sql
SELECT pid, application_name, state, now() - state_change AS idle_for,
       left(query, 50) AS last_query
FROM pg_stat_activity WHERE state = 'idle in transaction';

 pid | application_name |        state        |    idle_for     |                     last_query
-----+------------------+---------------------+-----------------+----------------------------------------------------
  92 | nightly-report   | idle in transaction | 00:00:10.007009 | UPDATE shop.orders SET total = total WHERE id = 10
```
States: `active` (running), `idle` (connected, nothing open: harmless),
`idle in transaction` (BEGIN without COMMIT: holds locks and an old snapshot),
`idle in transaction (aborted)`. Two ways out:
1. `SELECT pg_cancel_backend(pid);` cancels the running query; the session stays.
   It does nothing for an idle session.
2. `SELECT pg_terminate_backend(pid);` closes the whole connection; its open
   transaction is rolled back and its locks are released.
Prevent it: `ALTER ROLE app SET idle_in_transaction_session_timeout = '5min';`
ends such sessions automatically.

### 8. Sizes and extensions
```sql
SELECT pg_size_pretty(pg_database_size('lab'));            -- 7782 kB
SELECT pg_size_pretty(pg_total_relation_size('shop.orders')); -- table + indexes + TOAST: 32 kB
```
**Extensions** add features: `CREATE EXTENSION pg_stat_statements;` (query
statistics), `pgcrypto`, `pg_trgm`, `postgis`. `\dx` lists installed ones;
some (like pg_stat_statements) also need `shared_preload_libraries` and a restart.

## Do it
Open the lab: a `shop` schema, and a forgotten `nightly-report` session that
is idle in transaction and holding order 101. You will create a least-privilege
`app` role and prove its limits, insert as app, create a read-only `reporting`
role whose access also covers future tables, set app's search_path, change a
setting with ALTER SYSTEM and a reload, and find and terminate the stuck session.

## Check yourself
Take the quiz: which process does what, reload versus restart, what USAGE on a
schema is for, default privileges, and cancel versus terminate.

## Interview angle
Expect "walk me through what happens when a client connects" (postmaster,
pg_hba.conf, forked backend, shared buffers, WAL), "how do you set up
least privilege for an application?" (separate login role, USAGE on schema,
only the needed table rights, not the owner, default privileges for read-only
roles), "why not just raise max_connections to 2,000?" (process per
connection, memory, contention; use PgBouncer) and "the app is hanging on
updates: what do you check?" (pg_stat_activity, idle in transaction, pg_locks,
terminate, then set idle_in_transaction_session_timeout).
