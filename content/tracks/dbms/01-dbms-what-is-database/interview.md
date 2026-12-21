### Q: What is a DBMS, and why would you not just store data in files?
**Mode:** no-ai

A DBMS (database management system) is the software that stores data on
disk and is the only path for reading and changing it; PostgreSQL, MySQL and
Oracle are examples. The database is the data it manages. Files fail in four
places that a DBMS solves:
1. Concurrency: two users saving the same file means the last save wins and
   the other change is lost. A DBMS handles many clients at once with
   transactions and locks.
2. Crash safety: a power cut in the middle of a write leaves a file half
   written. A DBMS writes changes to a write-ahead log first and recovers from
   it, so a change is all or nothing (atomicity, durability).
3. Fast lookups: finding one row in 10 million lines means reading the whole
   file. A DBMS uses indexes to read only a few pages.
4. Integrity rules: a file accepts anything. A DBMS enforces types,
   NOT NULL, CHECK, unique and foreign keys.
It also adds a query language (SQL), access control (users and roles) and
backups.

**Follow-ups:**
- When is a plain file actually fine? (One writer, small data, no rules: logs, config, a CSV export.)
- What is ACID? (Atomicity, consistency, isolation, durability; lesson 12 goes deep.)

### Q: Explain the client-server model of PostgreSQL. What happens when your app runs a query?
**Mode:** no-ai

PostgreSQL runs as a server process that listens on TCP port 5432 (and a
Unix socket on the same machine). The app is a client: it opens a connection,
logs in as a database user to one database, and sends SQL text. The server
starts a backend process for that connection, parses the SQL, plans how to
run it, executes it against the tables (checking constraints and
permissions), and sends back rows or an error. The client never touches the
data files. Because many clients share one server, the server is the single
place that orders their changes and enforces the rules.

**Follow-ups:**
- What is a connection pool and why do apps use one? (Opening a connection is costly, and each one is a process on the server; a pool reuses a few.)
- How do you see which database and user psql is using? (\conninfo, or SELECT current_database(), current_user.)

### Q: What is the difference between a database, a schema and a table in PostgreSQL?
**Mode:** no-ai

One PostgreSQL server (cluster) holds many databases; a connection is to
exactly one database and cannot query tables in another. Inside a database,
schemas are namespaces, like folders: `public` exists by default, and you can
create `sales` or `audit` to group tables and to grant permissions per group.
Tables (and views, functions, indexes) live in a schema, so the full name is
`schema.table`, for example `public.students`. In MySQL, "database" and
"schema" mean the same thing, which confuses people moving between the two.

**Follow-ups:**
- How does PostgreSQL find a table when you write just students? (The search_path setting, usually "$user", public.)
- Why would a team use two schemas instead of two databases? (Cross-schema joins work in one query; cross-database joins do not.)

### Q: Relational versus "just a spreadsheet": what does the relational model give you?
**Mode:** no-ai

Data is kept in tables with named, typed columns, and every row has the same
columns. Each fact is stored once and tables are linked by keys: an order row
stores `customer_id`, not the customer's name and city. That avoids copies
that disagree. You describe what you want in SQL (declarative) and the DBMS
chooses how to get it. Rows have no inherent order, which lets the DBMS store
and fetch them however is fastest; you ask for an order with ORDER BY. A
spreadsheet mixes data, formatting and formulas in cells, has weak types, no
real keys, and one writer at a time.

**Follow-ups:**
- Why does "rows have no order" matter in practice? (SELECT without ORDER BY can return rows in a different order tomorrow; tests that rely on it break.)
- Name a case where a non-relational store fits better. (Lesson 18: e.g. a cache or huge append-only event streams.)

### Q: An AI assistant gave a beginner this advice. What is wrong with it?
**Mode:** ai-pair

> "To start with PostgreSQL, run `psql` and type `\dt;` to create a table.
> Use double quotes for text: `INSERT INTO students VALUES (1, "Ravi");`.
> Rows always come back in the order you inserted them, so you never need
> ORDER BY. If you get 'relation does not exist', PostgreSQL is broken;
> reinstall it."

Four mistakes:
1. `\dt` lists tables, it does not create one; tables are made with
   `CREATE TABLE`. Meta-commands also need no semicolon.
2. Double quotes are for identifiers (table and column names). `"Ravi"` is
   read as a column named Ravi, giving `column "Ravi" does not exist`. Text
   values use single quotes: `'Ravi'`.
3. Rows have no guaranteed order. On a small new table they often come back in
   insert order, but after updates, deletes or a parallel plan they will not.
   Use ORDER BY whenever order matters.
4. "relation does not exist" almost always means a typo in the name, or
   being connected to the wrong database or schema. Check `\conninfo` and
   `\dt` before touching the installation.

**Follow-ups:**
- How would you check the AI's claims yourself? (Run them in a throwaway container: they cost seconds to test.)
- When would a table name really need double quotes? (Mixed case or spaces, e.g. "OrderItems"; better to avoid such names.)
