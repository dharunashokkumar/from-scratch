### Q: SQL or NoSQL? How do you decide for a new service?
**Mode:** no-ai

I start from access patterns, not from the product name. I list the top
reads and writes with numbers ("show a customer's last 20 orders, 2,000/s";
"insert 50,000 click events/s"), then ask what must be exact (money, stock,
anything with a CHECK like balance >= 0) and what may lag (view counts,
search results), then estimate size and growth. If the data is relational,
needs transactions and fits on one strong server (most apps, for years), I
pick PostgreSQL as the source of truth. I add a specialist only for a pattern
it clearly serves better: Redis for sessions and cache, Elasticsearch for the
search box, Cassandra or a log for a huge append-only stream. I also say the
cost: every extra store is more ops work, more failure modes, and data that
must be kept in sync.

**Follow-ups:**
- What would make you pick Cassandra for order history? (Write rates and size beyond one server, queries always by customer_id, tolerance for eventual consistency.)
- How do you keep Elasticsearch in sync with PostgreSQL? (Change data capture from the WAL or an outbox table; accept a small lag; it is never the source of truth.)

### Q: Explain the CAP theorem with an example. Is PostgreSQL CP or AP?
**Mode:** no-ai

Two replicas, A and B, both say Ravi has 600. The link between them breaks
(a network partition). Ravi withdraws 300 at A. Now someone reads at B. B can
either refuse because it cannot confirm it is up to date (consistency, CP) or
answer 600 from its own copy (availability, AP), which is stale and, if
writes are also accepted at B, can lead to the same money being spent twice
and a merge conflict later. CAP only bites during a partition; on normal days
PACELC says you trade latency for consistency. A single PostgreSQL primary is
not really a distributed store; with synchronous replication it behaves CP
(writes wait for the standby, and stop if it is gone and you require it);
reads from async replicas are possibly stale, an EL choice.

**Follow-ups:**
- What does "pick two of three" get wrong? (P is not optional in a distributed system; the choice is C or A while partitioned.)
- How does Cassandra let you tune this? (Per-query consistency levels: ONE, QUORUM, ALL; with R + W > N you read your writes.)

### Q: What is the difference between replication and sharding? What makes a good shard key?
**Mode:** no-ai

Replication keeps full copies on several servers: more read capacity and
survival, but every write still hits every copy, so write capacity does not
grow. Sharding splits the data so each server holds a part, which spreads
writes and storage. A partition (shard) key decides where each row lives. A
good key has many distinct values with even traffic and is in the WHERE of
the main query, so one query hits one shard: customer_id for order history.
Bad keys create hot partitions: a date (all of today's writes on one shard),
a country, or a celebrity user id. Queries without the key become
scatter-gather across all shards, and cross-shard transactions and joins get
hard, which is why sharding is the last resort after indexes, caching and
read replicas.

**Follow-ups:**
- How would you reshard when one shard gets full? (Consistent hashing or many small virtual shards mapped to servers, moved online.)
- How do you handle a hot key like a viral product? (Cache it, split the key with a suffix, or rate-limit.)

### Q: When would you use PostgreSQL jsonb instead of MongoDB?
**Mode:** no-ai

When the varied-field data lives next to relational data I already have,
for example a product catalogue where each category has different specs but
orders, stock and payments are normal tables. A `jsonb` column gives
schema-on-read flexibility for the specs, `@>` containment queries with a GIN
index, `->`/`->>` to read nested keys and `jsonb_set` to update one, and I keep
ACID transactions, foreign keys and joins to orders. I would still put the
stable, often-filtered fields (price, name, category_id) in real columns with
types and constraints, and keep jsonb for the truly variable part. MongoDB
makes more sense when the whole system is document-shaped and needs its
built-in sharding.

**Follow-ups:**
- Why is `WHERE doc->>'price' < '100'` a bug? (Text comparison: '50' > '100'. Cast to numeric, or better make price a real column.)
- Which index serves `doc->'specs'->>'color' = 'black'`? (A B-tree expression index on that exact expression; GIN serves @>.)

### Q: An AI assistant proposed this design for the shop. Review it.
**Mode:** ai-pair

The AI said: "Use MongoDB for everything because NoSQL scales better. Store
each order as a document with the full customer and product objects
embedded. For stock, keep a `stock` number in each product document and do
`find` the product, subtract the quantity in the app, then `save` it back.
Use eventual consistency to keep it fast."

Problems I would point out:
1. "Scales better" is not a requirement. There are no numbers; one PostgreSQL
   server handles this shop for years.
2. Stock update is a read-modify-write race: two buyers read stock 1, both
   save 0, two items sold. It needs an atomic conditional update
   (`UPDATE ... SET stock = stock - 1 WHERE id = $1 AND stock >= 1`, or
   MongoDB's `$inc` with a filter) inside a transaction with the order.
3. Eventual consistency for stock and payments allows overselling and double
   spending during replica lag or a partition.
4. Embedding the full customer in every order duplicates it: changing Ravi's
   address means rewriting every order (embedding a snapshot of the shipping
   address is fine and intended, embedding the live profile is not).
5. No access patterns were listed, so no indexes or shard keys were chosen.
My counter-proposal: PostgreSQL for customers, orders, stock and payments
with constraints; jsonb for variable product specs; Redis for carts and
sessions; add search later if needed.

**Follow-ups:**
- How would you prove the race? (Run two concurrent buys against stock 1 in a test; both succeed.)
- When is embedding the right choice? (Data read together and owned by the parent, like order lines or a shipping address snapshot.)

### Q: What is a hot partition and how do you find and fix one?
**Mode:** no-ai

A hot partition is a shard (or a partition key value) that gets far more
reads or writes than the others, so one node is at 100 percent while the
rest idle and the whole system is as slow as that one node. You find it from
per-node or per-key metrics: CPU and request rates by node, top keys, and
latency that is high for some keys only. Causes are usually the key choice
(time-based keys, low-cardinality keys like country) or one celebrity key.
Fixes: pick a key with more spread (hash of customer_id), add a random or
bucketed suffix to the hot key and merge on read, cache hot reads in front,
or split that partition.

**Follow-ups:**
- Why does a time-based key make a hot partition even if data is even overall? (All current writes share one time bucket.)
- What is the cost of adding a random suffix? (Reads must query all suffixes and merge.)
