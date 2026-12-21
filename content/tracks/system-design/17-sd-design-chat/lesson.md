---
id: sd-design-chat
title: "Design a chat app (WhatsApp-like)"
track: system-design
level: 3
minutes: 75
prerequisites: [sd-queues-async, sd-databases-at-scale, sd-consistency-cap, sd-reliability]
skills: [websocket-gateways, connection-registry, message-ordering, idempotent-send, read-receipts, offline-sync, presence-heartbeat, wide-row-storage]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Design WhatsApp" is one of the most asked system design questions, at product
companies in Bengaluru and at big tech alike. It looks simple (send a text, show
it on the other phone) but it tests almost everything from this track at once:
long-lived connections instead of request/response, a store that takes tens of
thousands of writes a second, ordering without a global clock, retries that must
not create duplicates, users who go offline in a metro tunnel and come back, and
servers that die with 100,000 people connected to them. An interviewer can push
in any direction from here. This lesson walks the full 45-minute round once, with
real numbers, and in the lab you build the core: per-conversation sequence
numbers, deduped retries, unread counts and presence with a timeout.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of an old-style **post office with telephone
booths**. Every customer who wants to chat walks into a **booth** and keeps the
line open (the booth is one of many in one of several **post office buildings**).
At the front desk there is a **big register** that says which booth each person
is sitting in right now. Every conversation has its own **numbered ledger**: the
clerk writes each letter on the next numbered line (1, 2, 3...) and never skips
back. When you hand in a letter, you put **your own slip number** on it. If you
hand in the same slip twice (because you were not sure the clerk took it), the
clerk sees the slip number and just tells you the line it is already on. A
**messenger boy** carries each new letter to the booth of the person it is for.
If that person has left the building, the clerk drops a **postcard at their
home** ("you have a letter waiting"). When they come back, they say "the last
line I saw in my ledger with Ravi was 2" and the clerk reads out everything from
line 3 on. A **bell** rings in each booth every few seconds; if a booth stays
silent for 30 seconds, the register marks that person as gone.

- booth with an open line = a **WebSocket connection** (one long-lived TCP connection, both sides can send)
- post office building = a **gateway server** (holds about 100,000 open connections)
- the register at the front desk = the **connection registry** (user -> gateway, kept in Redis)
- numbered ledger per conversation = the **per-conversation sequence number** (seq: gives the order)
- your own slip number = the **client message id** (lets the server spot a retry and drop the copy)
- messenger boy = **routing** from the chat service to the recipient's gateway
- postcard at home = a **push notification** through FCM (Android) or APNs (iPhone)
- "the last line I saw was 2" = **sync by last seen seq** (how an offline phone catches up)
- bell every few seconds = the **heartbeat**; 30 s of silence = **presence timeout** (shown as offline)
- ticks on a letter = **receipts**: sent (stored), delivered (reached the phone), read (opened)

Ways to get a new message to the phone:

```
transport          how it works                                       catch
-----------------  -------------------------------------------------  ------------------------------------------
short polling      phone asks "anything new?" every N seconds         delay up to N s, millions of empty requests
long polling       phone asks, server holds the request until a       one HTTP request per message, constant
                   message comes or ~30 s pass                         reconnect churn, headers on every message
WebSocket          one TCP connection stays open, both sides push     servers hold state: you need a registry
                   small frames                                       and a reconnect story        (default)
SSE                server pushes over one HTTP response; phone         one-way only; fine for a feed, odd for chat
                   sends with normal POSTs
push (FCM / APNs)  the phone OS keeps one channel for all apps        for waking a closed app, small payload
                                                                       (4 KB), not the main delivery path

receipt     meaning                                       who triggers it
---------   --------------------------------------------  -----------------------------------------
sent        the server has stored the message (1 tick)    chat service, after the write succeeds
delivered   the recipient's phone has it (2 ticks)        recipient's app acks the seq it received
read        the recipient opened the chat (blue ticks)    recipient's app sends "read up to seq N"
```

🎬 **What the system does, step by step.** Ravi and Anu chat in conversation
`c42`. Ravi's phone is connected to gateway `gw-3`, Anu's to `gw-7`. Heartbeat
every 10 s, timeout 30 s. Clock in seconds.

```
event                                          state after it
---------------------------------------------  ---------------------------------------------------------------
t=0   Ravi opens app, WebSocket to gw-3        registry: ravi->gw-3
t=1   Anu opens app, WebSocket to gw-7         registry: ravi->gw-3, anu->gw-7
t=5   Anu's heartbeat                          last_beat: anu=5
t=10  Ravi sends "Lunch at 1?" (slip r-1)      c42 next_seq 1->2 | ledger c42: [1 ravi "Lunch at 1?"]
                                               seen: (c42,ravi,r-1)->1
t=10  server acks Ravi: seq 1                  Ravi's screen: "Lunch at 1?" with 1 tick (sent)
t=10  registry says anu->gw-7, gw-7 pushes it  Anu's phone has seq 1 | Anu's last_seq=1
t=10  Anu's phone acks "delivered 1"           delivered_upto anu=1 -> Ravi sees 2 ticks
t=15  Anu's heartbeat                          last_beat: anu=15
t=16  Ravi sends "Meghana?" (slip r-2)         c42 next_seq 2->3 | ledger: [1, 2 ravi "Meghana?"]
                                               seen: r-1->1, r-2->2
t=16  ack to Ravi is lost (he is in a lift)    Ravi's screen: "Meghana?" with a clock icon (not confirmed)
t=16  gw-7 pushes seq 2, Anu acks              Anu's last_seq=2, delivered_upto anu=2
t=19  Ravi's phone retries slip r-2            seen has (c42,ravi,r-2) -> return seq 2, store NOTHING
                                               ledger still [1, 2] | next_seq still 3
t=19  ack to Ravi: seq 2                       Ravi's screen: "Meghana?" with 2 ticks
t=20  Anu opens the chat: read up to 2         read_upto anu=2 -> Ravi sees blue ticks | unread anu=0
t=25  Anu's heartbeat (her last one)           last_beat: anu=25
t=30  Anu enters the metro, no network         nothing changes yet: registry still anu->gw-7
t=54  check presence: 54-25=29 < 30            anu still online
t=55  check presence: 55-25=30, not < 30       anu OFFLINE | registry: ravi->gw-3 (anu removed)
t=60  Ravi sends "Leaving now" (slip r-3)      c42 next_seq 3->4 | ledger: [1, 2, 3 ravi "Leaving now"]
t=60  registry has no anu                      push service -> FCM: "New message from Ravi" | unread anu=1
t=90  Anu leaves the metro, reconnects         registry: ravi->gw-3, anu->gw-2 (a different gateway is fine)
      to gw-2, says "c42 last_seq=2"
t=90  sync(c42, after_seq=2)
        round 1: seq 3 "Leaving now"           Anu's phone: [1, 2, 3] | Anu's last_seq=3
        round 2: no seq 4 in the ledger        loop stops
t=90  Anu's phone acks "delivered 3"           delivered_upto anu=3 -> Ravi sees 2 ticks on "Leaving now"
```

What if the phone retried without a client message id? The server could not
tell a retry from a new message, so at t=19 it would store "Meghana?" again as
seq 3, Anu would see it twice, and her unread badge would count a message nobody
meant to send.

## Learn

### 1. Requirements (first 5 minutes)

Ask, then write down what you agreed:

1. **Functional:** 1:1 chat and small groups (cap at 256 members for this
   design); text messages; sent / delivered / read ticks; works when the phone was
   offline; push notification when the app is closed; online / last seen.
2. **Out of scope** (say it out loud): voice and video calls, payments, stories,
   search inside messages. Media (photos) only as "upload to object storage, send
   a link" (lesson 12).
3. **Non-functional:** a message reaches an online friend in under about 500 ms;
   never lose a message the server acked; no duplicates on screen; order inside a
   conversation is the same on every phone; available more than consistent for
   presence (a wrong "online" dot is harmless).

### 2. Estimates (5 minutes, all estimates)

1. **Messages:** 50 million DAU x 40 messages a day = 2 billion messages a day.
   Average: `2,000,000,000 / 86,400 = 23,148 per second`, call it 23k/s. Peak
   (evenings, New Year's midnight) at 3x: about **70k messages/s**.
2. **Storage:** 100 bytes of text plus about 100 bytes of ids, seq, timestamps and
   status = 200 bytes. `2e9 x 200 B = 400 GB a day`. With 3 replicas, 1.2 TB a day;
   a year of raw data is `400 GB x 365 = 146 TB` before replication.
3. **Connections:** if 30% of DAU are online at the evening peak, that is 15
   million open WebSockets. Plan 100,000 per gateway box (a safe design number;
   WhatsApp reported about 2 million on one tuned server back in 2012):
   `15,000,000 / 100,000 = 150 gateways`, about 225 with 50% headroom so a whole
   zone can fail.
4. **Bandwidth is small:** `70,000 x 200 B = 14 MB/s`. The hard parts are the
   connection count and the write rate, not bytes.
5. **Heartbeats are not small:** 15 million phones pinging every 10 s =
   1.5 million pings a second. They must end at the gateway and never touch a
   database.

### 3. API

Most traffic is frames on the WebSocket (JSON here, protobuf in real life):

```
phone -> server   {"type":"send", "conv":"c42", "client_msg_id":"r-1", "body":"Lunch at 1?"}
server -> phone   {"type":"sent", "client_msg_id":"r-1", "seq":1, "ts":1766300000}
server -> phone   {"type":"msg",  "conv":"c42", "seq":1, "from":"ravi", "body":"Lunch at 1?"}
phone -> server   {"type":"ack",  "conv":"c42", "seq":1}          (delivered)
phone -> server   {"type":"read", "conv":"c42", "seq":2}          (read up to 2)
phone -> server   {"type":"ping"}                                 (heartbeat)
```

Plus a few REST calls: `GET /v1/conversations/c42/messages?after_seq=2&limit=100`
(sync), `POST /v1/conversations` (create a group), `POST /v1/devices` (register a
push token).

### 4. Data model

```
messages            PRIMARY KEY ((conv_id, bucket), seq)    bucket = seq / 100000
                    columns: sender, client_msg_id, body, created_at
user_conversations  PRIMARY KEY (user_id, conv_id)
                    columns: last_read_seq, last_delivered_seq, muted
conversations       conv_id, type (1:1 or group), members, created_at
devices             user_id -> list of push tokens (FCM / APNs)
Redis               conn:{user_id} -> "gw-7"  (set on connect, deleted on disconnect or
                    heartbeat timeout; a 5-minute TTL cleans up after a dead gateway)
```

The messages table is a **wide row** store (Cassandra or ScyllaDB): all messages
of one conversation sit together on disk, sorted by seq, so "give me c42 after
seq 2" is one sequential read. The bucket stops a 5-year-old family group from
growing one partition forever (a common rule of thumb is to keep a Cassandra
partition under about 100 MB; 100,000 messages x 200 B = 20 MB). Discord uses
the same shape (channel id plus a time bucket) and wrote about moving from
Cassandra to ScyllaDB in 2023.

### 5. High-level design

Phone -> L4 load balancer -> **gateway** (holds WebSockets, answers pings) ->
**chat service** (dedupe, seq, store, route) -> **message store** (Cassandra).
Beside them: the **registry** (Redis), the **presence service**, the **push
service** (FCM / APNs) and **object storage** for media.

### 6. Deep dive: one message end to end

1. Ravi's app sends a `send` frame on its WebSocket to gw-3.
2. gw-3 forwards it to the chat service instance that **owns** c42. Ownership
   comes from consistent hashing on conv_id (lesson 07), so one instance hands out
   seq numbers for c42 and writes them in order.
3. The owner checks the dedupe key `(c42, ravi, r-1)`. Seen before: return the old
   seq, stop.
4. New: assign `seq = next_seq` (1), write the row with QUORUM (2 of 3 replicas).
5. Only after the write succeeds, send `sent` back to Ravi (1 tick). Ack after
   storing, never before, or a crash loses an acked message.
6. Look up the other members (Anu) and the registry: `anu -> gw-7`.
7. Call gw-7, which writes the `msg` frame to Anu's socket.
8. Anu's phone sends `ack seq 1`; the chat service updates `last_delivered_seq`
   and forwards a receipt to Ravi (2 ticks).
9. No registry entry, or gw-7 does not answer: hand the message to the push
   service. Either way the message is safe in the store.

Latency check: with users in India and servers in Mumbai, Bengaluru to Mumbai is
about 20-30 ms round trip, so steps 1-7 fit well under 200 ms.

### 7. Ordering, retries and receipts

1. **Why not timestamps?** Phone clocks are wrong, and two servers' clocks
   differ by milliseconds. A per-conversation seq from one owner is simple and
   every phone shows the same order. Order across different chats does not matter.
2. **The race with a shared counter.** If any server could `INCR seq:c42` in Redis
   and then write, sender A could get seq 5, sender B seq 6, B's write lands first,
   and a phone syncing at that moment stores last_seq=6 and never sees 5. A single
   owner per conversation writes in seq order, which removes the race.
3. **Retries:** the phone keeps unacked messages in a local outbox and resends with
   the same client_msg_id. The server remembers dedupe keys for 24 hours (a Redis
   SET with TTL, or a unique index), which covers any realistic retry.
4. **Receipts cost nothing per message:** store one "read up to seq N" per user per
   conversation. Unread count = messages after that pointer sent by others. No
   per-message rows.

### 8. Offline users, sync and push

1. While offline, nothing is queued per user: the message sits once in the
   conversation's rows.
2. The push service sends a notification through FCM or APNs using the stored
   device token (payload at most 4 KB). If FCM answers `UNREGISTERED` or APNs
   answers 410, delete the token.
3. On reconnect the phone sends its last seq per conversation (or one "changes
   since" call against `user_conversations`) and pulls the gap, oldest first, in
   pages of 100.
4. History choice: WhatsApp keeps a message on the server only until it is
   delivered (and drops undelivered ones after 30 days); Telegram-like or
   Slack-like apps keep history on the server forever. Ask which one they want: it
   decides whether you store days of messages or years (146 TB a year here).

### 9. Groups, presence and encryption

1. **Groups:** store the message once, deliver it to each online member's gateway
   and push to the rest. A 256-member group turns 1 send into 255 deliveries, still
   fine. Very large channels (100,000 members) switch to pull, like a news feed
   (lesson 19).
2. **Presence:** the gateway sees the heartbeats and only reports changes
   ("anu went offline") to the presence service, which tells only the people who
   have a chat with Anu open. Do not show presence in big groups.
3. **End-to-end encryption:** with the Signal protocol (WhatsApp since 2016),
   phones encrypt for each recipient device; the server stores and routes bytes it
   cannot read. Push payloads then carry no plain text, and server-side search
   becomes impossible. Mention it, do not draw the key exchange.

### 10. Failures

| What fails | Effect | Recovery |
|---|---|---|
| A gateway dies | 100k sockets drop; frames in flight are lost | phones reconnect with backoff plus random jitter (1 s, 2 s, 4 s...) to any gateway, re-register, sync by last seq; until then, sends to the dead gateway fail fast and go to push; nothing is lost because the store is the truth |
| All 100k reconnect at once | thundering herd on the new gateways | jitter, connection rate limits per gateway, extra headroom |
| Chat service owner dies | c42 has no owner for seconds | the hash ring moves c42; the new owner reads max seq from the store before accepting sends |
| One Cassandra node | none with RF=3 and QUORUM | hinted handoff and repair |
| Redis registry lost | routes unknown | gateways re-register their connected users; meanwhile messages go to push and sync |

### 11. Trade-offs

| Decision | Choice | Alternative | Why |
|---|---|---|---|
| Transport | WebSocket | long polling | one connection, low latency, cheap per message |
| Order | per-conversation seq | timestamps | clocks lie; order across chats does not matter |
| Store | Cassandra / ScyllaDB wide rows | sharded Postgres | 70k writes/s, append-mostly, reads by range |
| Delivery | at-least-once plus client id dedupe | exactly-once | exactly-once over a mobile network is not possible; dedupe makes it look so |
| Groups | push to members | members pull | small groups: push is cheap and fast |

### 12. How to talk about it in the round

Spend about 5 minutes on requirements and estimates, 10 on the API and data
model, 15 on the send flow and ordering, 10 on offline, groups and failures, and
keep 5 for wrap-up. Say these without being asked: "the store is the source of
truth, the socket is only a fast path"; "ack after the write"; "seq per
conversation from one owner"; "client message ids make retries safe"; "a gateway
crash costs a reconnect, not a message". Then name what you would build next:
media, multi-device, search.

## Do it
Open the lab: in Python you build the heart of the chat service. Per-conversation
sequence numbers, sync after a seq, idempotent retries with client message ids,
read pointers and unread counts, presence with a 30-second timeout, and the
online-vs-push split for a group message. Then you write the estimates.

## Check yourself
Take the quiz: messages-per-second and storage arithmetic, why seq beats
timestamps, what a retry needs, and what happens when a gateway dies.

## Interview angle
Interviewers listen for four things here: you ack only after the message is
stored, you give each conversation its own sequence and make retries idempotent,
you know offline phones catch up by "last seen seq" and get a push to wake them,
and you have a calm answer for "a gateway with 100,000 users just died". Back it
with the numbers: 23k messages/s average, about 70k at peak, 400 GB a day, 150
gateways.
