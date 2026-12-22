---
id: net-basics
title: What a network is
track: networking
level: 0
minutes: 45
prerequisites: []
skills: [network-basics, lan-wan, packets, bandwidth-latency, ip, ping, ip-netns]
interview_modes: [no-ai, ai-pair]
---

## Why it matters

Almost every backend ticket is secretly a network question. "The API is slow" can be latency between two regions. "The service is down" can be a server that is up but unreachable. Before you can debug any of that, you need a clear picture of what sits between a client and a server, and two numbers you will use forever: bandwidth and latency.

## Picture

![diagram](diagram.d2)

Read it left to right. The laptop sends data to its home router, the router hands it to the ISP, the ISP passes it across many other networks, and it finally reaches the server for example.com. Each arrow is a link; each box with an address is a host or a device that forwards traffic.

## 💡 Understand it simply

🏠 **Real-life picture.** A network is the postal system. Your home LAN is your apartment society. Every flat has an address. Inside the society, the watchman carries notes from flat to flat. Anything going to another city is dropped in the post box at the main gate, and from there post offices pass it from city to city until it reaches the right house. A big parcel is never sent in one piece: it is cut into many small numbered postcards, and each postcard travels on its own.

- network = the postal system (all the places that can send letters to each other)
- host = one flat or one office (it sends and receives letters)
- link = the road between two places (a cable, Wi-Fi, fiber)
- switch = the society watchman (moves notes between flats inside the same society only)
- router = a post office sorting counter (looks at the address and picks the next van)
- LAN = your apartment society (close together, one owner)
- WAN = the highways and mail trains between cities
- internet = all the post offices of all countries agreeing to pass each other's letters
- packet = one postcard (a big file becomes thousands of postcards)
- IP address = the full postal address with PIN code (where the postcard finally goes)
- DNS = the contact list on your phone (turns the name "example.com" into the address)
- default gateway = the post box at the main gate (anything not for this society goes here)
- client = the person who writes first; server = the office that waits for letters and answers
- bandwidth = how many postcards the mail van carries per second (width of the road)
- latency / RTT = how long one postcard takes to go and its answer to come back
- loopback 127.0.0.1 = a note to yourself left on your own table (it never leaves the flat)

Where the destination is decides what happens:

```
destination              plain meaning                 what happens to the packet
-----------              -------------                 --------------------------
127.0.0.1 (loopback)     note to yourself              never leaves the machine; RTT well under 0.1 ms
192.168.1.21 (same LAN)  flat in your own society      sent straight over Wi-Fi/switch; RTT about 1-10 ms
203.0.113.10 (far away)  letter to another city        handed to gateway 192.168.1.1, then router to router
far away, no gateway     no post box at the gate       "Network is unreachable"; nothing is sent at all
```

🎬 **What the system does, step by step**

Trace 1: `ping -c 3 203.0.113.10` from the laptop 192.168.1.20. In this example the path has 9 routers each way.

```
event                                         state after it
-----                                         --------------
$ ping -c 3 203.0.113.10                      prints: PING 203.0.113.10 (203.0.113.10) 56(84) bytes of data.
                                              (56 bytes of data + 8 ICMP header + 20 IP header = 84)
laptop: is 203.0.113.10 inside                no -> use the default route:
  my LAN 192.168.1.0/24?                         default via 192.168.1.1 dev wlan0
round 1
 pkt  192.168.1.20 -> 203.0.113.10            ICMP echo request, icmp_seq=1, TTL=64
      over Wi-Fi to the home router           ping starts a stopwatch for seq 1
 home router 192.168.1.1                      TTL 64 -> 63; source rewritten to its public
                                                IP 198.51.100.7 (NAT, lesson 6); sent to the ISP
 8 more routers (ISP + other networks)        each one: TTL - 1; picks the next hop
 server 203.0.113.10 receives it              TTL = 64 - 9 = 55; kernel builds an echo reply
 reply 203.0.113.10 -> laptop                 TTL starts at 64, 9 routers on the way back
 laptop receives reply                        TTL = 55; stopwatch stops at 38.4 ms
                                              prints: 64 bytes from 203.0.113.10: icmp_seq=1 ttl=55 time=38.4 ms
round 2 (1 second later)                      seq=2 same trip -> time=37.9 ms
round 3 (1 second later)                      seq=3 same trip -> time=39.1 ms
count reached (-c 3) -> ping stops            prints: 3 packets transmitted, 3 received, 0% packet loss
                                              rtt min/avg/max/mdev = 37.900/38.467/39.100/0.492 ms
```

Trace 2: a page that makes 15 API calls one after another, from Singapore to a server in Mumbai (RTT about 60 ms, each answer is tiny).

```
event                           clock after it
-----                           --------------
call 1 sent, answer back        60 ms
call 2 sent, answer back        120 ms
call 3 ... call 14              180 ms ... 840 ms (60 ms added every round)
call 15 sent, answer back       900 ms -> page can finally draw
upgrade link 100 -> 1000 Mbps   still about 900 ms (answers are tiny; distance did not change)
send all 15 calls in parallel   about 60 ms (one round trip, shared by all 15)
```

What if: delete the default route and step 2 of trace 1 has nowhere to go; ping prints `ping: connect: Network is unreachable` and not a single packet leaves the laptop.

## Learn

### A network is hosts joined by links

A **network** is two or more computers that can send data to each other.

- A **host** is any device that sends or receives data: a laptop, a phone, a server, a container.
- A **link** is the path between two devices: an Ethernet cable, Wi-Fi, fiber, or a virtual cable inside one machine.
- A **switch** connects hosts inside one local network and moves data between them.
- A **router** connects different networks and decides where data goes next.
- An **interface** is one network connection point on a host, such as `eth0` (wired) or `wlan0` (Wi-Fi). One host can have several.

The box your ISP gave you is usually several things in one case: a router, a small switch, a Wi-Fi access point, and more. You will meet each job separately in later lessons.

### LAN, WAN and the internet

| Term | Meaning | Example |
|---|---|---|
| LAN (local area network) | Hosts close together, usually one owner | Your home Wi-Fi, one office floor, one rack |
| WAN (wide area network) | Links that cover long distances | Your ISP's lines, a company link between Mumbai and Chennai |
| Internet | A network of networks | ISPs, clouds and companies joined by routers |

An **ISP** (internet service provider) is the company that connects your home or office to the rest of the internet. No single company runs "the internet". It is thousands of independent networks that agree to pass traffic to each other. Your packet to example.com may cross three or four of them.

### Packets: data is cut into pieces

Data does not travel as one long stream. It is cut into **packets**: small chunks, each with a **header** (a few bytes of labels in front) that says where it comes from and where it goes. On Ethernet and most Wi-Fi a packet carries at most 1500 bytes. That limit is called the **MTU** (maximum transmission unit).

Why cut it up?

1. **Sharing.** Many hosts can use the same link at once, because packets from different conversations take turns.
2. **Recovery.** If one packet is lost, only that piece is sent again, not the whole file.
3. **Routing.** Each packet carries its own destination, so every router can forward it on its own.

Worked example. The headers use some of the 1500 bytes (20 for IP, 20 to 32 for TCP), so a packet holds roughly 1450 bytes of your data. A 3 MB image is 3,000,000 / 1450, about 2,070 packets. Lose one and only that one is resent.

### Addresses and names

Every host on a network needs an **address** so packets can find it. On the internet that is an **IP address**, such as `192.168.1.20` or `203.0.113.10`.

Humans remember **names** like `example.com`. A system called **DNS** (domain name system) turns names into addresses. Your Linux machine finds its DNS server in `/etc/resolv.conf`. Rule of thumb: names are for people, addresses are for packets. You will learn the address format in the subnets lesson and DNS later in this track.

### Client and server

- A **server** is a program that waits for requests, for example a web server listening on port 443. A **port** is a number that picks which program on the host gets the data.
- A **client** is a program that starts the conversation, for example your browser or `curl`.

The same machine can be both. Your API server is a server to users and a client to its database.

### Step by step: what happens when you run `curl https://example.com`

At the level of this lesson, from the laptop 192.168.1.20:

1. **Name to address.** curl asks DNS for the address of example.com and gets back `203.0.113.10`. That is already one round trip to the DNS server.
2. **Local or not?** The kernel (the core of the operating system, which owns the network) checks: is 203.0.113.10 inside my own LAN, 192.168.1.0/24? No.
3. **Pick the gateway.** Anything not local goes to the **default gateway**, the router 192.168.1.1. The laptop sends the packet over Wi-Fi to it.
4. **Out of the house.** The home router forwards it over the WAN link to the ISP. On the way it swaps the private source address for its public one (that is NAT, lesson 6).
5. **Hop by hop.** Each router on the way reads the destination address and passes the packet to the next router. Each pass is one **hop**.
6. **At the server.** 203.0.113.10 receives the packet. The web server listening on port 443 handles the request and sends a reply to the source address.
7. **Back home.** The reply travels the same way in reverse. The time from step 3 until the reply lands is one **RTT**.

If any step fails, everything after it never happens. That is why troubleshooting goes in this same order.

### Bandwidth versus latency

These two get mixed up all the time.

- **Bandwidth** is how much data a link can carry per second, measured in **bits** per second (Mbps = million bits, Gbps = billion bits). Think of the width of a pipe.
- **Latency** is how long one piece of data takes to get there. We usually measure **RTT** (round-trip time): there and back, in milliseconds (ms, thousandths of a second).

Watch the units. Links are sold in megabits (Mb), files are measured in megabytes (MB), and 1 byte = 8 bits.

Worked example 1, bandwidth. A 1 GB file is 1,000 MB = 8,000 megabits.

- On a 100 Mbps link: 8,000 / 100 = 80 seconds (a little more in practice, because headers use some space).
- On a 1 Gbps link: 8,000 / 1,000 = 8 seconds.
- 100 Mbps is 100 / 8 = 12.5 MB/s at most.

Worked example 2, latency. Light in fiber covers about 200 km per millisecond. Mumbai to Singapore is roughly 3,900 km in a straight line, so one way takes at least 3,900 / 200 = about 20 ms, and a round trip at least 40 ms. Real cables do not run straight and routers add a little delay, so you measure roughly 60 ms. No upgrade can beat the speed of light.

### Which number matters: a rough model

A rough model for one request: **time = (round trips x RTT) + (size / bandwidth)**. It ignores some TCP details you will meet later, but it tells you which number matters.

| Case | Round trips x RTT | Size / bandwidth | What dominates |
|---|---|---|---|
| One 20 KB API answer, 60 ms RTT, 100 Mbps | 1 x 60 ms = 60 ms | 160 kilobits / 100 Mbps = 1.6 ms | Latency |
| 15 such calls in a row | 15 x 60 ms = 900 ms | 15 x 1.6 ms = 24 ms | Latency |
| 1 GB backup, 60 ms RTT, 100 Mbps | about 60 ms | 80 s | Bandwidth |

Rough RTT numbers to keep in your head:

| Path | Typical RTT (roughly) |
|---|---|
| Same machine (loopback) | well under 0.1 ms |
| Two servers in the same rack or data center | under 1 ms |
| Home laptop to home router over Wi-Fi | about 1 to 10 ms |
| Mumbai to Singapore | roughly 60 ms |
| Mumbai to US East Coast | roughly 200 ms |

A bigger pipe helps a large download. It does nothing for a chatty API that makes 50 small calls in a row: 50 x 60 ms RTT is 3 seconds of waiting.

### Read your interfaces, line by line

```
$ ip -br addr
lo               UNKNOWN        127.0.0.1/8 ::1/128
eth0@if20        UP             172.17.0.2/16
```

`-br` means brief: one line per interface, three columns.

- Column 1, the interface name. `lo` is the **loopback** interface; `127.0.0.1` always means "this same machine". `eth0` is the real interface. The `@if20` part means it is one end of a virtual cable whose other end is interface number 20 outside this container.
- Column 2, the state. `UP` means the link works. `DOWN` means it is switched off or unplugged. `UNKNOWN` on `lo` is normal: loopback has no cable to report on.
- Column 3, the addresses. `172.17.0.2/16` is the IPv4 address; the `/16` says how big the local network is (subnets lesson). `::1/128` is the IPv6 loopback.

### Read your routes, line by line

```
$ ip route
default via 172.17.0.1 dev eth0
172.17.0.0/16 dev eth0 proto kernel scope link src 172.17.0.2
```

Each line is a rule: "for these destinations, send this way".

- `default` matches every destination that no other line matches. `via 172.17.0.1` names the **default gateway**, the router that gets those packets. `dev eth0` is the interface to send them out of.
- `172.17.0.0/16 dev eth0` covers the local network: these hosts are reached directly, no router. `proto kernel` means the kernel added this line by itself when the address was set. `scope link` means "directly on this link". `src 172.17.0.2` is the source address used for these packets.

### Read ping's output, line by line

```
$ ping -c 3 127.0.0.1
PING 127.0.0.1 (127.0.0.1) 56(84) bytes of data.
64 bytes from 127.0.0.1: icmp_seq=1 ttl=64 time=0.031 ms
64 bytes from 127.0.0.1: icmp_seq=2 ttl=64 time=0.037 ms
64 bytes from 127.0.0.1: icmp_seq=3 ttl=64 time=0.058 ms

--- 127.0.0.1 ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2050ms
rtt min/avg/max/mdev = 0.031/0.042/0.058/0.011 ms
```

`ping` sends a small **ICMP echo request** (ICMP is the control-message protocol that travels with IP) and waits for the **echo reply**.

- `56(84) bytes`: 56 bytes of filler data; 84 with the 8-byte ICMP and 20-byte IP headers.
- `64 bytes from 127.0.0.1`: a reply arrived (56 data + 8 ICMP header) and who sent it.
- `icmp_seq=1`: the sequence number. Gaps (1, 2, 4) mean packet 3 was lost.
- `ttl=64`: **TTL** (time to live) is a counter in every packet; each router subtracts 1 and drops the packet at 0, so a packet can never loop forever. Linux starts at 64. A reply with `ttl=55` crossed 9 routers.
- `time=0.031 ms`: the RTT for this one packet.
- The summary: sent, received, loss percent, then the minimum, average, maximum RTT and `mdev` (how much the times jump around).

### Network namespaces: fake hosts inside one machine

The lab builds a tiny network without extra computers. A **network namespace** is a separate copy of Linux's network stack: its own interfaces, addresses and routes. To the programs inside, it looks like a different machine. A **veth pair** is two virtual interfaces joined like the two ends of a cable: whatever goes in one end comes out of the other. Docker gives every container its network this way.

```
$ ip netns add h1
$ ip netns add h2
$ ip link add veth-h1 type veth peer name veth-h2
$ ip link set veth-h1 netns h1
$ ip link set veth-h2 netns h2
```

Step by step: make two namespaces, make a cable with two ends, push one end into each namespace. Then you give each end an address, bring it up, and ping across. `ip -n h1 ...` runs an `ip` command inside h1; `ip netns exec h1 ping ...` runs any program there.

### Troubleshooting this layer

Work from your own machine outward, in the same order as the step-by-step walkthrough.

| Symptom | Command | What you would see | What it means |
|---|---|---|---|
| Nothing works | `ip -br addr` | interface `DOWN`, or no IPv4 address | Link is off or no address was given |
| Address starts with 169.254 | `ip -br addr` | `169.254.37.12/16` | The machine gave itself an address because DHCP (automatic address setup) failed |
| `Network is unreachable` | `ip route` | no `default` line | No gateway: packets for other networks have nowhere to go |
| Internet down, LAN unsure | `ping -c 3 192.168.1.1` | `100% packet loss` | Problem between you and the router: Wi-Fi, cable, or the router |
| Numbers work, names fail | `ping -c 1 example.com` | `Temporary failure in name resolution` | DNS problem, not the path |
| Ping works, site does not load | `curl -v https://example.com` | `Connection refused` or a timeout | Host is reachable; the service or a firewall on its port is the problem |
| Every page slow, big downloads fine | `ping -c 10 <server>` | `time=` values around 200 ms | Latency-bound: cut round trips or move closer |
| Small calls fine, big downloads slow | `ping` low, transfer rate low | `time=2 ms` but only a few MB/s | Bandwidth-bound: a slow or shared link |

One warning: many servers and firewalls drop ping on purpose. A ping that fails is a hint, not proof that the host is down.

### Common mistakes

- Saying "the internet is slow" when one link or one region is slow. Measure first.
- Buying bandwidth to fix latency. They are different problems.
- Mixing Mbps and MB/s. Divide by 8.
- Thinking `127.0.0.1` reaches another machine. It never leaves the host.
- Treating a failed ping as proof the server is down.

### Key terms

host, interface, link, switch, router, LAN, WAN, ISP, packet, header, MTU, IP address, DNS, port, client, server, bandwidth, latency, RTT, TTL, hop, loopback, default gateway, network namespace, veth pair.

## Do it

Open the lab for this lesson. You will find your container's IP address and default gateway, measure RTT on loopback, and then build a tiny two-host network inside one container with network namespaces and a virtual cable. You finish by writing down the RTT you measured.

## Check yourself

Take the quiz. It mixes definitions with two short scenarios about latency and bandwidth.

## Interview angle

- Explain LAN, WAN and the internet in one breath, and what a router does that a switch does not.
- Bandwidth versus latency, with a real example of when more bandwidth does not help.
- Why data is split into packets.
- Read `ip addr` and `ip route` output aloud and find the default gateway.
- Back-of-envelope latency: "users in Singapore hit our Mumbai API, each page makes 20 sequential calls; how slow is it?"

No-AI rounds: draw the home-to-server picture from memory and explain each box. AI-pair rounds: you may use an assistant, but you are graded on catching its wrong claims (for example, mixing up Mbps and MB/s) and explaining why.
