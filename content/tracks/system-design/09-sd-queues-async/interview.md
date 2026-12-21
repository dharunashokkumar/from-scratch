### Q: TiffinBox's checkout is slow because it sends the SMS receipt, email and loyalty points inline. Redesign it.
**Mode:** no-ai

Keep only the must-happen-now work synchronous: validate the cart, confirm the UPI payment, and write the order as paid. Everything else becomes asynchronous.

1. In the same Postgres transaction as the order, insert an `order-paid` event into an `outbox` table (the outbox pattern), so the order and the event commit together.
2. An outbox relay publishes new rows to an `order-paid` topic and marks them sent. Delivery is at-least-once.
3. Fan out (pub/sub): one SQS queue per service via SNS, or one Kafka consumer group per service: receipts, loyalty, analytics.
4. Each consumer is idempotent on `order_id`: a processed table with a unique key, checked before the work and written after it.
5. Retries with exponential backoff and jitter; after 5 receives a message goes to a DLQ, and DLQ depth > 0 pages someone.
6. Workers sized with Little's law: 300 receipts/s x 0.2 s = 60 busy, run about 86, autoscale on the age of the oldest message.

Result: checkout returns in about 50 ms instead of 545 ms or more, and an SMS provider outage delays receipts instead of failing payments. The UI says "receipt on its way".

**Follow-ups:**
- What does the user see if receipts are 10 minutes behind? (Nothing breaks; the order page shows the order; we alert on oldest-message age above, say, 2 minutes.)
- Why not publish straight from the checkout code after commit? (A crash between commit and publish loses the event; that is the dual-write problem the outbox fixes.)

### Q: What is the difference between at-most-once, at-least-once and exactly-once delivery? What do you use for payments-related events?
**Mode:** no-ai

- At-most-once: the consumer acks before the work. A crash loses the message. Only for data that does not matter, like a metrics ping.
- At-least-once: the consumer acks after the work. A crash causes redelivery, so duplicates happen. This is the default in SQS, RabbitMQ and Kafka consumers.
- Exactly-once: impossible end to end for side effects outside the broker (an SMS, a charge), because the broker cannot tell "did the work then crashed" from "crashed before the work". Kafka's exactly-once covers Kafka-to-Kafka processing with idempotent producers and transactions.

For payment-related events I use at-least-once plus idempotent consumers ("effectively-once"): an idempotency key from the business (order id or payment id), a unique constraint in a processed table, the database work and the key insert in one transaction, and the same key passed to external APIs that accept one.

**Follow-ups:**
- Where do duplicates come from besides consumer crashes? (Producer retries after a timeout, the outbox relay crashing after publish, a visibility timeout shorter than the job.)
- Why record the key after the work, not before? (If the work fails after the key is recorded, the retry sees "done" and the receipt is never sent.)

### Q: Order events (placed, accepted, picked_up, delivered) must be processed in order per order. How do you design that with Kafka, and how many partitions?
**Mode:** no-ai

Key every event by `order_id`. Kafka hashes the key to a partition, so all events of one order land in one partition, which is an ordered log, and inside a consumer group each partition is read by exactly one consumer, so they are processed in order.

Partition count: parallelism is capped by partitions. If one consumer handles about 500 events/s and the peak is 6,000 events/s, I need at least 12 consumers, so at least 12 partitions; I would create 24 to leave room, because adding partitions later changes the key-to-partition mapping and briefly breaks per-key ordering.

Risks: a hot key (one giant restaurant chain if I keyed by restaurant) overloads one partition; keying by order id spreads well. A consumer that is slow on one message blocks its whole partition, so long work goes to a separate queue.

**Follow-ups:**
- What if the consumer gets "delivered" before "picked_up" anyway? (It cannot within one partition; across a producer retry it can, so store a sequence number per order and ignore older states.)
- How do you see that consumers are falling behind? (Consumer lag per partition; alert when it grows for several minutes.)

### Q: During a Diwali sale the receipts queue depth grows from 0 to 400,000 in 20 minutes. Walk through what you check and do.
**Mode:** no-ai

1. Confirm and scope: depth and age of the oldest message on the dashboard; is it only receipts or every queue? Are users affected (receipts late) or is it just backlog?
2. Compare rates: arrival rate versus processing rate. 400,000 in 1,200 s means arrivals beat processing by about 333 per second.
3. Find the cause: did arrivals jump (sale traffic), or did processing slow (SMS provider latency from 200 ms to 2 s means each worker does 0.5 jobs/s instead of 5)? Look at job duration and error rate, and the DLQ.
4. Mitigate: scale workers (Little's law: at 2 s per job and 600 arrivals/s you need 1,200 busy workers, which is often more than the provider allows, so check its rate limit first), switch to a backup SMS provider, or defer low-value messages (marketing) to a separate low-priority queue.
5. Make sure retries are not making it worse: backoff with jitter, not instant retries.
6. After: autoscaling on oldest-message age, an alert at a few minutes of age, and a load test at sale volume.

**Follow-ups:**
- How long to drain once fixed? (Backlog / (processing rate - arrival rate); for 400,000 at a net 500/s, about 800 s.)
- Would a bigger visibility timeout help? (No; it only changes when unacked messages reappear, not throughput.)

### Q: An AI assistant wrote this SQS consumer for TiffinBox receipts. Review it.
**Mode:** ai-pair

```python
while True:
    msgs = sqs.receive_message(QueueUrl=Q, MaxNumberOfMessages=10)   # visibility timeout 5 s
    for m in msgs.get("Messages", []):
        sqs.delete_message(QueueUrl=Q, ReceiptHandle=m["ReceiptHandle"])   # ack early, keeps the queue clean
        body = json.loads(m["Body"])
        if m["MessageId"] in seen:          # seen = set() in memory
            continue
        seen.add(m["MessageId"])
        sms.send(body["phone"], receipt_text(body))          # takes 300 ms to 3 s
        time.sleep(0)                                       # on error: retry immediately
```

Flaws:
1. It deletes (acks) before the work: at-most-once. A crash or SMS error after the delete loses the receipt. Fix: delete only after a successful send.
2. The dedup set is in memory: it is empty after every restart and not shared between workers. Fix: a processed table in Postgres (or a Redis key with a TTL longer than the retention) with a unique constraint.
3. It dedups on MessageId. A producer retry creates a new message id for the same order. Fix: key on `order_id`.
4. It marks the key before sending, so a failed send is never retried. Fix: send, then record.
5. Visibility timeout 5 s with jobs up to 3 s, times 10 messages processed one after another in a batch: later messages in the batch can reappear while still queued in this loop, giving duplicates. Fix: timeout well above batch time (for example 60 s) or extend it with ChangeMessageVisibility.
6. Short polling with no WaitTimeSeconds burns API calls when idle. Fix: long polling, WaitTimeSeconds=20.
7. No retry policy or DLQ. Fix: let failures leave the message unacked, configure a redrive policy with maxReceiveCount 5 and alert on the DLQ.

How I verify: the lab's tests. A fake clock queue, a consumer that crashes after send and before ack, a redelivery after the timeout, and a second message for the same order; assert exactly one SMS per order, and that a failing send is retried. Then a restart test with a new consumer on the same database.

**Follow-ups:**
- Where should the SMS provider's own idempotency come in? (If it accepts a client reference or idempotency key, pass the order id so even a crash between send and record does not double-send.)
- How would you scale this loop? (Run N copies; size N with Little's law; batch deletes with DeleteMessageBatch.)
