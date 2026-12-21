# Interview questions: DNS end to end

### Q: What happens, step by step, when my laptop resolves www.example.com with nothing cached?
**Mode:** no-ai

The app calls getaddrinfo. The C library reads /etc/nsswitch.conf; with `hosts: files dns` it checks /etc/hosts first, then sends a query to the server in /etc/resolv.conf. On Ubuntu that is the systemd-resolved stub at 127.0.0.53, which forwards to the configured recursive resolver, say the office or ISP resolver. The recursive resolver, with an empty cache, asks a root server, which replies with a referral to the .com servers. It asks a .com server, which refers it to the NS records for example.com. It asks one of those authoritative servers and gets the A record with the aa flag and a TTL. The resolver caches every answer and referral for its TTL and returns the result to the stub. The next lookup for any .com name skips the root, and a repeat of this name is answered from cache. I can replay the whole walk with `dig +trace www.example.com`.

**Follow-ups:**
- Recursive vs iterative query? : The stub asks recursively for a final answer; the resolver asks iteratively and follows referrals.
- Why does the root not get overloaded? : Resolvers cache the TLD NS records for days, and the 13 root identities are anycast from many sites.
- Where does a browser cache fit in? : Browsers and some runtimes keep their own short cache before the OS one.

### Q: Name the DNS record types you use as a DevOps engineer and what each is for. (Campus round)
**Mode:** no-ai

A maps a name to an IPv4 address, AAAA to IPv6. CNAME makes one name an alias of another, for example pointing www at a load balancer's hostname; it cannot coexist with other records, so not at the apex. MX lists mail servers with a preference, lower first. TXT carries text such as SPF policies and domain-ownership verification tokens. NS delegates a zone to its authoritative servers, and SOA describes the zone: primary server, serial and the negative-caching time. PTR maps an IP back to a name, used by mail servers and logs. SRV gives a host and port for a service, used by SIP, LDAP and some service discovery. CAA restricts which certificate authorities may issue certificates for the domain. I check any of them with `dig TYPE name`, for example `dig MX example.com +short`.

**Follow-ups:**
- Where do PTR records live? : In the reverse zone under in-addr.arpa (IPv4) or ip6.arpa (IPv6), controlled by whoever owns the IP block.
- What does MX 10 vs MX 20 mean? : Senders try the lower preference value first.

### Q: Users in one office say app.example.com is down; everyone else is fine. Walk me through it.
**Mode:** no-ai

Since it is location-specific, I suspect the office's resolver or path first. From an affected machine: `getent hosts app.example.com` to see what the OS gives the app, then `dig app.example.com` to see the configured resolver's answer and its status. I compare with `dig @1.1.1.1 app.example.com` and with the authoritative server itself (`dig @<ns> app.example.com`, NS from `dig NS example.com`). If the office resolver returns the old IP with a high remaining TTL, it is stale cache, perhaps from a recent migration; if SERVFAIL, the resolver cannot reach upstream or fails DNSSEC validation; if NXDOMAIN while authoritative says NOERROR, a negative answer is cached or a split-horizon zone in the office is missing the record. If DNS is correct everywhere, I move on: `curl -v` to the IP, then routing and firewall from that office.

**Follow-ups:**
- How do you clear the cache? : Flush on the resolver the office uses (for systemd-resolved, `resolvectl flush-caches` locally); otherwise wait out the TTL.
- What is split-horizon DNS? : The same name answers differently for internal and external clients.

### Q: We are migrating our API to a new cloud. How do you handle DNS so the cutover is quick and reversible?
**Mode:** no-ai

Check the current TTL with `dig api.example.com` against the authoritative server. At least one full old TTL before the cutover, lower it to something like 60 seconds, so every resolver's cached copy expires on the short TTL. Keep the old environment running. At cutover, change the record, verify on the authoritative servers and a few public resolvers, and watch traffic shift on both sides. Some clients ignore TTLs (long-running JVMs with an infinite DNS cache, pooled connections that never re-resolve), so old traffic tails off over hours, not seconds; I keep the old side alive until it is near zero. Rolling back is the same record change, fast because the TTL is still low. After a stable period I raise the TTL again to reduce query load and dependence on the DNS provider.

**Follow-ups:**
- Why not leave TTL at 60 forever? : More queries, more latency on cache misses, and a provider outage hurts sooner.
- What about negative caching during the move? : Do not query the new name before it exists, or NXDOMAIN may stick for the SOA's negative TTL.

### Q: An AI assistant gave this debugging advice for "curl to db.internal works on one host but the app gets the wrong IP". Review it.
**Mode:** ai-pair

```text
1. Run: dig db.internal
   dig uses the same resolution path as your application (/etc/hosts, then DNS),
   so if dig shows the right IP, the app gets the right IP.
2. If the IP is still wrong, add a CNAME at the zone apex:
   internal.  IN CNAME  db-new.internal.
3. Run: systemctl restart systemd-resolved  to flush DNS everywhere.
```

Step 1 is wrong: dig speaks DNS directly to the server in /etc/resolv.conf and ignores /etc/hosts and nsswitch. The app uses getaddrinfo, which follows nsswitch, so I would compare `getent hosts db.internal` with `dig db.internal`; a difference usually means a stale /etc/hosts line or another NSS source. Step 2 is invalid: a CNAME cannot sit at the apex because the apex holds SOA and NS, and it would not even fix db.internal; the right change is the A record (or a CNAME) for db.internal itself. Step 3 only clears the local stub cache on that one host, not "everywhere": upstream resolvers keep their copies until the TTL runs out, and an application with its own DNS cache (the JVM, for example) needs a restart or a cache setting. I verify with getent on the host, dig against the authoritative server, and the app's own logs of the IP it connects to.

**Follow-ups:**
- How do you see systemd-resolved's upstream servers? : `resolvectl status`.
- How would you check what IP the app actually connected to? : `ss -tnp` for the process, or the app's logs.

### Q: Why is it "always DNS"? Give a few failure modes you would look for in an outage.
**Mode:** no-ai

DNS sits in front of almost every connection, it is cached in many layers with different lifetimes, and failures surface as generic connect or timeout errors. Failure modes I look for: a bad change at the authoritative provider (wrong record, broken zone push) that takes a domain offline; recursive resolvers overloaded or unreachable, returning SERVFAIL or timing out, which in Kubernetes often shows as CoreDNS saturation; an expired domain or a wrong NS delegation at the registrar; DNSSEC signature expiry making validating resolvers return SERVFAIL; a stale record cached with a long TTL after a migration; a cached NXDOMAIN; and firewalls that allow UDP 53 but block TCP 53, so only large answers fail. My first commands are `dig +short name`, `dig @<authoritative> name`, `dig +trace name`, and checking the status and TTL fields.

**Follow-ups:**
- How do you see resolver latency in Kubernetes? : CoreDNS metrics and logs; also check the pod's /etc/resolv.conf search list and ndots, which multiply queries.
- What does SERVFAIL tell you? : The resolver could not get a valid answer; the name may be fine at the authority.
