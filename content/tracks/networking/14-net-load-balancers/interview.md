# Interview questions: Load balancers and reverse proxies

### Q: What is the difference between an L4 and an L7 load balancer? When would you pick each?
**Mode:** no-ai

An L4 load balancer works on TCP or UDP connections. It sees IPs, ports and protocol, picks a
backend once per connection and forwards bytes without understanding them. That makes it
fast, cheap per connection and protocol-agnostic: databases, MQTT, gRPC with TLS passthrough,
or when I need a static IP, like AWS NLB. An L7 load balancer terminates the client's HTTP
connection, parses the request and opens its own connection to a backend. It can route by
host or path, balance per request instead of per connection, retry, add X-Forwarded-For, do
cookie stickiness and terminate TLS, like AWS ALB, nginx, HAProxy in http mode or Envoy.
The cost is more CPU and that it must hold the certificate. I pick L7 for web and API
traffic, L4 for non-HTTP protocols, extreme throughput, or when the backend must see the raw
TLS (for example mTLS to the app).

**Follow-ups:**
- Why does a long-lived gRPC connection balance badly behind an L4 LB? : All requests on that HTTP/2 connection go to one backend; you need L7 (per-request) balancing or client-side balancing.
- How does an L4 LB pass the client IP? : PROXY protocol, or by not rewriting the source IP (direct server return or IP-preserving modes).

### Q: Users report intermittent 502s on our API behind an ALB. Walk me through debugging it.
**Mode:** no-ai

First I separate who generated the 502: ALB access logs record both elb_status_code and
target_status_code, so I see whether the target returned it or the ALB did. If targets are crashing or restarting, I see
connection refused or resets and matching restarts in the app logs or OOM kills. If the 502s
are random and low-rate under light traffic, I suspect keep-alive: the ALB idle timeout
defaults to 60 seconds, and if the app server closes idle connections sooner (Node.js
defaults to 5 seconds), the ALB occasionally reuses a connection the backend just closed.
The fix is a backend keep-alive timeout longer than the LB's. I would also check deploys:
missing connection draining kills in-flight requests. To reproduce locally, nginx in front of
the app with `keepalive` to the upstream and a short backend timeout shows the same pattern,
and `curl -s -o /dev/null -w '%{http_code}'` in a loop counts it.

**Follow-ups:**
- And if it were 504 instead? : The backend accepted but was too slow; look at slow queries, thread pool exhaustion, and the LB's timeout.
- And 503? : No healthy or registered targets, or the app itself shedding load.

### Q: Explain health checks. What makes a good health check endpoint?
**Mode:** no-ai

Active health checks are probes the LB sends itself, like GET /healthz every 5 seconds, with
thresholds such as 3 failures to mark down and 2 successes to mark up. Passive checks watch
real traffic and mark a backend down after errors; open source nginx only has passive
checks, via max_fails and fail_timeout. A good endpoint is cheap, fast, and answers "can this
process serve requests?". It should not fail because a shared dependency like the database
is slow, otherwise every backend fails at once and the LB takes the whole fleet out,
turning a slowdown into a full outage. Deeper dependency checks belong in a separate
readiness or monitoring endpoint. I also want the app to fail its health check on purpose
during shutdown so draining works.

**Follow-ups:**
- Kubernetes liveness vs readiness? : Readiness removes a pod from Service endpoints; liveness restarts the container. Do not put dependency checks in liveness.

### Q: How do you avoid the load balancer being a single point of failure?
**Mode:** no-ai

On bare metal I run two load balancers with keepalived, which speaks VRRP. They share a
virtual IP; the active node holds it and sends periodic advertisements. If they stop, the
standby takes the VIP and sends gratuitous ARP so switches and neighbours learn the new MAC.
Failover takes a few seconds and existing connections may drop unless state is synced. At a
bigger scale you can put several LBs behind DNS with multiple records, or use anycast or ECMP
routing to spread traffic across many LB nodes. In the cloud, ALB and NLB are managed and
redundant across availability zones, so I make sure targets span zones too.

**Follow-ups:**
- Why is DNS round robin alone weak for failover? : Clients and resolvers cache records for the TTL, and many clients do not retry other IPs well.

### Q: An assistant wrote this nginx load balancer config for us. Review it.
**Mode:** ai-pair

```nginx
upstream app {
    ip_hash;
    server 10.0.0.21:8000 max_fails=0;
    server 10.0.0.22:8000 max_fails=0;
}
server {
    listen 80;
    location / {
        proxy_pass http://app;
        proxy_set_header X-Forwarded-For $http_x_forwarded_for;
    }
}
```

Three problems. `max_fails=0` disables nginx's passive failure accounting, so a dead backend
is never marked down; remove it to get the default of 1 failure and 10 s fail_timeout, or
tune it. `X-Forwarded-For $http_x_forwarded_for` just copies whatever the client sent, so the
backend loses the real client IP and an attacker can forge it; it should be
`$proxy_add_x_forwarded_for`, plus `X-Forwarded-Proto $scheme` and the app trusting only the
LB's address. And `ip_hash` gives stickiness by client IP, which piles every user behind one
office NAT onto one server; unless the app needs stickiness, plain round robin or `least_conn`
is better. To verify: `nginx -t`, kill one backend and confirm requests still succeed and the
error log shows it marked down, and check the backend log shows the real client IP.

**Follow-ups:**
- What does ip_hash do with IPv4 addresses? : nginx hashes only the first three octets, so a whole /24 lands on the same server.

### Q: What is a reverse proxy and how is it different from a forward proxy? (campus round)
**Mode:** no-ai

A reverse proxy sits in front of servers and acts on their behalf: clients think they are
talking to the website, and the proxy forwards requests to one or more backends. It is used
for load balancing, TLS termination, caching and hiding internal servers; nginx and HAProxy
are common examples. A forward proxy sits in front of clients and acts on their behalf: the
client is configured to send its requests to the proxy, which fetches pages from the
internet, used for filtering, caching or auditing in offices (Squid is an example). So the
difference is whose side it is on: reverse proxy for servers, forward proxy for clients.

**Follow-ups:**
- Is a load balancer a reverse proxy? : An L7 load balancer is a reverse proxy with several backends; an L4 one forwards connections without being an HTTP proxy.
