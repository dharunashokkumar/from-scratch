# Interview questions: Network layers (OSI and TCP/IP)

### Q: Name the OSI layers and map them to the TCP/IP model.
**Mode:** no-ai

From the bottom: 1 Physical, 2 Data link, 3 Network, 4 Transport, 5 Session, 6 Presentation, 7 Application. TCP/IP has four: Link (OSI 1 and 2: Ethernet, Wi-Fi, ARP), Internet (OSI 3: IP, ICMP), Transport (OSI 4: TCP, UDP), and Application (OSI 5 to 7: HTTP, DNS, SSH, TLS). The honest part: the internet runs TCP/IP; OSI is a reference model, and its session and presentation layers do not exist as separate pieces in Linux. We still use OSI numbers in daily talk, which is why "L4 load balancer" and "L7 proxy" mean something. Some books use a five-layer TCP/IP model with Physical split out; either is fine if you say which.

**Follow-ups:**
- Where does TLS sit? : On top of TCP, below HTTP; in TCP/IP it is part of the application layer, often loosely called L6 or "between L4 and L7".
- Where does ARP sit? : Link layer; it resolves L3 addresses to L2 addresses and never leaves the local network.
- Where does ICMP sit? : Internet layer, carried directly in IP (protocol 1).

### Q: Walk me through encapsulation when a browser sends an HTTP request.
**Mode:** no-ai

The browser produces the HTTP request: method, path, headers. TCP takes it and adds a header with source port (random, say 51514) and destination port 80 or 443, sequence numbers and flags; that is a segment. IP adds a header with source IP 192.168.1.20, destination IP of the server, TTL and protocol number 6; that is a packet. Ethernet or Wi-Fi adds a header with the source MAC (laptop) and destination MAC (the next hop, the router), plus a type field 0x0800 and a trailing checksum; that is a frame. Then the NIC sends bits. Each router strips the frame, routes on the IP header, decrements TTL, and builds a new frame for the next link. The server unwraps in reverse and hands the data to the process listening on that port. I can see all of it with `tcpdump -e` or `tshark -V`.

**Follow-ups:**
- What changes at each hop? : The L2 frame (new MACs), the TTL and IP checksum; NAT may also rewrite addresses and ports.
- Why is the destination MAC not the server's? : MAC addresses only matter on one link; the laptop only needs to reach the router.

### Q: What is the difference between an L4 and an L7 load balancer? When would you pick each?
**Mode:** no-ai

An L4 balancer works on IP and port. It forwards TCP or UDP connections to a backend without reading the payload, so it is fast, cheap, preserves end-to-end TLS if you want, and works for any protocol: Postgres, Redis, gRPC, game traffic. Examples: AWS NLB, Linux IPVS, HAProxy in TCP mode. An L7 balancer understands the application protocol, usually HTTP. It can route by host or path, rewrite headers, do retries, sticky sessions by cookie, and terminate TLS; examples are nginx, Envoy, AWS ALB. The cost is more CPU, more latency, and it must decrypt to see the request. I pick L7 for web traffic that needs path routing or header logic, and L4 for non-HTTP protocols, very high throughput, or when the backend must terminate TLS itself.

**Follow-ups:**
- Can an L4 balancer do path-based routing? : No, it never reads the HTTP request.
- Does the backend see the client IP behind an L7 proxy? : Not as the source IP; it reads it from a header like X-Forwarded-For or via the PROXY protocol.

### Q: Which device works at which layer: hub, switch, router, firewall?
**Mode:** no-ai

A hub is layer 1: it repeats bits out of every port and has no idea about addresses. A switch is layer 2: it learns which MAC address lives behind which port and forwards frames only there. A router is layer 3: it forwards packets between networks based on the destination IP and its routing table. A classic stateful firewall such as iptables or a cloud security group works at layers 3 and 4: IPs, ports, protocol and connection state. A web application firewall works at layer 7 and inspects HTTP content. Many modern boxes mix layers, for example an L3 switch that also routes. This is a common crisp-definition question in service-company technical rounds; the strong answer names what each one looks at.

**Follow-ups:**
- What does a switch do with a frame for an unknown MAC? : Floods it to all ports in the VLAN except the one it came from.
- Does a router forward broadcasts? : No; a router is the edge of a broadcast domain.

### Q: An AI assistant explained a packet capture to a teammate. Review it.
**Mode:** ai-pair

```
Line: 02:42:ac:11:00:02 > 02:42:ac:11:00:01, ethertype IPv4 (0x0800):
      172.17.0.2.51514 > 203.0.113.10.443: Flags [S]

Assistant: The destination MAC 02:42:ac:11:00:01 belongs to the web
server 203.0.113.10. The port 443 is in the IP header, which is layer 4.
Flags [S] is an HTTP request starting. This is a frame at layer 3.
```

Four corrections. The destination MAC belongs to the next hop on the local link, here almost certainly the Docker bridge gateway (172.17.0.1), not the remote server, which is many hops away. Port 443 lives in the TCP header, which is layer 4; the IP header is layer 3 and has no ports. Flags [S] is a TCP SYN, the first step of the TCP handshake; no HTTP has been sent yet, and on 443 it would be TLS before any HTTP anyway. Finally, the unit with MAC addresses is a frame, which is layer 2; the packet inside it is layer 3. To verify I would run `ip neigh` to see which IP owns that MAC, `ip route` to confirm the gateway, and `tshark -r cap.pcap -V` to see each header labelled.

**Follow-ups:**
- How would you prove the MAC is the gateway's? : `ip neigh show` lists IP-to-MAC mappings; the gateway IP will show that lladdr.
- What would the first packet with HTTP look like on port 80? : A TCP segment with the PSH flag and payload starting `GET /`, after the three-way handshake.
