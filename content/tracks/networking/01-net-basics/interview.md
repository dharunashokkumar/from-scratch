# Interview questions: What a network is

### Q: What is the difference between a switch and a router?
**Mode:** no-ai

A switch connects hosts inside one local network. It forwards frames using hardware (MAC) addresses and does not care which network an IP address belongs to. A router connects different networks. It reads the destination IP address, looks it up in its routing table, and sends the packet to the next hop. A switch keeps traffic inside a LAN; a router is the exit from a LAN to other networks. At home one box usually does both jobs, plus Wi-Fi and NAT, which is why people mix them up. On a Linux host I can see the router I depend on with `ip route` (the `default via` line).

**Follow-ups:**
- What is a LAN versus a WAN? : LAN is hosts close together under one owner (home, office floor, rack); WAN is long-distance links such as an ISP backbone or inter-city lines.
- What is the internet? : A network of independent networks (ISPs, clouds, companies) joined by routers that agree to carry each other's traffic.
- Can a device be both? : Yes, a home router or an L3 switch does switching and routing.

### Q: Explain bandwidth versus latency with an example where more bandwidth does not help.
**Mode:** no-ai

Bandwidth is how much data per second a link can carry, in bits per second. Latency is how long a piece of data takes to arrive; we usually quote round-trip time in milliseconds. A wide pipe can still be far away. Example: a dashboard in Singapore calls an API in Mumbai 30 times in sequence. RTT is roughly 60 ms, so that is about 1.8 s of pure waiting, and upgrading from 100 Mbps to 1 Gbps changes almost nothing because each response is tiny. What helps is fewer round trips (batching, parallel calls, HTTP/2 multiplexing), caching, or moving the service closer. A 10 GB backup is the opposite case: it is bandwidth-bound. I measure RTT with `ping` and throughput with a tool like `iperf3`.

**Follow-ups:**
- Rough RTT inside one data center? : Under 1 ms.
- Why can't latency go to zero? : Light in fiber travels about 200 km per ms, so distance sets a floor.
- 100 Mbps in MB/s? : About 12.5 MB/s, because 8 bits make a byte.

### Q: Why do networks split data into packets?
**Mode:** no-ai

Three reasons. First, sharing: many conversations can use one link because their packets interleave, instead of one transfer holding the line. Second, recovery: if a packet is lost, only that packet is resent. Third, independent forwarding: every packet carries its source and destination, so each router can forward it on its own and traffic can go around a failed link. The cost is overhead (every packet carries headers) and the receiver may need to reorder packets, which TCP handles. On Ethernet a packet is usually at most about 1500 bytes of IP data, so a 3 MB file is around two thousand packets.

**Follow-ups:**
- What is in a packet header at minimum? : Source and destination address, plus enough to identify the protocol and length.
- Who puts packets back in order? : The transport layer, TCP, on the receiving host.

### Q: A developer says "the server is up, I can SSH to it, but the website does not load from the office". Walk me through your first checks.
**Mode:** no-ai

I split the path into pieces and test each. On my machine: `ip -br addr` to confirm I have an address, `ip route` to confirm a default gateway, and `ping` the gateway to check the local LAN. Then I check name resolution (does `example.com` resolve to the server's address?), then reachability of the server's address with `ping` (ICMP may be blocked, so a failure here is a hint, not proof), then the actual service port with `curl -v https://example.com` or `nc -vz host 443`. SSH working proves the host is reachable on port 22 only; port 443 can still be blocked by a firewall, or the web server can be down or listening only on 127.0.0.1. I would also try from outside the office to see whether the problem is the office network or the server.

**Follow-ups:**
- Why is ping failing not proof the server is down? : Many firewalls drop ICMP while allowing TCP.
- How do you check what the server listens on? : `ss -ltnp` on the server.

### Q: An AI assistant wrote this explanation for a junior engineer. Review it.
**Mode:** ai-pair

```
Our link is 100 MB/s, so a 1 GB file takes about 10 seconds.
Latency and bandwidth are the same thing: a faster link always
means lower ping. The default gateway is our DNS server, and
127.0.0.1 is the IP other machines use to reach this server.
```

Four mistakes. First, links are sold in megabits per second. If the link is 100 Mbps, that is about 12.5 MB/s, so 1 GB takes roughly 80 seconds, not 10. Second, bandwidth and latency are different: bandwidth is volume per second, latency is delay; a faster link does not reduce the distance-driven part of RTT. Third, the default gateway is the router for non-local traffic; it may also forward DNS at home, but that is a separate job and the real DNS server is in `/etc/resolv.conf`. Fourth, 127.0.0.1 is loopback and only reaches the same machine; other machines must use the server's real address from `ip -br addr`. I would verify with `ip route`, `cat /etc/resolv.conf`, and a quick `iperf3` test for throughput.

**Follow-ups:**
- How would you show the assistant it is wrong about latency? : Ping a far host on a fast link and a near host on a slow link; RTT follows distance and hop count, not link speed.
- Where does a Linux box get its DNS server from? : /etc/resolv.conf (often managed by systemd-resolved or DHCP).

### Q: Define client and server. Can one machine be both?
**Mode:** no-ai

A server is a program that waits for requests, usually listening on a known port such as 443 for HTTPS. A client is a program that starts the conversation, such as a browser, `curl`, or a mobile app. The roles belong to programs, not to hardware, so one machine can be both: an API server is a server to users and at the same moment a client to its database and to other services. In interviews at service companies this is often asked as a crisp definition; the strong answer adds that the client initiates the connection and the server listens.

**Follow-ups:**
- Which side picks a random source port? : The client; the server listens on a fixed, well-known port.
- Name a peer-to-peer case. : BitTorrent, where each peer is both client and server.
