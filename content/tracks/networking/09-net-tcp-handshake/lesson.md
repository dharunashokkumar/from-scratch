---
id: net-tcp-handshake
title: TCP handshake and teardown
track: networking
level: 1
minutes: 60
prerequisites: [net-ports-sockets]
skills: [tcp-handshake, tcp-states, time-wait, close-wait, tcpdump, ss]
interview_modes: [no-ai, ai-pair]
---

## Why it matters

Every HTTP call, database query and SSH session starts with a TCP handshake and ends with a teardown. When a service "hangs on connect", when a host runs out of ports because of thousands of `TIME_WAIT` sockets, or when an app slowly dies with `CLOSE_WAIT` piling up in `ss`, you need to know these states by heart. It is also one of the most asked whiteboard questions in backend and SRE interviews.

## Picture

![diagram](diagram.d2)

Read it top to bottom: time flows down, arrows are TCP segments, and the small boxes show the state each side is in after that segment. The three groups are the three phases of every connection: open, transfer data, close.

## 💡 Understand it simply

🏠 **Real-life picture.** A TCP connection is a careful phone call between two people who
number every word they say. Before talking, both check they can hear each other. While
talking, each one keeps saying "heard you up to word N". To end, each says "I have nothing more
to say" on their own turn, and the one who hung up first keeps the line open one more minute,
just in case the last "OK, bye" was not heard.

- LISTEN = a phone on the desk with the ringer on (the app called `listen()`)
- SYN = you dial and say "Hello, I will number my words starting at 1000"
- SYN-ACK = "Hello! Got your 1000. I will number mine starting at 5000"
- ACK = "Got your 5000." Now both can talk (ESTABLISHED)
- ISN (initial sequence number) = the random starting number each side picks, so a prankster
  cannot guess the numbers and butt into the call
- seq = the number of the first word in what you are saying now
- ack = "I heard everything before this number; say this one next"
- FIN = "I have nothing more to say" (you can still listen)
- CLOSE-WAIT = the other side said they are done, you said "OK", but you have not finished
  and put your phone down yet
- LAST-ACK = you said "I am done too" and wait for their final "OK"
- TIME-WAIT = after your last "OK, bye" you keep the line open for a minute, in case they did
  not hear it and say bye again
- RST = slamming the phone down, or "the number you have dialled does not exist"
- accept queue (backlog) = callers on hold, waiting for the receptionist to pick up
- SYN flood = a prankster dialling again and again and never speaking after "hello"

```
state         plain meaning                              who is in it / consequence
LISTEN        ringer on, waiting for calls               server's listening socket; forever
SYN-SENT      dialled, waiting for "hello" back          client; retries the SYN if no answer
SYN-RECEIVED  answered, waiting for the caller's "ok"    server; half-open, counts toward SYN queue
ESTABLISHED   both talking                               both sides; data flows
FIN-WAIT-1    I said "done", waiting for their "ok"      the side that closes first
FIN-WAIT-2    they said "ok", waiting for their "done"   closer; ends in 60 s if the app is gone
CLOSE-WAIT    they said "done", my app has not closed    the other side; stays until the app
                                                         calls close(); no timer, a pile = leak
LAST-ACK      I said "done" too, waiting for final ok    the other side; then CLOSED
TIME-WAIT     line held open after my last "ok"          the side that closed first; 60 s on Linux
CLOSED        call over, socket gone                     both, in the end
```

🎬 **What the system does, step by step**

Trace 1: open, 6 bytes of data, the client closes first (the same values as the diagram;
captured on the laptop, before the home router's NAT changes the source address).

```
event                                         state after it
-----                                         --------------
server app: listen(:443)                      server 203.0.113.10:443  LISTEN
client app: connect(203.0.113.10:443)         client picks port 51514; SYN-SENT
 pkt1  192.168.1.20:51514 > 203.0.113.10:443  [S]   seq=1000
                                              server: new half-open socket, SYN-RECEIVED
 pkt2  203.0.113.10:443 > 192.168.1.20:51514  [S.]  seq=5000 ack=1001   (1000 + 1 for SYN)
                                              client: ESTABLISHED, connect() returns
 pkt3  client > server  [.]   seq=1001 ack=5001                        (5000 + 1 for SYN)
                                              server: ESTABLISHED, waits in accept queue;
                                                app's accept() returns a new fd
client app: send(6 bytes)
 pkt4  client > server  [P.]  seq=1001:1007 ack=5001 len=6             (bytes 1001-1006)
                                              server: 6 bytes in receive buffer, app reads
 pkt5  server > client  [.]   seq=5001 ack=1007                        (1001 + 6)
                                              client: all 6 bytes confirmed
client app: close()
 pkt6  client > server  [F.]  seq=1007 ack=5001                        FIN uses seq 1007
                                              client: FIN-WAIT-1
                                              server: CLOSE-WAIT, app's recv() returns 0
 pkt7  server > client  [.]   seq=5001 ack=1008                        (1007 + 1 for FIN)
                                              client: FIN-WAIT-2
server app: close()
 pkt8  server > client  [F.]  seq=5001 ack=1008                        FIN uses seq 5001
                                              server: LAST-ACK
 pkt9  client > server  [.]   seq=1008 ack=5002                        (5001 + 1 for FIN)
                                              server: CLOSED, socket freed
                                              client: TIME-WAIT, timer 60 s
60 s later                                    client: CLOSED; the 4-tuple
                                                192.168.1.20:51514 <-> 203.0.113.10:443 is free
```

Trace 2: an HTTP/1.0 request where the server closes first (client 10.0.0.9, server 10.0.0.5,
port 80). Watch TIME-WAIT move to the server.

```
event                                         state after it
-----                                         --------------
 pkt1  10.0.0.9:51600 > 10.0.0.5:80  [S]      seq=2000                   client SYN-SENT
 pkt2  10.0.0.5:80 > 10.0.0.9:51600  [S.]     seq=7000 ack=2001          client ESTABLISHED
 pkt3  client > server  [.]   seq=2001 ack=7001                          server ESTABLISHED
 pkt4  client > server  [P.]  seq=2001:2019 ack=7001 len=18
                                              "GET / HTTP/1.0\r\n\r\n" is 18 bytes
 pkt5  server > client  [P.]  seq=7001:7041 ack=2019 len=40
                                              40-byte reply; ack 2019 = 2001 + 18
server app: close() right after replying
 pkt6  server > client  [F.]  seq=7041 ack=2019                          server FIN-WAIT-1
                                              client: CLOSE-WAIT, reads 40 bytes then EOF
 pkt7  client > server  [.]   seq=2019 ack=7042                          7001 + 40 + 1 (FIN)
                                              server: FIN-WAIT-2
client app: close()
 pkt8  client > server  [F.]  seq=2019 ack=7042                          client LAST-ACK
 pkt9  server > client  [.]   seq=7042 ack=2020                          2019 + 1 (FIN)
                                              client: CLOSED
                                              server: TIME-WAIT 60 s on 10.0.0.5:80 <-> :51600
```

If the server app in trace 1 never calls `close()`, pkt8 and pkt9 never happen: the server
socket stays in CLOSE-WAIT forever, holding a file descriptor, and the client's FIN-WAIT-2
socket gives up after 60 s on its own.

## Learn

### A connection is two byte streams

TCP (Transmission Control Protocol) gives each direction its own stream of bytes. Every byte has a number, its **sequence number** (seq). The receiver answers with an **acknowledgment number** (ack): "I have every byte before this number, send me this one next". A **segment** is one TCP packet. Its **flags** say what kind of segment it is:

| Flag | Name | Meaning | tcpdump shows |
|---|---|---|---|
| SYN | synchronize | "Let's start, my first number is x" | `[S]` |
| ACK | acknowledge | the ack field is valid | `.` |
| FIN | finish | "I have no more data to send" | `[F.]` (FIN + ACK) |
| RST | reset | "Abort, this connection does not exist" | `[R]` or `[R.]` |
| PSH | push | "Deliver this data to the app now" | `[P.]` |

In tcpdump output a dot means the ACK flag is set, so `[S.]` is SYN+ACK and `[.]` is a plain ACK. After the handshake, every segment carries the ACK flag.

The **state** of a socket is which step of this life it is in: LISTEN, SYN-SENT, ESTABLISHED and so on. `ss -tan` prints it in the first column.

### Opening: the three-way handshake

1. Client sends **SYN** with its **initial sequence number** (ISN), say `seq=1000`. Client state: `SYN-SENT`.
2. Server answers **SYN-ACK**: its own ISN `seq=5000` and `ack=1001`. Server state: `SYN-RECEIVED`.
3. Client sends **ACK** with `ack=5001`. Both sides are now `ESTABLISHED`.

Why `+1`? A SYN counts as one sequence number even though it carries no data, so acking it means "next I expect 1001". A FIN also counts as one.

Why random ISNs? Each side picks its ISN unpredictably. This stops an attacker from guessing numbers and injecting fake segments, and keeps old segments from a previous connection on the same ports from being mistaken for new data. tcpdump prints the real ISN on the SYN, then switches to **relative** numbers (1, 2, ...) to be readable; `tcpdump -S` shows absolute numbers.

Before any of this the server must be in `LISTEN`: an app called `listen()` on the port (lesson net-ports-sockets).

### What each kernel does during the open, step by step

1. The server app has called `socket()`, `bind()`, `listen()` and is blocked in `accept()`. The listening socket has two queues: the **SYN queue** (half-open connections) and the **accept queue** (finished ones).
2. The client app calls `connect()`. Its kernel picks an ephemeral source port, picks a random ISN, sends the SYN with options (MSS, SACK permitted, timestamps, window scale), sets state SYN-SENT and starts a retransmit timer. `connect()` blocks.
3. The server kernel receives the SYN. The app is not involved. The kernel records a half-open entry in the SYN queue (SYN-RECEIVED), picks its own ISN and sends the SYN-ACK with its own options.
4. The client kernel receives the SYN-ACK, checks that its ack is ISN + 1, sends the final ACK and moves to ESTABLISHED. `connect()` returns now, so the client app may send data right away.
5. The server kernel receives the ACK, checks that its ack is the server ISN + 1, creates the full connection socket (ESTABLISHED) and moves it to the accept queue.
6. The server app's `accept()` returns a new file descriptor for that socket. The listening socket goes back to waiting.

### When a handshake packet is lost

| Lost packet | What the sender sees | What happens |
|---|---|---|
| SYN | no SYN-ACK | the client resends the same SYN (same port, same seq). After `net.ipv4.tcp_syn_retries` retries (default 6) `connect()` fails with "Connection timed out" |
| SYN-ACK | client: no SYN-ACK; server: no ACK | the client resends its SYN and the server resends its SYN-ACK (`net.ipv4.tcp_synack_retries`, default 5) |
| final ACK | server: no ACK | the server resends the SYN-ACK; the client answers it again. Client data that arrives with a valid ack also completes the handshake |

How far apart the SYN retries are depends on the kernel. Classic Linux doubles the wait each time, starting at 1 s (1, 2, 4, 8 s...). Newer kernels send the first few retries 1 s apart and then double (`net.ipv4.tcp_syn_linear_timeouts`). Either way, a dropped SYN shows up in tcpdump as the same `[S]` line repeated with the same port and seq, and an app with no connect timeout of its own can hang for a long time.

### Data: seq and ack in action

```
192.168.1.20.51514 > 203.0.113.10.443: Flags [P.], seq 1:7, ack 1, length 6
203.0.113.10.443 > 192.168.1.20.51514: Flags [.], ack 7, length 0
```

The client sent bytes 1 to 6 (`seq 1:7` means "from 1 up to, not including, 7"). The server acks 7: "got everything up to 6". In absolute numbers (trace 1) that is seq 1001 to 1006 and ack 1007. The rule: **next seq = this seq + data length (+1 if SYN or FIN)**. Lost segments are detected because the ack does not move forward, and the sender retransmits.

### Closing: FIN, ACK, and the four steps

Each direction closes on its own, so a clean close takes four segments:

1. The side that closes first (the **active closer**) sends **FIN**. It moves to `FIN-WAIT-1`.
2. The other side ACKs it and moves to `CLOSE-WAIT`. The active closer moves to `FIN-WAIT-2`.
3. When the app on the other side calls `close()`, it sends its own **FIN** and moves to `LAST-ACK`.
4. The active closer ACKs that FIN and enters **`TIME-WAIT`**. The other side is fully `CLOSED`.

You often see only **three** segments: if the other side closes right away, its ACK and its FIN travel together as one `[F.]`.

Between steps 2 and 3, the half that is still open keeps working: the side in CLOSE-WAIT may still send data, and the side in FIN-WAIT-2 still receives it. This is a **half-close**; `nc -N` uses it to say "my input is finished" while still waiting for the reply. The app on the CLOSE-WAIT side learns about the FIN when `recv()` returns 0 bytes (end of stream).

### Read a real capture line by line

One full connection on loopback (`echo "hello tcp" | nc -N 127.0.0.1 9002`), from `tcpdump -nr`, with timestamps and timestamp options trimmed:

```
1  127.0.0.1.33594 > 127.0.0.1.9002: Flags [S], seq 2820256247, win 65495, options [mss 65495,sackOK,TS ...,nop,wscale 10], length 0
2  127.0.0.1.9002 > 127.0.0.1.33594: Flags [S.], seq 2851384550, ack 2820256248, win 65483, options [mss 65495,sackOK,TS ...,nop,wscale 10], length 0
3  127.0.0.1.33594 > 127.0.0.1.9002: Flags [.], ack 1, win 64, length 0
4  127.0.0.1.33594 > 127.0.0.1.9002: Flags [P.], seq 1:11, ack 1, win 64, length 10
5  127.0.0.1.9002 > 127.0.0.1.33594: Flags [.], ack 11, win 64, length 0
6  127.0.0.1.33594 > 127.0.0.1.9002: Flags [F.], seq 11, ack 1, win 64, length 0
7  127.0.0.1.9002 > 127.0.0.1.33594: Flags [F.], seq 1, ack 12, win 64, length 0
8  127.0.0.1.33594 > 127.0.0.1.9002: Flags [.], ack 2, win 64, length 0
```

- Line 1: the client (port 33594, an ephemeral port) sends SYN. `seq 2820256247` is its real ISN. `mss 65495` is the largest segment it accepts (huge on loopback; about 1460 on Ethernet), `sackOK` says it supports selective ACKs, `wscale 10` says "multiply my later window values by 2^10".
- Line 2: SYN-ACK. The server's ISN is 2851384550 and `ack 2820256248` is the client ISN + 1.
- Line 3: the client's ACK. tcpdump has switched to relative numbers, so `ack 1` means server ISN + 1. Both sides are ESTABLISHED. `win 64` is scaled: 64 x 1024 = 65536 bytes of buffer.
- Line 4: 10 bytes of data ("hello tcp" plus a newline), relative seq 1 to 10. `P` asks the receiver to hand it to the app now.
- Line 5: the server acks 11 = 1 + 10.
- Line 6: nc's input ended, so the client sends FIN with seq 11. It enters FIN-WAIT-1.
- Line 7: the server's nc closed straight away, so its ACK of the FIN (`ack 12` = 11 + 1) and its own FIN (seq 1) travel together. This is the three-segment close.
- Line 8: the client acks the server's FIN (`ack 2` = 1 + 1) and enters TIME-WAIT.

The same capture with `tcpdump -S` shows line 4 as `seq 2820256248:2820256258` and line 5 as `ack 2820256258`, the same arithmetic on the real numbers.

### TIME_WAIT: the closer waits

Only the side that closed **first** enters `TIME-WAIT`. It holds the connection's 4-tuple (src IP, src port, dst IP, dst port) for a while, for two reasons:

- If its final ACK is lost, the peer resends its FIN; the closer must still be there to ACK it again.
- Delayed segments from this connection must die in the network before the same 4-tuple is reused, or they could be read as part of a new connection.

The standard says wait 2 x MSL (maximum segment lifetime). **Linux uses a fixed 60 seconds.** TIME_WAIT is normal. It becomes a problem when a client opens and closes thousands of short connections to the same server: each one parks a local port for 60 s, and you can run out of ephemeral ports. The real fix is to reuse connections (keep-alive, connection pools). `net.ipv4.tcp_tw_reuse` lets Linux reuse TIME_WAIT ports for new outgoing connections when it is safe; the old `tcp_tw_recycle` was removed from Linux (4.12) because it broke clients behind NAT.

`ss -o` shows the timer counting down:

```
$ ss -tano state time-wait
Recv-Q Send-Q Local Address:Port  Peer Address:Port Process
0      0          127.0.0.1:37038    127.0.0.1:9100 timer:(timewait,59sec,0)
```

Local port 37038 is an ephemeral port, and the peer is the server's 9100, so the **client** closed first. `59sec` is the time left.

### CLOSE_WAIT: the app forgot to close

`CLOSE-WAIT` means "the peer said FIN, and my application has not called `close()` yet". The kernel cannot fix this and has no timer for it; only the app can. A few for a moment is fine. Hundreds that never go away is a **leak**: usually a code path that returns early without closing a connection, or an HTTP client whose response body is never closed. Each leaked socket holds a file descriptor until the process hits "too many open files".

A real snapshot (trimmed) from a server that accepts connections and never closes them, after one client went away:

```
$ ss -tanpo '( sport = :8080 or dport = :8080 )'
State      Recv-Q Send-Q Local Address:Port  Peer Address:Port Process
LISTEN     0      128          0.0.0.0:8080       0.0.0.0:*     users:(("python3",pid=65,fd=3))
FIN-WAIT-2 0      0          127.0.0.1:33900    127.0.0.1:8080  timer:(timewait,59sec,0)
CLOSE-WAIT 1      0          127.0.0.1:8080     127.0.0.1:33900 users:(("python3",pid=65,fd=5))
ESTAB      0      0          127.0.0.1:8080     127.0.0.1:33902 users:(("python3",pid=65,fd=6))
```

- Line 2 is the client side (local port 33900). Its app exited, so the socket has no process; Linux gives such an orphaned FIN-WAIT-2 socket `net.ipv4.tcp_fin_timeout` (60 s) and then drops it. The timer is labelled `timewait` even in this state.
- Line 3 is the server side of the same connection. `Recv-Q 1` with no data sent: on Linux the received FIN itself counts as 1 in Recv-Q. More than 1 means the peer also sent bytes the app never read.
- The `Process` column (`python3`, pid 65, fd 5) tells you which program leaks. Line 4 is a healthy connection of the same process for comparison.

### RST: abort, not goodbye

FIN is a polite "I am done sending". **RST** kills the connection immediately, and unsent data is thrown away. You see RST when you connect to a port where nothing listens (your app gets "Connection refused"), when an app aborts a connection, or when a firewall or load balancer kills an idle flow. "Connection reset by peer" in a log means an RST arrived on a connection that was already established.

### SYN backlog and SYN floods

A listening socket has two queues: half-open connections (SYN received, waiting for the final ACK) and fully established ones waiting for the app to call `accept()`. The `backlog` argument of `listen()` sizes the accept queue (capped by `net.core.somaxconn`). In `ss -ltn`, a LISTEN line shows the current accept queue in `Recv-Q` and the backlog in `Send-Q`. If `Recv-Q` keeps hitting `Send-Q`, the app is not accepting fast enough.

A **SYN flood** sends many SYNs and never finishes the handshake, to fill the half-open queue. Linux defends with **SYN cookies** (`net.ipv4.tcp_syncookies=1`, on by default): when the queue is full it encodes the connection details into its ISN, so it needs no memory until the real ACK arrives.

### Timers at a glance (Linux defaults)

| State or event | How long | Setting |
|---|---|---|
| TIME-WAIT | 60 s, fixed | kernel constant, not a sysctl |
| orphaned FIN-WAIT-2 (app already closed) | 60 s | `net.ipv4.tcp_fin_timeout` |
| CLOSE-WAIT | forever, until the app calls `close()` | none |
| SYN retries before connect fails | 6 retries | `net.ipv4.tcp_syn_retries` |
| SYN-ACK retries | 5 retries | `net.ipv4.tcp_synack_retries` |

### The cost: one round trip before any data

The handshake costs one **round-trip time** (RTT) before the client can send its first byte. TLS adds more round trips on top (lesson net-tls). From India to a server in the US, one RTT can be 200 ms or more.

Worked example: an app on a laptop in India calls an API in the US with RTT 220 ms, opening a new connection for each call. TCP handshake 1 RTT, TLS 1.3 handshake 1 more RTT, then the request and reply 1 RTT: about 3 x 220 = 660 ms per call. On a kept-alive connection only the last RTT remains: about 220 ms. This is why HTTP keep-alive, database connection pools and gRPC long-lived channels exist: pay the handshake once, reuse the connection many times.

### Troubleshooting this layer

| Symptom | Command | What you would see | Meaning |
|---|---|---|---|
| connect hangs, then "Connection timed out" | `tcpdump -ni any 'tcp port 5432'` | the same `[S]` repeated, nothing back | SYN or SYN-ACK dropped: firewall DROP, route, host down |
| "Connection refused" at once | same tcpdump | `[S]` then `[R.]` | host is up, nothing listens on that port |
| "Connection reset by peer" mid-request | tcpdump on both ends | `[R]` or `[R.]` on an established flow | the peer app crashed or aborted, or a middlebox killed an idle flow |
| CLOSE-WAIT count keeps growing | `ss -tanp state close-wait` | many lines with one PID | that app does not close sockets; fix the code |
| tens of thousands of TIME-WAIT, "Cannot assign requested address" | `ss -tan state time-wait \| wc -l` | huge count to one destination | this host closes many short connections first; reuse connections |
| many SYN-RECV on a server | `ss -tan state syn-recv \| wc -l` | hundreds or thousands | final ACKs not arriving: a SYN flood, or replies lost on the way back |
| clients slow to connect under load | `ss -ltn 'sport = :8080'` | LISTEN `Recv-Q` equal to `Send-Q` | accept queue full; the app accepts too slowly |

### Common mistakes

- Thinking the server always enters TIME_WAIT. Whoever closes first does; often that is the server (HTTP servers closing idle connections).
- "Fixing" CLOSE_WAIT with kernel settings. It is an application bug.
- Reading tcpdump relative seq numbers as real ones.
- Forgetting that SYN and FIN each use up one sequence number when working out an ack.

## Do it

Open the lab for this lesson. You will start a listener with `nc`, capture a full connection with `tcpdump` and read its flags and sequence numbers, catch a socket in `TIME-WAIT` with `ss`, build a small server that leaks `CLOSE-WAIT` sockets and find the leaking process, and see an RST from a closed port.

## Check yourself

Take the quiz. It mixes state names, who-gets-which-state questions and an `ss` output you must diagnose.

## Interview angle

- Draw the handshake and teardown with flags, seq/ack numbers and the state of each side after each segment.
- Who enters TIME_WAIT and why it lasts as long as it does; what breaks when there are too many (ephemeral port exhaustion) and the real fix (reuse connections).
- "`ss` shows 3,000 CLOSE_WAIT on our API pods": what it means and how you find the bug.
- RST vs FIN, "connection refused" vs "connection timed out", and what a SYN flood and SYN cookies are.
- Why connection pooling and keep-alive matter (handshake RTT, TLS cost, TIME_WAIT).

**No-AI rounds**: expect to draw the sequence diagram from memory with states. **AI-pair rounds**: an assistant may produce a sysctl "fix" or a state diagram with a wrong side in TIME_WAIT; you are graded on spotting it.
