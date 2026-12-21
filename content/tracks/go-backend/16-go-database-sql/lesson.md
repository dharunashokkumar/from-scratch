---
id: go-database-sql
title: PostgreSQL with database/sql
track: go-backend
level: 2
minutes: 50
prerequisites: [go-errors, go-select-context, go-json-apis]
skills: [database-sql, connection-pool, sql-placeholders, sql-injection, sql-null, db-transactions, pgx]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Until now Anu's notes lived in a Go map: restart the program and every note is
gone. Real services keep their data in a database, and in Go backends that
database is very often PostgreSQL, reached through the standard package
`database/sql`. Almost every production incident you will meet in a Go
service touches this layer: a pool that runs out of connections, a query that
hangs forever because it had no timeout, a transfer that half-happened because
it was not in a transaction, a login form that let an attacker read every row
(SQL injection). Interviewers know this, so "how does `database/sql` work?" is
a standard backend question. After this lesson you can answer it and you can
write a correct data layer.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **taxi stand** outside Ravi's shop. Your
program is the shop, PostgreSQL is a warehouse across town, and every trip to
the warehouse needs a taxi (a network connection). Making a new taxi is slow
(TCP handshake, login), so a **stand manager** keeps a few taxis waiting and
lends them out. You never own a taxi: you **borrow** one for one job and the
manager takes it back. For a big trip where several things must all happen or
none at all, you **book one taxi for the whole trip** and at the end you either
sign the receipt (everything counts) or tear it up (nothing counts). The
instructions you give the driver are a **printed order form with boxes**: you
fill the boxes, you never write on the instructions themselves.

- `*sql.DB` = the stand manager (NOT a taxi: it lends taxis and takes them back)
- connection = one taxi (one TCP connection to PostgreSQL, logged in)
- `sql.Open("pgx", dsn)` = hire a manager and give him the warehouse address (no taxi exists yet)
- `db.PingContext(ctx)` = send one taxi on a test drive to prove the address works
- `SetMaxOpenConns(10)` = the stand may own at most 10 taxis; the 11th customer waits
- `SetMaxIdleConns(5)` = at most 5 empty taxis may wait at the stand; extra ones go home
- `SetConnMaxLifetime(30m)` = every taxi is retired after 30 minutes, a fresh one replaces it
- `QueryContext` = borrow a taxi, it brings back a truck of boxes (rows) and WAITS while you unload
- `rows.Next()` + `rows.Scan(&a, &b)` = take the next box off the truck and put its items in your hands
- `rows.Close()` = tell the taxi "done, go back to the stand"
- `QueryRowContext(...).Scan` = a trip for exactly one box; the taxi returns by itself
- `ExecContext` = a trip that changes things (INSERT, UPDATE, DELETE) and returns only a count
- `$1, $2` placeholders = the boxes on the order form: data goes in boxes, never into the instructions
- `BeginTx` / `Commit` / `Rollback` = book one taxi for the whole trip / sign the receipt / tear it up
- `ctx` with a timeout = "if the trip takes more than 2 seconds, turn around"

The ways to use the stand:

```
call                         taxi borrowed?        gives back                 returns taxi when
---------------------------  --------------------  -------------------------  ----------------------------
sql.Open(driver, dsn)        no (no taxi yet)      *sql.DB (the manager)      -
db.PingContext(ctx)          yes, briefly          error                      at once
db.ExecContext(ctx, q, a..)  yes, briefly          sql.Result (rows changed)  at once
db.QueryRowContext(...)      yes                   *sql.Row                   after .Scan(...)
db.QueryContext(ctx, q, a..) yes, KEPT             *sql.Rows                  rows.Close() or Next()==false
db.BeginTx(ctx, nil)         yes, KEPT for the tx  *sql.Tx                    tx.Commit() or tx.Rollback()
tx.ExecContext / tx.Query..  uses the tx's taxi    same as above              with the tx
```

🎬 **What the program does, step by step.** The `people` table holds three rows:
(1, Ravi, Chennai), (2, Anu, NULL), (3, Kumar, Madurai). The pool allows 10
connections. These numbers are from a real run in the lab image.

```
Go line / event                                   state after it
------------------------------------------------  ---------------------------------------------------
db, err := sql.Open("pgx", dsn)                   pool: open=0 inUse=0 idle=0   (no connection yet!)
db.SetMaxOpenConns(10) ...                        limits stored, still no connection
db.PingContext(pctx)                              taxi 1 created, drives, returns: open=1 inUse=0 idle=1
rows, err := db.QueryContext(ctx,                 taxi 1 borrowed by rows:        open=1 inUse=1 idle=0
   "SELECT id, name, city ... ORDER BY id")       server sends 3 rows down taxi 1's connection
defer rows.Close()                                (registered, runs when the function returns)
for rows.Next() {                                 each round: move to the next row
  round 1: Next() = true                          current row = (1, Ravi, Chennai)
           rows.Scan(&id, &name, &city)           id=1 name="Ravi" city={String:"Chennai" Valid:true}
  round 2: Next() = true                          current row = (2, Anu, NULL)
           rows.Scan(&id, &name, &city)           id=2 name="Anu"  city={String:"" Valid:false}  (NULL)
  round 3: Next() = true                          current row = (3, Kumar, Madurai)
           rows.Scan(&id, &name, &city)           id=3 name="Kumar" city={String:"Madurai" Valid:true}
  round 4: Next() = false                         no more rows -> loop stops, rows closes itself
}
rows.Err()                                        nil (the stream ended normally, not by an error)
rows.Close()                                      taxi 1 back at the stand:      open=1 inUse=0 idle=1
db.QueryRowContext(ctx, "... id = $1", 99)        taxi 1 borrowed, server finds no row, taxi returned
   .Scan(&name)                                   err = sql.ErrNoRows ("sql: no rows in result set")
```

What if you return early from the loop and forget `rows.Close()`? The taxi
never comes back: after 10 such calls every request in the service waits
forever for a connection, and the database looks "slow" when it is not.

## Learn

### 1. `sql.Open` gives you a pool, not a connection

`database/sql` is the standard interface. It knows nothing about PostgreSQL;
a **driver** does the talking. We use pgx (`github.com/jackc/pgx/v5`), the most
used PostgreSQL driver. Its `stdlib` package registers itself under the name
`"pgx"` when imported, so you import it only for that side effect, with `_`:

```go
import (
    "database/sql"
    _ "github.com/jackc/pgx/v5/stdlib" // registers driver "pgx"
)
```

Step by step, a correct `Open`:

1. `db, err := sql.Open("pgx", dsn)`. The DSN (data source name) is a URL like
   `postgres://postgres@localhost:5432/lab?sslmode=disable`: user, host, port,
   database, options. `sql.Open` only checks the driver name and remembers the
   DSN. It does **not** connect.
2. Set the pool limits (section 8).
3. `db.PingContext(ctx)` with a timeout: the first real connection. A wrong
   password or a dead host now fails at startup, not on the first user request.
4. Keep that one `*sql.DB` for the whole life of the program and share it with
   every goroutine. It is safe for concurrent use. Never open one per request.

A real run of the program from the trace printed the pool counters after each
step:

```
after sql.Open:   open=0 inUse=0 idle=0
after PingContext: open=1 inUse=0 idle=1
after QueryContext: open=1 inUse=1 idle=0
```

C++ comparison: with libpq you hold a `PGconn*` and you are the pool. Go's
`*sql.DB` is closer to a thread-safe pool object that hands out connections
and takes them back.

### 2. The query methods

| Method | Use it for | Gives back |
|---|---|---|
| `ExecContext` | INSERT, UPDATE, DELETE, CREATE without returned rows | `sql.Result`: `RowsAffected()` |
| `QueryRowContext` | exactly one row (by primary key, `RETURNING`, `count(*)`) | `*sql.Row`, read with `.Scan` |
| `QueryContext` | zero or more rows | `*sql.Rows`, loop with `Next`/`Scan` |
| `BeginTx` | several statements that must succeed or fail together | `*sql.Tx` with the same methods |

Always use the `...Context` versions and pass the request's `ctx`. The old
names without `Context` use `context.Background()`: they can never be cancelled.

### 3. Placeholders, and why `fmt.Sprintf` is a security hole

PostgreSQL placeholders are `$1`, `$2`, `$3` (MySQL uses `?`). You write the SQL
text with placeholders and pass the values as extra arguments. The driver sends
the text and the values **separately**; the database never parses a value as
SQL. Here is a real run with the user input `x' OR '1'='1` against the
3-person table:

```
UNSAFE SQL text: SELECT name FROM people WHERE name = 'x' OR '1'='1'
  rows returned: 3
SAFE SQL text:   SELECT name FROM people WHERE name = $1   arg: x' OR '1'='1
  rows returned: 0
UNSAFE with an honest quote: SELECT name FROM people WHERE name = 'Ravi's'
  error: ERROR: syntax error at or near "s" (SQLSTATE 42601)
```

Read it slowly:
1. `fmt.Sprintf` pasted the input into the SQL. The quote in the input closed
   the string, and `OR '1'='1'` became part of the WHERE clause: always true,
   so every row came back. That is **SQL injection**. With `'; DROP TABLE ...`
   style input it can destroy data.
2. With `$1`, the same input is just a strange name. Nobody is called that, so
   0 rows.
3. Even honest data breaks the unsafe version: `Ravi's` has a quote.

Rule: values always go through placeholders. Placeholders work only for
**values**, not for table or column names. If a column name must vary (a
"sort by" option), pick it from a fixed allow-list in Go code
(`map[string]string{"newest": "created_at DESC"}`), never from raw input.

### 4. Reading many rows: `Next`, `Scan`, `Close`, `Err`

```go
rows, err := db.QueryContext(ctx, `SELECT id, title FROM notes ORDER BY id`)
if err != nil {
    return nil, err
}
defer rows.Close()            // 1. give the connection back, whatever happens
notes := []Note{}             // 2. empty, not nil: JSON shows [] not null
for rows.Next() {             // 3. false when rows run out OR on an error
    var n Note
    if err := rows.Scan(&n.ID, &n.Title); err != nil { // 4. one pointer per column, in order
        return nil, err
    }
    notes = append(notes, n)
}
return notes, rows.Err()      // 5. was the loop stopped by an error?
```

Why each line matters:
1. `defer rows.Close()` comes right after the error check. Any early `return`
   inside the loop would otherwise keep the connection (the "taxi" never
   returns). It is Go's version of a C++ RAII destructor.
2. `Scan` needs one pointer per selected column, in the same order, with types
   that fit (`BIGINT` -> `int64`, `TEXT` -> `string`, `TIMESTAMPTZ` -> `time.Time`).
3. `rows.Next()` returning false does not mean "success". A network error in
   the middle of a large result also stops the loop. Only `rows.Err()` tells
   you which one happened.

### 5. No row, and NULL

`QueryRowContext(...).Scan(...)` returns `sql.ErrNoRows` when nothing matched.
That is a normal situation ("note 99 does not exist"), so translate it at the
data layer into your own error, and keep the SQL detail inside:

```go
var ErrNotFound = errors.New("not found")

err := s.db.QueryRowContext(ctx, `SELECT title FROM notes WHERE id = $1`, id).Scan(&n.Title)
if errors.Is(err, sql.ErrNoRows) {
    return Note{}, ErrNotFound // the HTTP layer maps this to 404
}
```

A column that may be NULL cannot be scanned into a plain `string`: Scan
returns an error. You have two choices:
- `sql.NullString` (also `NullInt64`, `NullTime`, generic `sql.Null[T]`): a
  struct `{String string; Valid bool}`. `Valid: false` means NULL.
- A pointer, `*string`: nil means NULL. Nice for JSON (`null`).

Real output from the trace program:

```
round 2: id=2 name=Anu city={String: Valid:false}
id 99: sql: no rows in result set
is sql.ErrNoRows: true
Anu's city pointer is nil: true
```

For UPDATE and DELETE there is no `ErrNoRows`: a statement that matched zero
rows succeeds. Check `res.RowsAffected()` and return `ErrNotFound` when it is 0.

### 6. Transactions: all or nothing

Ravi moves 2 pens from product 1 to product 999, which does not exist. Two
statements: subtract from 1, add to 999. Without a transaction the first one
stays done even though the second one failed. With a transaction, step by step:

1. `tx, err := db.BeginTx(ctx, nil)`: borrow one connection and send `BEGIN`.
   Every statement must now use `tx`, not `db` (a `db` call would borrow a
   different connection, outside the transaction).
2. `defer tx.Rollback()`: if we return early for any reason, undo everything.
   After a successful `Commit`, `Rollback` does nothing (it returns
   `sql.ErrTxDone`, which we ignore).
3. Run the statements with `tx.ExecContext` / `tx.QueryRowContext`.
4. Check every error and `RowsAffected`; on a problem just `return err`.
5. `return tx.Commit()`: make it permanent and give the connection back.

Real run (`move` uses a transaction, `moveNoTx` uses plain `db` calls):

```
start:           pens=10 books=2
move 3 to books: <nil> -> pens=7 books=5
move 2 to 999:   not found -> pens=7 books=5
no tx, to 999:   not found -> pens=5 books=5
move 50:         ERROR: new row for relation "products" violates check constraint "products_stock_check" (SQLSTATE 23514) -> pens=5 books=5
in use: 0
```

The third line is the bug in production: 2 pens vanished. In the lab you also
read the stock with `SELECT ... FOR UPDATE`, which **locks** that row until the
transaction ends, so two requests moving pens at the same moment cannot both
see "10 pens" and both subtract.

### 7. Timeouts, and the leak you can see

Every query should run under a context with a deadline, usually the
request's context (from `r.Context()`) or a shorter one:

```go
ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
defer cancel()
_, err = db.ExecContext(ctx, `SELECT pg_sleep(3)`)
```

Real output:

```
took 500ms
err: timeout: context deadline exceeded
is DeadlineExceeded: true
```

The query gave up after exactly the deadline, and the error wraps
`context.DeadlineExceeded`, so `errors.Is` works on it. The request that was
waiting is freed instead of hanging for 3 seconds (or forever).

The second half of that program set `SetMaxOpenConns(2)` and ran three
queries without `rows.Close()`:

```
query 1: ok after 0s, inUse=1
query 2: ok after 0s, inUse=2
query 3: ok after 1s, inUse=2
```

Query 3 had to wait until query 1's one-second context expired; only then did
`database/sql` close the forgotten rows and free a connection. With
`context.Background()` it would have waited forever. A missing `Close` looks
exactly like "the database is slow".

### 8. Pool settings, with numbers

| Setting | Lab value | Why |
|---|---|---|
| `SetMaxOpenConns(10)` | 10 | PostgreSQL allows about 100 connections in total. 4 app replicas x 10 = 40 leaves room for migrations and admins. Default is 0 = unlimited, which can overload the database. |
| `SetMaxIdleConns(5)` | 5 | Keep some warm taxis for the next burst. Default is 2. Must be <= max open. |
| `SetConnMaxLifetime(30m)` | 30 min | Old connections are replaced, so a database failover or a load balancer change is picked up. |
| `SetConnMaxIdleTime(5m)` | (optional) | Close connections nobody used for a while. |

`db.Stats()` returns these counters (`OpenConnections`, `InUse`, `Idle`,
`WaitCount`, `WaitDuration`). Export them as metrics: a growing `WaitCount`
means the pool is too small or something leaks.

### 9. Migrations are plain SQL files

The table structure is code too. Keep it in numbered files in the repo:

```
migrations/001_create_notes.sql
migrations/002_create_products.sql
```

Apply them in name order, once each, on every environment (the lab setup runs
`psql -v ON_ERROR_STOP=1 -f` for each). Never edit a migration that already
ran somewhere: add `003_add_tag_index.sql` instead. Tools like goose, golang-migrate
or Atlas also record which files ran in a table, but the idea is the same.

## Do it
Open the lab. In `store.go` you build a `NoteStore` on a real PostgreSQL 17:
`Open` with pool limits and a ping, `Create`/`Get` with `RETURNING`, NULL and
`ErrNotFound`, `List` that never leaks a connection, `Update`/`Delete` with
`RowsAffected`, a `FindByTitle` that survives SQL injection, and `MoveStock`,
a transaction that rolls back when the target product is missing.

## Check yourself
The quiz asks what `sql.Open` really does, which call keeps a connection
borrowed, how to spot SQL injection, what `rows.Err()` is for, how NULL is
scanned, and the order of steps in a transaction.

## Interview angle
Expect "is `*sql.DB` a connection?" (no, a pool, safe to share), "how do you
prevent SQL injection?" (placeholders, allow-list for identifiers), "what
happens if you forget `rows.Close()`?" (pool exhaustion), and "write a money
transfer" (transaction, `defer Rollback`, row lock, check `RowsAffected`). In
an AI-pair round you will likely get generated code that uses `fmt.Sprintf` for
SQL or ignores `rows.Err()`: name the bug, fix it, and prove it with a test that
sends `x' OR '1'='1`.
