---
id: sd-queues-async
title: Queues and async processing
track: system-design
level: 2
minutes: 55
prerequisites: [sd-consistency-cap, sd-databases-at-scale, dbms-transactions-acid]
skills: [message-queues, pub-sub, delivery-semantics, idempotency, visibility-timeout, dead-letter-queues, kafka-partitions, outbox-pattern, littles-law, backpressure]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
When Ravi pays for a TiffinBox order, five things should happen: mark the
order paid, tell the restaurant, send an SMS receipt, add loyalty points, and
update analytics. If the checkout request does all five while Ravi waits, one
slow SMS provider makes every checkout slow, and one dead analytics service
makes every checkout fail. A **queue** lets checkout do only the part that
must be done now, drop a message for the rest, and answer in about 50 ms.
Almost every design round has a queue in it, and the follow-ups are always the
same: "What if the worker crashes halfway?", "Can the customer get two
receipts?", "How many workers do you need?", "How do you keep events in
order?" This lesson answers each with mechanics and numbers. In the lab you
build an SQS-like queue with a visibility timeout and a dead-letter list, then
a receipt consumer that never sends the same receipt twice.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Picture the kitchen of a busy restaurant. Waiters
clip **order tickets on a rail**. Cooks take the **oldest ticket**, cook the
dish, and only then **throw the ticket in the bin**. When a cook takes a
ticket, they move it to a side clip and set a **30-minute kitchen timer** next
to it. If the timer rings and the ticket is still on the side clip (the cook
fainted, or walked out), the ticket goes **back on the rail** for another cook.
A ticket that has come back **3 times** is clearly broken ("dosa with ice
cream filling, 400 plates"), so it goes to the **manager's tray** instead of
back to the cooks. Next to the pass there is a **logbook of finished order
numbers**: before cooking, a cook checks the logbook, so a ticket that comes
back after it was already cooked is not cooked twice. Separately, the **order
bell** rings at every station at once: the kitchen, the billing desk and the
delivery desk each get the news.

- waiter clipping a ticket = **producer** sending a **message**
- the rail = the **queue** (messages wait here, oldest first)
- cook = **consumer** or worker
- throwing the ticket away after cooking = **ack** (tell the queue "done, delete it")
- side clip + 30-minute timer = **visibility timeout** (message hidden while someone works on it)
- ticket back on the rail when the timer rings = **redelivery** (the same message comes again)
- manager's tray = **dead-letter queue**, DLQ (messages that failed too many times)
- logbook of finished orders = **idempotency** record (doing it twice has the effect of once)
- order bell heard by every station = **pub/sub** (each subscriber gets its own copy)
- number of cooks = **worker count** (Little's law tells you how many)

Delivery guarantees and queue styles:

```
name               when the consumer acks         if it crashes mid-way           use it for
-----------------  -----------------------------  ------------------------------  -------------------------------
at-most-once       BEFORE doing the work          message is lost                 metrics pings, nothing important
at-least-once      AFTER doing the work           message comes again (dup)       the default for almost everything
effectively-once   after, plus a dedup record     dup arrives but has no effect   payments, receipts, points

style              one message goes to            examples
-----------------  -----------------------------  ---------------------------------------------
point-to-point     ONE consumer of the pool       SQS queue, RabbitMQ queue: share the work
pub/sub            EVERY subscriber, one copy     SNS -> several SQS queues, Kafka topic read by
                   each                           several consumer groups: fan out the news
```

🎬 **What the system does, step by step.** TiffinBox's `order-paid` queue,
visibility timeout 30 s, max 3 receives. Two workers W1 and W2. The consumer
checks the processed table, sends the SMS, records the order, then acks.
Queue state is written as `id:receives@visible_at`.

```
event                                              queue after it                    processed       SMS sent        dead
-------------------------------------------------  --------------------------------  --------------  --------------  ------
t=0   send m1 (o-101, Rs 249)                      m1:0@0                            {}              []              []
t=0   send m2 (o-102, Rs 99)                       m1:0@0  m2:0@0                    {}              []              []
t=0   send m3 (o-666, amount -1: a bug)            m1:0@0  m2:0@0  m3:0@0            {}              []              []
t=1   W1 receive -> m1                             m1:1@31 m2:0@0  m3:0@0            {}              []              []
t=1   W2 receive -> m2                             m1:1@31 m2:1@31 m3:0@0            {}              []              []
t=2   W1: SMS o-101, record, ack m1                m2:1@31 m3:0@0                    {o-101}         [o-101]         []
t=3   W2: SMS o-102, record, CRASH before ack      m2:1@31 m3:0@0                    {o-101,o-102}   [o-101,o-102]   []
t=4   W1 receive -> m3; handler errors, no ack     m2:1@31 m3:1@34                   same            same            []
t=31  W1 receive -> m2 (timer ran out)             m2:2@61 m3:1@34                   same            same            []
t=31  W1: o-102 already processed -> skip, ack     m3:1@34                           same            [o-101,o-102]   []
t=34  W1 receive -> m3 (2nd time), errors          m3:2@64                           same            same            []
t=64  W1 receive -> m3 (3rd time), errors          m3:3@94                           same            same            []
t=94  W1 receive: m3 already had 3 receives        (empty)                           same            same            [m3]
      -> move to dead; nothing else -> None

end: 2 SMS for 2 good orders (no duplicate), 1 poison message parked, queue depth 0
```

What if the worker skipped the processed-table check? At t=31 the redelivered
m2 would send Ravi a second SMS for order o-102, and if the same handler also
added loyalty points or charged money, he would get them, or pay, twice.

## Learn

### 1. Why put a queue in the middle

Synchronous checkout, worked with estimates:

1. Write the order to Postgres: 5 ms.
2. Call the restaurant tablet service: 40 ms.
3. Call the SMS provider: 300 ms on a good day, 3 s on a bad day.
4. Call the email service: 150 ms.
5. Call loyalty and analytics: 50 ms.

Total: about 545 ms on a good day, over 3 s on a bad one, and if any one of
the five is down, the checkout fails even though the money moved. With a queue,
checkout does step 1, publishes one `order-paid` message, and returns in about
50 ms. The rest happens in workers, which can retry for minutes without anyone
waiting.

A queue gives you three things:

- **Decoupling.** Checkout does not know or care who reads the event. Adding a
  "send a review request after 2 hours" service needs no change to checkout.
- **Absorbing spikes.** During the IPL final's innings break, orders can jump
  to several times the normal rate for 15 minutes (an estimate). The queue
  grows, workers drain it at a steady pace, and the database behind the workers
  never sees the spike.
- **Async work.** Anything the user does not need to see before the response
  (receipts, thumbnails, reports) moves out of the request path.

The cost: the work is not done when the user sees "Order placed", so the UI
must say "receipt on its way", and you now operate one more system.

### 2. Point-to-point and pub/sub

1. **Point-to-point**: one queue, many workers, each message goes to **one**
   worker. Use it to share work. Amazon SQS, a RabbitMQ queue.
2. **Pub/sub**: a topic, many subscribers, **each subscriber** gets every
   message. Use it to fan out one event to many services. Amazon SNS publishing
   into one SQS queue per service; RabbitMQ fanout exchanges; Kafka topics,
   where each **consumer group** reads all messages and the members inside a
   group share them.

TiffinBox: the `order-paid` topic fans out to receipts, loyalty and analytics
(pub/sub), and inside the receipts service, 60 workers share the messages
(point-to-point).

### 3. Delivery guarantees, and why "exactly once" is a trap

A queue and a consumer talk over a network. The consumer can crash after doing
the work but before the ack reaches the queue. The queue cannot tell "did the
work and crashed" from "crashed before the work". So it has two choices:

1. Delete the message when it is handed out: **at-most-once**. A crash loses it.
2. Delete it only after the ack: **at-least-once**. A crash means it comes again.

There is no third choice for side effects outside the queue, like an SMS. What
you build instead is **effectively-once**: at-least-once delivery plus an
**idempotent consumer**, one where processing the same message twice has the
same effect as once.

How to make a consumer idempotent:

1. Pick an **idempotency key** from the business, not the transport: the order
   id, not the message id. (A producer that retries a timed-out send creates a
   second message with a new id for the same order; the lab shows this.)
2. Keep a table of processed keys with a unique constraint.
3. Do the work, then insert the key, in that order, so a failed send is tried
   again. For work inside your own database, do both in **one transaction**, so
   they happen together or not at all.
4. For external calls, pass the key along: payment APIs such as Stripe accept an
   idempotency key and return the first result for a repeat.

Kafka has "exactly-once semantics" (idempotent producers and transactions,
since version 0.11 in 2017), but it covers reading from Kafka and writing back
to Kafka. The SMS still needs an idempotent consumer.

### 4. Ack and visibility timeout (how SQS does it)

1. A worker calls ReceiveMessage. SQS hands out a message and hides it for the
   **visibility timeout**: 30 s by default, up to 12 hours.
2. The worker processes it and calls DeleteMessage (the ack).
3. If no delete arrives before the timeout, the message becomes visible again
   and another worker gets it.

Pick the timeout from your slowest normal job. Too short, and slow jobs are
handed to a second worker while the first is still busy (duplicates). Too long,
and a crashed worker's messages sit hidden for ages. For long jobs, extend the
timer with ChangeMessageVisibility while you work. When Lambda reads from SQS,
AWS advises a visibility timeout of at least 6 times the function timeout.
Other numbers worth knowing: messages are kept 4 days by default (up to 14),
and long polling waits up to 20 s for a message instead of hammering the API.

### 5. Retries, backoff and dead-letter queues

A failing message should be retried, but not instantly and not forever.

1. **Exponential backoff**: wait 1 s, 2 s, 4 s, 8 s ... up to a cap such as
   60 s. A provider that is down for 2 minutes is not hit 1,000 times a second.
2. **Jitter**: wait a random time between 0 and the backoff value, so 5,000
   failed messages do not all retry at the same second.
3. **Dead-letter queue**: after N receives (SQS calls it `maxReceiveCount` in a
   redrive policy), move the message aside. One broken message (a "poison
   message") must not block or burn workers forever.
4. **Alert on DLQ depth > 0**, look at the messages, fix the bug, and redrive
   them back to the main queue.

Worked example: base 1 s, doubling, cap 60 s: 1, 2, 4, 8, 16, 32, 60, 60. Six
retries cover 63 s of waiting, enough to ride out a short provider blip before
the message goes to the DLQ.

### 6. Ordering and partitions

1. **SQS standard**: at-least-once, best-effort order. Fine for receipts.
2. **SQS FIFO**: strict order per **message group id**, plus deduplication of
   repeated sends within a 5-minute window.
3. **Kafka**: a topic is split into **partitions**; each partition is an
   ordered, append-only log kept for 7 days by default. The producer picks the
   partition by hashing the message key. Inside one consumer group, **each
   partition is read by exactly one consumer**, which is how order is kept.

Worked example. TiffinBox sends order events (`placed`, `accepted`,
`picked_up`, `delivered`) to a topic with 12 partitions, keyed by order id.

- All events of order 9137 land in the same partition, in order. Good.
- At most 12 consumers in the group do useful work; a 13th sits idle. To scale
  past that, create more partitions up front (adding them later changes which
  partition a key maps to).
- Key by restaurant id instead, and a huge chain like a biryani brand with
  thousands of outlets becomes a **hot partition** that one consumer cannot keep
  up with.

### 7. Backpressure: watch the depth

A queue hides overload until it is too late, so measure it:

- **Depth**: messages waiting (`ApproximateNumberOfMessagesVisible` in SQS).
- **Age of the oldest message** (`ApproximateAgeOfOldestMessage`): the best
  user-facing signal. "Receipts are 9 minutes late" is what users feel.
- **Consumer lag** in Kafka: how far each group is behind the newest offset.

When depth keeps growing, the arrival rate is above the processing rate. Your
options: add workers (autoscale on depth or age), make jobs faster, shed or
delay low-priority work, or push back on producers (bounded queue, HTTP 429,
lesson 10). An unbounded queue just converts an outage into a slower outage.

### 8. The outbox pattern: database and message together

The trap: checkout commits the order, then publishes to the queue. If the
process dies between the two, the order is paid but no receipt, no restaurant
alert. Publishing first is worse: an event for an order that was then rolled
back. This is the **dual-write problem**.

The fix:

1. In the same transaction as the order, insert a row into an `outbox` table:
   `(id, topic, payload, sent_at NULL)`.
2. A relay process reads unsent outbox rows (polling every 100 ms, or reading
   the Postgres write-ahead log with a tool such as Debezium), publishes them,
   and marks them sent.
3. If the relay crashes after publishing but before marking, it publishes again,
   so consumers must be idempotent (section 3). The outbox gives at-least-once,
   never zero.

### 9. Little's law: how many workers

Little's law: **items in the system = arrival rate x time each item spends**.
For a worker pool: **busy workers = messages per second x seconds per job**.

1. Receipts arrive at 300 per second and each takes 200 ms: 300 x 0.2 = 60
   workers busy on average.
2. Running at 100% means any blip builds a backlog. Plan for about 70% busy:
   60 / 0.7 = 85.7, round up to 86 workers.
3. IPL final: 1,200 per second and the SMS provider slows to 250 ms per job:
   1,200 x 0.25 = 300 workers. Note how a slower dependency raised the need as
   much as the traffic did.
4. Backlog drain: after an outage 65,000 messages wait. 86 workers do
   86 / 0.2 = 430 per second while 300 per second still arrive, so the backlog
   shrinks by 130 per second: 65,000 / 130 = 500 s, a little over 8 minutes.
5. Reverse use: depth 6,000 at 300 per second means a new message waits about
   6,000 / 300 = 20 s before a worker picks it up.

### 10. Which queue to pick

| | Amazon SQS | Kafka | RabbitMQ |
|---|---|---|---|
| Model | managed queue, point-to-point | partitioned log, many groups re-read it | broker with exchanges and queues |
| Ordering | none (standard), per group (FIFO) | per partition | per queue, single consumer |
| After consumption | message deleted | kept for retention (7 days default), can replay | deleted on ack |
| Ops work | none (managed) | high (or use a managed service) | medium |
| Pick it for | background jobs on AWS | event streams, replay, many consumers, high throughput | routing rules, per-message acks on your own servers |

### 11. How to talk about queues in a design round

1. Say what goes on the queue and what stays synchronous ("payment is sync,
   receipts and points are async").
2. Name the guarantee: at-least-once, plus the idempotency key (`order_id`).
3. Give the visibility timeout, retry policy with backoff and jitter, and DLQ
   threshold.
4. Ordering: which key, how many partitions, and the hot-key risk.
5. Size workers with Little's law and say you autoscale on the age of the
   oldest message.
6. Mention the outbox if a database write and a message must both happen.

## Do it
Open the lab: you build an in-memory SQS with visibility timeouts and a
dead-letter list, write a receipt consumer that survives redelivery and
restarts, fix a double-receipt bug caused by a retrying producer, and size the
worker pool for an IPL final with Little's law.

## Check yourself
Take the quiz: delivery guarantees, what the visibility timeout does, Kafka
partitions and consumer groups, the outbox pattern and worker-count arithmetic.

## Interview angle
"Put it on a queue" is where weak answers stop. Strong answers say at-least-once
plus an idempotency key, the visibility timeout and DLQ policy, the partition
key that keeps per-order events in order, a worker count from Little's law, and
the alert on the age of the oldest message. Mentioning the outbox pattern when
the design writes to a database and publishes an event is a reliable signal of
real experience.
