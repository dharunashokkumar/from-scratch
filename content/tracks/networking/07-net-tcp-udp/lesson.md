---
id: net-tcp-udp
title: TCP vs UDP
track: networking
level: 1
minutes: 55
prerequisites: [net-layers, net-ip-subnets]
skills: [tcp, udp, reliability, head-of-line-blocking, quic, tcpdump, nc]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every service you run picks one of two transport protocols, and the choice shows up
in tickets: a firewall rule opened for TCP 53 but not UDP 53 breaks DNS, a health check
that "connects" to a UDP port proves nothing, a video call that is fine on Wi-Fi
freezes on a lossy mobile link, and HTTP/3 traffic is invisible to a tool that only
watches TCP. Knowing what TCP promises and what UDP does not lets you read these in
seconds.

## Picture
![diagram](diagram.d2)

Left: TCP sets up a connection, numbers the bytes, and resends what was not
acknowledged. Right: UDP just sends datagrams; a lost one is simply gone, and only the
application could notice.

## 💡 Understand it simply

🏠 **Real-life picture.** You must send a 30-page project report from Delhi to a friend in
Chennai by post. You have two ways to do it.

The **TCP way** is like a careful registered-post deal. First you phone your friend: "Shall I
send?", "Yes, send", "OK, starting" (the handshake). You write a running number on every page.
Your friend posts back a small reply card: "I have everything up to page 10". If no card
arrives in time, you send a copy of the missing page again. Your friend never reads page 12
before page 11; out-of-order pages wait on the desk until the gap is filled. If the friend's
desk is full, they write "stop for now". If the post office is jammed, you send fewer pages at
a time.

The **UDP way** is dropping postcards in the red letterbox. Each postcard stands alone. No phone
call first, no numbers from the post office, no reply cards. If a postcard is lost, it is just
gone, and nobody tells you. Your friend only finds out if you wrote your own numbers on the
cards.

- IP = the postal service itself (moves envelopes between towns, sometimes loses some)
- port = the flat number in your friend's building (which person, which program, gets it)
- TCP = registered post with numbered pages, reply cards and resending
- UDP = loose postcards, no replies, no resending
- handshake (SYN, SYN-ACK, ACK) = the short phone call before the pages start
- sequence number = the running number on the pages (TCP counts bytes, not pages)
- ACK number = the reply card: "I have everything before this number, send this one next"
- retransmission timer = how long you wait for a reply card before sending a copy
- window (flow control) = how much space is left on your friend's desk
- congestion control = sending fewer at once when the post office is jammed
- datagram = one postcard: one send, one piece, delivered whole or not at all
- checksum = a quick check that the card was not damaged; a damaged one is thrown away

```
choice        plain meaning                                  consequence
TCP           numbered pages, reply cards, resend missing    everything arrives once, in order;
              pages, phone call first                        costs 1 round trip to start; one
                                                             lost page delays all pages behind it
UDP           independent postcards, no replies              no setup, tiny 8-byte header; a lost
                                                             card is gone; the app must notice
QUIC (on UDP) the sender's own program numbers and resends   reliable like TCP, but a lost page
              pages, per chapter                             only delays its own chapter (stream)
```

🎬 **What the system does, step by step**

Trace 1: TCP sends 3000 bytes and one segment is lost (client 10.0.0.9, server 10.0.0.5).

```
event                                         state after it
-----                                         --------------
server app: listen(:9000)                     server socket 0.0.0.0:9000 LISTEN
client app: connect(10.0.0.5:9000)            client picks port 51514; SYN-SENT
 pkt1  10.0.0.9:51514 > 10.0.0.5:9000  [S]    seq=1000
 pkt2  10.0.0.5:9000 > 10.0.0.9:51514  [S.]   seq=5000 ack=1001
                                              client: ESTABLISHED
 pkt3  10.0.0.9:51514 > 10.0.0.5:9000  [.]    seq=1001 ack=5001
                                              server: ESTABLISHED
client app: send(3000 bytes)                  kernel cuts it into 3 segments of 1000
 pkt4  client > server [P.] seq=1001:2001     arrives; server holds bytes 1001-2000
                                                server app can read 1000 bytes
 pkt5  client > server [P.] seq=2001:3001     LOST (a busy router dropped it)
 pkt6  client > server [P.] seq=3001:4001     arrives; kept aside, hole at 2001-3000
                                                server app reads nothing new
 pkt7  server > client [.]  ack=2001          "I have everything before 2001"
 pkt8  server > client [.]  ack=2001          duplicate ACK: "still only before 2001"
                                                (with SACK it adds: "but I hold 3001-4000")
client: nothing acks 2001-3000 in time        retransmission timer (rto, 200 ms or
                                                more on Linux) runs out
 pkt9  client > server [P.] seq=2001:3001     the copy arrives; hole filled
                                                server holds 1001-4000 with no gap
                                                server app reads the other 2000 bytes, in order
 pkt10 server > client [.]  ack=4001          client: all 3000 bytes confirmed,
                                                drops its saved copy; send buffer empty
```

Trace 2: UDP sends three readings and one datagram is lost (same two hosts).

```
event                                         state after it
-----                                         --------------
server app: bind(:9001)                       server socket 0.0.0.0:9001 UNCONN
                                                (UDP has no LISTEN and no connection)
client app: sendto("reading 1\n")             no handshake; kernel picks port 41000
 dgram1  10.0.0.9:41000 > 10.0.0.5:9001       UDP, length 10; arrives
                                                server queue: [reading 1]
server app: recvfrom()                        gets "reading 1\n" (one datagram, whole)
client app: sendto("reading 2\n")             returns 10: "sent" (it only left the host)
 dgram2  10.0.0.9:41000 > 10.0.0.5:9001       LOST on the way; no reply, no resend
client app: sendto("reading 3\n")             returns 10
 dgram3  10.0.0.9:41000 > 10.0.0.5:9001       arrives; server queue: [reading 3]
server app: recvfrom()                        gets "reading 3\n"
server app: recvfrom()                        queue empty; the call waits forever
                                                result: server has 1 and 3,
                                                client believes all 3 were delivered
```

If you copy a file over plain UDP with no numbers and no resending of your own, dgram2's
10 bytes are simply missing and no program prints an error; over TCP the same loss costs one
timer wait and the file arrives complete.

## Learn

### Where they sit
A **host** is any machine with an IP address. **IP** (layer 3) moves **packets** (chunks of
data with an address header) from one host to another on a **best-effort** basis: packets can
be lost, duplicated or arrive out of order, and IP does not tell anyone. The **transport layer**
(layer 4) sits on top of IP. It adds **ports**, numbers that pick which program on the host gets
the data, so many programs can talk at once. It also decides how much more to promise. **TCP**
and **UDP** are the two common transport protocols. Both run on top of IP, and both are handled
by the operating system kernel, not by your application.

### TCP: a reliable byte stream
**TCP** (Transmission Control Protocol) is **connection-oriented**: before any data, the two
sides agree to talk with a three-packet **handshake** (SYN, SYN-ACK, ACK; covered in detail in
the handshake lesson). Then TCP gives the application a **reliable, ordered byte stream**:

- **Sequence numbers** count bytes. Each TCP packet, called a **segment**, says which bytes it
  carries. The receiver sends **ACKs** (acknowledgments) saying "I have everything before
  byte N".
- **Retransmission**: if an ACK does not arrive in time, the sender resends.
- **Ordering**: segments that arrive out of order are held until the gap is filled, so the
  application always reads bytes in the order they were sent.
- **Flow control**: the receiver advertises a **window**, how much more it can buffer, so a
  fast sender cannot drown a slow reader.
- **Congestion control**: the sender also slows down when it sees loss or rising delay, so the
  network itself is not overloaded. Linux uses CUBIC by default; BBR is a common alternative.

TCP is a **stream**, not messages. Two `send()` calls of 100 bytes may arrive as one read of
200 bytes, or as reads of 50 and 150. Applications put their own framing on top (HTTP headers
with Content-Length, a length prefix, a newline).

### How TCP delivers data, step by step
Follow trace 1 above with the numbers. The connection is open; the client's next byte is 1001.

1. The app calls `send()` with 3000 bytes. The kernel copies them into the socket's **send
   buffer** and returns at once. "Sent" here only means "handed to the kernel".
2. The kernel cuts the bytes into segments no bigger than the **MSS** (maximum segment size,
   agreed in the handshake; usually 1460 bytes on Ethernet). The trace uses 1000 to keep the
   arithmetic easy: seq 1001-2000, 2001-3000, 3001-4000.
3. It sends as many as the windows allow, without waiting for each ACK. Every sent byte stays
   in the send buffer until it is acknowledged, because it may have to be sent again.
4. The receiver gets 1001-2000 and replies `ack=2001`. It can hand those bytes to its app.
5. 2001-3000 is lost. 3001-4000 arrives, but there is a hole before it. The receiver keeps it
   in its buffer, gives the app nothing new, and immediately repeats `ack=2001`. This is a
   **duplicate ACK**. If both sides support **SACK** (selective acknowledgment, agreed in the
   handshake), the ACK also lists "I hold 3001-4000", so the sender knows exactly what is
   missing.
6. The sender notices the loss in one of two ways. **Fast retransmit**: three duplicate ACKs in
   a row mean "a segment is missing", so resend now. **Retransmission timeout (RTO)**: if no
   useful ACK arrives before a timer runs out, resend. Linux starts with a 1 second RTO before
   it has measured anything, then sets it from the measured round-trip time, never below
   200 ms. Each timeout for the same data doubles the wait.
7. The copy of 2001-3000 arrives. Now 1001-4000 has no gap, the app can read all of it in
   order, and one **cumulative** ACK, `ack=4001`, confirms everything.
8. The sender frees 1001-4000 from its send buffer. Because a timeout signals congestion, it
   also shrinks its **congestion window** (how much it may have in flight) and grows it back
   slowly.

The app on each side saw none of this. It only saw the receiver's `recv()` wait a little longer.

### UDP: datagrams, best effort
**UDP** (User Datagram Protocol) is **connectionless**: no handshake, no state. Each `send()`
becomes one **datagram** with a source port, destination port, length and checksum, and that
is all:

- No ACKs, no retransmission, no ordering, no flow or congestion control.
- **Message boundaries are kept**: one send is one datagram is one receive.
- The **checksum** lets the receiver detect a damaged datagram; the kernel throws it away
  silently.
- If nobody listens on the port, the receiving host usually answers with ICMP **Port
  Unreachable** (ICMP is IP's error-message protocol). A closed TCP port answers with a **RST**
  (reset) instead, which clients report as "Connection refused".

### How UDP delivers a message, step by step
1. The server app binds a UDP socket to port 9001. `ss -uan` shows it as `UNCONN`: UDP has no
   LISTEN state because there is nothing to accept.
2. The client app calls `sendto()` with 10 bytes. If the socket has no port yet, the kernel
   picks one from the ephemeral range (temporary ports, 32768 to 60999 on Linux).
3. The kernel adds an 8-byte UDP header and a 20-byte IPv4 header and sends one packet of 38
   bytes. `sendto()` returns 10. That only means the datagram left this host.
4. If it arrives and the checksum is good, the kernel puts it in the socket's **receive queue**.
   The next `recvfrom()` returns exactly those 10 bytes and the sender's address.
5. If the receive queue is full because the app reads too slowly, the kernel drops the
   datagram and counts it (`UdpRcvbufErrors`). If the packet is lost on the network, nobody
   counts anything.
6. The sender is never told either way. If the application needs to know, it adds its own
   sequence numbers, replies and timers. DNS does exactly that: the client waits a few seconds
   for an answer and asks again.

### Size of the headers
| | TCP | UDP |
|---|---|---|
| Header | 20 bytes, up to 60 with options | 8 bytes, fixed |
| Connection setup | 1 round trip before data | none |
| Delivery | reliable, ordered | best effort, any order |
| Unit | byte stream | datagrams |
| Closed port answer | RST | ICMP port unreachable |

The UDP header is four 2-byte fields: source port, destination port, length (header plus data)
and checksum. The TCP header has those ports and a checksum too, plus the sequence number,
acknowledgment number, flags (SYN, ACK, FIN, RST, PSH), window size and optional extras such
as MSS, SACK, window scale and timestamps.

### Who uses what
| Protocol | Transport | Why |
|---|---|---|
| HTTP/1.1, HTTP/2, SSH, database protocols (PostgreSQL, MySQL), SMTP | TCP | every byte must arrive, in order |
| DNS queries | UDP 53, with TCP 53 too | one small question and answer; no handshake is faster. Large answers that do not fit (the server sets the truncated flag) and zone transfers use TCP, so firewalls must allow both |
| HTTP/3 | QUIC over UDP 443 (RFC 9000, RFC 9114) | QUIC rebuilds reliability, congestion control and TLS 1.3 encryption in user space on top of UDP |
| Video and voice calls, online games | UDP | a late packet is useless; better to skip it than wait |
| NTP (time sync), DHCP, classic syslog | UDP | tiny messages, or broadcast before the host even has an IP |

### Head-of-line blocking
Because TCP delivers bytes strictly in order, one lost segment stops everything behind it until
the retransmission arrives, even data that has already arrived. This is **head-of-line
blocking**. In trace 1, bytes 3001-4000 sat in the server's buffer, ready, but the app could not
read them until 2001-3000 was resent.

Worked example: HTTP/2 sends a page's CSS, JavaScript and an image over one TCP connection. If
one segment of the image is lost, the CSS and JavaScript segments that arrived after it also
wait, because TCP does not know they belong to different files. QUIC keeps a separate order per
**stream** (one stream per request), so a loss only stalls the stream it belongs to. That is one
main reason HTTP/3 uses QUIC over UDP instead of TCP (more in the HTTP/2 and HTTP/3 lesson).

### Read a capture line by line
The same one-line message sent with nc, captured with `tcpdump -n` on loopback (`lo`, the
interface a host uses to talk to itself). Long option lists are trimmed.
```
# UDP, with -v: one packet
IP (tos 0x0, ttl 64, id 46744, offset 0, flags [DF], proto UDP (17), length 38)
    127.0.0.1.38084 > 127.0.0.1.9001: UDP, length 10

# TCP: eight packets (handshake, data, ack, close)
IP 127.0.0.1.33594 > 127.0.0.1.9002: Flags [S], seq 2820256247, win 65495, options [mss 65495,sackOK,TS ...,nop,wscale 10], length 0
IP 127.0.0.1.9002 > 127.0.0.1.33594: Flags [S.], seq 2851384550, ack 2820256248, win 65483, options [...], length 0
IP 127.0.0.1.33594 > 127.0.0.1.9002: Flags [.], ack 1, win 64, length 0
IP 127.0.0.1.33594 > 127.0.0.1.9002: Flags [P.], seq 1:11, ack 1, win 64, length 10
IP 127.0.0.1.9002 > 127.0.0.1.33594: Flags [.], ack 11, win 64, length 0
IP 127.0.0.1.33594 > 127.0.0.1.9002: Flags [F.], seq 11, ack 1, win 64, length 0
IP 127.0.0.1.9002 > 127.0.0.1.33594: Flags [F.], seq 1, ack 12, win 64, length 0
IP 127.0.0.1.33594 > 127.0.0.1.9002: Flags [.], ack 2, win 64, length 0
```
The UDP packet, field by field:
- `ttl 64`: the hop limit, the starting value Linux uses.
- `proto UDP (17)`: 17 is UDP's protocol number in the IP header (TCP is 6).
- `length 38` on the IP line: the whole packet. `length 10` on the UDP line: only the data
  ("hello udp" plus a newline). 38 - 20 (IP header) - 10 = 8, the UDP header.
- `127.0.0.1.38084 > 127.0.0.1.9001`: source IP and port, then destination. tcpdump joins the
  port to the IP with a dot. 38084 is the client's ephemeral port.

The TCP packets, field by field:
- `Flags [S]`: `S` is SYN, `.` is ACK, `P` is push (data the receiver should hand over now),
  `F` is FIN (close), `R` is reset. `[S.]` is SYN plus ACK.
- `seq 2820256247`: the client's random **initial sequence number** (ISN). After the first two
  packets, tcpdump switches to **relative** numbers to stay readable, so `seq 1:11` means "bytes
  1 to 10", and 10 bytes of data moved the counter from 1 to 11. `tcpdump -S` shows absolute
  numbers.
- `ack 2820256248`: the server acknowledges the client's ISN plus 1, because a SYN uses up one
  sequence number. The FIN does too, which is why the last line says `ack 2` and the server's
  FIN is acked with `ack 12`.
- `win 64`: the receive window. The handshake agreed `wscale 10` (window scale), so the real
  window is 64 x 2^10 = 65536 bytes. Only the SYN packets show an unscaled window.
- `options [mss 65495,...]`: the MSS each side can take (loopback's packets can be up to
  65536 bytes, so it is huge here; about 1460 on Ethernet), SACK support, timestamps and the
  window scale.
- `length 10`: bytes of data in this segment; 0 for pure control packets.

### Watching a retransmission
Lab step 9 drops every packet to TCP port 9005, so the client's SYN is never answered. The
capture with `tcpdump -ttt` (time since the previous packet) looks like this:
```
 00:00:00.000000 IP 127.0.0.1.54154 > 127.0.0.1.9005: Flags [S], seq 315014741, ...
 00:00:01.012378 IP 127.0.0.1.54154 > 127.0.0.1.9005: Flags [S], seq 315014741, ...
 00:00:01.023946 IP 127.0.0.1.54154 > 127.0.0.1.9005: Flags [S], seq 315014741, ...
```
Same port, same seq: these are copies of one SYN, not new connections. How far apart they are
depends on the kernel. Classic Linux doubles the gap each time (1 s, 2 s, 4 s...). Newer kernels
send the first few retries 1 s apart, then double (the `net.ipv4.tcp_syn_linear_timeouts`
setting). After `net.ipv4.tcp_syn_retries` retries (default 6), `connect()` fails with
"Connection timed out", unless the app gave up sooner with its own timeout. UDP has no such
line in any capture: a lost datagram is never sent again by the kernel.

For a live TCP connection, `ss -ti` shows the sender's view (trimmed):
```
$ ss -tni dst 127.0.0.1:9100
ESTAB 0 0 127.0.0.1:39008 127.0.0.1:9100
	 bbr wscale:10,10 rto:204 rtt:0.035/0.017 mss:32741 cwnd:10 ...
```
- `bbr`: the congestion control algorithm on this host (CUBIC is the Linux default; this box
  is set to BBR).
- `rto:204`: the retransmission timeout in milliseconds, here near the 200 ms minimum because
  loopback is fast.
- `rtt:0.035/0.017`: smoothed round-trip time and its variation, in milliseconds.
- `cwnd:10`: congestion window, in segments.
- `retrans:X/Y` appears only after retransmissions: X unacknowledged right now, Y in total.

### When to choose which
- **Default to TCP** (or something built on it, like HTTP) for request and response, files,
  databases and anything where a missing byte is a bug.
- **Pick UDP** when fresh data beats complete data (live media, game state), when one tiny query
  fits in one packet (DNS), when you need broadcast or multicast, or when you use a protocol
  that adds its own reliability on top, such as QUIC.
- Picking UDP means your application owns loss, ordering, duplicates and rate. That is a lot of
  work; only take it on for a real reason.

### Troubleshooting this layer
| Symptom | Command | What you would see | Meaning |
|---|---|---|---|
| "Connection refused" at once | `tcpdump -ni any 'tcp port 5432'` | `[S]` out, `[R.]` straight back | host is up, nothing listens on that port (or a rule rejects with a reset) |
| connect hangs, then "Connection timed out" | same tcpdump | the same `[S]` repeated, nothing back | something drops the SYN or the reply: firewall DROP rule, wrong route, host down |
| most DNS names resolve, a few fail | `dig example.com @10.0.0.53` then `dig +tcp example.com @10.0.0.53` | plain query works, `+tcp` times out | TCP 53 is blocked; large answers need it |
| UDP app misses messages, nothing logs an error | `nstat -az UdpRcvbufErrors UdpInDatagrams` | `UdpRcvbufErrors` keeps rising | the app reads too slowly and its socket queue overflows |
| UDP to a server gets no answer | `tcpdump -ni any 'udp port 9001 or icmp'` | `ICMP ... udp port 9001 unreachable`, or nothing at all | closed port on a live host, or the datagram is dropped on the way |
| a TCP transfer is slow on one network | `ss -tni dst 10.0.0.5` | `retrans:` count growing, large `rto` | packet loss on the path; TCP keeps backing off |
| many hosts feel slow | `nstat -az TcpRetransSegs` (run twice, compare) | counter growing fast | retransmissions across the whole host |

### Common mistakes
- Testing a UDP service with "can I connect?". There is no connection; send a real request and
  wait for a real answer (`dig` for DNS, for example).
- Allowing only UDP 53 in a firewall and breaking large DNS answers.
- Assuming one TCP `send()` equals one `recv()` on the other side.
- Reading a successful UDP `sendto()` as "delivered". It only means "left this host".
- Saying "UDP is unreliable, so it is bad". It is a deliberate trade-off.

## Do it
Open the lab for this lesson. You will send the same message over UDP and TCP with
nc, capture both with tcpdump and count the packets, work out the UDP header size
from a capture, see what a closed port answers for each protocol, and use iptables to
drop traffic so you can watch UDP lose a message silently while TCP retries its SYN.

## Check yourself
Take the quiz. It includes a DNS firewall scenario and a head-of-line blocking question.

## Interview angle
- TCP vs UDP in one minute: connection, reliability, ordering, flow and congestion
  control, header size, and a real example for each.
- "Why does DNS use UDP? When does it use TCP?"
- "Why is HTTP/3 built on UDP if TCP is reliable?" (head-of-line blocking, faster setup,
  changes without waiting for operating system kernels).
- What a client sees for a closed TCP port vs a closed UDP port, and why.

No-AI rounds: draw both exchanges, including a lost packet, from memory. AI-pair
rounds: you may get an AI-written explanation or health check that confuses the two
(for example "UDP guarantees order within a datagram stream"); you are graded on
catching it and showing proof with tcpdump.
