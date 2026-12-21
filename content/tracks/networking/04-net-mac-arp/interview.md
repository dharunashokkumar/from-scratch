# Interview questions: MAC addresses, Ethernet and ARP

### Q: Explain how ARP works, step by step.
**Mode:** no-ai

ARP maps an IPv4 address to a MAC address on the local link. Say my laptop, 192.168.1.20, needs to send to 192.168.1.1. It first checks its neighbour cache (`ip neigh`). If there is no entry, it broadcasts an ARP request to ff:ff:ff:ff:ff:ff: "who has 192.168.1.1? tell 192.168.1.20", with its own MAC as the sender. The switch floods the broadcast to every port in the VLAN. Every host looks at it; only the owner of 192.168.1.1 answers, with a unicast reply: "192.168.1.1 is at 02:00:00:00:00:01". The owner also caches the asker's mapping from the request. The laptop stores the answer, then sends the real frame to that MAC. Entries age (REACHABLE, then STALE, then re-verified). ARP never crosses a router; it is EtherType 0x0806 at the link layer. I can watch it with `tcpdump -eni eth0 arp`.

**Follow-ups:**
- What if nobody answers? : The entry goes INCOMPLETE then FAILED, and the sender reports `Destination Host Unreachable`.
- Is ARP L2 or L3? : It is carried directly in Ethernet frames, so it is usually called L2 (some say "L2.5" because it serves L3).

### Q: I ping a server on the internet from my laptop. Whose MAC address is in the Ethernet frame my laptop sends, and why?
**Mode:** no-ai

The router's, my default gateway's. The laptop checks whether the destination is in its own subnet using its address and mask. It is not, so the routing table says send it to the gateway. The laptop ARPs for the gateway's IP, then builds a frame with destination MAC = gateway, while the IP header inside still has the server's address as the destination. The router strips the frame, routes on the IP header, and builds a new frame with new MACs for the next link. So MACs are hop-by-hop and IPs are end-to-end. If the laptop has no route at all for the destination, it does not ARP for anything; `ping` fails immediately with "Network is unreachable".

**Follow-ups:**
- How do you confirm which MAC the gateway has? : `ip route` for the gateway IP, then `ip neigh show <gateway-ip>`.
- What does `ip route get 203.0.113.10` print? : The chosen next hop, e.g. `via 192.168.1.1 dev wlan0 src 192.168.1.20`.

### Q: What is a gratuitous ARP, and where does it show up in production?
**Mode:** no-ai

A gratuitous ARP is a host announcing its own IP-to-MAC mapping without being asked, broadcast to the LAN, with sender and target IP set to the same address. In production it matters for virtual IP failover: keepalived (VRRP), Pacemaker or a database HA tool moves a VIP to the standby node, and the new owner sends gratuitous ARP so the switch updates its MAC table and hosts update their ARP caches immediately. Without it, clients keep sending to the dead node's MAC until their entries expire. Hosts also send ARP probes and announcements on link-up to detect duplicate addresses. One cloud caveat: AWS VPCs do not support broadcast, so this failover method does not work there; you reassign a secondary private IP or Elastic IP through the API, which keepalived can do with a notify script.

**Follow-ups:**
- How would you check that a failover sent it? : `tcpdump -eni eth0 arp` on a neighbour during failover and look for an unsolicited announcement for the VIP.
- How do you see which MAC a client currently uses for the VIP? : `ip neigh show 10.0.0.100` on the client.

### Q: Users on one VLAN say the network "drops every few minutes"; when it happens, `ip neigh` on a host shows the gateway's MAC changing. What do you suspect and what do you do?
**Mode:** no-ai

A gateway IP whose MAC keeps changing is a classic sign of either a duplicate IP (another device configured with the gateway's address) or ARP spoofing, where a host answers ARP for the gateway to intercept traffic. I would capture ARP with `tcpdump -eni eth0 arp` and look for two different MACs claiming the gateway IP; the OUI in the bad MAC often tells me the vendor of the culprit. Then I find its switch port from the switch's MAC table, and shut that port or fix the device. Longer term: Dynamic ARP Inspection with DHCP snooping on the switches, port security, and encrypted protocols so a man-in-the-middle sees nothing useful. A short-term workaround is a static neighbour entry for the gateway on critical hosts (`ip neigh replace ... nud permanent`).

**Follow-ups:**
- Why is ARP so easy to spoof? : It has no authentication; hosts accept replies they did not ask for.
- Does HTTPS protect you? : It protects content and detects impersonation via certificates, but traffic can still be dropped or redirected.

### Q: An AI assistant wrote this runbook step for a keepalived failover test. Review it.
**Mode:** ai-pair

```
# After failover, confirm clients moved to the new node:
# 1. The ARP reply for the VIP is broadcast, so every client updates.
# 2. On a client run:  ip neigh show 10.0.0.100
#    It should now show the new node's IP address 10.0.0.12.
# 3. If not, clear the client's DNS cache; the VIP is resolved by DNS.
# 4. In AWS this works the same, keepalived sends gratuitous ARP.
```

Step 1 is wrong in its reasoning: normal ARP replies are unicast. What updates every client after a failover is the gratuitous ARP the new master broadcasts. Step 2 is wrong about what to expect: the neighbour table maps an IP to a MAC, so the entry for 10.0.0.100 should now show the new node's MAC address (lladdr), not its IP. Step 3 mixes layers: the VIP is an IP address, DNS is not involved; if the entry is stale, flush it with `ip neigh flush 10.0.0.100` and check why the gratuitous ARP was not received. Step 4 is wrong: AWS VPCs do not support broadcast, so gratuitous ARP does not move a VIP there; use an API call to move a secondary IP or Elastic IP. To verify on-prem, I would run `tcpdump -eni eth0 arp` on a client during the failover and compare `ip neigh show 10.0.0.100` before and after against `ip link` on each node.

**Follow-ups:**
- How do you get the node's MAC? : `ip -br link show eth0` on the node.
- What else must the new node do besides ARP? : Actually have the VIP configured on its interface and services listening on it.
