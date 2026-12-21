---
id: sd-databases-at-scale
title: "Databases at scale: replication and sharding"
track: system-design
level: 1
minutes: 55
prerequisites: [sd-caching, sd-scaling, dbms-backup-replication, dbms-transactions-acid]
skills: [leader-follower-replication, replication-lag, read-your-writes, failover, split-brain, partitioning, sharding, shard-key, consistent-hashing, resharding, connection-pooling]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
App servers scale by adding copies; the database does not, because it holds
the data that every copy needs. Sooner or later every design round lands on
"your database is the bottleneck, now what?" The good answer goes in order:
replicas for reads, a pooler for connections, and only then sharding for
writes, with a shard key you can defend, a plan for hot shards, and a story
for moving data. The weak answer says "shard it" with no key and no idea what
happens to a query that touches every shard. This lesson covers replication,
lag, failover, partitioning, sharding, consistent hashing, resharding and
connection pooling. In the lab you build a stable shard function and a
consistent-hash ring, measure how much data each one moves, and route reads
so users always see their own writes.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi keeps every customer's tiffin account in **one
big register (khata) at the main shop**. Only the main shop's clerk writes new
entries. Every few minutes a **runner carries photocopies of the new pages to
the branch counters**, so customers can read their balance at any branch. A
branch copy can be **a few pages behind**. If the main shop burns down, Ravi
**promotes the best branch copy** to be the new register, and whatever the
runner had not yet carried is gone. Years later the register is too heavy for
one shelf, so Ravi **splits it into several books**: by the first letter of
the name, by a number from a fixed formula, or by a **card index** that says
which book holds which customer. The "S" book gets thick fast (Suresh, Senthil,
Sanjay, Sneha...), so the letter split was a bad idea. Finally, so that 500
delivery boys do not all phone the clerk at once, a **receptionist with a few
phone lines** takes the calls and passes them on.

- main shop register = **leader / primary** (the only place writes happen)
- branch copies = **followers / replicas** (serve reads)
- runner carrying pages = **replication** (the leader ships its write-ahead log, WAL)
- branch a few pages behind = **replication lag**
- clerk says "done" before the runner leaves = **asynchronous replication** (fast, can lose the last writes)
- clerk waits until a branch confirms = **synchronous replication** (slower, no loss)
- promoting a branch copy = **failover**
- two shops both acting as the main register = **split brain**
- splitting the register into books = **sharding** (each book is a **shard** on its own server)
- what decides the book (name, formula, card index) = **shard key** and **range / hash / directory** sharding
- the thick "S" book = **hot shard**
- receptionist with a few lines = **connection pooler** (PgBouncer)

Ways to split data:

```
strategy        how a row finds its shard               good                               catch
--------------  --------------------------------------  ---------------------------------  --------------------------------------
range           key ranges: users A-F -> s1, G-M -> s2  range scans stay on one shard      hot spots (new ids, time, popular letters)
hash (mod N)    hash(key) % N                           even spread                        change N and ~all keys move
consistent hash hash ring with virtual nodes            even spread, adding a node moves   more code; range scans hit every shard
                                                        only ~1/N of keys
directory       lookup table: key -> shard              move any key anywhere, any time    the table is one more critical service
geo / tenant    by city or by customer                  data stays near users, isolation   uneven sizes (Bengaluru vs Mysuru)

replication     write says "done" when ...              lose data on leader crash?         write latency
--------------  --------------------------------------  ---------------------------------  --------------------------------------
async           the leader has it                       yes, the last unshipped writes     lowest
semi-sync       at least one replica received it        rarely                              + one network round trip
sync            the replica has it durably              no                                 + round trip; stalls if replica dies
```

🎬 **What the system does, step by step.** Part 1: Ravi changes his delivery
address. One leader, one async replica. LSN = log sequence number, the
position in the write-ahead log.

```
time    event                                         leader                       replica                     Ravi sees
------  --------------------------------------------  ---------------------------  --------------------------  ----------------------
0.000   UPDATE address = 'Koramangala' (leader)       LSN 101, Koramangala         LSN 100, Indiranagar        -
0.005   leader commits, replies "saved" (async)       LSN 101                      LSN 100 (lag: 1 record)     "Address saved"
0.200   page reloads: GET -> replica                  LSN 101                      LSN 100                     Indiranagar (STALE)
0.800   replica applies LSN 101                       LSN 101                      LSN 101, Koramangala        -
1.000   GET -> replica                                LSN 101                      LSN 101                     Koramangala

same writes, WITH read-your-writes routing (window 5 s)
0.200   GET: Ravi wrote 0.2 s ago < 5 s -> leader     LSN 101                      LSN 100                     Koramangala
6.000   GET: wrote 6 s ago -> replica                 LSN 101                      LSN 101                     Koramangala

failover with async replication
10.000  Anu saves a note: LSN 105 on leader           LSN 105                      LSN 104 (lag: 1 record)     -
10.100  leader's machine dies                         (dead)                       LSN 104                     errors on write
40.000  monitor promotes replica to leader            (dead)                       LEADER, LSN 104             writes work again
        LSN 105 (Anu's note) was never shipped: it is lost
45.000  old leader reboots, still thinks it leads     LSN 105, "leader"            LEADER, LSN 104             SPLIT BRAIN risk
45.001  fencing: old leader is shut off / demoted     (fenced, rejoins as replica) LEADER                      one leader again, stable
```

Part 2: a consistent-hash ring. Positions run 0-99 here (a real ring with MD5
has 2^128 positions). Each node has 2 virtual nodes. A key goes to the first point at or after
its hash, wrapping past 99 to the start.

```
ring with 3 nodes: 12 db1 | 30 db2 | 44 db3 | 58 db1 | 81 db2 | 95 db3

key           hash  walk clockwise          owner     mod 3 (hash % 3)
------------  ----  ----------------------  --------  ----------------
user:ravi       20  20 -> 30                db2       2
user:divya      33  33 -> 44                db3       0
user:meena      40  40 -> 44                db3       1
user:anu        50  50 -> 58                db1       2
user:arjun      70  70 -> 81                db2       1
user:kumar      97  97 -> past 99 -> 12     db1       1

add db4 with points 35 and 75:
ring: 12 db1 | 30 db2 | 35 db4 | 44 db3 | 58 db1 | 75 db4 | 81 db2 | 95 db3

key           hash  new owner   moved?          mod 4 (hash % 4)   moved?
------------  ----  ----------  --------------  -----------------  ------
user:ravi       20  db2         no              0                  yes
user:divya      33  db4         yes, to db4     1                  yes
user:meena      40  db3         no              0                  yes
user:anu        50  db1         no              2                  no
user:arjun      70  db4         yes, to db4     2                  yes
user:kumar      97  db1         no              1                  no
total                           2 of 6 moved                       4 of 6 moved
```

What if TiffinBox shards with Python's built-in `hash(user_id) % 4`? Python
randomises string hashes per process, so each app server (and each restart)
sends Ravi to a different shard, and his orders seem to vanish and reappear.

## Learn

### 1. When one database is not enough

TiffinBox today (estimates that build on lessons 02 and 04): on a Diwali-sale
night the API takes 6,000 rps. Without a cache that is about 8,000 database
reads/s and about 600 writes/s (orders, payments, order-status changes), on
500 GB of data. One well-sized Postgres primary with a cache and a couple of
replicas handles this. Ravi's plan is to cover all of India, about 20x:
160,000 reads/s before caching, 12,000 writes/s and 10 TB. That is where one
primary starts to struggle.

Three different limits appear, and each has its own fix:

| Limit | Symptom | First fix |
|---|---|---|
| Too many reads | CPU high, mostly SELECTs | cache, then read replicas |
| Too many connections | "too many clients", memory used by connection processes | connection pooler |
| Too many writes or too much data | primary CPU or disk I/O maxed on writes; one machine's disk too small | bigger machine, then sharding |

### 2. Replication: leader and followers

1. The app sends every write to the **leader**.
2. The leader writes the change to its **write-ahead log (WAL)** and applies it.
3. Each **follower** (replica) streams the WAL and replays it in the same
   order, so it becomes an exact copy, a little later.
4. The app sends reads that can be slightly old to followers.

Postgres streaming replication is asynchronous by default. In one region,
lag is usually well under a second (an estimate; it depends on load), but a
burst of writes, a slow replica disk or a long query on the replica can push
it to seconds or minutes. Always monitor it (`pg_stat_replication` on the
leader shows how far each replica is behind).

With **synchronous** replication (`synchronous_standby_names` in Postgres) the
leader waits for a replica before confirming each commit. Inside one zone
that adds well under a millisecond; to a replica in Mumbai from Bengaluru it
adds about 20-30 ms (one round trip) to every write. If the only sync replica
dies, writes stop. A common setup: one sync replica in another zone (no data
loss on failover) plus async replicas for reads.

### 3. Seeing your own writes

Replicas make a classic bug: Ravi saves his address, the page reloads from a
replica, and he sees the old one. Fixes, simplest first:
1. **Read-your-writes window**: for N seconds after a user writes, send that
   user's reads to the leader (the lab builds this). Choose N above your
   normal lag and widen it when lag is high.
2. **Read the leader for the user's own data** (profile, own orders); use
   replicas for everything else (menus, public reviews).
3. **Track the position**: remember the LSN of the user's last write and read
   from a replica only once it has replayed that LSN.
4. **Monotonic reads**: keep a user on the same replica, so their view never
   goes backwards in time when two replicas have different lag.

### 4. Failover and split brain

Failover steps when the leader dies:
1. Detect: health checks fail for, say, 3 x 10 s.
2. Pick the replica with the newest data (highest replayed LSN).
3. Promote it; it starts accepting writes.
4. Point the app to it (DNS update, a virtual IP, or a proxy).
5. **Fence** the old leader so it can never accept writes again (cut its power
   or network, revoke its lock), then rebuild it as a replica.

With async replication, writes the leader confirmed but never shipped are
lost (Anu's note in the trace). That window is your **RPO** (recovery point
objective). AWS says an RDS Multi-AZ failover typically takes 60-120 seconds;
the standby there is synchronous, so no committed data is lost.

**Split brain** is two leaders at once, both taking writes that conflict (two
different addresses, two orders using the same stock). It happens when the
old leader was only cut off from the monitor, not dead. Prevent it with a
**quorum** (Patroni uses etcd or Consul: only the node holding the leader key
may accept writes) and **fencing**.

### 5. Partitioning vs sharding

- **Partitioning**: split a big table into pieces **inside one database**.
  Postgres declarative partitioning can split `orders` by month. Old months
  can be dropped in one cheap step, and queries for one month read one piece.
  It does not add CPU or disk: still one server.
- **Sharding**: put the pieces on **different database servers**. Each shard
  holds part of the rows and takes part of the writes. This is the only way to
  scale writes beyond one machine, and it costs a lot of complexity.

### 6. Sharding strategies

1. **Range**: `user_id 1-1,000,000 -> shard 1`, the next million -> shard 2.
   Range queries stay on one shard. But new users all land on the newest
   shard, and sharding by time sends today's writes to one shard.
2. **Hash (mod N)**: `shard = hash(user_id) % N`. Even spread. When N goes from
   4 to 5, a key stays only if `h % 4 == h % 5`, true for 4 of every 20 values,
   so 80% of the rows must move.
3. **Consistent hashing**: section 8. Adding a fifth node moves about 1/5.
4. **Directory**: a lookup table `user_id -> shard`. Any key can move alone
   (handy for moving one huge restaurant chain). The directory must be fast,
   cached and highly available, because every query needs it.

### 7. Choosing a shard key

A good shard key:
1. **Spreads writes evenly** (many distinct values, no single value with a
   big share of traffic).
2. **Keeps a request on one shard**: the common queries include the key.
3. **Never changes** for a row (changing it means moving the row).

TiffinBox's `orders` table, three candidates:

| Shard key | "My orders" (user) | "Today's orders" (restaurant dashboard) | Hot spot risk |
|---|---|---|---|
| `user_id` | one shard | every shard (scatter-gather) | low: no user orders 10% of all food |
| `restaurant_id` | every shard | one shard | high: one chain or a viral restaurant |
| `created_at` | every shard | every shard | very high: all of today's writes on one shard |

Pick `user_id`, and serve the restaurant dashboard from a second copy of
orders keyed by restaurant, filled from the change stream (CDC) or kept in a
search or analytics store.

**Hot shards** still happen. A celebrity's account, or during the IPL final
one `match_id` in a fantasy-cricket app takes millions of writes in minutes,
all on one shard. Fixes: split the hot key into sub-keys
(`match:123:bucket0` to `bucket15`, summed when read), write counts to a
queue and aggregate, or give that key its own shard via the directory.

### 8. Consistent hashing with virtual nodes

1. Map the hash space onto a circle.
2. Each node places points on the circle: hash of `"db1#0"`, `"db1#1"` ...
   These are **virtual nodes** (vnodes).
3. A key belongs to the first point at or after its hash, wrapping around.
4. Adding a node adds its points. Only keys between each new point and the
   point before it move, and they all move **to the new node**: about 1/N of
   the keys.
5. Removing a node hands its keys to the next points, spread over all the
   remaining nodes.

Why vnodes: with one point per node, the gaps between points are random, and
one node may own 40% of the circle. With 100 points per node the shares even
out (in the lab, 4 nodes end up with roughly 2,200 to 3,000 of 10,000 keys
each), and you can give a bigger machine more points. Cassandra and DynamoDB's
ancestor, Amazon Dynamo, work this way; the same ring is used to shard caches.

### 9. Resharding: moving data while live

Going from 4 to 5 shards with 2 TB each means copying about 1.6 TB if you use
the ring (a fifth of 8 TB) and about 6.4 TB with mod N. The usual live move:
1. Create the new shard.
2. Copy a snapshot of the rows that will move.
3. Stream changes made since the snapshot (logical replication / CDC) until
   the copy is caught up.
4. Verify: row counts and checksums per key range.
5. Switch reads to the new shard for those keys.
6. Pause writes for those keys for a second or two, let the last changes
   arrive, switch writes.
7. Delete the moved rows from the old shard after a safety period.

Tools such as Vitess (MySQL) and Citus (Postgres) automate much of this.
Many teams avoid frequent resharding by starting with many **logical shards**
(for example 1,024) placed on a few physical servers, and later moving whole
logical shards to new servers.

### 10. Cross-shard queries and transactions

- **Scatter-gather**: a query without the shard key goes to every shard and
  the app merges the results. Its latency is the slowest shard's latency, and
  with 32 shards one slow shard is very likely. Avoid it on hot paths.
- **Cross-shard transactions**: moving wallet money from Ravi (shard 2) to Anu
  (shard 5) can no longer be one local transaction. Options: two-phase commit
  (slow, blocks if the coordinator dies), or a **saga**: a chain of local
  transactions with compensating steps (debit Ravi, credit Anu, and if the
  credit fails, refund Ravi). Better: pick a shard key so that most
  transactions stay inside one shard.
- **Global unique ids**: per-shard auto-increment collides, so use ids that
  carry the shard (Snowflake-style 64-bit ids, or UUIDv7).

### 11. Connection pooling

Every Postgres connection is a separate server process using memory, and the
default `max_connections` is 100. TiffinBox's 18 API servers x 4 workers x a
pool of 10 = 720 connections, most of them idle. **PgBouncer** sits in
between: the apps open 720 cheap connections to PgBouncer, and in
**transaction pooling** mode it lends each one a real server connection only
for the length of a transaction, so about 20-50 real connections (PgBouncer's
`default_pool_size` default is 20 per database and user) serve them all. Catch:
session features (session-level `SET`, advisory locks, some prepared-statement
setups) do not work across transactions in that mode.

### 12. How to talk about databases at scale in a design round

1. Give the **read/write ratio and sizes** first: "160,000 reads/s before
   the cache, 12,000 writes/s, 10 TB."
2. **Reads**: cache, then replicas, with **read-your-writes** routing and lag
   monitoring.
3. **Connections**: PgBouncer in transaction mode.
4. **Failover**: one synchronous standby in another zone, automatic
   promotion with fencing, RPO 0 for orders.
5. **Writes**: vertical first; shard only when one primary is not enough. Name
   the **shard key** and the query it keeps on one shard, the **hot-key** plan,
   and **consistent hashing or logical shards** for growth.
6. Say what gets harder: scatter-gather queries, cross-shard transactions
   (sagas), global ids.

## Do it
Open the lab: you write a shard function with a stable hash (and prove it is
stable across processes), build a consistent-hash ring with virtual nodes,
measure how many keys move from 4 to 5 shards in both schemes, and write the
read-your-writes router that fixes Ravi's old-address bug.

## Check yourself
Take the quiz: async vs sync replication, read-your-writes, split brain, shard
key choice, keys moved by mod N vs a ring, and PgBouncer.

## Interview angle
Interviewers score the order of your moves (cache, replicas, pooler, bigger
box, then shards), whether you name a shard key with the queries it serves,
and whether you know the costs: replication lag, data loss on async failover,
hot shards, scatter-gather, cross-shard transactions and live resharding.
Numbers win: "adding a fifth shard moves 20% of the data with a ring and 80%
with mod N."
