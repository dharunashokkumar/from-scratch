# Interview questions: NAT, masquerade and port forwarding

### Q: What is NAT, and what is the difference between SNAT and DNAT?
**Mode:** no-ai

NAT is network address translation: a box rewrites IP addresses, and usually ports,
in packets as they pass, and remembers the mapping so replies can be rewritten back.
SNAT changes the source; it lets many private hosts share one public IP for outbound
traffic. On Linux it lives in the nat table's POSTROUTING chain, after routing, so it
can match the outgoing interface; MASQUERADE is SNAT that uses the interface's
current address. DNAT changes the destination; it is port forwarding and load
balancer style redirection, done in PREROUTING so the kernel routes to the new
destination. Both rely on conntrack: only the first packet hits the rules, the rest
follow the stored entry. I would inspect with `iptables -t nat -S` and
`conntrack -L` or `/proc/net/nf_conntrack`.

**Follow-ups:**
- What is PAT or NAPT? : Translating ports too, so many hosts share one IP; each flow gets a unique public ip:port.
- Does DNAT change the source address? : No; the inside server sees the real client and must reply through the same NAT box.

### Q: A private EC2 instance cannot reach the internet to run apt update. Walk me through it.
**Mode:** no-ai

First the route table of its subnet: is there a 0.0.0.0/0 route to a NAT gateway?
A private subnet has no route to the internet gateway, by design. Then the NAT
gateway itself: it must sit in a public subnet whose own route table sends 0.0.0.0/0
to the internet gateway, and it must have an Elastic IP. Then filtering: security
group egress and network ACLs, remembering NACLs are stateless so return traffic on
ephemeral ports must be allowed. Then DNS: `dig deb.debian.org` or the Ubuntu mirror
from the instance, since "cannot reach" is often name resolution. On the box,
`ip route` and `curl -v https://example.com` to see where it stops. If it times out,
it is routing or filtering; if it fails instantly with a name error, it is DNS.

**Follow-ups:**
- Why not just put the instance in the public subnet? : It would then need a public IP and would be reachable inbound; NAT gives outbound only.
- What breaks with long idle connections through a NAT gateway? : The idle timeout drops the mapping; use TCP keepalives.

### Q: Why can't you SSH into your home machine from outside, and what are the ways around it?
**Mode:** no-ai

My home router does NAT. Inbound connections that do not match an existing
mapping or a port-forward rule have nowhere to go. Options: a port forward on the
router (DNAT public port to my machine's port 22), which only works if the router has
a real public IP; many ISPs use CGNAT in 100.64.0.0/10, and then it cannot work. The
robust way is to connect outward: `ssh -R` to a public server I control, a mesh VPN
like WireGuard or Tailscale, or Cloudflare Tunnel, where an agent on my machine opens
an outbound connection to Cloudflare and requests come back over it. These also avoid
exposing port 22 to internet scanners. I would check the router's WAN IP first: if it
does not match the public IP that a what-is-my-IP website shows, or it is in 100.64.0.0/10, I am behind CGNAT.

**Follow-ups:**
- What is CGNAT and why do ISPs use it? : NAT run by the ISP across many customers, because they do not have enough IPv4 addresses.
- Does IPv6 remove the problem? : It removes NAT, but a firewall on the router still usually blocks inbound by default.

### Q: An AI assistant wrote this to let hosts on 192.168.1.0/24 reach the internet through a Linux box with eth0 = LAN and eth1 = WAN. It does not work. Review it.
**Mode:** ai-pair

```bash
iptables -t nat -A PREROUTING -i eth0 -j MASQUERADE
iptables -A FORWARD -i eth0 -o eth1 -j ACCEPT
```

MASQUERADE is only valid in POSTROUTING, and it should match the outgoing WAN
interface, so the kernel rejects the first line ("Invalid argument"); it should be
`iptables -t nat -A POSTROUTING -o eth1 -s 192.168.1.0/24 -j MASQUERADE`. The FORWARD
rule allows only the outbound direction; if the FORWARD policy is DROP, replies are
dropped, so I add
`iptables -A FORWARD -i eth1 -o eth0 -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT`.
And nothing turns on `net.ipv4.ip_forward=1`, which must also be persisted in
`/etc/sysctl.d/`. To verify: from a LAN host, `curl -v https://example.com`; on the
box, `iptables -t nat -L POSTROUTING -v -n` shows the packet counter rising, conntrack
shows entries with the public reply address, and `tcpdump -ni eth1` shows the
translated source.

**Follow-ups:**
- When would you pick SNAT --to-source over MASQUERADE? : A static public IP; it avoids looking up the interface address for each new connection.
- How do you persist iptables rules? : iptables-save into a file loaded at boot (iptables-persistent / netfilter-persistent), or nftables config.

### Q: What is conntrack, and how can it cause an outage?
**Mode:** no-ai

Conntrack is the Linux kernel's connection tracking. It records each flow (protocol,
addresses, ports, state, timeout) and the reply tuple it expects. NAT and stateful
firewall rules like ESTABLISHED,RELATED depend on it. Each entry lives until its
timeout: short for UDP, very long for established TCP by default. The table has a
maximum, `net.netfilter.nf_conntrack_max`. On a busy NAT gateway or a Kubernetes
node, where kube-proxy in iptables mode uses DNAT for Services, a spike of short
connections can fill it; then dmesg shows `nf_conntrack: table full, dropping packet`
and new connections time out while old ones work. Fix: raise the max and the hash
size, shorten timeouts that are too generous, reuse connections, and watch the count
via `/proc/sys/net/netfilter/nf_conntrack_count` against the max.

**Follow-ups:**
- Why do old connections keep working when the table is full? : Their entries already exist; only new flows need a slot.
- How do you list entries? : `conntrack -L` (conntrack-tools) or `cat /proc/net/nf_conntrack`.
