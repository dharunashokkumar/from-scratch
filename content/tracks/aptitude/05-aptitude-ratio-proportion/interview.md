### Q: Two servers share traffic in the ratio 3 : 2 and together handle 10,000 requests a second. How many does each handle? If the smaller one is replaced by one that is twice as fast, what is the new split?
**Mode:** no-ai

Parts: 3 + 2 = 5, one part = 10,000 / 5 = 2,000. Server A handles 3 x 2,000 =
6,000 and server B 2 x 2,000 = 4,000 requests a second.

If B is replaced by a server twice as fast and the load balancer splits by
capacity, B's share doubles in parts: 3 : 4. Total 7 parts, one part = 10,000 /
7, about 1,429. A handles about 4,286 and B about 5,714. I would say the
assumption out loud: this only holds if the balancer weights by capacity; a
round-robin balancer would still send 50 : 50.

**Follow-ups:**
- What if total traffic grows 30% with the 3 : 4 split? (13,000 / 7 x 3 and x 4: about 5,571 and 7,429.)
- How would you check the real split in production? (Per-instance request metrics, then compare with the configured weights.)

### Q: An AI assistant solved this partnership problem. Review it.
**Mode:** ai-pair

Problem: "Priya starts a shop with Rs 30,000. Meena joins after 4 months with
Rs 45,000. The profit at the end of the year is Rs 36,000. Find each share."

The AI wrote:

> "Profit is shared in the ratio of investments: 30,000 : 45,000 = 2 : 3. Total
> 5 parts, one part = 7,200. Priya gets Rs 14,400 and Meena gets Rs 21,600."

The mistake: it ignored time. In a partnership, profit is shared by capital x
time. Priya's money was in for 12 months and Meena's for only 8.

Correct working:
1. Priya: 30,000 x 12 = 3,60,000. Meena: 45,000 x 8 = 3,60,000.
2. Ratio 1 : 1. Each gets 36,000 / 2 = Rs 18,000.
3. Check: the AI's answer pays Meena for 4 months when Meena's money was not in
   the shop, so it cannot be fair.

How I would say it: "the method is the partnership rule without the time
factor. I would ask the AI to show the money-months, which exposes the error
immediately."

**Follow-ups:**
- If Meena also takes a Rs 6,000 salary for running the shop, what changes? (Pay the salary first, split the remaining 30,000 equally: Priya 15,000, Meena 15,000 + 6,000 = 21,000.)
- When can you ignore time? (When every partner's money is in for the same period.)

### Q: If 4 machines process a batch in 6 hours, how long do 6 machines take? What are you assuming?
**Mode:** no-ai

This is inverse variation: machine-hours stay fixed. 4 x 6 = 24 machine-hours,
so 6 machines take 24 / 6 = 4 hours. Assumptions I would state: the work splits
evenly across machines, every machine runs at the same speed, and there is no
shared bottleneck (the same disk, network or a single coordinator). In real
systems that last one usually breaks the clean ratio: adding machines gives
less than proportional speed-up.

**Follow-ups:**
- How many machines to finish in 3 hours? (24 / 3 = 8.)
- What law describes the limit from the part that cannot be split? (Amdahl's law.)

### Q: Priya's parent is 4 times as old as Priya. In 20 years the parent will be twice as old as Priya. How old are they now? Solve it aloud.
**Mode:** no-ai

Let Priya be x, so the parent is 4x. In 20 years: 4x + 20 = 2(x + 20) =
2x + 40, so 2x = 20 and x = 10. Priya is 10 and the parent is 40. Check: in 20
years they are 30 and 60, and 60 is twice 30.

Gap method as a cross-check: the age gap is fixed at 3x now. When the parent is
twice Priya's age, the gap equals Priya's age, so Priya will then be 3x. That
is 20 years from now: 3x - x = 20, x = 10. Same answer.

**Follow-ups:**
- How many years ago was the parent 7 times as old? (40 - t = 7(10 - t) gives t = 5: ages 5 and 35.)
- Why does the gap method work? (Both people age by the same amount, so the difference is constant.)
