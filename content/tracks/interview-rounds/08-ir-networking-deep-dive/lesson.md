---
id: ir-networking-deep-dive
title: The networking deep-dive - "what happens when you type a URL", then one layer deeper
track: interview-rounds
level: 1
minutes: 60
prerequisites: [ir-sql-round, net-url-journey]
skills: [round-url-walkthrough, round-layer-probing, round-latency-breakdown, round-network-evidence, round-honest-limits]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
For backend, DevOps and SRE jobs, one networking round is almost certain.
It usually opens with the most famous question in the field: "What happens
when you type a URL and press Enter?" Everyone has a memorised answer. The
round is not about that answer. It is about what happens next: the
interviewer picks one layer (DNS, the TCP handshake, TLS, HTTP, the load
balancer, the CDN) and keeps asking "and how exactly?" until you reach the
edge of what you know. Then comes the real question: "This page is slow.
Why?" The person who walks the path with numbers, goes one layer deeper on
every probe, and says "I don't know, I would check X" at the edge, passes.
The person who recites a blog post and then bluffs at the second probe does
not.

## Picture
![diagram](diagram.d2)

Left to right: the path of one HTTPS request, each layer with its typical
cost in round trips. Under each layer: the probes an interviewer asks to go
one layer deeper. Bottom: how the scorecard reads your depth.

## 💡 Understand it simply

🏠 **Real-life picture.** Typing a URL is like **ordering a tiffin by phone
from a restaurant you have never called**. First you look up the number in a
phone book. You dial, the other side picks up, you both say "hello?",
"hello!", "ok". Before you say your card number you check you really reached
the restaurant (their ID) and agree on a private code so nobody on the line
understands. Then you place the order, the receptionist passes it to the
kitchen, the kitchen cooks, and the food comes back. The interviewer in a
deep-dive is a friend who stops you at any step and asks "and how exactly
does the phone book find the number?", then "and who wrote that phone
book?", then "and what if the page is out of date?".

- URL = the restaurant's name and what you want to order
- DNS = the phone book (name -> number); TTL = how long you may trust the number you wrote down
- IP address = the phone number
- TCP handshake = dialing and the "hello? / hello! / ok" before anyone talks business
- RTT (round-trip time) = how long one "hello?" takes to reach them and the answer to come back
- TLS = checking the restaurant's ID card (certificate) and agreeing on a private code (keys)
- HTTP request = the order itself ("GET /menu"), status code = their answer ("200 here you go", "404 we don't have that")
- load balancer = the receptionist who passes your call to a free cook
- CDN = a branch near your house that keeps ready-made items, so you skip the main kitchen
- probe = the friend's "and how exactly?" question
- depth = how many "how exactly?" questions you answer correctly before you stop

How deep an answer goes, per layer (the "probe ladder"):

```
layer          surface answer (scores 2)       one layer deeper (3)                  two layers deeper (4)
-------------  ------------------------------  ------------------------------------  ------------------------------------------
DNS            "DNS turns the name into an     stub -> recursive resolver -> root    TTL and caching, what a CNAME is, negative
               IP"                             -> .in TLD -> authoritative; caching  caching, why a change "takes time to spread"
TCP            "TCP connects, it's reliable"   SYN, SYN-ACK, ACK = 1 RTT before any  SYN retransmit after 1 s on Linux, backlog
                                               data; ports, the 4-tuple              full, TIME_WAIT on the side that closed first
TLS            "TLS encrypts it"               certificate checked (name, chain,     TLS 1.3 = 1 RTT, TLS 1.2 = 2 RTT; ALPN picks
                                               expiry), keys agreed                  h2; session resumption; SNI
HTTP           "the browser sends GET, gets    request line, Host header, status,    keep-alive and HTTP/2 streams on one
               HTML"                           headers like cache-control            connection; HTTP/3 on QUIC over UDP
load balancer  "it spreads traffic"            L4 (TCP) vs L7 (HTTP), health checks  connection draining, sticky sessions, where
                                                                                     TLS ends, what happens when a backend dies
CDN            "it caches static files"        edge near the user, HIT vs MISS,      cache keys, Vary, private vs public, origin
                                               cache-control decides                 shield, purge
"why slow?"    "the server is slow"            split the time per phase with         one layer deeper inside the slow phase
                                               numbers (curl -w)                     (pool, retransmit, cache miss) + next check
```

🎬 **What happens in the round, step by step.** Anu's 30-minute networking
round with Kumar (SRE) at Kaveri Cloud, No-AI, on a whiteboard. The right
column is Kumar's scorecard after each exchange (A = accuracy, D = depth on
probe, H = honesty, C = concision; "?" = not decided yet).

```
[mm:ss] what was said or done                              state after it (scorecard notes | time left | open)
-------------------------------------------------------    -------------------------------------------------------
[00:00] Kumar: "Type https://campuscart.in/menu and        A ? D ? H ? C ? | 30 min | the whole path
        press Enter. What happens?"
[00:20] Anu: 4 minutes non-stop: DNS, TCP, TLS, HTTP,      A ok so far, C weak ("4 min, no pause") | 26 | nothing
        "the server sends HTML, the browser renders it"    has been drawn
[04:30] Kumar: "Draw it." Anu draws 5 boxes in a row,      A ok, no numbers on the board | 25 | where time goes
        no arrows labelled
[05:30] Kumar (DNS probe): "Who answers the DNS query?"    -
[05:45] Anu: "The DNS server." Kumar: "Which one?"         D shallow (needed a second push) | 24 | resolver chain
[06:10] Anu: "Google's 8.8.8.8 maybe." (guess)             D 2 so far | 23 | -
[06:40] Kumar: "What does TTL mean on that record?"        -
[06:55] Anu: "Time to live... how long the packet          A wrong: mixes IP TTL (hops) with DNS TTL (cache
        lives, in hops."                                   seconds) | 23 | DNS TTL not explained
[07:30] Kumar: "TCP. How many round trips before the       -
        first byte of the request can go?"
[07:45] Anu: "SYN, SYN-ACK, ACK. One round trip, and the   D 3 on TCP: right and unprompted | 22 | -
        client can send data with the last ACK."
[08:30] Kumar: "What if the SYN is lost?"                  -
[08:45] Anu: "It is retransmitted. I'm not sure after      H 4 on this: honest, names how to check | 21 | -
        how long; I'd check with ss -ti or tcpdump."
[09:30] Kumar: "TLS. What is checked on the certificate?"  -
[09:45] Anu: "The name, the chain up to a CA the browser   D 3 on TLS | 20 | -
        trusts, and the expiry date."
[10:30] Kumar: "How many round trips for TLS 1.3?"         -
[10:40] Anu: "Two, I think." (it is one)                   A wrong; no hedge | 19 | TLS cost
[11:30] Kumar: "HTTP/2: what changes on the wire?"         -
[11:45] Anu: "It's faster." Kumar: "Why?" Anu: "...        D 1 on HTTP/2: no mechanism | 18 | streams, one conn
        compression?" (half: header compression only)
[13:00] Kumar: "There is a CDN in front. The menu page     -
        is slow for Chennai students. Why?"
[13:20] Anu: "The server is overloaded."                   jumps to a theory, no evidence | 16 | split the time
[14:00] Kumar: "What would you measure first?"             -
[14:20] Anu: "CPU on the server."                          no client-side timing | 15 | -
[15:30] Kumar shows curl -w: DNS 12 ms, connect 58 ms,     -
        TLS done at 175 ms, first byte at 960 ms
[16:00] Anu: "So the server took 960 ms."                  A wrong: reads cumulative time as a phase | 13 | -
[17:00] Kumar: "960 includes DNS, TCP and TLS. And the     prompted; D 2 at best | 12 | -
        header says x-cache: MISS."
[17:40] Anu: "Then the CDN didn't have it, so it went      D 2 (right after prompting) | 11 | why MISS?
        to the origin."
[18:30] Kumar: "Why would the edge miss every time?"       -
[19:00] Anu: "I don't know." (no next step)                H ok, but no "I would check" | 10 | cache-control,
                                                           Vary, cookies
[20:00] Kumar: rapid probes: "Where does TIME_WAIT         -
        live?" "What is SNI?" "L4 vs L7?"
[21:30] Anu: TIME_WAIT "on the server" (wrong: on the      A wrong 1 of 3, right 2 of 3 | 8 | -
        side that closes first); SNI right; L4/L7 right
[25:00] Kumar: "Anything you'd like to add?"               -
[25:10] Anu: "No." Round ends early.                       FINAL: A 2, D 2, H 3, C 2 -> 2.25 -> not yet | 5 left
```

What if Anu had put numbers on the board at 04:30 (one RTT for TCP, one for
TLS 1.3, DNS cached by TTL seconds), subtracted the curl phases before
answering "why slow", and said "I'm not sure, I'd check cache-control and
Vary on the response" at 19:00? The same knowledge would have read as depth
plus honesty: about 3 on depth and 4 on honesty, an overall near 3.0, the
hire bar.

## Learn

### 1. Where you meet this round

The networking round shows up in three forms:

- **A standalone networking interview** (30-60 minutes) for SRE, DevOps,
  network and platform roles. It opens with "type a URL" or "what happens
  when you ping a server" and then digs.
- **Inside the troubleshooting round.** Google runs a separate
  troubleshooting round for SRE candidates next to its NALSD design round
  (Google research paper, 2018; techinterview.org, 2026-07-18). "Why is this
  slow?" questions there are networking questions with a broken system
  attached.
- **As probes inside system design and rapid-fire screens.** A design answer
  that puts "a load balancer" on the board gets "L4 or L7? where does TLS
  end?". A recruiter screen asks two or three networking basics.

How much weight it gets depends on the role. A comparison built from
candidate reports (Design Gurus, 2026-11-19; no public data behind it) puts
"Linux + networking" at **High** for SRE and production engineering and
**Medium** for DevOps and platform roles. For Indian product companies, one
aggregator of 4-5 Razorpay DevOps interview reports lists networking and
"high-latency troubleshooting" among the topics (Dataford, 2026-08-01; a
small sample). Campus mass-recruiter tests (TCS NQT style) ask networking as
MCQs, not as a deep-dive; the deep-dive is a product-company and SRE
habit.

### 2. What it tests and how it is scored

The learner kit has no separate "networking" rubric. A deep-dive is a chain
of short questions with probes, so this track scores it with the
**rapid-fire** dimensions, and the "why is it slow?" part with two
dimensions from **nalsd** (the infra-design rubric). That is also how you
practise it: `/mock-interview rapid-fire` for the probes and `/mock-interview
nalsd` for the slow-path follow-ups (see section 8).

| Dimension | 1 looks like | 4 looks like |
|---|---|---|
| accuracy (rapid-fire) | most answers wrong | >= 85% of answers right |
| depth on probe (rapid-fire) | collapses at the probe | goes one layer deeper correctly |
| honesty (rapid-fire) | bluffs | says "not sure, I would check X" |
| concision (rapid-fire) | long and vague | 1-3 sentence answers |
| design: data flow (nalsd) | vague boxes | clear data flow, the right part, why each part |
| trade-offs (nalsd) | one option | compares 2 options with cost, latency, complexity |

The scale is the kit's: 1 not shown or wrong, 2 partial or prompted, 3 solid
(the hire bar), 4 strong. Overall is the mean of the scored dimensions; pass
needs overall >= 3.0 with no dimension at 1; borderline is >= 2.5.

What the anchors mean in practice:
- **A bluff is honesty 1, whatever else you know.** Inventing a number on a
  probe ("TLS 1.3 takes three round trips") is worse than "I'm not sure".
- **Depth is counted per probe.** A 4 means you answered the follow-up
  correctly *without* being led. An answer you reach only after Kumar gives
  you the key fact is a 2.
- **Concision** is about the opening too. A four-minute monologue with no
  pause is a 2 even if every word is right: the interviewer could not dig.
- **"Why slow?" without numbers** caps how well the design dimension can go:
  "the server is slow" is vague boxes (1-2).

### 3. How the round runs, minute by minute

A 45-minute deep-dive usually looks like this:

```
00-01   the opener: "type a URL / ping / curl - what happens?"
01-05   your walk-through: 60-90 seconds per layer, drawn as you talk
05-25   probes: the interviewer picks 2-3 layers and asks "how exactly?" 2-3 times each
25-40   "why is it slow / broken?": a scenario, maybe real captures (dig, curl -v, ss, traceroute)
40-45   rapid probes on gaps + your questions
```

Your time plan as a candidate:
1. **Open in under 2 minutes with a map, not a story.** Say "I'll go layer by
   layer: DNS, TCP, TLS, HTTP, then what happens on the server. Stop me
   anywhere." Then draw a row of boxes and write the cost under each (1 RTT,
   1 RTT, ...).
2. **Answer each probe in 1-3 sentences, then offer the next layer.** "Two
   round trips with TLS 1.2, one with 1.3. Want me to go into what is in the
   ServerHello?" This shows depth without a monologue.
3. **In "why slow", measure before you guess.** Ask for (or describe) the
   per-phase timing, subtract, name the slow phase, then go one layer deeper
   only inside that phase.

**Reading curl -w times.** `curl -w` prints times counted from the start of
the request, so they only grow:

```
time_namelookup     DNS done                          21 ms   -> DNS phase    = 21
time_connect        TCP handshake done                64 ms   -> TCP phase    = 64 - 21   = 43
time_appconnect     TLS handshake done               112 ms   -> TLS phase    = 112 - 64  = 48
time_pretransfer    request about to be sent         112 ms
time_starttransfer  first byte of the answer back    870 ms   -> server wait  = 870 - 112 = 758
time_total          last byte                         902 ms   -> transfer     = 902 - 870 = 32
```

"The first byte came after 870 ms" is a fact; "the server took 870 ms" is
wrong by 112 ms of network. Interviewers watch for exactly this slip.

### 4. In No-AI mode

The real round is almost always No-AI: a whiteboard, a shared doc or a
terminal, and you talking. Google has added in-person rounds to check
fundamentals (Axios, 2025-08-12), and a networking whiteboard is the most
natural one to do in a room. Rules for yourself:
- **Draw.** Boxes for client, resolver, load balancer, web server, app,
  database, cache; arrows labelled with what goes over them (UDP 53, TCP 443,
  TCP 5432). A drawing gives the interviewer a place to point.
- **Put numbers on the arrows.** RTT, TTL, ports, round-trip counts. Numbers
  turn an essay into an engineer's answer.
- **Know your edge.** Before the round, list for each layer the one fact you
  are sure of and the one you are not. When a probe lands past your edge,
  say so and say how you would find out ("tcpdump -ni any port 53 would show
  me whether the query even leaves").
- **If they give you a terminal or captures**, read the output aloud and
  quote it: "dig says the A record has a TTL of 60".

### 5. In AI-pair mode

A live networking deep-dive is a conversation, so in the real round AI is
not part of it. AI-pair mode is for **practice**: after a No-AI attempt, run
`/mock-interview nalsd ai-pair` on a "why is it slow?" scenario and use the
assistant like a teammate at work. Good uses: "explain the TLS 1.3
handshake messages in this curl -v output", "what would cause one SYN-SENT
to the database?", "give me three hypotheses for a 1.2 s first byte and the
command that kills each". You are scored on whether you check what it says
against the captures. Networking is full of half-true lines an assistant
can produce ("TIME_WAIT is on the server"): catching one and saying why is
exactly the "catching AI bugs" dimension. A No-AI mock is still the only
one that can raise a skill to level 4.

### 6. Common failure patterns

1. **The memorised monologue.** Looks like: 4-5 minutes of DNS-TCP-TLS-HTTP
   with no pause and no drawing. Costs: concision 2, and the interviewer
   could not dig, so depth stays unproven. Fix: a 90-second map, then "stop me
   anywhere".
2. **Mixing two TTLs.** Looks like: "TTL is how many hops the packet lives"
   when the probe was about DNS. Costs: an accuracy miss right at the start.
   Fix: DNS TTL = seconds a resolver may cache the record; IP TTL = hops left
   before a router drops the packet. Two different fields.
3. **Reading cumulative timings as phases.** Looks like: "time_starttransfer
   is 0.96 s, so the server took 960 ms". Costs: accuracy and the whole slow
   analysis. Fix: subtract neighbours, always.
4. **Bluffing at the second probe.** Looks like: a confident wrong number
   ("TLS 1.3 is three round trips"). Costs: honesty 1, and every earlier right
   answer now looks less sure. Fix: "I believe one round trip for 1.3, two for
   1.2; I'd confirm with curl -v timing".
5. **Theory before evidence in "why slow".** Looks like: "the server is
   overloaded" before any number. Costs: design and depth. Fix: ask "can I see
   the per-phase timing, from where the users are?" first.
6. **Stopping at the box name.** Looks like: "then the load balancer sends it
   to a server". Costs: depth 2. Fix: say which kind (L4 or L7), where TLS
   ends, and how it knows a backend is healthy.
7. **Over-trusting traceroute.** Looks like: "hop 2 has 70 ms, that's the
   problem" when every later hop is back at 9-35 ms, or "stars mean packet
   loss". Fix: a jump counts only if it stays for every later hop; stars mean
   that router did not answer traceroute, not that it dropped your traffic.

### 7. A full worked round

Ravi, final-year B.Tech CSE, with Kumar (SRE) at Kaveri Cloud. 30 minutes,
No-AI, shared whiteboard, captures pasted into the doc as he asks for them.

```
[00:00] I: Type https://campuscart.in/menu and press Enter. What happens? Stop whenever.
[00:10] C: I'll go layer by layer and draw it: DNS, TCP, TLS, HTTP, then the server side.
           (draws: laptop -> resolver -> CDN edge -> load balancer -> app -> Postgres)
[00:40] C: DNS: the browser and OS cache first, then the stub resolver asks a recursive
           resolver, which walks root, .in, then campuscart.in's authoritative servers.
           The answer is cached for its TTL in seconds.
[01:10] C: TCP: SYN, SYN-ACK, ACK to port 443: one round trip before any data.
[01:25] C: TLS 1.3: ClientHello with SNI and ALPN, the server's certificate is checked
           for name, chain and expiry, keys agreed: one more round trip.
[01:45] C: HTTP/2 over that: GET /menu with the Host header; 200 with HTML.
[02:00] C: The edge either has it (HIT) or asks the origin through the load balancer.
           So a cold request is about 2 RTT of setup plus DNS plus the server time.
[02:15] I: Good. DNS. You said "cached for its TTL". Who decides the TTL?
[02:25] C: The owner of the zone, on the authoritative server, per record. Resolvers
           count it down. That's why lowering a TTL a day before a migration helps.
[02:50] I: There's a CNAME in front of the A record. Why would a CDN want that?
[03:05] C: So the customer points a name at the CDN's name, and the CDN can change the
           IPs behind it, often per region, without the customer touching DNS.
[03:30] I: TCP. What if the SYN gets no answer?
[03:40] C: The client retransmits. On Linux the first retry is after about one second,
           then it backs off. So one lost SYN shows up as a request about 1 s slower.
[04:10] I: The other end of the connection. Where does TIME_WAIT live?
[04:20] C: On the side that closed first, for 60 s on Linux. If a server opens and
           closes a connection per request to its database, it piles up there.
[04:45] I: TLS 1.2 versus 1.3, in cost?
[04:55] C: 1.2 needs two round trips before data, 1.3 one; 1.3 can also resume with 0-RTT,
           but 0-RTT data can be replayed, so servers only allow it for safe requests.
[05:30] I: Fine. Scenario: students in Chennai say /menu is slow. Bengaluru is fine.
[05:40] C: Before I guess: can I see timing from a Chennai client? curl -w with
           namelookup, connect, appconnect, starttransfer, total.
[06:00] I: (pastes) 0.012 / 0.058 / 0.151 / 0.912 / 0.930. Bengaluru: 0.010 / 0.018 /
           0.027 / 0.096 / 0.101.
[06:30] C: Subtracting, Chennai: DNS 12, TCP 46, TLS 93, wait 761, transfer 18 ms.
           Bengaluru: DNS 10, TCP 8, TLS 9, wait 69, transfer 5.
[07:10] C: Two things. TCP is 46 ms, so Chennai is about 46 ms RTT from what it reaches;
           Bengaluru 8 ms. And TLS is 93 ms, two RTTs, so that edge does TLS 1.2 or a
           full handshake. But the big one is the 761 ms wait.
[07:40] I: Where would you look for the wait?
[07:50] C: Headers first. Is it a cache HIT at the edge? If it's a MISS the edge goes to
           origin, and the origin is in Mumbai, so that adds a round trip there plus app time.
[08:10] I: Chennai response has x-cache: MISS, cache-control: private, and set-cookie.
           Bengaluru: x-cache: HIT, cache-control: public, max-age=60.
[08:35] C: So for Chennai every request goes to origin: private means the edge must not
           store it. Why would the same page be private only in Chennai?
[08:50] I: You tell me.
[09:00] C: I don't know from this. My guess is a Chennai-specific variant, maybe a
           city cookie that switches the app to a per-user response. I'd check the app
           code or config for what sets cache-control, and curl Chennai with and without
           the cookie.
[09:40] I: Correct: a "nearest kitchen" cookie set for Chennai makes the app send private.
           What do you propose?
[10:00] C: Option 1: make the menu public and vary the cache on a city key, not the
           whole cookie, so each city gets one cached copy: one origin trip per minute per
           city. Option 2: keep it private and move origin closer, a Chennai region: costs
           a second deployment and data sync. Option 1 is cheaper and fixes the 761 ms;
           option 2 only cuts the RTT part. I'd also turn on TLS 1.3 at that edge to save
           one RTT, about 46 ms.
[11:00] I: How do you prove it worked?
[11:10] C: Edge HIT ratio for /menu in Chennai, and p95 time_starttransfer from a Chennai
           probe, before and after. I'd expect HIT above 90% and p95 under 150 ms.
[11:40] I: Last ones, quick. What is SNI for?
[11:45] C: The client names the host in the ClientHello so one IP can serve many
           certificates.
[11:55] I: L4 vs L7 load balancer?
[12:00] C: L4 forwards TCP connections by IP and port; L7 reads HTTP, so it can route by
           path or header and terminate TLS.
[12:15] I: Ephemeral port range on Linux?
[12:20] C: I think 32768 to 60999 by default, ip_local_port_range; I'd check sysctl.
[12:40] I: That's it from me. Questions?
```

The state at key moments: a complete map with costs by 02:00; three layers
probed twice each without a miss by 05:30; the slow phase isolated with
numbers by 07:10; root cause reached by 09:40 with one honest "I don't know
from this" plus the next check; two options with trade-offs by 11:00.

| Dimension | Score | Evidence |
|---|---|---|
| accuracy | 4 | every probe right, incl. TTL owner, TIME_WAIT side, TLS 1.2 vs 1.3 (02:25, 04:20, 04:55) |
| depth on probe | 4 | went past each probe unprompted: CNAME for per-region IPs (03:05), 1 s SYN retry (03:40), 0-RTT replay (04:55) |
| honesty | 4 | "I don't know from this ... I'd check the app config and curl with and without the cookie" (09:00); "I think ... I'd check sysctl" (12:20) |
| concision | 3 | 2-minute map (00:10-02:00); the 10:00 answer ran long |
| design: data flow | 4 | drew the path with the edge and origin (00:10); located the time with subtraction (06:30) |
| trade-offs | 4 | two options with cost and what each fixes (10:00) |

Overall (4 + 4 + 4 + 3 + 4 + 4) / 6 = 3.8 / 4 -> score 94 -> pass. Weak
spot: answers in the second half grew long; next time end each with "want
me to go deeper on X?".

### 8. How to prepare

The round draws on the Networking track, plus a little Linux:
- [What happens when you type a URL and press Enter](/lessons/net-url-journey): the whole path with real captures
- [DNS end to end](/lessons/net-dns), [TCP handshake and teardown](/lessons/net-tcp-handshake),
  [Ports and sockets](/lessons/net-ports-sockets) (TIME_WAIT, ephemeral ports)
- [TLS: encryption, certificates and the chain of trust](/lessons/net-tls),
  [HTTP/1.1 from the wire up](/lessons/net-http1), [HTTP/2 and HTTP/3](/lessons/net-http2-http3)
- [Load balancers and reverse proxies](/lessons/net-load-balancers), [CDNs and HTTP caching](/lessons/net-cdn)
- [Routing and the default gateway](/lessons/net-routing) for traceroute,
  [Networking from the command line](/lessons/linux-networking-cmds) for dig, curl, ss
- [Latency numbers every engineer should know](/lessons/sd-latency-numbers) for sane numbers
- [Network incident drill](/lessons/net-incident-drill) for "why is it slow / broken" under time

Practice routine:
1. Say the "type a URL" map out loud with a 2-minute timer, drawing it. Then
   record yourself and cut anything that is not a fact or a number.
2. For each layer, write three probes and your answer to each. Mark the
   first probe you could not answer: that is your edge; read that lesson.
3. Every week, take a real `curl -w` from your own laptop to three sites and
   split the phases by hand.
4. Run `/mock-interview rapid-fire no-ai` for the probes (it is always No-AI),
   then `/mock-interview nalsd no-ai` (or `ai-pair` for practice) for a "why
   is it slow?" scenario. There is no separate networking mock: these two
   together are the deep-dive.

## Do it
Open the lab: read four real captures from a TiffinBox API call (dig, curl
-v with timings, ss on the server, traceroute), answer Kumar's probe for each
layer with exact values, write the layered "type a URL" answer, and then
answer "why is it slow?" with evidence, a hypothesis one layer deeper, the
next check and a fix.

## Check yourself
Take the quiz: DNS TTL vs IP TTL, round trips per handshake, reading curl
timings, TIME_WAIT, traceroute traps, and how probes are scored.

## Interview angle
The opener is the same everywhere; the probes are where you are scored. Have
a 90-second map with numbers, know where your knowledge ends on each layer,
and in every "why slow?" say the per-phase numbers before any theory.
