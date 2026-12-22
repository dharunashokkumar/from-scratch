---
id: cloud-dns-route53
title: DNS in the cloud with Route 53
track: cloud
level: 2
minutes: 45
prerequisites: [net-dns, cloud-load-balancers-autoscaling]
skills: [route53-hosted-zones, dns-record-types, route53-alias-records, dns-ttl, route53-routing-policies, route53-health-checks, dns-delegation]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Ravi's shop now runs behind a load balancer called `shop-alb`. Its address is
an ugly name like `shop-alb-1.ap-south-1.elb.amazonaws.com`, and its IP
addresses change whenever AWS feels like it. Customers will type
`shop.example.in`. Something must turn that friendly name into the load
balancer's current addresses, survive changes, send 10% of users to a new
version, and stop sending people to a dead server. That something is DNS, and
in AWS it is **Route 53**. DNS mistakes cause some of the most famous outages
("it's always DNS"), and interviews ask: "why can't I put a CNAME at the
apex?", "what is an alias record?", "I changed the record, why do some users
still hit the old server?", "how would you do a canary or a failover with DNS?".

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of finding a shop's address in a big Indian
city before smartphones. You ask your **society watchman** (the resolver). He
keeps a **notebook of answers**, and next to each one he writes "valid for 5
minutes" (TTL). If the answer is in his notebook and still valid, he tells you
at once. If not, he phones the **national enquiry office** (root), which only
says "for anything ending in .in, call the .in office". The **.in office**
(the TLD) says "for shop.example.in, the official address book is kept by these
four people" (the NS records, which Ravi set at his **registrar**, the office
where he bought the name). Those four people work at **Route 53**, holding
**Ravi's own address book** (the hosted zone). They read the line for
`shop.example.in` and answer. The watchman writes it in his notebook with its
expiry time and tells you.

The names in this lesson are made up. `shop.example.in` stands for the name that Ravi bought, and to
keep the picture short, `.in` sends you straight to his address book. A real shop would buy a name
like `ravishop.in`. A name with one more part has one more stop: `.in` knows only the servers of
`example.in`, and those send you on to the address book of `shop`.

- resolver = the society watchman (asks around for you, caches answers)
- cache + TTL = his notebook with "valid for N seconds" next to each answer
- root servers = national enquiry office (knows who runs .in, .com ...)
- TLD servers = the .in office (knows which name servers hold shop.example.in)
- registrar = the office where Ravi bought the name; holds the NS pointer (Cloudflare, GoDaddy, Route 53 Domains)
- DNS host / authoritative server = whoever keeps the official address book (here Route 53)
- hosted zone = Ravi's address book for shop.example.in (all its records)
- public hosted zone = the address book anyone on the internet can read
- private hosted zone = an address book only the people inside one VPC can read
- A / AAAA record = "this name lives at this IPv4 / IPv6 address"
- CNAME record = a nickname note: "for api, ask for www instead" (not allowed on the top line)
- alias record = Route 53's own trick: it looks up the AWS resource itself and answers with real IPs (allowed on the top line)
- apex = the top line of the book, the bare name shop.example.in
- MX / TXT / NS records = "post goes to this mail server" / a free text note (proofs, SPF) / "who keeps this book"
- routing policy = rules the address book follows when one name has several answers
- health check = a guard who checks every 30 s that the shop's gate is open

The record types and routing policies you will use:

```
record / policy   plain meaning                              consequence
----------------  -----------------------------------------  -----------------------------------------
A                 name -> IPv4 address                       203.0.113.10
AAAA              name -> IPv6 address                       2001:db8::10
CNAME             name -> another name                       not at apex; no other records on that name
alias (A/AAAA)    name -> AWS resource (ALB, CloudFront, S3) Route 53 answers with the resource's IPs;
                                                             works at apex; free queries; no TTL you set
MX                mail for the domain -> mail server         10 mail.example.in
TXT               free text                                  domain proofs, SPF, DKIM
NS                which servers are authoritative            set at the registrar to delegate the zone

simple            one answer (one or more values)            no health checks per value
weighted          split by weight (90/10)                    canary, blue/green, gradual moves
latency           answer from the region with lowest latency Mumbai users -> ap-south-1
failover          primary while healthy, else secondary      needs a health check on the primary
geolocation       answer by the user's country/continent     India -> Mumbai, EU -> Frankfurt; legal rules
```

🎬 **What resolving shop.example.in does, step by step.** Ravi's zone has
`www.shop.example.in A 203.0.113.10 TTL 300`. Anu's phone uses her Wi-Fi's
resolver, whose cache is empty at 10:00:00.

```
time / event                                   state after it
---------------------------------------------  ------------------------------------------------------
10:00:00 phone: "www.shop.example.in A?"       question sent to the resolver; resolver cache: empty
         resolver -> root server               root: "I don't know; .in is served by these servers"
                                               (resolver caches the .in NS for 2 days)
         resolver -> .in TLD server            .in: "shop.example.in? ask ns-2048.awsdns-64.com ... (4 NS)"
                                               (these came from the NS Ravi set at his registrar)
         resolver -> Route 53 ns-2048...       Route 53 reads hosted zone shop.example.in:
                                               "www.shop.example.in A 203.0.113.10, TTL 300"
         resolver -> phone                     phone connects to 203.0.113.10
                                               resolver cache: www -> 203.0.113.10, expires 10:05:00
10:01:00 Ravi UPSERTs www -> 203.0.113.50      Route 53 answers 203.0.113.50 to NEW questions
                                               resolver cache: STILL 203.0.113.10 (240 s left)
10:03:00 phone asks again                      cache hit, 120 s left -> 203.0.113.10 (old server!)
                                               Route 53 is not asked at all
10:04:59 laptop on same Wi-Fi asks             cache hit, 1 s left -> 203.0.113.10
10:05:00 cache entry expires                   resolver cache: www gone
10:05:30 phone asks again                      cache miss -> resolver asks Route 53 (the .in NS
                                               answer is still cached, so it skips root and .in)
                                               Route 53: 203.0.113.50, TTL 300
                                               cache: www -> 203.0.113.50, expires 10:10:30
10:05:30 phone connects to 203.0.113.50        new server finally gets this user
```

What if Ravi had moved the server without lowering the TTL first, and his TTL
was 86400 (one day)? Some users would keep going to the old IP for up to a
whole day, so the old server must stay up until the longest TTL has passed.

## Learn

### 1. DNS recap in cloud words

You met DNS in the networking track. Three roles matter in the cloud:

1. **Registrar**: where you buy the domain (`shop.example.in`) for a year at
   a time. It tells the TLD (`.in`) which **name servers** are authoritative.
2. **DNS host (authoritative)**: the servers holding your records and
   answering questions. Route 53 is one; Cloudflare DNS is another.
3. **Resolver**: the server your phone or VPC asks. It walks root -> TLD ->
   authoritative and caches each answer for its TTL. Inside a VPC the resolver
   is at the VPC base address + 2 (for `10.0.0.0/16` that is `10.0.0.2`).

Registrar and DNS host can be different companies. A very common setup:
domain bought at GoDaddy or Cloudflare, DNS hosted in Route 53. You do it in
three steps:

1. Create a public hosted zone in Route 53.
2. Copy its four NS names.
3. At the registrar, choose "custom nameservers" and paste the four names.

Until step 3 is done, the internet never asks Route 53 about your domain, no
matter how perfect your records are.

### 2. Hosted zones: public and private

A **hosted zone** is the container of records for one domain. Creating one
in the lab (real output from the fake AWS):

```
$ aws route53 create-hosted-zone --name shop.example.in --caller-reference shop-1 \
    --hosted-zone-config Comment="Ravi shop public zone" \
    --query '{id:HostedZone.Id,name:HostedZone.Name,private:HostedZone.Config.PrivateZone,ns:DelegationSet.NameServers}'
{
    "id": "/hostedzone/HAVNMHBTGJWBH6XEVTSACH",
    "name": "shop.example.in.",
    "private": false,
    "ns": [
        "ns-2048.awsdns-64.com",
        "ns-2049.awsdns-65.net",
        "ns-2050.awsdns-66.org",
        "ns-2051.awsdns-67.co.uk"
    ]
}
```

1. The trailing dot in `shop.example.in.` means "fully qualified, ends at the
   root". Route 53 always stores names with it.
2. The `caller-reference` is any unique string; it stops a retried request
   from creating two zones.
3. The four `ns` values are what goes into the registrar. Real Route 53 gives
   four servers on four different TLDs (`.com`, `.net`, `.org`, `.co.uk`) so a
   problem in one TLD cannot take your domain down.
4. The zone id changes every time. In scripts, look it up by name:
   `aws route53 list-hosted-zones --query "HostedZones[?Name=='shop.example.in.'].Id" --output text`.

A new zone already holds two records:

```
$ aws route53 list-resource-record-sets --hosted-zone-id "$Z" --query 'ResourceRecordSets[].[Name,Type,TTL]' --output text
shop.example.in.	NS	172800
shop.example.in.	SOA	900
```

A **private hosted zone** (`--vpc VPCRegion=ap-south-1,VPCId=...`) answers
only for resolvers inside the VPCs you attach. Ravi can name his database
`db.shop.internal` for his servers without anyone on the internet seeing it.

### 3. Records: changing them with a change batch

Route 53 has no "edit" button in the API. You send a **change batch**: a JSON
list of changes, each `CREATE`, `DELETE` or `UPSERT` (create or replace). A
batch is applied all-or-nothing.

1. Write the batch:

   ```json
   {"Comment": "www A record",
    "Changes": [{"Action": "CREATE", "ResourceRecordSet": {
      "Name": "www.shop.example.in", "Type": "A", "TTL": 300,
      "ResourceRecords": [{"Value": "203.0.113.10"}]}}]}
   ```

2. Send it:

   ```
   $ aws route53 change-resource-record-sets --hosted-zone-id "$Z" --change-batch file:///lab/dns/www.json
   {
       "ChangeInfo": {
           "Id": "/change/C2682N5HXP0BZ4",
           "Status": "INSYNC",
           "SubmittedAt": "2026-12-21T15:28:39.968192+00:00"
       }
   }
   ```

   On real Route 53 the status is `PENDING` first and becomes `INSYNC` when
   all Route 53 servers have the change (usually under a minute). The fake AWS
   says `INSYNC` at once.
3. `CREATE` on a record that exists fails, which protects you from silently
   overwriting:

   ```
   aws: [ERROR]: An error occurred (InvalidChangeBatch) when calling the ChangeResourceRecordSets operation: Tried to create resource record set [name='www.shop.example.in.', type='A'] but it already exists
   ```

   Use `UPSERT` when you mean "set it to this".

### 4. CNAME, the apex problem and alias records

A **CNAME** says "this name is another name". `api.shop.example.in CNAME
www.shop.example.in` is fine. But the DNS standard says a name with a CNAME
may have **no other records**. The apex `shop.example.in` must have NS and
SOA records, so a CNAME there is forbidden. Real Route 53 rejects it with
"RRSet of type CNAME with DNS name shop.example.in. is not permitted at apex".
(Honest note: the fake AWS in the lab accepts it, so do not trust the lab on
this one rule.)

An **alias record** is Route 53's answer. It is an `A` (or `AAAA`) record
whose target is an AWS resource: a load balancer, CloudFront, an S3 website,
API Gateway, or another record in the zone. When a question comes, Route 53
itself looks up the resource's current IPs and answers with them. So:

1. It works at the apex (it is an A record, not a CNAME).
2. When AWS changes the ALB's IPs, your answer follows automatically.
3. You set no TTL; Route 53 uses the target's TTL (60 s for an ALB).
4. Queries to alias records that point to AWS resources are free.

Building one for Ravi's ALB:

```
$ aws elbv2 describe-load-balancers --names shop-alb --query 'LoadBalancers[0].[DNSName,CanonicalHostedZoneId]' --output text
shop-alb-1.ap-south-1.elb.amazonaws.com	Z2P70J7EXAMPLE
```

The batch uses both values (the `HostedZoneId` here is the **ALB's** zone,
not yours):

```json
{"Changes": [{"Action": "CREATE", "ResourceRecordSet": {
   "Name": "shop.example.in", "Type": "A",
   "AliasTarget": {"HostedZoneId": "Z2P70J7EXAMPLE",
                   "DNSName": "shop-alb-1.ap-south-1.elb.amazonaws.com",
                   "EvaluateTargetHealth": true}}]}
```

`EvaluateTargetHealth: true` means: if the ALB has no healthy targets, treat
this record as unhealthy (useful with failover routing).

### 5. TTL: the caching trade-off

| TTL | Good | Bad |
|---|---|---|
| long (3600-86400 s) | fewer queries, faster for users, lower cost | changes take hours to reach everyone |
| short (30-60 s) | changes and failovers spread fast | more queries (Route 53 bills per million), a little slower |

The migration habit:

1. A day (at least one old TTL) before the move, lower the TTL to 60.
2. Wait until the old TTL has passed everywhere.
3. Change the record. Within about 60 s nearly everyone has the new answer.
4. Keep the old server up a while (some resolvers ignore TTLs).
5. Raise the TTL again.

Lowering the TTL in the lab with `UPSERT`:

```
$ aws route53 list-resource-record-sets --hosted-zone-id "$Z" \
    --query "ResourceRecordSets[?Name=='www.shop.example.in.'].[Name,Type,TTL,ResourceRecords[0].Value]" --output text
www.shop.example.in.	A	60	203.0.113.10
```

Negative answers are cached too: if someone asked for a name before you
created it, the "does not exist" answer is kept for the SOA's negative TTL.

### 6. Routing policies and health checks

When one name has several records with a `SetIdentifier`, Route 53 picks
the answer by **policy**:

1. **Weighted**: each record gets a weight; the share is weight / total.
   Ravi's canary: `blue` 90 -> v1 `203.0.113.10`, `green` 10 -> v2
   `203.0.113.20`. About 10% of resolvers get v2. Raise green step by step
   (25, 50, 100); set it to 0 to roll back instantly (well, within the TTL).
2. **Latency**: one record per region; Route 53 answers with the region
   that has the lowest measured latency from the user's resolver.
3. **Failover**: a `PRIMARY` record with a health check and a `SECONDARY`.
   While the primary is healthy everyone gets it; when its health check fails,
   everyone gets the secondary (for example a static "we'll be back" page in S3).
4. **Geolocation**: by the user's country or continent; for legal rules or
   languages. Always add a `Default` record for countries you did not list.
5. **Simple**: one record, no health checks.

A **health check** is Route 53 calling your endpoint from many locations
(for example HTTPS `www.shop.example.in:443/health` every 30 s, unhealthy
after 3 failures). Real output from the lab's fake AWS:

```
$ aws route53 create-health-check --caller-reference hc1 \
    --health-check-config Type=HTTPS,FullyQualifiedDomainName=www.shop.example.in,Port=443,ResourcePath=/health,RequestInterval=30,FailureThreshold=3 \
    --query 'HealthCheck.[Id,HealthCheckConfig.Type,HealthCheckConfig.ResourcePath]' --output text
d9d6d870-3eb9-44bb-afd6-8f6196431a13	HTTPS	/health
```

The fake AWS stores the health check but never calls anything; on real AWS
it would start probing at once (and costs a small monthly fee per check).

Here is the whole zone after the lab, with the weighted pair (real output):

```
$ aws route53 list-resource-record-sets --hosted-zone-id "$Z" \
    --query 'ResourceRecordSets[].[Name,Type,TTL,SetIdentifier,Weight,AliasTarget.DNSName]' --output table
---------------------------------------------------------------------------------------------------------
|                                        ListResourceRecordSets                                         |
+----------------------+--------+---------+--------+-------+--------------------------------------------+
|  shop.example.in.    |  A     |  None   |  None  |  None |  shop-alb-1.ap-south-1.elb.amazonaws.com   |
|  shop.example.in.    |  NS    |  172800 |  None  |  None |  None                                      |
|  shop.example.in.    |  SOA   |  900    |  None  |  None |  None                                      |
|  api.shop.example.in.|  CNAME |  300    |  None  |  None |  None                                      |
|  app.shop.example.in.|  A     |  60     |  blue  |  90   |  None                                      |
|  app.shop.example.in.|  A     |  60     |  green |  10   |  None                                      |
|  www.shop.example.in.|  A     |  300    |  None  |  None |  None                                      |
+----------------------+--------+---------+--------+-------+--------------------------------------------+
```

Read it row by row: the apex is an alias (no TTL, target = ALB), `api` is a
CNAME, `app` has two weighted rows, `www` a plain A record.

### 7. Why DNS is a blunt tool for traffic shifting

DNS decides per **resolver**, not per request. One big ISP resolver may
serve thousands of users the same cached answer, so a 90/10 split is rough,
and clients that cache longer than the TTL (old Java apps, some browsers)
keep the old answer. For precise canaries use load balancer weighted target
groups; use DNS for region-level moves and failover.

| AWS | Azure | GCP | Others |
|---|---|---|---|
| Route 53 hosted zone | Azure DNS zone | Cloud DNS managed zone | Cloudflare DNS zone |
| Route 53 routing policies | Azure Traffic Manager | Cloud DNS routing policies | Cloudflare Load Balancing |
| private hosted zone | Azure Private DNS zone | Cloud DNS private zone | - |
| alias record | alias record set | (CNAME flattening style) | CNAME flattening |
| Route 53 Domains (registrar) | App Service Domains | Cloud Domains | Cloudflare Registrar |

Cost: a hosted zone is a small monthly fee and queries are billed per
million (alias queries to AWS resources are free). Check the Route 53 pricing
page for the current numbers.

## Do it
Open the lab: you will create the public zone `shop.example.in`, add an A
record and a CNAME, point the apex at the load balancer with an alias,
build a 90/10 weighted canary, lower a TTL with UPSERT and list every record
with `--query`, then work out what a cached client sees during the old TTL.

## Check yourself
Take the quiz: record types, the apex rule, alias vs CNAME, TTL and caching,
routing policies, registrar vs DNS host.

## Interview angle
Expect "walk me through what happens when I type shop.example.in", "why
can't I CNAME the apex and what do you do instead?", "I changed the record but
users still hit the old server" and "design a failover for the shop with
Route 53". Interviewers listen for: resolver -> root -> TLD -> authoritative,
NS delegation at the registrar, TTL caching and lowering it before a move,
alias records for AWS targets, and health checks behind failover routing.
