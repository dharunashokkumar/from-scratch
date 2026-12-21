# Interview questions: Firewalls, iptables and nftables

### Q: What is the difference between a stateless and a stateful firewall? Show me a minimal stateful rule set for a web server.
**Mode:** no-ai

A stateless firewall judges every packet on its own, so for a web server I must allow inbound 443 and also outbound packets from port 443 to the client's ephemeral ports. A stateful firewall tracks connections in a table (conntrack on Linux) and labels packets NEW, ESTABLISHED, RELATED or INVALID. Then I only allow the first packet of connections I want; replies are ESTABLISHED and pass automatically. Minimal server set:

```
iptables -A INPUT -i lo -j ACCEPT
iptables -A INPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT
iptables -A INPUT -p tcp --dport 22 -j ACCEPT
iptables -A INPUT -p tcp --dport 443 -j ACCEPT
iptables -P INPUT DROP
```

Policy last, after SSH is allowed. Trade-off: conntrack costs memory per connection; under a flood the table can fill (`nf_conntrack: table full, dropping packet` in dmesg), so very high-traffic boxes tune `nf_conntrack_max` or skip tracking for some traffic.

**Follow-ups:**
- What does RELATED cover? : New flows tied to a tracked one, such as ICMP errors about that connection or an FTP data channel with a helper.
- Why put the ESTABLISHED rule first? : Most packets are ESTABLISHED, so matching them early is cheaper and they never hit later rules.
- How do you see the conntrack table? : `conntrack -L` (conntrack tools) or `cat /proc/net/nf_conntrack` where available.

### Q: A service is unreachable. curl hangs on one port and says "connection refused" on another. What does each tell you?
**Mode:** no-ai

A hang ending in a timeout means my SYN got no answer: something silently dropped it (a firewall DROP rule, a cloud security group or NACL, a missing route, or the host is down). "Connection refused" comes back instantly: the packet reached a host and it answered with a TCP RST or ICMP port unreachable, meaning nothing listens on that port or a REJECT rule fired. So refused points me at the server (`ss -ltn` to see what listens and on which address), and timeout points me at the path and filters. To find the exact rule I watch counters while retrying: `iptables -L INPUT -v -n --line-numbers` or `nft list ruleset` with counters, and I can `tcpdump -ni eth0 port 8080` on the server to see whether the SYN arrives at all.

**Follow-ups:**
- Which curl exit codes? : 28 for timed out (with -m), 7 for couldn't connect.
- Why do some teams prefer DROP to REJECT on the internet edge? : It gives scanners less information and does not send traffic back to spoofed sources; REJECT is friendlier inside the network because clients fail fast.

### Q: Walk me through netfilter: where does a packet go from the NIC to nginx, and where would DNAT and SNAT happen?
**Mode:** no-ai

The packet enters PREROUTING, where conntrack sees it and the nat table can do DNAT (change the destination). Then the routing decision looks at the final destination: if it is an address of this host, the packet goes through INPUT (filter) to the nginx socket. If not, and forwarding is on, it goes through FORWARD and then POSTROUTING, where SNAT or MASQUERADE rewrite the source, then out. Packets nginx sends start at OUTPUT, take a routing decision, then POSTROUTING. Key point: DNAT is before routing so routing sees the new address, and SNAT is last so routing and filtering see the original source. That is why Docker's published ports go through FORWARD, not INPUT.

**Follow-ups:**
- Where would you filter traffic to containers? : The DOCKER-USER chain, which runs early in FORWARD and Docker never overwrites.
- iptables vs nftables on Ubuntu 24.04? : `iptables` is iptables-nft, so both write nftables rules into the same kernel; `nft list ruleset` shows both.

### Q: You are about to change the firewall on a remote server over SSH. How do you avoid locking yourself out?
**Mode:** no-ai

I add the allow rules for my SSH port and for ESTABLISHED,RELATED before touching the policy, and set `-P INPUT DROP` last. I save the current rules first (`iptables-save > /root/fw.bak` or `nft list ruleset > /root/fw.bak`). Then I apply with an automatic rollback: `iptables-apply -t 60 new.rules` reverts unless I confirm from a new session, or I schedule `(sleep 120; iptables-restore < /root/fw.bak) &` and kill it once I have proven I can open a fresh SSH connection. With ufw, `ufw allow 22/tcp` before `ufw enable`. I also know the out-of-band path (cloud serial console, IPMI) before I start, and I make the change persistent only after testing.

**Follow-ups:**
- Why test with a new SSH session, not the current one? : The current one is ESTABLISHED and survives rules that would block a new login.
- How do rules survive reboot? : iptables-persistent saving to /etc/iptables/rules.v4, or /etc/nftables.conf with nftables.service enabled; ufw persists its own.

### Q: An AI assistant wrote this for a Docker host. "Only SSH and HTTPS are public, Postgres is protected." Review it.
**Mode:** ai-pair

```
ufw default deny incoming
ufw allow 443/tcp
ufw enable
docker run -d -p 5432:5432 postgres:17
docker run -d -p 443:443 my-web
```

Two bugs. First, SSH is never allowed before `ufw enable`, so on a remote box the next SSH login is blocked (the current session survives only because it is established). Add `ufw allow 22/tcp` before enabling. Second, Postgres is not protected: `-p 5432:5432` publishes on all addresses, Docker DNATs in PREROUTING and the traffic goes through FORWARD, where ufw's INPUT rules never apply. Fix it with `-p 127.0.0.1:5432:5432`, or better, no published port and a Docker network shared with the web container. To verify, from another machine run `nc -vz -w 3 <server-ip> 5432` (should fail) and on the host `ss -ltn` plus `iptables -t nat -S DOCKER` to see the DNAT rules that remain.

**Follow-ups:**
- If you must filter a published port, where? : DOCKER-USER, matching the original port with `-m conntrack --ctorigdstport 5432`.
- Does `ufw status` show the problem? : No, it only shows ufw's own rules, which is why this bug is common.

### Q: Security group vs network ACL in AWS. When would you use a NACL?
**Mode:** no-ai

A security group attaches to a network interface, is stateful (replies are allowed automatically), has only allow rules, and all rules are evaluated together. A network ACL attaches to a subnet, is stateless, has allow and deny rules, and checks numbered rules lowest first, first match wins. Because a NACL is stateless, I must allow return traffic, usually outbound TCP to ephemeral ports 1024-65535; forgetting that makes connections time out. I use security groups for almost all access control, and NACLs as a coarse subnet guard rail, for example to deny a known bad CIDR quickly, since security groups cannot express deny.

**Follow-ups:**
- Default behaviour? : A new security group allows no inbound and all outbound; the VPC's default NACL allows everything, a new custom NACL denies everything until you add rules.
- Is it the same on GCP or Azure? : No, GCP firewall rules and Azure NSGs are stateful but have priorities and deny rules.
