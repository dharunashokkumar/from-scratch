---
id: net-load-balancers
title: Load balancers and reverse proxies
track: networking
level: 2
minutes: 70
prerequisites: [net-http1, net-tls]
skills: [load-balancing, reverse-proxy, health-checks, x-forwarded-for, nginx, curl]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Almost every production web service sits behind a load balancer. When users see
"502 Bad Gateway", when logs show the load balancer's IP instead of the user's, or when a
deploy drops requests, the cause is usually in how the load balancer, its health checks and
its timeouts are set up. Interviewers love this topic because it mixes networking,
HTTP and operations.

## Picture
![diagram](diagram.d2)

Clients connect to one stable address, the VIP (virtual IP), owned by the active load
balancer. It spreads requests over healthy backends and stops sending to app-3 after its
health checks fail. If lb1 dies, lb2 takes over the VIP.

## 💡 Understand it simply

🏠 **Real-life picture.** A busy railway reservation office has one entrance and a watchman.
You never walk to a counter yourself: you hand your form to the watchman, the watchman
carries it to one of the counters, waits for the clerk's answer and brings it back to you.
The watchman spreads the forms over the counters so no clerk is buried. If a counter's
shutter is down, the watchman quietly takes your form to the next counter and avoids the
shut one for a while. A second watchman stands by in case the first one faints.

- VIP (virtual IP, 203.0.113.10) = the one office address printed on every signboard
- load balancer / reverse proxy = the watchman who carries forms and answers; you never
  meet the clerk, the clerk never meets you
- backend / upstream server (app-1, app-2, app-3) = a counter with a clerk
- pool (nginx: `upstream`) = the row of counters
- round robin = counter 1, then 2, then 3, then 1 again
- weight = a counter with four clerks gets four forms for each one a small counter gets
- least connections = take the form to the counter with the smallest pile
- hash / sticky session = the same visitor always goes to the counter that keeps their file
- passive health check = shutter found down while carrying a real form: use another counter,
  skip that one for 10 seconds, then try it again with a real form
- active health check = every 5 seconds the watchman knocks on each counter, "open?";
  three silent knocks in a row and no more forms go there
- draining = counter shows "closing": no new forms, but it finishes the pile it has
- X-Forwarded-For = the watchman writes the visitor's name on the form, because the clerk
  only ever sees the watchman
- L4 vs L7 = a watchman who only looks at your token number vs one who reads the form and
  sends passport forms to counter 1 and ticket forms to counter 3
- keepalived / VRRP = the standby watchman takes the door when the first stops waving
- 502 / 503 / 504 = shutter down or a garbled answer / no counter available / the clerk took
  the form and did not answer in time

How the watchman chooses (algorithms) and notices trouble (health checks):

```
name                 plain meaning                                consequence
----                 -------------                                -----------
round robin          next counter in the list                     even spread if requests are alike
weighted RR          bigger counters get more turns               mix big and small servers, canary 1 of 20
least_conn           counter with fewest open forms               best for slow or uneven requests
ip_hash / hash key   same visitor (or key) -> same counter        stickiness; uneven if a few keys are hot
passive check        notice failures on real requests             free, but a real request hits the bad one
active check         probe /healthz on a timer                    finds trouble before users do; extra load
draining             no new requests, finish in-flight ones       deploys without dropped requests
```

🎬 **What the system does, step by step**

Trace 1: nginx round robin over three backends, six requests, one backend dead. This is
real nginx behaviour (checked by running it). Defaults are in force: `max_fails=1`,
`fail_timeout=10s`, `proxy_next_upstream error timeout`. app-2 crashed a minute ago; nginx
does not know yet.

```
upstream app { zone app 64k; server 10.0.0.21:8000; server 10.0.0.22:8000; server 10.0.0.23:8000; }

time  request  what nginx does                              client gets       app-2 as nginx sees it
----  -------  ---------------                              -----------       ----------------------
t=0   req1     pick app-1 (10.0.0.21)                       200 from app-1    up, fails=0
t=1   req2     pick app-2: connect() -> RST (port closed)                     fails=1 = max_fails
               error.log: connect() failed (111: Connection                   -> DOWN until t=11
                 refused) ... upstream: "http://10.0.0.22:8000/"
               retry SAME request on next server: app-3     200 from app-3
               access.log: upstream=10.0.0.22:8000, 10.0.0.23:8000  status=502, 200
t=2   req3     skip app-2 (down); pick app-3                200 from app-3    down, 9 s left
t=3   req4     pick app-1                                   200 from app-1    down
t=4   req5     pick app-3                                   200 from app-3    down
t=5   req6     pick app-1                                   200 from app-1    down
               tally: 6 of 6 got 200. app-1: 3, app-3: 3, app-2: 1 failed try
t=11  (no request)                                                            eligible again
t=12  req7     app-3 (app-2 eligible, not its turn yet)     200 from app-3    eligible
t=13  req8     app-1                                        200 from app-1    eligible
t=14  req9     app-3                                        200 from app-3    eligible
t=15  req10    pick app-2 -> refused again; retry on app-1  200 from app-1    fails=1 -> DOWN till t=25
t=27  req14    app-2 was restarted; pick app-2              200 from app-2    success: fails=0, up
```

Notice req2 and req3 both went to app-3: nginx uses "smooth weighted round robin", and
right after a failure the order bunches up for a moment. That is expected.

Trace 2: an active health check (HAProxy style:
`server app3 10.0.0.23:8000 check inter 5s fall 3 rise 2` with `timeout check 2s`).
At t=0 app-3 deadlocks: it still accepts TCP connections but never answers.

```
time   event                                     app-3 state      users
----   -----                                     -----------      -----
t=0    app-3 deadlocks                           UP               its requests hang
t=2    check 1 GET /healthz, no answer by t=4    UP, 1/3 failed   still sent to app-3, they time out (504)
t=7    check 2, no answer by t=9                 UP, 2/3 failed   still sent to app-3
t=12   check 3, no answer by t=14                DOWN (fall 3)    app-3 out of rotation
t=40   app-3 restarted                           DOWN             not sent yet
t=42   check OK                                  DOWN, 1/2 ok     not sent yet
t=47   check OK                                  UP (rise 2)      back in rotation
```

Without retries or health checks, step req2 in trace 1 would have returned a 502 straight to
the user; and with `max_fails=0` (checks off) nginx would keep trying app-2 every third
request or so forever, paying a failed connect each time.

## Learn

### Words first
- **Load balancer (LB)**: a program or device that receives client traffic on one address
  and spreads it over several servers.
- **Backend / upstream / target**: one of those servers (nginx says upstream, AWS says
  target). A group of them is a **pool**, **upstream block** or **target group**.
- **VIP (virtual IP)**: the address clients use. It belongs to the service, not to one box,
  so it can move between LB machines.
- **Health check**: how the LB decides whether a backend should get traffic.

### Why load balance
- **Scale**: one server is not enough, so add more behind one address.
- **Availability**: a dead or deploying server is taken out of rotation; users do not notice.
- **One front door**: TLS certificates, routing rules and rate limits live in one place.

### Reverse proxy vs forward proxy
| | Reverse proxy | Forward proxy |
|---|---|---|
| Works for | the servers | the clients |
| Client knows about it? | No, it looks like the site | Yes, configured on the client |
| Example | nginx in front of your app | corporate web proxy (Squid) |

A load balancer is a reverse proxy with several backends.

### One request through an L7 load balancer, step by step
Laptop 198.51.100.7 opens `https://www.example.com/api/orders`. DNS gives the VIP
203.0.113.10, held by lb1 (whose inside address is 10.0.0.10).

1. **TCP to the VIP**: 198.51.100.7:51514 -> 203.0.113.10:443. lb1 completes the handshake;
   the backend is not involved yet.
2. **TLS terminates at lb1**: lb1 holds the certificate, finishes the TLS handshake and
   decrypts the request (previous lesson).
3. **Read the request**: lb1 sees `GET /api/orders`, `Host: www.example.com`. It can now route
   by path or host.
4. **Pick a backend**: the algorithm (say round robin) chooses app-1, skipping any backend
   marked down.
5. **Second connection**: lb1 opens (or reuses) its own TCP connection
   10.0.0.10:41822 -> 10.0.0.21:8000 and sends the request, adding
   `X-Forwarded-For: 198.51.100.7` and `X-Forwarded-Proto: https`.
6. **Response back**: app-1 answers; lb1 copies the response to the client over the
   first connection, encrypting it.
7. **Logging**: lb1 writes an access log line with client IP, chosen backend, status and timings.

There are **two TCP connections**, and the backend's TCP peer is the LB, not the user. On
lb1 you would see both:

```
$ ss -tn
State  Recv-Q Send-Q    Local Address:Port      Peer Address:Port
ESTAB  0      0          203.0.113.10:443       198.51.100.7:51514
ESTAB  0      0             10.0.0.10:41822        10.0.0.21:8000
```
Line 1 is the client side (VIP to user). Line 2 is the backend side, from an ephemeral port
on lb1's inside address. Recv-Q and Send-Q are bytes waiting in the socket buffers; 0 means
nothing is stuck.

### L4 vs L7
![l4-l7](diagram-l4-l7.d2)

- **L4** (transport layer) balances **TCP/UDP connections**. It sees IPs and ports, not
  URLs. Fast and protocol-agnostic (databases, MQTT, raw TLS). Examples: AWS NLB, Linux
  IPVS, HAProxy `mode tcp`, nginx `stream`. It picks a backend once per connection: every
  request inside that connection goes to the same backend. Some L4 balancers forward the
  packets and keep the client's source IP (Linux IPVS, for example); proxy-style ones
  (HAProxy `mode tcp`, nginx `stream`) open a new connection, so the backend sees the LB's IP.
- **L7** (application layer) understands **HTTP**. It terminates the client connection,
  reads the request and opens its own connection to a backend. It can route `/api` and
  `/static` to different pools, retry, add headers and balance per request. Examples:
  AWS ALB, nginx `http`, HAProxy `mode http`, Envoy.

Why "per connection vs per request" matters: an HTTP/2 client or a gRPC service sends
thousands of requests over one long-lived connection. Behind an L4 balancer all of them land
on one backend, so load looks badly uneven. An L7 balancer spreads the individual requests.

### Algorithms
| Algorithm | How it picks | Good for |
|---|---|---|
| Round robin | next in the list | equal servers, short requests |
| Weighted round robin | bigger weight, more requests | mixed server sizes, canaries (weight 1 of 20) |
| Least connections | fewest open connections | long or uneven requests (uploads, WebSockets) |
| IP hash | hash of client IP | crude stickiness |
| Consistent hashing | hash of a key (user ID, URL) on a ring | caches: adding a server moves only about 1/N of keys |

Worked example, weights. With `server app-1 weight=4;` and app-2, app-3 at weight 1, nginx
sends six requests as: app-1, app-1, app-2, app-1, app-3, app-1 (real output). That is
4 : 1 : 1, interleaved instead of four app-1 in a row, which is the point of "smooth" round robin.

Worked example, least connections. Open connections right now: app-1 12, app-2 3, app-3 7.
The next request goes to app-2. Round robin would have ignored those counts and might have
sent it to busy app-1.

Worked example, why consistent hashing. Cache keys 0 to 11, servers chosen by
`key mod N`. With 3 servers key 7 goes to server 1 (7 mod 3); add a 4th server and it goes
to server 3 (7 mod 4). Count it for all 12 keys: only keys 0, 1, 2 land on the same server
as before. 9 of 12 keys (three quarters) move, so the caches go cold at once. A consistent
hash ring moves only about 1/4 of the keys when going from 3 to 4 servers.

### Health checks and draining
- **Active**: the LB probes each backend, e.g. `GET /healthz` every 5 s; after N failures
  it is marked down, after M successes back up. AWS target groups and HAProxy `check` do this.
- **Passive**: the LB watches real traffic; connection errors or timeouts mark a backend
  down for a while. Open source nginx only has passive checks (`max_fails`, `fail_timeout`,
  default 1 failure, 10 s).
- **Connection draining** (AWS: deregistration delay, default 300 s): before removing a
  backend for a deploy, stop sending it new requests but let in-flight ones finish.

A good `/healthz` checks the process can serve, not every dependency: if the database
blips and every backend's health check fails, the LB removes all of them at once.

Zero-downtime deploy of one backend, step by step:
1. Mark app-1 as draining (deregister it, or set it to `drain` in HAProxy).
2. The LB stops sending app-1 new requests; in-flight requests finish.
3. Wait for its active connections to reach 0 (or the drain timeout).
4. Deploy and restart app-1.
5. Wait until its health check passes the "rise" count.
6. Put it back in rotation, then move on to app-2.

### Retries: when the LB may try another backend
In trace 1, nginx retried req2 on app-3 because the failure was a connection error: the
request never reached app-2, so trying elsewhere is safe. nginx retries on `error` and
`timeout` by default, but once a request has actually been sent to a backend it does not
retry non-idempotent methods such as POST, because the first backend may have already
charged the card or created the order. Retries also multiply load during an outage, so keep
their number small.

### Sticky sessions
Stickiness (a cookie or IP hash pins a user to one backend) is needed when the app keeps
session state in memory. It breaks even balancing and loses sessions when that server dies.
Better: make the app **stateless** and keep sessions in Redis or a database or a signed
token, so any backend can serve any request.

### TLS termination vs passthrough
- **Termination**: the LB holds the certificate and decrypts (needed for L7 features).
  Traffic to backends is plain HTTP, or re-encrypted if your network policy requires it.
- **Passthrough**: an L4 LB forwards encrypted bytes; the backend holds the certificate. The LB
  cannot see paths or add headers.

### Who is the client? X-Forwarded-For and PROXY protocol
After an L7 hop the backend's TCP peer is the load balancer. The LB adds headers:

```
X-Forwarded-For: 198.51.100.7          # client IP; each proxy appends one
X-Forwarded-Proto: https               # the client used HTTPS
```

Anyone can send a fake `X-Forwarded-For`, so trust only the entries added by your own
proxies (the right-most ones), e.g. nginx `set_real_ip_from` + `real_ip_header`.

Worked example: a client sends `X-Forwarded-For: 203.0.113.50` itself. A CDN appends the real
client, then your LB appends the CDN's address, so the app receives
`X-Forwarded-For: 203.0.113.50, 198.51.100.7, <CDN address>`. Read from the right: the last
entry was added by your LB, the next one by the CDN you trust, and `198.51.100.7` is the
first address you can believe. `203.0.113.50` is whatever the client typed.

An L4 LB cannot add headers; it can prepend a **PROXY protocol** line with the client IP and
port to the TCP stream, if the backend is configured to expect it.

### 502, 503, 504 from the LB's point of view
| Code | LB is saying | Typical cause |
|---|---|---|
| 502 Bad Gateway | the backend gave me an error or no valid answer | connection refused (app down), backend reset or closed a reused keep-alive connection |
| 503 Service Unavailable | I have nobody to send this to, or the app says it is overloaded | no server up (HAProxy), no registered targets (ALB), or the app returns 503 itself |
| 504 Gateway Timeout | the backend accepted but did not answer in time | slow query, deadlock, timeout too short |

nginx returns **502** with `no live upstreams` in its error log when every backend is
marked down. Always read the LB's own error log: it names the backend and the reason.

### Read this output: nginx logs
An error log line from trace 1, field by field:

```
2026/12/21 14:16:07 [error] 18#18: *3 connect() failed (111: Connection refused) while
connecting to upstream, client: 198.51.100.7, server: , request: "GET / HTTP/1.1",
upstream: "http://10.0.0.22:8000/", host: "www.example.com"
```
- `[error]`: severity. `18#18`: worker process ID and thread. `*3`: connection number, handy
  for finding every line about one request.
- `connect() failed (111: Connection refused)`: the kernel's error. 111 is ECONNREFUSED:
  the backend host answered with a TCP reset because nothing listens on that port. A
  `(110: Connection timed out)` instead means no answer at all (host down or firewall).
- `while connecting to upstream`: the failure happened before the request was sent.
  `while reading response header from upstream` would mean it was sent and the backend went
  silent (the 504 case) or closed the connection (a 502).
- `upstream: "http://10.0.0.22:8000/"`: exactly which backend failed.

To see the chosen backend for every request, add the upstream variables to the access log:

```
log_format lb '$remote_addr "$request" $status up=$upstream_addr ustatus=$upstream_status urt=$upstream_response_time';
198.51.100.7 "GET / HTTP/1.1" 200 up=10.0.0.22:8000, 10.0.0.23:8000 ustatus=502, 200 urt=0.000, 0.002
```
Two comma-separated values mean two attempts: the first backend failed (nginx records a
connection error as 502 there), the second answered 200 in 2 ms. The client only saw the
final 200.

### Idle timeout mismatch
The LB keeps idle connections to backends open and reuses them. If the backend closes
idle connections sooner (Node.js `keepAliveTimeout` default 5 s) than the LB (AWS ALB idle
timeout default 60 s), the LB sometimes sends a request on a connection the backend just
closed: random 502s. Rule: backend keep-alive timeout longer than the LB's idle timeout.
(nginx only reuses backend connections if you configure `keepalive` in the upstream block
with `proxy_http_version 1.1` and an empty `Connection` header; by default it opens a new
connection per request.)

### The LB must not be a single point of failure
- **Pair with a floating VIP**: two LBs run keepalived (VRRP protocol). The active one holds
  the VIP; if it stops sending VRRP advertisements, the standby claims the VIP and announces
  it with gratuitous ARP (see the MAC and ARP lesson).
- **DNS load balancing**: publish several A records (one per LB or region). Simple, but
  clients cache answers for the TTL, so failover is slow and uneven.
- **Cloud LBs** (ALB, NLB, GCP and Azure LBs) are already redundant across zones.

### Troubleshooting this layer
- **Symptom**: every request is 502. **Command**: `tail /var/log/nginx/error.log`.
  **You see**: `no live upstreams` or `Connection refused` for every backend. **Meaning**:
  all backends down or listening elsewhere; check with `curl -v http://10.0.0.21:8000/healthz`
  from the LB host and `ss -ltn` on a backend.
- **Symptom**: a few random 502s, backends healthy. **Command**: error log around the times.
  **You see**: `upstream prematurely closed connection` or a reset while reading the header.
  **Meaning**: backend closed a reused keep-alive connection; fix the idle timeout order.
- **Symptom**: 504 after exactly 60 s. **Command**: `curl -s -o /dev/null -w '%{http_code} %{time_total}\n' URL`.
  **You see**: `504 60.0...`. **Meaning**: a proxy read timeout (nginx default 60 s); find
  the slow backend call, do not just raise the timeout.
- **Symptom**: one backend gets most traffic. **Command**: count `$upstream_addr` in the
  access log (`awk` + `sort | uniq -c`). **Meaning**: stickiness or hashing on a hot key,
  long-lived HTTP/2 or gRPC connections behind an L4 LB, or wrong weights.
- **Symptom**: app logs show only the LB IP. **Command**: dump request headers on the backend.
  **Meaning**: the LB does not set `X-Forwarded-For`, or the app is not told to trust it.
- **Symptom**: deploys cause a burst of errors. **Meaning**: no draining, or the app stops
  before the LB has noticed; add a drain delay and a readiness check.

Common mistakes:
- A `/healthz` that checks the database, so one database blip removes every backend.
- Trusting the left-most `X-Forwarded-For` entry for rate limits or audit logs.
- Retrying POSTs on timeout, creating duplicate orders.
- Forgetting that the LB itself needs a standby.

## Do it
Open the lab for this lesson. You will run three tiny backends, put nginx in front as a
round-robin load balancer, kill a backend and watch nginx route around it, switch to
weighted balancing, pass the client IP with X-Forwarded-For, and produce a 504 and a 502
on purpose so you recognise them in the error log.

## Check yourself
Take the quiz. It includes a scenario with random 502s behind an ALB; be ready to name the
timeout that causes them.

## Interview angle
- L4 vs L7: what each sees, what each can do, when you pick NLB over ALB.
- Algorithms and stickiness: least connections for long requests, consistent hashing for
  caches, why stateless apps avoid sticky sessions.
- Debugging: "users get intermittent 502s" (idle timeouts, crashing backends) vs 504s (slow
  backend) vs 503s (no healthy targets); getting the real client IP.
- High availability of the LB itself (VRRP/VIP, DNS, cloud LBs) and zero-downtime deploys
  with health checks and draining.
- No-AI rounds: draw clients, VIP, LB pair and pool, and explain a request end to end. AI-pair
  rounds: an assistant writes an nginx or HAProxy config; you catch the bad health check,
  the trusted spoofable header or the timeout mismatch and explain how you would test it.
