# Interview questions: TCP vs UDP

### Q: What is the difference between TCP and UDP? Give an example of when you would use each.
**Mode:** no-ai

Both are layer 4 protocols on top of IP that add port numbers. TCP is
connection-oriented: a handshake first, then a reliable, ordered byte stream with
sequence numbers, ACKs and retransmission, plus flow control (the receive window) and
congestion control. That costs a round trip to set up and a 20 to 60 byte header.
UDP is connectionless: an 8-byte header, no setup, each send is one datagram that
arrives once, late, out of order or not at all; reliability is the application's
problem. I use TCP for APIs, databases and file transfer, where a missing byte is a
bug. I use UDP for DNS lookups, live voice or video and game state, where a late
packet is worthless, and it is the base for QUIC, which builds its own reliability.

**Follow-ups:**
- Is UDP faster? : No handshake and no waiting for retransmits, so lower latency; raw throughput depends on the application, since UDP has no congestion control of its own.
- What does a closed port return for each? : TCP: RST ("Connection refused"); UDP: usually ICMP Port Unreachable.

### Q: Why does DNS use UDP, and when does it use TCP?
**Mode:** no-ai

A typical lookup is one small question and one small answer. Over UDP that is one
packet each way with no handshake, so it is fast and the server keeps no connection
state, which matters for resolvers handling huge query rates. DNS falls back to TCP on
port 53 when the answer does not fit in the UDP response: the server sets the
truncated (TC) bit and the client retries over TCP. Zone transfers between servers use
TCP. DNS over TLS and DNS over HTTPS also run on TCP (or QUIC for some newer forms).
So firewalls must allow TCP 53 as well as UDP 53; blocking TCP breaks only some names,
which makes it a confusing bug.

**Follow-ups:**
- How would you test a DNS server over TCP? : `dig +tcp example.com @server`.
- What is EDNS0 in one line? : An extension that lets clients advertise a larger UDP buffer so bigger answers fit without TCP.

### Q: What is head-of-line blocking, and how does QUIC avoid it?
**Mode:** no-ai

TCP must hand bytes to the application in order. If segment 5 is lost and 6 to 10
arrive, the kernel holds 6 to 10 until 5 is retransmitted. HTTP/2 puts many requests
on one TCP connection, so one lost packet stalls every request on it, which hurts most
on lossy mobile networks. QUIC runs over UDP and does ordering per stream inside its
own protocol, so a loss stalls only the stream whose data was lost. It also combines
the transport and TLS 1.3 handshake, so a new connection can start sending in one round
trip, and since it lives in user space it can evolve without operating system kernel
upgrades. The trade-off: some networks block or throttle UDP, so browsers fall back to
HTTP/2 over TCP.

**Follow-ups:**
- Does QUIC still retransmit? : Yes; it is reliable, just per stream and in user space.
- Which port does HTTP/3 use? : UDP 443 typically.

### Q: A UDP-based metrics agent "works" in staging, but in production some metrics are simply missing and nothing logs an error. How do you investigate?
**Mode:** no-ai

With UDP, loss is silent by design, so I look for where datagrams are dropped. On the
receiver, `ss -uanp` shows the socket and its receive queue; `netstat -su` or
`nstat` shows "receive buffer errors" when the socket buffer overflows because the
app reads too slowly; raising `net.core.rmem_max` and the app's SO_RCVBUF, or reading
faster, fixes that. On the network, `tcpdump -ni any udp port 8125` on both ends shows
whether packets leave the sender and arrive at the receiver. Datagrams larger than
the path MTU get fragmented, and losing any fragment loses the whole datagram, so I
check sizes too. A firewall or security group might also allow only TCP. If the data
must not be lost, I would switch the agent to a TCP or HTTP transport.

**Follow-ups:**
- Why is there no error on the sender? : UDP has no ACKs; send() succeeds once the datagram leaves the socket.
- How would you prove loss rate? : Count sent vs received with counters or sequence numbers in the payload.

### Q: An AI assistant wrote this Kubernetes-style health check for a DNS server and says it proves the service is healthy. Review it.
**Mode:** ai-pair

```bash
# healthcheck.sh
nc -z -u 10.0.0.53 53 && echo healthy || exit 1
```

`nc -z -u` does not prove anything useful. UDP has no handshake, so "zero-I/O mode"
has nothing to wait for: OpenBSD nc sends a few probe bytes and reports success unless
an ICMP Port Unreachable comes back in time. It never checks for a DNS answer. A dropped packet, a
firewall, or a hung DNS process that still holds the socket all look "healthy". The
check must send a real query and validate the answer, for example
`dig +short +time=2 +tries=1 @10.0.0.53 health.example.com A | grep -q .`, or a
query for a name the server is authoritative for. I would also test TCP 53 with
`dig +tcp`. To verify, I would stop the DNS process and block it with iptables and
confirm the old check still says healthy while the new one fails.

**Follow-ups:**
- When is `nc -z` meaningful? : For TCP, where a completed handshake proves something is listening.
- What exit code does the new check return on SERVFAIL? : dig still exits 0, so you must check the answer content or the status, not only the exit code.
