# Interview questions: IP addresses and subnets

### Q: Given 10.1.2.77/26, tell me the network address, broadcast address, usable range and number of hosts. Talk me through how you get there.
**Mode:** no-ai

/26 means 26 network bits, so the mask is 255.255.255.192 and only the last octet is split. Block size is 256 - 192 = 64, so the subnets in that octet start at 0, 64, 128 and 192. 77 falls in the block starting at 64. Network address 10.1.2.64, broadcast is the last address of the block, 64 + 64 - 1 = 127, so 10.1.2.127. Usable hosts are 10.1.2.65 to 10.1.2.126, which is 2^6 - 2 = 62. In binary, 77 is 01001101; the top two bits (01) are network and the low six are host, and zeroing the host bits gives 01000000 = 64. I would confirm with `ipcalc 10.1.2.77/26` or Python's `ipaddress` module.

**Follow-ups:**
- Same for 172.16.45.200/20? : Third octet, block 16: network 172.16.32.0, broadcast 172.16.47.255, 4094 hosts.
- Why minus 2? : The all-zeros host part names the network and the all-ones part is broadcast.
- When is the usable count not minus 2? : /31 point-to-point links (RFC 3021) use both addresses; /32 is a single host.

### Q: Design the IP plan for a new production VPC in AWS with three availability zones, public and private subnets.
**Mode:** no-ai

First I check what is already in use: other VPCs, the office network, VPN ranges, and Kubernetes pod or service CIDRs, so nothing overlaps; overlapping ranges cannot be peered or routed cleanly. Then I take a /16 from RFC 1918 space that is free, say 10.20.0.0/16. I give private subnets more room because that is where workloads and pods live: for example three /20s (4091 usable each after AWS reserves 5), and three smaller /24s for public subnets that only hold load balancers and NAT gateways. I leave at least half the /16 unallocated for future subnets such as databases or a new AZ. I write it down in Terraform so the plan is code. I also consider adding IPv6 later, since a dual-stack VPC removes most address pressure.

**Follow-ups:**
- How many addresses does AWS reserve per subnet? : Five: network, VPC router (.1), DNS (.2), one reserved (.3), and the last address.
- Smallest and largest VPC CIDR in AWS? : /28 and /16.
- Why does EKS make subnet size matter more? : With the default VPC CNI, every pod takes a VPC IP, so small subnets run out fast.

### Q: What are the private IPv4 ranges, and what are 100.64.0.0/10 and 169.254.0.0/16?
**Mode:** no-ai

The private ranges from RFC 1918 are 10.0.0.0/8, 172.16.0.0/12 (172.16.0.0 to 172.31.255.255) and 192.168.0.0/16. They are not routed on the public internet, so hosts using them reach out through NAT. 100.64.0.0/10 is shared address space for carrier-grade NAT (RFC 6598): ISPs use it between their NAT and customers, so if a home router's WAN IP is in that range, the user is behind CGNAT and cannot accept inbound connections without help. 169.254.0.0/16 is IPv4 link-local: a host self-assigns one when DHCP fails, and clouds use 169.254.169.254 for the instance metadata service. 127.0.0.0/8 is loopback. In campus rounds you may also get asked about classes A, B and C; I would give the first-octet ranges and add that CIDR replaced classes decades ago.

**Follow-ups:**
- Is 172.32.0.1 private? : No, the /12 ends at 172.31.255.255.
- Why do Docker and a corporate VPN sometimes clash? : Both may use 172.17-172.31 ranges; overlapping routes send traffic to the wrong place.

### Q: Users in one office subnet can reach each other but not the servers in 10.0.0.0/24. A new laptop was set up by hand. Walk me through it.
**Mode:** no-ai

Reaching neighbours but nothing else smells like a gateway or mask problem on that laptop. I run `ip -br addr` to see its address and prefix, and `ip route` to see the default route. Typical faults: the default gateway is missing or wrong; the prefix is wrong, for example /16 instead of /24, so the laptop thinks 10.0.0.x or other ranges are local and tries to reach them directly, never sending to the router; or the gateway address is outside the laptop's own subnet, so the kernel refuses the route. `ip route get 10.0.0.5` shows exactly which path the kernel picks. If the route is right, I ping the gateway, then a server, and check whether the server side has a route back to the office subnet.

**Follow-ups:**
- What does `ip route get` show for a destination in the same subnet? : `dev <iface> src <ip>` with no `via`, because it is directly connected.
- What creates the connected route? : The kernel adds it automatically when you assign an address with a prefix and the link is up.

### Q: An AI assistant generated this Terraform-like plan for a VPC. Review it.
**Mode:** ai-pair

```
vpc_cidr = "10.0.0.0/16"
subnets = {
  public_a  = "10.0.0.0/24"     # 256 usable hosts
  public_b  = "10.0.1.0/24"
  private_a = "10.0.2.0/23"
  private_b = "10.0.3.0/23"
  db_a      = "172.20.10.0/24"  # public range, fine for databases
}
```

Three problems. First, the comment: a /24 has 256 addresses, 254 usable classically and 251 in AWS, not 256. Second, private_a and private_b overlap: 10.0.2.0/23 covers 10.0.2.0 to 10.0.3.255, so 10.0.3.0/23 is not even a valid network base (a /23 must start on an even third octet) and would collide with private_a; the cloud API rejects it. I would use 10.0.2.0/23 and 10.0.4.0/23. Third, db_a is outside the VPC's 10.0.0.0/16 block, so it cannot be a subnet of this VPC, and 172.20.x.x is private (inside 172.16.0.0/12), not public. I would move it to 10.0.10.0/24. To verify I would run each CIDR through `python3 -c "import ipaddress"` checks for `overlaps()` and `subnet_of()`, and run `terraform plan`.

**Follow-ups:**
- How do you check overlap quickly in Python? : `ipaddress.ip_network('10.0.2.0/23').overlaps(ipaddress.ip_network('10.0.3.0/24'))` returns True.
- Valid bases for a /23? : The third octet must be a multiple of 2: 10.0.0.0, 10.0.2.0, 10.0.4.0 and so on.

### Q: Give me the IPv6 basics a backend engineer needs.
**Mode:** no-ai

An IPv6 address is 128 bits, written as eight groups of four hex digits; leading zeros drop and one run of zero groups becomes `::`, so 2001:db8:0:0:0:0:0:1 is 2001:db8::1. `::1` is loopback, `fe80::/10` is link-local and every interface has one, and a normal LAN subnet is a /64, which SLAAC needs. There is no broadcast; neighbour discovery uses multicast. The address space is big enough that every host can have a global address, so NAT is not needed, but that means the firewall, not NAT, is what blocks inbound traffic. Practical gotchas: servers must listen on `::` or `[::]:443` as well as 0.0.0.0, URLs need brackets around literal addresses, and `ss -ltn` shows both families.

**Follow-ups:**
- What is 2001:db8::/32? : The documentation range, like 192.0.2.0/24 for IPv4.
- How many /64s in a /56? : 2^8 = 256.
