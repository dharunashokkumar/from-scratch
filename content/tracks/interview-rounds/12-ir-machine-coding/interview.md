### Q: You have 90 minutes to build a Buy-Now-Pay-Later system in memory. How do you spend the first 10?
**Mode:** no-ai

I read the whole spec and underline every number and comparison word (15
days, "more than", "rounded up"). I ask the questions that change the design:
money in whole rupees or paise, whether order ids are unique per customer or
across all, what happens to a repay larger than what is owed. Then I write
the model as four lines: Due (amount, remaining, due_day; is it overdue,
pay), Account (limit and dues; available, limit check, repay oldest first),
the service (finds accounts, owns rules across customers like unique order
ids) and a command runner (text in, text out). I start with a driver that
runs the spec's example, so I can demo from minute 25.

**Follow-ups:**
- Which rule did you put in the service and not in Account, and why?
- What would you cut if you were behind at minute 60?

### Q: Why is this rule in this class? (Kumar points at the limit check in your Account class.)
**Mode:** no-ai

Account holds both pieces of data the rule needs, the credit limit and the
open dues, so it can answer "available = limit - outstanding" without asking
anyone. If the check sat in the command runner, every other way in (an HTTP
handler, a batch job, a test) would have to repeat it, and one day one of
them would forget. The service only finds the account and passes the call
on. The one rule the service owns is order id uniqueness, because only it
sees every customer's orders.

**Follow-ups:**
- Two requests for the same customer arrive at the same time on a server. What breaks, and where do you fix it?
- Where would a per-customer payment term (not always 15 days) go?

### Q: New requirement at minute 75: late fees. What do you do?
**Mode:** no-ai

I repeat it back with an example to check I have the rule (2% of the
original amount, rounded up, minimum 10, once per due, counts against the
limit). The fee is about one due, so it goes into Due: a fee field set once,
added to remaining. Account sums fees over its dues, the service over its
accounts, and the runner gets one more command. Then I run the old demo and
the new examples. If my model is right this is about 15 lines and nothing
old changes; if it forces a rewrite, I say why in the review and what I
would model differently.

**Follow-ups:**
- Should paying first cover the fee or the principal? Who decides, and does your code make that easy to change?
- How would you make fee rules swappable per customer type?

### Q: Your demo crashes on the interviewer's input at minute 72. What now?
**Mode:** no-ai

I read the error aloud, find the command that caused it and say what I think
is wrong before I touch code ("the type is 'BIKE' in capitals and I compare
with 'bike'"). I make the smallest fix, rerun the whole input, not only that
line, and say what test I would add. Then I say honestly that a validation
pass was missing and how I would structure it (one helper, check before any
state change, named errors). Panicking or rewriting a class at minute 72 is
the worst option.

**Follow-ups:**
- How do you avoid this situation in the first place?
- What does "check everything, then change" mean in your code?

### Q: In an AI-allowed machine coding round, how do you split the work with the assistant?
**Mode:** ai-pair

I keep the model and the plan: I write the class list and who owns which
rule, and the driver, myself. Then I ask for one class at a time with that
context and the exact rules ("repay pays dues by due_day, then by purchase
order; a rejected repay changes nothing"). I run every piece through the
driver and the spec's example before I accept it, and I read it for the
usual slips: isinstance letting True through as an amount, state changed
before validation, rounding down where the spec says up, uniqueness checked
per customer instead of globally. In the review I explain every line as
mine, including what I changed in what the assistant gave me.

**Follow-ups:**
- The assistant's Account class passes your sample but fails a repay across two customers. How do you debug it?
- What part of this round would you never delegate, and why?
