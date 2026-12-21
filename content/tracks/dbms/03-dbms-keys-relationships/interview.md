### Q: Design the tables for a small online shop: customers, products and orders with several products each.
**Mode:** no-ai

```sql
CREATE TABLE customers (
  id    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name  text NOT NULL,
  email text NOT NULL UNIQUE
);
CREATE TABLE products (
  id    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name  text NOT NULL,
  price numeric(10,2) NOT NULL CHECK (price > 0)
);
CREATE TABLE orders (
  id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  customer_id bigint NOT NULL REFERENCES customers(id),   -- default: refuse delete
  ordered_at  timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE order_items (
  order_id   bigint REFERENCES orders(id) ON DELETE CASCADE,
  product_id bigint REFERENCES products(id),
  qty        int NOT NULL CHECK (qty > 0),
  unit_price numeric(10,2) NOT NULL,          -- price at the time of the order
  PRIMARY KEY (order_id, product_id)
);
CREATE INDEX ON orders (customer_id);
CREATE INDEX ON order_items (product_id);
```
Reasoning: surrogate keys, UNIQUE on the natural key (email), the FK on the
many side, a junction table for the many-to-many between orders and
products, CASCADE only for order lines (they are part of the order), the
default refuse rule for customers and products so history cannot vanish,
`unit_price` copied into the line because product prices change later, and
indexes on FK columns because PostgreSQL does not create them.

**Follow-ups:**
- Why copy unit_price instead of joining to products.price? (The product price changes; the order must keep what the customer paid.)
- How would you add product categories? (A categories table plus a product_categories junction table.)

### Q: What does a foreign key prevent, and what does it not prevent?
**Mode:** no-ai

It prevents a child row pointing at a missing parent (insert or update of
the child), and it prevents deleting or changing a parent key while children
point at it, unless the ON DELETE / ON UPDATE rule says CASCADE or SET NULL.
It does not check NULL values: a NULL foreign key is allowed unless the
column is NOT NULL. It does not create an index on the child column, so
deletes on the parent and joins can be slow without one. It does not stop
wrong-but-existing values (pointing an order at the wrong customer).

**Follow-ups:**
- What does DEFERRABLE INITIALLY DEFERRED do? (Checks the FK at COMMIT instead of per statement; useful when inserting rows that point at each other.)
- Why might a team skip FKs entirely? (Sharded or very high write systems; then the app must guarantee integrity, and orphans usually appear.)

### Q: Natural key versus surrogate key. When would you use each?
**Mode:** no-ai

A natural key is a real attribute that is unique (email, PAN, ISBN, country
code). A surrogate key is a generated value with no meaning (identity or
uuid). Natural keys are self-explaining and avoid an extra column, but they
change (email), can be reused (phone numbers), can be sensitive (PAN would be
copied into every child table) and are often long. Surrogates are stable and
small, so I use them as primary keys and keep the natural key with a UNIQUE
constraint. Natural keys are fine for small, truly stable lookup tables such
as ISO country codes or currency codes.

**Follow-ups:**
- identity or uuid? (Identity: compact, ordered, readable. UUID: generated anywhere, not guessable, bigger; random v4 hurts index locality, time-ordered UUIDv7 helps.)
- Can a primary key be made of two columns? (Yes, a composite key, as in order_items (order_id, product_id).)

### Q: Explain CASCADE, RESTRICT and SET NULL with a real example of when each is right.
**Mode:** no-ai

- CASCADE: deleting the parent deletes its children. Right for children that
  are part of the parent and meaningless alone: order_items of an order,
  comments of a deleted draft post.
- RESTRICT / NO ACTION (default): refuse to delete a parent that still has
  children. Right for history and money: a customer with orders, a product
  that appears in past orders. You soft-delete them instead (an `active` or
  `deleted_at` column).
- SET NULL: keep the children and blank the pointer. Right for optional
  links: a ticket assigned to an agent who left, or orders kept for tax after
  a customer exercises the right to be deleted.
The danger of CASCADE is that `DELETE 1` can remove thousands of rows in
other tables, and chains of cascades go further than people expect.

**Follow-ups:**
- What is the difference between RESTRICT and NO ACTION? (NO ACTION can be deferred to the end of the transaction; RESTRICT is checked immediately.)
- How do you find every table that would be affected by a cascade? (Query pg_constraint for confrelid, or look at "Referenced by" in \d.)

### Q: An AI assistant generated this schema for students and courses. Review it.
**Mode:** ai-pair

```sql
CREATE TABLE students (
  email text PRIMARY KEY,
  name  text,
  course_ids text          -- comma separated, e.g. '3,7,12'
);
CREATE TABLE courses (
  id    int,
  title text
);
CREATE TABLE marks (
  student_email text REFERENCES students(email) ON DELETE CASCADE,
  course_id     int,
  mark          int
);
```
Problems:
1. `course_ids text` as a comma-separated list breaks the relational model:
   no foreign key can check it, finding "students in course 7" needs string
   matching, and removing one course means editing text. Use a junction table
   `enrollments (student_id, course_id, PRIMARY KEY (student_id, course_id))`
   with two foreign keys.
2. `courses.id` has no PRIMARY KEY, so duplicate ids are possible and nothing
   can reference it. `marks.course_id` therefore has no foreign key either.
3. Email as the primary key: when a student changes email, every marks row
   must change. Use a surrogate `id` and `email text NOT NULL UNIQUE`.
4. `ON DELETE CASCADE` on marks: deleting a student silently deletes their
   academic record. Marks are history; use the default refuse rule (and
   soft-delete students).
5. `marks` has no key: the same student and course can get two marks rows.
   Add `PRIMARY KEY (student_id, course_id)` (or include an exam id).
6. No NOT NULL or CHECK anywhere: `name` can be empty, `mark` can be -5 or 500;
   add `CHECK (mark BETWEEN 0 AND 100)`.

**Follow-ups:**
- Could marks itself be the junction table? (Yes, if a student only has marks for enrolled courses; then marks has FKs to both and the composite key.)
- How would you migrate the existing comma-separated data? (string_to_table(course_ids, ',') to explode it into enrollment rows, then drop the column.)
