# Interview questions: What happens when you type a URL and press Enter

### Q: What happens when you type https://www.example.com into a browser and press Enter?
**Mode:** no-ai

The browser parses the URL (https, host, port 443, path /) and checks HSTS and its cache. It resolves the name: browser cache, OS cache, /etc/hosts, then a recursive resolver, which if needed walks root, .com and example.com's authoritative servers; often the answer is a CNAME to a CDN. The OS sees the IP is off-subnet, ARPs for the gateway, and the home router NATs the packet to its public IP; ISPs route it using BGP to a nearby CDN edge. The browser does the TCP handshake, then TLS 1.3: ClientHello with SNI and ALPN, the server's certificate is verified against trusted CAs and the hostname. Then GET / over HTTP/2. The edge serves from cache or forwards to the origin's load balancer, which picks a healthy app server that reads cache or database and returns HTML. The browser parses it, fetches CSS, JS and images over the same connection, and renders. I can go deeper on any step, and I would measure it with `curl -w` and `curl -v`.

**Follow-ups:**
- How many round trips before the first byte on a cold connection? : DNS (if not cached), plus TCP 1, TLS 1.3 1, request 1, so about 3 RTT plus server time.
- What if the site is HTTP/3? : QUIC over UDP 443 merges transport and TLS setup into 1 RTT; the browser learns about it from Alt-Svc or the HTTPS DNS record.
- Where can caching happen? : Browser HTTP cache, DNS caches, CDN edge, reverse proxy, app cache like Redis.

### Q: Go deeper on DNS. The resolver has nothing cached. What exactly happens?
**Mode:** no-ai

My machine's stub resolver sends a recursive query (UDP 53, TCP for large answers) to the resolver in /etc/resolv.conf. That resolver does iterative queries: it asks a root server, which does not know the answer but refers it to the .com TLD servers; the .com servers refer it to example.com's authoritative name servers; those return the record, for example a CNAME to a CDN name, which the resolver then resolves the same way to an A or AAAA record. The resolver caches each answer for its TTL and returns the final answer to me. I can see this with `dig +trace www.example.com`, and check what my machine actually uses with `getent hosts` (which honours /etc/hosts) versus `dig` (which only asks DNS).

**Follow-ups:**
- Why might `dig` and `curl` disagree? : curl uses the system resolver path (nsswitch, /etc/hosts), dig talks to DNS directly.
- What does a low TTL cost? : More queries and latency, but faster failover when you change the record.

### Q: Users in one country say the homepage takes 3 seconds; everyone else is fine. Walk me through it.
**Mode:** no-ai

First scope it: one country, all ISPs or one, all pages or one, since when, any deploy or DNS change. Then I measure the phases from a vantage point in that country (a test agent or a user's `curl -w` with time_namelookup, time_connect, time_appconnect, time_starttransfer). If DNS is slow, check their resolver and our authoritative servers. If connect is slow, they are routed to a far edge or origin: check `dig` to see which edge IP they get, and `traceroute` or `mtr` for the path; maybe our CDN steering or anycast sends them across a continent. If TLS is slow, it is RTT again or OCSP or certificate chain problems. If time to first byte is slow but connect is fast, it is cache misses at that edge or the origin. Mitigate first (steer traffic to a healthy region or edge), then find root cause with the CDN provider.

**Follow-ups:**
- How do you tell RTT problems from server problems in curl -w? : Connect minus namelookup is about one RTT; starttransfer minus appconnect is one RTT plus server time.
- What tool shows the path with loss per hop? : mtr (or traceroute repeated).

### Q: An AI assistant gave a candidate this explanation. Find the mistakes.
**Mode:** ai-pair

```
1. The browser asks the root DNS server, which returns the IP of www.example.com.
2. The laptop sends an ARP request to find the MAC address of the web server.
3. The browser starts the TLS handshake, then opens the TCP connection.
4. The server sends its certificate; the browser checks that the certificate's CN matches.
5. The browser sends GET / and the server returns the page.
```

Line 1: root servers never return the site's IP; they refer the resolver to the TLD servers, and the recursive resolver (not usually the browser) does the iteration, after caches and /etc/hosts. Line 2: ARP is link-local; the laptop ARPs for its default gateway, never for a server across the internet. Line 3 is backwards: TCP first, then TLS on top of it (only QUIC merges them). Line 4: clients match the hostname against the Subject Alternative Name; modern browsers ignore the CN, and they also check the chain to a trusted root and the validity dates. Missing entirely: NAT at the router, routing via BGP, the CDN or load balancer, and subresource requests. I would verify with `dig +trace`, `ip neigh` (only the gateway appears), `tcpdump` showing SYN before ClientHello, and `openssl s_client -connect www.example.com:443 -servername www.example.com` to see the SAN.

**Follow-ups:**
- What does `-servername` do in openssl s_client? : Sets SNI; without it a multi-site server may return a default certificate.
- Where would you see the ClientHello? : `tshark -Y 'tls.handshake.type==1'` on a capture of port 443.

### Q: What is the difference between a forward proxy, a reverse proxy and a load balancer in this journey?
**Mode:** no-ai

A forward proxy sits near clients and makes requests on their behalf (a company proxy). A reverse proxy sits in front of servers and receives requests on their behalf: it terminates TLS, routes by host or path, caches, compresses and adds headers like X-Forwarded-For. A load balancer spreads requests across several healthy backends; at layer 4 it forwards TCP connections, at layer 7 it reads HTTP and can route by path or header. In practice nginx, HAProxy, Envoy or a cloud ALB is both reverse proxy and L7 load balancer. In this journey the CDN edge is a reverse proxy near users, and the origin LB is a reverse proxy plus load balancer in front of the app servers.

**Follow-ups:**
- How does the LB know a backend is healthy? : Active health checks (for example GET /health) and passive ones (errors and timeouts on real traffic).
- Where does TLS end? : Usually at the edge or LB; re-encrypting to backends is common for compliance.

### Q: Campus round: Which protocols and ports are used when you open an HTTPS website?
**Mode:** no-ai

DNS on UDP port 53 (TCP 53 for large answers or zone transfers) to resolve the name; ARP (no port, layer 2) to find the gateway's MAC; TCP to port 443 for the connection, from a random ephemeral client port; TLS on top of TCP for encryption; HTTP (HTTP/1.1 or HTTP/2) inside TLS. If the site supports HTTP/3, the browser uses QUIC over UDP port 443 instead of TCP. Plain HTTP uses TCP 80.

**Follow-ups:**
- Which layer is each at? : ARP link, IP network, TCP/UDP transport, TLS between transport and application, DNS and HTTP application.
- What is an ephemeral port? : A short-lived source port the OS picks for the client side of a connection (32768-60999 by default on Linux).
