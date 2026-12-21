---
id: dbms-tables-types
title: Tables, data types and constraints
track: dbms
level: 0
minutes: 40
prerequisites: [dbms-what-is-database]
skills: [data-types, numeric-vs-float, timestamptz, null-semantics, constraints, identity-columns, alter-table]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
The type you pick for a column decides what the database will accept, how
much space it uses, and whether your sums are right. Store money as a float
and one day 0.1 + 0.2 will not equal 0.3 in a bank report. Store times without
a time zone and a server move from India to Frankfurt shifts every order by
4.5 hours. **Constraints** (NOT NULL, CHECK, DEFAULT, keys) are rules the
database enforces for every program that writes to it, so bad data is stopped
at the door instead of being cleaned up later. Interviewers ask "numeric or
float for money?", "timestamp or timestamptz?" and "serial or identity?" to see
if you have been burned in production.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a printed **railway reservation form**.
Every box on the form has a shape: the age box has room for 3 digits only,
the date box is split into DD / MM / YYYY, the "Male / Female / Other" choice
is tick boxes, the name box has a fixed length. Some boxes are marked with a
star: **required**. Some have small print: "age must be between 5 and 125".
Some are pre-filled: "Class: Sleeper" unless you change it. The PNR number at
the top is not written by you at all: the **counter machine prints it**, one
after another. The booking clerk checks every form against these rules before
filing it; a form that breaks any rule is handed back, and nothing is filed.

- table definition (`CREATE TABLE`) = the printed design of the form (which boxes exist)
- column = one box on the form (`name`, `price`, `stock`)
- data type = the shape of the box (`int` = digits only, `date` = DD/MM/YYYY, `boolean` = a tick)
- `numeric(8,2)` = a money box with 6 digits, a printed decimal point, then exactly 2 paise digits
- `NOT NULL` = the star: this box may not be left blank
- `NULL` = a box left blank: "we do not know", not zero and not empty text
- `DEFAULT` = the pre-filled value used when you leave the box out
- `CHECK` = the small print ("price must be more than 0"), checked on every form
- `GENERATED ALWAYS AS IDENTITY` = the PNR printed by the machine; you may not write it yourself
- `ALTER TABLE` = reprinting the form with a new box or a changed rule
- `DROP TABLE` = throwing away the form design and every filed form with it

The common types, in plain words:

```
type                  plain meaning                            consequence / trap
--------------------  ---------------------------------------  ------------------------------------------------
smallint / int /      whole numbers, 2 / 4 / 8 bytes           int stops at 2147483647: "integer out of range"
  bigint                                                       use bigint for ids that can grow past 2 billion
numeric(p,s)          exact decimal, p digits, s after point   money, marks with decimals; slower, always exact
real / double         approximate binary fraction (float)      0.1 + 0.2 = 0.30000000000000004; never for money
text                  any length of characters                 the normal choice in PostgreSQL
varchar(n)            text with a maximum length n             too long -> ERROR; same speed as text
char(n)               fixed length, padded with spaces         'ab' stored as 'ab   '; almost never wanted
boolean               true / false (or NULL)                   accepts 't','yes','1'; rejects 'maybe'
date                  a calendar day                           '2026-02-30' -> ERROR (no such day)
timestamp             date + clock time, NO time zone          a wall clock reading; ambiguous across zones
timestamptz           a real moment in time                    stored in UTC, shown in your session's zone
interval              a length of time                         '1 day 2 hours' * 3 = 3 days 06:00:00
uuid                  128-bit random id                        gen_random_uuid(); unique without a counter
jsonb                 a JSON document (lesson 18)              flexible fields, weaker rules
```

🎬 **What the database does, step by step.** The form design:
`products (id GENERATED ALWAYS AS IDENTITY PRIMARY KEY, name text NOT NULL,
price numeric(8,2) NOT NULL CHECK (price > 0), stock int NOT NULL DEFAULT 0
CHECK (stock >= 0))`. Watch the clerk check every rule on every form.

```
statement                                   what the clerk checks                         products after it
------------------------------------------  --------------------------------------------  ------------------------------
INSERT (name, price) VALUES ('Pen', 10)     id: machine prints 1                          1 Pen 10.00 stock 0
                                            name 'Pen' present (not NULL)? yes
                                            price 10 -> numeric(8,2) -> 10.00; > 0? yes
                                            stock left out -> DEFAULT 0; >= 0? yes
                                            all rules pass -> file it
INSERT (name, price, stock)                 id: machine prints 2                          1 Pen 10.00 0
  VALUES ('Bag', 400, 5)                    name ok, price 400.00 > 0 ok, stock 5 >= 0   2 Bag 400.00 5
INSERT (name, price)                        id: machine prints 3                          unchanged (2 rows)
  VALUES ('Free gift', 0)                   price 0.00 > 0? NO -> stop, hand form back
                                            ERROR ... violates check constraint
                                                  "products_price_check"
                                            (number 3 is used up anyway: a gap)
INSERT (name, price, stock)                 id: 4; price ok; stock -2 >= 0? NO            unchanged
  VALUES ('Lamp', 300, -2)                  ERROR ... "products_stock_check"
INSERT (price) VALUES (20)                  id: 5; name left out, no DEFAULT -> NULL      unchanged
                                            name NOT NULL? NO -> ERROR null value
                                            in column "name"
INSERT (id, name, price)                    id written by hand, but the column is         unchanged
  VALUES (10, 'Lamp', 300)                  GENERATED ALWAYS -> ERROR cannot insert a
                                            non-DEFAULT value into column "id"
INSERT (name, price)                        'three hundred' is not a number               unchanged
  VALUES ('Lamp', 'three hundred')          ERROR invalid input syntax for type numeric
INSERT (name, price) VALUES ('Lamp', 300)   id: 6; every rule passes                      1 Pen / 2 Bag / 6 Lamp
                                                                                          (3, 4, 5 burnt by failures)
```

What if `price` had been declared `double precision` instead of
`numeric(8,2)`? Ten payments of 0.10 would add up to 0.9999999999999999, the
day's report would not match the cash drawer, and nobody would get an error.

## Learn

### 1. Why columns have types at all
A **data type** tells the database what kind of value a column holds. The
database uses it to:
1. **refuse** wrong values (`'three hundred'` into a number column);
2. **store** the value compactly (an `int` is always 4 bytes);
3. **compare and sort** correctly (as numbers, 9 < 10; as text, '9' > '10').
Pick the narrowest type that can hold every real value, and never "everything
as text": you lose all three benefits.

### 2. Whole numbers: smallint, int, bigint
```
smallint   2 bytes   -32768 .. 32767
int        4 bytes   about -2.1 billion .. 2147483647
bigint     8 bytes   about +-9.2 quintillion
```
Go past the limit and PostgreSQL refuses instead of wrapping around:
```
lab=# SELECT 2147483647 + 1;
ERROR:  integer out of range
lab=# SELECT 2147483647::bigint + 1;
  ?column?
------------
 2147483648
```
`::bigint` is a **cast**: "treat this value as type bigint". Real companies
have run out of `int` ids at 2.1 billion rows; for busy tables use `bigint`.

### 3. Money and decimals: numeric versus float
`real` (4 bytes) and `double precision` (8 bytes) are **floating point**:
the value is kept as a binary fraction, and most decimal numbers (0.1, 0.2)
cannot be written exactly in binary. Small errors appear:
```
lab=# SELECT 0.1::double precision + 0.2::double precision AS d, 0.1::numeric + 0.2::numeric AS n;
          d          |  n
---------------------+-----
 0.30000000000000004 | 0.3
lab=# SELECT sum(x) AS float_sum FROM (SELECT 0.1::float8 AS x FROM generate_series(1,10)) s;
     float_sum
--------------------
 0.9999999999999999
```
`numeric` stores decimal digits exactly. `numeric(8,2)` means 8 digits in
total, 2 of them after the point, so the biggest value is 999999.99. Values
are rounded to 2 places, and too-big values are refused:
```
lab=# SELECT 12.345::numeric(8,2) AS rounded;
 rounded
---------
   12.35
lab=# SELECT 1234567.89::numeric(8,2);
ERROR:  numeric field overflow
DETAIL:  A field with precision 8, scale 2 must round to an absolute value less than 10^6.
```
Rule: money, marks with decimals, anything a human adds up and checks =
`numeric`. Measurements from sensors, scientific values, ML features =
`double precision` (fast, and tiny errors do not matter).

### 4. Text: text, varchar(n), char(n)
- `text` holds any length. In PostgreSQL it is the normal choice.
- `varchar(n)` is text with a maximum length. Same speed as `text`; use it
  only when the limit is a real business rule (a 10-digit phone number, a
  2-letter state code). Too long is an error on insert:
  `ERROR: value too long for type character varying(5)`. Careful: an explicit
  cast `'Ravi Kumar Sharma'::varchar(5)` silently cuts it to `Ravi ` instead.
- `char(n)` pads with spaces to exactly n characters: `'ab'::char(5)` is stored
  as `'ab   '`. Trailing spaces cause confusing comparisons. Avoid it.

### 5. boolean, date, time, interval, uuid
- `boolean` is `true`, `false` or `NULL`. Input like `'t'`, `'yes'`, `'1'`
  works; `'maybe'` gives `invalid input syntax for type boolean`.
- `date` is a calendar day. PostgreSQL checks the calendar:
  `'2026-02-30'::date` gives `date/time field value out of range`.
  Date arithmetic works in days:
```
lab=# SELECT '2026-12-21'::date + 10 AS ten_days_later, '2026-12-31'::date - '2026-12-21'::date AS days_between;
 ten_days_later | days_between
----------------+--------------
 2026-12-31     |           10
```
- `time` is a clock time without a date (shop opening hours).
- `interval` is a length of time: `interval '1 day 2 hours' * 3` gives
  `3 days 06:00:00`; `timestamp + interval '1 hour 30 minutes'` moves a time.
- `uuid` is a 128-bit random identifier such as
  `565c6ce4-d70e-46fa-97d5-5447bde1d5d0`, made with `gen_random_uuid()`.
  Useful when ids are created in many places without a shared counter.
- `jsonb` stores a JSON document; lesson 18 shows when that is a good idea.

### 6. timestamp versus timestamptz (the time zone trap)
- `timestamp` (without time zone) is just a wall clock reading:
  "2026-12-21 10:00". It does not say *where*.
- `timestamptz` (with time zone) is a real moment. PostgreSQL converts the
  input to UTC to store it, and converts back to the session's `timezone`
  setting when it shows it.

Walkthrough: one row, inserted while the session is in India time, then read
from three different time zones.
```
lab=# SET timezone = 'Asia/Kolkata';
lab=# INSERT INTO tz_demo VALUES ('2026-12-21 10:00', '2026-12-21 10:00');
lab=# SELECT * FROM tz_demo;
         ts          |           tstz
---------------------+---------------------------
 2026-12-21 10:00:00 | 2026-12-21 10:00:00+05:30
lab=# SET timezone = 'UTC';
lab=# SELECT * FROM tz_demo;
         ts          |          tstz
---------------------+------------------------
 2026-12-21 10:00:00 | 2026-12-21 04:30:00+00
lab=# SET timezone = 'America/New_York';
lab=# SELECT * FROM tz_demo;
         ts          |          tstz
---------------------+------------------------
 2026-12-21 10:00:00 | 2026-12-20 23:30:00-05
```
1. The `timestamptz` column shows the **same moment** each time, written in
   the reader's zone.
2. The `timestamp` column shows "10:00" everywhere; nobody can tell whether
   it meant India or New York.
Rule: for "when did it happen" (orders, logins, logs) use `timestamptz`.

### 7. NULL: "we do not know"
`NULL` is not zero and not an empty string. It means the value is missing or
unknown. Any arithmetic or comparison with NULL gives NULL:
```
lab=# SELECT NULL = NULL AS eq, NULL IS NULL AS isnull, 5 + NULL AS plus;
 eq | isnull | plus
----+--------+------
    | t      |
```
`NULL = NULL` is not true (two unknowns are not known to be equal), so you
test with `IS NULL` / `IS NOT NULL`. Lesson 4 covers this "three-valued
logic" in detail. A column accepts NULL unless you add `NOT NULL`.

### 8. Constraints: NOT NULL, DEFAULT, CHECK
A **constraint** is a rule on a column or table that the database checks on
every INSERT and UPDATE, from every program:
```sql
CREATE TABLE products (
  id        int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name      text NOT NULL,
  price     numeric(8,2) NOT NULL CHECK (price > 0),
  stock     int NOT NULL DEFAULT 0 CHECK (stock >= 0),
  active    boolean NOT NULL DEFAULT true,
  added_at  timestamptz NOT NULL DEFAULT now()
);
```
- `NOT NULL`: the column must have a value.
- `DEFAULT 0`: value used when the INSERT leaves the column out. `now()` is
  allowed too: the time of the insert.
- `CHECK (price > 0)`: any true-or-false condition on the row. The row is
  refused only when the condition is **false**; if it is NULL the row passes
  (that is why `price` also needs `NOT NULL`).
PostgreSQL names unnamed constraints itself: `products_price_check`. You can
name them: `CONSTRAINT price_positive CHECK (price > 0)`. `\d products` shows
everything:
```
                                  Table "public.products"
  Column  |           Type           | Collation | Nullable |           Default
----------+--------------------------+-----------+----------+------------------------------
 id       | integer                  |           | not null | generated always as identity
 name     | text                     |           | not null |
 price    | numeric(8,2)             |           | not null |
 stock    | integer                  |           | not null | 0
 active   | boolean                  |           | not null | true
 added_at | timestamp with time zone |           | not null | now()
Indexes:
    "products_pkey" PRIMARY KEY, btree (id)
Check constraints:
    "products_price_check" CHECK (price > 0::numeric)
    "products_stock_check" CHECK (stock >= 0)
```

### 9. Identity columns versus serial
An id that the database counts for you can be made two ways:
1. `serial` (old style): creates a hidden **sequence** (a counter object)
   and sets `DEFAULT nextval('old_style_id_seq')`. Nothing stops a program
   from writing its own id, and then the counter collides with it later:
```
lab=# INSERT INTO old_style (id, name) VALUES (1, 'manual');
INSERT 0 1
lab=# INSERT INTO old_style (name) VALUES ('auto');
ERROR:  duplicate key value violates unique constraint "old_style_pkey"
DETAIL:  Key (id)=(1) already exists.
```
2. `GENERATED ALWAYS AS IDENTITY` (SQL standard, use this): the database
   refuses hand-written ids unless you say `OVERRIDING SYSTEM VALUE`:
```
ERROR:  cannot insert a non-DEFAULT value into column "id"
DETAIL:  Column "id" is an identity column defined as GENERATED ALWAYS.
HINT:  Use OVERRIDING SYSTEM VALUE to override.
```
`GENERATED BY DEFAULT AS IDENTITY` allows hand-written ids (useful when
loading old data) and has the same collision risk as serial.
Ids have **gaps**: a failed or rolled-back insert still uses up its number.
Never rely on ids being 1, 2, 3 with no holes.

### 10. Changing a table: ALTER TABLE and DROP TABLE
Tables change as the business changes. Each line below was run on the real
products table above:
```sql
ALTER TABLE products ADD COLUMN category text;                        -- new column, NULL in old rows
ALTER TABLE products ADD COLUMN weight_grams int NOT NULL DEFAULT 0;  -- old rows get 0
ALTER TABLE products RENAME COLUMN category TO kind;
ALTER TABLE products ALTER COLUMN stock TYPE bigint;                  -- change type
ALTER TABLE products ADD CONSTRAINT name_not_blank CHECK (length(trim(name)) > 0);
ALTER TABLE products DROP COLUMN weight_grams;                        -- data in it is gone
```
Adding a constraint checks the rows already there, and refuses if any break it:
```
lab=# ALTER TABLE products ADD CONSTRAINT price_cap CHECK (price < 100);
ERROR:  check constraint "price_cap" of relation "products" is violated by some row
lab=# ALTER TABLE products ALTER COLUMN name TYPE varchar(3);
ERROR:  value too long for type character varying(3)
```
A type change can need a rule for converting old values, given with `USING`:
```sql
ALTER TABLE events ALTER COLUMN happened_at TYPE timestamptz
  USING happened_at AT TIME ZONE 'Asia/Kolkata';   -- "these old values were India time"
```
`DROP TABLE products;` deletes the table and all its rows at once (no undo
outside a transaction). `DROP TABLE IF EXISTS x;` does not fail when `x` is
missing; it prints a NOTICE instead. On a big production table, some ALTERs
rewrite every row and lock the table while they do it; lesson 16 shows how
teams change big tables safely.

## Do it
Open the lab: you will design a products table with the right types,
defaults and checks, prove that bad inserts are refused, add a column and a
named constraint, fix a money column stored as float, and convert a
time-zone-less column to timestamptz without shifting the times.

## Check yourself
Take the quiz: picking types, the float money trap, what NULL means in a
CHECK, identity versus serial, and what ALTER TABLE does to existing rows.

## Interview angle
Expect "how would you store money?" (numeric, or an integer number of paise;
never float, show the 0.1 + 0.2 example), "timestamp or timestamptz?"
(timestamptz for events, with the time zone demo), and "serial or identity?"
(identity, GENERATED ALWAYS). Strong answers also mention that constraints
protect the data from every app, not just yours, and that ids have gaps.
