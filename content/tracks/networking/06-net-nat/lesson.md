---
id: net-nat
title: NAT, masquerade and port forwarding
track: networking
level: 1
minutes: 50
prerequisites: [net-routing]
skills: [nat, snat, dnat, masquerade, pat, conntrack, cgnat, iptables]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Almost every packet you send from home, a phone, a Docker container or a private
cloud subnet goes through NAT. It is why private servers can download updates but
cannot be reached from outside, why `docker run -p 8080:80` works, and why a home
server needs a tunnel to be public. When NAT breaks you see odd symptoms: outbound
works but inbound does not, long idle connections drop, or a busy NAT box starts
dropping new connections because its tracking table is full.

## Picture
![diagram](diagram.d2)

Read it top to bottom. The laptop's private source address is swapped for the
router's public one on the way out, the router writes the mapping down, and the
reply is swapped back using that note. The server never sees 192.168.1.20.

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a college hostel with one front desk. The outside world knows only the hostel's postal address; room numbers mean nothing outside the gate. When a student in Room 20 sends a courier, the desk clerk crosses out "Room 20" as the sender, writes the hostel's address plus a token number, and notes a line in the register: "token 51000 = Room 20, sent to the bookshop". When the bookshop's reply arrives addressed to "hostel, token 51000", the clerk looks up the register and walks it to Room 20. A parcel that arrives with no token the register knows gets nowhere, because the clerk has no idea who it is for. The only exception is a standing order pinned on the desk: "anything marked counter 8080 goes to Room 20, counter 8000". Old register lines are crossed out after a quiet while, and when the register runs out of pages the clerk refuses new couriers. Some hostels sit inside a big campus whose own mail office does the same trick again in front of the hostel desk.

- private IP (192.168.1.20) = the room number (means nothing outside the gate)
- public IP (203.0.113.7) = the hostel's postal address
- port = the token number on the envelope
- NAT router = the front desk clerk
- conntrack table = the register book
- SNAT / MASQUERADE = the clerk replacing the sender with the hostel address and a token
- PAT / NAPT = giving each courier its own token so replies can be told apart
- DNAT / port forward = the standing order pinned on the desk for incoming parcels
- conntrack timeout = a register line crossed out after a quiet while
- `nf_conntrack_max` = the number of pages in the register
- CGNAT = the campus mail office doing the same trick in front of the hostel desk
- outbound tunnel (Cloudflare Tunnel, `ssh -R`) = the student keeps a phone call open to the outside, and requests come back over that call

The kinds of NAT you will meet:

```
name                    plain meaning                                   consequence
SNAT --to-source IP     rewrite the source to a fixed public IP          many hosts share one fixed address, outbound
MASQUERADE              rewrite the source to the out-interface's IP     same, follows a changing (DHCP) WAN address
DNAT --to-destination   rewrite the destination                          port forwarding; the source is NOT changed
REDIRECT                DNAT to this box itself                          e.g. send port 80 to a local proxy on 8080
1:1 NAT (cloud IGW)     one private IP <-> one public IP, all ports      inbound works if security rules allow
CGNAT (100.64.0.0/10)   the ISP's NAT in front of your router's NAT      your port forwards never receive anything
```

🎬 **What the system does, step by step**

Laptop 192.168.1.20 opens HTTPS to 198.51.100.10. The home router has lan0 = 192.168.1.1 and wan0 = 203.0.113.7, forwarding on, and one rule: `iptables -t nat -A POSTROUTING -o wan0 -j MASQUERADE`. Right column = the router's conntrack entry.

```
event                                          router conntrack entry after it
-----                                          -------------------------------
start                                          (no entry)
pkt1 in lan0                                   conntrack: no entry -> NEW
 192.168.1.20:51000 > 198.51.100.10:443 [S]    nat PREROUTING: no DNAT rule matches
 TTL 64                                        routing: 198.51.100.10 -> out wan0; TTL 64 -> 63
                                               filter FORWARD: allowed
                                               nat POSTROUTING: MASQUERADE -> src 203.0.113.7,
                                                 port 51000 is free -> kept
                                               tcp SYN_SENT  expires in 120 s
                                                 orig : src=192.168.1.20 dst=198.51.100.10 sport=51000 dport=443
                                                 [UNREPLIED]
                                                 reply: src=198.51.100.10 dst=203.0.113.7 sport=443 dport=51000
pkt1 out wan0                                  the server will only ever see 203.0.113.7
 203.0.113.7:51000 > 198.51.100.10:443 [S]  TTL 63
pkt2 in wan0                                   matches the reply tuple -> no NAT rules are read
 198.51.100.10:443 > 203.0.113.7:51000 [S.]    undo: dst 203.0.113.7:51000 -> 192.168.1.20:51000
                                               tcp SYN_RECV  expires in 60 s ([UNREPLIED] gone)
pkt2 out lan0                                  laptop gets its SYN-ACK
 198.51.100.10:443 > 192.168.1.20:51000 [S.]
pkt3 in lan0  ... > 198.51.100.10:443 [.]      matches orig tuple -> same rewrite to 203.0.113.7:51000
                                               tcp ESTABLISHED  expires in 432000 s (5 days)  [ASSURED]
data both ways                                 every packet: table lookup, rewrite, timer reset
phone 192.168.1.21:51000 > 198.51.100.10:443   reply tuple 198.51.100.10:443 > 203.0.113.7:51000
 [S]  (same source port by chance)               is taken -> kernel picks another free port, say 40001
                                               2nd entry: orig  src=192.168.1.21 ... sport=51000 dport=443
                                                          reply ... dst=203.0.113.7 sport=443 dport=40001
laptop and server close (FIN, FIN, last ACK)   tcp TIME_WAIT  expires in 120 s
+120 s                                         entry deleted; 203.0.113.7:51000 free again
late packet 198.51.100.10:443 > 203.0.113.7:51000  no entry -> treated as new traffic to the router
                                                 itself; it never reaches the laptop
```

Port forwarding, the other direction. Extra rule:
`iptables -t nat -A PREROUTING -i wan0 -p tcp --dport 8080 -j DNAT --to-destination 192.168.1.20:8000`

```
event                                          router conntrack entry after it
-----                                          -------------------------------
pkt in wan0                                    conntrack: NEW
 198.51.100.10:50500 > 203.0.113.7:8080 [S]    nat PREROUTING: DNAT matches -> dst 192.168.1.20:8000
                                               routing (uses the NEW dst): out lan0
                                               tcp SYN_SENT  120 s
                                                 orig : src=198.51.100.10 dst=203.0.113.7 sport=50500 dport=8080
                                                 [UNREPLIED]
                                                 reply: src=192.168.1.20 dst=198.51.100.10 sport=8000 dport=50500
pkt out lan0                                   source untouched: the laptop sees the real client
 198.51.100.10:50500 > 192.168.1.20:8000 [S]
laptop replies via its gateway 192.168.1.1     matches reply tuple -> src rewritten back
 192.168.1.20:8000 > 198.51.100.10:50500 [S.]    to 203.0.113.7:8080
                                               tcp SYN_RECV  60 s
pkt out wan0                                   client sees an answer from the address it dialled
 203.0.113.7:8080 > 198.51.100.10:50500 [S.]
pkt in wan0                                    no entry, no DNAT rule for port 22 -> the packet is
 198.51.100.10:50501 > 203.0.113.7:22 [S]        for the router itself; no laptop ever sees it
```

Without the MASQUERADE rule, pkt1 leaves wan0 with source 192.168.1.20; the server's reply is addressed to a private IP that no internet router carries back, so the laptop sits in SYN-SENT until connect() times out.

## Learn

### Words you need first

- A **public IP** is an address routed on the internet; any host can send to it. A **private IP** is from a range that internet routers do not carry (below).
- A **port** is a 16-bit number (0 to 65535) in the TCP or UDP header that picks a program on a host. A **socket address** is IP plus port, written `192.168.1.20:51000`.
- A **flow** or **connection** is identified by five values: protocol, source IP, source port, destination IP, destination port (the **5-tuple**).
- An **ephemeral port** is the temporary source port the OS picks for an outgoing connection. Linux picks from 32768 to 60999 by default.
- **Netfilter** is the packet-filtering framework in the Linux kernel. `iptables` (and its successor `nft`) are tools that write rules into it.

### Why NAT exists
An IPv4 address is 32 bits, so there are about 4.3 billion of them, far fewer than
devices. The central pool of free IPv4 blocks ran out in 2011. The fix that won was
to give homes and offices **private addresses** that are not routed on the internet
(RFC 1918):

| Private range | Typical use |
|---|---|
| 10.0.0.0/8 | companies, cloud VPCs |
| 172.16.0.0/12 | Docker's default bridge (172.17.0.0/16) lives here |
| 192.168.0.0/16 | home routers |

and to put a **NAT** (network address translation) device at the edge that shares
one public address among all of them. IPv6 has enough addresses that NAT is not
needed, but most of the internet still runs on IPv4 too.

### Source NAT (SNAT) and masquerade
**SNAT** rewrites the **source** address of packets leaving a network. On Linux it
happens in the nat table's **POSTROUTING** chain, after the routing decision, when
the kernel already knows which interface the packet will leave on.

```
iptables -t nat -A POSTROUTING -o wan0 -j MASQUERADE
iptables -t nat -A POSTROUTING -o wan0 -j SNAT --to-source 203.0.113.7
```

Read the first line word by word: `-t nat` the nat table, `-A POSTROUTING` append to
that chain, `-o wan0` only packets leaving through wan0, `-j MASQUERADE` jump to the
MASQUERADE action. **MASQUERADE** is SNAT that uses whatever address the outgoing
interface has right now, which suits a home link whose public IP changes.
`SNAT --to-source` uses a fixed address and is a little cheaper.

### Port translation (PAT / NAPT)
If 50 laptops share one public IP, how does the router know which laptop a reply is
for? It also tracks, and if needed rewrites, the **port**. This is called **PAT**
(port address translation) or **NAPT**, and it is what home routers really do. Each
connection gets a unique public `IP:port`. Linux keeps the original source port when
it is free and only picks another one when two inside hosts would collide.

Worked example: how many connections fit? What must be unique is the reply tuple:
server IP, server port, public IP, public port. Towards **one** server `198.51.100.10:443`,
only the public port can vary, so one public IP gives roughly 64,000 connections
(ports 1024 to 65535). Towards a different server, the same public ports can be used
again. That is why a NAT gateway talking to one busy API can run out of ports while
its table is nowhere near full; the cure is more public IPs or connection reuse.

### Step by step: where NAT happens inside Linux
For a packet from the LAN to the internet, on the router:

1. **Arrive** on lan0.
2. **Conntrack lookup.** Is this packet part of a known flow? The first packet is `NEW`.
3. **nat PREROUTING.** For a `NEW` packet only: DNAT rules are checked here.
4. **Routing decision.** Uses the destination as it is now (after any DNAT). TTL is lowered.
5. **filter FORWARD.** Your allow/deny rules for traffic passing through.
6. **nat POSTROUTING.** For a `NEW` packet only: SNAT/MASQUERADE rules are checked. The chosen translation is saved in the conntrack entry.
7. **Leave** on wan0 with the new source.

For every later packet in **either** direction, steps 3 and 6 do not read your rules at
all: the kernel applies the translation stored in the conntrack entry. For a reply,
"undo SNAT" means rewriting the destination back, and that happens early, at the
PREROUTING stage, so routing sees the real inside address.

Packets started **on the router itself** skip PREROUTING. They pass the nat **OUTPUT**
chain instead, so a DNAT rule in PREROUTING does not affect `curl` run on the router.

### The conntrack table
NAT on Linux is built on **connection tracking** (conntrack). The NAT rules are only
evaluated for the first packet of a connection. The decision is stored, and every
later packet in either direction is translated from the table. One entry, read field by field:

```
$ cat /proc/net/nf_conntrack
ipv4     2 tcp      6 431999 ESTABLISHED src=192.168.1.20 dst=198.51.100.10 sport=51000 dport=443 src=198.51.100.10 dst=203.0.113.7 sport=443 dport=51000 [ASSURED] mark=0 zone=0 use=2
```

- `ipv4 2` the layer 3 family (2 is the kernel's number for IPv4).
- `tcp 6` the protocol and its number (6 = TCP, 17 = UDP, 1 = ICMP).
- `431999` seconds left before this entry is deleted. Each packet resets it.
- `ESTABLISHED` conntrack's view of the TCP state.
- First `src= dst= sport= dport=`: the **original** direction, exactly as the laptop sent it.
- Second set: the **reply** the router expects: from the server to the router's public address 203.0.113.7. The difference between the two sets is the translation.
- `[UNREPLIED]` (not shown here) appears while no reply has been seen yet.
- `[ASSURED]` traffic has been seen both ways; when the table is full, these entries are not thrown out early to make room.
- `mark`, `zone`, `use` are for advanced setups; ignore them for now.

Default timeouts on Linux, for a feel:

```
entry                         timeout
TCP SYN_SENT                  120 s
TCP ESTABLISHED               432000 s (5 days)
TCP TIME_WAIT                 120 s
UDP, one direction only       30 s
ICMP (ping)                   30 s
```

Ping has no ports, so conntrack uses the ICMP **id** field instead:
`icmp 1 29 src=192.168.1.20 dst=198.51.100.10 type=8 code=0 id=1234 src=198.51.100.10 dst=203.0.113.7 type=0 code=0 id=1234`.
Type 8 is echo request, type 0 is echo reply.

The table has a size limit (`net.netfilter.nf_conntrack_max`); when it
fills, the kernel logs `nf_conntrack: table full, dropping packet` and new connections
fail. That is a real outage on busy NAT boxes and Kubernetes nodes. `conntrack -L`
(from the conntrack-tools package) lists the same entries in a friendlier form.

### Reading NAT rules and counters
```
$ iptables -t nat -S POSTROUTING
-P POSTROUTING ACCEPT
-A POSTROUTING -o wan0 -j MASQUERADE
```
`-S` prints rules in the same form you typed them. `-P ... ACCEPT` is the chain's
policy: in the nat table it is normally ACCEPT, meaning "no translation".

```
$ iptables -t nat -L POSTROUTING -v
Chain POSTROUTING (policy ACCEPT 0 packets, 0 bytes)
 pkts bytes target     prot opt in     out     source               destination
    3   180 MASQUERADE  all  --  any    wan0    anywhere             anywhere
```

- `pkts 3, bytes 180` how many packets hit this rule. Because the nat table only sees
  the **first** packet of each connection, 3 here means 3 connections, even if each
  one moved megabytes. Three 60-byte TCP SYNs = 180 bytes.
- `prot all` any protocol. `in any`, `out wan0` the interfaces matched.
- `source`/`destination` `anywhere` = no address filter.

A counter that stays at 0 while you test means your traffic never reached this rule.

### Seeing the rewrite with tcpdump
Capture the same connection on both sides of the router:
```
$ tcpdump -ni lan0 tcp port 443
IP 192.168.1.20.51000 > 198.51.100.10.443: Flags [S], seq 3021456789, win 64240, options [...], length 0
$ tcpdump -ni wan0 tcp port 443
IP 203.0.113.7.51000 > 198.51.100.10.443: Flags [S], seq 3021456789, win 64240, options [...], length 0
```
tcpdump writes `IP.port`. Only the source address changed. The sequence number and
the port stayed the same: plain NAT does not touch them.

### Destination NAT (DNAT) and port forwarding
**DNAT** rewrites the **destination**. It happens in **PREROUTING**, before routing,
so the kernel routes the packet to its new destination.
```
iptables -t nat -A PREROUTING -i wan0 -p tcp --dport 8080 \
  -j DNAT --to-destination 192.168.1.20:8000
```
"Port forwarding" on a home router is exactly this: traffic to the public IP on port
8080 goes to one inside host. The source address is not changed, so the inside host
sees the real client IP. That also means the inside host must send its replies back
**through the same NAT box** (it must be its default gateway), or the un-translation
never happens. If the forwarding policy is DROP, you also need a FORWARD rule that
allows the new destination.

Docker's `-p 8080:80` is the same trick. By default Docker adds a DNAT rule to a
`DOCKER` chain in the nat table that sends host port 8080 to the container's
172.17.x.x:80, plus a MASQUERADE rule so containers can reach out:
```
$ iptables -t nat -S DOCKER
-A DOCKER ! -i docker0 -p tcp -m tcp --dport 8080 -j DNAT --to-destination 172.17.0.2:80
```
`! -i docker0` means "not arriving from the docker0 bridge", so containers do not
loop through their own port mapping.

### Hairpin NAT: works from outside, fails from inside
A classic puzzle: the port forward works from the internet, but a second LAN host
192.168.1.30 that opens `203.0.113.7:8080` gets nothing. Walk it through: the router
DNATs the packet to 192.168.1.20:8000, but keeps the source 192.168.1.30. The server
sees a client on its own subnet and replies **directly** to 192.168.1.30, skipping
the router. The client expected an answer from 203.0.113.7:8080, gets one from
192.168.1.20:8000, and drops it. Fixes: a "hairpin" SNAT rule on the router for
LAN-to-LAN traffic that was DNATed, or simpler, internal DNS that gives inside
clients the private address.

### Why NAT breaks inbound connections
A NAT box only knows where to send a packet if a mapping already exists, and
mappings are created by **outbound** traffic. A new connection that starts from the
internet has no entry, so the router has nowhere to send it. That is why nobody can
connect to your laptop at home, and why you need port forwarding, or a tool that
turns the direction around:
- **Reverse tunnels**: `ssh -R` from the inside host to a public server.
- **Cloudflare Tunnel** and similar: a small agent inside makes an **outbound**
  connection to the provider, and public requests come back down that connection.
  No inbound port is opened.

### CGNAT: NAT on top of NAT
Many ISPs, especially mobile ones, do not even give your router a public address.
They put a large **carrier-grade NAT** in front of many customers, using the shared
range **100.64.0.0/10** (RFC 6598). If your router's WAN address starts with
100.64 to 100.127, port forwarding on your router cannot work, because the ISP's NAT
in front of it will not forward anything. A tunnel still works.

### Cloud angle
| Thing | What it does |
|---|---|
| Internet gateway (AWS) | 1:1 NAT between an instance's private IP and its public IP. The OS only ever sees the private IP. Inbound works if security rules allow. |
| NAT gateway | Many private instances share one public IP, **outbound only**. Sits in a public subnet; the private subnet's route table sends 0.0.0.0/0 to it. |

Long idle connections through a NAT gateway can be dropped when the idle timeout
expires (350 seconds on AWS), so use TCP keepalives for idle database or SSH sessions.

### Troubleshooting this layer

| Symptom | Command | What you see | Meaning |
|---|---|---|---|
| LAN hosts cannot reach the internet | `tcpdump -ni wan0` on the router while a LAN host pings out | Packets leave with source 192.168.1.20 | SNAT is missing or matches the wrong interface (`-o`). |
| Same symptom | Same capture | Nothing at all on wan0 | Not forwarded: `sysctl net.ipv4.ip_forward` is 0, or `iptables -L FORWARD -v` shows drops. |
| Port forward does not work from outside | `iptables -t nat -L PREROUTING -v` | The DNAT rule's counter stays 0 | Traffic never arrives: CGNAT (WAN IP in 100.64.0.0/10), ISP filtering, or wrong `-i`. |
| Same | Counter rises; `tcpdump -ni lan0 port 8000` | SYNs reach the server, no SYN-ACKs come back through the router | The server's default gateway is not this router, a host firewall drops it, or the app listens on 127.0.0.1 only (`ss -ltn`). |
| Port forward works from outside, not from inside | Capture on the server | Replies go straight to the LAN client | Hairpin NAT: add a hairpin SNAT rule or use internal DNS. |
| New connections fail under load, old ones fine | `dmesg`, `cat /proc/sys/net/netfilter/nf_conntrack_count` vs `nf_conntrack_max` | `nf_conntrack: table full, dropping packet`; count = max | Conntrack table full. Raise the max, find what fills it. |
| Idle SSH sessions die after some minutes | Compare with the NAT's idle timeout | Drops happen at a steady idle time | The NAT mapping expired. Use keepalives (`ServerAliveInterval` in SSH). |
| A new NAT rule "does nothing" | `conntrack -L` or `/proc/net/nf_conntrack` | An old entry for the same flow | Rules apply only to new connections. Open a new connection or delete the entry (`conntrack -D`). |

### Common mistakes
- Opening a port on the router while the ISP uses CGNAT.
- Expecting DNAT alone to change the source. It does not, so the inside host must
  route its replies back through the same NAT box.
- Adding a NAT rule and testing with an old connection: rules apply to new connections.
- Reading nat table counters as packet counts. They count first packets, so connections.
- Ignoring `nf_conntrack: table full` in `dmesg` during a traffic spike.

## Do it
Open the lab for this lesson. You will build a LAN, a router and an "internet"
server from network namespaces, watch a ping die because the server has no route to
a private address, fix it with MASQUERADE, read the translation in the conntrack
table and the server's log, then forward a public port to the LAN host with DNAT.

## Check yourself
Take the quiz. It includes a Docker port-publishing question and a CGNAT scenario.

## Interview angle
- Explain SNAT vs DNAT and which chain each lives in, and why (before vs after routing).
- "Why can my laptop reach Google but Google cannot open a connection to my laptop?"
- Conntrack: what it stores, and what happens when the table is full.
- NAT gateway vs internet gateway in a VPC, and how a private subnet gets updates.
- How `docker run -p` works under the hood, and how Cloudflare Tunnel avoids inbound ports.

No-AI rounds: draw the translation for one connection out and back, with addresses
and ports. AI-pair rounds: you may get an AI-written iptables NAT script; you are
graded on spotting the wrong chain, interface or missing forwarding and on proving it
with `iptables -t nat -S`, conntrack and tcpdump.
