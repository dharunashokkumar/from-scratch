### Q: Explain the CAP theorem using TiffinBox, which has data centres in Bengaluru and Mumbai.
**Mode:** no-ai

CAP uses precise words. Consistency means linearizable: the system acts like one copy and a read returns the latest completed write. Availability means every request to a working node gets a real answer. Partition tolerance means the system keeps working when messages between nodes are lost. The theorem says that **during a partition** you must give up C or A. It is not "pick 2 of 3": the link between Bengaluru and Mumbai will fail one day, so P is not optional.

Example: the link is down for 4 minutes and a Mumbai user pays from the wallet.
1. CP: Mumbai cannot confirm with the Bengaluru leader, so it returns "payment failed, please retry". No double spend, but Mumbai users cannot pay for 4 minutes.
2. AP: Mumbai accepts the payment locally. Users are happy, but Bengaluru may have accepted a payment from the same wallet, and when the link returns the balances conflict.

For the wallet I choose CP; for restaurant ratings I choose AP. With no partition, both sides work normally, and the trade-off becomes latency versus consistency (PACELC): a synchronous replica in Mumbai adds about 25 ms to every commit.

**Follow-ups:**
- Is a single Postgres server "CA"? (Only in the sense that it has no network between replicas; as soon as clients reach it over a network that can fail, a client cut off from it gets no answer, so it is effectively CP.)
- What does the user see in the CP case? (A clear error with a retry, and the retry uses an idempotency key so it cannot charge twice.)
- Does CAP say anything about latency? (No. That is what PACELC adds.)

### Q: Assign a consistency model to each kind of TiffinBox data and say how you would get it.
**Mode:** no-ai

- Wallet balance and payments: linearizable. One Postgres leader per wallet, all reads and writes there, a synchronous replica (`synchronous_commit = on`) so a leader crash loses no committed payment. Cost: one extra round trip per commit.
- Assigning an order to a rider: linearizable. A conditional update on the leader (`UPDATE orders SET rider_id = $1 WHERE id = $2 AND rider_id IS NULL`), or a lock in etcd.
- A user's own profile, address and cart: read-your-writes. After a user writes, route that user's reads to the leader for about 10 seconds, or have the client send the version it wrote and read only from a replica that has applied it.
- Order status timeline: monotonic reads. Pin each user to one replica by hashing the user id so status never goes backwards.
- Restaurant ratings, "ordered 2,300 times today", rider GPS points: eventual. Read replicas, caches, Cassandra at ONE; a few seconds of staleness harms nobody.

The point to make out loud: different data in the same app needs different models, and the strong ones cost latency and availability, so use them only where money or exclusivity is at stake.

**Follow-ups:**
- Why not make everything linearizable? (Every read goes to a leader or a majority: more latency, less read scaling, and refusals during partitions.)
- How do you detect replication lag hurting users? (Export replica lag in seconds and alert; Postgres exposes it in `pg_stat_replication`.)

### Q: Why does R + W > N guarantee a read sees the latest write? Pick N, W and R for a store that must survive one node failure.
**Mode:** no-ai

The last successful write sits on W replicas. A read asks R replicas. If R + W > N, the two groups cannot fit into N replicas without sharing at least one, and that shared replica holds the newest version. The read keeps the highest version it sees, so it returns the latest write.

To survive one failure on both paths with strong reads: N = 3, W = 2, R = 2. Writes need 2 of 3 (1 may be down), reads need 2 of 3 (1 may be down), and 2 + 2 = 4 > 3. With N = 5, W = 3, R = 3 you survive 2 failures each way. Latency is set by the W-th fastest reply, so one slow node does not slow every request.

**Follow-ups:**
- What breaks the guarantee in practice? (Sloppy quorums: writes land on stand-in nodes during failures; concurrent writes to the same key that need conflict resolution; and a write that failed after reaching some replicas, which a later read may or may not see.)
- What is read repair? (A read that sees an old version on one replica writes the newest version back to it.)
- And for replicas nobody reads? (Hinted handoff for short outages, anti-entropy repair with Merkle trees for the rest.)

### Q: Users report the order page sometimes shows "Delivered" and then "On the way" again a second later. What is happening and how do you fix it?
**Mode:** no-ai

Reads are load balanced across Postgres read replicas with different replication lag. The first request hit a replica that had applied the "Delivered" update; the refresh hit a replica that was 2 seconds behind. Each read is "eventually consistent", but together they break **monotonic reads**.

Fixes, cheapest first:
1. Pin each user to one replica (hash the user id), so their reads never jump to a replica that is further behind.
2. Have the client remember the highest status version it has seen and send it; the server reads from a replica at or past that version, or from the leader.
3. For the order page only, read from the leader; it is a small share of traffic.

Then add a metric for replica lag and alert on it, because lag spikes (a big batch job, vacuum) are the usual cause.

**Follow-ups:**
- Would read-your-writes fix this? (No: the user did not write the status; the restaurant and rider did. You need monotonic reads.)
- What if the pinned replica dies? (Fail over to another replica that has at least the version the client last saw.)

### Q: An AI assistant wrote this quorum read for TiffinBox's wallet service and says it is "strongly consistent". Review it.
**Mode:** ai-pair

```python
N, W, R = 3, 2, 1          # "W + R = N, so reads overlap writes"

def write(key, value, replicas):
    ts = time.time()                       # version = wall clock
    acks = 0
    for rep in replicas:
        try:
            rep.put(key, (ts, value)); acks += 1
        except Timeout:
            pass
    return "ok"                            # always reports success

def read(key, replicas):
    for rep in replicas[:R]:
        try:
            return rep.get(key)[1]         # first answer wins
        except Timeout:
            continue
```

Flaws I would name:
1. W + R = 3 is not greater than N = 3. The groups can miss each other, so reads can be stale. Fix: W = 2, R = 2.
2. `write` returns "ok" even with 0 acks. Fix: count acks and raise Unavailable (so the caller retries with an idempotency key) when acks < W.
3. Versions come from `time.time()` on each app server. Clock skew between servers lets an older write carry a bigger timestamp and win. Fix: for money, do not use a leaderless store at all; use a single leader (Postgres) or consensus, where the leader assigns versions in order.
4. `read` returns the first answer instead of the highest version among R answers, and silently asks fewer than R replicas on timeouts. Fix: collect R answers, take the max version, raise Unavailable if fewer than R answered.
5. No read repair, so stale replicas stay stale.

How I would verify: the test from the lab. Run thousands of rounds with random sets of reachable replicas, track the last write that returned "ok", and assert every successful read returns it. With the original code that test fails in the first few hundred rounds; with the fixes it passes for every (N, W, R) where W + R > N. I would add one test that injects 2 seconds of clock skew to show why wall-clock versions are unsafe.

**Follow-ups:**
- Why is a leaderless quorum store still a poor fit for wallets? (Concurrent spends of the same balance need a read-check-write that is atomic; quorums give fresh reads but not compare-and-set. Use a leader with row locks or a conditional update.)
- What would you use for rider GPS points instead? (Eventual consistency with last-write-wins is fine: a newer point replacing an older one is exactly what you want.)
