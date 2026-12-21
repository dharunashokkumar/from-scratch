### Q: TiffinBox's Postgres primary is at 85% CPU at dinner. Walk me through how you scale it.
**Mode:** no-ai

First I find out what the load is, because reads, connections and writes have different fixes. Say the numbers are 20,000 reads/s, 1,500 writes/s, 2 TB, 700 client connections.
1. **Reads**: put menus and restaurant pages in Redis (cache-aside, lesson 06), which removes most menu reads. Move the remaining read-only queries (order history, reviews) to 2 async read replicas. Ravi's own profile and the order he just placed are read with read-your-writes routing (leader for 5 s after a write, or until the replica reaches his write's LSN). Alert when replica lag passes 2 s.
2. **Connections**: PgBouncer in transaction mode, so 700 mostly idle client connections share about 40 real ones.
3. **Primary**: look at the top queries in `pg_stat_statements` and fix missing indexes; then a bigger instance (8 -> 32 vCPUs) if writes still dominate.
4. **Availability**: a synchronous standby in another zone with automatic failover (Patroni or RDS Multi-AZ), so a failover loses no orders.
5. **Sharding** only when one primary cannot take the writes even on the largest sensible machine: shard orders by `user_id` with a consistent-hash ring or many logical shards.

**Follow-ups:**
- Why not shard right away? (It makes every cross-user query, transaction, migration and backup harder; replicas, caching and a bigger box are cheaper and usually buy years.)
- What would you monitor? (Replica lag, connections in use, CPU, write IOPS, slow queries, and lock waits.)

### Q: Explain asynchronous vs synchronous replication and how each behaves on failover.
**Mode:** no-ai

Async: the leader confirms the commit as soon as its own WAL has it and ships the change afterwards. Writes are fast, but if the leader dies, the replica may miss the last few writes, and they are lost after promotion (RPO > 0). Sync: the leader waits until at least one standby has the change before confirming. No committed write is lost on failover (RPO 0), but every write pays the round trip to the standby (sub-millisecond in one zone, 20-30 ms from Bengaluru to Mumbai), and if the only sync standby is down, writes stop unless you fall back to async. Typical design: one sync standby in another zone for failover, plus async replicas for read scaling.

**Follow-ups:**
- What is semi-sync? (MySQL's mode: wait until a replica has received the change, not necessarily applied it.)
- How long does a managed failover take? (AWS says RDS Multi-AZ failovers typically take 60-120 s; plan retries in the app for that window.)

### Q: How would you shard TiffinBox's orders, and what problems do you expect?
**Mode:** no-ai

Shard key `user_id`: "my orders" and placing an order touch one shard, and writes spread over 2 million users. Routing: a consistent-hash ring with 100+ virtual nodes per shard, or 1,024 logical shards mapped to 8 physical databases, so growth means moving whole logical shards.
Problems and answers:
1. **Restaurant dashboards** ("today's orders for restaurant 7") would hit every shard. Keep a second copy of orders keyed by `restaurant_id`, filled from CDC, or serve it from an analytics store.
2. **Hot keys**: a huge chain or a viral IPL promotion. With `user_id` this is rare; for counters split keys into buckets.
3. **Cross-shard transactions**: wallet transfers between users on different shards use a saga with compensation, or a separate ledger service.
4. **Global ids**: Snowflake-style 64-bit ids or UUIDv7 instead of per-shard sequences.
5. **Resharding**: snapshot, stream changes, verify, switch reads, brief write pause, switch writes.

**Follow-ups:**
- Range sharding on `created_at`? (Every new order hits the newest shard: a permanent hot shard; fine only for cold archives.)
- How many keys move when you add a shard? (About 1/N with consistent hashing; about N/(N+1) with mod N, so 80% going from 4 to 5.)

### Q: A replica-backed feature shows users stale data now and then, but only at dinner time. How do you investigate?
**Mode:** no-ai

Dinner is the write peak, so the first suspect is replication lag growing under load.
1. Confirm: compare `pg_stat_replication` replay lag on the leader (or `now() - pg_last_xact_replay_timestamp()` on the replica) across the day; correlate with the stale-read reports.
2. Find why the replica falls behind: write burst larger than its replay speed, slow disk on the replica (check I/O wait), or long queries on the replica delaying replay (`max_standby_streaming_delay` behaviour and query conflicts).
3. Mitigate now: route users' own data to the leader after writes (read-your-writes window), and take a replica out of the read pool when its lag passes a threshold.
4. Fix: faster replica storage, move heavy analytics queries to a separate replica, batch or reduce writes, and alert on lag.

**Follow-ups:**
- Why not send all reads to the leader at dinner? (That is the load the replicas exist to absorb; do it only for the users who just wrote.)
- How do you test the fix? (Replay dinner traffic in staging, inject lag, and check that a user who writes then reads always sees the new value.)

### Q: An AI assistant wrote this shard router for TiffinBox. Review it.
**Mode:** ai-pair

```python
SHARDS = ["db1", "db2", "db3", "db4"]

def shard_for(user_id):
    return SHARDS[hash(user_id) % len(SHARDS)]

def get_orders(user_id, since):
    if since:                                   # recent orders
        return query_all_shards("SELECT * FROM orders WHERE created_at > %s", since)
    return query(shard_for(user_id), "SELECT * FROM orders WHERE user_id = %s", user_id)

def add_shard(name):
    SHARDS.append(name)                         # scale out
```

Problems I would point out:
1. `hash()` on a string user id is randomised per Python process, so each server and each restart routes the same user to a different shard. Fix: a stable hash (MD5 or CRC32 of the key bytes).
2. `% len(SHARDS)` with `add_shard` appending a node changes the mapping for about 80% of users instantly, with no data moved: their orders "disappear". Fix: a consistent-hash ring or logical shards plus a planned data move (snapshot, CDC, verify, switch).
3. The `since` branch forgets the user: it scatters to every shard and returns every user's recent orders, a data leak and a slow query. Fix: `WHERE user_id = %s AND created_at > %s` on the user's shard.
4. `SELECT *` and no `LIMIT` on a growing table. Fix: select needed columns, paginate.
5. Reads go to the shard leader with no replica use or read-your-writes logic; fine to start, but note it.
6. `SHARDS` is a module-level list mutated at runtime: different servers will disagree. Fix: shard map in config or a directory service, versioned.
How I would verify: a test that computes `shard_for` in two processes with different `PYTHONHASHSEED` values and asserts equal results (the lab's step 1 does this), a test that adding a shard moves about 1/N of 10,000 sample keys and only to the new shard, and a test that `get_orders(user, since)` never returns another user's rows.

**Follow-ups:**
- How would you roll out the fix without losing data? (Compute the new mapping, copy moving users' rows, dual-read old and new location during the switch, then cut over.)
- What metrics prove the shards are balanced? (Rows, write QPS and CPU per shard; alert when one shard exceeds the average by a set margin.)
