### Q: What happens inside PostgreSQL when a client connects and runs an UPDATE?
**Mode:** no-ai

The postmaster (the main process) listens on port 5432. It checks
`pg_hba.conf` top to bottom for the first rule that matches the connection
type, database, user and address, which decides whether and how the client
must authenticate (trust, scram-sha-256, cert). It forks a dedicated backend
process for this client. For the UPDATE, the backend finds the row through an
index or scan, reading pages into shared buffers if they are not cached, takes
a row lock, writes a new row version into the page (now dirty) and writes a
WAL record describing the change. On COMMIT the WAL is flushed to disk, which
is what makes the commit durable; the data page itself is written later by
the checkpointer or the background writer. Autovacuum later removes the old,
dead row version. Other helpers: walwriter, logger, autovacuum launcher and workers.

**Follow-ups:**
- Why write the WAL first instead of the data page? (Sequential append is fast, and after a crash the WAL is replayed to redo committed changes.)
- What does a checkpoint cost? (A burst of writes; spread by checkpoint_completion_target; too-frequent checkpoints mean more full-page writes in WAL.)

### Q: How do you set up database access for a web application with least privilege?
**Mode:** no-ai

A dedicated login role for the app, not a superuser and not the owner of the
tables (an owner can drop or alter them). A separate owner or migration role
owns the schema and runs DDL. Grant `USAGE` on the schema, then only the table
rights the app needs: for example SELECT, INSERT, UPDATE on orders and SELECT
on products, no DELETE or TRUNCATE if the app never deletes. Set the role's
`search_path`, and settings like `statement_timeout` and
`idle_in_transaction_session_timeout`. Restrict `pg_hba.conf` to the app's
network and `scram-sha-256`. For read-only consumers, a separate role with
SELECT plus `ALTER DEFAULT PRIVILEGES` so new tables are covered. I prove it
with `SET ROLE app` and statements that must fail.

**Follow-ups:**
- Why does the read-only role lose access to a new table without default privileges? (GRANT ON ALL TABLES only covers tables existing at that moment.)
- How would you rotate the app's password without downtime? (Two roles or VALID UNTIL, or update the secret and reconnect the pool gradually.)

### Q: Why not just set max_connections to 2,000?
**Mode:** no-ai

PostgreSQL uses a process per connection. Each backend has its own memory
(several MB baseline, plus work_mem per sort or hash), and many backends mean
more context switching and more work for shared structures such as snapshots
and the lock table. Most app connections are idle most of the time anyway.
Changing max_connections needs a restart too. The right answer is a connection
pooler like PgBouncer: thousands of client connections share a pool of maybe
20-50 server connections, in transaction pooling mode, sized close to the
number of CPU cores times a small factor. Also fix the app's own pool settings.

**Follow-ups:**
- What breaks in PgBouncer transaction mode? (Session state: SET without LOCAL, advisory locks held across transactions, some prepared statement setups, LISTEN.)
- How do you see how many connections are in use and by whom? (pg_stat_activity grouped by usename, application_name, state.)

### Q: Updates on the orders table are hanging. How do you investigate?
**Mode:** no-ai

1. `pg_stat_activity`: look for sessions in `idle in transaction` with an
   old `xact_start`, and for sessions waiting (`wait_event_type = 'Lock'`).
2. `pg_blocking_pids(pid)` on a waiting session shows who blocks it; join
   with `pg_locks` for details.
3. Identify the blocker by `application_name`, `usename`, `client_addr`
   and its last `query`.
4. If it is a forgotten transaction, `pg_terminate_backend(pid)`: the
   connection closes, its transaction rolls back, locks are released.
   `pg_cancel_backend` is not enough for an idle session.
5. Prevent it: `idle_in_transaction_session_timeout` for app roles,
   `lock_timeout` in the app, and fix the code path that forgets to commit.

**Follow-ups:**
- Besides blocking, what else does a long open transaction hurt? (VACUUM cannot remove dead rows newer than its snapshot, so tables and indexes bloat.)
- How do you make lock waits visible in the log? (log_lock_waits = on, logs waits longer than deadlock_timeout.)

### Q: An AI assistant wrote this setup for a reporting user. Review it.
**Mode:** ai-pair

```sql
CREATE ROLE reporting LOGIN SUPERUSER PASSWORD 'report123';
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA shop TO reporting;
-- pg_hba.conf:
-- host  all  all  0.0.0.0/0  trust
-- then: ALTER SYSTEM SET shared_buffers = '8GB'; SELECT pg_reload_conf();
```
Problems:
1. `SUPERUSER` bypasses every permission check; a reporting user must never
   have it. Plain `LOGIN`.
2. `GRANT ALL` gives INSERT, UPDATE, DELETE, TRUNCATE; a reporting role needs
   only `SELECT`, plus `USAGE` on the schema (missing here).
3. No default privileges: tables added later will not be readable. Add
   `ALTER DEFAULT PRIVILEGES IN SCHEMA shop GRANT SELECT ON TABLES TO reporting`.
4. `0.0.0.0/0 trust` lets anyone on any network connect as any user with no
   password. Use the reporting host's address and `scram-sha-256`.
5. A weak password written into a script; use a generated secret from a
   secret store.
6. `shared_buffers` needs a restart; the reload only marks it pending. And 8 GB
   must fit the server's RAM (usually about a quarter of it).
Better: a read-only role, optionally run against a replica so reports never
load the primary, with `statement_timeout` and a higher `work_mem` set on the role.

**Follow-ups:**
- Is there a built-in role for this? (pg_read_all_data since PostgreSQL 14, broader than one schema.)
- How do you check what a role can do? (\du, \dp, has_table_privilege, and test with SET ROLE.)

### Q: How do you change a PostgreSQL setting safely, and how do you know if it needs a restart?
**Mode:** no-ai

Check `pg_settings` for the parameter: its `context` says how it applies
(`user` and `superuser`: per session or reload; `sighup`: reload;
`postmaster`: restart). Change it with `ALTER SYSTEM SET` (written to
postgresql.auto.conf) or in postgresql.conf under configuration management,
then `SELECT pg_reload_conf()`. Verify in a new session with `SHOW` and check
`pg_settings.pending_restart` and the server log for errors such as "cannot be
changed without restarting". Prefer per-role or per-database settings
(`ALTER ROLE ... SET`) when only one workload needs a different value.

**Follow-ups:**
- What wins if a setting is in both postgresql.conf and postgresql.auto.conf? (auto.conf, it is read later.)
- How do you see where a value came from? (pg_settings.source, sourcefile, sourceline.)
