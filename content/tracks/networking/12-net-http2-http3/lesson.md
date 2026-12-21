---
id: net-http2-http3
title: HTTP/2 and HTTP/3
track: networking
level: 2
minutes: 80
prerequisites: [net-http1]
skills: [http2, http3, quic, alpn, multiplexing, head-of-line-blocking, curl, openssl, nginx]
interview_modes: [no-ai, ai-pair]
---

## Why it matters

Your browser, your CDN and your gRPC services already speak HTTP/2 and often HTTP/3. As an engineer you decide where they are terminated, why "HTTP/3 does not work from the office" (UDP 443 is blocked), why gRPC breaks behind a proxy that only speaks HTTP/1.1, and how to tell from `curl -v` which version you really got. Interviewers like this topic because it tests whether you understand head-of-line blocking at two different layers.

## Picture

![diagram](diagram.d2)

Read each column bottom to top. The meaning of HTTP (methods, status codes, headers) is identical in all three; what changes is how it is put on the wire and which transport carries it. HTTP/3 replaces TCP with QUIC, which runs over UDP and has TLS built in.

## 💡 Understand it simply

🏠 **Real-life picture.** A shop orders two things from a warehouse: a big box (`app.js`) and a smaller box (`logo.png`). With HTTP/1.1 each delivery van carries one order at a time, so to get several orders at once the shop hires about six vans. With HTTP/2 one van carries both orders: each order is cut into packets, every packet gets a sticker with its order number, and packets of both orders are loaded mixed together. But the van drives on a one-lane road (TCP) that must hand packets over strictly in loading order: if one packet falls off, the road hands over nothing behind it until a replacement arrives, even packets of the other order. HTTP/3 gives every order its own lane (QUIC streams), so a lost packet stops only its own lane.

- the van = one connection (192.168.1.20 <-> 203.0.113.10:443)
- an order = a stream (one request and its response), numbered 1, 3, 5 in HTTP/2 and 0, 4, 8 in HTTP/3
- a packet with a sticker = a frame (a 9-byte HTTP/2 header: length, type, flags, stream number; then the payload)
- loading packets of both orders mixed = multiplexing (interleaving frames of different streams)
- the one-lane road that must keep loading order = TCP (one ordered byte stream)
- a packet falling off and everything behind it waiting = head-of-line blocking at the TCP layer
- separate lanes on the same road = QUIC streams over UDP (loss on one stream does not stop the others)
- the gate where driver and warehouse agree on a language = ALPN inside the TLS handshake ("h2", "h3", "http/1.1")
- the rules sheet swapped at the start = SETTINGS frames (max streams at once, max frame size, window size)
- a shared address book: "address #2" instead of writing it out = HPACK (HTTP/2) and QPACK (HTTP/3) header compression
- the consignment number that stays the same when the van changes roads = a QUIC connection ID (survives Wi-Fi to mobile data)
- a note on the receipt, "we also have an express lane" = the `Alt-Svc: h3=":443"` header
- a regular customer handing the order over with the hello = 0-RTT (risk: someone photocopies the slip and hands it in again)

The variants, and what each one costs or gives you:

```
protocol / mode   plain meaning                                      consequence
---------------   -------------                                      -----------
http/1.1          one request at a time per connection               ~6 connections per host for parallelism
h2                one connection, many numbered streams, over TLS    1 connection; a TCP loss stalls all streams
h2c               HTTP/2 without TLS, by prior agreement             internal hops only (gRPC); browsers refuse it
h3                streams inside QUIC, over UDP 443                  a loss stalls one stream; needs UDP 443 open
0-RTT             request sent with the first packet (resumption)    saves a round trip; can be replayed: GET only
Alt-Svc fallback  h3 advertised, but UDP is blocked                  client quietly stays on h2 over TCP
```

🎬 **What the system does, step by step**

Trace 1: HTTP/2 frames of two streams interleaved on one connection. The browser at 192.168.1.20 asks 203.0.113.10 for `/app.js` (4050 bytes) and `/logo.png` (2700 bytes). For clarity the server uses DATA frames of 1350 bytes (real servers often use bigger ones, up to the 16384-byte default maximum).

```
event                                              state after it
-----                                              --------------
TCP handshake + TLS 1.3 (2 RTT)                    conn 192.168.1.20:52200 <-> 203.0.113.10:443
  ClientHello ALPN: h2, http/1.1                   server picks h2 (sent in EncryptedExtensions)
C->S preface "PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"    24 fixed bytes: "from now on, HTTP/2 frames"
C->S SETTINGS            stream=0                  client's rules (stream 0 = the connection itself)
S->C SETTINGS            stream=0                  server's rules, e.g. MAX_CONCURRENT_STREAMS 128
C->S SETTINGS  flags=ACK stream=0                  each side confirms it applied the other's rules
S->C SETTINGS  flags=ACK stream=0
C->S HEADERS   stream=1  END_HEADERS|END_STREAM    :method GET :scheme https :authority www.example.com
                                                   :path /app.js -> stream 1 open; client side done
C->S HEADERS   stream=3  END_HEADERS|END_STREAM    :path /logo.png (rest repeated cheaply via HPACK)
                                                   open streams: 1, 3 (no new TCP connection)
S->C HEADERS   stream=1  END_HEADERS               :status 200, content-length 4050
S->C HEADERS   stream=3  END_HEADERS               :status 200, content-length 2700
S->C DATA      stream=1  len=1350                  app.js   1350 / 4050
S->C DATA      stream=3  len=1350                  logo.png 1350 / 2700   <- frames of two streams mixed
S->C DATA      stream=1  len=1350                  app.js   2700 / 4050
S->C DATA      stream=1  len=1350  END_STREAM      app.js   4050 / 4050 -> stream 1 closed
S->C DATA      stream=3  len=1350  END_STREAM      logo.png 2700 / 2700 -> stream 3 closed
                                                   flow control: 6750 of the 65535-byte connection window used
                                                   connection idle, open; next request will use stream 5
```

Trace 2: the same five DATA frames, but the second packet is lost. RTT is 40 ms (20 ms each way). On TCP each segment carries one TLS record of 1381 bytes (5-byte record header + 1359-byte frame [9 header + 1350 data] + 1 type byte + 16-byte tag). Sequence numbers start at an example value of 50001. On QUIC, offsets count bytes inside each stream; for clarity they are drawn as the same 1350-byte pieces, leaving out the small HTTP/3 frame headers.

```
event                                              state after it
-----                                              --------------
HTTP/2 over TCP
t=0   server sends 5 segments back to back
        seg1  seq 50001:51382  DATA s1 bytes    0-1349
        seg2  seq 51382:52763  DATA s3 bytes    0-1349    <- LOST on the way
        seg3  seq 52763:54144  DATA s1 bytes 1350-2699
        seg4  seq 54144:55525  DATA s1 bytes 2700-4049 END_STREAM
        seg5  seq 55525:56906  DATA s3 bytes 1350-2699 END_STREAM
t=20  client kernel gets seg1                      in order -> given to the browser; ACK ack=51382
      gets seg3                                    gap at 51382 -> kept in out-of-order queue
                                                   duplicate ACK ack=51382 (SACK 52763-54144)
      gets seg4, seg5                              kept; 2 more duplicate ACKs ack=51382
      browser sees                                 app.js 1350/4050, logo.png 0/2700
                                                   (all of app.js has arrived, but it is stuck)
t=40  server gets 3 duplicate ACKs                 fast retransmit of seg2, seq 51382:52763
t=60  client gets seg2                             gap filled -> kernel releases 51382:56906 at once
                                                   ACK ack=56906
      browser sees                                 app.js 4050/4050 and logo.png 2700/2700, both at t=60

HTTP/3 over QUIC (client-opened streams here are 0 and 4)
t=0   server sends 5 UDP packets 203.0.113.10:443 -> 192.168.1.20:52300
        pn=10  STREAM id=0 off=0    len=1350             (app.js)
        pn=11  STREAM id=4 off=0    len=1350             (logo.png)  <- LOST
        pn=12  STREAM id=0 off=1350 len=1350
        pn=13  STREAM id=0 off=2700 len=1350 FIN
        pn=14  STREAM id=4 off=1350 len=1350 FIN
t=20  client gets pn 10, 12, 13, 14                stream 0: offsets 0-4049, no gap -> app.js delivered NOW
                                                   stream 4: has 1350-2699, missing 0-1349 -> only stream 4 waits
      client sends ACK frame                       largest 14; received 12-14 and 10 (11 missing)
t=40  server: 14 acked, 11 not                     11 is 3 numbers behind 14 -> declared lost
      server re-sends the data, not the packet     pn=15 STREAM id=4 off=0 len=1350 (numbers are never reused)
t=60  client gets pn=15                            stream 4 complete -> logo.png delivered
      result                                       app.js at t=20 (TCP: t=60), logo.png at t=60 (same)
```

If the office firewall blocks UDP 443, the whole QUIC half never happens: the browser tries QUIC, hears nothing back, and stays on HTTP/2 over TCP, so the page works but every lost packet stalls all streams again.

## Learn

### Words you need first

- **RTT** (round-trip time): how long a packet takes to go to the server and for the reply to come back, for example 40 ms.
- **TLS**: the encryption layer under HTTPS (lesson net-tls). It has its own handshake.
- **Frame**: a small labelled chunk of an HTTP/2 or HTTP/3 message.
- **Stream**: one request and its response, as a numbered sequence of frames inside a connection.
- **Multiplexing**: carrying many streams over one connection at the same time by interleaving their frames.
- **Head-of-line (HoL) blocking**: one stuck item at the front of a queue delays everything behind it.

### What stays the same

GET, POST, status codes, headers, caching: all of it is defined once (RFC 9110) and shared by every version. An app behind a proxy usually cannot tell which version the browser used. Only the **framing** (how messages become bytes) and the **transport** change.

### HTTP/2: one connection, many streams

HTTP/2 (RFC 9113) keeps TCP and TLS but changes the bytes:

- **Binary framing**: messages are split into **frames** (HEADERS, DATA, SETTINGS, ...), not text lines.
- **Streams**: each request/response pair is a **stream** with a number. Client-started streams use odd numbers (1, 3, 5, ...); stream 0 means the connection as a whole. Frames of many streams are **interleaved** on one TCP connection, so a slow response no longer blocks others at the HTTP level. This is **multiplexing**, and it is why one connection per host is enough.
- **HPACK** (RFC 7541) compresses headers. Requests repeat the same headers (cookies, user-agent), and HPACK sends a small index instead of the full text. Request line parts become **pseudo-headers**: `:method`, `:path`, `:scheme`, `:authority` (instead of Host). Header names must be lowercase.
- **Server push** let a server send resources before they were asked for. It was hard to use well and often wasted bandwidth; Chrome removed support in 2022 and it is effectively dead on the web. Do not plan around it.

### Step by step: the life of an HTTP/2 connection

1. **TCP handshake** to port 443 (1 RTT).
2. **TLS handshake.** The ClientHello carries an **ALPN** (Application-Layer Protocol Negotiation) list, for example `h2, http/1.1`. In TLS 1.3 the server puts its choice in its EncryptedExtensions message. No extra round trip is spent on this. If the server supports ALPN but shares none of the offered protocols, it should abort the handshake with a `no_application_protocol` alert (number 120); you will see this in the lab.
3. **Connection preface.** The client sends 24 fixed bytes, `PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n`, then a SETTINGS frame. An HTTP/1.1-only server would reject this as a nonsense request, so mistakes show up at once.
4. **SETTINGS exchange.** Each side announces limits (how many streams may be open at once, the largest frame it accepts, its flow-control window) and acknowledges the other's with a SETTINGS frame that has the ACK flag.
5. **Requests.** Each request is a HEADERS frame on a new odd stream number. A GET has no body, so its HEADERS frame also carries END_STREAM: "I am done sending on this stream".
6. **Responses.** The server answers each stream with a HEADERS frame (`:status 200`) and DATA frames, setting END_STREAM on the last one. Frames of different streams may be mixed in any order.
7. **Flow control.** Every stream and the connection as a whole start with a window of 65535 bytes. The sender may not send more DATA than the window allows; the receiver opens it again with WINDOW_UPDATE frames as it consumes data.
8. **Cancelling and closing.** RST_STREAM cancels one stream (the user left the page) without hurting the others. PING checks that the peer is alive. GOAWAY says "no new streams; I finished everything up to stream N", which lets a server restart gracefully.

Every frame starts with the same 9-byte header:

```
+-----------------+--------+--------+-------------------------------+
| length (3 bytes)| type(1)|flags(1)| R(1 bit) + stream id (31 bits)|
+-----------------+--------+--------+-------------------------------+
| payload: "length" bytes                                           |
```

| Type | Code | Used for |
|---|---|---|
| DATA | 0x0 | body bytes |
| HEADERS | 0x1 | request or response headers (HPACK-compressed) |
| RST_STREAM | 0x3 | cancel one stream |
| SETTINGS | 0x4 | connection rules, and their ACK |
| PUSH_PROMISE | 0x5 | server push (effectively unused) |
| PING | 0x6 | liveness and RTT check |
| GOAWAY | 0x7 | graceful shutdown |
| WINDOW_UPDATE | 0x8 | flow control |
| CONTINUATION | 0x9 | more header bytes when one HEADERS frame is not enough |

So a DATA frame with 1350 bytes of body is 1359 bytes before TLS: 9 header + 1350 payload.

**HPACK worked example.** HPACK has a **static table** of 61 common header entries, for example index 2 is `:method: GET`, index 4 is `:path: /` and index 7 is `:scheme: https`. A header that matches an entry exactly is sent as one byte: the top bit set plus the index, so `:method: GET` becomes `0x82`. Headers not in the static table (a long cookie, a user-agent) are sent once and also stored in a per-connection **dynamic table** (indices 62 and up); later requests on the same connection refer to them by index. That is why the second request in trace 1 costs only a few bytes besides its new `:path`.

**h2c.** HTTP/2 without TLS exists but browsers do not support it; you meet it only between internal services that are configured for it, for example some gRPC setups.

**What HTTP/2 does not fix**: everything still rides one TCP byte stream. If one TCP packet is lost, TCP holds back all later bytes until the retransmission arrives, even bytes that belong to other streams (trace 2). That is **head-of-line blocking at the TCP layer**. On lossy networks (mobile, congested Wi-Fi) one HTTP/2 connection can do worse than six HTTP/1.1 connections.

### HTTP/3: HTTP over QUIC over UDP

HTTP/3 (RFC 9114) runs on **QUIC** (RFC 9000), a transport built on UDP:

- **Streams live in QUIC, not TCP**. Loss on one stream delays only that stream. This removes TCP-level head-of-line blocking.
- **TLS 1.3 is built in** (RFC 9001). Almost all of QUIC, including much of the transport header, is encrypted, so middleboxes cannot inspect or tamper with it.
- **Faster setup**: a new QUIC connection does transport and crypto setup together: **1 RTT** before the first request, against **2 RTT** for TCP plus TLS 1.3 (see the second diagram). On resumption QUIC can send the request in the very first packet (**0-RTT**). Caveat: 0-RTT data can be **replayed** by an attacker, so servers should accept it only for requests that are safe to repeat, like a GET, and may answer others with `425 Too Early`.
- **Connection migration**: a QUIC connection is identified by **connection IDs**, not by the IP and port 4-tuple. When a phone moves from Wi-Fi to mobile data, its IP changes but the connection can continue. A TCP connection would break.
- Headers use **QPACK** (RFC 9204), a variant of HPACK designed for out-of-order streams.

![rtt](diagram-rtt.d2)

### Step by step: a new HTTP/3 connection

1. **Client Initial.** The client sends a UDP datagram to port 443 holding a QUIC Initial packet with the TLS ClientHello, ALPN `h3`. Datagrams carrying a client Initial must be padded to at least 1200 bytes, so the path is tested for a reasonable packet size from the start.
2. **Server Initial and Handshake.** The server answers with its ServerHello, certificate and Finished. Until the client's address is confirmed, the server may send at most three times the bytes it received, so QUIC cannot easily be used to flood a forged victim address (an amplification attack).
3. **Client Finished plus the request.** In the same flight as its Finished, the client sends its first request in a 1-RTT packet. That is the 1 RTT in the diagram.
4. **Streams.** Each request uses a new client-opened bidirectional stream: IDs 0, 4, 8, ... (the two lowest bits of a stream ID say who opened it and whether it is one-way). Each side also opens one-way streams: a control stream carrying HTTP/3 SETTINGS, and QPACK encoder and decoder streams.
5. **Loss recovery.** Every QUIC packet has a new **packet number**; numbers are never reused. Lost data is re-sent in a new packet (trace 2: pn 11 lost, its data re-sent in pn 15). A packet is declared lost when a packet at least three numbers newer has been acknowledged, or after a timer.

### How a browser finds HTTP/3

A browser cannot know in advance that a server speaks QUIC on UDP. It first connects over TCP (h2 or HTTP/1.1), and the server advertises HTTP/3 with an **Alt-Svc** header:

```
alt-svc: h3=":443"; ma=86400
```

"h3 is available on UDP port 443 of this host, remember it for 86400 s". Later requests try QUIC, and fall back to TCP if it fails. Newer setups can also advertise h3 in DNS with an HTTPS record (RFC 9460), saving that first TCP trip.

### Reading curl -v for HTTP/2, line by line

From the lab container (curl 8.5, nginx 1.24, trimmed):

```
* ALPN: curl offers h2,http/1.1
* TLSv1.3 (OUT), TLS handshake, Client hello (1):
* TLSv1.3 (IN), TLS handshake, Server hello (2):
* TLSv1.3 (IN), TLS handshake, Encrypted Extensions (8):
* SSL connection using TLSv1.3 / TLS_AES_256_GCM_SHA384 / X25519 / RSASSA-PSS
* ALPN: server accepted h2
* using HTTP/2
* [HTTP/2] [1] OPENED stream for https://localhost:8443/
* [HTTP/2] [1] [:method: GET]
* [HTTP/2] [1] [:scheme: https]
* [HTTP/2] [1] [:authority: localhost:8443]
* [HTTP/2] [1] [:path: /]
> GET / HTTP/2
< HTTP/2 200
< server: nginx/1.24.0 (Ubuntu)
< content-length: 14
```

- `ALPN: curl offers h2,http/1.1`: the list in the ClientHello.
- `Encrypted Extensions`: the TLS 1.3 message that carries the server's ALPN choice.
- `SSL connection using ...`: TLS version, cipher, key exchange group and signature type.
- `ALPN: server accepted h2`: the deal. If it says `http/1.1`, the server (or a proxy in between) did not enable HTTP/2.
- `[HTTP/2] [1] OPENED stream`: stream 1, the first client stream, with its pseudo-headers below it.
- `> GET / HTTP/2`: curl prints the request in HTTP/1.1 style for you to read; on the wire it is a binary HEADERS frame.
- `< HTTP/2 200` and lowercase header names: an HTTP/2 response (names must be lowercase in HTTP/2).

With two URLs in one command you see `Re-using existing connection` and a stream `[3]`. To check by hand without curl: `echo | openssl s_client -connect localhost:8443 -alpn h2` prints `ALPN protocol: h2` when the server agrees.

### Ops angles

| Situation | What to know |
|---|---|
| Firewall or security group | HTTP/3 needs **UDP 443** open. If it is blocked, clients silently fall back to TCP; nothing breaks, but you lose the benefit. |
| Load balancers and CDNs | Usually **terminate** h2/h3 from clients and talk HTTP/1.1 (sometimes h2) to backends. Your app may only ever see HTTP/1.1. |
| gRPC | Requires HTTP/2 end to end (or a proxy that understands gRPC). A proxy hop that downgrades to HTTP/1.1 breaks it. |
| Debugging | `curl -v` shows `ALPN: server accepted h2` and `HTTP/2 200`; `curl -w '%{http_version}'` prints 1.1, 2 or 3. |
| UDP cost | QUIC runs in user space on top of UDP, so it can cost more CPU per byte than kernel TCP; servers and load balancers tune for this. |
| Abuse | Cancelling streams is cheap for the client, so servers limit it: the 2023 "rapid reset" attack (CVE-2023-44487) opened and reset streams in a loop to overload HTTP/2 servers. |

### Quick check with curl and nginx

In nginx, HTTP/2 is switched on per listen socket: `listen 443 ssl http2;` in nginx up to 1.25.0, and `listen 443 ssl;` plus `http2 on;` from 1.25.1 (the old form still works but is deprecated). Ubuntu 24.04 ships nginx 1.24, so it needs the old form. nginx supports HTTP/3 from 1.25.0. The curl in Ubuntu 24.04 is not built with HTTP/3, so `curl --http3` fails there; that is a limitation of the build, not of the server.

### Troubleshooting this layer

| Symptom | Command | What you might see | Meaning |
|---|---|---|---|
| expected h2, got 1.1 | `curl -skv https://host/ -o /dev/null` | `ALPN: server accepted http/1.1` | `http2` not enabled on that listen socket, or a TLS-terminating proxy in front speaks only 1.1 |
| ALPN handshake fails | `openssl s_client -connect host:443 -alpn h3` | `alert number 120` | the server supports none of the protocols offered (h3 is never offered over TCP) |
| h3 never used | browser dev tools, Protocol column | always `h2` | UDP 443 blocked, `alt-svc` missing, or the client has no HTTP/3 |
| is the server on UDP? | `ss -lunp` on the server | nothing on :443 | nginx is not listening for QUIC (needs `listen 443 quic`, nginx 1.25+) |
| gRPC fails via a proxy | proxy docs or config | upstream speaks HTTP/1.1 | use an HTTP/2 or gRPC-aware upstream (for nginx, `grpc_pass`) |
| `curl: (92) HTTP/2 stream 1 was not closed cleanly` | `curl -v` | `PROTOCOL_ERROR` or `INTERNAL_ERROR` | the server or a proxy reset the stream; check its error log |
| slow only on mobile or Wi-Fi | compare h2 and h3 timings | h2 much worse with loss | TCP head-of-line blocking; HTTP/3 helps here |

### Common mistakes

- Saying HTTP/2 removed head-of-line blocking entirely. It removed it at the HTTP layer; TCP still has it.
- Saying HTTP/3 is "HTTP over UDP" without QUIC. Plain UDP has no streams, ordering, loss recovery or encryption; QUIC adds them.
- Using 0-RTT for POSTs.
- Opening TCP 443 only and wondering why no client uses h3.
- Expecting HTTP/2 stream numbers in HTTP/3: HTTP/3 request streams are 0, 4, 8, not 1, 3, 5.

## Do it

Open the lab for this lesson. You will make a self-signed certificate, enable HTTP/2 in nginx, prove with `curl -v` and `openssl s_client -alpn` which protocol ALPN chose, see two requests multiplexed as streams 1 and 3 on one connection, and (with internet) look for the Alt-Svc header that advertises HTTP/3 on a real site.

## Check yourself

Take the quiz: ALPN, stream numbering, which layer still has head-of-line blocking, 0-RTT replay and a firewall scenario.

## Interview angle

- Compare HTTP/1.1, HTTP/2 and HTTP/3: framing, multiplexing, transport, round trips to set up.
- Head-of-line blocking: where it exists in each version and why QUIC fixes the TCP one.
- How the client and server agree on a version (ALPN, Alt-Svc) and what happens when UDP 443 is blocked.
- Connection migration and 0-RTT, with the replay caveat.
- Practical: where TLS and h2/h3 terminate in your architecture, and gRPC through proxies.

**No-AI rounds**: draw the three stacks and the handshake round trips from memory. **AI-pair rounds**: assistants mix up the nginx http2 syntax across versions and overstate what HTTP/2 fixes; verify with `nginx -t` and `curl -v`.
