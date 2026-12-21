---
id: sd-load-balancing
title: Load balancing
track: system-design
level: 1
minutes: 45
prerequisites: [sd-scaling, net-load-balancers]
skills: [l4-vs-l7, round-robin, weighted-round-robin, least-connections, ip-hash, health-checks, connection-draining, tls-termination, lb-high-availability]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
The moment you draw more than one server, you need a load balancer in front
of them, and the interviewer will poke at it: "How does it pick a server?",
"What happens when a server dies mid-request?", "Where does TLS end?" and the
favourite, "Isn't the load balancer itself a single point of failure?" The
answers decide whether one crashed server costs your users nothing or costs
them 15,000 errors. In this lesson you learn layer 4 and layer 7 balancing,
the common algorithms, active and passive health checks, draining and TLS
termination, and how to make the balancer itself survive a failure. In the
lab you write three balancing algorithms and a small proxy that survives a
backend being killed.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Bengaluru City railway station has a big ticket hall
with several counters and one **supervisor at the entrance**. Every passenger
goes to the supervisor first, and the supervisor points them to a counter.
Some supervisors just point to the **next counter in turn**; some send more
people to the **big counter with two clerks**; some look at **which counter
has the shortest line**. Every few seconds the supervisor **glances at each
counter's light**; if a counter's light is off, nobody is sent there. If a
passenger comes back saying "that counter is shut", the supervisor marks it
shut at once and sends the passenger to another counter. When a clerk's shift
ends, the counter **stops taking new people but finishes its line**. The
supervisor also **opens sealed envelopes at the door** so clerks do not each
need a letter opener. And because one supervisor fainting would stop the whole
hall, a **second supervisor stands ready** to take over the same spot.

- supervisor at the entrance = **load balancer** (one address in front of many servers)
- counters = **backends / upstream servers**
- next counter in turn = **round robin**
- big counter gets more people = **weighted round robin**
- shortest line = **least connections**
- same passenger always to the same counter (by name) = **IP hash / sticky session**
- glancing at each counter's light = **active health check** (LB probes `/healthz` every few seconds)
- passenger says "counter shut" = **passive health check** (a real request failed, mark it down, retry elsewhere)
- finish the line, take nobody new = **connection draining** (deregistration delay)
- opening sealed envelopes at the door = **TLS termination** (LB decrypts HTTPS)
- looks only at the ticket's platform number = **layer 4** (sees IP and port only)
- reads the form inside the envelope = **layer 7** (sees URL, headers, cookies)
- second supervisor ready on the same spot = **high availability pair** (VRRP / keepalived, floating IP)

Algorithms:

```
algorithm               how it picks                                   good for                         catch
----------------------  ---------------------------------------------  -------------------------------  ---------------------------------------
round robin             next server in the list, in turn               equal servers, short requests    ignores load and server size
weighted round robin    in turn, but weight 5 gets 5x the requests     mixed server sizes, canaries     weights are set by hand
least connections       server with the fewest requests in flight      long or uneven requests,         needs live counts; new server gets
                                                                       WebSockets                       flooded if counts start at 0
IP hash                 hash(client IP) % servers                      simple stickiness, no cookie     adding a server remaps most clients;
                                                                                                        big NAT behind one IP = hot server
consistent hashing      hash ring (lesson 07)                          caches: same key, same server    more complex; uneven without vnodes
random, two choices     pick 2 at random, send to the less loaded      huge fleets, many balancers      needs load info, slightly random
```

🎬 **What the system does, step by step.** Part 1: round robin over api1, api2,
api3, with passive and active health checks (probe every 2 s, 3 failures mark
a server down, 2 successes mark it up, the HAProxy defaults). `next` is where
the next pick starts.

```
time / event                                   next   down     sent to          result
---------------------------------------------  -----  -------  ---------------  --------------------------------------
20:01:00  start                                api1   {}       -                -
20:01:01  req 1                                api2   {}       api1             200
20:01:01  req 2                                api3   {}       api2             200
20:01:02  req 3                                api1   {}       api3             200
20:01:05  api2 process crashes                 api1   {}       -                LB does not know yet
20:01:05  req 4                                api2   {}       api1             200
20:01:05  req 5: try api2, connection refused  api3   {api2}   (api2 failed)    passive check: mark api2 down
          retry on the next server             api1   {api2}   api3             200, user never sees the error
20:01:06  req 6                                api2   {api2}   api1             200
20:01:06  req 7: skip api2 (down)              api1   {api2}   api3             200
20:01:06  active probe api2 /healthz: refused  api1   {api2}   -                still down
20:03:00  api2 restarted by systemd            api1   {api2}   -                still down until probes pass
20:03:02  active probe api2: 200 ok (1 of 2)   api1   {api2}   -                still down
20:03:04  active probe api2: 200 ok (2 of 2)   api1   {}       -                api2 is back
20:03:05  req 8                                api2   {}       api1             200
20:03:05  req 9                                api3   {}       api2             200
20:03:05  req 10                               api1   {}       api3             200: rotation a, b, c again, stable
```

Part 2: smooth weighted round robin (the nginx method) with weights api-big=5,
api-s1=1, api-s2=1, total 7. Each round: add each weight to its `current`,
pick the highest, subtract 7 from the winner.

```
round  current after adding weights   pick      current after subtracting 7
-----  -----------------------------  --------  ---------------------------
1      big=5  s1=1   s2=1              api-big   big=-2  s1=1   s2=1
2      big=3  s1=2   s2=2              api-big   big=-4  s1=2   s2=2
3      big=1  s1=3   s2=3              api-s1    big=1   s1=-4  s2=3
4      big=6  s1=-3  s2=4              api-big   big=-1  s1=-3  s2=4
5      big=4  s1=-2  s2=5              api-s2    big=4   s1=-2  s2=-2
6      big=9  s1=-1  s2=-1             api-big   big=2   s1=-1  s2=-1
7      big=7  s1=0   s2=0              api-big   big=0   s1=0   s2=0
       all back to 0: the cycle of 7 repeats exactly (5 big, 1 s1, 1 s2), spread out, not big x5 in a row
```

What if the balancer has only an active health check every 30 s with 2
failures needed, and no passive check or retry? A crashed server keeps
getting its share of requests for up to a minute, and every one of them fails.

## Learn

### 1. What a load balancer does

A **load balancer (LB)** is a server (or a managed cloud service) that owns
one public address and forwards each incoming connection or request to one
of many backend servers. It does four jobs:
1. **Spread load** so no server runs hot while others idle.
2. **Hide failures**: it stops sending traffic to dead servers.
3. **Allow change**: you add, remove and deploy servers behind it with no
   change for users.
4. **Do shared edge work**: TLS, compression, request limits, logging.

A single nginx or HAProxy box handles tens of thousands of requests per second
(an estimate; TLS handshakes and request size change it a lot), which is more
than most services need, so the balancer is rarely the capacity problem. Its
availability is the problem (section 8).

### 2. Layer 4 vs layer 7

The layer is how deep the LB looks into the traffic (the networking track
covers the layers).

| | Layer 4 (transport) | Layer 7 (application) |
|---|---|---|
| Sees | IPs and ports of a TCP or UDP flow | full HTTP request: method, path, host, headers, cookies |
| Decides | per connection | per request (one keep-alive connection can go to many servers) |
| Can route by path | no | yes: `/api/*` to API servers, `/images/*` to storage |
| TLS | passes it through (or terminates it on some products) | usually terminates it |
| Speed | very fast, little CPU | more CPU (parses HTTP, often TLS) |
| Examples | AWS NLB, HAProxy `mode tcp`, nginx `stream`, Linux IPVS | AWS ALB, HAProxy `mode http`, nginx `http`, Envoy |
| Use for | databases, MQTT, gaming, any non-HTTP TCP; huge raw throughput | web apps and APIs, gRPC, canary by header |

For TiffinBox: an L7 ALB in front of the API (path routing, TLS, per-request
balancing), and an L4 balancer in front of anything that is not HTTP.

### 3. The algorithms, with numbers

1. **Round robin.** The default in nginx, HAProxy and AWS ALB. Fine when
   servers are the same size and requests cost about the same.
2. **Weighted round robin.** Ravi adds two new 8-vCPU servers next to old
   4-vCPU ones and gives them weight 2 vs 1. Also used for **canaries**: a new
   version with weight 1 next to 19 old ones gets 5% of requests. The nginx
   "smooth" method spreads the heavy server's turns out (a a b a c a a), so it
   never gets a burst of 5 requests in a row.
3. **Least connections.** Counts requests in flight. Picture TiffinBox's
   report export: some requests take 30 s, most take 30 ms. With round robin,
   a server that got three slow exports keeps getting its turn and builds a
   queue. Least connections sends new work to whoever is free. Best for
   WebSockets and long requests. (AWS ALB calls it "least outstanding
   requests".)
4. **IP hash.** `server = hash(client_ip) % N`. The same client lands on the
   same server without a cookie. Two problems: when N changes from 4 to 5,
   about 80% of clients move to a different server, and a whole office or a
   mobile carrier's NAT can share one public IP, so one server gets all of
   them. **Consistent hashing** (lesson 07) moves only about 1/N of the
   clients and is what caches use.
5. **Power of two choices.** Pick two servers at random and send the request to
   the less loaded one. It gets close to least connections without every
   balancer needing an exact global count, so it suits fleets with many
   balancers (Envoy and nginx offer it).

### 4. Health checks: active and passive

**Active checks**: the LB sends a probe (`GET /healthz`) to every server on a
timer. A server is marked down after `fall` failures in a row and up again
after `rise` successes.

| | Interval | Down after | Up after | Timeout |
|---|---|---|---|---|
| HAProxy default | 2 s | 3 failures | 2 successes | (the interval) |
| AWS ALB target group default | 30 s | 2 failures | 5 successes | 5 s |

Worked example: TiffinBox runs 4 servers at 1,000 rps. One crashes.
1. Each server gets 1,000 / 4 = 250 rps.
2. With ALB defaults, detection takes up to 2 x 30 = 60 s.
3. Without retries, about 250 x 60 = 15,000 requests fail in that minute.
4. With HAProxy defaults: up to 3 x 2 = 6 s, about 1,500 failures.

**Passive checks** close that gap: the LB watches real traffic. nginx, by
default, marks a server failed for 10 s after 1 failed attempt (`max_fails=1`,
`fail_timeout=10s`), and its default `proxy_next_upstream error timeout`
retries the request on the next server. Since nginx 1.9.13 it does not retry
non-idempotent requests (POST) unless you allow it, because the first server
may already have placed the order. With passive checks and retries, the crash
in the example costs a few slow requests instead of thousands of errors. Use
both: passive for speed, active to notice a server is back.

What `/healthz` should check: that this process can serve (it can reach its
database with a cheap query and a short timeout). Keep a separate, simpler
**liveness** check for restarts, or a database blip will restart every
server at once.

### 5. Connection draining

Deploys remove servers all the time. Pulling one out abruptly cuts every
request in flight. **Draining** (AWS: deregistration delay, default 300 s):
1. Mark the server "draining" at the LB.
2. The LB sends it no new requests.
3. Requests already in flight finish, up to the timeout.
4. Then the server is stopped and replaced.

Set the delay a little above your longest normal request (30-60 s for an
API) so deploys do not wait 5 minutes per server for nothing.

### 6. Sticky sessions

Stickiness pins a client to one server, by a cookie the LB sets (ALB's
`AWSALB`) or by IP hash. Lesson 04 explains why it is a crutch: uneven load
and lost state when that server goes. Use it only where it is a
performance hint (a per-server warm cache) or where a long-lived connection
has to stay put, never to hide state that belongs in Redis.

### 7. TLS termination and what the backend sees

**TLS termination** means the LB holds the certificate and decrypts HTTPS;
backends receive plain HTTP inside the private network.
1. One place to install and renew certificates (AWS ACM can renew them
   automatically).
2. The CPU cost of handshakes moves off the app servers.
3. The LB can read the HTTP request, which L7 routing needs.

If rules require encryption everywhere, the LB **re-encrypts** to the backend.
With L4 **passthrough**, the backend terminates TLS itself and the LB cannot
see paths. Because the backend now sees the LB's IP, the LB adds
`X-Forwarded-For` (client IP) and `X-Forwarded-Proto` (http or https)
headers; at L4, the PROXY protocol carries the client IP instead.

### 8. The load balancer is a single point of failure, unless...

One LB box is one failure away from a full outage. The fixes, from small to
global:
1. **Active-passive pair with a floating IP.** Two HAProxy boxes run
   keepalived, which speaks **VRRP**: the active one owns the virtual IP; if
   it stops sending heartbeats (about every second), the standby takes the IP
   within a few seconds.
2. **DNS with several LB addresses.** Clients try another address, but DNS
   caching makes failover slow (TTL-bound) and uneven.
3. **Anycast.** Many sites announce the same IP with BGP; the internet routes
   each user to the nearest one, and a dead site simply stops announcing.
   Cloudflare's edge and Google's front end work this way.
4. **Managed cloud LBs** (AWS ALB/NLB, GCP Cloud Load Balancing) already run as
   many nodes across zones; you get one DNS name and the provider handles
   failover. You still need targets in at least 2 zones.

### 9. Trade-offs at a glance

| Choice | Pick it when | Cost |
|---|---|---|
| L7 over L4 | HTTP, path routing, per-request balancing | more CPU, more latency (small) |
| Least connections over round robin | request times vary a lot | needs connection counts |
| Short health intervals | fast failover matters | more probe traffic |
| Long draining delay | long uploads or streams | slower deploys |
| Managed LB over self-run | most teams | less control, per-hour and per-traffic cost |

### 10. How to talk about load balancing in a design round

When you draw the LB, say in one breath:
1. "An **L7** load balancer (ALB) across 3 zones terminates TLS and spreads
   requests with **round robin** (least connections if requests vary)."
2. "**Health checks**: active `/healthz` every few seconds plus passive
   retries on connection errors, idempotent requests only."
3. "**Draining** on deploy, about 30 s."
4. "The LB itself is **managed and multi-zone**; self-hosted, I would run an
   HAProxy pair with keepalived, or anycast at global scale."

## Do it
Open the lab: you write round robin, smooth weighted round robin and least
connections with health marking, then wire your round robin into a small HTTP
proxy, kill a backend, and make every request still succeed with a passive
health check and retry.

## Check yourself
Take the quiz: L4 vs L7, which algorithm fits which traffic, detection time
from health-check settings, draining, and the LB as a single point of failure.

## Interview angle
Interviewers expect you to name the layer and the algorithm with a reason,
not just draw a box. Show the health-check math (interval x failures =
detection time), mention retries only for idempotent requests, say where TLS
ends, and answer "what if the load balancer dies" before they ask.
