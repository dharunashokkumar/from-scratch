---
id: net-routing
title: Routing and the default gateway
track: networking
level: 1
minutes: 50
prerequisites: [net-mac-arp]
skills: [routing-table, default-gateway, longest-prefix-match, ttl, traceroute, ip-route, ip-forward]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"The app server can reach the database but not the internet" and "this one subnet
cannot talk to that one" are routing tickets. They usually come down to a missing
or wrong route, a wrong default gateway, or a box that is not allowed to forward.
In the cloud the same idea shows up as VPC route tables, and one wrong row there can
cut a whole subnet off the internet. If you can read a routing table and run
`ip route get`, you can answer most of these in a minute.

## Picture
![diagram](diagram.d2)

Two LANs that cannot see each other directly, joined by a router that has one leg
in each. Follow the numbered arrows: hostA sends to its gateway, the router looks
up the destination in its own table and passes the packet out of its other leg.

## 💡 Understand it simply

🏠 **Real-life picture.** Think of the post. You write a full address with a PIN code on an envelope and drop it at your local post office. That address never changes all the way. Every post office has a sorting chart on the wall with rows like "PIN starting 56: bag for sorting office B", "PIN starting 5600: bag for sorting office C", "anything else: bag for the head office". The clerk picks the row that matches the **most** digits. At every office the letter goes into a fresh bag with a fresh label naming the next office, but the envelope inside is the same. Each envelope also carries 64 tokens; every office tears one off, and an office that would tear off the last one throws the letter away and posts a "too many hops" note back to the sender, so a letter lost in a loop cannot travel forever. Letters for your own street are hand-delivered. Some building post rooms are not allowed to pass on letters that are not for them at all. And a reply letter is sorted by its own charts on its own way back.

- IP packet = the letter; destination IP = the address with PIN (never changes on the way)
- router = a post office that sorts letters and passes them on
- routing table = the sorting chart on the wall
- prefix length (/24) = how many leading digits a chart row looks at
- longest prefix match = the clerk picks the row that matches the most digits
- default route (0.0.0.0/0) = the "anything else: head office" row
- connected route = your own street (deliver by hand, no other office)
- next hop (`via`) = the office you hand the bag to next
- MAC rewrite at each hop = a new bag label at every office
- TTL = the tokens on the envelope (one torn off per office)
- ICMP Time Exceeded = the "too many hops, destroyed" note to the sender
- `net.ipv4.ip_forward` = whether this office may pass on letters not addressed to it
- traceroute = posting letters with 1, then 2, then 3 tokens to learn each office's name
- return path = the reply letter's own trip, sorted by the other offices' charts

Kinds of rows you will meet in a routing table:

```
route kind         example                                 what the kernel does
connected          192.168.1.0/24 dev eth0 proto kernel    ARP for the destination itself, send direct
static via         10.0.0.0/24 via 198.51.100.2            ARP for 198.51.100.2, send the frame there
default            default via 192.168.1.1                 used when no more specific row matches
host route (/32)   10.0.0.5 via 192.168.1.254              one address only; beats every shorter row
blackhole          blackhole 10.9.0.0/16                   drop silently
unreachable        unreachable 10.9.0.0/16                 drop; the sender gets "No route to host"
(no row matches)   -                                       "Network is unreachable", nothing is sent
```

🎬 **What the system does, step by step**

The laptop pings a server two routers away. Short MAC names: laptop `:20`, R1 LAN side `:01`, R1 WAN side `:a1`, R2 west side `:b1`, R2 east side `:b2`, server `:05` (all 02:00:00:00:00:xx).

```
laptop 192.168.1.20 --- R1 192.168.1.1 | 198.51.100.1 --- R2 198.51.100.2 | 10.0.0.1 --- server 10.0.0.5
        link A                                  link B (198.51.100.0/30)               link C
R1 table: 192.168.1.0/24 dev lan | 198.51.100.0/30 dev wan  | 10.0.0.0/24 via 198.51.100.2
R2 table: 198.51.100.0/30 dev west | 10.0.0.0/24 dev east   | 192.168.1.0/24 via 198.51.100.1
```

```
event                                        packet / table state after it
-----                                        -----------------------------
laptop: ping -c1 10.0.0.5                    lookup: 10.0.0.5 is not in 192.168.1.0/24
                                               -> default via 192.168.1.1 dev eth0
                                             neigh: 192.168.1.1 = :01 (already cached)
 link A  laptop -> R1                        eth  src :20  dst :01
                                             ip   src 192.168.1.20  dst 10.0.0.5  TTL 64
R1 receives on lan                           dst MAC is mine -> take it; dst IP not mine -> forward
                                             lookup 10.0.0.5: 10.0.0.0/24 via 198.51.100.2 dev wan
                                             TTL 64 -> 63, header checksum recomputed
                                             neigh: 198.51.100.2 = :b1
 link B  R1 -> R2                            eth  src :a1  dst :b1     (both MACs are new)
                                             ip   src 192.168.1.20  dst 10.0.0.5  TTL 63
R2 receives on west                          lookup 10.0.0.5: 10.0.0.0/24 dev east (connected)
                                               -> no via, so ARP for 10.0.0.5 itself
                                             TTL 63 -> 62; neigh: 10.0.0.5 = :05
 link C  R2 -> server                        eth  src :b2  dst :05
                                             ip   src 192.168.1.20  dst 10.0.0.5  TTL 62
server: dst IP is mine -> echo reply         lookup 192.168.1.20: default via 10.0.0.1
 link C  server -> R2                        eth  src :05  dst :b2
                                             ip   src 10.0.0.5  dst 192.168.1.20  TTL 64
R2: lookup 192.168.1.20                      192.168.1.0/24 via 198.51.100.1; TTL 64 -> 63
 link B  R2 -> R1                            eth  src :b1  dst :a1   ip TTL 63
R1: lookup 192.168.1.20                      192.168.1.0/24 dev lan (connected); TTL 63 -> 62
 link A  R1 -> laptop                        eth  src :01  dst :20   ip TTL 62
laptop                                       prints "64 bytes from 10.0.0.5: icmp_seq=1 ttl=62"
```

The same path, as traceroute sees it:

```
probe sent by laptop                    what happens                                    line printed
UDP to 10.0.0.5:33434, TTL 1            R1: TTL 1 cannot be lowered -> drop it;          1  192.168.1.1
                                        ICMP Time Exceeded from 192.168.1.1
UDP to 10.0.0.5:33437, TTL 2            R1: 2 -> 1, forward. R2: TTL 1 -> drop it;       2  198.51.100.2
                                        Time Exceeded from 198.51.100.2
UDP to 10.0.0.5:33440, TTL 3            R1: 3 -> 2, R2: 2 -> 1, server receives it;      3  10.0.0.5
                                        nothing listens on 33440 -> ICMP Port Unreachable
traceroute                              Port Unreachable came from the target -> stop
```

(Each hop gets 3 probes, so the port goes up by 3 per hop: 33434 to 33436 for hop 1, and so on.)

Without the `192.168.1.0/24 via 198.51.100.1` row on R2, the request still reaches the server, but the reply dies at R2: R2 has no route back, drops it and sends "Destination Net Unreachable" to 10.0.0.5. The laptop just sees 100% packet loss, and the forward path looks perfect.

## Learn

### Words you need first

- An **interface** is a network connection on a device, real (`eth0`) or virtual (`a-eth0`).
- A **subnet** is a block of addresses that share one link, such as 10.0.1.0/24 (from the IP lesson). Hosts in the same subnet talk directly; anything else needs a router.
- A **prefix** is the network part of an address block. `/24` means the first 24 bits are fixed. A bigger number means a smaller, more specific block.
- A **route** is one row in a routing table: "for destinations in this prefix, do this".
- The **next hop** is the device you hand a packet to next. A **hop** is one router on the way.

### What a router does
A **router** is any device that moves IP packets from one network to another. It
has an interface in each network it joins. When a packet arrives that is not
addressed to the router itself, the router looks at the **destination IP**, picks
the best matching row in its **routing table**, lowers the packet's TTL by one, and
sends it out of the interface that row names.

Your laptop does the same lookup for every packet it sends, even though it never
forwards anything for others. Every host has a routing table.

### Step by step: a host sends a packet
Laptop 192.168.1.20/24 runs `ping 10.0.0.5`.

1. **Pick a route.** The kernel compares 10.0.0.5 with every row and keeps the longest match. Only `default via 192.168.1.1` matches.
2. **Pick a source address.** The row (or the interface) says `src 192.168.1.20`.
3. **Find the next hop's MAC.** The row says `via 192.168.1.1`, so the kernel needs the router's MAC, not the server's. It checks the neighbour table and ARPs if needed.
4. **Build and send.** Frame: destination MAC = router. Packet inside: source 192.168.1.20, destination 10.0.0.5, TTL 64.

If step 1 finds no row at all, it stops right there with `Network is unreachable`. No ARP, no frame.

### Step by step: a router forwards a packet
1. **Receive.** A frame arrives addressed to the router's MAC. It removes the Ethernet header.
2. **Is it for me?** The destination IP 10.0.0.5 is not one of the router's own addresses.
3. **May I forward?** If `net.ipv4.ip_forward` is 0, the packet is dropped here.
4. **Look up** 10.0.0.5 with longest prefix match. No match: drop and send ICMP "Destination Net Unreachable" to the sender.
5. **TTL.** If the TTL is 1 or less, drop and send ICMP "Time Exceeded". Otherwise lower it by one and fix the header checksum.
6. **Next hop's MAC.** ARP for the `via` address, or for the destination itself on a connected route.
7. **Send** a new frame: source MAC = the router's outgoing interface, destination MAC = next hop.

The source and destination IP addresses are not touched (unless NAT is configured, next lesson).

### Reading a routing table
```
$ ip route
default via 10.0.1.1 dev a-eth0
10.0.1.0/24 dev a-eth0 proto kernel scope link src 10.0.1.2
```

| Row | Meaning |
|---|---|
| `10.0.1.0/24 dev a-eth0 proto kernel` | **Connected route.** The kernel added it when you gave the interface 10.0.1.2/24. Anything in 10.0.1.0/24 is on this wire: find its MAC with ARP and send directly. |
| `default via 10.0.1.1` | **Default route**, also written 0.0.0.0/0. "For anything else, hand the packet to 10.0.1.1." That address is the **default gateway**. |
| `via` | The **next hop**: the router you pass the packet to. It must be on a directly connected network, because you reach it with ARP. |

A typical laptop on Wi-Fi shows a few more words:
```
$ ip route
default via 192.168.1.1 dev wlan0 proto dhcp src 192.168.1.20 metric 600
192.168.1.0/24 dev wlan0 proto kernel scope link src 192.168.1.20 metric 600
```

- `default` the destination, here 0.0.0.0/0.
- `via 192.168.1.1` the next hop. The connected route has no `via`: the destination itself is the next hop.
- `dev wlan0` the interface to send out of.
- `proto dhcp` who added the row: DHCP gave this gateway. `proto kernel` means the kernel added it from the interface address. Rows you add by hand show `proto static` or nothing.
- `scope link` the destinations are directly on this link.
- `src 192.168.1.20` the source address to use for packets you start on this host.
- `metric 600` a cost. Between two rows with the same prefix, the lower metric wins. For example, NetworkManager gives wired links 100 and Wi-Fi 600, so a plugged-in cable takes over the default route.

The packet's destination IP never changes on the way. Only the next hop changes at
each step, which is why each hop writes a new destination MAC (from the last lesson)
but keeps the same IP header addresses.

### Longest prefix match
Several rows can match one address. The kernel picks the one with the **longest
prefix**, meaning the most specific network (the biggest `/` number).

Table on hostA:
```
default via 10.0.1.1          (/0, matches everything)
10.0.2.0/24 via 10.0.1.1      (/24)
10.0.2.128/25 via 10.0.1.254  (/25)
```

| Destination | Rows that match | Winner |
|---|---|---|
| 10.0.2.200 | /0, /24, /25 (200 is in .128 to .255) | /25 via 10.0.1.254 |
| 10.0.2.2 | /0, /24 (2 is not in the /25) | /24 via 10.0.1.1 |
| 198.51.100.7 | only /0 | default via 10.0.1.1 |

Why is 10.0.2.200 inside 10.0.2.128/25? A /25 fixes the first 25 bits: the first three bytes plus the top bit of the last byte. 128 in binary is `1000 0000`, so the /25 holds every address whose last byte starts with a 1 bit: 128 to 255. 200 is `1100 1000`, top bit 1: inside. 2 is `0000 0010`, top bit 0: outside.

The order of rows in the file does not matter. Specific beats general, always.
When two rows have the same prefix length, a lower **metric** wins.

### Asking the kernel directly
Do not do the lookup in your head on a real box. Ask:
```
$ ip route get 10.0.2.2
10.0.2.2 via 10.0.1.1 dev a-eth0 src 10.0.1.2 uid 0
    cache
```

- `10.0.2.2` the destination you asked about.
- `via 10.0.1.1` the next hop chosen. No `via` would mean "on my own link".
- `dev a-eth0` the interface the packet would leave from.
- `src 10.0.1.2` the source address the kernel would use.
- `uid 0` you asked as root (user id 0). `cache` is a detail of the kernel's lookup; ignore it.

If there is no matching route you get `RTNETLINK answers: Network is unreachable`.
`ip route get` only reads the table: it sends nothing, so it works even when the next hop does not exist yet.

### Adding and removing routes
```
ip route add 10.0.2.0/24 via 10.0.1.1          add a static route
ip route add default via 10.0.1.1              add a default gateway
ip route replace 10.0.2.0/24 via 10.0.1.254    add, or overwrite if it exists
ip route del 10.0.2.0/24                       remove it
```
Two errors you will see:

- `Error: Nexthop has invalid gateway.` The `via` address is not inside any connected subnet, so the kernel could never ARP for it.
- `RTNETLINK answers: File exists` A row for that prefix already exists. Use `replace`, or delete it first.

Routes added with `ip` are gone after a reboot. Permanent ones go in the distro's network config (netplan, NetworkManager, systemd-networkd).

### TTL, and what ping's `ttl=` tells you
Every IPv4 packet carries a **TTL** (time to live), a counter set by the sender
(Linux uses 64, Windows 128). Each router lowers it by one. A router that would lower
it to 0 drops the packet and sends back an ICMP **Time Exceeded** message. TTL stops a
packet from looping forever when routes are wrong. (IPv6 calls the same field hop limit.)

ping prints the TTL of each **reply**:
```
64 bytes from 10.0.0.5: icmp_seq=1 ttl=62 time=0.081 ms
```
- `64 bytes` the size of the ICMP reply. `from 10.0.0.5` who answered.
- `icmp_seq=1` the probe number; gaps mean lost probes.
- `ttl=62` the reply left the server with 64 and lost 2 on the way: 2 routers between you. A reply with `ttl=118` probably started at 128 (Windows) and crossed 10 routers. It is a hint, not proof, because senders can pick other start values.
- `time=0.081 ms` the round-trip time.

### How traceroute works
**traceroute** uses TTL on purpose. It sends probes with TTL 1, then 2, then 3.
The first router answers the TTL 1 probe with Time Exceeded, which reveals its
address; the second router answers TTL 2, and so on. Linux traceroute sends UDP
probes to high ports (starting at 33434) by default, so the final host answers with ICMP **Port
Unreachable**, and traceroute knows it has arrived. Windows `tracert` uses ICMP
echo instead.

```
$ traceroute -n 10.0.0.5
traceroute to 10.0.0.5 (10.0.0.5), 30 hops max, 60 byte packets
 1  192.168.1.1  0.412 ms  0.351 ms  0.330 ms
 2  198.51.100.2  1.020 ms  0.987 ms  0.954 ms
 3  10.0.0.5  1.310 ms  1.288 ms  1.270 ms
```

- Header: it gives up after 30 hops; each probe is 60 bytes.
- Each line: the hop number (= the TTL used), the address that answered, then 3 round-trip times, one per probe.
- `-n` skips reverse DNS lookups, which are slow and not needed.
- `*` means that probe got no answer in time. `* * *` on one line is often a router that does not send ICMP, or a firewall that drops it. If later hops answer, the path works.
- Markers after a time: `!N` network unreachable, `!H` host unreachable, `!X` blocked by a filter.

### Forwarding must be switched on
A Linux box only forwards packets between its interfaces when
`net.ipv4.ip_forward = 1`. The default on a fresh install is 0, which is the safe
choice for a server. Docker, Kubernetes nodes and home routers turn it on.
```
sysctl net.ipv4.ip_forward          # read
sysctl -w net.ipv4.ip_forward=1     # set until reboot
```
To keep it after reboot, put the line in a file under `/etc/sysctl.d/`.

A box with forwarding off still answers pings to **its own** addresses on every
interface. So "I can ping the router's far side" proves little.

### Static vs dynamic routing
**Static routes** are rows you type by hand (`ip route add 10.0.2.0/24 via 10.0.1.1`).
Fine for a few networks, painful when links change.

**Dynamic routing** lets routers tell each other which networks they can reach.
**OSPF** is used inside one organization: every router learns the full map of links
and computes shortest paths, so when a link dies traffic moves to another path in
seconds. **BGP** is how independent networks (ISPs, clouds, big companies, each
called an **autonomous system**) tell each other which address blocks they can
deliver. BGP mostly trusts what neighbors announce, so one bad announcement or a
withdrawn route can make a large site unreachable for the whole internet until it is
fixed. Several famous outages were exactly that.

### The return path and asymmetric routing
Every reply is a brand-new packet that the far end routes with **its own** table.
A working forward path says nothing about the way back. In the trace above, R2
needs its own row for 192.168.1.0/24; without it, replies die at R2.

The reply also does not have to take the same path as the request. That is normal on
the internet (**asymmetric routing**), but it breaks stateful firewalls and NAT, which
expect to see both directions of a connection.

### Cloud angle: VPC route tables
A cloud VPC subnet has a route table that works exactly like `ip route`:

| Destination | Target | Meaning |
|---|---|---|
| 10.0.0.0/16 | local | the VPC itself; always present |
| 0.0.0.0/0 | internet gateway | public subnet: instances with public IPs reach the internet |
| 0.0.0.0/0 | NAT gateway | private subnet: outbound only (next lesson) |

"Private instance cannot reach the internet" is very often a missing or wrong
0.0.0.0/0 row. Longest prefix match applies here too.

### Troubleshooting this layer

| Symptom | Command | What you see | Meaning |
|---|---|---|---|
| `ping: connect: Network is unreachable`, instantly | `ip route get 10.0.0.5` | `RTNETLINK answers: Network is unreachable` | This host has no matching route and no default. Add one. |
| `From 198.51.100.2 icmp_seq=1 Destination Net Unreachable` | `traceroute -n 10.0.0.5` | The path ends at that router, maybe with `!N` | That router has no route for the destination. Fix its table. |
| ping just times out, no error message | `traceroute -n 10.0.0.5` | Good hops, then `* * *` to the end | Lost after the last good hop: the next router, its forwarding, a firewall, or the return path. |
| The server gets requests but you get no replies | `tcpdump -ni eth0 icmp` on the server, then `ip route get 192.168.1.20` there | `echo request` lines, replies leave toward a gateway that has no way back (or none leave) | Return path. Fix the route on the server or on its gateway. |
| `From 198.51.100.1 icmp_seq=1 Time to live exceeded` | `traceroute -n 10.0.0.5` | The same two addresses alternate until hop 30 | Routing loop: two routers point at each other for that prefix. |
| Both sides can ping the Linux router, but not each other | `sysctl net.ipv4.ip_forward` on the router | `net.ipv4.ip_forward = 0` | Forwarding is off. |
| Traffic leaves on the wrong interface | `ip route get <dest>`, `ip route` | Two `default` rows | The lower metric wins. Remove one or set metrics on purpose. |

### Common mistakes
- A gateway that is not on a connected subnet. The next hop must be reachable by ARP.
- Two default routes on different interfaces, then wondering which one is used.
- Forgetting `ip_forward` on a Linux box meant to route.
- Fixing the forward path and forgetting the return path. Both ends need a route back.
- Reading `* * *` in traceroute as "the network is down".

## Do it
Open the lab for this lesson. You will build two LANs and a router from network
namespaces and veth pairs, watch pings fail with no route and with forwarding off,
fix both, trace the path with traceroute, and prove longest prefix match with
`ip route get`.

## Check yourself
Take the quiz. It includes a longest-prefix-match drill and a broken-gateway
scenario.

## Interview angle
- Walk through what a host does with a packet for an address outside its subnet
  (routing table, default gateway, ARP for the gateway's MAC, not the destination's).
- Longest prefix match on a small table, done on a whiteboard.
- How traceroute works and why `* * *` does not mean the path is broken.
- "Private subnet instances cannot reach the internet": route tables, NAT gateway, return path.
- BGP vs OSPF at one-paragraph depth, and why BGP mistakes cause global outages.

No-AI rounds: draw two subnets and a router from memory and trace one packet,
naming each table lookup. AI-pair rounds: you may get an AI-written route table or
`ip route` script; you are graded on spotting the wrong next hop or missing return
route and on saying how you would verify it (`ip route get`, `traceroute -n`).
