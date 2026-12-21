---
id: sd-consistency-cap
title: Consistency, CAP and quorums
track: system-design
level: 1
minutes: 55
prerequisites: [sd-databases-at-scale, sd-caching, dbms-backup-replication]
skills: [cap-theorem, pacelc, consistency-models, quorum-reads-writes, read-repair, hinted-handoff, conflict-resolution, replication-lag]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
The moment you keep more than one copy of data (a replica for failover, a
read replica for load, a second region for disaster recovery), the copies can
disagree. Ravi pays 120 rupees from his TiffinBox wallet, the write lands on
one copy, and the wallet page reads another copy that still says 500. Is that
a bug or the design? Interviewers ask this in every round that has a database
with replicas: "What consistency does this data need?", "What happens during a
network partition?", "Why R + W > N?". Most candidates recite "CAP: pick 2 of
3", which is wrong, and lose points. This lesson gives you the correct
statement of CAP, the trade-off that matters on normal days (PACELC), the
consistency models by name, quorum arithmetic you can do on a whiteboard, and
how real systems (Postgres, Cassandra, DynamoDB, etcd) make these choices. In
the lab you build a quorum store and watch stale reads appear and disappear as
you change W and R.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** TiffinBox has three branch kitchens: Jayanagar,
Indiranagar and Whitefield. Each branch keeps its **own notebook** with the
price list. When Ravi changes a price, he phones the branches, and each one
writes the new price in its notebook with a **change number** next to it
(change 1, change 2, ...). The house rules are: a price change **counts as done
when 2 of the 3 branches** have written it. When a customer asks "what does a
masala dosa cost?", the person answering **phones 2 branches and trusts the
entry with the bigger change number**. If one of those two notebooks is behind,
they tell that branch the newer entry so it can fix its notebook. One day the
**phone line to Whitefield is cut**. A customer walks into Whitefield. The
Whitefield staff must choose: **refuse to answer** ("sorry, call back later")
or **answer from their own notebook**, which might be old.

- branch notebook = a **replica** (one full copy of the data on one machine)
- change number = the **version** (bigger number = newer value)
- 3 branches = **N**, the number of copies of each key
- "2 branches must write it" = **W**, the write quorum (how many copies must confirm a write)
- "phone 2 branches before answering" = **R**, the read quorum (how many copies a read asks)
- trust the bigger change number = **newest version wins** when copies disagree
- fixing a branch that was behind = **read repair** (a read writes the newest value back)
- a neighbour keeps a note for a branch that was closed = **hinted handoff** (deliver missed writes later)
- the cut phone line = a **network partition** (machines are alive but cannot reach each other)
- refuse to answer = choose **consistency** (CP: correct or nothing)
- answer from your own notebook = choose **availability** (AP: always answer, maybe old)

Consistency models, strongest first:

```
model              plain meaning                                      what it costs
-----------------  -------------------------------------------------  ---------------------------------------------
linearizable       behaves like ONE copy: once a write is done,       every op waits for a leader or a majority;
(strong)           every later read, anywhere, sees it                slow across regions, refuses during a partition
read-your-writes   YOU always see your own changes; others may lag    send your reads to the leader for a while, or
                                                                      remember the version you wrote
monotonic reads    you never see time go backwards (380, then 500)    keep each user on the same replica
causal             if B happened because of A, nobody sees B           track which version each write depends on
                   without A (a reply never shows before its post)
eventual           if writes stop, all copies agree "after a while"   cheapest and fastest; reads can be stale

quorum settings for N = 3          (strong = every read overlaps the last write)
-----------------  -------------------------------------------------  ---------------------------------------------
W=1 R=1            not strong (1 + 1 = 2, not > 3)                    writes and reads survive 2 replicas down
W=2 R=2            strong (2 + 2 = 4 > 3)                             writes and reads survive 1 replica down
W=3 R=1            strong (3 + 1 = 4 > 3)                             reads survive 2 down, writes survive 0 down
W=1 R=3            strong (1 + 3 = 4 > 3)                             writes survive 2 down, reads survive 0 down
```

🎬 **What the system does, step by step.** TiffinBox stores Ravi's wallet
balance under the key `wallet:ravi`. N=3, W=2, R=2. Each replica holds
`(version, value)`. A write goes to the first W reachable replicas, a read asks
the first R reachable ones (lowest numbers first, like the lab).

```
event                                          replica 0      replica 1      replica 2      result
---------------------------------------------  -------------  -------------  -------------  -------------------------------------
t1  write 500 (wallet top-up), up = {0,1,2}    (1, 500)       (1, 500)       -              ok: version 1 on replicas 0 and 1
t2  network cut: replica 0 unreachable         (1, 500)       (1, 500)       -              nothing written, nothing read
t3  write 380 (paid 120), up = {1,2}           (1, 500)       (2, 380)       (2, 380)       ok: 2 replicas confirmed = W
t4  read, up = {1,2}                           (1, 500)       (2, 380)       (2, 380)       asks 1 and 2, both v2 -> 380
t5  cut repaired; read, up = {0,1,2}           (2, 380)       (2, 380)       (2, 380)       asks 0 (v1) and 1 (v2): newest wins
                                                                                            -> 380; read repair fixes replica 0
t6  replicas 1 and 2 crash; write 300, up={0}  (2, 380)       down           down           Unavailable: need 2, only 1 up;
                                                                                            nothing changed (the CP choice)
t7  read, up = {0}                             (2, 380)       down           down           Unavailable: need 2, only 1 up
t8  replica 1 back; read, up = {0,1}           (2, 380)       (2, 380)       down           asks 0 and 1 -> 380, all good

writes: 3 tried, 2 ok, 1 refused    reads: 4 tried, 3 ok (all 380, never stale), 1 refused
```

What if Kumar sets W=1 and R=1 "to make the wallet faster"? At t3 the write of
380 reaches only replica 1, a read that can reach only replica 0 still answers
500, and Ravi can spend the same 120 rupees twice.

## Learn

### 1. Why copies disagree at all

A **replica** is a copy of the data on another machine. Copies exist for three
reasons: survive a machine dying, spread read load, and sit closer to users.
The leader-follower setup from the databases lesson ships every change from the
leader to the followers. That shipping takes time:

1. Same data centre: the network round trip is about 0.5 ms, so a follower is
   usually a few milliseconds behind.
2. Bengaluru to Mumbai: about 20-30 ms round trip.
3. Bengaluru to a US region: about 200-250 ms round trip.
4. A busy follower replaying a big batch can be seconds or minutes behind.

That delay is **replication lag**. During it, a read from the follower returns
the old value. Everything in this lesson is about one question: how much of
that are you willing to show users, and what do you pay to show less?

### 2. CAP, stated correctly

CAP (Eric Brewer's conjecture in 2000, proved by Seth Gilbert and Nancy Lynch
in 2002) uses three words with precise meanings:

- **C, consistency** = linearizability: the system behaves as if there were one
  copy. A read returns the latest completed write.
- **A, availability** = every request that reaches a working node gets a real
  answer (not an error, not a timeout).
- **P, partition tolerance** = the system keeps running when the network drops
  messages between nodes.

The theorem: **when a network partition happens, a system must give up either
C or A.** It is not "pick any 2 of 3". You cannot pick "no partitions": cables
get cut, switches fail, a cloud zone loses its link. So P is forced on you, and
the real choice is only made **during** a partition.

Walkthrough. TiffinBox runs its order database in Bengaluru with a copy in
Mumbai. The link between them goes down for 4 minutes. A user in Mumbai places
an order.

1. **Choose C (CP).** Mumbai cannot confirm with Bengaluru, so it returns an
   error: "try again". No wrong data, but Mumbai users cannot order.
2. **Choose A (AP).** Mumbai accepts the order locally. Users are happy, but if
   Bengaluru also changed the same data, the two sides now disagree and must be
   merged when the link returns.

When there is no partition, a well-built system gives both C and A. CAP says
nothing about normal days, which is why we need PACELC.

### 3. PACELC: the trade-off you pay every day

Daniel Abadi (2012) extended CAP: **if Partition, choose A or C; Else, choose
Latency or Consistency.** Even with a healthy network, strong consistency costs
waiting.

Worked example. TiffinBox's Postgres leader is in Bengaluru with a synchronous
replica in Mumbai. Every commit waits for Mumbai to confirm: about 25 ms extra
per write. With asynchronous replication the commit returns after the local
disk write (about 1-2 ms on an SSD, an estimate), but a leader crash can lose
the last few hundred milliseconds of writes.

| System (default setup) | During a partition | Normal days | Label |
|---|---|---|---|
| Postgres, async replica | writes only on the leader side; replica reads may be stale | fast commits, stale replica reads | PC for writes, EL for replica reads |
| Postgres, sync replica | leader waits (writes stall) if the sync replica is gone | +1 round trip per commit | PC/EC |
| Cassandra at ONE | answers from any live replica | fastest, may be stale | PA/EL |
| DynamoDB default reads | answers | eventually consistent reads | PA/EL |
| etcd, ZooKeeper, Spanner | minority side refuses | majority round trip per write | PC/EC |

### 4. The consistency models, with TiffinBox examples

1. **Linearizable (strong).** One copy in effect. Needed for "only one rider
   can take order 9137" and wallet balances. Achieved with a single leader
   (reads from the leader) or a consensus group (Raft, Paxos).
2. **Read-your-writes.** Ravi edits his delivery address and must see the new
   one at once; other users do not care. Achieved by reading from the leader for
   a few seconds after a user writes, or by sending "I wrote version 42" and only
   reading from a replica that has reached 42.
3. **Monotonic reads.** The order status must never go "delivered" then back
   to "on the way". Achieved by pinning each user to one replica (hash the user
   id).
4. **Causal.** A restaurant's reply to a review must never show without the
   review. Achieved by tracking which version each write depends on.
5. **Eventual.** Restaurant rating averages, "2,300 people ordered this
   today". If it is a few seconds old, nobody is harmed.

### 5. Quorums: N, W, R and why R + W > N works

In a leaderless store (Dynamo, Cassandra, Riak) every key lives on **N**
replicas. A write is successful once **W** of them confirm. A read asks **R**
of them and takes the highest version.

Why **R + W > N** guarantees a read sees the latest write:

1. The last successful write is on at least W replicas.
2. A read asks R replicas.
3. If R + W > N, the two groups cannot be disjoint: there are only N
   replicas, and W + R of them would need more than N seats. So at least one
   replica is in both groups.
4. That replica holds the newest version, and the read takes the highest
   version it sees. Done.

Worked example, N = 5:

| W | R | W + R > 5? | Writes survive | Reads survive | Use |
|---|---|---|---|---|---|
| 3 | 3 | 6, yes | 2 down | 2 down | balanced default |
| 5 | 1 | 6, yes | 0 down | 4 down | read-heavy, rare writes |
| 1 | 5 | 6, yes | 4 down | 0 down | write-heavy logs (rare) |
| 2 | 2 | 4, no | 3 down | 3 down | fast, may be stale |

Writes survive N - W failures, reads survive N - R. The common choice in the
Dynamo paper is N=3, R=2, W=2: strong-ish reads and one failure tolerated on
both paths.

Latency note: a quorum operation waits for the W-th (or R-th) fastest reply,
not the slowest. With replicas answering in 2, 3 and 40 ms, W=2 returns after
3 ms. Quorums hide one slow machine.

Two catches an interviewer may probe. A **sloppy quorum** (Dynamo, Cassandra
hints) lets a write land on a stand-in node when the real owners are down; the
write "succeeds" but the overlap guarantee is gone until the data moves home.
And concurrent writes to the same key can still conflict (section 7).

### 6. Repairing replicas that fell behind

1. **Read repair.** A read that sees versions 1 and 2 writes version 2 back to
   the stale replica. Cheap, but only fixes keys that someone reads.
2. **Hinted handoff.** Replica 0 is down during a write; another node stores a
   "hint" (the write plus "this belongs to replica 0") and replays it when
   replica 0 returns. Cassandra keeps hints for 3 hours by default
   (`max_hint_window`); a node down longer needs a full repair.
3. **Anti-entropy.** A background job compares replicas, often with Merkle trees
   (hash trees, so two nodes find the few differing keys without sending all
   data), and copies the missing versions. In Cassandra this is `nodetool repair`.

### 7. Conflicts: when two writes happen at once

On a multi-leader or AP system, Bengaluru sets Ravi's address to "Jayanagar"
and Mumbai sets it to "Andheri" during the same partition. Which one wins?

- **Last-write-wins (LWW).** Keep the value with the bigger timestamp; drop the
  other. Simple, used by Cassandra and DynamoDB global tables. The cost is
  **silent data loss**: the losing write vanishes. With clock skew it is worse:
  if Mumbai's clock is 2 seconds fast, its older write beats a newer one.
- **Version vectors.** Each replica keeps a counter per writer. If neither
  vector is ahead of the other, the writes were concurrent, and the system keeps
  **both** ("siblings") for the app to merge. Dynamo merged shopping carts by
  union, which is why deleted items sometimes came back.
- **Merge-friendly data types (CRDTs).** Counters and sets that merge
  automatically, good for "likes" or "people viewing this restaurant".

Rule: never use LWW for money. Put it on a single leader or a consensus system.

### 8. What real systems do

1. **Postgres** has one leader. `synchronous_commit` decides what a commit
   waits for: `off` and `local` (no replica), `remote_write` (replica received
   it), `on` (replica flushed it to disk, when `synchronous_standby_names` is
   set), `remote_apply` (replica replayed it, so reads there see it).
2. **Cassandra** lets you choose per query: `ONE`, `QUORUM` (for RF=3 that is
   2), `LOCAL_QUORUM` (a majority inside the local data centre, avoiding the
   cross-region round trip), `ALL`. Writes at `LOCAL_QUORUM` plus reads at
   `LOCAL_QUORUM` give R + W > N within a region.
3. **DynamoDB** keeps 3 copies in 3 Availability Zones. Reads are eventually
   consistent by default; `ConsistentRead=true` returns the latest value and
   costs twice the read capacity. Global secondary indexes are only eventually
   consistent.
4. **etcd and ZooKeeper** use a consensus protocol (Raft, Zab): a majority must
   agree on every write. 3 nodes tolerate 1 failure, 5 tolerate 2. etcd reads are
   linearizable by default; ZooKeeper reads come from the local server and can
   be stale unless you call `sync` first. They store small, critical data
   (leader election, config, locks), not orders.

### 9. TiffinBox: which data gets which model

| Data | Model | Where it lives | Why |
|---|---|---|---|
| Payments, wallet balance | linearizable | Postgres leader, sync replica | double spend costs real money |
| Order assignment to a rider | linearizable | leader row lock or etcd | two riders at one door |
| User's own profile and cart | read-your-writes | read from leader after a write | users notice their own edits |
| Order status timeline | monotonic reads | pin user to one replica | no going backwards |
| Restaurant ratings, order counts | eventual | Cassandra at ONE, caches | a few seconds old is fine |
| Rider GPS location | eventual, LWW | Redis / Cassandra | newer point simply replaces older |

### 10. How to talk about it in a design round

1. Never say "pick 2 of 3". Say: "Partitions will happen; for this data I
   choose C (or A) during one, and on normal days I trade latency for
   consistency like this."
2. Split the data. "Payments are strong, ratings are eventual" scores far
   higher than one label for the whole system.
3. Give the numbers: N, W, R, failures tolerated, the extra round trip in ms.
4. Name the repair path (read repair, hints, anti-entropy) and the conflict rule.
5. Say what the user sees when you refuse: "Payment failed, please retry" with
   an idempotency key (lesson 09), not a spinner forever.

## Do it
Open the lab: you build a quorum-replicated store with versions, make writes
fail cleanly when too few replicas are up, add read repair, prove R + W > N by
hammering your store with thousands of random failures, and pick W and R for
TiffinBox's wallet.

## Check yourself
Take the quiz: the correct CAP statement, PACELC, quorum arithmetic, which
model each piece of data needs, and what last-write-wins throws away.

## Interview angle
Interviewers listen for three things: you state CAP correctly (a choice made
during a partition), you assign a consistency model per kind of data instead of
one label for the system, and you can do quorum arithmetic out loud ("N=3,
W=2, R=2: overlap guaranteed, one failure tolerated each way"). Bonus points for
naming the cost (an extra 25 ms cross-region round trip per write) and what
happens to conflicting writes.
