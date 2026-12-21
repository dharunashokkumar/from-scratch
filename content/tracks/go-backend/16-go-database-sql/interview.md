### Q: Is a *sql.DB a database connection? How should a service use it?
**Mode:** no-ai

No. A `*sql.DB` is a **pool** of connections plus the logic to lend them out.
`sql.Open` only creates the pool object and checks the driver name; it does not
connect, so a service calls `db.PingContext` with a timeout at startup to fail
fast on a wrong DSN. The pool is safe for concurrent use, so you create **one**
per database for the life of the process, pass it to your store by
constructor, and every request goroutine shares it. Each query borrows a
connection and returns it: `ExecContext` and `QueryRowContext(...).Scan` return
it at once, `QueryContext` keeps it until `rows.Close()` (or until `Next`
returns false), and a transaction keeps it until `Commit` or `Rollback`. You
size it with `SetMaxOpenConns` (stay well under PostgreSQL's `max_connections`
divided by the number of replicas), `SetMaxIdleConns`, and
`SetConnMaxLifetime` so connections are recycled after failovers.

**Follow-ups:**
- What is the default MaxOpenConns and why is it dangerous? (0 = unlimited: a traffic spike can open hundreds of connections and exhaust the database.)
- Which numbers from db.Stats() would you put on a dashboard? (InUse, Idle, WaitCount, WaitDuration: rising waits mean pool exhaustion or a leak.)
- Why not open a new *sql.DB per request? (Every request pays TCP + TLS + auth, and you leak pools.)

### Q: How do you prevent SQL injection in Go?
**Mode:** no-ai

Never build SQL text from input. Write the statement with placeholders (`$1`,
`$2` for PostgreSQL, `?` for MySQL) and pass the values as arguments:
`db.QueryContext(ctx, "SELECT ... WHERE title = $1", title)`. The driver sends
the statement and the values separately (extended protocol), so the database
never parses a value as SQL: `x' OR '1'='1` is just an odd title and matches
nothing. Placeholders cover values only. For identifiers that must vary, such
as a sort column, map user choices to fixed strings in code
(`"newest" -> "created_at DESC"`) and reject anything else. Defense in depth:
the app's database user should have only the rights it needs (no DROP), and
tests should include hostile inputs.

**Follow-ups:**
- Can you use a placeholder for a table name? (No. Use an allow-list.)
- Is escaping quotes yourself good enough? (No: encodings and edge cases break hand-made escaping; placeholders remove the problem.)
- How would you test it? (A test that sends `x' OR '1'='1` and `'; DROP TABLE notes; --`, then asserts 0 rows and the table still exists.)

### Q: Write a function that moves stock between two products safely.
**Mode:** no-ai

```go
func (s *Store) MoveStock(ctx context.Context, from, to int64, qty int) error {
    tx, err := s.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback() // no-op after Commit
    var have int
    err = tx.QueryRowContext(ctx, `SELECT stock FROM products WHERE id = $1 FOR UPDATE`, from).Scan(&have)
    if errors.Is(err, sql.ErrNoRows) {
        return ErrNotFound
    }
    if err != nil {
        return err
    }
    if have < qty {
        return ErrNotEnoughStock
    }
    if _, err := tx.ExecContext(ctx, `UPDATE products SET stock = stock - $1 WHERE id = $2`, qty, from); err != nil {
        return err
    }
    res, err := tx.ExecContext(ctx, `UPDATE products SET stock = stock + $1 WHERE id = $2`, qty, to)
    if err != nil {
        return err
    }
    if n, _ := res.RowsAffected(); n == 0 {
        return ErrNotFound // deferred Rollback undoes the first UPDATE
    }
    return tx.Commit()
}
```

The key points: one transaction so both updates happen or neither does;
`defer tx.Rollback()` right after `BeginTx` so every early return undoes the
work and frees the connection; every statement on `tx`, not `db`;
`FOR UPDATE` locks the source row so two concurrent moves cannot both read
"10" and both subtract; `RowsAffected` catches a missing target; a `CHECK
(stock >= 0)` constraint is a second safety net in the database.

**Follow-ups:**
- Two transfers lock rows in opposite order (A->B and B->A). What can happen? (Deadlock; PostgreSQL aborts one. Lock rows in a fixed order, e.g. by id, and retry on serialization/deadlock errors.)
- What does `Commit` returning an error mean? (Nothing was committed; return the error, the caller may retry.)
- When would you use isolation level SERIALIZABLE? (Invariants that span many rows; then you must retry on SQLSTATE 40001.)

### Q: Here is AI-written code for listing notes. What is wrong, and how do you prove it?
**Mode:** ai-pair

```go
func (s *Store) Search(ctx context.Context, q string) ([]Note, error) {
    rows, err := s.db.Query("SELECT id, title FROM notes WHERE title LIKE '%" + q + "%'")
    if err != nil {
        return nil, err
    }
    var out []Note
    for rows.Next() {
        var n Note
        if err := rows.Scan(&n.ID, &n.Title); err != nil {
            return nil, err
        }
        out = append(out, n)
    }
    return out, nil
}
```

Four bugs:
1. **SQL injection**: `q` is concatenated into the SQL. Fix:
   `WHERE title LIKE '%' || $1 || '%'` with `q` as an argument (and escape `%`
   and `_` in `q` if users must search for them literally).
2. **Connection leak**: no `defer rows.Close()`. The early `return` on a Scan
   error keeps the connection borrowed forever.
3. **Lost errors**: no `rows.Err()` after the loop, so a broken stream returns
   a partial list as if it were complete.
4. **No context**: `Query` ignores `ctx`, so a slow query cannot be cancelled
   by the request timeout. Use `QueryContext(ctx, ...)`.
Also `var out []Note` returns nil for no results, which JSON encodes as `null`;
start with `[]Note{}`.

Proof: a test that searches for `x' OR '1'='1` (must return 0 rows, not all),
a test with a cancelled context (must return `context.Canceled`), and a check
of `db.Stats().InUse == 0` after the call, run against a real PostgreSQL in CI
(a container), not a mock.

**Follow-ups:**
- Why test against real PostgreSQL rather than mocking database/sql? (Mocks accept wrong SQL; only the real database checks syntax, types, constraints and locking.)
- How do you make such tests fast and isolated? (One container per CI run, TRUNCATE or a transaction per test, unique data per test when run in parallel.)

### Q: A Go service starts timing out and the database CPU is idle. What do you check?
**Mode:** no-ai

Idle database plus slow requests points at the **pool**, not at SQL. Steps:
1. `db.Stats()` metrics: `InUse` stuck at `MaxOpenConnections` and `WaitCount`
   growing means requests are queueing for a connection.
2. Find who holds connections: a goroutine dump (`/debug/pprof/goroutine`)
   shows goroutines blocked in `database/sql.(*DB).conn` (waiters) and the code
   paths that hold `Rows` or `Tx`.
3. Usual causes: a missing `rows.Close()` on an early return, a transaction
   with no `Rollback` on an error path, a transaction that waits on an HTTP call
   while holding its connection, or a pool that is simply too small for the load.
4. On the PostgreSQL side, `pg_stat_activity` shows connections "idle in
   transaction": those are your leaked transactions.
5. Fix the leak, add query timeouts through `ctx`, and alert on `WaitDuration`.

**Follow-ups:**
- Why is "idle in transaction" dangerous for the database too? (It holds locks and blocks vacuum.)
- How does a context deadline help here? (Waiters give up instead of piling up forever, and database/sql closes Rows whose context ended.)
