### Q: What happens when you type https://campuscart.in/menu and press Enter?
**Mode:** no-ai

I'll go layer by layer and stop me anywhere. DNS: the browser and OS caches
first, then the stub resolver asks a recursive resolver, which walks root,
.in and campuscart.in's authoritative servers; the answer (often a CNAME to a
CDN, then an A record) is cached for its TTL in seconds. TCP: SYN, SYN-ACK,
ACK to port 443, one round trip. TLS 1.3: ClientHello with SNI and ALPN; the
server's certificate is checked for name, chain and expiry, keys are agreed;
one more round trip (two with TLS 1.2). HTTP/2: GET /menu with the Host
header. A CDN edge answers on a cache HIT; on a MISS it goes through the load
balancer to the app, which may query its database and cache. 200 comes back
and the browser parses the HTML and fetches the CSS, JS and images, mostly
over the same connection. A cold request costs DNS plus 2 RTT of setup plus
the server's time.

**Follow-ups:**
- Who sets the TTL, and why lower it a day before a migration?
- What changes in this walk-through with HTTP/3?
- Where does TLS end in your drawing, and why does that matter for the load balancer?

### Q: A request's time_starttransfer is 0.87 s. Is the server slow?
**Mode:** no-ai

Not necessarily: curl -w times are cumulative from the start. I subtract:
DNS is time_namelookup, TCP is connect minus namelookup, TLS is appconnect
minus connect, and the server wait is starttransfer minus pretransfer. If
DNS, TCP and TLS add up to 112 ms, the server wait is about 0.76 s; then I
look one layer deeper behind the web server, for example an upstream-time
header from nginx, app logs with query timing, or ss on the host to see new
database connections per request and a SYN-SENT that may be waiting for a
1 s retransmit.

**Follow-ups:**
- What would make the TCP phase large but everything else normal?
- How would you tell an app problem from a database problem from outside?

### Q: Where does TIME_WAIT live, and when is it a problem?
**Mode:** no-ai

On the side that closed the connection first, for 60 s on Linux, so late
packets of the old connection cannot be mistaken for a new one with the same
four-tuple. It becomes a problem when one side opens and closes many short
connections to the same destination: each one holds a local ephemeral port
for a minute, and with the default range of about 28,000 ports (32768-60999)
a client making more than a few hundred new connections a second to one
server can run out ("Cannot assign requested address"). The fix is reuse:
keep-alive, HTTP connection pools, a database pool or PgBouncer.

**Follow-ups:**
- Why is CLOSE_WAIT piling up a different kind of bug?
- Would tcp_tw_reuse fix it? What would you rather change?

### Q: Students in one city say the site is slow; everywhere else it is fine. How do you approach it?
**Mode:** no-ai

I scope first: which city, which pages, since when, all users or some ISPs.
Then I measure from that city (a probe, a friend's laptop or synthetic
checks) with curl -w and compare per phase with a good city. A larger TCP
time means a longer path, which points at DNS steering users to a far region
or a CDN edge that is far; a large server wait with x-cache: MISS means the
edge is not caching for them (cache-control, Vary or a cookie that makes the
response private). I check dig from that city to see which IPs they get, and
the response headers. Then I fix the cause and prove it with the cache hit
ratio and p95 time to first byte from that city.

**Follow-ups:**
- traceroute shows a jump at hop 6 that stays. What does that tell you, and what does it not?
- How would you build an alert that would have caught this before the students did?

### Q: You practise this round with an AI assistant. How do you use it without fooling yourself?
**Mode:** ai-pair

I do the walk-through and the probes alone first, timed, because the real
round is a No-AI conversation. Then in AI-pair practice I give the assistant
real captures and ask narrow things: "which TLS version is this curl -v
using and how many round trips did it cost?", "give me three hypotheses for
this 1.2 s wait and the command that would rule each out". I check every
claim against the capture or a man page before I accept it, because
networking answers are full of half-truths (TIME_WAIT "on the server",
DNS TTL "in hops"). I keep a list of what it got wrong and why; that list is
the most useful thing I take into the No-AI round.

**Follow-ups:**
- The assistant says TLS 1.3 needs two round trips. How do you settle it from a capture?
- What would you never ask the assistant in this practice, and why?
