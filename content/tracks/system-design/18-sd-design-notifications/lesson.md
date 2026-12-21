---
id: sd-design-notifications
title: "Design a notification system"
track: system-design
level: 3
minutes: 75
prerequisites: [sd-queues-async, sd-rate-limiting, sd-api-design, sd-reliability]
skills: [notification-pipeline, provider-failover, retry-backoff, dead-letter-queue, idempotency-keys, quiet-hours, frequency-capping, push-sms-email]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every product sends notifications: the OTP that lets you log in, "your order is
out for delivery", the invoice email, the Diwali offer. Interviewers like this
question because the happy path is trivial (call an SMS API) and everything
around it is where systems break: a slow campaign blocks the OTPs, a retried
event sends "Order delivered" twice, an SMS provider goes down at 9 p.m., offers
wake people at 1 a.m., and the SMS bill for one campaign is four lakh rupees.
This lesson designs TiffinBox's notification service end to end, with the
numbers, and in the lab you build its rules engine: opt-outs, quiet hours in the
user's time zone, dedupe keys and a rolling marketing cap.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a **wedding invitation office**. Different
families (the order team, the login team, the marketing team) drop **request
slips** in the front box: "tell Anu her order is on the way". A **clerk** reads
each slip and checks a **rule book**: Anu said "no SMS for offers", Anu lives in
Bengaluru so no offer calls after 10 p.m., and Anu already got 3 offers this hour.
The clerk keeps a **register of slips already done**, so if the same slip comes
twice it is thrown away. Approved slips go into **separate trays**: a red tray for
urgent (OTPs), a blue tray for normal (order news), a big grey tray for bulk
(offers). **Couriers** take letters from the trays. Each courier works with
outside companies: two **phone companies** for SMS, the **Google and Apple
mailrooms** for app alerts, a **post company** for email. If one phone company
keeps failing, the courier switches to the other. A letter that fails 4 times
goes into a **problem box** for a person to look at.

- request slip = an **event** from another service (`POST /v1/notifications`)
- clerk with the rule book = the **rules engine** (prefs, quiet hours, dedupe, caps)
- register of slips already done = **dedupe keys** (remembered for 24 hours)
- red / blue / grey trays = **queues per priority and channel** (OTP never waits behind offers)
- couriers = **channel workers** (read a queue, call a provider)
- phone companies, mailrooms, post company = **providers**: SMS gateways, FCM / APNs, an email service
- switching phone company = **provider failover** (circuit breaker opens on provider A)
- trying again after 1 s, 2 s, 4 s = **retry with exponential backoff**
- problem box = the **dead-letter queue** (DLQ)
- the reply card from the phone company = a **delivery report** (DLR: delivered or failed)

Channels and priorities:

```
channel   reaches                          cost per message (estimate)   speed        best for
--------  -------------------------------  ----------------------------  -----------  -------------------------
push      phones with the app + permission  free (FCM, APNs)              seconds      order updates, offers
sms       any phone, no app needed          ~Rs 0.10-0.25                 seconds      OTP, payment problems
email     anyone with an address            ~$0.10 per 1,000 (AWS SES)    seconds-min  invoices, receipts
in_app    only when the app is open         free (your own database)      instant      the bell icon inbox

priority   example                      quiet hours   opt-out allowed       cap        queue
---------  ---------------------------  ------------  --------------------  ---------  ------------------------
critical   OTP, payment failed          ignored       no                    no         own fast lane, 2 providers
normal     order picked up, delivered   ignored       per channel           no         normal lane
marketing  Diwali sale, new restaurant  respected     yes, per channel      3 / hour   bulk lane, rate-limited
```

🎬 **What the system does, step by step.** One Diwali evening for Anu
(user u42, Bengaluru, IST). Her prefs: language `en`, marketing SMS turned off.
Rules: quiet hours 22:00-08:00, dedupe window 24 h, marketing cap 3 per rolling
hour. Retries: 4 attempts, backoff 1 s, 2 s, 4 s.

```
event (IST)                                     state after it
----------------------------------------------  ---------------------------------------------------------------
19:00  campaign event "diwali" for u42,          dedupe: new | quiet? no | cap: 0 in last hour -> send
       channels push + sms                       sms opted out -> q_bulk_push: [diwali/u42]
                                                 sent_keys: camp:diwali:u42=19:00 | mlog u42: [19:00]
19:00  push worker -> FCM: 200 OK                q_bulk_push: [] | status diwali/u42: SENT
19:20  "flash sale" event                        mlog u42: [19:00, 19:20] | SENT
19:40  "new restaurant" event                    mlog u42: [19:00, 19:20, 19:40] | SENT
19:50  "weekend combo" event                     3 marketing sends in the last 60 min -> DROPPED (capped)
                                                 mlog unchanged (a dropped event does not count)
20:05  order TB-1001 "out for delivery",         dedupe: new -> q_push: [ofd/u42], q_inapp: [ofd/u42]
       key order:TB-1001:ofd                     sent_keys + order:TB-1001:ofd=20:05
20:05  order service retries the same event      key seen 0 min ago (< 24 h) -> DUPLICATE, nothing queued
22:30  "late night biryani" offer                local 22:30 is in quiet hours -> HELD (sent 08:00 tomorrow)
23:10  OTP 7731 (critical), channel sms          ignores quiet hours and caps -> q_otp_sms: [otp/u42]
23:10  sms worker, attempt 1 -> provider A       HTTP 503 | A failures in a row: 1 | retry in 1 s
23:10  attempt 2 (+1 s) -> provider A            HTTP 503 | A failures: 2 -> circuit OPEN, use provider B
23:10  attempt 3 (+2 s) -> provider B            HTTP 200, id B-998 | status SENT, waiting for DLR
23:10  provider B DLR webhook                    status DELIVERED (a few seconds after the event)
23:15  invoice email, receiving mail server keeps
       answering "try again later"
         attempt 1                               SMTP 4xx (temporary) | retry in 1 s
         attempt 2 (+1 s)                        4xx | retry in 2 s
         attempt 3 (+2 s)                        4xx | retry in 4 s
         attempt 4 (+4 s)                        4xx | attempts = 4 = max -> stop
         move to DLQ                             dlq: [invoice/u42] | alert if DLQ grows
```

What if the OTP shared one queue with the Diwali campaign? The 2 million offers
queued at 19:00 would sit ahead of Anu's OTP, it would arrive 10 minutes later,
after its 5-minute expiry, and she could not log in.

## Learn

### 1. Requirements

1. **Functional:** other services (orders, auth, payments, marketing) send a
   notification with one API call; channels push, SMS, email, in-app; templates in
   several languages; user preferences and opt-outs; scheduled and bulk campaigns;
   delivery status per message.
2. **Non-functional:** OTPs reach the provider in under 1-2 seconds; order updates
   in a few seconds; campaigns may take minutes. Never send the same thing twice
   because of a retry; never lose a critical message; survive a provider outage.
3. **Out of scope:** building our own SMS gateway, the campaign targeting UI.

### 2. Estimates and cost (TiffinBox, all estimates)

1. **Normal day:** 200,000 orders x 5 updates x 2 channels (push + in-app) =
   2 million notifications a day, about 23 per second average. Plus about 100,000
   OTPs a day.
2. **Diwali campaign:** one push to all 2,000,000 users within 10 minutes:
   `2,000,000 / 600 s = 3,333 per second`. That is the peak to design for.
3. **Workers (Little's law):** calls in flight = rate x time per call. FCM call
   ~200 ms: `3,333 x 0.2 = 667` calls in flight. With async HTTP clients that is a
   handful of worker processes, not 667 machines (HTTP/2 carries many requests on
   one connection).
4. **Cost:** push is free. The same campaign by SMS at about Rs 0.20 each:
   `2,000,000 x 0.20 = Rs 4,00,000` (four lakh). By email at about $0.10 per 1,000
   (AWS SES list price): about $200. Say this out loud: the channel choice is a
   money decision, so offers go by push and email, SMS is kept for OTPs and
   problems.

### 3. API

```
POST /v1/notifications            (called by other services)
{ "user_id": "u42", "category": "order_update", "template": "order_update",
  "params": {"order_id": "TB-1001", "status": "out for delivery"},
  "channels": ["push", "in_app"], "dedupe_key": "order:TB-1001:ofd", "send_at": null }
-> 202 Accepted  {"notification_id": "n_8f2c"}

GET  /v1/notifications/n_8f2c     -> per channel: QUEUED, SENT, DELIVERED, FAILED
PUT  /v1/users/u42/notification-prefs
POST /v1/campaigns                (segment, template, send window)
```

Return 202, not 200: the call only means "accepted into the queue". The caller
must always pass a `dedupe_key` built from its own facts (`order:TB-1001:ofd`),
not a random id, so its retries collapse into one.

### 4. Data model

```
templates      (template_id, lang, channel, body, version, dlt_template_id)
user_prefs     (user_id, lang, tz, opted_out {category -> channels}, quiet_hours)
devices        (user_id, platform, push_token, updated_at)
notifications  (id, user_id, category, channel, status, provider, provider_msg_id,
                attempts, created_at, sent_at, delivered_at)   -- the delivery log
Redis          dedupe:{key} SET NX EX 86400 ; mcap:{user} sorted set of send times
```

### 5. High-level design and one event end to end

1. The order service calls `POST /v1/notifications`. The API validates it, writes it
   to a Kafka topic and returns 202.
2. The **rules engine** consumes the topic. It loads prefs (cached), checks the
   dedupe key, opt-outs, quiet hours (held events go to a scheduler that releases
   them at 08:00 local) and the marketing cap, then renders the template in the
   user's language.
3. It writes one row per channel into `notifications` (status QUEUED) and puts a
   job on the right queue: `otp_sms`, `normal_push`, `bulk_push`, `email`... One
   queue per channel and priority, so a slow lane cannot block a fast one.
4. **Channel workers** pull jobs and call a **provider adapter** (one small class per
   provider with the same `send()` signature).
5. On success: status SENT plus the provider's message id. Later a **delivery
   report** webhook (SMS DLR, email bounce, APNs feedback) moves it to DELIVERED or
   FAILED.
6. Errors: retry with backoff; after the last attempt, the job goes to the
   **dead-letter queue**.

### 6. Providers, retries and failover

1. **Two kinds of errors.** Retry the temporary ones: timeouts, HTTP 429, 5xx,
   SMTP 4xx. Never retry the permanent ones: invalid number, SMTP 5xx hard bounce,
   FCM `UNREGISTERED` or APNs 410 (delete that token).
2. **Backoff:** 1 s, 2 s, 4 s, 8 s, plus random jitter, then the DLQ. Without jitter,
   10,000 failed jobs retry in the same second and knock the recovering provider
   over again.
3. **Failover:** keep two SMS providers. A circuit breaker (lesson 14) per provider
   counts recent failures; when it opens, OTPs go to provider B at once. An OTP
   expires in 5 minutes, so waiting for A to recover is not an option.
4. **Duplicates you cannot fully stop:** a worker can crash after the provider
   accepted the SMS but before it marked the row SENT; the job is redelivered and
   sends again. Delivery is at-least-once. Check the row's status before sending
   (a worker-side idempotency check), pass your notification id to providers that
   accept a client reference, and accept that a rare duplicate OTP is harmless.

### 7. India-specific: SMS rules (DLT)

Under TRAI's TCCCPR 2018 rules, a business that sends commercial SMS in India
must register on a telecom operator's **DLT** (distributed ledger) platform: the
company as a principal entity, its sender headers (like `TFNBOX`) and **every
message template**, with placeholders for the variable parts. Operators scrub
each SMS against the registered templates, and a message that does not match is
blocked. Promotional SMS may only go out between 10:00 and 21:00. In the design
this means: templates live in our store with their DLT template id, the SMS
adapter sends that id with every message, and a new template needs registration
days in advance, not minutes before the Diwali campaign. (Email has its own: since
2024 Gmail requires bulk senders to set up SPF, DKIM, DMARC and one-click
unsubscribe.)

### 8. Preferences, quiet hours, caps, language

1. **Opt-outs per category and channel**, never global: Anu can turn off offer
   SMS and still get her order updates. OTPs cannot be turned off.
2. **Quiet hours in the user's own time zone.** Store the IANA zone
   (`Asia/Kolkata`) and convert at send time. 22:00-08:00 wraps past midnight, so
   the test is `hour >= 22 OR hour < 8`, not AND (the lab's step 3).
3. **Frequency cap** for marketing: at most 3 per user per rolling hour (and maybe
   10 a week), counted with a Redis sorted set of send times. Count only messages
   actually sent.
4. **Language:** pick the template for the user's language, fall back to English.
   Templates are versioned, so a changed text does not break events already queued.

### 9. Delivery tracking and metrics

Statuses QUEUED -> SENT -> DELIVERED / FAILED per channel. Track per provider:
send latency, error rate by code, DLR delivery rate, cost per day; per queue:
depth and age of the oldest job (an OTP queue older than 5 seconds is a page).
Note that FCM's "200 OK" means accepted by Google, not shown on the screen.

### 10. Failures and trade-offs

| What fails | Effect | Design answer |
|---|---|---|
| SMS provider A down | OTPs fail | circuit breaker, provider B for critical traffic |
| Campaign floods the system | OTPs stuck behind offers | separate queues and workers per priority, rate-limit the bulk lane |
| Producer retries an event | double "Order delivered" | caller-built dedupe_key, `SET NX` for 24 h |
| Worker crash mid-send | rare duplicate | status check before send, provider client reference |
| Rules engine down | events pile up in Kafka | nothing lost; consumers catch up; alert on lag |
| Stale push tokens | wasted calls, errors | delete on `UNREGISTERED` / 410 |

| Decision | Choice | Alternative | Why |
|---|---|---|---|
| Intake | async (202 + Kafka) | synchronous send | callers never wait on providers; spikes are absorbed |
| Queues | per channel and priority | one shared queue | OTP latency is isolated from campaigns |
| Dedupe | key from the caller's facts | random request id | only a fact-based key makes retries identical |
| Night offers | hold until 08:00 | drop | holding keeps the campaign's reach; dropping is simpler |
| SMS | two providers | one | an outage of one cannot block logins |

### 11. How to talk about it in the round

Lead with the pipeline: API (202) -> Kafka -> rules engine -> per-channel,
per-priority queues -> workers -> provider adapters -> delivery reports. Then
spend your deep-dive minutes on the three things interviewers probe: priority
isolation ("an OTP never waits behind a campaign"), idempotency ("the caller sends
a dedupe key built from facts; we remember it 24 hours"), and provider failure
("retry temporary errors with jittered backoff, fail over critical traffic, DLQ
the rest"). Close with cost (SMS vs push in rupees) and India's DLT rule: it shows
you have shipped this for real.

## Do it
Open the lab: in Python you build the dispatcher's plan(): templates with a
language fallback, opt-outs that never block an OTP, quiet hours in the user's
own time zone, 24-hour dedupe keys and a rolling cap of 3 offers an hour. Then you
size the Diwali campaign.

## Check yourself
Take the quiz: campaign rate and worker math, which errors to retry, why separate
queues, quiet hours across midnight, and what DLT means for SMS in India.

## Interview angle
A strong answer is not "call Twilio". It shows an async pipeline with a 202,
separate lanes so OTPs never wait, a dedupe key so retries are harmless, retries
with backoff and a DLQ, two SMS providers with failover, user preferences and
quiet hours in local time, and a cost estimate that explains why offers go by push.
