# Interview questions: Network incident drill

### Q: Users in one office say they cannot reach the internal API, everyone else is fine. Walk me through how you troubleshoot it.
**Mode:** no-ai

First I scope: only that office, all users there, all endpoints, since when, and what changed (office network work, DNS, firewall, deploy). I reproduce from a machine in that office. Then outside-in. Name: `dig api.example.internal` and `getent hosts` from the office; the office may use a different resolver or a split-horizon view with a stale record. Path: `ip route get <ip>`, `traceroute` or `mtr` to see where packets stop; maybe a VPN or route for that office's subnet is missing. Port: `nc -vz -w 3 <ip> 8080`; a timeout means a filter, so I check whether the server's firewall or security group allows that office's CIDR, and run `tcpdump` on the server to see if SYNs arrive. If they arrive and get answered, the return route to the office subnet may be missing. I mitigate where I can (for example temporarily route via VPN) and change one thing at a time.

**Follow-ups:**
- Why does "only one office" matter? : It points at something that differs per source network: resolver, route, source-based firewall rule or NAT, not at the app itself.
- SYNs arrive, SYN-ACKs leave, client still times out. Now what? : Asymmetric or missing return path, or a stateful firewall on the way back dropping it; trace the reverse direction.

### Q: curl to a service hangs and times out. Another time it fails instantly with "connection refused". How does that change your next step?
**Mode:** no-ai

A timeout means my packets get no answer, so something on the path drops them: a firewall DROP, a security group or NACL, a wrong route or gateway, or the host is down. I check reachability (`ping`, `ip neigh`), then filters, with `tcpdump` on both ends to see where the SYN disappears and firewall counters to see which rule matches. "Connection refused" is instant: the host received my SYN and answered with a reset, so the network is fine and I go straight to the server: `ss -ltnp` to see whether the process is running and which address and port it is bound to, then the app logs. A REJECT rule can also cause a refusal, so I glance at the firewall too.

**Follow-ups:**
- What curl exit codes? : 28 timed out, 7 couldn't connect, 6 couldn't resolve host, 60 certificate problem.
- What is the quickest port test without curl? : `nc -vz -w 3 host port`, or `timeout 3 bash -c '</dev/tcp/host/port'`.

### Q: Incident scenario: error rate on the payments API went from 0.1% to 25% ten minutes ago. You are incident commander. What do you do in the first 15 minutes?
**Mode:** no-ai

Confirm it is real (dashboards, a manual request) and declare the incident with a severity, open a channel and assign roles: I coordinate, someone investigates, someone communicates. Scope the impact: which endpoints, regions, customers, and what changed around ten minutes ago (deploys, config, feature flags, dependency status pages, certificate expiry). If there is a recent change, roll it back or turn the flag off immediately, even before I am sure it is the cause, because that is the fastest mitigation and is reversible. If not, shift traffic away from a bad region or instance. Post status updates on a fixed cadence. Only once error rates recover do we dig into root cause, keeping logs and graphs as evidence, and then schedule a blameless postmortem.

**Follow-ups:**
- Why roll back before proving the cause? : Users are failing now; a rollback is cheap to undo, and you can redeploy after diagnosis.
- What makes a postmortem blameless? : It explains which system and process gaps allowed the failure instead of naming a person to blame, so people share details honestly.

### Q: An AI assistant is helping you during an incident. Review its suggestions.
**Mode:** ai-pair

```
Diagnosis: clients get "Connection timed out" to 10.0.0.5:8080, so the app is not running.
Fix:
  ssh server
  sudo iptables -F                # clear any bad rules
  sudo systemctl restart api
  curl http://localhost:8080/health   # if this prints ok, the incident is resolved
```

The diagnosis is wrong: a timeout means packets are being dropped; a stopped app would give an instant "connection refused". `iptables -F` is dangerous: it removes every rule but keeps the policy, so with a default-DROP policy it cuts all access including my SSH, and with ACCEPT it opens the server to everything. Restarting the app destroys evidence and does not address a filter. And `curl localhost` from the server proves nothing about clients, because it bypasses DNS, routing and the INPUT rules that apply to external traffic. I would instead look at `iptables -L INPUT -v -n --line-numbers` while a client retries, run `tcpdump -ni any port 8080` on the server, fix the one rule that drops the client's CIDR, and verify with the same curl from the client network.

**Follow-ups:**
- What is the safe way to change the firewall here? : Insert a specific ACCEPT for the client CIDR above the policy, with a timed rollback such as iptables-apply.
- How do you prove the fix? : The user's own request from the user's network succeeds, and the rule's counter goes up.

### Q: The site shows a certificate warning for all users this morning. What do you check and how do you prevent it?
**Mode:** no-ai

I check what the server presents: `openssl s_client -connect www.example.com:443 -servername www.example.com </dev/null | openssl x509 -noout -subject -issuer -dates -ext subjectAltName`. Most likely notAfter is in the past (expired), or the name is not in the SAN, or an intermediate is missing (s_client shows a verify error). If it expired, I mitigate by deploying the renewed certificate (or renewing it now) and reloading the TLS terminator, at every place TLS terminates: CDN, load balancer, ingress. Prevention: automated renewal (ACME, for example certbot or cert-manager), a monitor that checks the served certificate's expiry from outside and alerts well ahead, for example 14 days, and an inventory of all certificates.

**Follow-ups:**
- Why check from outside and not the file on disk? : The file may be renewed but the server not reloaded, or a different terminator serves traffic.
- What does `-servername` change? : It sets SNI; without it, a multi-site server may present a default certificate.

### Q: Campus round: Name the commands you would use to check DNS, connectivity, open ports and listening services on Linux.
**Mode:** no-ai

DNS: `dig name` (or `nslookup`), and `getent hosts name` to see what the system resolver returns including /etc/hosts. Connectivity: `ping host` for ICMP reachability, `traceroute` or `mtr` for the path, `ip route` and `ip route get IP` for the route used, `ip neigh` for ARP. Open ports on a remote host: `nc -vz host port` or `curl -v`. Listening services locally: `ss -ltnp` for TCP (and `ss -lunp` for UDP); older systems use `netstat -tulnp`. Packets: `tcpdump -ni eth0 port 80`. Firewall: `iptables -L -v -n` or `nft list ruleset`.

**Follow-ups:**
- What does the `-l` in `ss -ltnp` mean? : Show listening sockets only; `-t` TCP, `-n` numeric, `-p` owning process.
- Why can ping fail while the website works? : ICMP may be blocked by a firewall while TCP 443 is allowed.
