---
id: net-incident-drill
title: Network incident drill
track: networking
level: 3
minutes: 90
prerequisites: [net-url-journey]
skills: [network-troubleshooting, incident-response, postmortem, dig, ip-route, ss, nc, curl, tcpdump, iptables, openssl]
interview_modes: [no-ai, ai-pair]
---

## Why it matters

"The site is down" is the message that wakes an on-call engineer at 3 a.m. SRE and DevOps loops now include a live troubleshooting round and an incident scenario round where you get a broken system and a timer, and you are scored on method: scope first, mitigate fast, then find the root cause layer by layer, then explain it in a postmortem. This lesson turns everything in the track into that method and lets you practise it on a real broken network.

## Picture

![diagram](diagram.d2)

Read it top to bottom. Each rung asks one yes/no question with one or two commands. The first rung that says no is where you dig. The side boxes show what each failure usually means.

## 💡 Understand it simply

🏠 **Real-life picture.** You run the night desk of a courier company. A big customer calls: "None of our parcels reached the API office today." First you find out who is affected and since when, and you send urgent parcels by another route so the customer is not stuck (that is mitigation). Then you follow one parcel's path from the start: is the address label right? Did the van go to the right depot? Did the colony watchman let the van in? Was someone at the right door to receive it? You fix each problem you find, one at a time, and test again. In the morning you write a report on what happened and what will change, without blaming the driver.

- alert or ticket = the customer's complaint call
- on-call engineer = you at the night desk
- scope = asking "all customers or one area? since when? what changed today?"
- mitigation = sending parcels another way now (rollback, failover), before you know the cause
- DNS record = the address label on the parcel
- default gateway = the local depot every van must go to first
- ARP INCOMPLETE = the van driving to a depot that does not exist; nobody ever answers
- firewall = the colony watchman with a list of vans allowed in
- timeout = the van waits at the gate and nobody answers
- connection refused = the van reached the door and someone said "no"
- app bound to 127.0.0.1 = the receiver only opens an inner room door, never the main door
- postmortem = the morning report; blameless = it explains what the process allowed, not who to punish
- action item = a new step on the checklist so this cannot happen silently again

What each symptom means:

```
what you see                         plain meaning                           rung
------------                         -------------                           ----
NXDOMAIN, or dig shows a wrong IP    wrong or missing address label          1 name
"Network is unreachable"             no road at all (no route)               2 path
"Destination Host Unreachable"       the next hop never answers ARP          2 path
  + ip neigh INCOMPLETE
timeout (curl exit 28)               someone silently stops the packet       3 port (firewall, SG, NACL)
"Connection refused" (curl exit 7)   reached the host, nobody takes it       4 listener (or a REJECT rule)
certificate error                    the receiver's ID card is bad           5 TLS
HTTP 5xx or very slow                receiver is there but cannot serve      6 app
```

🎬 **What the system does, step by step**

The on-call timeline for this lesson's lab. Office laptop 192.168.1.20 (`client`), office gateway and DNS 192.168.1.1 (`router`), API host 10.0.0.5 (`server`). All outputs are real lab output, trimmed.

```
time   command / event                               what it showed -> state after it
----   ---------------                               --------------------------------
09:40  alert: synthetic check "api from office"      INC-2041 opened (SEV2); you are on call
09:42  scope: dashboards, ask the reporter           office 192.168.1.0/24 fails; 10.0.0.0/24 fine;
                                                     started after the 09:00 maintenance window
09:43  mitigate? the window made several changes,    no single rollback; diagnose, but fast
       no one-step rollback exists
09:44  client$ curl -v -m 3 http://api.lab:8080/health
                                                     "Trying 10.0.0.50:8080..." then "Connection timed
                                                     out after 3003 milliseconds" (exit 28)
                                                     clue: the inventory says the API host is 10.0.0.5
09:45  client$ dig api.lab                           ANSWER: api.lab. 0 IN A 10.0.0.50, SERVER 192.168.1.1
       grep api.lab /lab/dns/lab.hosts               "10.0.0.50  api.lab"   -> FAULT 1: stale record
09:47  edit record to 10.0.0.5; kill -HUP dnsmasq    dnsmasq log: "read /lab/dns/lab.hosts - 2 names"
       client$ dig +short api.lab                    10.0.0.5   rung 1 passes
09:48  client$ ping -c2 -W1 10.0.0.5                 "From 192.168.1.20 icmp_seq=1 Destination Host
                                                     Unreachable", 100% packet loss
       client$ ping -c1 192.168.1.1                  reply, ttl=64: the office LAN itself is fine
09:49  client$ ip route                              "default via 192.168.1.254 dev c-eth0"
       client$ ip neigh                              "192.168.1.1 ... REACHABLE"
                                                     "192.168.1.254 dev c-eth0 INCOMPLETE"
                                                     -> FAULT 2: gateway that does not exist
09:50  client$ ip route replace default via 192.168.1.1
       client$ ping -c1 10.0.0.5                     "64 bytes from 10.0.0.5: ttl=63" (one router crossed)
09:51  client$ curl -m 3 http://10.0.0.5:8080/health timeout again, exit 28 -> something drops packets
09:52  server$ tcpdump -ni s-eth0 tcp port 8080      "192.168.1.20.53528 > 10.0.0.5.8080: Flags [S]"
                                                     twice, same seq, no SYN-ACK -> host firewall
09:53  server$ iptables -L INPUT -v -n -x --line-numbers
                                                     "policy DROP 5 packets"; rule 5 "10.0.0.0/24 ...
                                                     tcp dpt:8080" has 0 pkts -> FAULT 3: office not allowed
09:55  server$ iptables -I INPUT 5 -p tcp -s 192.168.1.0/24 --dport 8080 -j ACCEPT
       client$ curl -m 3 http://10.0.0.5:8080/health "Failed to connect ... after 0 ms" (exit 7)
                                                     timeout became refused: packets now get through
09:56  server$ ss -ltnp                              "LISTEN 0 5 127.0.0.1:8080 ... python3"
       tail /var/log/api.log; cat api.env            "Serving HTTP on 127.0.0.1 port 8080", BIND=127.0.0.1
                                                     -> FAULT 4: listening on loopback only
09:58  set BIND=0.0.0.0; /lab/app/start-api.sh       ss: "LISTEN 0 5 0.0.0.0:8080"
09:59  client$ curl http://api.lab:8080/health       "ok", HTTP 200 in 4 ms -> service restored
10:00  server$ iptables -L INPUT -v -n -x            new office rule: 2 pkts (the refused SYN + the good one)
10:01  user's own check passes; ticket resolved      postmortem due; timeline above is its first draft
```

At 09:53, flushing the firewall (`iptables -F`) instead of inserting one rule would have made things worse: with policy DROP still set, every packet, your own SSH included, is dropped; and if you also set policy ACCEPT, the API comes back but the server is open to every network, so you trade a SEV2 for a security incident.

## Learn

### First: incident mode, not debugging mode

![incident](diagram-incident.d2)

An **incident** is an unplanned problem that hurts users now. **Severity** levels (SEV1, SEV2...) are defined by each company; SEV1 usually means most users or money are affected. The person leading the response is often called the **incident commander**: they keep the timeline, decide, and make sure status updates go out, while others run commands.

1. **Confirm and scope.** Reproduce it yourself with the same request the user makes. Then ask: who is affected (everyone, one office, one region, one customer)? What exactly fails (one URL, all of them)? Since when? **What changed** (deploy, config, DNS, firewall, certificate)? Most incidents follow a change.
2. **Mitigate first.** Restore service before you understand it fully: roll back the change, fail over to another region, shift traffic, turn off a feature flag. A rollback that works in 2 minutes beats a perfect diagnosis in 40.
3. **Communicate.** Post a short status on a fixed rhythm: what is broken, who is affected, what you are doing, when the next update comes. Silence makes other teams start their own parallel investigations.
4. **Diagnose layer by layer**, change one thing at a time, re-run the same check after each change, and write down what you did with timestamps.
5. **Verify** with the user's own check plus metrics, then write the postmortem.

### The ladder: outside-in, one question per layer

Start from the client, the way the request travels (outside-in). Each step has a quick test and a meaning.

| Layer | Question | Commands | What failure looks like |
|---|---|---|---|
| Name | Does the name resolve to the right IP? | `dig api.lab`, `getent hosts api.lab` | NXDOMAIN, SERVFAIL, an old IP. dig and getent disagree: check /etc/hosts |
| Path | Can I reach the host? | `ip route get 10.0.0.5`, `ip neigh`, `ping`, `traceroute` / `mtr` | "Network is unreachable" (no route), ARP INCOMPLETE (bad next hop), loss at one hop |
| Port | Does my SYN get an answer? | `nc -vz -w 3 10.0.0.5 8080`, `tcpdump -ni any port 8080` | timeout: something drops it (firewall, security group, NACL). refused: host reached, nothing listening or REJECT |
| Listener | Is the app bound to the address I connect to? | `ss -ltnp` on the server | listening on 127.0.0.1 only, wrong port, not running |
| TLS | Does the handshake pass? | `openssl s_client -connect host:443 -servername host`, `curl -v` | expired cert, wrong name, missing intermediate, protocol mismatch |
| App | What does the app say? | `curl -v`, app logs, `journalctl -u svc` | 5xx, slow responses, errors in logs, a dependency (DB, cache) down |

Two shortcuts save most of the time:

- **Timeout vs refused.** A timeout means packets vanish on the way (filter or path). A fast refusal means you reached a host that said no (listener). This one clue skips half the ladder.
- **tcpdump on both ends.** If the SYN leaves the client but never shows on the server, the problem is between them. If it arrives and no SYN-ACK leaves, the server's firewall or listener is the problem.

Bottom-up (start at the physical link and climb) is the other valid order. It suits "this one host lost its network". Outside-in suits "users can't reach the service". Interviewers care less which you pick than that you are systematic and say out loud what each result rules out.

### Reading each rung's output, line by line

**Rung 1, name.** `curl -v` prints the address it chose before anything else:

```
* Host api.lab:8080 was resolved.
* IPv4: 10.0.0.50
*   Trying 10.0.0.50:8080...
* Connection timed out after 3003 milliseconds
```

Compare `10.0.0.50` with what you expect. If it is wrong, the network after it does not matter yet. Then ask where it came from: `dig api.lab` asks the DNS server in `/etc/resolv.conf` (its `SERVER:` line names it), while `getent hosts api.lab` follows the same path as curl, including `/etc/hosts`. If they disagree, a hosts file line is overriding DNS. The `0` in `api.lab. 0 IN A 10.0.0.50` is the TTL in seconds: how long caches may keep the answer. After you fix a record, old answers live on in caches until that TTL runs out.

**Rung 2, path.** Three commands, read together:

```
$ ip route
default via 192.168.1.254 dev c-eth0
192.168.1.0/24 dev c-eth0 proto kernel scope link src 192.168.1.20

$ ip route get 10.0.0.5
10.0.0.5 via 192.168.1.254 dev c-eth0 src 192.168.1.20

$ ip neigh
192.168.1.1 dev c-eth0 lladdr ba:8c:ee:6b:a9:60 REACHABLE
192.168.1.254 dev c-eth0 INCOMPLETE
```

- `default via 192.168.1.254`: anything not on a local subnet goes to 192.168.1.254 (the **default gateway**).
- `192.168.1.0/24 dev c-eth0 proto kernel scope link`: the local subnet, added by the kernel when the address was set; hosts here are reached directly.
- `ip route get 10.0.0.5` shows the one route the kernel would really use for that address, and the source IP it would put on the packet.
- `ip neigh` is the ARP cache (IP to MAC). States: `REACHABLE` (confirmed recently), `STALE` (old, re-checked when next used), `DELAY`/`PROBE` (re-checking now), `INCOMPLETE` (asked, no answer yet), `FAILED` (gave up). An INCOMPLETE gateway means the next hop does not exist or is down.

`ping` adds two clues. `From 192.168.1.20 ... Destination Host Unreachable` comes from your *own* address: the local ARP for the next hop failed, so the packet never left. A reply with `ttl=63` from a host that started at 64 tells you exactly one router was crossed. And `connect: Network is unreachable` means there is no route at all.

**Rung 3, port.** A timeout from curl or `nc -vz -w 3 10.0.0.5 8080` says "dropped somewhere". Find where with tcpdump on the server:

```
192.168.1.20.53528 > 10.0.0.5.8080: Flags [S], seq 772730190, ...
192.168.1.20.53528 > 10.0.0.5.8080: Flags [S], seq 772730190, ...
```

The SYN arrives (so the path is fine), the same seq repeats (a retransmit), and no `Flags [S.]` (SYN-ACK) ever leaves. The host itself is throwing it away: its firewall. Then read the counters:

```
Chain INPUT (policy DROP 5 packets, 300 bytes)
num pkts bytes target prot opt in out source       destination
5      0     0 ACCEPT 6    --  *  *   10.0.0.0/24  0.0.0.0/0    tcp dpt:8080 /* api: internal only */
```

The 8080 rule has `0` packets while the policy counter grows on every retry, and its `source` column says why: it only accepts 10.0.0.0/24, and the office is 192.168.1.0/24. The `/* ... */` part is a comment someone attached with `-m comment`, often the best hint about intent.

**Rung 4, listener.**

```
$ ss -ltnp
State  Recv-Q Send-Q Local Address:Port Peer Address:Port Process
LISTEN 0      5          127.0.0.1:8080      0.0.0.0:*    users:(("python3",pid=47,fd=3))
```

- `-l` listening sockets, `-t` TCP, `-n` numbers instead of names, `-p` the owning process.
- `Recv-Q` on a LISTEN line: connections waiting to be accepted right now. `Send-Q`: the maximum queue (the backlog, 5 here). A Recv-Q that stays at or near the Send-Q value means the app is not accepting fast enough.
- `127.0.0.1:8080`: listening on loopback only. Only programs on the same host can connect; everyone else gets a RST, which curl shows as "Connection refused". `0.0.0.0:8080` (or `*:8080`) means all IPv4 addresses.
- `users:(("python3",pid=47,fd=3))`: which program, its process id, and its file descriptor for this socket.

**Rung 5, TLS.** `openssl s_client -connect host:443 -servername host </dev/null` prints the certificate chain and ends with a `Verify return code:` line; `0 (ok)` is good, anything else names the problem. Add `| openssl x509 -noout -dates -ext subjectAltName` to see the expiry dates and the names the certificate covers.

**Rung 6, app.** `curl -v` shows the status line (`< HTTP/1.1 502 Bad Gateway`), and the app or proxy log usually names the failing dependency.

### Worked example: four faults, four symptoms

The lab breaks four things at once, and each fix changes the symptom. That is normal in real incidents and it is why you re-run the same check after every change:

1. Wrong DNS record: curl tries 10.0.0.50 and times out. Fix the record.
2. Wrong default gateway: ping says Destination Host Unreachable. Fix the route.
3. Firewall allows only 10.0.0.0/24: curl now times out at 10.0.0.5. Insert one rule for the office.
4. App bound to 127.0.0.1: the timeout turns into an instant "refused". Fix the bind address and restart.

Notice step 3 to 4: the symptom changing from timeout to refused is *progress*. It proves the packets now reach the host.

### Read the clues you already have

- **Logs** often name the problem directly: "Serving HTTP on 127.0.0.1", "bind: address already in use", "certificate has expired".
- **Counters**: `iptables -L -v -n` shows which rule is eating packets; `ip -s link` shows interface errors and drops.
- **Recent changes**: `git log` of the config repo, the deploy history, the change calendar.

### The postmortem

A short, **blameless** write-up: it describes what the system and process allowed, not who to blame, so people report honestly. Sections:

- **Timeline**: detection, key findings, mitigation, resolution, with times.
- **Impact**: who was affected, how long, how badly (users, requests, money).
- **Root cause**: the technical causes and why they were not caught. There are often several contributing factors, not one.
- **Action items**: concrete, owned, dated: a synthetic check, an alert, a test in the change process, automation.

For the lab: "All office users could not reach the API for about an hour. Four changes in one window, none tested from the office network." A good action item is "a synthetic check curls api.lab from the office every minute and pages on failure; owner SRE; due next Friday", not "be more careful".

### More scenarios to practise (no lab)

Ask a partner, or your learner Claude Code, to break these for you in a container:

1. **MTU black hole.** Small requests work, but large responses (a big page, `git clone`, TLS with a long certificate chain) hang. Path MTU discovery is broken because a firewall drops the ICMP "fragmentation needed" messages. Test with `ping -M do -s 1472 host` (1472 + 8 ICMP + 20 IP = 1500 bytes) and lower the size until it passes. Fix: allow that ICMP, or clamp TCP MSS on the router.
2. **Expired TLS certificate.** curl says `SSL certificate problem: certificate has expired`; browsers show a full-page warning. Check with `openssl s_client -connect host:443 -servername host </dev/null | openssl x509 -noout -dates`. Mitigate by deploying a renewed certificate; prevent with renewal automation and an alert at 14 days before expiry.
3. **conntrack table full.** Under load, new connections randomly time out; `dmesg` shows `nf_conntrack: table full, dropping packet`. Raise `net.netfilter.nf_conntrack_max` or stop tracking traffic that does not need it.

### Troubleshooting quick reference

| Symptom | Command | What you would see | Meaning |
|---|---|---|---|
| curl tries an unexpected IP | `dig name`, `getent hosts name` | old or wrong A record, or a hosts line | name layer: fix the record, wait out or flush caches |
| `Could not resolve host` | `dig name`, `cat /etc/resolv.conf` | NXDOMAIN, SERVFAIL, or no answer from the server | record missing, zone broken, or resolver unreachable |
| `Network is unreachable` | `ip route` | no default route | path layer: add the route |
| Destination Host Unreachable from your own IP | `ip neigh` | gateway INCOMPLETE or FAILED | next hop wrong or down |
| ping works, TCP times out | `tcpdump` on the server, `iptables -L -v -n` | SYN arrives, no SYN-ACK; policy counter rising | host firewall drops it |
| SYN never reaches the server | `tcpdump` on both ends | leaves the client, absent on the server | something between: router ACL, security group, NACL |
| Instant "refused" | `ss -ltnp` | nothing on the port, or only 127.0.0.1 | listener: app down or bound to the wrong address |
| Works from the server, fails from outside | `ss -ltnp`, `iptables -S` | loopback-only bind, or rules allowing only lo | testing from the server hid the problem |
| Certificate error | `openssl s_client ... \| openssl x509 -noout -dates` | `notAfter` in the past, or name missing from SAN | TLS layer: renew or fix the certificate |
| Big responses hang, small ones work | `ping -M do -s 1472 host` | `Frag needed` or silence at 1472, success lower | MTU black hole |

### Common mistakes

- Changing several things at once, so you never learn which one fixed it.
- Restarting everything before collecting evidence (logs, `ss`, counters).
- Trusting `ping`: ICMP working says nothing about TCP 8080.
- Testing from the server itself: `curl localhost` passes while every real client fails.
- Diagnosing for 40 minutes when a rollback was available.
- Treating a changed symptom as "still broken" instead of as proof one layer is now fixed.

## Do it

Open the lab for this lesson. It is a break-fix lab: an office laptop, a router with the office DNS, and an API server in network namespaces, broken by a maintenance window. Work from the incident ticket, use the ladder to find each fault from its symptom, fix only what is broken, and finish by writing a blameless postmortem.

## Check yourself

Take the quiz. Most questions give you a symptom and command output and ask which layer is broken and what you would run next.

## Interview angle

- Live troubleshooting rounds: you get a broken box and 45-60 minutes. Narrate: scope, hypothesis, command, what the result rules out. Silence and random restarts score badly.
- Incident scenario rounds: "checkout errors jumped to 30% after a deploy". Expected order: confirm, scope, mitigate (roll back) first, then investigate, communicate status.
- Classic prompts: "users in one office can't reach X", "site is slow only for some users", "works with curl from the server, fails from outside".
- Behavioral follow-up: tell a real incident story with timeline, your role, root cause and the action items you shipped.

No-AI rounds: talk through the ladder and the commands from memory, often on a real shell with no internet. AI-pair rounds: an assistant suggests a diagnosis or a fix (flush the firewall, disable TLS checks, `chmod 777`); you are graded on rejecting the unsafe shortcut and proving the real cause.
