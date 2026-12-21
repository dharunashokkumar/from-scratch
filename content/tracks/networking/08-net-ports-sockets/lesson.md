---
id: net-ports-sockets
title: Ports and sockets
track: networking
level: 1
minutes: 50
prerequisites: [net-tcp-udp]
skills: [ports, sockets, five-tuple, bind-address, ephemeral-ports, ss]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"It works on the server with curl localhost, but nobody else can reach it" is one of
the most common tickets in backend work, and it is nearly always a socket bound to
127.0.0.1. Close behind: "address already in use" after a deploy, a container whose
port is published but answers nothing, and a busy service that runs out of
ephemeral ports. All of these are solved by reading one `ss` line correctly.

## Picture
![diagram](diagram.d2)

One process has one listening socket on port 8080. Every client that connects gets
its own established socket. They all share the server side (10.0.0.1:8080); the
client's address and port tell them apart.

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a big office building with a reception hall. The building
has one street address. Inside, there is a row of numbered counters, one per service. At
counter 8080 sits a receptionist. The receptionist never does the actual work: when a visitor
arrives, they check the visitor pass and walk the visitor to a free private desk, then go back
to the counter for the next one. All real talking happens at the desks. Many visitors can be
at desks at the same time, all of them "for counter 8080", and the pass tells them apart.

- IP address = the building's street address (which building)
- port = the counter number inside (which service; counter 8080 is the web desk)
- TCP ports and UDP ports = two separate rows of counters; TCP counter 53 is not UDP counter 53
- listening socket = the receptionist at counter 8080 (takes new visitors, carries no talk)
- established socket = one private desk for one visitor (the conversation happens here)
- accept() = the receptionist walking the next waiting visitor to a desk
- accept queue (backlog) = the waiting chairs in front of the counter
- file descriptor (fd) = the desk number on the staff list (fd 3, fd 4, ...)
- 5-tuple = the visitor pass: protocol, visitor's address, visitor's flat number, this
  building's address, counter number; no two passes are the same
- ephemeral port = the temporary flat number the visitor's own building writes on the pass for
  this one trip
- bind address = which door of the building leads to the counter
- "Address already in use" = a second receptionist trying to sit at a taken counter
- TIME-WAIT = a used pass pinned on the "recently used" board for 60 seconds before its
  number may be used again

```
bind / state      plain meaning                          consequence
127.0.0.1:8080    staff-only inside door                 only programs on this host connect;
                                                         everyone else gets "Connection refused"
0.0.0.0:8080      every door of the building             any address this host has ([::]:8080
                                                         is the IPv6 version)
10.0.0.1:8080     only the front street door             only traffic sent to 10.0.0.1 gets in
LISTEN            receptionist waiting at the counter    carries no data; hands out connections
ESTAB             a visitor at a private desk            data flows; one socket per connection
CLOSE-WAIT        visitor said bye, desk not cleared     the app must call close(); a pile of
                                                         these is a leak in the app
TIME-WAIT         pass on the recently-used board        holds that port for 60 s; normal on the
                                                         side that closed first
UNCONN (UDP)      a counter with a drop box, no desks    one socket receives every datagram
```

🎬 **What the system does, step by step**

The server is 10.0.0.1, one web app process with PID 812. Three clients connect, then one
leaves. Right column: the server's socket table, as `ss -tanp` would show it.

```
event                                    server socket table after it
-----                                    ----------------------------
app: socket()                            fd 3 exists, no address yet
app: bind(0.0.0.0:8080)                  fd 3 owns 0.0.0.0:8080 (not listening yet)
app: listen(backlog=128)                 fd 3  LISTEN 0.0.0.0:8080  peer 0.0.0.0:*
                                               Recv-Q 0 (nobody waiting)  Send-Q 128
app: accept()                            app sleeps until a connection is ready
client A 192.168.1.20 connects           A's kernel picks source port 51000
  SYN, SYN-ACK, ACK                      new socket ESTAB 10.0.0.1:8080 <-> 192.168.1.20:51000
                                           sits in the accept queue: LISTEN Recv-Q 1
  accept() returns fd 4                  fd 4  ESTAB 10.0.0.1:8080  192.168.1.20:51000
                                           LISTEN Recv-Q back to 0
client A, 2nd tab connects               source port 51002
  handshake, accept() returns fd 5       fd 5  ESTAB 10.0.0.1:8080  192.168.1.20:51002
client C 198.51.100.7 connects           source port 40311
  handshake, accept() returns fd 6       fd 6  ESTAB 10.0.0.1:8080  198.51.100.7:40311
table now                                fd 3 LISTEN, fd 4/5/6 ESTAB; all share 10.0.0.1:8080,
                                           only the client IP or port differs
packet from 192.168.1.20:51002 arrives   kernel matches the full 5-tuple -> fd 5, not fd 4
tab 2 closes: FIN from :51002            kernel ACKs it; fd 5 now CLOSE-WAIT
  app: recv(fd 5) returns 0 bytes        app learns "the other side is done"
  app: close(fd 5)                       server sends FIN; socket LAST-ACK, no fd, no process
  final ACK from :51002 arrives          socket removed from the table; fd 5 is free again
                                           (the client's own table keeps :51002 in TIME-WAIT 60 s)
table now                                fd 3 LISTEN, fd 4 ESTAB (:51000), fd 6 ESTAB (:40311)
client D connects                        accept() returns fd 5 again (lowest free number)
```

If the app had bound 127.0.0.1:8080 instead, no client would ever reach a desk: each SYN to
10.0.0.1:8080 finds no listening socket, the kernel answers with a RST, and every client prints
"Connection refused" while `curl localhost:8080` on the server works fine.

## Learn

### Ports
An IP address gets a packet to a **host** (one machine). A **port** gets it to one **program**
on that host. A port is a 16-bit number, 0 to 65535, carried in the TCP or UDP header. TCP and
UDP have separate sets: TCP 53 and UDP 53 are different ports.

| Range | IANA name | What it means on Linux |
|---|---|---|
| 0 to 1023 | well-known (system) ports | binding needs root or the CAP_NET_BIND_SERVICE capability |
| 1024 to 49151 | registered ports | any user may bind; many services pick a number here |
| 49152 to 65535 | dynamic ports | IANA's suggested ephemeral range; Linux uses its own, below |

(IANA is the body that keeps the official list of port numbers.) The "below 1024 needs
privilege" limit is the sysctl `net.ipv4.ip_unprivileged_port_start` (default 1024). A
non-root program that tries to bind port 80 on a normal host fails with
`PermissionError: [Errno 13] Permission denied`. Docker sets that sysctl to 0 inside containers,
which is why a non-root process in a container can listen on port 80.

**Ephemeral ports** are the temporary source ports the kernel picks for outgoing connections.
Linux takes them from `/proc/sys/net/ipv4/ip_local_port_range`, by default `32768 60999`:
60999 - 32768 + 1 = 28,232 ports.

### Ports you should know
| Port | Service |
|---|---|
| 22/tcp | SSH |
| 25/tcp | SMTP (mail between servers) |
| 53/udp and 53/tcp | DNS |
| 67, 68/udp | DHCP (server, client) |
| 80/tcp | HTTP |
| 123/udp | NTP |
| 443/tcp (and 443/udp for HTTP/3) | HTTPS |
| 3306/tcp | MySQL |
| 5432/tcp | PostgreSQL |
| 6379/tcp | Redis |
| 27017/tcp | MongoDB |
| 6443/tcp | Kubernetes API server |
| 8080/tcp | common alternate HTTP port for apps and proxies |
| 9090/tcp | Prometheus |
| 9100/tcp | Prometheus node_exporter |

These are defaults, not laws. Any service can listen on any port; the client just has to know
which.

### Sockets and the 5-tuple
A **socket** is the kernel object a program uses to talk on the network. The program holds it as
a **file descriptor** (fd), a small number like 3 or 4 that it passes to `read`, `write` or
`send`, exactly as it would for an open file. For TCP there are two kinds:

- A **listening socket** is bound to a local address and port and waits. It does not carry
  data; it hands out new connections.
- An **established socket** is one connection. The kernel creates it when the handshake
  completes, and the program gets an fd for it by calling `accept()`.

A TCP connection is identified by its **5-tuple**: protocol, source IP, source port,
destination IP, destination port. That is why one server port can serve thousands of clients at
once: the server side is the same, but each client brings a different IP or source port. Two
tabs on the same laptop differ by source port.

### What happens when a server starts, step by step
1. `socket()`: the program asks the kernel for a TCP socket and gets an fd, usually 3 (0, 1
   and 2 are already stdin, stdout and stderr).
2. `bind(0.0.0.0, 8080)`: the socket claims a local address and port. If another socket already
   listens there, this fails with **Address already in use** (EADDRINUSE). Below 1024, it can
   also fail with Permission denied.
3. `listen(128)`: the socket becomes LISTEN. 128 is the **backlog**, the size of the queue of
   finished handshakes waiting for the app (capped by `net.core.somaxconn`, 4096 on current
   kernels). From now on the kernel answers SYNs to this port by itself.
4. `accept()`: the program waits. Each call takes one finished connection off the queue and
   returns a new fd for it. The listening fd stays as it was.

### What happens when a client connects, step by step
1. The client calls `socket()`, then `connect(10.0.0.1, 8080)` without choosing a source port.
2. The kernel picks a free ephemeral port, for example 51000, such that the 5-tuple is unique.
   The same source port may be reused towards a different destination, because the 5-tuple
   still differs.
3. The handshake runs. The server's kernel completes it on its own and puts the new
   connection in the listening socket's accept queue, even before the app calls `accept()`.
4. The server app's `accept()` returns fd 4 for it. Both sides are now ESTABLISHED.

### How the kernel picks the socket for an arriving packet
When a TCP packet arrives, the kernel decides which socket gets it:

1. Is there an established socket whose 5-tuple matches exactly? Use it. This is how the packet
   from `192.168.1.20:51002` goes to fd 5 and not fd 4.
2. If not, and the packet is a SYN, is there a listening socket on this destination port, bound
   to this destination address or to 0.0.0.0? Start a new connection on it. A socket bound to the
   exact address wins over one bound to 0.0.0.0.
3. If neither, TCP answers with a RST ("Connection refused" for the client). For UDP, with no
   socket on the port, the host usually answers with ICMP Port Unreachable.

Worked example: an app listens on `127.0.0.1:8080`. A SYN arrives for `10.0.0.1:8080`. Step 1:
no established match. Step 2: the only listener on port 8080 is bound to 127.0.0.1, which is not
10.0.0.1. Step 3: RST. That is the whole "works on localhost only" bug.

### Which address you bind to
| Bind address | Who can connect |
|---|---|
| `127.0.0.1:8080` | only programs on the same host (loopback) |
| `0.0.0.0:8080` | any address the host has, on every interface (IPv6: `[::]:8080`) |
| `10.0.0.1:8080` | only traffic sent to that one address |

The classic bug: an app binds to 127.0.0.1 (the default in many dev servers), `curl
localhost:8080` on the box works, and every other machine gets **Connection refused**. The
packet reaches the host, but no socket listens on that address and port, so the kernel answers
with a TCP RST. Binding 127.0.0.1 on purpose is a good way to keep a database or admin port
private.

### Reading `ss` line by line
`ss` (socket statistics, from iproute2) replaced the old `netstat`.
```
$ ss -ltnp
State  Recv-Q Send-Q Local Address:Port Peer Address:Port Process
LISTEN 0      5          127.0.0.1:8080      0.0.0.0:*    users:(("python3",pid=15,fd=3))
LISTEN 0      5            0.0.0.0:8081      0.0.0.0:*    users:(("python3",pid=16,fd=3))
```
Flags: `-l` listening, `-t` TCP, `-u` UDP, `-n` numbers instead of names, `-p` process (needs
root to see other users' processes), `-a` all states, `-H` no header line.

Field by field, first line:
- `LISTEN`: the state. Waiting for connections.
- `Recv-Q 0`: on a LISTEN line, finished handshakes waiting for `accept()`. On a connected
  line, bytes received that the app has not read yet.
- `Send-Q 5`: on a LISTEN line, the backlog size the app asked for (Python's http.server uses 5).
  On a connected line, bytes sent that the peer has not acknowledged yet.
- `127.0.0.1:8080`: the local address and port. Read this column first: 127.0.0.1 here
  explains the bug above.
- `0.0.0.0:*`: the peer. On a LISTEN line it just means "no peer yet", not "connected to
  everyone".
- `users:(("python3",pid=15,fd=3))`: the program name, its process ID and the fd number of
  this socket inside it.

A Recv-Q on a LISTEN line that stays at the Send-Q value means the accept queue is full: the
app is not calling `accept()` fast enough, and new handshakes start to fail or wait.

All connections of one port, with state:
```
$ ss -tan state established '( sport = :8081 )'
Recv-Q Send-Q Local Address:Port Peer Address:Port
0      0           10.0.0.1:8081     10.0.0.2:37718
0      0           10.0.0.1:8081     10.0.0.2:37726
0      0           10.0.0.1:8081     10.0.0.2:37736
```
Same local side, three different peer ports: three connections from one client. Useful
filters: `state <name>` (established, time-wait, close-wait, listening), `'( sport = :8081 )'`
(local port), `'( dport = :5432 )'` (remote port), `dst 10.0.0.5`. `lsof -i :8081` is an
alternative that also shows the process.

### Port in use, TIME_WAIT and exhaustion
Only one listening socket can own an address and port, so a second server on the same port
fails with **Address already in use** (EADDRINUSE). Find the owner with
`ss -ltnp 'sport = :8081'`.

When a TCP connection closes, the side that closed first keeps the socket in **TIME_WAIT** for a
while (60 seconds on Linux) to catch late packets. Each of those sockets still holds its
ephemeral port.

Worked example: a client calls one backend, 10.0.0.5:8080, and opens a new connection for every
request, closing it first each time. At 500 requests per second, with each closed connection
holding its port for 60 s, it needs 500 x 60 = 30,000 ports at once. The default range has only
28,232, so after about 56 seconds (28,232 / 500) `connect()` starts failing with **Cannot assign
requested address** (EADDRNOTAVAIL). The fixes (connection reuse, keep-alive, pooling) come in
the TCP handshake lesson.

**SO_REUSEADDR** is the socket option that lets a restarted server bind its port while old
connections are still in TIME_WAIT; most servers set it.

### Containers
With `docker run -p 8080:80`, the host's port 8080 is forwarded to the container's port 80
(DNAT, from the NAT lesson). The app inside must listen on `0.0.0.0:80`. If it listens on
127.0.0.1, that is the **container's** loopback, which the forwarded traffic never reaches, and
clients get "connection refused", a reset or an empty reply. The opposite trick is useful:
`-p 127.0.0.1:8080:80` publishes the port only on the host's loopback.

### Troubleshooting this layer
| Symptom | Command | What you would see | Meaning |
|---|---|---|---|
| works with `curl localhost`, refused from other hosts | `ss -ltn 'sport = :8080'` | Local Address `127.0.0.1:8080` | bound to loopback only; bind 0.0.0.0 or the host IP |
| refused from everywhere | `ss -ltn 'sport = :8080'` | no line at all | the app is not running, or listens on another port |
| times out from other hosts, listening on 0.0.0.0 | `tcpdump -ni any 'tcp port 8080'` on the server | SYNs arrive, no SYN-ACK leaves (or no SYNs at all) | firewall or security group drops it; not a socket problem |
| app will not start: "Address already in use" | `ss -ltnp 'sport = :8080'` | another `users:((...,pid=N))` owns it | an old copy or another service holds the port; stop it cleanly |
| app will not start: "Permission denied" on port 80 | `sysctl net.ipv4.ip_unprivileged_port_start` | 1024 | non-root cannot bind below 1024; use a high port, a capability or a reverse proxy |
| client errors: "Cannot assign requested address" | `ss -tan state time-wait \| wc -l` | tens of thousands | ephemeral ports used up by TIME_WAIT; reuse connections |
| Process column empty in `ss -p` | `sudo ss -ltnp` | process shown | you need root to see other users' processes |
| fds keep growing in a server | `ss -tanp state close-wait` | many lines with the app's PID | the app never closes sockets the peer closed (handshake lesson) |

### Common mistakes
- App bound to 127.0.0.1, then blaming the firewall.
- Reading `0.0.0.0:*` in the Peer column as "connected to everyone": on a LISTEN line it just
  means "no peer yet".
- Running `ss -p` without root and wondering why the Process column is empty.
- Forgetting that TCP and UDP ports are separate when opening firewall rules.
- Thinking a server needs one port per client. It needs one listening port; each client brings
  its own source port.

## Do it
Open the lab for this lesson. You will start one server on 127.0.0.1 and one on
0.0.0.0, prove from a second network namespace that only one is reachable, find the
owning process with `ss -ltnp`, open several connections and count them, read the
ephemeral port range, and trigger "Address already in use".

## Check yourself
Take the quiz. It includes the "works locally, refused from outside" scenario and an
`ss` output to read.

## Interview angle
- "My service works with curl localhost but not from another host": bind address,
  then firewall, then routing, with the `ss` command you would run.
- What the 5-tuple is, and how one port serves many clients.
- Well-known vs ephemeral ports, and the Linux ephemeral range.
- How you find which process is using a port, and how to free it.
- TIME_WAIT and ephemeral port exhaustion at a high level.

No-AI rounds: list common ports from memory and read an `ss` line aloud. AI-pair
rounds: you may get an AI-written Dockerfile or app config with the wrong bind address
or port mapping; you are graded on spotting it and proving it with `ss -ltn`.
