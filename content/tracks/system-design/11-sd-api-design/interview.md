### Q: Design the API for placing and listing orders in TiffinBox.
**Mode:** no-ai

Endpoints (all HTTPS, `Authorization: Bearer <token>`, user id taken from the token):
1. `POST /v1/orders` body `{restaurant_id, items: [{item_id, qty}], address_id, payment_method}` with an `Idempotency-Key` header. Answers `201` + `Location: /v1/orders/{id}` and the order. Errors: `400` broken JSON, `422` rule broken (qty 0, restaurant closed), `409` same key still in progress, `429` rate limit with `Retry-After`.
2. `GET /v1/orders/{id}`: `200`, or `404` if missing or not this user's order (hides existence).
3. `GET /v1/orders?status=delivered&limit=20&cursor=...`: newest first, cursor pagination (`WHERE (created_at, id) < (...)`), limit 1 to 100, index on `(user_id, created_at, id)`.
4. `POST /v1/orders/{id}/cancellations`: cancel; `409` if already picked up.
5. Live tracking: a WebSocket (`/v1/orders/{id}/live`) pushing rider location every few seconds, because polling from 2 million users would cost far more.

Idempotency: the app makes one UUID per tap on "Place order" and reuses it on retries; the server stores key, body hash, order id and response in the same transaction as the order, kept 24 hours. Errors use one shape with a machine code and a request id.

**Follow-ups:**
- Why not offset pagination? (Deep pages scan and discard rows, and new orders during paging repeat items; the cursor seeks on an index and stays stable.)
- Why is user_id not in the body? (A client could put someone else's id there; the token is the only trusted source of who is calling.)
- What does DELETE on an already-deleted order return? (404 or 204; the state is the same either way, which is why DELETE is idempotent.)

### Q: A payment request times out on the phone. What happens, and how do you make sure the customer is charged once?
**Mode:** no-ai

The phone cannot tell whether the request never arrived or the answer was lost after the server charged the customer. If it retries a plain POST, the second request charges again. Fix with an idempotency key:
1. The client generates one key per user action and sends it with every retry.
2. The server, in one transaction, checks the key. New: do the work, store key -> (body hash, result). Seen with the same body: return the stored result without doing the work again. Seen with another body: `422`. First request still running: `409`, client retries after a short wait.
3. A unique constraint on the key column makes two concurrent retries safe.
4. Keys live long enough to cover every retry (24 hours is common).
5. The same idea continues downstream: the payment provider call gets its own idempotency key (for example the order id), so our own retry to the provider is safe too.

**Follow-ups:**
- Where must the key be stored relative to the payment row? (In the same transaction; otherwise a crash between them recreates the duplicate.)
- Can the client use the order's timestamp as the key? (No: two taps in the same millisecond collide and retries made later get a new timestamp. Use a random UUID made once per action.)

### Q: Compare REST, gRPC, GraphQL and WebSockets. Where would you use each in TiffinBox?
**Mode:** no-ai

- REST + JSON for the public mobile and partner API: simple, works with every client, HTTP caching and CDNs understand it, easy to debug with curl.
- gRPC between internal services (orders -> payments -> riders): HTTP/2, binary Protocol Buffers with a schema, generated clients, deadlines and streaming; smaller and faster than JSON. Browsers need gRPC-Web through a proxy, so keep it inside.
- GraphQL if many screens need different slices of the same data (a restaurant dashboard): the client picks fields in one request. Costs: HTTP caching is harder (one POST endpoint), and you need query depth and cost limits so one query cannot scan the whole database.
- WebSockets for live order tracking and rider chat: one long-lived connection, server pushes. Costs: every open connection holds memory and a file descriptor, load balancers need sticky or connection-aware handling, and reconnects must resume.

**Follow-ups:**
- What would you use if updates only flow server to phone? (Server-Sent Events: plain HTTP, auto-reconnect, simpler than WebSockets.)
- How do you version a gRPC API? (Never reuse field numbers; add new fields; a new package name such as orders.v2 for breaking changes.)

### Q: How do you evolve an API without breaking apps that are already installed?
**Mode:** no-ai

1. Additive changes only for as long as possible: new optional fields, new endpoints. Clients must ignore fields they do not know.
2. Never rename or remove a field, change its type or meaning, or make an optional field required inside a version.
3. For a real break, run `/v2` next to `/v1` (or a dated header like GitHub's `X-GitHub-Api-Version`), route both to code that shares the logic, and measure who still calls v1.
4. Announce a deprecation date, send a `Deprecation` / `Sunset` header, contact the remaining callers, then turn v1 off.
5. Contract tests in CI that replay recorded v1 requests catch accidental breaks.

**Follow-ups:**
- Why is this harder for mobile than for web? (Old app versions stay installed for months; you cannot force everyone to update the same day.)
- URL or header versioning for a public API? (URL path: visible, easy to route and cache; header for fine-grained dated versions.)

### Q: An AI assistant wrote this endpoint for TiffinBox. Review it.
**Mode:** ai-pair

```python
@app.route("/createOrder", methods=["POST"])
def create_order():
    data = request.get_json()
    if data["qty"] <= 0:
        return {"msg": "bad qty"}, 500
    order = db.insert("orders", user_id=data["user_id"], item=data["item"], qty=data["qty"])
    return {"order": order}, 200

@app.route("/orders", methods=["GET"])
def list_orders():
    page = int(request.args.get("page", 1))
    rows = db.query("SELECT * FROM orders ORDER BY id DESC LIMIT 100 OFFSET %d" % ((page - 1) * 100))
    return {"orders": rows}
```

Problems, in order of damage:
1. `user_id` comes from the request body: anyone can create orders as anyone. Take it from the verified token.
2. No idempotency key: a timed-out retry creates a duplicate order. Accept `Idempotency-Key` and store it in the same transaction.
3. Validation answers `500`, so clients and gateways retry a request that can never succeed. Use `422` with the shared error shape (`{"error": {"code": "validation_failed", ...}}`). A missing `qty` key or broken JSON crashes the handler (another 500); answer `400`.
4. Create answers `200` without `Location`; use `201` and `Location: /orders/{id}`.
5. Verb in the URL (`/createOrder`); use `POST /orders`.
6. The list has no user filter (it returns everyone's orders, a data leak), uses OFFSET (deep pages get slower, inserts repeat items), and a fixed limit. Use `WHERE user_id = $1 AND id < $cursor ORDER BY id DESC LIMIT $limit+1`, limit capped at 100.
7. SQL built with `%` formatting: here `page` is an int so it is not exploitable today, but the pattern invites injection the day someone adds a string parameter. Use bound parameters everywhere.

How I would verify the fixes: tests like the lab's that start the server and call it with curl: create returns 201 + Location; bad JSON 400; qty 0 gives 422 and no row; a retry with the same key returns the same id and the row count stays 1; user B cannot see user A's orders (404); paging stays correct when an order is inserted between pages.

**Follow-ups:**
- Which fix would you ship first? (Taking user_id from the token and filtering the list by it: both are security holes; duplicates come next.)
- How do you prove the list endpoint stays fast? (EXPLAIN on the query with a deep cursor shows an index scan reading about limit rows, not offset + limit.)
