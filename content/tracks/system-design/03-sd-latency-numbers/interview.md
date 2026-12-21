### Q: Give me the latency numbers you use when you design, and one design decision each one drives.
**Mode:** no-ai

Typical values, as orders of magnitude:
- **L1 cache ~1 ns, RAM ~100 ns.** Hot data in memory is essentially free; that is why an in-process or Redis cache beats a database query.
- **NVMe SSD random read ~20-100 us; HDD seek ~5-10 ms.** Random reads on spinning disks are about 100x slower, so databases with random access run on SSDs, and HDDs are for sequential or cold data (backups, logs).
- **Round trip in one zone ~0.1-0.5 ms; between zones ~1-2 ms.** Chatty services stay in one zone; a synchronous database replica in another zone adds about 1-2 ms to every commit.
- **Bengaluru-Mumbai ~20-30 ms; India-US ~200-250 ms.** Users should be served from a nearby region or a CDN edge; cross-ocean synchronous calls do not belong on the request path.
- **Handshakes:** TCP 1 RTT, TLS 1.3 1 RTT (1.2 needs 2), so a new HTTPS request costs 3 RTT; reuse connections and keep pools between services.
- **Throughput:** 1 Gbps = 125 MB/s; a 1 GB transfer takes 8 s on 1 Gbps.

**Follow-ups:**
- Why is cross-region replication usually asynchronous? (A synchronous write to another region would add a 20-250 ms round trip to every commit.)
- What sets the lower bound on cross-country latency? (The speed of light in fibre, about 200 km per ms; about 1 ms of round trip per 100 km of fibre.)

### Q: TiffinBox's checkout takes about 230 ms for some users. Break the time down and tell me what you would change.
**Mode:** no-ai

I draw the path with a number on every hop. Phone in Bengaluru, servers in Mumbai, RTT 25 ms.
1. Network on a new connection: TCP 1 RTT + TLS 1 RTT + request 1 RTT = 75 ms.
2. Server: session check 1 ms; cart 15, coupon 25 and address 10 ms in parallel = 25 ms; UPI payment provider 120 ms; Postgres write 8 ms; queue job and analytics in parallel = 3 ms. Total 157 ms.
3. Sum: 75 + 157 = 232 ms on a new connection; 25 + 157 = 182 ms on a warm one.

Changes, biggest first:
- **Reuse the connection** (keep-alive, or HTTP/2 multiplexing from app start): saves 50 ms.
- **Payment provider (120 ms) is the critical path.** Keep a pooled, warm connection to it; ask whether part of the work (risk checks) can start in parallel with the cart and coupon checks.
- **Coupon (25 ms) is the slowest of the parallel group**; making the cart faster saves nothing.
- **Notification and analytics** already run in parallel; better, put them on a queue after the response so they are off the path entirely (saves 3 ms).
I would verify with tracing (a span per call) and look at p99, not the average.

**Follow-ups:**
- What if all calls were serial? (1 + 15 + 25 + 10 + 120 + 8 + 2 + 3 = 184 ms server time, 27 ms more.)
- Can you call the payment provider before writing the order? (Only with an idempotency key and a pending order record, so a retry after a crash does not charge twice.)

### Q: Why do you put p99 in an SLO instead of the average?
**Mode:** no-ai

The average mixes the fast majority with the slow few and describes nobody. Example: 98 requests at 20 ms and 2 at 2,000 ms average to 59.6 ms, while users feel either 20 ms or 2 s. The p99 says "1 in 100 requests is slower than this", which is a promise users can feel. It also matters more than it sounds: a page makes many requests and active users make many pages, so the most valuable users hit the tail most often. I measure percentiles from histograms (not by averaging per-server percentiles, which is mathematically wrong) and alert on p99 together with the error rate.

**Follow-ups:**
- Why can you not average the p99s of 10 servers? (Percentiles do not combine that way; merge the histograms, then compute the percentile.)
- What usually causes a fat tail? (GC pauses, lock contention, a slow disk or noisy neighbour, retries, cold caches, queueing at high CPU.)

### Q: A search request fans out to 100 shards. Each shard has a p99 of 200 ms and a p50 of 10 ms. What latency does the user see, and how do you fix it?
**Mode:** no-ai

The request waits for all 100 shards, so it is as slow as the slowest. The chance that at least one shard is in its slow 1% is 1 - 0.99^100 = 63%. So the user's median is already near a shard's p99, about 200 ms, not 10 ms. To get back to "slow only 1% of the time", each shard would have to be slow only about 0.01% of the time (1 - 0.99^(1/100)), which is unrealistic. Practical fixes:
1. **Hedged requests:** after about the p95 time, send the same sub-request to a replica and take the first answer (a few % more load).
2. **Timeout with partial results:** answer with 98 of 100 shards and mark the result as partial.
3. **Fewer shards or a cache** in front for popular queries.
4. **Fix causes** of the slow 1% (GC, hot shards, noisy neighbours).

**Follow-ups:**
- Why not just retry after a timeout? (A retry waits for the timeout first; a hedge is sent earlier, at the p95, and the first answer wins.)
- What is the risk of hedging? (Extra load; cap hedges at a few percent and cancel the loser.)

### Q: An AI assistant wrote this latency estimate for the TiffinBox Home screen. Review it.
**Mode:** ai-pair

The AI wrote:
```
User in Bengaluru, servers in us-east-1 (cheaper).
Network: 1 round trip = 225 ms.
Server: session 0.5 ms + menus 1 ms + offers 20 ms + recommendations 15 ms
        (called in parallel) = 36.5 ms.
Total: 225 + 36.5 = 261.5 ms average, under our 300 ms p99 target.
Bandwidth: 20 KB response on 10 Mbps = 2 ms.
```

Flaws I would name:
1. **Region choice.** Serving Indian users from the US puts 200-250 ms of physics on every round trip. Fix: an Indian region (Mumbai, about 25 ms from Bengaluru), or at least a CDN edge that ends TLS locally.
2. **Only 1 round trip counted.** A new HTTPS connection needs TCP + TLS 1.3 + request = 3 RTT = 675 ms from the US. Even warm it is 225 ms.
3. **Parallel calls added as serial.** If menus, offers and recommendations run in parallel, the group costs max(1, 20, 15) = 20 ms, so the server part is 0.5 + 20 = 20.5 ms, not 36.5. (The label says parallel but the math is serial.)
4. **Average compared with a p99 target.** An average says nothing about p99; the p99 includes slow offers calls, retries and the phone's own network.
5. **Bytes vs bits.** 20 KB = 160 kilobits; on 10 Mbps that is 16 ms, not 2 ms.

Corrected estimate from Mumbai: new connection 3 x 25 = 75 ms + 20.5 ms server + 16 ms transfer = about 112 ms; warm about 62 ms, with room under 300 ms for the tail. I would verify with a synthetic check from a Bengaluru vantage point and real-user p99 from the app, and a trace per request to confirm the parallel group really runs in parallel.

**Follow-ups:**
- The AI says us-east-1 is cheaper. How do you answer? (Compare the saving with the conversion lost to a slow checkout; for user-facing paths, latency usually wins. Batch jobs can run in the cheaper region.)
- How do you check that calls really run in parallel? (Distributed tracing: parallel spans overlap on the timeline; serial ones line up end to end.)
