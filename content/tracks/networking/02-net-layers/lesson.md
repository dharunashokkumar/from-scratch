---
id: net-layers
title: Network layers (OSI and TCP/IP)
track: networking
level: 0
minutes: 50
prerequisites: [net-basics]
skills: [osi-model, tcp-ip-model, encapsulation, pdu, l4-vs-l7, tcpdump, tshark]
interview_modes: [no-ai, ai-pair]
---

## Why it matters

When someone on your team says "it's an L4 load balancer" or "the firewall works at L3", they are using the layer model. Debugging also follows layers: is the cable/link up, does the host have an IP, is the port open, does the app answer? Knowing which layer adds what lets you read a packet capture and point at the exact layer that broke.

## Picture

![diagram](diagram.d2)

Read it top to bottom. HTTP produces the data. Each layer below wraps what it got from above in its own header, like putting a letter in an envelope, then that envelope in a bigger one. The receiver unwraps in the reverse order.

![models](diagram-models.d2)

The second picture maps the 7-layer OSI model onto the 4-layer TCP/IP model that real systems run.

## 💡 Understand it simply

🏠 **Real-life picture.** You send a letter to the Accounts department of a company in another city by courier. You write the letter. You put it in an envelope marked "To: Accounts, From: Room 51514". The envelope goes into a box with the full postal address of the company. At the courier office the box goes into a sack with a sticker "to: next sorting centre". At every sorting centre the sack is opened, the box is read, and the box goes into a new sack with a new sticker for the next centre. The box itself is never opened on the way. At the company, the reception opens the box, reads "Accounts" on the envelope and hands it over, and Accounts reads the letter.

- application data = the letter itself (the HTTP request `GET / HTTP/1.1`)
- transport header (TCP/UDP) = the envelope with department names (ports: from 51514, to 80)
- segment = the envelope with the letter inside
- IP header = the full postal address on the box (from 192.168.1.20, to 203.0.113.10); stays the same all the way
- packet = the box
- Ethernet header = the sack sticker "to next centre" (MAC addresses); thrown away and rewritten at every centre
- frame = the sack
- physical layer = the truck and the road (signals on copper, fiber, radio)
- encapsulation = packing: letter into envelope into box into sack
- decapsulation = unpacking in reverse at the other end
- switch = the loader inside one centre who reads only the sack sticker
- router = the sorting centre that opens the sack, reads the box address, packs it in a new sack
- L7 proxy = a receptionist who opens the box and reads the letter before deciding where it goes

The layers, and who reads each one:

```
layer          what it carries      address it uses                  who reads it
-----          ---------------      ---------------                  ------------
L7 app         the letter (data)    Host: example.com, path /api     web server, L7 load balancer, WAF
L4 transport   envelope (segment)   port 51514 -> port 80            host kernel, L4 load balancer, firewall
L3 internet    box (packet)         IP 192.168.1.20 -> 203.0.113.10  every router on the way
L2 link        sack (frame)         MAC laptop -> MAC router         switches on this one link only
L1 physical    the truck (bits)     none                             network cards, cables, radios
```

🎬 **What the system does, step by step**

One `curl http://example.com/` request from the laptop 192.168.1.20 (on a cable, `eth0`) to the server 203.0.113.10. MAC addresses here come from the documentation range 00:00:5e:00:53:xx. The path has 9 routers.

```
event                                   state after it
-----                                   --------------
curl writes the request                 DATA 74 bytes: "GET / HTTP/1.1" "Host: example.com"
                                          "User-Agent: curl/8.5.0" "Accept: */*" + blank line
L4: kernel TCP adds 32-byte header      SEGMENT 106 B = 32 + 74
                                          src port 51514, dst port 80, flags [P.]
L3: kernel IP adds 20-byte header       PACKET 126 B = 20 + 106
                                          src 192.168.1.20, dst 203.0.113.10, TTL 64, protocol 6 (TCP)
next hop? 203.0.113.10 is not local     route: default via 192.168.1.1
                                        ARP cache: 192.168.1.1 is at 00:00:5e:00:53:01
L2: Ethernet adds 14-byte header        FRAME 140 B = 14 + 126 (+4 B FCS checksum on the wire)
                                          dst MAC 00:00:5e:00:53:01 (router), src MAC 00:00:5e:00:53:20
                                          (laptop), type 0x0800 (IPv4)
L1: network card sends bits             the 144-byte frame leaves as electrical signals
--- hop 1 ---
home switch                             reads dst MAC only -> sends out the port where the router is
                                          nothing inside changes
router 192.168.1.1                      dst MAC is mine -> remove the frame
                                        dst IP is not mine -> forward: TTL 64 -> 63, IP checksum redone
                                        NAT: src 192.168.1.20:51514 -> 198.51.100.7 (port may change too)
                                        new frame: src MAC = router's WAN side, dst MAC = ISP router
--- hops 2 to 9 ---
each router                             old frame thrown away, new frame built; TTL - 1
                                          IP dst 203.0.113.10 and dst port 80 unchanged
--- at the server ---
server card                             dst MAC is mine -> remove 14 B header; type 0x0800 -> to IP
server IP                               dst 203.0.113.10 is me; TTL now 55; protocol 6 -> to TCP; remove 20 B
server TCP                              dst port 80 -> nginx's listening socket; remove 32 B
nginx                                   reads the 74 bytes: GET / for Host example.com -> builds a reply
```

What if: you expect to see the server's MAC address in a capture on your laptop. You never will. On your LAN the frame is addressed to the router's MAC 00:00:5e:00:53:01, and the server's MAC never leaves the server's own LAN.

## Learn

### Why layers at all

Networking is split into **layers** so each part does only one job and can change on its own. Your browser does not care if you are on Wi-Fi or fiber. Ethernet does not care if the data is a web page or a database query. Each layer talks only to the layer just above and just below it, through a simple contract: "give me data, I will deliver it this far".

A **protocol** is the agreed set of rules for one job, such as IP for addressing or TCP for reliable delivery. Each layer has its own protocols.

### The two models

| OSI layer | Name | TCP/IP layer | Job | Examples |
|---|---|---|---|---|
| 7 | Application | Application | What the program means | HTTP, DNS, SSH, SMTP |
| 6 | Presentation | Application | Encoding, encryption | TLS (roughly), character sets |
| 5 | Session | Application | Long-lived conversation state | (rarely separate in practice) |
| 4 | Transport | Transport | Process-to-process delivery, ports | TCP, UDP |
| 3 | Network | Internet | Host-to-host delivery across networks | IP, ICMP |
| 2 | Data link | Link | Delivery to the next device on the same link | Ethernet, Wi-Fi, ARP |
| 1 | Physical | Link | Bits as signals | Copper, fiber, radio |

Honest note: **OSI is a teaching model.** The internet runs the **TCP/IP** stack, whose four layers come from RFC 1122. Some textbooks use a five-layer version that splits Link into Data link and Physical. People still say "L2", "L3", "L4", "L7" using OSI numbers, so you need both. Where TLS sits is debated; in TCP/IP terms it is part of the application layer, running on top of TCP.

Mnemonic for OSI from layer 7 down to 1: **All People Seem To Need Data Processing** (Application, Presentation, Session, Transport, Network, Data link, Physical).

### Encapsulation and PDU names

Each layer adds its own **header** (a block of fields in front of the data) to what it gets from above. This wrapping is called **encapsulation**. The unit of data at each layer has a name, called the **PDU** (protocol data unit):

| Layer | PDU | Header adds (main fields) |
|---|---|---|
| Application | data / message | `GET / HTTP/1.1`, `Host:` |
| Transport | **segment** (TCP) or **datagram** (UDP) | source port, destination port |
| Internet | **packet** | source IP, destination IP, TTL, protocol |
| Link | **frame** | source MAC, destination MAC, type; plus a trailer checksum |
| Physical | bits | none, just signals |

A **MAC address** is the hardware address of one network card, six bytes such as `00:00:5e:00:53:20`. It only matters on one link. An **IP address** names a host anywhere on the internet. **TTL** (time to live) is a counter that each router lowers by 1; at 0 the packet is dropped, so loops cannot run forever.

### Step by step: sending (going down the stack)

Take the laptop sending a 74-byte HTTP request to example.com:

1. **Application.** curl builds the request text: 74 bytes. It hands them to the kernel through a socket (the program's handle on a connection).
2. **Transport.** TCP puts a header in front: source port 51514 (picked at random by the client), destination port 80, sequence numbers, flags. Basic TCP header is 20 bytes; Linux usually adds a 12-byte timestamp option, so 32. Segment = 106 bytes.
3. **Internet.** IP puts a 20-byte header in front: source 192.168.1.20, destination 203.0.113.10, TTL 64, and a **protocol** field set to 6, meaning "the thing inside is TCP". Packet = 126 bytes.
4. **Link.** The kernel decides the next hop is the router 192.168.1.1, looks up the router's MAC with ARP (lesson 4), and puts a 14-byte Ethernet header in front: destination MAC (the router), source MAC (the laptop), and a **type** field 0x0800 meaning "the thing inside is IPv4". A 4-byte checksum (FCS) goes at the end. Frame = 140 bytes, 144 on the wire.
5. **Physical.** The network card turns the bytes into signals.

### Step by step: receiving (going up the stack)

Every layer reads one field that says who comes next, removes its own header, and passes the rest up:

1. The card checks the destination MAC is its own (or broadcast), checks the FCS, and removes the Ethernet header. Type `0x0800` says hand it to IPv4. (`0x86DD` would be IPv6, `0x0806` would be ARP.)
2. IP checks the destination IP is its own and removes the IP header. Protocol `6` says hand it to TCP. (`17` would be UDP, `1` would be ICMP.)
3. TCP looks at the destination port, 80, finds the socket of the program listening there, removes the TCP header, and queues the data.
4. The web server reads the 74 bytes from its socket.

The program never sees a single header. That is the point of layers.

### What changes at each hop

| Field | Changes at each router? |
|---|---|
| Destination MAC | Yes: always the next device |
| Source MAC | Yes: always the device that just sent it |
| TTL | Yes: minus 1 |
| IP header checksum | Yes: recomputed because TTL changed |
| Source and destination IP | No (NAT routers are the exception and rewrite them) |
| Ports | No (NAT may rewrite the source port) |
| Your data | No |

So: **the IP destination is the final server; the Ethernet destination is only the next device.** The frame is rebuilt at every hop; the IP packet travels end to end.

### Header math, worked

On Ethernet the MTU (maximum IP packet size) is 1500 bytes.

- Most TCP data per packet: 1500 - 20 (IP) - 32 (TCP with timestamps) = **1448 bytes**.
- Full frame: 14 + 1500 = 1514 bytes, plus 4 bytes FCS on the wire.
- So about 1448 / 1514, roughly 96 percent, of a full frame is your data.
- A small request is different: 74 bytes of data in a 140-byte frame is only about half data. Many tiny messages waste more of the link on headers.

### Which device works at which layer

| Device | Layer | Looks at |
|---|---|---|
| Hub (old) | L1 | Nothing; repeats bits to every port |
| Switch | L2 | Destination MAC |
| Router | L3 | Destination IP |
| L4 load balancer (AWS NLB, Linux IPVS, HAProxy in TCP mode) | L4 | IP + port; forwards connections without reading the content |
| L7 proxy / load balancer (nginx, Envoy, AWS ALB) | L7 | HTTP method, path, headers, cookies |
| Stateful firewall (iptables, security groups) | L3/L4 | IPs, ports, connection state |
| WAF (web application firewall) | L7 | Request content, e.g. SQL injection patterns |

A device can read its own layer and everything below it, never above. A switch cannot filter by URL because the URL is three layers further in.

### What "L4 versus L7" means in DevOps

- An **L4** load balancer sees "a TCP connection to 203.0.113.10:443". It can spread connections across backends, but it cannot route `/api` to one pool and `/images` to another, because it does not read HTTP. It is fast and protocol-agnostic (works for Postgres, Redis, anything on TCP or UDP).
- An **L7** load balancer terminates the connection and reads the request. It can route by path or host, add headers, retry, and terminate TLS. It costs more CPU and only works for protocols it understands.

You will go deeper in the load balancers lesson.

### Read a capture, field by field

A real line from `tcpdump -e` (print the Ethernet header too), for a request to a local test server on port 8080:

```
$ tcpdump -nr web.pcap -e
14:20:19.194696 00:00:00:00:00:00 > 00:00:00:00:00:00, ethertype IPv4 (0x0800), length 153:
  127.0.0.1.48046 > 127.0.0.1.8080: Flags [P.], seq 1:88, ack 1, win 64,
  options [nop,nop,TS val 2376272789 ecr 2697133833], length 87: HTTP: GET /index.html HTTP/1.1
```

- `14:20:19.194696`: when it was captured.
- `00:00:00:00:00:00 > 00:00:00:00:00:00`: source MAC > destination MAC (link layer). On loopback they are all zeros because no real card is involved.
- `ethertype IPv4 (0x0800)`: the type field: what is inside the frame.
- `length 153`: the whole frame, 153 bytes.
- `127.0.0.1.48046 > 127.0.0.1.8080`: source IP.port > destination IP.port. The IPs are the internet layer; the ports are the transport layer. 48046 is the client's random port.
- `Flags [P.]`: TCP flags. `P` is push (data here), `.` is ACK.
- `seq 1:88`: this segment carries bytes 1 to 87 of the stream (relative numbers).
- `options [nop,nop,TS ...]`: the timestamp option. This is why the TCP header is 32 bytes, not 20.
- `length 87`: the application data, 87 bytes. Then tcpdump decodes the start of it: an HTTP GET.

Check the arithmetic: 87 data + 32 TCP + 20 IP = 139-byte IP packet; + 14 Ethernet = 153. It matches the frame length.

The same packet in tshark's full view (`-V`), trimmed:

```
Frame 4: 153 bytes on wire (1224 bits), 153 bytes captured (1224 bits)
Ethernet II, Src: 00:00:00_00:00:00 (00:00:00:00:00:00), Dst: 00:00:00_00:00:00 (00:00:00:00:00:00)
    Type: IPv4 (0x0800)
Internet Protocol Version 4, Src: 127.0.0.1, Dst: 127.0.0.1
    .... 0101 = Header Length: 20 bytes (5)
    Total Length: 139
    Time to Live: 64
    Protocol: TCP (6)
Transmission Control Protocol, Src Port: 48046, Dst Port: 8080, Seq: 1, Ack: 1, Len: 87
    1000 .... = Header Length: 32 bytes (8)
Hypertext Transfer Protocol
```

Each top-level line is one layer, bottom to top. `Header Length: 20 bytes (5)` means the field holds 5, counted in 4-byte words: 5 x 4 = 20. TCP's 8 words = 32 bytes. `Protocol: TCP (6)` and `Type: IPv4 (0x0800)` are the "who comes next" fields from the receiving walkthrough.

```
$ tshark -r web.pcap -Y http.request -T fields -e frame.protocols
eth:ethertype:ip:tcp:http
```

That one line is the whole stack, bottom to top.

### Troubleshooting this layer

Test from the bottom up. Each layer depends on all layers below it, so the lowest broken layer is the one to fix.

| Layer | Symptom | Command | What you would see | What it means |
|---|---|---|---|---|
| L1 | Nothing at all works | `ip -br link` | interface `DOWN`, or `NO-CARRIER` in `ip link` | Cable out, Wi-Fi off, port disabled |
| L2 | Cannot reach even the gateway | `ip neigh` | gateway shown as `INCOMPLETE` or `FAILED` | No answer to ARP: wrong VLAN, bad link, gateway down |
| L3 | Local works, remote does not | `ip route get 203.0.113.10`, `ping` | no route, or `100% packet loss` | Routing or address problem |
| L4 | Host pings, service fails fast | `nc -vz 203.0.113.10 443` | `Connection refused` | Host reachable, nothing listening on that port |
| L4 | Host pings, service hangs | `nc -vz -w 3 203.0.113.10 443` | no answer until the timeout | A firewall is dropping that port |
| L4 | Works on the server, not from outside | `ss -ltn` on the server | `127.0.0.1:8080` only | The app listens on loopback only |
| L7 | Connects, but errors | `curl -v http://example.com/` | `HTTP/1.1 502 Bad Gateway` or `404` | Network is fine; the app or proxy is the problem |

`Connection refused` and a timeout look alike to users but mean different layers of trouble: refused means a host actively answered "no one here" (a TCP reset); a timeout means something silently dropped the packets.

### Common mistakes

- Saying a switch "routes". It forwards frames by MAC; routing is L3.
- Thinking the destination MAC is the final server's MAC. It is the next hop's.
- Treating OSI as how Linux is built. Linux implements TCP/IP; OSI is vocabulary.
- Mixing PDU names: a TCP unit is a segment, an IP unit is a packet, an Ethernet unit is a frame.
- Putting ports at L3. Ports are in the transport header, L4.
- Assuming the TCP header is always 20 bytes. With options it is longer; 32 is common on Linux.

## Do it

Open the lab for this lesson. You will start a small web server on loopback, capture one HTTP request with tcpdump, and then take it apart with tcpdump and tshark to find each layer's header. You will write what you find (ethertype, ports, header sizes, protocol stack) into answer files.

## Check yourself

Take the quiz. Expect layer-mapping questions, PDU names, and one scenario about choosing an L4 or L7 load balancer.

## Interview angle

- Name the OSI layers in order and map them to TCP/IP, then say honestly which one the internet runs.
- Walk through encapsulation of an HTTP request and name each PDU.
- "Which layer does a switch, router, NLB, ALB work at?" and why it matters for features.
- L4 versus L7 load balancing trade-offs (path routing, TLS termination, cost, non-HTTP protocols).
- Read a tcpdump line and point at each layer's fields.

No-AI rounds: draw both models side by side and the encapsulation from memory. AI-pair rounds: you may use an assistant, but you are graded on catching its errors, such as putting ports at L3 or calling a switch a router.
