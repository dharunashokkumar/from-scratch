### Q: Walk me through what happens when a user types shop.example.in into a browser, assuming DNS is on Route 53.
**Mode:** no-ai

1. The browser and OS check their own caches. Miss.
2. The OS asks its configured **resolver** (ISP, 8.8.8.8, or the VPC resolver
   at base + 2 inside AWS).
3. On a cache miss, the resolver asks a **root server**, which refers it to
   the `.in` TLD servers.
4. The **.in TLD** server answers with the NS records for `example.in`
   (actually the delegation for `shop.example.in` or `example.in`, as set at
   the registrar): four Route 53 name servers like `ns-2048.awsdns-64.com`.
5. The resolver asks one of those **authoritative** Route 53 servers. Route 53
   reads the hosted zone; the apex is an alias to the ALB, so it looks up the
   ALB's current IPs and returns A records (TTL 60).
6. The resolver caches each answer for its TTL and returns the IPs. The
   browser opens TCP 443 to one of them, does TLS with SNI `shop.example.in`,
   and sends the HTTP request to the ALB.

**Follow-ups:**
- What changes on the second visit 30 seconds later? (Cache hits in browser/OS/resolver; no root/TLD/Route 53 queries.)
- Where does the TTL come from for an alias record? (From the target; 60 s for an ALB.)
- Inside a VPC, which resolver do instances use? (The Route 53 Resolver at the VPC CIDR base + 2, e.g. 10.0.0.2.)

### Q: Why can't you put a CNAME at the zone apex, and what do you use instead?
**Mode:** no-ai

RFC rules say a CNAME must be the only record on its name. The apex must have
NS and SOA records, so a CNAME there would break the zone; Route 53 rejects it.
For AWS targets use an **alias A/AAAA record**: Route 53 resolves the target
(ALB, CloudFront, S3 website, API Gateway) at query time and answers with its
IPs, so it works at the apex, follows IP changes and is free to query. Other
DNS hosts offer the same idea as "CNAME flattening" or ALIAS/ANAME records.
Never put the ALB's current IPs in a plain A record: they change.

**Follow-ups:**
- Can an alias point to a record in another account's zone? (It can point to AWS resources and records in the same hosted zone; for arbitrary external names you need a CNAME on a subdomain.)
- Is www allowed to be a CNAME? (Yes, it is not the apex; an alias is still nicer for AWS targets.)

### Q: You changed www to a new IP an hour ago, but some users still hit the old server. Why, and what do you do now and next time?
**Mode:** no-ai

Caching. Resolvers keep the old answer until its TTL ends; if the TTL was
86400, that can be a day. Some clients (JVM DNS cache, long-lived connection
pools, a few ISPs) keep answers even longer than the TTL. Also check the
change really applied (`INSYNC`, correct zone, no typo) and that you edited the
zone the registrar actually delegates to: `dig NS example.in` and `dig
@ns-2048.awsdns-64.com www.shop.example.in` show the authoritative answer
without caches.

Now: keep the old server running (or make it proxy to the new one) until the
old TTL has passed. Next time: lower the TTL to 60 at least one old-TTL before
the move, switch, then raise it again. For instant switching, keep DNS pointed
at a load balancer and change the targets behind it instead.

**Follow-ups:**
- How do you see the remaining TTL a resolver has? (dig against that resolver; the TTL field counts down.)
- What is negative caching? (A "no such name" answer is cached for the SOA's negative TTL, so creating a record right after someone asked for it can still look missing.)

### Q: Design DNS-based failover for the shop: primary in Mumbai, a static maintenance page if Mumbai is down.
**Mode:** no-ai

1. Route 53 health check: HTTPS `shop.example.in/health` on the Mumbai ALB,
   every 30 s, failure threshold 3, from several checker regions. The /health
   path should test the app's real dependencies lightly (database reachable).
2. Two records for `shop.example.in`, failover routing:
   - `PRIMARY`: alias to the Mumbai ALB, health check attached
     (or `EvaluateTargetHealth: true`).
   - `SECONDARY`: alias to a CloudFront distribution or an S3 static website
     with the maintenance page (or to a second region's ALB for active-passive).
3. Short TTLs (alias to ALB gives 60 s).
4. An alarm on the health check status so a human knows.

Expected failover time: about 90 s to detect (3 x 30 s) plus up to 60 s of TTL.
Test it by failing the health check on purpose in a game day.

**Follow-ups:**
- What if the health check endpoint is fine but the database is down? (Health check must reflect what users need; otherwise failover never triggers.)
- Active-active across two regions? (Latency or weighted routing with health checks on both; data replication is the hard part, not DNS.)

### Q: An AI assistant wrote this Terraform to point the apex at the load balancer. Review it.
**Mode:** ai-pair

```hcl
resource "aws_route53_record" "apex" {
  zone_id = aws_route53_zone.shop.zone_id
  name    = "shop.example.in"
  type    = "CNAME"
  ttl     = 86400
  records = [aws_lb.shop.dns_name]
}
```

Problems:
1. `CNAME` at the apex is not allowed; `terraform apply` fails with
   "RRSet of type CNAME ... is not permitted at apex".
2. Even on a subdomain, a 86400 s TTL means a day of stale answers after any
   change.
3. For an ALB the right tool is an alias record, which also follows the ALB's
   IP changes and is free to query.

Fix:

```hcl
resource "aws_route53_record" "apex" {
  zone_id = aws_route53_zone.shop.zone_id
  name    = "shop.example.in"
  type    = "A"
  alias {
    name                   = aws_lb.shop.dns_name
    zone_id                = aws_lb.shop.zone_id      # the ALB's zone, not ours
    evaluate_target_health = true
  }
}
```

(Add a matching `AAAA` alias if the ALB is dual-stack.) How I verify:
`terraform plan` shows type A with an alias block and no ttl/records;
`aws route53 list-resource-record-sets --query
"ResourceRecordSets[?Name=='shop.example.in.']"` shows `AliasTarget`; and
`dig @<one of the zone's NS> shop.example.in A` returns the ALB's IPs.

**Follow-ups:**
- The AI used zone_id = aws_route53_zone.shop.zone_id inside the alias block. What breaks? (The alias zone must be the target's canonical hosted zone, e.g. the ALB's; using your own zone makes Route 53 reject or mis-resolve it.)
- Why would you still set a TTL on www if it is a plain A record? (Plain records need one; aliases do not.)

### Q: Registrar vs DNS host: what is the difference, and why might they be different companies?
**Mode:** no-ai

The **registrar** sells you the right to the name and tells the TLD registry
which name servers are authoritative (the NS delegation). The **DNS host**
runs those name servers and answers queries from your records. Ravi might buy
the domain at Cloudflare or GoDaddy (price, existing account) but host DNS in
Route 53 for alias records, health checks, private zones and Terraform
alongside his AWS resources. He creates the hosted zone, copies its four NS
names, and sets them as custom name servers at the registrar. Lock the domain
at the registrar (transfer lock, 2FA): losing the registrar account loses the
whole domain, whatever DNS host you use.

**Follow-ups:**
- What happens if you delete and recreate the hosted zone? (It gets four NEW name servers; the registrar still points to the old ones, so the domain stops resolving until you update the NS.)
- What is DNSSEC in one line? (Signed records so resolvers can detect forged answers; needs a DS record at the registrar.)
