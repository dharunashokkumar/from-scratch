---
id: net-dns
title: DNS end to end
track: networking
level: 1
minutes: 70
prerequisites: [net-tcp-udp]
skills: [dns, dns-records, dns-resolution, dns-ttl, dig, getent, resolv-conf]
interview_modes: [no-ai, ai-pair]
---

## Why it matters

Before a client can open a TCP connection it needs an IP address, and DNS (Domain Name System) is where it gets one. When DNS breaks, everything that depends on names breaks with it, and the error messages rarely say "DNS". That is why SREs joke "it's always DNS". Migrations, certificate issuance, email delivery and Kubernetes service discovery all depend on records and TTLs you will set or debug.

## Picture

![diagram](diagram.d2)

Follow the numbers: the laptop asks one recursive resolver, and the resolver walks down from the root to `.com` to the domain's own server, then caches the answer. The second query at the bottom is answered from cache with no walk at all.

## 💡 Understand it simply

🏠 **Real-life picture.** You want to visit someone, but you only know their name, not their house address. You go to the enquiry counter at your local post office. The clerk there does all the running around for you: the clerk asks the national head office, which only knows which state office to ask; the state office only knows which district office keeps the register; the district office has the real register and reads out the address. The clerk writes the answer in a notebook with a "valid till" time, so the next person who asks the same thing gets it straight from the notebook.

A domain name is read right to left, from big to small, like an address: `www.example.com.` is "the `www` entry, in the `example` register, in the `com` state, under the national root (the last dot)".

- your own diary = `/etc/hosts` (checked first; if the name is there, nobody is asked)
- you handing your question to the counter = the stub resolver (inside your machine; it asks one server and waits)
- the enquiry counter clerk = the recursive resolver (ISP, office, 1.1.1.1; does the running around, keeps the notebook)
- the clerk's notebook = the cache
- the "valid till" stamp on each note = the TTL (time to live, in seconds; the page is torn out when it reaches 0)
- the national head office = a root server (knows only who runs each top-level domain like `com`)
- the state office = a TLD server for `com` (knows only which servers hold each `.com` register)
- the district office with the real register = the authoritative server for `example.com` (the only one whose word is final)
- "not here, go to that office, here is its address" = a referral (NS records, plus glue addresses)
- the address slip = an A record (IPv4) or AAAA record (IPv6)
- "this person is listed under another name, look that up" = a CNAME
- "no such person in our register" = NXDOMAIN (the clerk notes this too, for a while)

Kinds of reply the clerk can get or give:

```
reply            plain meaning                                 consequence
-----            -------------                                 -----------
answer (aa)      the register office itself says it            final; cache it for its TTL
answer (no aa)   the clerk read it from the notebook           same data; TTL shown is time left
referral         "not here, ask these offices"                 clerk goes one level down
NXDOMAIN         "no such name"                                cached for the zone's negative TTL (SOA)
NODATA           name exists, but not this type (no AAAA)      status NOERROR with empty answer; cached
SERVFAIL         clerk could not get a valid answer            problem in the chain, not the name
REFUSED          "I do not serve you"                          wrong server, or you are not allowed
tc (truncated)   answer too big for one UDP packet             ask again over TCP port 53
```

🎬 **What the system does, step by step**

Trace 1: cold cache. Laptop 192.168.1.20 looks up `www.example.com`. The office resolver is 198.51.100.53. Addresses are shown as each host sees them (the home router's NAT rewrites the laptop's source on the way out, see lesson net-nat).

```
event                                            state after it
-----                                            --------------
t=0     app: getaddrinfo("www.example.com")      libc reads /etc/nsswitch.conf: "hosts: files dns"
        check /etc/hosts                         no line for www.example.com -> try dns
        stub 127.0.0.53 (systemd-resolved)       its cache is empty -> forward upstream
 q1     192.168.1.20:41234 -> 198.51.100.53:53   UDP  id=0x1a2b  flags: rd  Q: www.example.com A
        resolver looks in its cache              only root hints: a.root-servers.net = 198.41.0.4 ...
 q2     198.51.100.53:50111 -> 198.41.0.4:53     id=0x7c01  flags: (no rd)  Q: www.example.com A
 r2     root replies: NOERROR, ANSWER 0, no aa   AUTHORITY:  com. 172800 NS a.gtld-servers.net. (+12 more)
                                                 ADDITIONAL: a.gtld-servers.net. 172800 A 192.5.6.30
        resolver cache                           + com. NS ...                      TTL 172800 (2 days)
                                                 + a.gtld-servers.net A 192.5.6.30  TTL 172800
 q3     198.51.100.53:50112 -> 192.5.6.30:53     Q: www.example.com A
 r3     .com replies: referral, no aa            AUTHORITY:  example.com. 172800 NS ns1.example.com.
                                                             example.com. 172800 NS ns2.example.com.
                                                 ADDITIONAL (glue): ns1.example.com. 172800 A 203.0.113.53
                                                                    ns2.example.com. 172800 A 203.0.113.54
        resolver cache                           + example.com NS, ns1/ns2 addresses  TTL 172800
 q4     198.51.100.53:50113 -> 203.0.113.53:53   Q: www.example.com A
 r4     ns1 replies: NOERROR, flags: qr aa       ANSWER: www.example.com. 300 IN A 203.0.113.10
        resolver cache                           + www.example.com A 203.0.113.10   TTL 300 (gone at t=300)
 r1     198.51.100.53:53 -> 192.168.1.20:41234   id=0x1a2b  flags: qr rd ra (no aa)  A 203.0.113.10 TTL 300
        stub cache                               + www.example.com A 203.0.113.10 (300 s)
        app                                      gets 203.0.113.10, now opens TCP to 203.0.113.10:443
```

Trace 2: warm cache, expiry and a negative answer, all on the same resolver.

```
event                                            state after it
-----                                            --------------
t=60    laptop 192.168.1.21: A www.example.com?  resolver cache hit: 300 - 60 = 240 s left
 r      198.51.100.53 -> 192.168.1.21            ANSWER: www.example.com. 240 IN A 203.0.113.10
                                                 0 packets to root, .com or ns1
t=120   A mail.example.com? (never asked)        no entry for mail, but example.com NS is cached
                                                 (172800 - 120 = 172680 s left) -> skip root and .com
 q      198.51.100.53 -> 203.0.113.53:53         one query, straight to ns1
 r      ns1: aa                                  mail.example.com. 300 IN A 203.0.113.25 (cached until t=420)
t=300   www.example.com entry reaches 0          entry removed from the notebook
t=301   A www.example.com? again                 cache miss for www; example.com NS still cached
 q/r    resolver <-> 203.0.113.53                fresh A 203.0.113.10, TTL 300 (now gone at t=601)
t=310   A nope.example.com?                      cache miss -> ask ns1
 r      ns1: NXDOMAIN, ANSWER 0                  AUTHORITY: example.com. 3600 SOA ns1.example.com.
                                                   hostmaster.example.com. 2026122101 7200 3600 1209600 300
        resolver: negative cache                 "nope.example.com does not exist" for
                                                 min(SOA TTL 3600, SOA minimum 300) = 300 s -> until t=610
t=400   admin creates nope.example.com A record  ns1 now knows it
t=405   A nope.example.com?                      resolver still answers NXDOMAIN from its notebook
t=611   A nope.example.com?                      negative entry gone -> asks ns1 -> gets the new A record
```

If the admin changes `www` to 203.0.113.20 at t=100, this resolver keeps handing out 203.0.113.10 until t=300, because it never asks again before the TTL runs out. With a TTL of 86400 that wait would be a whole day.

## Learn

### Words you need first

- **IP address**: the number a computer needs to send packets, like `203.0.113.10`.
- **Domain name**: a human name like `www.example.com`. DNS turns names into IP addresses (and a few other kinds of data).
- **Record**: one line of DNS data: name, TTL, class (`IN`, for internet), type, value. Example: `www.example.com. 300 IN A 203.0.113.10`.
- **Zone**: the set of records one party manages, such as everything under `example.com`.
- **Resolver**: a program that asks questions. **Server**: a program that answers them. Some do both.

### Names and the hierarchy

A **domain name** like `www.example.com.` is read right to left. The final dot is the **root**. Below it are **top-level domains** (TLDs) such as `com`, `org`, `in`. Below those are domains people register, like `example.com`, and inside them any names the owner creates, like `www`.

Each level **delegates** the level below to other servers with **NS** (name server) records. The root servers know who runs `com`; the `com` servers know who runs `example.com`; the servers for `example.com` are **authoritative**: they hold the real records. There are 13 root server names (`a.root-servers.net` to `m.root-servers.net`), each served from many locations by anycast (the same IP address announced from many places, so you reach the nearest copy).

**Glue records.** If `example.com` is served by `ns1.example.com`, there is a chicken-and-egg problem: to find the address of `ns1.example.com` you would have to ask the `example.com` servers, which is the thing you are trying to find. So the `.com` zone also stores the address of `ns1.example.com` and returns it in the ADDITIONAL section of its referral. These addresses are called **glue**.

### Who asks whom

| Piece | Where it runs | What it does |
|---|---|---|
| Stub resolver | inside your machine (libc, systemd-resolved) | asks one server, accepts the answer |
| Recursive resolver | ISP, office, 1.1.1.1, 8.8.8.8, a VPC resolver | walks the hierarchy for you, caches results |
| Authoritative server | run by the domain owner or their DNS provider | answers only for its own zones |

The stub sends a **recursive** query ("give me the final answer"; the `rd`, recursion desired, flag is set). The recursive resolver sends **iterative** queries: the root replies with a **referral** ("ask the com servers, here they are"), `com` refers it to `example.com`'s servers, and those return the answer.

### Step by step: one cold lookup

This is trace 1 above, in words.

1. Your program (a browser, `curl`, a Python app) calls the C library function `getaddrinfo("www.example.com")`. Programs do not speak DNS themselves.
2. The library reads `/etc/nsswitch.conf`. The line `hosts: files dns` means "look in `/etc/hosts` first, then ask DNS".
3. `/etc/hosts` has no line for the name, so the library sends a DNS query to the server listed in `/etc/resolv.conf`. On Ubuntu that is `127.0.0.53`, the local **systemd-resolved** stub. Its cache is empty, so it forwards the query to the real recursive resolver, here 198.51.100.53, over UDP to port 53, from a random high source port (41234) and with a random 16-bit query **id** (0x1a2b). The reply must match both, which makes faked replies harder.
4. The recursive resolver has nothing cached except its **root hints**: a built-in list of the 13 root server names and addresses. It asks a root server, 198.41.0.4.
5. The root does not know `www.example.com`. It returns a referral: NS records for `com.` with TTL 172800 (2 days), plus the glue address 192.5.6.30 for `a.gtld-servers.net`. The `aa` (authoritative answer) flag is not set, because this is not the final answer.
6. The resolver caches the referral and asks 192.5.6.30, a `.com` server.
7. `.com` returns another referral: `example.com. NS ns1.example.com.` and `ns2.example.com.`, with glue addresses 203.0.113.53 and 203.0.113.54.
8. The resolver asks 203.0.113.53. That server is authoritative for `example.com`, so it answers with `aa` set: `www.example.com. 300 IN A 203.0.113.10`.
9. The resolver caches every record it learned, each with its own TTL, and replies to the stub with `qr rd ra` (a response, recursion was desired, recursion is available). No `aa`, because the resolver is not the owner of the data.
10. The stub caches it too and hands 203.0.113.10 to `getaddrinfo`, which returns it to your program. Only now can the program open a TCP connection.

In a packet capture you may see the resolver send the root only `com.`, not the full name: this is **QNAME minimisation** (RFC 9156), which leaks less of your query. The referrals are the same.

### What is inside a DNS message

Queries and replies have the same layout:

| Part | What it holds |
|---|---|
| Header | id (matches reply to query), flags (`qr` reply, `aa`, `tc`, `rd`, `ra`), status code, four counts |
| QUESTION | the name and type asked, for example `www.example.com. IN A` |
| ANSWER | records that answer the question |
| AUTHORITY | NS records in a referral, or the SOA record in a negative answer |
| ADDITIONAL | helpful extras: glue addresses, and the EDNS "OPT" record |

So you can tell the three kinds of reply apart by where the records are: an **answer** has records in ANSWER; a **referral** has an empty ANSWER and NS records in AUTHORITY; a **negative** reply has an empty ANSWER and an SOA in AUTHORITY.

### Caching and TTL

Every record carries a **TTL** (time to live) in seconds. Resolvers keep the answer that long, counting down. A cached answer is fast, but it also means a change you make is not seen until old copies expire.

Worked example: the A record has TTL 300. A resolver fetched it at 10:00:00. At 10:01:00 it answers with TTL 240; at 10:04:59 with TTL 1; at 10:05:00 the entry is gone and the next question goes to the authoritative server again. Different resolvers fetched it at different times, so across the world old copies disappear at different moments, but none should live longer than 300 s after you change it.

**Planning a migration with numbers.** The record `api.example.com` has TTL 86400 (one day) and you will switch it on Tuesday at 10:00.

1. Monday 09:00 or earlier: lower the TTL to 60. Copies fetched before this still live up to 86400 s, so they are all gone by Tuesday 09:00.
2. Tuesday 10:00: change the IP. Every cached copy now has at most 60 s left.
3. By 10:01 well-behaved resolvers ask again and get the new IP. Keep the old servers running: some clients cache longer than the TTL.
4. A few days later, raise the TTL back to 3600 or more.

**Negative caching.** "This name does not exist" (NXDOMAIN) is also cached. The authoritative server puts the zone's **SOA** (start of authority) record in the AUTHORITY section, and resolvers cache the negative answer for the smaller of the SOA record's own TTL and the SOA's last field (the "minimum"). In trace 2 that is min(3600, 300) = 300 s. If you query a name before you create it, resolvers can keep saying "does not exist" for that long after you add it.

### Record types you must know

| Type | Holds | Example |
|---|---|---|
| A | IPv4 address | `app.example.com. 300 IN A 203.0.113.10` |
| AAAA | IPv6 address | `app.example.com. 300 IN AAAA 2001:db8::10` |
| CNAME | alias to another name | `www.example.com. CNAME app.example.com.` |
| MX | mail server, with preference (lower wins) | `example.com. MX 10 mail.example.com.` |
| TXT | free text: SPF, domain verification | `"v=spf1 -all"` |
| NS | which servers are authoritative | `example.com. NS ns1.example.net.` |
| SOA | zone info: primary server, serial, negative TTL | one per zone |
| PTR | reverse: IP to name | `10.113.0.203.in-addr.arpa. PTR app.example.com.` |
| SRV | service location: priority, weight, port, host | `_sip._tcp.example.com.` |
| CAA | which CAs may issue certificates for the domain | `0 issue "letsencrypt.org"` |

A CNAME cannot sit next to other records at the same name, so you cannot put one at the zone apex (`example.com` itself), which always has SOA and NS. Many DNS providers offer a vendor feature (ALIAS, ANAME, CNAME flattening) for that.

When a resolver meets a CNAME, it follows it: asking for `www.example.com` A, it gets `www CNAME app.example.com.`, then looks up `app.example.com` A, and returns both lines. Each line keeps its own TTL.

Reading an SOA value, field by field: `ns1.example.com. hostmaster.example.com. 2026122101 7200 3600 1209600 300` is the primary server, the admin mailbox (the first dot stands for @, so hostmaster@example.com), the serial (bump it on every change so secondary servers know to copy the zone again), refresh 7200 s, retry 3600 s and expire 1209600 s (how often and for how long secondary servers sync), and minimum 300 s (used for negative caching).

### On a Linux machine

Your program does not talk DNS itself; it calls the C library (`getaddrinfo`), which follows `/etc/nsswitch.conf`:

```
hosts: files dns
```

`files` means `/etc/hosts` first; `dns` means ask the servers in `/etc/resolv.conf`. On Ubuntu, `resolv.conf` usually looks like this:

```
nameserver 127.0.0.53
options edns0 trust-ad
```

`127.0.0.53` is the local stub run by **systemd-resolved**, which forwards to the real resolvers. See them with `resolvectl status` (trimmed):

```
Link 2 (eth0)
    Current Scopes: DNS
Current DNS Server: 198.51.100.53
       DNS Servers: 198.51.100.53
```

That last line is the recursive resolver (often handed out by DHCP). `resolvectl flush-caches` empties the local stub's cache only; it does nothing to the upstream resolver's cache. In containers there is often no systemd-resolved: Docker writes its own `/etc/resolv.conf` with the upstream servers directly.

Two tools, two paths: `getent hosts name` follows nsswitch (sees `/etc/hosts`), so it shows what your app gets; `dig` talks DNS straight to a server and ignores both.

### Reading dig, line by line

```
$ dig www.example.com
; <<>> DiG 9.18.x <<>> www.example.com
;; Got answer:
;; ->>HEADER<<- opcode: QUERY, status: NOERROR, id: 43842
;; flags: qr rd ra; QUERY: 1, ANSWER: 2, AUTHORITY: 0, ADDITIONAL: 1

;; OPT PSEUDOSECTION:
; EDNS: version: 0, flags:; udp: 65494
;; QUESTION SECTION:
;www.example.com.            IN  A

;; ANSWER SECTION:
www.example.com.     300   IN  CNAME  app.example.com.
app.example.com.     300   IN  A      203.0.113.10

;; Query time: 24 msec
;; SERVER: 127.0.0.53#53(127.0.0.53) (UDP)
```

- `status: NOERROR`: the lookup worked. Other values: `NXDOMAIN` (name does not exist), `SERVFAIL` (the resolver failed: upstream down, DNSSEC check failed), `REFUSED` (this server will not answer you). An empty answer with NOERROR is called NODATA: the name exists, the type does not.
- `id: 43842`: the random query id; the reply carries the same one.
- `flags`: `qr` is a response, `rd` recursion desired, `ra` recursion available, `aa` authoritative answer, `tc` truncated. No `aa` here, so this came from a resolver (maybe its cache), not from the owner.
- `QUERY: 1, ANSWER: 2, AUTHORITY: 0, ADDITIONAL: 1`: how many records are in each section. The one additional record is the EDNS OPT record shown in the pseudosection.
- `udp: 65494`: the biggest UDP reply the answering side says it can handle (EDNS). systemd-resolved's stub advertises this large value; dig itself and most internet resolvers use 1232.
- QUESTION: what was asked: the name, class `IN`, type `A`.
- ANSWER: two records. The number after the name is the TTL left in seconds. The CNAME was followed to its target.
- `Query time`: how long the reply took. 0-2 ms usually means a cache hit nearby; tens or hundreds of ms means a real walk.
- `SERVER`: who answered, and over UDP or TCP.

Useful forms: `dig +short name` (answer only), `dig @1.1.1.1 name` (ask a specific server), `dig MX example.com`, `dig -x 203.0.113.10` (reverse), `dig +noall +answer name` (only the answer lines), `dig +tcp name` (force TCP), `dig +trace name` (do the walk yourself from the root).

### Reading dig +trace

`dig +trace` does what the recursive resolver does, from your own machine, and prints each step (trimmed; sizes and times vary):

```
.                 518400  IN  NS  a.root-servers.net.
...
;; Received 525 bytes from 127.0.0.53#53(127.0.0.53) in 0 ms

com.              172800  IN  NS  a.gtld-servers.net.
...
;; Received 1170 bytes from 198.41.0.4#53(a.root-servers.net) in 20 ms

example.com.      172800  IN  NS  ns1.example.com.
example.com.      172800  IN  NS  ns2.example.com.
;; Received 180 bytes from 192.5.6.30#53(a.gtld-servers.net) in 32 ms

www.example.com.  300     IN  A   203.0.113.10
;; Received 60 bytes from 203.0.113.53#53(ns1.example.com) in 41 ms
```

Read each block as "these records came from this server": your local resolver gave the root list, a root server gave the `com` referral, a `.com` server gave the `example.com` referral, and the authoritative server gave the answer. If the trace stops after block 3 with a timeout, the authoritative servers are unreachable or broken. Real output also shows DNSSEC lines (DS, RRSIG); you can ignore them for now.

### UDP first, TCP when needed

DNS queries go to port **53**, normally over UDP: one small packet each way, no handshake. If an answer is too big, the server sets the `tc` flag and the client retries over **TCP** port 53. EDNS lets UDP carry bigger answers (1232 bytes is the common safe size). Zone transfers (copying a whole zone to a secondary server) always use TCP. A firewall that allows only UDP 53 causes strange failures for large answers, for example a TXT record with long SPF or verification strings.

### Troubleshooting DNS

| Symptom | Command | What you might see | Meaning |
|---|---|---|---|
| `curl: (6) Could not resolve host` | `getent hosts name` | nothing printed | neither `/etc/hosts` nor DNS gave an address |
| same | `dig name` | `status: NXDOMAIN` | the name does not exist (typo, record missing, negative cache) |
| same | `dig name` | `status: SERVFAIL` | the resolver failed; try `dig @1.1.1.1 name` and `dig +trace name` |
| same | `dig name` | "timed out", "no servers could be reached" | cannot reach the resolver: check `/etc/resolv.conf`, firewall, network |
| app uses old IP, `dig` shows new | `getent hosts name` | old IP | stale line in `/etc/hosts`, or an app-level cache |
| some users get old IP | `dig @their-resolver name` | old IP, large TTL left | stale cache; wait for the TTL or flush that resolver |
| new name says "does not exist" | `dig SOA example.com` | last SOA field, e.g. 300 | NXDOMAIN cached before you created it; wait that long |
| big TXT record fails | `dig +tcp TXT name` | works over TCP, fails without | TCP 53 or large UDP blocked somewhere |
| works outside, wrong inside office | `dig @<auth NS> name` vs local | different answers | split-horizon DNS (internal view) missing or stale |

### Why "it's always DNS"

Typical outages: a bad record or config pushed to an authoritative provider; an overloaded resolver fleet returning SERVFAIL; an expired domain or wrong NS delegation; a cached NXDOMAIN; a one-day TTL on a record you must change in an emergency. In Kubernetes every Service gets a name like `api.prod.svc.cluster.local`, served by CoreDNS, so pods fail in the same ways (covered in the Kubernetes track).

### Common mistakes

- Testing with `dig` and concluding "DNS is fine" while the app reads a stale `/etc/hosts` entry. Use `getent hosts` too.
- Changing an IP without lowering the TTL first.
- Confusing NXDOMAIN (name missing) with NODATA (name exists, no record of that type).
- Forgetting the trailing dot in zone files, which turns `example.com` into `example.com.example.com.`.
- Thinking `resolvectl flush-caches` clears the cache "everywhere". It clears only your machine's stub.

## Do it

Open the lab for this lesson. You will run your own DNS server (dnsmasq) for a fake `lab` zone, query A, AAAA, CNAME, MX, TXT, SRV and PTR records with `dig`, read TTLs and status codes, prove that `dig` and `getent` can disagree because of `/etc/hosts`, and (with internet) trace a real lookup from the root servers.

## Check yourself

Take the quiz: record types, status codes, TTL planning and a "dig says one thing, the app does another" scenario.

## Interview angle

- Walk through resolving `www.example.com` from a cold cache: stub, recursive, root, TLD, authoritative, caching.
- Record types and when to use each; why no CNAME at the apex; what MX preference means.
- TTL strategy for a migration, and negative caching.
- Debugging: `dig` vs `getent`, `dig @server`, `dig +trace`, reading NXDOMAIN vs SERVFAIL vs NODATA.
- UDP vs TCP for DNS and what breaks when TCP 53 is blocked.

**No-AI rounds**: draw the resolution path and name every record type from memory. **AI-pair rounds**: assistants often mix up which tool reads `/etc/hosts` or suggest a CNAME at the apex; catch it.
