### Q: Design a WhatsApp-like chat for 1:1 and small group messages.
**Mode:** no-ai

1. **Requirements:** 1:1 and groups up to 256, text (media as links to object storage), sent / delivered / read ticks, offline delivery, push when the app is closed, online / last seen. Out of scope: calls, payments, search. Non-functional: under ~500 ms to an online friend, never lose an acked message, no duplicates, same order on every phone.
2. **Estimates:** 50M DAU x 40 = 2B messages a day = ~23k/s average, ~70k/s peak (3x). 200 B each = 400 GB a day, 1.2 TB with 3 replicas. 30% online at peak = 15M WebSockets; at 100k per box that is 150 gateways, ~225 with headroom. Heartbeats: 1.5M pings/s, which end at the gateways.
3. **API:** WebSocket frames `send{conv, client_msg_id, body}`, `sent{client_msg_id, seq}`, `msg{conv, seq, from, body}`, `ack{conv, seq}`, `read{conv, seq}`, `ping`. REST for sync (`GET /conversations/{id}/messages?after_seq=`), groups and device tokens.
4. **Data:** messages in Cassandra/ScyllaDB, `PRIMARY KEY ((conv_id, bucket), seq)`; `user_conversations(user_id, conv_id, last_read_seq, last_delivered_seq)`; Redis registry `conn:{user} -> gateway`; device tokens.
5. **Flow:** phone -> L4 LB -> gateway -> chat service that owns the conversation (consistent hash) -> dedupe -> assign seq -> QUORUM write -> ack "sent" -> registry lookup -> recipient gateway, or push service if offline -> delivered ack -> receipt to sender.
6. **Failures:** gateway death = reconnect with jitter + sync by last seq; owner death = ring moves the conversation, new owner reads max seq first; Cassandra RF=3 tolerates one node; registry loss = gateways re-register.

**Follow-ups:**
- Why not one global sequence for all messages? (It would be one hot counter for 70k writes/s and nobody needs order across different chats.)
- How long do you keep dedupe keys? (About 24 hours with a TTL: covers every realistic retry, bounded memory.)
- How do you pick the 100k connections per gateway number? (Load test a box: memory per connection, file descriptor limits, CPU for TLS and heartbeats; then keep headroom.)

### Q: How do you guarantee ordering and no duplicates when the network retries?
**Mode:** no-ai

Ordering: one owner per conversation (chosen by consistent hashing on conv_id) hands out seq 1, 2, 3... and writes in that order. Phones sort by seq and sync with "after my last seq". I would not use timestamps (phone clocks drift, server clocks differ) and I would not let many servers `INCR` a shared counter and then write, because seq 6 can land before seq 5 and a syncing phone that saw 6 skips 5 forever.
Duplicates: delivery is at-least-once, so the phone keeps an outbox and retries with the same client_msg_id. The server stores the key `(conv_id, sender, client_msg_id) -> seq` for 24 hours; a repeat returns the old seq and stores nothing. On the receive side the phone dedupes by seq, so a message delivered twice (once live, once by sync) shows once.

**Follow-ups:**
- What if seq numbers have gaps after a failover? (Fine: seq must only increase; the phone never waits for a missing number, it syncs by "after".)
- Where does the dedupe check go relative to assigning seq? (Before, so retries do not burn numbers.)

### Q: A gateway holding 100,000 connections crashes during the IPL final. Walk me through what happens.
**Mode:** no-ai

1. 100,000 TCP connections drop. Frames that were in flight to those phones are lost, but every message was written to the store before it was acked, so no data is lost.
2. For up to a few minutes the registry still points those users at the dead gateway. The chat service's call to it fails fast (short timeout, circuit breaker), so it falls back to push notifications.
3. Phones notice the closed socket and reconnect with exponential backoff plus random jitter (spread over, say, 10-30 s) through the load balancer to the other gateways, which need headroom (we planned 225 boxes for a 150-box peak).
4. Each phone re-registers (`conn:user -> new gateway`) and syncs each open conversation from its last seq, pulling missed messages oldest first.
5. Alerts: connection count per gateway, reconnect rate, sync QPS on the store. Afterwards: was headroom enough, did jitter spread the herd.

**Follow-ups:**
- What breaks without jitter? (100k reconnects and 100k sync calls in the same second overload the remaining gateways and the store: a thundering herd.)
- Could you avoid losing in-flight frames? (No need: delivery is confirmed by the phone's ack; anything unacked is recovered by sync.)

### Q: How do presence and "last seen" work at 15 million connected users?
**Mode:** no-ai

The phone pings its gateway every ~10 s; the gateway keeps last-heartbeat times in memory and marks a user offline after 30 s of silence (or at once on a clean disconnect). Only changes are published to the presence service (Redis with TTLs), never every ping: 1.5M pings/s stay inside the gateways. Presence is pushed only to users who have a chat with that person open right now, and is not shown in big groups. It is eventually consistent by design: a dot that is wrong for 30 s is harmless. "Last seen" is written once, when the user goes offline.

**Follow-ups:**
- Why not shorter timeouts? (More pings drain phone batteries and cost CPU; 30 s is the usual balance.)
- How do you handle privacy settings? (Check "who can see my last seen" in the presence service before publishing.)

### Q: An AI assistant wrote this send handler for the chat service. Review it.
**Mode:** ai-pair

```python
seq_counter = 0

def handle_send(conv_id, sender, body):
    global seq_counter
    seq_counter += 1
    ws_send(sender, {"type": "sent", "seq": seq_counter})
    for member in members(conv_id):
        gw = registry.get(member)
        gateway_call(gw, member, {"conv": conv_id, "seq": seq_counter, "body": body})
    db.insert("messages", conv_id=conv_id, seq=seq_counter, sender=sender, body=body)
```

Flaws I would point out:
1. **Acks before the write.** If the insert fails or the process dies, the sender sees one tick for a message that does not exist. Fix: write first (QUORUM), then ack.
2. **No client_msg_id, no dedupe.** A retried send becomes a second message. Fix: take client_msg_id, check `(conv_id, sender, client_msg_id)` before assigning seq, store the mapping with a 24 h TTL.
3. **One global counter in process memory.** It is shared by all conversations, lost on restart (numbers repeat), and races across instances. Fix: per-conversation seq from the conversation's owner, initialised from the max seq in the store.
4. **Delivers to the sender too and ignores offline members.** `registry.get` returns None for offline users and `gateway_call(None, ...)` fails, and one failure stops the loop for everyone after it. Fix: skip the sender, send offline members to the push service, and do not let one failed gateway call abort the rest (timeouts, collect errors).
5. **Delivers before storing.** A recipient can get a message that is later lost. Fix: same order as 1.

How I would verify: unit tests with a fake store and fake gateways: (a) make the insert raise and assert no ack was sent, (b) call send twice with the same client_msg_id and assert one stored row and the same seq, (c) two conversations get independent seq starting at 1, (d) an offline member goes to push and the other members still get the message. These are the same checks as the lab's steps 1, 2 and 5.

**Follow-ups:**
- How would you test the restart case? (Store seq 1-5, create a fresh service, send again: it must return 6, not 1.)
- Where would you add metrics? (send latency to ack, store write errors, deliveries vs pushes, dedupe hits.)
