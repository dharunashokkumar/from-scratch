---
id: net-url-journey
title: What happens when you type a URL and press Enter
track: networking
level: 2
minutes: 80
prerequisites: [net-cdn, net-tls, net-firewalls]
skills: [url-journey, dns-resolution, tls-handshake, http-request-flow, latency-budget, curl-timing, tcpdump, tshark, nginx-reverse-proxy, openssl]
interview_modes: [no-ai, ai-pair]
---

## Why it matters

"What happens when you type https://www.example.com and press Enter?" is the most asked networking question in backend, DevOps and SRE interviews, because one answer shows whether you can connect every lesson in this track. It is also the map you use at work: when a page is slow or broken, you walk this exact path and ask at each hop "did this step work, and how long did it take?".

## Picture

![diagram](diagram.d2)

Follow the numbers: the laptop reaches its router (ARP), asks DNS where the name lives, then its packets are NATed and routed across ISPs to the nearest CDN edge, which answers from cache or forwards to the origin's load balancer, app and database. The second diagram is the same story as a timeline.

![timeline](diagram-timeline.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** You want to send an order slip to "Example Stores" and get a parcel back. You do not know their address, so you ask the enquiry desk. You walk to your local post office. The post office writes its own return address on the envelope (and notes in a register that the reply is for you), and sorting offices pass it city to city. Example Stores has a branch in your city with copies of popular items, so the branch answers. Before you hand over the slip you phone the branch to check the line works, the branch shows an ID card stamped by an authority you trust, and you agree on a lock that only the two of you can open. Then the slip goes in, and the parcel comes back.

- URL = what you wrote on the slip: which shop (host), which counter (port), which item (path)
- DNS = the enquiry desk that turns the shop name into a postal address
- DNS cache with TTL = the address noted in your diary, "valid for 5 minutes"
- IP address = the full postal address with PIN code
- default gateway = your local post office; every letter for another city goes there first
- ARP = finding the name of the clerk at that post office's counter (the router's MAC address)
- NAT = the post office writes its own return address and keeps a register to hand replies back to you
- routers and BGP = sorting offices passing the envelope city to city
- CDN edge = the shop's branch in your city, holding copies of popular items
- TCP handshake = the phone check: "Hello?" "Hello, I can hear you." "Good, I can hear you too."
- TLS certificate = the branch's ID card, stamped by a trusted authority (the CA)
- SNI = telling the reception which shop you want, because many shops share one building
- TLS keys = the lock you agree on; only you and the branch can open the box
- HTTP request and response = the order slip and the parcel
- Cache-Control = "this price list is valid for one hour"; you do not ask again before then

Variants, with a 20 ms round trip (RTT) to the edge:

```
situation                           what is skipped                         wait before first byte
---------                           ---------------                         ----------------------
cold visit, TCP + TLS 1.3           nothing                                 DNS + 3 RTT (TCP, TLS, request)
cold visit, TCP + TLS 1.2           nothing; TLS 1.2 needs 2 RTT            DNS + 4 RTT
cold visit, HTTP/3 (QUIC)           TCP; QUIC does transport + TLS in 1 RTT DNS + 2 RTT
TLS 1.3 resumption with 0-RTT       the wait for the TLS handshake          DNS + 2 RTT (TCP, then data)
same tab, connection still open     DNS, ARP, TCP, TLS                      1 RTT
fresh copy in the browser cache     the whole network                       0
```

🎬 **What the system does, step by step**

First visit. Laptop 192.168.1.20, home router 192.168.1.1 (public address 203.0.113.7), ISP resolver 203.0.113.53, CDN edge 198.51.100.10. Nothing is cached anywhere except at the resolver's usual root data.

```
t (ms)  event                                         state after it
------  -----                                         --------------
0       Enter on https://www.example.com/             scheme https, host www.example.com, port 443, path /
                                                      HSTS: already https; HTTP cache: no entry
0       name lookup: browser cache, /etc/hosts,       all miss; systemd-resolved (127.0.0.53) must ask
          OS cache                                    upstream resolver 203.0.113.53
0       route for 203.0.113.53                        not in 192.168.1.0/24 -> via 192.168.1.1 dev wlan0
0       ARP "who has 192.168.1.1? tell 192.168.1.20"  ARP cache: 192.168.1.1 INCOMPLETE
2       ARP reply "192.168.1.1 is at aa:bb:cc:00:00:01" ARP cache: 192.168.1.1 aa:bb:cc:00:00:01 REACHABLE
2       UDP 192.168.1.20:40112 -> 203.0.113.53:53     query "A? www.example.com", IP TTL 64
          router forwards (TTL 63) and SNATs          NAT: udp 192.168.1.20:40112 <-> 203.0.113.7:40112
                                                      (port kept, it was free), UNREPLIED, short timer
7       resolver: no answer cached                    starts the walk at a root server
17        root server: referral                       resolver cache: com. NS a.gtld-servers.net ... (2 days)
33        .com server: referral                       cache: example.com. NS ns1.example.com,
                                                      glue ns1.example.com A 198.51.100.53
63        198.51.100.53: authoritative answer         cache: www.example.com. A 198.51.100.10, TTL 300 s
68      answer reaches the laptop through NAT         NAT entry: replied
                                                      OS and browser cache: www.example.com -> 198.51.100.10
68      route for 198.51.100.10                       via 192.168.1.1; ARP cache hit, no new ARP
68      SYN 192.168.1.20:51514 -> 198.51.100.10:443   laptop socket SYN-SENT, seq=1000
          router SNAT                                 NAT: tcp 192.168.1.20:51514 <-> 203.0.113.7:40001
                                                      <-> 198.51.100.10:443, SYN_SENT
88      SYN-ACK seq=7000 ack=1001 arrives             laptop ESTABLISHED; NAT entry SYN_RECV
88      ACK seq=1001 ack=7001 + ClientHello           NAT entry ESTABLISHED
                                                      ClientHello: SNI www.example.com, ALPN h2,http/1.1,
                                                      key share; laptop keeps its private half in RAM
98        edge gets ACK + ClientHello                 edge socket ESTABLISHED; edge computes shared secret
108     ServerHello, then encrypted: EncryptedExt,    laptop computes the same secret -> handshake keys
        Certificate, CertificateVerify, Finished      ALPN chosen: h2
108     browser checks the certificate                chain ends at a trusted root CA, SAN has
                                                      www.example.com, dates valid, signature valid
109     client Finished + HTTP/2 preface, SETTINGS,   application keys in RAM on both ends only
        HEADERS stream 1: GET /                       (curl would report time_appconnect = 0.109)
119       edge decrypts GET /, cache HIT              a MISS would add a round trip to the origin here
131     HEADERS :status 200 + DATA (12 KB of HTML)    first byte at 131 ms; stream 1 done
132     parser finds /app.css and /app.js             streams 3 and 5 on the SAME connection
154     200 for app.css and app.js                    page renders; DNS, ARP, NAT, TCP, TLS all stay warm
```

Reload 60 seconds later, same tab:

```
t (ms)  event                                         state after it
------  -----                                         --------------
0       reload                                        HTML cached with ETag "v1" but max-age=0: must ask
0       DNS: browser cache hit                        www.example.com -> 198.51.100.10, 240 s left; no packet
0       open HTTP/2 connection found                  no ARP, no SYN, no TLS; NAT entry just refreshed
0       HEADERS stream 7: GET /, If-None-Match "v1"   one request on the old connection
20      :status 304 Not Modified, no body             cached HTML reused; css and js still fresh
                                                      (max-age=3600), so not even asked for
21      page rendered                                 network cost: 1 RTT instead of DNS + 3 RTT
```

If the certificate's SAN did not include www.example.com, the first trace would stop at t=108: the browser shows a certificate error page, GET / is never sent, and the server's access log never sees the visit.

## Learn

### The 2-minute version

Say this first, in order, then let the interviewer pick a step to drill into.

1. The browser parses the URL: scheme https, host www.example.com, port 443 by default, path /. It checks HSTS and its own HTTP cache.
2. **DNS** turns the name into an IP: browser cache, OS cache, /etc/hosts, then a recursive resolver that asks root, .com and example.com's servers.
3. The OS sees the IP is not on the local subnet, so it sends to the default gateway; **ARP** finds the router's MAC.
4. The home router **NATs** the private source address to its public one; the ISP and other networks (glued by **BGP**) route the packet, often to a nearby **CDN edge**.
5. **TCP handshake** (SYN, SYN-ACK, ACK), then **TLS 1.3 handshake**: ClientHello with SNI and ALPN, server certificate checked against a trusted CA and the hostname, keys agreed.
6. The browser sends **GET /** over HTTP/2. A load balancer or reverse proxy picks a healthy app server, which may read a cache or database and returns HTML.
7. The browser parses HTML and fetches CSS, JS and images, reusing the same connection, then renders. Caches along the way (browser, CDN) make the next visit faster.

### Phase 1: the URL and the browser's own checks

A **URL** has parts: `https` (the scheme: which protocol), `www.example.com` (the host), an optional port (443 is the default for https, 80 for http), and the path `/`.

1. The browser splits the URL into these parts.
2. **HSTS** (HTTP Strict Transport Security): if you typed `http://` but the site sent a `Strict-Transport-Security` header before (or is on the browser's built-in preload list), the browser upgrades to https by itself, without sending the http request.
3. **HTTP cache**: a fresh cached response (allowed by `Cache-Control: max-age=...`) means no network at all. A stale one can be revalidated with `If-None-Match` (sending the **ETag**, a version label the server gave) and come back as `304 Not Modified`, which has no body.

### Phase 2: DNS, step by step

**DNS** (Domain Name System) turns a name into an IP address. A **resolver** is a server that does the lookup for you; a **recursive** resolver does the whole walk and caches the results.

1. The browser checks its own DNS cache.
2. The OS follows `/etc/nsswitch.conf`: `files` first, so a line in `/etc/hosts` wins, then DNS.
3. The OS asks the resolver in `/etc/resolv.conf`. On Ubuntu that is usually systemd-resolved's stub at 127.0.0.53, which has its own cache and forwards to the upstream resolver your network gave you (by DHCP).
4. The recursive resolver (your ISP's or a public one) answers from cache, or walks: a **root server** says "ask the .com servers" (a **referral**), a **.com server** says "ask example.com's servers, here are their names and addresses", and example.com's **authoritative** server gives the record.
5. Often the answer is a CNAME (an alias) to a CDN hostname that returns an edge IP near you.
6. Every record carries a **TTL** (time to live): how many seconds anyone may cache it.

Modern browsers also ask for an HTTPS record (RFC 9460) that can advertise HTTP/3. With both IPv6 (AAAA) and IPv4 (A) answers, the client races them ("Happy Eyeballs", RFC 8305).

Reading `dig` output line by line (from this lesson's lab, where dnsmasq answers for shop.lab):

```
$ dig shop.lab
;; ->>HEADER<<- opcode: QUERY, status: NOERROR, id: 21392
;; flags: qr aa rd ra; QUERY: 1, ANSWER: 1, AUTHORITY: 0, ADDITIONAL: 1
;; QUESTION SECTION:
;shop.lab.                      IN      A
;; ANSWER SECTION:
shop.lab.               0       IN      A       10.0.0.5
;; Query time: 0 msec
;; SERVER: 127.0.0.1#53(127.0.0.1) (UDP)
```

- `status: NOERROR`: the lookup worked. `NXDOMAIN` means the name does not exist; `SERVFAIL` means the resolver failed (often a broken upstream or DNSSEC).
- `flags`: `qr` this is a response, `aa` the answer is authoritative (dnsmasq owns this record), `rd` you asked for recursion, `ra` the server offers it.
- `QUESTION`: what was asked: name `shop.lab.`, class `IN` (internet), type `A` (IPv4 address).
- `ANSWER`: name, TTL in seconds (`0` here: dnsmasq serves its local records with TTL 0 by default, so nobody caches them), class, type, value.
- `SERVER`: which resolver answered, on port 53, over UDP. Plain `dig` asks the resolver in `/etc/resolv.conf` but never reads `/etc/hosts`, while `getent hosts` (and curl) follow nsswitch. That is why the two can disagree.

`dig +trace www.example.com` performs the root, TLD, authoritative walk itself and prints each referral, which is the quickest way to see where a broken delegation stops.

### Phase 3: the first hop (ARP)

1. The laptop (192.168.1.20/24) compares the destination with its own subnet. 198.51.100.10 is not in 192.168.1.0/24.
2. The routing table says: send it to the **default gateway** 192.168.1.1.
3. To put a frame on Wi-Fi or Ethernet, the laptop needs the gateway's **MAC address** (the hardware address on the local link). **ARP** (Address Resolution Protocol) asks the whole LAN "who has 192.168.1.1?" and the router replies with its MAC.
4. The answer is cached. `ip neigh` shows it: `192.168.1.1 dev wlan0 lladdr aa:bb:cc:00:00:01 REACHABLE`.

ARP never crosses the router: every hop does its own layer 2 delivery. The laptop never learns the server's MAC.

### Phase 4: NAT, the ISP and BGP

1. The router rewrites the source 192.168.1.20:51514 to its public IP, for example 203.0.113.7:40001 (**NAT**, network address translation), and stores the mapping in its connection table so replies find their way back.
2. It decreases the packet's IP **TTL** (a hop counter, unrelated to DNS TTL) by 1 and forwards it to the ISP.
3. Your ISP may add another NAT layer (CGNAT, 100.64.0.0/10).
4. Between networks, routers forward hop by hop using routes learned by **BGP** (Border Gateway Protocol, how networks tell each other which addresses they can reach).

`traceroute -n www.example.com` shows these hops. Each line is one router: its address and three round-trip times. `* * *` means that hop did not answer the probe, which is common and not by itself a problem.

```
 1  192.168.1.1     1.812 ms   1.623 ms   1.701 ms
 2  203.0.113.1     6.204 ms   5.911 ms   6.388 ms
 3  * * *
 4  198.51.100.10  20.105 ms  19.842 ms  20.367 ms
```

### Phase 5: the CDN edge

Large sites put edges in many cities. DNS steering or **anycast** (the same IP announced from many places, BGP picks the nearest) brings you to a close edge. The edge terminates TLS, serves cached objects, and forwards misses to the origin over a connection it keeps warm.

### Phase 6: TCP

Three-way handshake, one round trip (RTT): SYN (seq=1000), SYN-ACK (seq=7000, ack=1001), ACK (seq=1001, ack=7001). Each side acknowledges the other's sequence number plus one. Then the kernel's congestion control starts slow and grows (**slow start**), which is why the first kilobytes of a cold connection are slower than later ones.

### Phase 7: TLS 1.3, step by step (RFC 8446)

1. **ClientHello**: carries **SNI** (Server Name Indication: which site, because one IP hosts many), **ALPN** (which HTTP version the client speaks: h2 or http/1.1) and a **key share** (the public half of a one-time key pair).
2. **ServerHello**: the server's key share. Both sides now compute the same shared secret; everything after this is encrypted.
3. **Certificate** chain and **CertificateVerify**, a signature proving the server owns the certificate's private key. Then the server's **Finished**.
4. The client checks the chain up to a root CA it trusts, the hostname against the certificate's **SAN** (Subject Alternative Name list), and the validity dates.
5. The client sends its **Finished**, and the first HTTP request can go in the same flight. One RTT in total.

SNI is visible on the wire unless Encrypted Client Hello is used.

Reading `curl -v` output line by line (real output from the lab, trimmed):

```
* Host shop.lab:8443 was resolved.
* IPv4: 10.0.0.5
*   Trying 10.0.0.5:8443...
* Connected to shop.lab (10.0.0.5) port 8443
* ALPN: curl offers h2,http/1.1
* TLSv1.3 (OUT), TLS handshake, Client hello (1):
* TLSv1.3 (IN), TLS handshake, Server hello (2):
* TLSv1.3 (IN), TLS handshake, Encrypted Extensions (8):
* TLSv1.3 (IN), TLS handshake, Certificate (11):
* TLSv1.3 (IN), TLS handshake, CERT verify (15):
* TLSv1.3 (IN), TLS handshake, Finished (20):
* TLSv1.3 (OUT), TLS handshake, Finished (20):
* SSL connection using TLSv1.3 / TLS_AES_256_GCM_SHA384 / X25519 / RSASSA-PSS
* ALPN: server accepted h2
*  subject: CN=shop.lab
*  expire date: Jan 20 14:14:52 2027 GMT
*  subjectAltName: host "shop.lab" matched cert's "shop.lab"
*  issuer: CN=Lab Root CA
*  SSL certificate verify ok.
> GET / HTTP/2
> Host: shop.lab:8443
* TLSv1.3 (IN), TLS handshake, Newsession Ticket (4):
< HTTP/2 200
< server: nginx/1.24.0 (Ubuntu)
< content-length: 22
* Connection #0 to host shop.lab left intact
```

- `was resolved` / `IPv4: 10.0.0.5`: Phase 2 done.
- `Trying` means the SYN went out; `Connected` means the TCP handshake finished. A hang between these two lines is a TCP problem (drop or route).
- `(OUT)` lines are sent by curl, `(IN)` lines received. The numbers in brackets are the TLS message types.
- `SSL connection using`: TLS version / cipher for the data / key exchange group / signature algorithm on the certificate.
- `ALPN: server accepted h2`: HTTP/2 will be used.
- `subject`, `expire date`, `subjectAltName ... matched`, `issuer`, `verify ok`: the four certificate checks passed. A failure prints the reason here and stops.
- `>` lines: the request curl sent. `<` lines: the response headers.
- `Newsession Ticket`: the server gives a ticket so a later connection can resume faster.
- `left intact`: the connection stays open for reuse.

### Phase 8: HTTP, the proxy and the app

`GET /` with `:authority: www.example.com` over HTTP/2 (RFC 9113). Behind the edge, a load balancer or reverse proxy (often terminating TLS again) adds `X-Forwarded-For` with the client IP and chooses a healthy backend. The app may hit Redis (fast) and the database (slower), then returns `200 OK` with HTML, compressed, with caching headers. If the proxy cannot get an answer from any backend it returns its own error: `502 Bad Gateway` (bad or no response) or `504 Gateway Timeout` (no response in time).

### Phase 9: rendering

The HTML references CSS, JS, fonts and images. Same-origin requests reuse the open connection, multiplexed as parallel HTTP/2 **streams** (numbered 1, 3, 5... for client requests). Other origins need their own DNS, TCP and TLS, which is why sites use `preconnect` hints. With HTTP/3 (RFC 9114) over QUIC (RFC 9000, UDP 443), transport and TLS setup share one round trip; browsers usually learn a site supports it from an `Alt-Svc` header or the HTTPS DNS record.

### Latency budget (illustrative numbers)

| Phase | Cold visit | Repeat visit |
|---|---|---|
| DNS | 1 RTT to resolver + its own lookups (0 to 100+ ms) | 0, cached |
| TCP handshake | 1 RTT | 0, connection reused |
| TLS 1.3 handshake | 1 RTT | 0 reused (resumed sessions still take 1 RTT unless 0-RTT is used) |
| Request to first byte | 1 RTT + server time | 1 RTT + server time |
| Download | size and bandwidth, slow start | same |

With a 20 ms RTT to a nearby edge, a cold first byte takes about 60 ms plus DNS plus server time. With a 200 ms RTT to an origin on another continent, the same three round trips cost 600 ms before the server even starts. That arithmetic is the reason CDNs terminate TLS close to users.

`curl -w` shows the same budget for one request (all times are seconds since the start, so they grow):

```
$ curl -s -o /dev/null -w '%{time_namelookup} %{time_connect} %{time_appconnect} %{time_starttransfer} %{time_total}\n' https://www.example.com/
0.068 0.088 0.109 0.131 0.132
```

Worked example, matching the trace above. Subtract each number from the next:
1. DNS: 0.068 = 68 ms (cold resolver walk).
2. TCP: 0.088 - 0.068 = 20 ms = one RTT.
3. TLS: 0.109 - 0.088 = 21 ms = one RTT plus 1 ms of certificate checking.
4. Waiting for the first byte: 0.131 - 0.109 = 22 ms = one RTT plus 2 ms at the edge (a cache hit).
5. Download: 0.132 - 0.131 = 1 ms, because 12 KB fits in the first flight.

If step 4 were 900 ms instead, the network is fine and the server (or something behind it) is slow.

### Troubleshooting the journey

| Symptom | Command | What you would see | Meaning |
|---|---|---|---|
| `Could not resolve host` (curl exit 6) | `dig www.example.com`, `getent hosts www.example.com` | NXDOMAIN, SERVFAIL, or a timeout to the resolver | DNS phase: wrong name, broken zone or unreachable resolver |
| Works by IP, fails by name | same | dig and getent disagree | `/etc/hosts` overrides, or a different resolver |
| `curl -v` stops at `Trying ...` | `tcpdump -ni any host 198.51.100.10` | SYNs leave, nothing returns | TCP phase: a firewall, security group or route drops it |
| `Connection refused` (exit 7) | `ss -ltn` on the server | nothing on that IP:port | reached the host; service down or bound elsewhere |
| `SSL certificate problem: certificate has expired` | `openssl s_client -connect host:443 -servername host` | `notAfter` in the past | TLS phase: renew the certificate |
| `unable to get local issuer certificate` | same | chain ends without the intermediate | server does not send the intermediate certificate, or the client lacks the root CA |
| `no alternative certificate subject name matches` | same, then `openssl x509 -noout -ext subjectAltName` | SAN lacks the name you used | wrong certificate, often wrong SNI or default vhost |
| `502` or `504` from the proxy | proxy error log, `curl` to the backend directly | backend refuses or is too slow | app phase behind the proxy |
| Slow only on the first visit | `curl -w` twice in one command | first line has big connect and appconnect | round trips to a far server; a CDN or connection reuse helps |
| Works with curl, not the browser | try a private window | works there | browser cache, HSTS, or an extension |

### Common mistakes in answers

- Saying ARP finds the server's MAC address across the internet. ARP is local to one link.
- Putting TLS before TCP (TLS runs on top of TCP; only QUIC merges them).
- Saying the root servers return the site's IP. They only point to the TLD servers.
- Forgetting the certificate check, NAT, or that most sites answer from a CDN edge.
- Mixing up the two TTLs: DNS TTL is cache lifetime in seconds, IP TTL is a hop counter.

## Do it

Open the lab for this lesson. You will build the whole journey inside one container: dnsmasq as the resolver for shop.lab, your own CA and certificate, a Python app behind an nginx TLS reverse proxy, then measure each phase with `curl -w`, capture the exchange with tcpdump, and pick out the DNS query, the SYN, the ClientHello and the decrypted HTTP/2 response with tshark.

## Check yourself

Take the quiz. It asks you to order the phases, read a `curl -w` timing line, read `dig` and `curl -v` output, and spot which step a symptom points to.

## Interview angle

- The full story, in order, in about two minutes, then depth on whichever step they pick (DNS recursion, TLS certificate checks, load balancing).
- Latency: where time goes on a cold vs warm visit, and why CDNs, connection reuse, HTTP/2 and HTTP/3 help.
- Debugging version: "the page is slow for users in one country" or "it works with curl but not in the browser"; answer with `dig`, `curl -w`, `curl -v`, `openssl s_client`.
- Common follow-ups: what SNI is for, what changes with HTTP/3, where the client IP is lost behind a proxy (X-Forwarded-For).

No-AI rounds: draw the path and the timeline from memory and talk through it. AI-pair rounds: you are handed an AI-written explanation or timing analysis and must catch the wrong step (ARP across the internet, TLS before TCP, root servers returning IPs) and fix it.
