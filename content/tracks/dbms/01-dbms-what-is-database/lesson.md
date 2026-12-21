---
id: dbms-what-is-database
title: What is a database (and a DBMS)?
track: dbms
level: 0
minutes: 30
prerequisites: []
skills: [database-basics, dbms-role, relational-model, client-server, psql-basics, first-sql]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every app you have used keeps its data somewhere: your bank balance, your
train ticket, your exam marks, your messages. That "somewhere" is almost always
a **database**, and the program that guards it is a **DBMS**. Backend and
DevOps jobs touch databases every day: you write queries, you add tables, you
connect apps to the server, you back it up, you fix it at 2 a.m. when it is
slow. Before any of that you need a clear picture of what a database is, why
plain files are not enough, and how to move around inside one with `psql`.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a school office. All the important
**registers** (the student register, the marks register, the fee register) sit
inside a **locked cupboard**. Nobody may open the cupboard and write in a
register themselves. There is one **clerk** at the counter. Teachers and
students stand at the counter and **ask** the clerk: "add a new student Ravi",
"show me everyone who scored above 80". The clerk opens the right register,
does the work carefully, writes neatly, never lets two people scribble on the
same line at once, and hands back a slip with the answer. If the power goes
off while the clerk is writing, the clerk has a rough book where every change
was noted first, so nothing is half-written next morning.

- data = the facts themselves (Ravi, Chennai, 85 marks)
- database = the locked cupboard with all the registers of one school (database `lab` or `school`)
- table = one register in the cupboard (`students`)
- row = one line in a register (1, Ravi, Chennai, 85)
- column = one printed heading in a register (`name`, `marks`), every line fills it the same way
- DBMS (PostgreSQL) = the clerk (the only one allowed to touch the registers; checks rules, keeps order)
- client (`psql`, your app) = the person at the counter who asks
- SQL = the language you must use at the counter ("SELECT name FROM students ...")
- query = one request handed to the clerk
- result = the answer slip the clerk hands back (rows, or a message like `INSERT 0 3`)
- constraint = a rule printed on the register ("every line must have a name") that the clerk enforces
- transaction log (WAL) = the clerk's rough book: every change is noted there first, so a crash never leaves a half-written line
- server = the office building where the clerk works (it runs all the time and waits for requests)

Ways to keep data, and what happens when life gets hard:

```
way to keep data        two people write at once      crash in the middle         find 1 row in 10 million     rules on data
----------------------  ----------------------------  --------------------------  ---------------------------  --------------------------
notebook / text file    last save wins, work lost     file half-written, broken   read the whole file          none, anything goes
spreadsheet (Excel)     "file is locked by Anu"        maybe autosave, maybe not   slow, one sheet in memory    weak (cell formats)
database + DBMS         clerk queues them, both kept  rough book (WAL) repairs it  index: a few page reads      NOT NULL, CHECK, keys...
```

Database products you will hear about:

```
PostgreSQL   free, open source, very standard SQL, loved by backend teams   <- this track
MySQL        free, very common in web hosting and older PHP apps
SQLite       a database in ONE file inside your app, no server (phones, browsers)
Oracle       paid, big banks and governments
SQL Server   Microsoft's paid database, common in Windows companies
```

🎬 **What the database does, step by step.** You type these lines into `psql`.
Watch what the clerk (the PostgreSQL server) does and what the cupboard holds after each one.

```
you type (client: psql)                        state after it (server side)
---------------------------------------------  -------------------------------------------------
psql                                           psql connects over a socket to the server,
                                               logs in as postgres, opens database "lab"
CREATE TABLE students (                        new empty register "students" in the cupboard
  id int PRIMARY KEY, name text NOT NULL,      headings: id | name | city | marks
  city text, marks int);                       rules: id unique and present, name required
                                               server replies: CREATE TABLE
INSERT INTO students VALUES                    clerk checks row 1: id 1 new? yes. name? yes -> write
  (1,'Ravi','Chennai',85),                     clerk checks row 2: id 2 new? yes. name? yes -> write
  (2,'Anu','Madurai',92),                      clerk checks row 3: id 3 new? yes. name? yes -> write
  (3,'Kumar','Chennai',78);                    students: 1 Ravi 85 / 2 Anu 92 / 3 Kumar 78
                                               reply: INSERT 0 3   (3 rows added)
SELECT name, marks FROM students               clerk reads the register line by line:
WHERE marks > 80;                                line 1: Ravi 85   85 > 80? yes -> copy to slip
                                                 line 2: Anu 92    92 > 80? yes -> copy to slip
                                                 line 3: Kumar 78  78 > 80? no  -> skip
                                                 no line 4 -> stop reading
                                               slip: Ravi 85 / Anu 92   "(2 rows)"
INSERT INTO students VALUES                    clerk checks: id 2 new? NO, Anu has id 2
  (2,'Priya','Coimbatore',88);                 refuses: ERROR duplicate key ... (id)=(2)
                                               students unchanged: still 3 lines
\q                                             psql closes the connection; the data stays
                                               in the cupboard (on disk) for next time
```

What if you kept the students in a plain text file instead and two teachers
saved it at the same moment? The second save would overwrite the first, and
Ravi's new marks would be gone without any error at all.

## Learn

### 1. Data, database, DBMS: three different words
1. **Data** is facts: "Ravi lives in Chennai", "Anu scored 92".
2. A **database** is an organised collection of data kept for a purpose, for
   example everything a school needs to know about its students and marks.
3. A **DBMS** (DataBase Management System) is the program that stores the
   database on disk and lets programs read and change it safely. PostgreSQL is
   a DBMS. People often say "the database" when they mean the DBMS too, and that
   is fine in daily talk, but in an interview keep them apart: the DBMS is the
   software, the database is the data it manages.

### 2. Why not just a file or a spreadsheet?
A text file or an Excel sheet works for one person and a hundred rows. It
breaks in four places, and these four are exactly what a DBMS is built for:
1. **Two people write at once.** Two cashiers update the same sheet; the last
   save wins and the other change is silently lost. A DBMS lets many clients
   work at the same time and keeps every change (lessons 12-14: transactions,
   isolation, locks).
2. **A crash in the middle.** The power goes off while 500 lines are being
   written. A file is left half-old, half-new. A DBMS first writes each change
   to a log (the **WAL**, write-ahead log) and replays it after a crash, so a
   change is either fully there or not there at all.
3. **Finding one row in millions.** To find Ravi in a 10-million-line file you
   read the whole file. A DBMS keeps **indexes** (lesson 10), like the index at
   the back of a book, and jumps to the right page.
4. **Rules on data.** A file accepts "eighty-five" as marks. A DBMS refuses it
   when the column is a number, and refuses a student with no name when the
   column is `NOT NULL`.

### 3. The relational model: tables, rows, columns
PostgreSQL is a **relational** DBMS. "Relational" means all data is kept in
**tables** (the formal word is *relation*):
- a **table** has a name, like `students`;
- a **column** has a name and a type, like `marks int` (a whole number);
- a **row** is one record, one value for every column.
```
students
 id | name  |  city   | marks
----+-------+---------+-------
  1 | Ravi  | Chennai |    85
  2 | Anu   | Madurai |    92
  3 | Kumar | Chennai |    78
```
Rows have **no built-in order**. If you want them sorted, you must ask
(`ORDER BY`, lesson 4). Tables are linked to each other by matching values,
for example `orders.customer_id` holds a customer's `id` (lesson 3).

### 4. Client and server
PostgreSQL is a **server**: a program that runs all the time and waits. Your
app, or the `psql` tool, is a **client**: it connects, sends SQL text, and
gets results back. They talk over a **socket**: a network connection
(TCP port 5432 by default) or, on the same machine, a local socket file in
`/var/run/postgresql`. You can ask psql how it is connected:
```
school=# \conninfo
You are connected to database "school" as user "postgres" via socket in "/var/run/postgresql" at port "5432".
```
Because there is one server and many clients, the server is the single place
that decides who may do what and in which order. That is the clerk.

### 5. SQL: the language at the counter
**SQL** (Structured Query Language, said "S-Q-L" or "sequel") is how every
relational DBMS is spoken to. It is **declarative**: you describe *what* you
want ("students with marks above 80"), not *how* to find it; the DBMS picks
the how. SQL has a few families of statements:
- **DDL** (data definition): `CREATE TABLE`, `ALTER TABLE`, `DROP TABLE` change the shape.
- **DML** (data manipulation): `INSERT`, `UPDATE`, `DELETE` change the rows.
- **Queries**: `SELECT` reads rows.
- **Transaction control**: `BEGIN`, `COMMIT`, `ROLLBACK` (lesson 12).
A statement ends with a semicolon `;`. Keywords are not case sensitive
(`select` = `SELECT`); we write them in capitals so they stand out.

### 6. Why PostgreSQL for this track
PostgreSQL is free and open source, follows the SQL standard closely, has
excellent error messages, and is what most new backend teams pick (AWS RDS,
Azure, Google Cloud and Supabase all offer it). MySQL is very similar for
everything in lessons 1-9. SQLite is a database stored in one file inside the
app with no server, perfect for a phone but not for many users at once. Oracle
and SQL Server are paid products common in big companies. What you learn here
moves to all of them; only small details change.

### 7. The psql survival kit
`psql` is PostgreSQL's command-line client. Lines that start with a backslash
are **meta-commands**: psql handles them itself, they are not SQL and need no
semicolon.
```
\l            list databases on this server
\c school     connect to database "school"
\dt           list tables in the current database
\d students   describe one table: columns, types, rules (constraints), indexes
\dv           list views
\x            toggle expanded output (one column per line, good for wide rows)
\?            help for meta-commands
\h CREATE TABLE   help for an SQL statement
\q            quit
```
Real `\l` on a fresh lab container (shortened columns):
```
   Name    |  Owner   | Encoding
-----------+----------+----------
 lab       | postgres | UTF8
 postgres  | postgres | UTF8
 template0 | postgres | UTF8
 template1 | postgres | UTF8
```
`postgres` is a default database, `template0` and `template1` are templates
copied when you run `CREATE DATABASE`. Leave them alone.

The prompt tells you where you are: `lab=#` means database `lab`, and `#`
means you are a superuser (a normal user sees `>`). If the prompt becomes
`lab-#` you started a statement and psql is waiting for the `;`.

### 8. Databases, schemas, tables at a glance
One PostgreSQL **server** (also called a cluster) holds many **databases**.
Each database holds **schemas**, which are folders of tables. Each schema
holds **tables**, views and other objects.
```
server (port 5432)
 +-- database lab
 |    +-- schema public
 |         +-- table students
 |         +-- view  q_toppers
 +-- database school
      +-- schema public
```
A new database has one schema called `public`, and that is where your tables
go unless you say otherwise. That is why `\dt` shows `public | students`. A
query can only see tables in the database it is connected to; to use another
database you `\c` to it.

### 9. Your first table, walked through
1. Create the register:
```sql
CREATE TABLE students (
  id    int PRIMARY KEY,
  name  text NOT NULL,
  city  text,
  marks int
);
```
`int` is a whole number, `text` is a string of any length. `PRIMARY KEY`
means "unique and always present": no two students share an id.
`NOT NULL` means "this column must have a value". (Lesson 2 covers types and
rules in depth.)

2. Add rows. Text goes in single quotes, numbers do not:
```
lab=# INSERT INTO students VALUES (1,'Ravi','Chennai',85),(2,'Anu','Madurai',92),(3,'Kumar','Chennai',78);
INSERT 0 3
```
`INSERT 0 3` means 3 rows were added (the 0 is a leftover field, always 0).

3. Read them back:
```
lab=# SELECT * FROM students;
 id | name  |  city   | marks
----+-------+---------+-------
  1 | Ravi  | Chennai |    85
  2 | Anu   | Madurai |    92
  3 | Kumar | Chennai |    78
(3 rows)
```
`*` means "all columns". Ask for fewer and filter with `WHERE`:
```
lab=# SELECT name, marks FROM students WHERE marks > 80;
 name | marks
------+-------
 Ravi |    85
 Anu  |    92
(2 rows)
```

4. Look at the table's shape with `\d students`:
```
              Table "public.students"
 Column |  Type   | Collation | Nullable | Default
--------+---------+-----------+----------+---------
 id     | integer |           | not null |
 name   | text    |           | not null |
 city   | text    |           |          |
 marks  | integer |           |          |
Indexes:
    "students_pkey" PRIMARY KEY, btree (id)
```
Notice `int` is shown as `integer` (same thing, full name), and the primary
key created an index called `students_pkey` automatically.

5. Watch the clerk refuse bad data:
```
lab=# INSERT INTO students VALUES (2,'Priya','Coimbatore',88);
ERROR:  duplicate key value violates unique constraint "students_pkey"
DETAIL:  Key (id)=(2) already exists.
lab=# INSERT INTO students (id, city) VALUES (4,'Salem');
ERROR:  null value in column "name" of relation "students" violates not-null constraint
DETAIL:  Failing row contains (4, null, Salem, null).
```
Read errors slowly: they name the rule, the column and the bad value.

### 10. Saving a query as a view
A **view** is a saved `SELECT` with a name. It stores no rows of its own;
each time you read it, the query runs again on the current data.
```
lab=# CREATE VIEW toppers AS SELECT name, marks FROM students WHERE marks >= 85;
CREATE VIEW
lab=# SELECT * FROM toppers;
 name | marks
------+-------
 Ravi |    85
 Anu  |    92
(2 rows)
```
`CREATE OR REPLACE VIEW` changes an existing view. In every lab of this track
you save your answers as views, so the checker can read them.

### 11. Common beginner errors
- `ERROR: relation "student" does not exist`: a typo in the table name, or you
  are connected to the wrong database (check the prompt or `\conninfo`).
- `ERROR: syntax error at or near "SELCT"`: a typo in a keyword; the caret
  `^` under the line points at it.
- Nothing happens after Enter: you forgot the `;`. Type `;` and Enter.
- Double quotes `"Ravi"` mean a column or table *name*; text values always use
  single quotes `'Ravi'`.

## Do it
Open the lab. In a real PostgreSQL 17 container you will create your own
database, create the `students` register in database `lab`, fill it, save your
first two queries as views, and read `\d` output like a pro. Each step is
checked automatically.

## Check yourself
Take the quiz: DBMS versus database, why files fail, client and server, psql
meta-commands, and reading error messages.

## Interview angle
Freshers are often asked "what is a DBMS and why not use files?". Answer with
the four problems (concurrent writes, crash safety, fast lookups through
indexes, enforced rules) and one concrete example each. Knowing client-server
(the app connects to port 5432 and sends SQL) and being calm in `psql`
(`\l`, `\c`, `\dt`, `\d`) signals that you have touched a real database, not
just read about one.
