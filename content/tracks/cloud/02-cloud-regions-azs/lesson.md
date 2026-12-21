---
id: cloud-regions-azs
title: Regions, Availability Zones and edge locations
track: cloud
level: 0
minutes: 35
prerequisites: [cloud-what-is-cloud]
skills: [aws-regions, availability-zones, multi-az, data-residency, failure-domains, rto-rpo]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"Where does your app actually run?" is not a trick question. In the cloud the
answer is always "in this **region**, spread over these **Availability
Zones**", and it decides how fast users in Chennai see your page, whether
you are allowed to store a customer's payment data there at all, how much you
pay, and whether one data-centre power cut takes your whole product down.
Every system-design and SRE interview asks some version of "how do you make
this highly available?", and the first honest answer starts with AZs.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a big bank with branches in many cities.

The bank has a **cluster of branches in Mumbai** and another cluster in
Hyderabad, Singapore, Frankfurt, and so on. Inside the Mumbai cluster there
are **three branch buildings in three different parts of the city**:
Andheri, Thane and Navi Mumbai. Each building has its **own power line, its
own generator and its own flood barrier**, so a flood in Andheri does not
switch off Thane. The three buildings are joined by a **private, very fast
road**, so moving a file between them takes minutes, not hours.

A careful bank keeps **a copy of every ledger in two buildings**. When
Andheri floods, Thane keeps serving customers. A careless bank keeps the only
ledger in Andheri and closes for the day.

All over the country the bank also has small **ATMs and kiosks** in malls and
stations. They do not hold your account, they just hand out cash fast,
close to you.

And the **Reserve Bank** has a rule: some records (payment data) must stay
in India. So the bank cannot keep them in its Singapore cluster, however cheap
that is.

Now map each word:

- region = one city cluster (ap-south-1 = Mumbai, ap-south-2 = Hyderabad)
- Availability Zone (AZ) = one branch building with its own power, cooling and network (one or more real data centres)
- AZ name (ap-south-1a) = the label on YOUR copy of the city map
- AZ ID (aps1-az1) = the building's real street address, the same for every customer
- private fast road = the low-latency links between AZs in a region
- edge location = an ATM: a small site near users that caches and serves content (CloudFront CDN, Route 53 DNS)
- Multi-AZ = keeping copies of the ledger in two or more buildings
- failure domain = "what goes down together" (a building, a whole city)
- latency = travel time from the customer to the branch
- data residency = the Reserve Bank's rule about where records may be kept
- VPC = the bank's private network inside one city cluster (covers all its buildings)
- subnet = one room range inside ONE building (never spans two)

How far a failure spreads, and what protects you:

```
failure                 example                          what survives it
----------------------  -------------------------------  -----------------------------------------
one server dies         disk or host hardware fault      a second server (any AZ); auto-recovery
one AZ goes down        power or cooling failure in 1a   copies in 1b / 1c (Multi-AZ)
whole region impaired   big network or control problem   a copy in another region (multi-region)
you delete it           "rm -rf", bad Terraform apply    backups / versioning (any number of AZs
                                                         will not save you from yourself)

choice                  cost                             protects against
single AZ               cheapest, simplest               nothing beyond one server
multi-AZ (2-3 AZs)      a bit more + cross-AZ traffic    one building failing  <- the normal default
multi-region            much more cost and complexity    a whole region failing, far-away users
```

🎬 **What happens during an AZ failure, step by step.** Ravi's shop runs in
region ap-south-1 with one app copy in each of two AZs. Anu's notes API runs
in one AZ only.

```
event                                         state after it
--------------------------------------------  ----------------------------------------------------
create shop-vpc 10.0.0.0/16 (ap-south-1)      VPC exists in the region, stretches over 1a, 1b, 1c
create subnet shop-a 10.0.1.0/24 in 1a        shop-a: building 1a only (aps1-az1)
create subnet shop-b 10.0.2.0/24 in 1b        shop-b: building 1b only (aps1-az3)
start shop copy 1 in shop-a, copy 2 in shop-b load balancer sends 50% to each copy
Anu: notes API only in notes-app-a (1c)       notes: 100% of traffic to one copy in 1c

10:00 power fails in ap-south-1a              shop copy 1: DOWN.  shop copy 2: up
10:00 + 10 s load balancer health check       copy 1 fails check -> taken out of rotation
                                              shop: 100% traffic to copy 2 in 1b. Customers OK.
                                              notes (in 1c): not affected, still up
11:30 power fails in ap-south-1c instead      notes: its ONLY copy is in 1c -> notes API DOWN
                                              shop: copies in 1a and 1b -> not affected
12:15 1c is back                              notes up again after 45 minutes of outage (its RTO)
fix: add notes-app-b in another AZ            next 1c failure -> notes keeps running
whole region ap-south-1 impaired              shop DOWN and notes DOWN: both live only in Mumbai.
                                              Only a copy in another region would survive.
                                              (This is where the step-by-step stops: no AZ is left.)
```

What if Ravi puts both copies of his app in ap-south-1a "because it was the
default"? He pays for two servers but gets the safety of one: the first power
cut in that one building takes the whole shop offline.

## Learn

### 1. Region: a geographic area you choose

A **region** is a separate geographic area, such as `ap-south-1` (Mumbai),
`ap-south-2` (Hyderabad), `us-east-1` (North Virginia) or `eu-central-1`
(Frankfurt). AWS runs more than 30 of them (check the AWS "Global
Infrastructure" page for today's count). Three facts:

1. **You pick the region for almost every resource.** A VM, a database or a
   VPC lives in exactly one region. The CLI uses your default region unless
   you pass `--region`.
2. **Regions are isolated from each other.** A problem in Mumbai does not
   touch Frankfurt. Data does not move between regions unless you copy it.
3. **A few services are global**: IAM (users and policies, lesson 4), Route 53
   (DNS) and CloudFront (CDN). S3 bucket **names** are global, but each bucket's
   data lives in one region.

Reading a region name: `ap-south-1` = area (Asia Pacific) + direction
(south) + number. Some regions are **opt-in**: in the lab you saw
`"OptInStatus": "not-opted-in"` for `ap-south-2`, which means an account must
switch it on before using it.

### 2. Availability Zone: a separate building (or several) inside a region

An **Availability Zone** is one or more data centres with **independent
power, cooling and networking**, physically apart from the other AZs in the
same region (far enough that one flood or fire does not hit two), yet close
enough for very low latency between them (single-digit milliseconds).
Mumbai has three. Ask the API:

```
$ aws ec2 describe-availability-zones \
    --query "AvailabilityZones[].[ZoneName,ZoneId,State]" --output table
------------------------------------------
|        DescribeAvailabilityZones       |
+-------------+------------+-------------+
|  ap-south-1a|  aps1-az1  |  available  |
|  ap-south-1b|  aps1-az3  |  available  |
|  ap-south-1c|  aps1-az2  |  available  |
+-------------+------------+-------------+
```

Look closely: `ap-south-1b` is `aps1-az3`, not `aps1-az2`.

### 3. AZ names vs AZ IDs

1. The **name** (`ap-south-1a`) is a label on your account's map. AWS has
   historically shuffled names per account so that everyone choosing "a" did
   not all land in the same building.
2. The **ID** (`aps1-az1`) names the physical location and is the same in
   every account.
3. So if your account's `ap-south-1a` and a partner account's `ap-south-1a`
   must be in the same building (for example for lowest latency between two
   companies' systems), compare **IDs**, never names.

```
$ aws ec2 describe-availability-zones --zone-names ap-south-1b \
    --query "AvailabilityZones[0].ZoneId" --output text
aps1-az3
```

### 4. Edge locations: close to users, but not where your app runs

**Edge locations** (points of presence) are hundreds of small sites in many
cities, far more than regions. They run the **CDN** (CloudFront caches your
images and pages near users, see networking lesson `net-cdn`), **DNS**
(Route 53 answers from the nearest edge) and some security services. You do
not put your database or VM there. Think "ATM, not branch".

### 5. Building across AZs, walked through

The rule: **a VPC belongs to one region and covers all its AZs; a subnet
lives in exactly one AZ.** So "spread over two AZs" really means "put
subnets in two AZs and run a copy in each". Every output below is from the lab.

1. Create the VPC (region-wide):

   ```
   $ aws ec2 create-vpc --cidr-block 10.0.0.0/16 \
       --tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=shop-vpc}]'
   (prints the new VPC as JSON; then look it up by its tag)
   $ aws ec2 describe-vpcs --filters Name=tag:Name,Values=shop-vpc \
       --query "Vpcs[0].[VpcId,CidrBlock,State]" --output text
   vpc-fe84ee1e9b521c418	10.0.0.0/16	available
   ```

2. Put one subnet in `ap-south-1a` and one in `ap-south-1b`:

   ```
   $ aws ec2 create-subnet --vpc-id $VPC --cidr-block 10.0.1.0/24 --availability-zone ap-south-1a \
       --tag-specifications 'ResourceType=subnet,Tags=[{Key=Name,Value=shop-a}]' \
       --query "Subnet.[SubnetId,AvailabilityZone,AvailabilityZoneId,AvailableIpAddressCount]" --output text
   subnet-f19b9faaff0230009	ap-south-1a	aps1-az1	251
   ```

   A `/24` has 256 addresses but shows **251** free: AWS reserves 5 in every
   subnet (network address, VPC router, DNS, one for future use, broadcast).

3. Check where everything is, by **tag**, never by remembering ids (ids
   change every time you rebuild):

   ```
   $ aws ec2 describe-subnets --filters Name=vpc-id,Values=$VPC \
       --query "Subnets[].[Tags[?Key=='Name']|[0].Value,CidrBlock,AvailabilityZone,AvailabilityZoneId]" \
       --output table
   ------------------------------------------------------
   |                   DescribeSubnets                  |
   +--------+---------------+---------------+-----------+
   |  shop-a|  10.0.1.0/24  |  ap-south-1a  |  aps1-az1 |
   |  shop-b|  10.0.2.0/24  |  ap-south-1b  |  aps1-az3 |
   +--------+---------------+---------------+-----------+
   ```

4. Mistakes the API refuses (real output):

   ```
   --availability-zone ap-south-1d   -> InvalidParameterValue: Value (ap-south-1d) for parameter
                                        availabilityZone is invalid. (Mumbai has a, b, c only)
   --cidr-block 10.9.1.0/24          -> InvalidSubnet.Range: The CIDR '10.9.1.0/24' is invalid.
                                        (it is outside the VPC's 10.0.0.0/16)
   ```

### 6. Why multi-AZ is the default for anything important

An AZ is a **failure domain**: things inside it can fail together. One copy
of your app in each of two or three AZs, behind a load balancer (lesson 12),
means one building's failure removes only part of your capacity. Managed
services do this for you when you ask: RDS **Multi-AZ** keeps a synchronous
standby database in a second AZ and fails over to it automatically (lesson 13).

Two costs to know: you run more copies, and **traffic between AZs is billed
per GB** (small, but it adds up for chatty services). Traffic inside one AZ on
private IPs is free. Check the EC2 pricing page "Data transfer" section.

### 7. Picking a region: four questions, in order

1. **Data residency and law.** Where may this data live? In India, the RBI's
   2018 rule on payment system data says it must be stored only in India.
   The Digital Personal Data Protection Act, 2023 allows sending personal
   data abroad except to countries the government restricts, and sector
   regulators can be stricter. Ask the legal or compliance team; never guess.
2. **Latency to users.** Users in Chennai and Delhi get much faster responses
   from Mumbai or Hyderabad than from Virginia (light in fibre needs time:
   India to the US east coast and back is well over 200 ms).
3. **Service availability.** New services and instance types reach big
   regions (`us-east-1`) first. Check the "AWS services by region" list.
4. **Price.** The same VM costs different amounts in different regions.
   Compare on the pricing page for your exact size, and say "about".

For Ravi (Indian customers, Indian payments): `ap-south-1`, with
`ap-south-2` as the disaster-recovery region.

### 8. RTO and RPO in one breath

- **RTO** (Recovery Time Objective): how long you may be down. "Back within
  15 minutes."
- **RPO** (Recovery Point Objective): how much data you may lose, measured in
  time. "At most 5 minutes of orders."

Single-AZ with nightly backups might give RTO of hours and RPO of a day.
Multi-AZ RDS gives RTO of a minute or two and RPO near zero for an AZ failure.
Surviving a **region** failure needs copies in a second region, which costs
more; choose it when the business really needs it.

### 9. The same ideas in Azure and GCP

| Idea | AWS | Azure | GCP |
|---|---|---|---|
| Geographic area | region `ap-south-1` | region `Central India` | region `asia-south1` |
| Separate building(s) | AZ `ap-south-1a` | availability zone `1`, `2`, `3` | zone `asia-south1-a` |
| Paired DR region | you choose | region pairs (e.g. Central India and South India) | you choose |
| Edge / CDN | CloudFront edge locations | Azure Front Door edge | Cloud CDN edge |

### 10. What the fake AWS does not do

The lab's fake AWS stores regions, AZs, VPCs and subnets exactly like the
real API, but nothing ever fails, so you cannot cause a real AZ outage; the
failure in the trace above is something you reason about. In the lab every
account sees the same name-to-ID mapping (`1a`=`az1`, `1b`=`az3`, `1c`=`az2`);
in a real account it can differ, which is the whole reason to check.

## Do it
Open the lab. You will list Mumbai's AZs and find a zone ID, build `shop-vpc`
with subnets in two AZs, find out where Anu's database subnet secretly lives,
decide what survives an `ap-south-1a` failure, and give Anu's single-AZ API a
second home.

## Check yourself
Take the quiz: region vs AZ vs edge, which resources are global, AZ IDs,
choosing a region, RTO and RPO, and the scope of a subnet.

## Interview angle
"How would you make this service highly available?" starts with: "run at
least two copies in different AZs behind a load balancer, with a Multi-AZ
database". Then the interviewer pushes: what about a region failure (multi-
region, cost, RTO/RPO), where is the data allowed to live (residency), and
what does cross-AZ traffic cost. Saying "a subnet is in one AZ" and "compare
AZ IDs, not names" marks you as someone who has done it for real.
