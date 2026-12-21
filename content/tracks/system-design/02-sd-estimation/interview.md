### Q: TiffinBox has 2 million daily active users. Estimate the load and tell me what it means for the design.
**Mode:** no-ai

I state my assumptions, then go step by step:
1. **Assumptions:** each user opens about 10 menus a day; 1 in 10 users orders once a day; dinner peak is about 5x the average; a menu response is 20 KB; an order record is 5 KB, kept 1 year with 3 copies; one API server handles about 400 requests/s at safe CPU.
2. **Reads:** 2 M x 10 = 20 M menu reads a day. 20 M / 86,400 = about 230/s average, about 1,150/s at the dinner peak.
3. **Writes:** 200,000 orders a day = about 2.3/s, about 12/s at peak. Read-heavy: about 100 reads per order.
4. **Storage:** 200,000 x 5 KB = 1 GB a day, x 3 copies = 3 GB a day, about 1.1 TB a year.
5. **Bandwidth:** 1,150/s x 20 KB = 23 MB/s, x 8 = about 185 Mbps at peak.
6. **Cache:** 50,000 menus x 20 KB = 1 GB in total; the hot 20% is 0.2 GB.
7. **Servers:** about 1,170 req/s / 400 = 2.9, round up to 3, plus 2 spare = 5, spread over 2-3 zones.

What it decides: one Postgres primary easily handles 12 writes/s; menus go behind a small Redis cache, which also takes most reads off the database; 1.1 TB a year means no sharding for the first years; 5 API servers normally, more on IPL nights. Sanity check: 5 servers for one city's food app is plausible.

**Follow-ups:**
- What if the peak factor on IPL final night is 10x? (About 2,300 req/s, / 400 = 5.8 -> 6 + 2 = 8 servers; pre-scale before the match because autoscaling reacts minutes late.)
- Which number are you least sure of? (Per-server capacity: it must come from a load test; I would say so and size with margin.)
- Where does delivery tracking fit? (20,000 riders pinging every 4 s = 5,000 writes/s, more than everything else combined: separate in-memory store for the latest location.)

### Q: Why do you round so much? Isn't a precise estimate better?
**Mode:** no-ai

The estimate only has to pick a design, and designs change at about 10x, not at 15%. 400 writes/s and 500 writes/s both mean one database primary; 400 and 40,000 do not. Rounding to one or two digits and using 10^5 seconds a day lets me do it in my head, out loud, in 4 minutes, and leaves time for the deep dive. The 10^5 trick is 14% low; I say "about" and, if a number lands near a decision boundary (say near what one node can handle), I redo just that one exactly.

**Follow-ups:**
- When would you be exact? (When cost or a contract depends on it: a cloud bill, a capacity purchase, an SLA.)
- How do you catch a 1,000x slip? (A sanity check at the end: does the server count, storage and bandwidth fit what a company of this size runs?)

### Q: How do you size a Redis cache for TiffinBox menus?
**Mode:** no-ai

1. Data set: 50,000 restaurants x 20 KB menu JSON = 1 GB.
2. Skew: about 20% of menus get about 80% of reads (an assumption I would check with real hit ratios), so the hot set is 0.2 GB.
3. Overhead: Redis keeps keys, pointers and metadata, so plan about 1.5-2x the raw size: 0.3-0.4 GB.
4. Since even the full 1 GB is small, I would simply cache all menus on one node with a few GB of RAM, plus a replica for failover.
5. If the answer had been hundreds of GB, I would shard the cache across nodes with consistent hashing.

**Follow-ups:**
- How do you check the 80/20 assumption? (Export hit and miss counters; if the hit ratio is low, grow the cache or look for a scan pattern.)
- What if the menus also have photos? (Photos go to object storage and a CDN, not Redis; the cache holds only JSON.)

### Q: An AI assistant produced this capacity estimate for Anu's notes API. Check it.
**Mode:** ai-pair

The AI wrote:
```
DAU 1,000,000. Each user writes 5 notes/day -> 5,000,000 writes/day.
Writes/sec = 5,000,000 / 3,600 = 1,389/s.
Each note 2 KB -> 10 GB/day. Over 5 years: 10 GB x 5 = 50 GB. One disk is enough.
Reads: 20 per note -> 100 M/day -> 1,157/s. Each read returns 2 KB -> 2.3 MB/s = 2.3 Mbps.
Servers: 1,157 / 500 per server = 2.3 -> 2 servers.
```

Flaws, fixes, and how I verify:
1. **Divided by 3,600 (an hour), not 86,400 (a day).** 5,000,000 / 86,400 = about 58 writes/s, not 1,389. 24x off.
2. **Forgot the days in a year.** 10 GB a day x 365 x 5 years = 18,250 GB = about 18 TB, not 50 GB; with 3 copies about 55 TB. "One disk" is wrong; this needs planning for sharding or tiered storage.
3. **Bytes vs bits.** 2.3 MB/s x 8 = about 18.5 Mbps, not 2.3 Mbps.
4. **Rounded servers down and sized for the average.** 2.3 servers is 3, never 2, and the fleet must carry the peak, not the average.
5. **Writes ignored in the server count.** At a 5x peak: about 5,800 reads/s + about 290 writes/s = about 6,100 requests/s; / 500 = 12.2, round UP to 13, plus 2 spare = 15 servers, not 2.
6. **No replication factor** in storage at all.

To verify, I redo each line on the board with units written next to every number (notes/day, s/day, KB, GB, bits), then sanity-check: 15 servers and 55 TB over 5 years for 1 M users is plausible; 2 servers and 50 GB is not.

**Follow-ups:**
- Which error changes the design most? (The storage one: 50 GB vs 55 TB decides between one database and a sharded or tiered store.)
- How would you make the AI less likely to slip? (Ask it to show units on every line and to state each assumption separately; then check the units, not just the digits.)

### Q: Explain N+2. Why not just N, or N+1?
**Mode:** no-ai

N is the number of servers that can just carry the peak. With only N, any single failure drops you below the peak. N+1 survives one failure, but servers are routinely taken out on purpose too, for deploys and kernel patches; if one is out for a deploy and another crashes, N+1 falls short. N+2 covers one planned and one unplanned loss at the same time (Google's SRE book describes the same practice). For zones: if 10 servers sit in 2 zones and a whole zone fails, the other zone alone must carry the peak, so you may need more than N+2 in total, which is why the zone layout is part of the estimate.

**Follow-ups:**
- When is N+1 enough? (Batch jobs or internal tools where users can wait a few minutes.)
- How does autoscaling change this? (It adds capacity for slow growth, but it lags a sudden spike, so keep N+2 for the expected peak and pre-scale for known events.)
