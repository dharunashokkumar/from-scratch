---
id: sd-api-design
title: API design
track: system-design
level: 2
minutes: 50
prerequisites: [sd-rate-limiting, sd-caching, net-http1]
skills: [rest-api-design, http-methods, http-status-codes, idempotency-keys, cursor-pagination, api-versioning, api-auth, grpc-graphql-websockets]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
In almost every design round there is a moment where the interviewer says
"OK, show me the API". Many candidates then write `POST /createOrder` and move
on. The interviewer was waiting for something else: which calls are safe to
retry, what the client sees when something goes wrong, how a list of a million
orders comes back without melting the database, and what happens when a phone
on a bad 4G network sends the same "pay" request twice. An API is a promise to
every app that calls it, and a bad promise is very hard to take back once
thousands of phones depend on it. This lesson gives you the rules (methods,
status codes, errors, paging, idempotency, versioning, auth), the trade-offs,
and in the lab you build a small orders API that gets all of them right.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of the railway reservation counter at
Bengaluru City station. You fill a **printed form** and push it through the
window. The **clerk** checks the form, books the seat, and hands back a
**ticket with a PNR number**; with that PNR you can ask about your booking any
time later. If your form is torn or unreadable, the clerk pushes it back. If
it is readable but you asked for 9 berths on one form, the clerk refuses that
too. Every form has a **serial number printed at the top**. If the window
shutter comes down before you see your ticket and you hand in the same form
again, the clerk looks up the serial number and gives you the **same ticket**,
not a second booking. To read the long list of today's bookings, the clerk
gives you 2 lines at a time and a **bookmark slip** that says "continue after
PNR 42", instead of saying "page 2".

- counter rules printed on the wall = the **API contract** (which requests exist and what they answer)
- the printed form = the **request** (method + URL + headers + JSON body)
- "book a seat" vs "ask about a booking" = **POST** (creates something) vs **GET** (only reads)
- ticket with a PNR = **201 Created** plus a **Location** header (`/orders/41`): where to find it later
- torn, unreadable form = **400 Bad Request** (the server could not even read it)
- readable form with 9 berths = **422 Unprocessable Content** (read fine, values break the rules)
- "no such PNR" = **404 Not Found**
- no ID card shown = **401 Unauthorized**; ID shown but it is not your booking = **403 Forbidden**
- "window closed, come back in 5 minutes" = **429 Too Many Requests** or **503** with `Retry-After`
- serial number on the form = the **Idempotency-Key** header (same key = same booking, never two)
- bookmark slip "after PNR 42" = a **cursor** (keyset pagination); "page 2" = **offset** pagination

The request types (HTTP methods) and what a retry does:

```
method   plain meaning                     safe?  idempotent?  retry after a timeout
-------  --------------------------------  -----  -----------  -------------------------------------
GET      read it                           yes    yes          always fine
HEAD     read only the headers             yes    yes          always fine
PUT      put THIS whole thing at this URL  no     yes          fine: same end state
DELETE   remove it                         no     yes          fine: second call finds it gone (404)
PATCH    change some fields                no     usually not  fine only for "set x=5", not "add 1"
POST     create / do an action             no     NO           can create a duplicate, needs a key
```

`safe` = does not change anything on the server. `idempotent` = sending it
twice leaves the server in the same state as sending it once.

🎬 **What the system does, step by step.** Ravi's TiffinBox app talks to the
orders API. Orders table starts empty except order 40 from yesterday (so new
ids start at 41). Keys are kept for 24 hours.

```
event                                          state after it                                    answer to the app
---------------------------------------------  ------------------------------------------------  -----------------------------
t=0   POST /orders {thali,1}  Key: k1          orders: [40, 41 thali]                            201, Location: /orders/41
                                               keys: {k1 -> order 41, body hash h1}
      (answer lost: the phone entered a lift, app waits 10 s, times out)
t=10  POST /orders {thali,1}  Key: k1 (retry)  k1 found, body hash h1 == h1: insert nothing      201 replay, /orders/41
                                               orders: [40, 41]  keys: {k1 -> 41}
t=12  POST /orders {thali,5}  Key: k1 (bug)    k1 found, body hash h2 != h1: refuse               422 idempotency_key_reused
                                               orders: [40, 41]  (unchanged)
t=20  POST /orders {idli,2}   Key: k2          orders: [40, 41, 42 idli]                         201, /orders/42
                                               keys: {k1 -> 41, k2 -> 42}
t=21  POST /orders {vada,1}   no key           orders: [40, 41, 42, 43 vada]  keys unchanged     201, /orders/43
t=22  POST /orders {dosa,qty:"2"} Key: k3      qty is a string: rule broken, nothing stored,     422 validation_failed
                                               k3 NOT stored (a fixed retry may reuse k3)
t=23  POST /orders {"item": "dosa", "qty":     body is not JSON at all                           400 bad_json
                   (cut off)
t=30  GET /orders?limit=2                      reads limit+1 = 3 rows, newest first: [43, 42, 41]  200, items [43, 42],
                                               3 > 2, so there is a next page                     next_cursor = "after 42"
t=31  POST /orders {poori,1}  Key: k4          orders: [40, 41, 42, 43, 44 poori]                201, /orders/44
t=32  GET /orders?limit=2&cursor=after 42      WHERE id < 42 ORDER BY id DESC LIMIT 3: [41, 40]  200, items [41, 40],
                                               only 2 rows came back: this is the last page       next_cursor null
      (OFFSET 2 here would return [42, 41]: order 42 shown twice, because 44 pushed everything down)
t=33  GET /orders/99                           no row 99                                          404 not_found
```

What if the app retries `POST /orders` at t=10 without an Idempotency-Key? The
server inserts a second thali (order 42), the kitchen cooks two lunches, and
the customer's UPI account is charged twice for one meal.

## Learn

### 1. Resources and URLs

An API built in the **REST** style is organised around **resources**: nouns
the client can read and change. A URL names a resource, the HTTP method says
what to do with it.

```
GET    /orders                 list orders (paged)
POST   /orders                 create an order
GET    /orders/41              one order
PATCH  /orders/41              change some fields (e.g. delivery note)
DELETE /orders/41              cancel / remove
GET    /restaurants/7/menu     the menu that belongs to restaurant 7
POST   /orders/41/refunds      create a refund that belongs to order 41
```

Rules that keep URLs boring and predictable:
1. Nouns, plural: `/orders`, not `/getOrders` or `/createOrder`.
2. Ids in the path for one item (`/orders/41`); options in the query string
   (`?status=delivered`).
3. Nest at most one level (`/restaurants/7/menu`). Deeper nesting makes long,
   fragile URLs.
4. An action that is not create/read/update/delete becomes a resource too:
   "refund this order" is `POST /orders/41/refunds`, which creates a refund.
5. Use ids the client cannot guess when the data is private. `/orders/41`
   with numbers counting up lets anyone try `/orders/42`; you must check
   ownership on every request anyway, and many teams also use random ids.

### 2. Methods: safe and idempotent

Two words decide what a client, a proxy or a load balancer may do on its own:

1. **Safe**: the request does not change server state. GET and HEAD are safe.
   Caches and browsers may send them again or early (prefetch).
2. **Idempotent**: sending it N times leaves the same state as sending it once.
   GET, HEAD, PUT and DELETE are idempotent. `PUT /users/7/phone {"phone": "98..."}`
   twice still leaves one phone number. `DELETE /orders/41` twice: the first
   deletes, the second finds nothing (it may answer 404, but the state is the same).
3. **POST is not idempotent.** Two `POST /orders` make two orders.
4. **PATCH is usually not.** `{"qty": 3}` (set) is idempotent; an "add 1 to
   qty" style patch is not. Treat PATCH as non-idempotent unless you designed it.

Why this matters in a design round: retries. Networks drop answers. Mobile
apps, SDKs, gateways and service meshes all retry. Retrying an idempotent call
is free; retrying POST needs the idempotency key from section 6.

### 3. Status codes that matter

You do not need all 60. You need these, and the difference between pairs that
look alike:

| Code | Name | Use it when |
|---|---|---|
| 200 | OK | a GET, or an update that returns the resource |
| 201 | Created | a POST created something; add `Location: /orders/41` |
| 204 | No Content | success with nothing to return (often DELETE) |
| 400 | Bad Request | cannot parse: broken JSON, wrong type of query parameter |
| 401 | Unauthorized | no credentials or bad credentials ("who are you?") |
| 403 | Forbidden | known user, not allowed ("not your order") |
| 404 | Not Found | no such resource (also used instead of 403 to hide that it exists) |
| 409 | Conflict | clashes with current state: already cancelled, version mismatch, same idempotency key still being processed |
| 422 | Unprocessable Content | parsed fine, values break business rules (qty 0, empty item) |
| 429 | Too Many Requests | rate limit hit; send `Retry-After` |
| 500 | Internal Server Error | our bug; the client did nothing wrong |
| 503 | Service Unavailable | overloaded or in maintenance; may send `Retry-After` |

The rule behind them: **4xx = the client must change something before
retrying; 5xx = the server failed, the same request may work later.** Clients
and gateways decide whether to retry from the first digit, so a validation
error sent as 500 causes pointless retries, and a database outage sent as 400
makes clients give up on requests that would have worked.

### 4. One error format

Every error must have the same shape, so app developers write one error
handler. Our lab uses:

```json
{"error": {"code": "validation_failed", "message": "qty must be a whole number from 1 to 50"}}
```

The internet standard for this is **Problem Details**, RFC 9457
(`Content-Type: application/problem+json`), with fields `type`, `title`,
`status`, `detail` and `instance`. Whichever shape you pick:
1. A **stable machine code** (`validation_failed`) that apps branch on. The
   message is for humans and may change.
2. Which **field** was wrong, when there is one.
3. A **request id** (`"request_id": "req_8f2c..."`) that support can search in
   the logs (lesson 13).
4. Never a stack trace or SQL text: it tells attackers how your system works.

### 5. Pagination, filtering, sorting

Never return "all orders". TiffinBox has millions; one call would take seconds
and gigabytes. You return a **page** and a way to get the next one.

**Offset pagination**: `GET /orders?limit=20&offset=100000`, which becomes
`SELECT ... ORDER BY id DESC LIMIT 20 OFFSET 100000`.

1. Simple, and it allows "jump to page 50".
2. The database still walks and throws away the first 100,000 rows to return
   20. Page 5,001 costs 5,000 times more work than page 1.
3. Rows inserted while a user pages shift everything down: the trace above
   showed order 42 twice. Rows deleted shift everything up: a row is skipped.

**Cursor (keyset) pagination**: `GET /orders?limit=20&cursor=<opaque>`. The
cursor encodes "the last thing you saw", for example `{"before_id": 42}`, and
the query becomes `WHERE id < 42 ORDER BY id DESC LIMIT 21`.

1. With an index on `id`, the database jumps straight to 42 and reads 21 rows,
   on page 1 or page 50,000. Cost stays flat.
2. Inserts and deletes elsewhere do not shift the next page.
3. You cannot jump to page 50. For feeds, order history and infinite scroll
   nobody needs to.
4. Fetch `limit + 1` rows: if you got 21, there is a next page and you return
   20 plus a cursor; otherwise `next_cursor` is `null`.
5. Make the cursor **opaque** (base64 of a small JSON) so you can change what
   is inside later, and reject cursors you did not make with 400.

| | Offset | Cursor (keyset) |
|---|---|---|
| Cost of a deep page | grows with the offset | flat (index seek) |
| New rows while paging | repeats or skips items | stable |
| Jump to page N | yes | no |
| Total count | easy (but `COUNT(*)` is itself slow at scale) | usually not shown |
| Good for | admin tables with small data | feeds, order history, public APIs |

**Filtering and sorting**: `GET /orders?status=delivered&sort=-created_at`.
1. Allow-list the fields you filter and sort on. Each needs an index, or one
   curious client can trigger full table scans.
2. With a cursor and a sort that is not unique (two orders with the same
   `created_at`), put the sort value AND the id in the cursor:
   `WHERE (created_at, id) < ('2026-12-21 12:30', 42)`. The id breaks ties so
   nothing is skipped.
3. Cap `limit` (we use 1 to 100) and reject bigger values with 400.

### 6. Idempotency keys, step by step

The danger case: the server saved the order but the answer never reached the
phone. The phone cannot tell "never arrived" from "answer lost", so it
retries. The fix, used by Stripe and written up as an IETF draft
(`Idempotency-Key` header):

1. The **client** makes a random key (a UUID) once per user action, for
   example when Ravi's customer taps "Place order", and sends the same key on
   every retry of that action.
2. The server, inside **one transaction**, looks the key up.
3. Not found: do the work, and store `key -> (hash of the body, order id,
   saved response)` in the same transaction as the order row.
4. Found with the same body hash: do nothing, replay the saved response.
5. Found with a different body: the client reused a key by mistake. The draft
   suggests **422**. If the first request with that key is still running,
   answer **409** so the client waits and retries.
6. Expire keys after a window that covers all retries, often 24 hours.

Worked numbers for TiffinBox (estimates): 300,000 order POSTs a day. If 1%
time out after the server already saved the order and the app retries once,
that is `300,000 x 0.01 = 3,000` duplicate orders a day without keys. Storing
one day of keys at about 500 bytes each costs `300,000 x 500 = 150 MB`, which
is nothing next to 3,000 angry customers and refunds.

Two traps: the key must be stored in the **same transaction** as the order (a
crash between the two writes brings duplicates back), and two retries arriving
together must not both miss the key (a unique constraint on the key column, or
a lock, stops that).

### 7. Versioning

Sooner or later you must break the contract (rename a field, change a type).
Old app versions stay installed on phones for months, so you run two versions
side by side.

| Style | Example | Good | Bad |
|---|---|---|---|
| URL path | `/v1/orders`, `/v2/orders` | obvious, easy to route and cache | whole API jumps version at once |
| Header | `X-GitHub-Api-Version: 2022-11-28`, Stripe's `Stripe-Version` | fine-grained, URLs stay clean | invisible in a browser, easy to forget |
| No break | only add optional fields, never remove | no versions to run | needs discipline forever |

Most teams: add fields freely (clients must ignore unknown fields), use `/v1`
in the path for big breaks, and announce a deprecation date before turning an
old version off.

### 8. REST, gRPC, GraphQL, WebSockets

| | REST + JSON | gRPC | GraphQL | WebSockets |
|---|---|---|---|---|
| Transport | HTTP/1.1 or 2 | HTTP/2 | HTTP, usually one `POST /graphql` | one long-lived TCP connection, started by an HTTP upgrade |
| Format | JSON text | Protocol Buffers (binary, schema) | JSON, client picks the fields | any messages, both directions |
| Best for | public APIs, mobile apps | service-to-service calls inside the company | many screens needing different slices of data | chat, live order tracking, live scores |
| Watch out | over-fetching, many round trips | browsers need a proxy (gRPC-Web) | HTTP caching is hard, expensive queries need limits | each connection holds server memory; reconnects and load balancing need care |

A common answer: REST for the public mobile API, gRPC between internal
services, WebSockets (or Server-Sent Events) only for the live tracking screen.

### 9. Auth and rate-limit headers

1. **API key**: a long secret string in a header (`X-API-Key`). It identifies
   an **app or partner** (a restaurant POS system), not a person.
2. **OAuth 2.0 bearer token**: the user logs in, gets a short-lived access
   token (often a JWT, valid minutes to an hour) and sends
   `Authorization: Bearer <token>` on every call. The server takes the user id
   **from the token**, never from the request body.
3. Always HTTPS, since a bearer token works for whoever holds it.
4. **Rate-limit headers** (lesson 10): many APIs send `X-RateLimit-Limit`,
   `X-RateLimit-Remaining` and `X-RateLimit-Reset`; an IETF draft
   standardises `RateLimit` and `RateLimit-Policy`. On 429, send
   `Retry-After` so clients back off instead of hammering you.

### 10. How to talk about API design in a design round

When the interviewer says "define the API", write 4 to 6 endpoints and say,
for each, without being asked:
1. Method, path and the main fields (`POST /orders {restaurant_id, items[]}`).
2. Success code (`201` + `Location`) and the two or three errors that matter.
3. Which calls are retried and how: GETs freely, `POST /orders` with an
   `Idempotency-Key`.
4. How lists are paged (cursor, limit cap) and which filters have indexes.
5. Who the caller is (bearer token, user id from the token) and the rate limit.
6. The protocol choice where it matters: WebSockets for live tracking, REST
   for the rest.

## Do it
Open the lab: you take a small TiffinBox orders API (Python stdlib and sqlite)
and fix its status codes, add validation with 422, make `POST /orders` safe to
retry with an `Idempotency-Key`, and add cursor pagination that stays correct
while new orders arrive. Each check starts your server itself and talks to it
with curl.

## Check yourself
Take the quiz: safe vs idempotent methods, 400 vs 422 and 401 vs 403, the cost
of a deep OFFSET, what an idempotency key must do on a replay, and when to pick
gRPC or WebSockets.

## Interview angle
Interviewers score the API on three things candidates skip: retries (which
calls are idempotent and how POST is made safe), lists (cursor pagination and
a limit cap), and errors (correct codes and one error shape). Say the user id
comes from the token, not the body, and you close the most common security
hole before they ask.
