# Interview questions: Routing and the default gateway

### Q: What is a default gateway, and what happens when a host sends a packet to an address outside its own subnet?
**Mode:** no-ai

The default gateway is the router a host uses for any destination it has no more
specific route for. It is the `default via` row, also written 0.0.0.0/0. When my
laptop at 192.168.1.20/24 sends to 198.51.100.10, it checks its routing table, sees
the address is not in the connected 192.168.1.0/24, and falls through to the
default route via 192.168.1.1. It then ARPs for the gateway's MAC, not the
destination's, and sends the frame to the router. The IP header still says
198.51.100.10. The router repeats the same lookup with its own table. I would check
it with `ip route` and `ip route get 198.51.100.10`, which prints the chosen next
hop, interface and source address.

**Follow-ups:**
- Why must the gateway be in a connected subnet? : The host reaches the next hop with ARP, which only works on the local link.
- What if a host has no default route? : Off-subnet sends fail with "Network is unreachable".
- What does a router change in the packet at each hop? : TTL (and the checksum), plus a new layer 2 header; the IP addresses stay the same (unless NAT is involved).

### Q: Explain longest prefix match with an example.
**Mode:** no-ai

When several routes match a destination, the router uses the most specific one,
the one with the longest prefix. Say the table has 0.0.0.0/0 via A, 10.0.0.0/8 via
B and 10.1.2.0/24 via C. For 10.1.2.9 all three match and the /24 wins, so it goes
to C. For 10.5.5.5 only /8 and /0 match, so it goes to B. For 8.8.8.8 only the
default matches. The order in the table is irrelevant. This is also how you steer
part of a range differently, for example sending one /24 over a VPN while the rest
of 10/8 goes to the data center. Ties at the same length are broken by metric.

**Follow-ups:**
- How do you see which route the kernel picks? : `ip route get <ip>`.
- Is a /32 route valid? : Yes, a host route; it beats everything else for that one address.

### Q: How does traceroute work, and how do you read a line of `* * *`?
**Mode:** no-ai

traceroute sends probes with increasing TTL. Each router decrements TTL; the router
that brings it to 0 drops the probe and returns ICMP Time Exceeded, so I learn hop 1,
then hop 2, and so on. Linux traceroute uses UDP probes to high ports by default, so
the destination replies with ICMP Port Unreachable and that marks the end; Windows
tracert uses ICMP echo, and `traceroute -I` or `-T` switches probe type. `* * *` means
no reply arrived within the timeout. Often a router or firewall just does not send or
lets through ICMP, and later hops still answer, so the path works. It only means
trouble if every hop after that point is stars and the destination never answers.
I use `-n` to skip reverse DNS, and `mtr` for loss per hop over time.

**Follow-ups:**
- Why might traceroute show a different path each run? : Load balancing across equal-cost paths, often per flow.
- Why does the TTL exist at all? : To kill packets caught in a routing loop.

### Q: Users in the 10.0.2.0/24 office cannot reach the app at 10.0.1.50, but the app server itself can ping the office router. Walk me through it.
**Mode:** no-ai

I go hop by hop, both directions. From an office machine: `ip route get 10.0.1.50`
to check the gateway, then ping the gateway, then `traceroute -n 10.0.1.50` to see
where it stops. On the router between them: is forwarding on
(`sysctl net.ipv4.ip_forward`) and does it have routes to both subnets? Then the
return path, which people forget: on the app server, `ip route get 10.0.2.15`. If the
server's default gateway is a different router that does not know 10.0.2.0/24, the
request arrives but replies go elsewhere. That is also where asymmetric routing breaks
stateful firewalls. I would run `tcpdump -n icmp` on the app server: requests arriving
with no replies leaving, or replies leaving on the wrong interface, settle it fast.
Last, firewalls on the router or a security group.

**Follow-ups:**
- The request reaches the server but the reply takes a different router. Why can that break? : A stateful firewall or NAT on one path never sees the other half of the connection and drops it.
- What does ping to the router's far interface prove? : Little; Linux answers for any of its own addresses even with forwarding off.

### Q: An AI assistant wrote this script to let hosts on 10.0.1.0/24 reach 10.0.2.0/24 through a Linux router with interfaces eth0 (10.0.1.1) and eth1 (10.0.2.1). Review it.
**Mode:** ai-pair

```bash
# on the router
ip route add 10.0.2.0/24 via 10.0.2.1 dev eth1
ip route add 10.0.1.0/24 via 10.0.1.1 dev eth0
# on hosts in 10.0.1.0/24
ip route add default via 10.0.2.1
```

Three problems. First, the router lines are unnecessary and wrong: both subnets are
already connected routes, added by the kernel when the addresses were configured, and
using the router's own address as the `via` next hop makes no sense. Second, the hosts
point their default gateway at 10.0.2.1, which is not on their subnet, so the command
is rejected with "Error: Nexthop has invalid gateway."; it must be 10.0.1.1, the router's leg in
their own LAN. Third, nothing enables forwarding, so I would add
`sysctl -w net.ipv4.ip_forward=1` and persist it in `/etc/sysctl.d/`. The script also
ignores the return path: hosts in 10.0.2.0/24 need 10.0.2.1 as their gateway. To
verify: `ip route get 10.0.2.2` on a host shows `via 10.0.1.1`, then ping and
`traceroute -n` show the router as hop 1.

**Follow-ups:**
- How would you make the sysctl survive a reboot? : A file in /etc/sysctl.d/ with `net.ipv4.ip_forward = 1`, then `sysctl --system`.
- How do you make the static routes survive a reboot? : The distro's network config (netplan, NetworkManager, systemd-networkd), not ad-hoc `ip` commands.

### Q: What is the difference between static routing, OSPF and BGP?
**Mode:** no-ai

Static routes are typed by hand and never change on their own; good for small or
stub networks, bad when links fail. OSPF is a link-state interior protocol used inside
one organization: routers share the state of their links, each builds the same map
and runs a shortest-path calculation, so it reroutes quickly when a link dies. BGP is
the protocol between autonomous systems, such as ISPs and clouds. It is a path-vector
protocol that carries which prefixes each network can reach and the AS path, and it
is driven by policy, not just shortest path. Because neighbors largely trust what is
announced, a wrong announcement or a mass withdrawal can make a big service vanish from
the internet, which is behind several well-known outages.

**Follow-ups:**
- What is an autonomous system? : A network under one administration with its own routing policy, identified by an AS number.
- Where might a backend engineer meet BGP? : Kubernetes CNIs like Calico, MetalLB, cloud Direct Connect or VPN links.
