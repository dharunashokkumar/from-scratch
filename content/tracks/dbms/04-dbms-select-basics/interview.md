### Q: This query should return active products in the stationery or school category, but it returns inactive ones too. Why?
**Mode:** no-ai

```sql
SELECT name FROM products
WHERE category = 'stationery' OR category = 'school' AND active = true;
```
AND has higher precedence than OR, so it is read as
`category = 'stationery' OR (category = 'school' AND active = true)`. Every
stationery product passes, active or not; only school products are filtered.
Fix with brackets or IN:
```sql
WHERE category IN ('stationery', 'school') AND active
```
I would prove it by running both and comparing the rows, and I add brackets
any time AND and OR are mixed, even when not strictly needed, so the next
reader does not have to know the precedence table.

**Follow-ups:**
- What is the precedence of NOT, AND, OR? (NOT, then AND, then OR.)
- Would IN behave differently with a NULL in the list? (x IN (1, NULL) is true when x = 1, unknown otherwise; NOT IN with a NULL is never true, lesson 6.)

### Q: Explain NULL and three-valued logic in SQL. Give a bug it causes.
**Mode:** no-ai

NULL means unknown. Comparisons involving NULL return unknown rather than
true or false, so SQL logic has three values. AND and OR follow the rules
"unknown AND false = false", "unknown OR true = true", everything else with
unknown stays unknown, and NOT unknown is unknown. WHERE (and ON, and HAVING)
keep a row only when the condition is true. Bugs:
- `WHERE email = NULL` returns nothing; use `IS NULL`.
- `WHERE city <> 'Chennai'` silently drops rows with a NULL city; use
  `city IS DISTINCT FROM 'Chennai'` or add `OR city IS NULL`.
- `NOT IN (subquery)` returns nothing if the subquery yields a NULL.
- `count(email)` skips NULLs while `count(*)` does not (lesson 7).
`coalesce(x, default)` turns NULL into a value for display or math.

**Follow-ups:**
- Is NULL = NULL true? (No, unknown. NULL IS NOT DISTINCT FROM NULL is true.)
- How do ORDER BY and DISTINCT treat NULLs? (DISTINCT and GROUP BY treat all NULLs as one group; ORDER BY puts them last in ASC by default in PostgreSQL.)

### Q: In what order does the database evaluate a SELECT statement, and why does it matter?
**Mode:** no-ai

Logically: FROM (and JOINs), WHERE, GROUP BY, HAVING, SELECT (expressions
and aliases), DISTINCT, ORDER BY, LIMIT/OFFSET. Consequences: a column alias
defined in SELECT cannot be used in WHERE (it does not exist yet) but can be
used in ORDER BY; aggregate functions cannot appear in WHERE (they run in
the GROUP BY step), which is why HAVING exists; LIMIT applies after sorting,
so ORDER BY ... LIMIT gives a top-N. The optimizer may physically reorder work
(push filters down, use an index to avoid sorting), but the result must be as
if this order were followed.

**Follow-ups:**
- How would you filter on a computed column without repeating the expression? (Wrap it in a subquery or CTE and filter outside, lesson 8.)
- Why is OFFSET 100000 slow? (The skipped rows are still produced and thrown away; keyset pagination with WHERE id > last_seen is faster.)

### Q: What is the difference between LIKE, ILIKE and =, and what about performance?
**Mode:** no-ai

`=` compares the whole value exactly (case sensitive for text). `LIKE`
matches a pattern: `%` is any sequence of characters, `_` one character; it
is case sensitive. `ILIKE` is PostgreSQL's case-insensitive LIKE. A pattern
with a fixed start (`'Pen%'`) can use a suitable B-tree index; a leading
wildcard (`'%book%'`) cannot, so it scans the table, and on large tables you
use a trigram index (pg_trgm) or full-text search instead. For
case-insensitive equality, `lower(email) = lower('Ravi@Example.com')` with an
index on `lower(email)` is the common pattern.

**Follow-ups:**
- How do you search for a literal % or _? (Escape it: LIKE '50\%%' with the default backslash escape.)
- What does BETWEEN include? (Both ends; for timestamps prefer >= start AND < next_day.)

### Q: An AI assistant wrote this report query. Review it before it goes into a dashboard.
**Mode:** ai-pair

"Top 5 most expensive products that are in stock, excluding the travel
category, cheapest-first page 2 for the mobile app":
```sql
SELECT name, price * 1.18 AS with_tax
FROM products
WHERE stock > 0 OR stock = NULL
  AND category != 'travel' OR category = NULL
  AND with_tax > 0
LIMIT 5 OFFSET 5;
```
Problems:
1. `with_tax` is used in WHERE; aliases do not exist at the WHERE step, so
   the query fails with `column "with_tax" does not exist`. Repeat the
   expression or filter in an outer query.
2. `stock = NULL` and `category = NULL` are never true; it should be
   `IS NULL`, and the requirement ("in stock") does not even want NULL stock.
3. Mixed AND/OR without brackets: it reads as
   `stock > 0 OR (stock = NULL AND category != 'travel') OR (category = NULL AND ...)`,
   so every in-stock travel item comes back.
4. No ORDER BY: "top 5" and "page 2" are meaningless without a sort, and the
   rows can change between calls. Also the request mixes "most expensive"
   and "cheapest-first": ask which one is meant.
5. If category can be NULL and those rows should stay, use
   `category IS DISTINCT FROM 'travel'`.
A corrected version, assuming "most expensive first":
```sql
SELECT name, round(price * 1.18, 2) AS with_tax
FROM products
WHERE stock > 0
  AND category IS DISTINCT FROM 'travel'
ORDER BY price DESC, id
LIMIT 5 OFFSET 5;
```
The extra `id` in ORDER BY makes paging stable when two prices are equal. I
would run it on the lab data and check the rows by hand before shipping.

**Follow-ups:**
- Why add id to the ORDER BY? (Ties: without a unique tiebreaker, equal prices can swap between pages, showing a row twice or never.)
- What would you use instead of OFFSET for deep pages? (Keyset paging: WHERE (price, id) < (last_price, last_id) ORDER BY price DESC, id DESC.)
