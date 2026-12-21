---
id: net-firewalls
title: Firewalls, iptables and nftables
track: networking
level: 2
minutes: 75
prerequisites: [net-routing, net-nat, net-ports-sockets]
skills: [firewall-basics, stateful-firewall, conntrack, iptables, nftables, ufw, drop-vs-reject, security-groups, network-acls]
interview_modes: [no-ai, ai-pair]
---

## Why it matters

Half of all "it can't connect" tickets end at a firewall rule. A missing rule makes a service time out, a wrong rule locks you out of SSH on a server 2,000 km away, and a Docker container quietly exposes a database you thought ufw was blocking. If you can read a rule set, follow a packet through it and tell a timeout from a refusal, you fix these in minutes instead of hours.

## Picture

![diagram](diagram.d2)

Read it left to right. Every packet enters at PREROUTING. The routing decision then asks one question: is this packet for me? If yes it goes through INPUT to a local program; if no it goes through FORWARD and out. Packets that local programs send start at OUTPUT. Everything leaves through POSTROUTING.

## 💡 Understand it simply

🏠 **Real-life picture.** Your server is an apartment building in a gated colony. Every packet is a visitor. At the gate sits a watchman with two things: a **rule book** (read from the top, line by line) and a **visitor register** (who is already inside). He checks every visitor's slip, finds the first line in the book that fits, and does what that line says. If no line fits, he does what the last page of the book says (the policy).

- packet = a visitor with a slip: from which house (source IP and port), to which flat (destination IP and port), by which gate (interface), on foot or by car (protocol TCP, UDP, ICMP)
- netfilter = the whole gate system, built into the Linux kernel
- iptables, nft, ufw = three different pens that write lines into the same rule book
- chain = one checkpoint: PREROUTING = the main gate, INPUT = the lift lobby for visitors of a flat in this building, FORWARD = the side path for people only passing through to another building, OUTPUT = residents going out, POSTROUTING = the exit gate
- rule = one line in the rule book; the first line that fits wins and the watchman stops reading
- policy = the last page: what to do when no line fits
- conntrack = the visitor register; once a visitor is let in, his return trip and the replies to him are waved through
- counter = tally marks next to each line, one per visitor that line handled
- DNAT = the watchman crossing out the flat number on the slip and writing another (this is what Docker does)
- security group (cloud) = a guard at each flat's own door, with a register; network ACL = a guard at the colony gate with no register

Verdicts and connection states:

```
name          plain meaning                              what the client sees
----          -------------                              --------------------
ACCEPT        let the visitor in                         the connection works
DROP          ignore him, say nothing                    keeps ringing, gives up: timeout (curl exit 28)
REJECT        say "no" at once                           instant "Connection refused" (curl exit 7)
policy DROP   no line fits, so ignore him                same as DROP
NEW           first packet of a flow (a TCP SYN)         must match an allow rule to get in
ESTABLISHED   a reply, or a later packet of a flow       passes the "ESTABLISHED,RELATED" line
              the firewall already let through
RELATED       a new flow tied to a known one             passes the same line (e.g. an ICMP error)
              (an ICMP error about it)
INVALID       belongs to no known flow                   usually dropped
```

🎬 **What the system does, step by step**

Server 10.0.0.5, client 10.0.0.10, the server's INPUT chain from the lab (all counters start at 0, conntrack table empty):

```
rule book (INPUT, policy DROP)
  1  -i lo                          ACCEPT
  2  ctstate RELATED,ESTABLISHED    ACCEPT
  3  icmp echo-request              ACCEPT
  4  tcp dport 8080                 ACCEPT
  5  tcp dport 9090                 REJECT --reject-with tcp-reset

event                                          state after it
-----                                          --------------
CASE A  curl http://10.0.0.5:8080/
 pkt1 10.0.0.10:51514 -> 10.0.0.5:8080 [S] seq=1000, 60 bytes, in veth-s
   PREROUTING conntrack lookup                 no entry -> ctstate NEW
   routing: 10.0.0.5 is my address             go to INPUT
   rule 1  in=lo?        in=veth-s             no match, next line
   rule 2  ESTABLISHED?  state is NEW          no match, next line
   rule 3  icmp?         proto is tcp          no match, next line
   rule 4  dport 8080?   yes                   ACCEPT   rule 4 = 1 pkt, 60 bytes
                                               conntrack: tcp SYN_SENT 10.0.0.10:51514 <-> 10.0.0.5:8080
                                               server socket: SYN-RECV
 pkt2 10.0.0.5:8080 -> 10.0.0.10:51514 [S.] seq=7000 ack=1001  (OUTPUT, policy ACCEPT)
                                               conntrack: SYN_RECV
 pkt3 10.0.0.10:51514 -> 10.0.0.5:8080 [.] seq=1001 ack=7001, 52 bytes
   rule 1 no; rule 2 ESTABLISHED? yes          ACCEPT   rule 2 = 1 pkt, 52 bytes
                                               conntrack: ESTABLISHED [ASSURED], timer 432000 s
   GET, response, FIN, last ACK                every later packet stops at rule 2;
                                               rule 4 stays at 1 pkt per connection
CASE B  curl -m 2 http://10.0.0.5:9090/
 pkt  10.0.0.10:51520 -> 10.0.0.5:9090 [S] seq=3000
   NEW; rules 1, 2, 3, 4 no match
   rule 5  dport 9090?   yes                   REJECT   rule 5 = 1 pkt, 60 bytes; no conntrack entry kept
 reply 10.0.0.5:9090 -> 10.0.0.10:51520 [R.] seq=0 ack=3001
                                               client: "Connection refused" after 0 ms, curl exit 7
CASE C  curl -m 2 http://10.0.0.5:7070/
 t=0 s [S] seq=5000; NEW; rules 1-5 no match   policy DROP = 1 pkt, 60 bytes; nothing sent back
 t=1 s same SYN again (client retransmits)     policy DROP = 2 pkts, 120 bytes
 t=2 s curl's -m 2 limit runs out              client: "Connection timed out", curl exit 28
CASE D  ping -c1 10.0.0.5
 icmp echo-request, 84 bytes; NEW; rules 1, 2 no
   rule 3  echo-request? yes                   ACCEPT   rule 3 = 1 pkt, 84 bytes
 echo-reply leaves via OUTPUT                  conntrack: icmp entry, timer 30 s
```

If someone adds `-A INPUT -p tcp -j DROP` above rule 4, case A ends exactly like case C: the SYN dies at that new line, curl times out, and rule 4's counter stays at 0 forever.

## Learn

### What a firewall does

A **packet** is one chunk of data on the network. Its **header** carries source and destination IP, protocol (TCP, UDP, ICMP) and, for TCP and UDP, source and destination **port** (which program it is for). A **firewall** looks at these fields, the **interface** it came in on (eth0, lo) and whether it belongs to a known connection, and decides: let it through, throw it away, or refuse it.

On Linux the firewall lives inside the kernel and is called **netfilter**. The tools `iptables`, `nftables` (`nft`) and `ufw` only write rules into netfilter.

### Where the firewall sits: three paths, step by step

Netfilter has five **hooks** (places where rules can look at a packet). Which ones a packet passes depends on where it comes from and goes.

**Path 1: for a program on this host** (a client connects to nginx on the server):
1. The packet arrives on eth0 and enters **PREROUTING**: conntrack looks it up, and a DNAT rule may change its destination.
2. The **routing decision** sees the (possibly rewritten) destination is one of the host's own addresses.
3. **INPUT**: this is where you filter traffic to the server itself.
4. If accepted, the kernel hands it to the listening program's socket.

**Path 2: passing through** (a router, or a Docker host forwarding to a container): PREROUTING, then the routing decision says "not mine" (if `net.ipv4.ip_forward = 0` it is dropped here), then **FORWARD** (where a router filters), then **POSTROUTING** (where SNAT or MASQUERADE rewrite the source), then out.

**Path 3: sent by a local program** (the server calls an API): routing decision, **OUTPUT**, POSTROUTING, out.

INPUT and OUTPUT are about the host itself; FORWARD is about traffic crossing it.

### Stateless vs stateful

- **Stateless**: every packet is judged alone. To allow a web server you must allow the request in *and* the reply out, and the reply goes to the client's random high port (the **ephemeral port**, picked by the client's OS for each connection, on Linux by default between 32768 and 60999).
- **Stateful**: the kernel remembers connections in a table called **conntrack** (connection tracking). Each packet gets a state: `NEW` (first packet, like a TCP SYN), `ESTABLISHED` (part of a connection already seen, including the first reply), `RELATED` (a new flow linked to an existing one, like an ICMP error about it), `INVALID` (makes no sense).

The classic stateful rule is "accept anything ESTABLISHED,RELATED". Then you only write rules for the first packet of each connection you want. Replies flow back by themselves.

### Reading a conntrack entry, field by field

On a host with conntrack loaded you can see the table in `/proc/net/nf_conntrack` (or with `conntrack -L` from the conntrack tools). One real line from the lab server while a connection was open:

```
ipv4 2 tcp 6 431999 ESTABLISHED src=10.0.0.10 dst=10.0.0.5 sport=60448 dport=8080 src=10.0.0.5 dst=10.0.0.10 sport=8080 dport=60448 [ASSURED] mark=0 zone=0 use=2
```

| Field | Meaning |
|---|---|
| `ipv4 2`, `tcp 6` | IPv4, TCP (with the kernel's numbers for each) |
| `431999` | seconds until this entry expires if no packet refreshes it; established TCP starts at 432000 (5 days) by default |
| `ESTABLISHED` | conntrack's own view of the TCP state |
| first `src= dst= sport= dport=` | the original direction: client 10.0.0.10:60448 to server 10.0.0.5:8080 |
| second `src= dst= sport= dport=` | what the reply must look like; with NAT this tuple shows the rewritten addresses |
| `[ASSURED]` | traffic seen both ways; the kernel will not evict it first when the table is full |

After the connection closes, the line shows `TIME_WAIT` for about 120 seconds, then disappears.

### Default deny

A **policy** is what happens to a packet that matches no rule. Good practice for servers: policy DROP on INPUT, then allow only what you need. That is **default deny**. The opposite, default allow with a few blocks, leaks every service you forgot about.

### Tables, chains, rules (iptables)

| Table | Chains you use | Job |
|---|---|---|
| filter (default) | INPUT, FORWARD, OUTPUT | accept or drop |
| nat | PREROUTING (DNAT), POSTROUTING (SNAT, MASQUERADE), OUTPUT | rewrite addresses |

A **table** groups rules by job, a **chain** is an ordered list of rules on one hook, and a rule's action is its **target** (ACCEPT, DROP, REJECT, or a jump to another chain).

How one packet walks a chain:
1. Start at rule 1.
2. Compare every condition in the rule with the packet. If any condition fails, go to the next rule.
3. If all conditions match, add 1 to the rule's packet counter and the packet's size to its byte counter.
4. If the target is terminating (ACCEPT, DROP, REJECT), stop. The packet's fate in this chain is decided.
5. If you run out of rules, apply the chain's policy and count it in the policy counter.

So order matters: **top to bottom, first match wins**. A DROP-all above your ACCEPT makes the ACCEPT dead code.

```
# iptables -S INPUT
-P INPUT DROP
-A INPUT -i lo -j ACCEPT
-A INPUT -m conntrack --ctstate RELATED,ESTABLISHED -j ACCEPT
-A INPUT -p tcp -m tcp --dport 22 -j ACCEPT
-A INPUT -p tcp -m tcp --dport 443 -j ACCEPT
```

`-S` prints rules in the same form you type them. `-P` is the policy, `-A` appends a rule at the bottom, `-I INPUT 3` inserts at position 3, `-D INPUT 3` deletes rule 3.

### Reading counters, line by line

`iptables -L INPUT -v -n -x --line-numbers` lists rules with counters: `-v` verbose (counters and interfaces), `-n` numeric (no slow DNS lookups), `-x` exact numbers (otherwise big ones show as 12K or 3M). Real output from the lab server after one request to 8080, one to 9090 (rejected) and one to 7070 (dropped for 2 seconds):

```
Chain INPUT (policy DROP 2 packets, 120 bytes)
num   pkts  bytes target  prot opt in   out  source      destination
1        0      0 ACCEPT  0    --  lo   *    0.0.0.0/0   0.0.0.0/0
2        5    336 ACCEPT  0    --  *    *    0.0.0.0/0   0.0.0.0/0   ctstate RELATED,ESTABLISHED
3        0      0 ACCEPT  1    --  *    *    0.0.0.0/0   0.0.0.0/0   icmptype 8
4        1     60 ACCEPT  6    --  *    *    0.0.0.0/0   0.0.0.0/0   tcp dpt:8080
5        1     60 REJECT  6    --  *    *    0.0.0.0/0   0.0.0.0/0   tcp dpt:9090 reject-with tcp-reset
```

- `policy DROP 2 packets, 120 bytes`: two packets matched nothing. These are the SYN to 7070 and its retransmit one second later (60 bytes each).
- `num`: position in the chain; use it with `-I` and `-D`.
- `pkts`, `bytes`: how many packets and bytes this rule matched.
- `prot`: protocol. Newer iptables prints numbers: 0 = any, 1 = icmp, 6 = tcp, 17 = udp. Older versions print names.
- `opt` is almost always `--`. In `in`, `out`, `source`, `destination`, `*` and `0.0.0.0/0` mean any.
- The end of the line: extra matches (`ctstate`, `tcp dpt:8080`, `icmptype 8` = echo-request).

Read it as a story: rule 4 saw one packet (the SYN that opened the 8080 connection), rule 2 took the other five, rule 5 refused one SYN, the policy ate two. To find which rule handles your traffic, reset counters with `iptables -Z INPUT`, retry the request once, and list again. The counter that moved is your rule.

### DROP vs REJECT: the troubleshooting clue

| Rule | What the client sees | curl result |
|---|---|---|
| DROP | nothing comes back; the client retries SYN until it gives up | hangs, then "Connection timed out" (exit 28 with `-m`) |
| REJECT | an immediate TCP RST or ICMP "port unreachable" | instantly "Connection refused" (exit 7) |
| No program on that port, no firewall | kernel sends RST | instantly "Connection refused" |

So: **a timeout usually means something dropped the packet** (firewall, security group, wrong route, host down). **A fast refusal means you reached a host that said no** (closed port, or a REJECT rule). This one fact narrows most debugging sessions.

Plain `-j REJECT` sends ICMP "port unreachable"; `--reject-with tcp-reset` sends a TCP RST. A Linux client reports both as "Connection refused".

What it looks like on the wire, captured on the server with `tcpdump -ni veth-s`:

```
# DROP (port 7070): the same SYN again and again, no answer
14:14:28.584405 IP 10.0.0.10.35660 > 10.0.0.5.7070: Flags [S], seq 43911000, ..., length 0
14:14:29.608817 IP 10.0.0.10.35660 > 10.0.0.5.7070: Flags [S], seq 43911000, ..., length 0

# REJECT with tcp-reset (port 9090): SYN, then RST right away
14:14:42.595398 IP 10.0.0.10.43130 > 10.0.0.5.9090: Flags [S], seq 1126769636, ..., length 0
14:14:42.595454 IP 10.0.0.5.9090 > 10.0.0.10.43130: Flags [R.], seq 0, ack 1126769637, win 0, length 0
```

- `10.0.0.10.35660 > 10.0.0.5.7070`: source IP.port to destination IP.port.
- `Flags [S]`: SYN, the first packet of a TCP connection. `[R.]` is RST plus ACK. `[.]` alone is a plain ACK.
- `seq 43911000`: the client's starting sequence number. The DROP lines repeat the *same* seq: one SYN retransmitted a second later, not a new connection.
- `ack 1126769637`: the client's seq + 1, so the client accepts the RST as the answer to its SYN.
- `length 0`: no data. The RST came back 56 microseconds after the SYN: that is what "refused" feels like.

### nftables: the modern replacement

nftables replaces iptables, ip6tables, arptables and ebtables with one tool, `nft`, and one rule language. You create your own tables and chains and attach chains to the same netfilter hooks. Family `inet` covers IPv4 and IPv6 in one table.

```
table inet filter {
  chain input {
    type filter hook input priority filter; policy drop;
    iif "lo" accept
    ct state established,related accept
    tcp dport { 22, 443 } counter accept
  }
}
```

Line by line: `table inet filter` is a table for IPv4 and IPv6; `chain input` is a name you chose; `type filter hook input` attaches it to the INPUT hook; `policy drop` is default deny; the rules below are checked top to bottom; `{ 22, 443 }` is a set, so one rule matches either port. In nftables a rule has a counter only if you write the `counter` keyword; `nft list ruleset` then shows `counter packets 3 bytes 180`.

On Ubuntu 24.04 the `iptables` command is **iptables-nft** (`iptables -V` prints `(nf_tables)`). It translates your iptables commands into nftables rules in a table called `ip filter`. So `nft list ruleset` shows rules made with either tool; they share the same kernel. If two tables hook the same point, a packet must survive both: an accept in one does not skip the other, and a drop in either is final.

### ufw: a friendly front end

`ufw` (Uncomplicated Firewall, Ubuntu's default) writes iptables rules for you:

```
ufw default deny incoming
ufw allow 22/tcp          # do this BEFORE enabling
ufw enable
ufw status verbose
```

`ufw status verbose` prints the defaults (`Default: deny (incoming), allow (outgoing), deny (routed)`) and rows like `22/tcp  ALLOW IN  Anywhere`. It shows only ufw's own rules, not ones Docker added.

### Rules do not survive a reboot by themselves

Rules typed with `iptables` or `nft` live only in kernel memory. To keep them: `iptables-save > /etc/iptables/rules.v4` with the `iptables-persistent` package, or put nft rules in `/etc/nftables.conf` and enable `nftables.service`. ufw saves its own rules.

### Locking yourself out over SSH

Setting `-P INPUT DROP` before allowing port 22 and ESTABLISHED cuts your own SSH session. On a remote box:
1. Save what you have: `iptables-save > /root/fw.bak`.
2. Add the SSH and ESTABLISHED rules first, policy last.
3. Use a timed rollback: `iptables-apply -t 60 new.rules` reverts unless you confirm, or schedule a restore (`(sleep 120; iptables-restore < /root/fw.bak) &`) and cancel it once you are still connected.
4. Prove it with a *new* SSH login from another terminal. Your current session is ESTABLISHED and survives rules that would block a fresh login.
5. Know your out-of-band path: cloud serial console, IPMI, physical access.

### Cloud: security groups vs network ACLs

![cloud](diagram-cloud.d2)

| | Security group (AWS) | Network ACL (AWS) |
|---|---|---|
| Attached to | a network interface (instance) | a subnet |
| State | stateful: replies allowed automatically | stateless: replies need their own rule |
| Rules | allow only | allow and deny |
| Order | all rules evaluated together | numbered, lowest first, first match wins |

Worked example of the classic NACL bug. A client at 198.51.100.25 opens HTTPS to a web server at 10.0.0.5:

1. Request 198.51.100.25:51514 to 10.0.0.5:443: the inbound NACL rule "allow TCP 443" and the security group both allow it. The SYN arrives.
2. Reply 10.0.0.5:443 to 198.51.100.25:51514: the stateful security group lets it out. The stateless NACL checks its outbound rules for destination port 51514. If the only one is "allow TCP 443", the final catch-all rule denies it.
3. The client never gets a SYN-ACK and times out.

Fix: an outbound NACL rule allowing TCP to ports 1024-65535 (the range AWS suggests, because client OSes pick ephemeral ports from different ranges). Other clouds differ: Azure NSGs and GCP firewall rules are stateful but have priorities and deny rules.

### Docker published ports bypass ufw

`docker run -p 8080:80 nginx` makes Docker add a **DNAT** rule in the nat table (its `DOCKER` chain, reached from PREROUTING). Step by step for a packet from 198.51.100.25 to the host's 203.0.113.10:8080:

1. PREROUTING: Docker's DNAT rule rewrites the destination to the container, 172.17.0.2:80.
2. Routing decision: 172.17.0.2 is not one of the host's own addresses, it is behind the docker0 bridge. So the packet is forwarded.
3. FORWARD, not INPUT. ufw's rules for incoming traffic live on the INPUT path, so `ufw deny 8080` never sees this packet. Docker has already added its own ACCEPT rules on FORWARD.
4. POSTROUTING, then out to the container.

Fixes: publish only on localhost (`-p 127.0.0.1:8080:80`) when the port should not be public, or put your filtering rules in the `DOCKER-USER` chain, which Docker creates and never overwrites and which runs before its own FORWARD rules (match the original port there with `-m conntrack --ctorigdstport 8080`, because the destination port is already rewritten). To see the rewrite: `iptables -t nat -S DOCKER`.

### Troubleshooting this layer

| Symptom | Command | What you would see | Meaning |
|---|---|---|---|
| curl hangs, exit 28 | `tcpdump -ni eth0 tcp port 8080` on the server | no SYN at all | dropped before the host: security group, NACL, route |
| curl hangs, exit 28 | same tcpdump | SYN arrives, repeats, no SYN-ACK leaves | host firewall drops it; check counters |
| curl hangs, exit 28 | `iptables -L INPUT -v -n -x`, retry, list again | policy DROP counter goes up | no rule matches; add an allow rule |
| curl refused instantly, exit 7 | `ss -ltn` and `iptables -S \| grep REJECT` | no listener on the port, or a REJECT rule | the host was reached; fix the service or the REJECT |
| ping works, TCP does not | `iptables -S INPUT` | ICMP allowed, port not | ping proves nothing about TCP ports |
| Port open on a Docker host despite ufw | `iptables -t nat -S DOCKER` | a DNAT rule for the port | published port goes through FORWARD; use 127.0.0.1 or DOCKER-USER |
| New connections time out at random under load | `dmesg \| grep conntrack` | `nf_conntrack: table full, dropping packet` | raise `nf_conntrack_max` or stop tracking that traffic |

### Common mistakes

- ACCEPT rule placed below a DROP: never matches.
- Forgetting `-i lo -j ACCEPT`: local services talking to 127.0.0.1 break.
- Testing only with ping: ICMP allowed does not mean TCP 443 is allowed.
- Trusting ufw on a Docker host.
- Fixing a rule live and losing it at the next reboot.

## Do it

Open the lab for this lesson. You will build a client and a server in two network namespaces, lock the server down with a stateful default-deny policy, measure the difference between DROP and REJECT with curl exit codes, read rule counters to see which rule matched, and then rewrite the same policy in nftables and prove it behaves the same.

## Check yourself

Take the quiz. It has a scenario where you must tell from a symptom whether a firewall dropped or refused traffic, a counter-reading question, and a NACL question.

## Interview angle

- Stateful vs stateless, explained with conntrack states and a concrete rule set.
- "curl hangs vs says connection refused: what does each tell you?" (DROP or filtered vs closed or REJECT).
- Walk a packet through PREROUTING, routing decision, INPUT or FORWARD, POSTROUTING; where DNAT and SNAT happen.
- Cloud: security group vs NACL, and the ephemeral-port return traffic bug.
- Real-world traps: Docker bypassing ufw, rules not persisting, SSH lockout and how you avoid it.

No-AI rounds: draw the netfilter flow and write a default-deny rule set from memory. AI-pair rounds: you get an AI-written rule set or ufw/Docker setup and must spot the ordering, lockout or bypass bug and say how you would prove it with counters or curl.
