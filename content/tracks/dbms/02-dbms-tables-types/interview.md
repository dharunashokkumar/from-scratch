### Q: How would you store money in PostgreSQL, and why not float?
**Mode:** no-ai

Use `numeric(p,s)`, for example `numeric(12,2)` for rupees and paise, or
store an integer count of the smallest unit (`bigint` paise). Floating point
types (`real`, `double precision`) keep binary fractions, and most decimal
fractions cannot be represented exactly:
`SELECT 0.1::float8 + 0.2::float8` gives `0.30000000000000004`, and ten
payments of 0.10 sum to `0.9999999999999999`. In a ledger that means totals
that do not reconcile and equality checks (`= 0.3`) that fail. `numeric` is
exact decimal arithmetic; it is slower than float, which does not matter for
money volumes. I would also add `CHECK (amount > 0)` or the right sign rule,
and keep the currency in its own column if there is more than one.

**Follow-ups:**
- When is float the right choice? (Measurements, scientific and ML data, where speed matters and tiny relative errors are fine.)
- What does numeric(8,2) do with 12.345 and with 1234567.89? (Rounds to 12.35; refuses the second with numeric field overflow.)

### Q: timestamp or timestamptz? Explain with an example.
**Mode:** no-ai

`timestamp` without time zone is a wall clock reading with no place
attached. `timestamptz` is an absolute moment: input is converted to UTC for
storage and shown in the session's `timezone`. Insert `'2026-12-21 10:00'`
while the session is Asia/Kolkata: the timestamptz reads `04:30+00` in UTC and
`23:30-05` the day before in New York, the same instant; the timestamp column
says `10:00` everywhere and nobody can tell where it was. For events (orders,
logins, audit logs) use timestamptz. Plain timestamp fits "local" values that
should not move, like "the shop opens at 09:00 local time" in a schedule.
Migrating old timestamp data needs `USING col AT TIME ZONE 'Asia/Kolkata'`,
or every value shifts by the difference from the session zone.

**Follow-ups:**
- Does timestamptz store the original zone? (No, only the instant in UTC; store the zone name in another column if you need it.)
- Where can the session time zone come from? (Server config, ALTER DATABASE/ROLE ... SET timezone, the client's SET, the driver.)

### Q: What is NULL, and how does it interact with constraints?
**Mode:** no-ai

NULL means "unknown or missing", not 0 and not empty text. Comparisons with
NULL give unknown (`NULL = NULL` is not true), arithmetic with NULL gives NULL,
and you test it with `IS NULL`. A column allows NULL unless it is `NOT NULL`.
A `CHECK` constraint rejects a row only when the condition is false, so
`CHECK (price > 0)` lets a NULL price through; you need `NOT NULL` as well.
`UNIQUE` also allows many NULLs by default, because two unknowns are not
considered equal (PostgreSQL 15+ has `UNIQUE NULLS NOT DISTINCT` to change
that).

**Follow-ups:**
- Should every column be NOT NULL? (Most should; use NULL only when "unknown" is a real state, e.g. a delivery date not set yet.)
- How do you give old rows a value when adding a NOT NULL column? (ADD COLUMN ... NOT NULL DEFAULT x fills them.)

### Q: serial versus identity columns. Which do you use?
**Mode:** no-ai

Both use a sequence to hand out numbers. `serial` is a PostgreSQL shortcut:
it creates a sequence and sets a default of `nextval(...)`, but nothing stops
a program inserting its own id, and later the sequence hands out the same
number and the insert fails with a duplicate key. `GENERATED ALWAYS AS
IDENTITY` is the SQL standard; it refuses hand-written values unless you say
`OVERRIDING SYSTEM VALUE`, and the sequence is tied to the column for
permissions and dumps. I use `bigint GENERATED ALWAYS AS IDENTITY` for new
tables. Either way ids have gaps after failed or rolled-back inserts, so they
are identifiers, not counters of rows.

**Follow-ups:**
- When would you use uuid instead? (Ids created by many services or clients without a shared counter, or ids that should not be guessable.)
- How do you fix a sequence that is behind the data after a bulk load? (SELECT setval(...) to max(id), or ALTER TABLE ... ALTER COLUMN id RESTART WITH n.)

### Q: An AI assistant proposed this table for a payments service. Review it.
**Mode:** ai-pair

```sql
CREATE TABLE payments (
  id serial,
  customer varchar(20),
  amount real,
  status char(10),
  paid_at timestamp,
  is_refund text
);
```
Problems, most serious first:
1. `amount real`: float for money; sums will drift. Use `numeric(12,2)` (or
   bigint paise) with `NOT NULL CHECK (amount > 0)`.
2. `id serial` with no `PRIMARY KEY`: nothing makes ids unique, and hand
   written ids can collide. Use `bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY`.
3. `paid_at timestamp`: no time zone, ambiguous across servers. Use
   `timestamptz NOT NULL DEFAULT now()`.
4. `status char(10)`: pads with spaces, and any text is accepted. Use `text`
   with `CHECK (status IN ('pending','paid','failed'))` (or an enum or lookup table).
5. `is_refund text`: a yes/no value as text accepts 'Yes', 'y', 'maybe'. Use
   `boolean NOT NULL DEFAULT false`.
6. `customer varchar(20)`: names longer than 20 characters will be refused;
   it should be `customer_id bigint NOT NULL REFERENCES customers(id)`
   (lesson 3), not a copy of the name.
7. No NOT NULL anywhere: every column may silently be empty.
I would rewrite it and test with a few bad inserts to prove each rule.

**Follow-ups:**
- How would you change amount from real to numeric on a table that already has data? (ALTER COLUMN amount TYPE numeric(12,2); it rewrites the table, so plan it for a quiet time on big tables.)
- Why not let the app validate everything instead of the database? (Other apps, scripts and manual fixes also write; only the database sees every write.)
