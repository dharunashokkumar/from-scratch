# Interview questions: HTTP/2 and HTTP/3

### Q: Compare HTTP/1.1, HTTP/2 and HTTP/3. What problem does each new version solve?
**Mode:** no-ai

All three share the same semantics: methods, status codes, headers. HTTP/1.1 is text over TCP; one connection carries one request at a time, so a slow response blocks the ones behind it, and browsers open about six connections per host to get parallelism, each with its own TCP and TLS setup. HTTP/2 keeps TCP and TLS but switches to binary frames and multiplexes many streams over one connection, with HPACK header compression; it is negotiated with ALPN during the TLS handshake. That fixes head-of-line blocking at the HTTP layer but not at TCP: one lost packet stalls every stream. HTTP/3 moves the streams into QUIC over UDP: loss affects only its own stream, TLS 1.3 is built in so a new connection needs 1 RTT instead of 2, resumption can use 0-RTT, and connection IDs let a connection survive an IP change. I check what a site negotiates with `curl -sv -o /dev/null https://example.com` (ALPN lines) or `curl -w '%{http_version}'`.

**Follow-ups:**
- Is HTTP/2 always faster? : Not on lossy links; TCP head-of-line blocking on one connection can be worse than six HTTP/1.1 connections.
- What is HPACK protecting against compared with plain gzip of headers? : It was designed to avoid compression attacks like CRIME that broke gzip-compressed headers in SPDY.

### Q: Explain head-of-line blocking. Where does it exist in HTTP/1.1, HTTP/2 and HTTP/3?
**Mode:** no-ai

Head-of-line blocking is when one stuck item at the front of a queue delays everything behind it. In HTTP/1.1 it is at the HTTP layer: responses on a connection come back in order, so one slow response blocks the next requests on that connection. HTTP/2 fixes that by interleaving frames of independent streams, but it still runs on one TCP byte stream, and TCP must deliver bytes in order: if a segment is lost, the kernel holds all later data, including frames for other streams, until the retransmission arrives. HTTP/3 runs on QUIC, where each stream has its own ordering and loss recovery, so a lost packet only delays the streams whose data it carried. There is still ordering within a single stream, which is unavoidable. This is why HTTP/3 helps most on mobile and lossy networks and matters little inside a data center.

**Follow-ups:**
- Why not just fix TCP? : TCP is in every kernel and in middleboxes that inspect it, so changes deploy very slowly; QUIC lives in user space on UDP and can evolve with the application.
- What did HTTP/1.1 pipelining try to do? : Send several requests without waiting, but responses still had to come back in order, and broken proxies made browsers disable it.

### Q: We enabled HTTP/3 on our CDN. How do clients find out, and what can stop them from using it?
**Mode:** no-ai

A client cannot know a server speaks QUIC in advance, so the first connection is TCP with h2 or HTTP/1.1. The server sends an `alt-svc: h3=":443"; ma=86400` header; the client remembers it for the max-age and tries QUIC to UDP 443 on later connections, racing or falling back to TCP if QUIC fails. Clients can also learn it earlier from a DNS HTTPS record, which advertises supported ALPN values. Things that stop h3: firewalls or security groups that allow only TCP 443, which is common in corporate networks; middleboxes that rate-limit or drop UDP; clients without HTTP/3 support (for example curl builds without it, like Ubuntu 24.04's); and origin load balancers that do not listen on UDP. Failure is silent because of the fallback, so I check what was negotiated in browser dev tools (Protocol column shows h3) and server-side metrics per protocol, and test reachability of UDP 443 from the network in question.

**Follow-ups:**
- What does ma mean in Alt-Svc? : Max age in seconds the client may remember the alternative.
- Does HTTP/3 need a different certificate? : No, the same TLS certificate is used inside QUIC.

### Q: What is 0-RTT in QUIC and TLS 1.3, and what is the risk?
**Mode:** no-ai

When a client resumes a session with a server it talked to before, it can use a pre-shared key from the earlier session to encrypt application data in its very first flight, so the request leaves with the ClientHello and the response can come back after one round trip instead of two. The risk is replay: early data has no protection against an attacker who captures that first flight and sends it again, so the server may process the same request twice. Therefore servers should accept 0-RTT only for idempotent, safe requests like GET without side effects, and reject or delay others, for example by answering 425 Too Early so the client retries after the handshake. Many deployments enable 0-RTT only at the CDN edge for cacheable GETs. Full new connections in QUIC take 1 RTT; 0-RTT is only for resumption.

**Follow-ups:**
- Does 0-RTT data have forward secrecy? : No, it is encrypted with keys derived from the resumption secret, so it has weaker guarantees than the rest of the connection.
- Who decides whether a request is replay-safe? : The application; the server or CDN must be configured accordingly.

### Q: An AI assistant produced this nginx config and claim for "enable HTTP/2 and HTTP/3" on an Ubuntu 24.04 server. Review it.
**Mode:** ai-pair

```nginx
# Works on any nginx version.
server {
    listen 443 ssl;
    http2 on;
    listen 443 quic reuseport;
    add_header Alt-Svc 'h3=":443"; ma=86400';
    ssl_certificate     /etc/ssl/example.com.pem;
    ssl_certificate_key /etc/ssl/example.com.key;
}
# HTTP/2 removes head-of-line blocking completely, so HTTP/3 is optional.
# Only TCP 443 needs to be open in the security group.
```

Ubuntu 24.04 ships nginx 1.24. The `http2` directive only exists from nginx 1.25.1, and `listen ... quic` from 1.25.0, so `nginx -t` fails with "unknown directive http2". On 1.24 HTTP/2 is enabled with `listen 443 ssl http2;`, and HTTP/3 needs a newer nginx, for example from nginx.org's own packages. The comment about head-of-line blocking is wrong: HTTP/2 removes it at the HTTP layer, but TCP still has it, which is the main reason HTTP/3 exists. The firewall note is wrong too: QUIC is UDP, so UDP 443 must be open, otherwise clients see the Alt-Svc header, fail on QUIC and silently fall back. To verify: `nginx -v` and `nginx -t`; `curl -sv -o /dev/null https://example.com` showing `ALPN: server accepted h2`; for h3, a curl build with HTTP/3 (`curl --http3 -I`) or browser dev tools, and `ss -lunp | grep 443` to confirm nginx listens on UDP.

**Follow-ups:**
- Why does Alt-Svc need to be sent on the TCP response? : Clients learn about h3 only from an earlier TCP response (or DNS HTTPS records).
- What is reuseport for? : Lets several worker processes each bind the UDP port so the kernel spreads QUIC packets across them.

### Q: Our load balancer terminates HTTP/2 from browsers. What does the backend app see, and when does that matter? (Practical round)
**Mode:** no-ai

Most load balancers and CDNs terminate the client's TLS and HTTP/2 or HTTP/3 connection and open their own connections to the backends, often HTTP/1.1 with keep-alive, sometimes HTTP/2. So the app usually sees HTTP/1.1 requests from the load balancer's IP, with the original client IP in X-Forwarded-For and the original scheme in X-Forwarded-Proto. That is fine for normal REST traffic, because semantics are the same. It matters when the app needs HTTP/2 end to end: gRPC (streams and trailers) breaks if any hop downgrades to HTTP/1.1, so the LB must support gRPC or HTTP/2 to targets. It also matters for streaming responses and long-lived connections (timeouts on the LB), and for debugging: an "HTTP/2 protocol error" in the browser comes from the edge, not from the app. I check by logging the protocol at the backend and with `curl -v` at the edge.

**Follow-ups:**
- What is h2c and when would you use it? : HTTP/2 without TLS, by prior knowledge; for internal hops such as a proxy to a gRPC backend inside a trusted network.
- Why might you still want HTTP/2 to the backends? : Fewer connections and multiplexing for many concurrent requests, and it is required for gRPC.
