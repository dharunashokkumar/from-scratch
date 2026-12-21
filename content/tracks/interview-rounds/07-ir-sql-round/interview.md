### Q: Find every rider who has never been assigned an order. Why might the obvious query return nothing?
**Mode:** no-ai

The obvious `WHERE id NOT IN (SELECT rider_id FROM orders)` returns no rows
if any order has a NULL rider_id (for example cancelled orders that were never
assigned). NOT IN is a chain of "<>" tests joined by AND, and "3 <> NULL" is
unknown, so the whole test is unknown for every rider. I write it with NOT
EXISTS instead:
`SELECT r.name FROM riders r WHERE NOT EXISTS (SELECT 1 FROM orders o WHERE o.rider_id = r.id);`
or a LEFT JOIN with `WHERE o.id IS NULL`. Then I check: the riders returned
should have zero rows in orders, and I count them.

**Follow-ups:**
- Would NOT IN work if you add WHERE rider_id IS NOT NULL inside the subquery?
- Which of NOT EXISTS and LEFT JOIN does PostgreSQL usually plan better? How would you check?

### Q: Top rider per city by delivered orders, keeping ties. Walk me through it.
**Mode:** no-ai

First I ask: delivered only? ties shown? Then in steps. A CTE counts delivered
orders per rider: join riders for the name and city, WHERE status =
'delivered', GROUP BY city and name. A second CTE adds
`RANK() OVER (PARTITION BY city ORDER BY deliveries DESC)`. The outer query
keeps rank 1. RANK (or DENSE_RANK) keeps both riders when two tie;
ROW_NUMBER would drop one. Counting all orders instead of delivered ones
would let a cancelled order decide the winner. I run it and check one city by
hand.

**Follow-ups:**
- Now the top 2 per city, with ties. RANK or DENSE_RANK, and what is the difference?
- How would you do it without window functions?

### Q: Daily revenue with a running total, and every day must appear. What are the traps?
**Mode:** no-ai

Two traps. Days with no orders vanish from a GROUP BY on orders, so I build
the days with `generate_series` and LEFT JOIN the delivered orders, with
`coalesce(sum(amount), 0)`. And the running total must run over daily rows:
if I put `sum(amount) OVER (ORDER BY day)` on the raw orders, two orders of
the same day get the same cumulative value (the default frame includes peers
with an equal ORDER BY value), and the rows are per order, not per day. So:
aggregate per day first, then the window over the daily rows. I check that
the last running total equals the total delivered revenue.

**Follow-ups:**
- What is the default window frame when you write ORDER BY in OVER, and how do you change it?
- How would you show a 7-day moving average instead?

### Q: Finance says some customers were charged twice. How do you find them, and what do you ask first?
**Mode:** no-ai

I look at payments first: `SELECT DISTINCT status FROM payments`. If two
gateway versions wrote 'success', 'SUCCESS' and 'Success', a filter on
`status = 'success'` misses charges, so I compare `lower(status)`. I ask
whether failed retries count (they should not: no money moved). Then GROUP BY
order_id with HAVING count(*) > 1 over successful payments, joined to orders
for the amount, and refund = sum of successful amounts minus the order amount.
I check one order by hand and say the total refund out loud, because finance
will act on it.

**Follow-ups:**
- How would you stop double charges at the database level? (an idempotency key with a unique constraint)
- The payments table has 500 million rows. Which index helps this query?

### Q: An AI assistant wrote this for "percent of late deliveries per rider": `SELECT rider_id, count(*) FILTER (WHERE late) * 100 / count(*) FROM orders GROUP BY rider_id`. Review it.
**Mode:** ai-pair

Three problems. First, integer division: count * 100 / count truncates, so 2
of 3 late gives 66, not 66.7; use `100.0 *` and `round(..., 1)`. Second, it
counts every order, including cancelled ones, which have no delivery time:
filter `status = 'delivered'` first. Third, it groups by rider_id with no
name and includes the NULL rider_id group of unassigned orders; join riders
and drop that group. I would also ask how "late" is defined (more than 45
minutes, and whether exactly 45 is late) and check the boundary row. Then I
run both versions and show the rows that differ, so the review is evidence,
not opinion.

**Follow-ups:**
- How do you check an AI-written query is right without trusting either of you?
- What prompt would have made the assistant get it right the first time?
