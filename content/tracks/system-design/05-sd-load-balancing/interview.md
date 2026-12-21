### Q: Walk me through the load balancing for TiffinBox's API, from the user's phone to an app server.
**Mode:** no-ai

1. DNS `api.tiffinbox.in` resolves to a managed L7 load balancer (AWS ALB) that runs in 3 zones; there is no single box to fail.
2. TLS ends at the ALB with a certificate from ACM. The ALB forwards plain HTTP inside the VPC and adds `X-Forwarded-For` and `X-Forwarded-Proto` so the app knows the client IP and that the request was HTTPS.
3. Routing: `/api/*` to the API target group, `/ws/*` (rider live location) to a WebSocket group.
4. Algorithm: round robin for the API (requests are short and similar); least outstanding requests for the WebSocket and report-export groups, where request times vary.
5. Health: active `GET /healthz` every 10 s, down after 2 failures, up after 3 successes (tighter than the defaults of 30 s / 2 / 5, so detection is about 20 s, not 60 s). The app servers' own nginx sidecar or the client SDK retries idempotent GETs once on a connection error.
6. Deploys: deregistration delay 30 s, a little above our slowest normal request, instead of the 300 s default.
7. Capacity: the ALB scales itself; I would pre-warm or talk to the provider before a known 10x spike like a Diwali sale.

**Follow-ups:**
- Why not L4 (NLB)? (We need path routing and per-request balancing over keep-alive connections; NLB fits non-HTTP traffic or when we need static IPs.)
- Where would you put rate limiting? (At the edge, on the LB or an API gateway in front of the app, keyed by user or IP, so abusive traffic never reaches the servers.)

### Q: Compare round robin, least connections and IP hash.
**Mode:** no-ai

- Round robin: each server gets the next request in turn. Simple and even when servers and requests are alike; blind to load, so slow requests pile up on unlucky servers. Weighted round robin fixes unequal server sizes and gives canaries a small share (weight 1 of 20 = 5%).
- Least connections: picks the server with the fewest requests in flight. Best when request durations vary (exports, WebSockets). Catch: a freshly added server has 0 connections and gets a burst; some balancers ramp new servers up slowly (slow start).
- IP hash: `hash(ip) % N` keeps a client on one server without cookies. Adding one server to 4 moves about 80% of clients, and one big NAT (a college campus, a mobile carrier) becomes one hot server. Consistent hashing moves only about 1/N, which is why caches use it.

**Follow-ups:**
- What is "power of two choices"? (Pick two random servers, send to the less loaded; near least-connections quality without global counts.)
- Which would you use in front of a cache tier? (Consistent hashing on the cache key, so each key always hits the server that holds it.)

### Q: One of four API servers crashes at 1,000 rps. How many requests fail, and how do you make it close to zero?
**Mode:** no-ai

Each server carries 250 rps. With only active checks at AWS defaults (every 30 s, 2 failures to mark down), detection can take up to 60 s, so up to about 250 x 60 = 15,000 requests fail. Three fixes, together:
1. Tighter active checks: 5 s x 2 = 10 s, so about 2,500 failures at worst.
2. Passive checks: the LB (or the client, or a sidecar) marks a server down on the first connection error and retries the request on another server. For idempotent requests this makes failures nearly zero; for POSTs only with an idempotency key, because the first server may have done the work.
3. More, smaller servers, so each failure carries a smaller share.
I would verify with a game day: kill one server under load and read the LB's 5xx count and the client error rate for that minute.

**Follow-ups:**
- Why not retry everything 3 times? (Retries multiply load during an outage, a retry storm; retry once, with a budget, idempotent only.)
- What should /healthz check? (That this server can do real work: a cheap DB query with a short timeout. Keep liveness separate so a DB blip does not restart all servers.)

### Q: Isn't the load balancer a single point of failure?
**Mode:** no-ai

Only if you run one box. Options:
1. Self-hosted: two HAProxy boxes with keepalived (VRRP). The active one holds a virtual IP; when its heartbeats (about one per second) stop, the standby claims the IP within seconds. Config and certificates must be kept in sync.
2. Managed: AWS ALB/NLB and GCP load balancers are already many nodes across zones behind one name; the provider handles failover. I still put targets in at least 2 zones.
3. Global: anycast (one IP announced from many sites; a dead site stops announcing) or GeoDNS in front of regional load balancers.
DNS round robin alone is weak: resolvers cache answers for the TTL, so clients keep using a dead address for minutes.

**Follow-ups:**
- What breaks during a VRRP failover? (Open TCP connections on the old box are lost; clients reconnect. Conntrack sync can keep some.)
- Split brain between the pair? (Both think they are active and claim the IP; use a unicast heartbeat on a separate link and fencing or a tie-breaker.)

### Q: An AI assistant wrote this nginx config for TiffinBox. Review it.
**Mode:** ai-pair

```nginx
upstream api {
    ip_hash;
    server 10.0.1.11:8080;
    server 10.0.1.12:8080;
    server 10.0.1.13:8080 backup;
}
server {
    listen 80;
    location / {
        proxy_pass http://api;
        proxy_next_upstream error timeout http_500 non_idempotent;
        proxy_next_upstream_tries 0;
        proxy_read_timeout 600s;
    }
}
```

Problems and fixes:
1. `ip_hash` gives uneven load (campus and carrier NAT) and adds stickiness the app should not need. Fix: remove it (round robin) or use `least_conn`.
2. `backup` with `ip_hash`: nginx does not allow the `backup` parameter together with `ip_hash`, so this config fails to load. Fix: make all three normal servers.
3. `listen 80` only: no TLS. Fix: `listen 443 ssl` with the certificate, and redirect 80 to 443.
4. `non_idempotent` retries POSTs, so a slow order placement can be placed twice. Fix: remove it unless the API uses idempotency keys.
5. `proxy_next_upstream_tries 0` means no limit on tries: one bad request can be tried on every server. Fix: 2.
6. `proxy_read_timeout 600s` lets slow requests hold connections for 10 minutes. Fix: about 30 s for the API, a separate location for long exports.
7. No `proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;` and `X-Forwarded-Proto`, so the app logs the LB's IP. Fix: add them.
How I would verify: `nginx -t` (catches item 2), then a test that kills one backend during a POST and checks the order is not created twice, and a load test checking the spread across servers in the access log.

**Follow-ups:**
- How do you test the failover path in CI? (Spin up 3 backends and the proxy in containers, kill one, assert no client errors, like the lab's step 5.)
- What would you monitor? (Per-upstream 5xx and latency, upstream down events, retries per second.)
