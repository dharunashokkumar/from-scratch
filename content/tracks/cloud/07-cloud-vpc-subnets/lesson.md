---
id: cloud-vpc-subnets
title: VPC and subnets - your own network in the cloud
track: cloud
level: 1
minutes: 40
prerequisites: [cloud-regions-azs]
skills: [vpc, subnet, cidr-planning, availability-zones, aws-reserved-ips, default-vpc]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Every server, database, load balancer and container you run in AWS gets a
private IP address from a network you design: the **VPC**. Get the plan right
and later lessons (internet access, firewalls, databases, Kubernetes) slot in
easily. Get it wrong (too small, overlapping with the office network, all in
one data center) and you rebuild everything, because a VPC's main range
cannot be changed after creation. "Design a VPC for a two-tier web app across
two AZs" is one of the most common cloud and DevOps interview questions, and
you already know the hard part from the Networking track: IP addresses and
CIDR.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A builder gives Ravi a big **gated township** on
land he owns inside the city of Mumbai. Nobody from outside can walk in; there
is no road to it at all yet. The township has **65,536 house numbers**
(10.0.0.0 to 10.0.255.255) to hand out. Ravi divides it into **blocks**. Each
block sits in **one area of the city** (say Andheri or Thane, far enough apart
that a flood in one does not reach the other) and owns a neat run of house
numbers, like "10.0.1.0 to 10.0.1.255". Some blocks will later get a **gate to
the main road** (public), others never will (private, for the money safe: the
database). In every block, **5 house numbers are kept by the society office**
and never given to residents.

- VPC = the whole gated township (your private, isolated network in one region)
- CIDR block of the VPC = the range of house numbers the township owns (`10.0.0.0/16` = 65,536 numbers)
- region = the city (`ap-south-1` = Mumbai); a VPC lives in exactly one city
- Availability Zone (AZ) = an area of the city with its own power and flood defences (`ap-south-1a`, `1b`)
- subnet = one block of the township: a smaller range (`10.0.1.0/24`) placed in exactly ONE area (AZ)
- public subnet = a block that will have a gate to the main road (a route to an internet gateway, next lesson)
- private subnet = a block with no road gate (database, internal services)
- reserved IPs = the 5 house numbers per block kept by the society office (network, router, DNS, spare, last)
- MapPublicIpOnLaunch = "every new resident in this block also gets a road-facing postbox number" (auto public IP)
- overlap = two blocks (or two townships you want to join) claiming the same house numbers: the postman cannot deliver
- default VPC = the sample township the builder already made in every city (`172.31.0.0/16`), handy for tests, not for real work

Block sizes you will use (AWS allows a VPC and subnets from /16 to /28):

```
prefix   addresses   usable in AWS (minus 5)   typical use
/16      65,536      -                         the whole VPC (biggest allowed)
/20       4,096      4,091                     default VPC subnets, big EKS subnets
/24         256        251                     a normal subnet (our shop)
/26          64         59                     small tier (bastion, NAT, endpoints)
/28          16         11                     smallest subnet AWS allows

Every subnet loses 5:  .0 network | .1 VPC router | .2 DNS | .3 reserved | last = broadcast
```

🎬 **What AWS does, step by step.** Region `ap-south-1`, account
`123456789012`, nothing of Ravi's exists yet (only the default VPC).

```
command / event                                     state after it
--------------------------------------------------  ---------------------------------------------
start                                               VPCs: default 172.31.0.0/16 (3 x /20, public)
create-vpc 10.0.0.0/16, Name=shop-vpc               shop-vpc: 65,536 numbers, 0 subnets,
                                                    1 route table (main) with "10.0.0.0/16 local"
                                                    no road: nothing in or out of the internet
create-subnet public-a 10.0.1.0/24 ap-south-1a      block 1: 10.0.1.0-255 in AZ a
                                                    reserved .0 .1 .2 .3 .255 -> free 251
create-subnet public-b 10.0.2.0/24 ap-south-1b      block 2: 10.0.2.0-255 in AZ b, free 251
create-subnet private-a 10.0.11.0/24 ap-south-1a    block 3: 10.0.11.0-255 in AZ a, free 251
create-subnet private-b 10.0.12.0/24 ap-south-1b    block 4: 10.0.12.0-255 in AZ b, free 251
                                                    used so far: 4 x 256 = 1,024 of 65,536
create-subnet 10.0.1.128/25                         REFUSED: InvalidSubnet.Conflict
                                                    (10.0.1.128-255 is already inside public-a)
create-subnet 10.1.0.0/24                           REFUSED: InvalidSubnet.Range
                                                    (10.1.x.x is outside the township 10.0.x.x)
modify-subnet-attribute public-a,b                  public-a, public-b: MapPublicIpOnLaunch = true
  --map-public-ip-on-launch                         private-a, private-b: still false
launch server in private-a (lesson 10)              it gets one free address (e.g. 10.0.11.37), free 250
... 250 more servers in private-a                   free 0
launch one more in private-a                        REFUSED: InsufficientFreeAddressesInSubnet
                                                    (stop: add a subnet or plan bigger next time)
```

What if you had put all four subnets in `ap-south-1a`? One AZ outage (power,
cooling, network in that area) would take down both the web tier and the
database at once, and "multi-AZ" would be only a word on the slide.

## Learn

### 1. What a VPC is

A **VPC** (Virtual Private Cloud) is a private network that AWS builds for
you inside one region. It is isolated: other customers' VPCs, and even your
own other VPCs, cannot reach it unless you connect them on purpose. You choose
its IPv4 range as a CIDR block, normally from the private ranges of RFC 1918
(`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`), between /16 and /28 in size.

A VPC spans **all Availability Zones** of its region. A **subnet** is a slice
of the VPC's range that lives in **exactly one AZ**. Every EC2 instance, RDS
database or load balancer node gets its private IP from a subnet.

Things that come free with a new VPC: a **main route table** with one route
(`10.0.0.0/16 -> local`, meaning every subnet can reach every other subnet in
the VPC), a default network ACL, a default security group, and DNS from the
AWS resolver at the `.2` address. Things that do **not** come with it: any path
to the internet. That is lesson 08.

### 2. CIDR planning in one page

You learned CIDR in the Networking track. Quick reminder: `/n` means the first
`n` bits are fixed, so a `/16` has 2^(32-16) = 65,536 addresses and a `/24`
has 256.

Ravi's plan for `shop-vpc`:

```
10.0.0.0/16      shop-vpc (65,536)
  10.0.1.0/24    public-a   ap-south-1a   load balancer, NAT gateway
  10.0.2.0/24    public-b   ap-south-1b   load balancer, NAT gateway
  10.0.11.0/24   private-a  ap-south-1a   app servers, Postgres primary
  10.0.12.0/24   private-b  ap-south-1b   app servers, Postgres standby
  10.0.3.0 - 10.0.10.255     free: room for public-c and more
  10.0.13.0 - 10.0.255.255   free: room for private-c, EKS pods, a data tier
```

Rules of thumb:

1. **Start big.** A /16 VPC costs nothing extra. Running out of IPs is a
   rebuild; unused IPs are free.
2. **Leave gaps** in the numbering so each tier can grow (`10.0.1-9` public,
   `10.0.11-19` private).
3. **One subnet per tier per AZ.** Two AZs at least; three for anything
   serious.
4. **Plan for containers.** EKS gives every pod a VPC IP, so Kubernetes
   subnets are often /20 or bigger.
5. **Never overlap** with any network you might connect later (section 7).

### 3. Subnets and Availability Zones

A subnet cannot stretch across AZs. So "highly available" in AWS means: the
same tier exists in two or three subnets, each in a different AZ, and a load
balancer or database failover moves traffic between them.

```
$ aws ec2 describe-availability-zones --query "AvailabilityZones[].[ZoneName,ZoneId,State]" --output table
------------------------------------------
|        DescribeAvailabilityZones       |
+-------------+------------+-------------+
|  ap-south-1a|  aps1-az1  |  available  |
|  ap-south-1b|  aps1-az3  |  available  |
|  ap-south-1c|  aps1-az2  |  available  |
+-------------+------------+-------------+
```

Notice `ap-south-1b` is `aps1-az3`. AWS shuffles the **names** per account so
that not everyone piles into "a". The **ZoneId** is the real physical
location. When two accounts must line up AZs (for example for low-latency
links), compare ZoneIds, not names.

### 4. The 5 reserved addresses

In every subnet AWS keeps five addresses. For `public-a` (`10.0.1.0/24`):

| Address | Used for |
|---|---|
| 10.0.1.0 | network address |
| 10.0.1.1 | the VPC router for this subnet (the default gateway) |
| 10.0.1.2 | the AWS DNS resolver (VPC base + 2) |
| 10.0.1.3 | reserved by AWS for future use |
| 10.0.1.255 | network broadcast (VPCs do not support broadcast, AWS keeps it anyway) |

So a /24 gives 256 - 5 = **251** usable addresses, from `10.0.1.4` to
`10.0.1.254`. AWS picks any free one for a new server unless you ask for a
specific address. The fake AWS reports the same number in `AvailableIpAddressCount`.

### 5. Walkthrough: build shop-vpc

1. Create the VPC with a Name tag (tags are how humans and scripts find it;
   ids are random):

   ```
   $ aws ec2 create-vpc --cidr-block 10.0.0.0/16 --tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=shop-vpc}]'
   {
       "Vpc": {
           "OwnerId": "123456789012",
           "InstanceTenancy": "default",
           "Ipv6CidrBlockAssociationSet": [],
           "CidrBlockAssociationSet": [
               {
                   "AssociationId": "vpc-cidr-assoc-68afbeacf10c3eaf4",
                   "CidrBlock": "10.0.0.0/16",
                   "CidrBlockState": {
                       "State": "associated"
                   }
               }
           ],
           "IsDefault": false,
           "Tags": [
               {
                   "Key": "Name",
                   "Value": "shop-vpc"
               }
           ],
           "VpcId": "vpc-73705d2810bfa7a68",
           "State": "available",
           "CidrBlock": "10.0.0.0/16",
           "DhcpOptionsId": "default"
       }
   }
   ```

2. Look the id up by tag, never copy it by hand into scripts:

   ```
   $ VPC=$(aws ec2 describe-vpcs --filters Name=tag:Name,Values=shop-vpc --query 'Vpcs[0].VpcId' --output text)
   ```

3. Create a subnet in a chosen AZ:

   ```
   $ aws ec2 create-subnet --vpc-id $VPC --cidr-block 10.0.1.0/24 --availability-zone ap-south-1a --tag-specifications 'ResourceType=subnet,Tags=[{Key=Name,Value=public-a}]'
   {
       "Subnet": {
           "AvailabilityZoneId": "aps1-az1",
           ...
           "SubnetId": "subnet-b4d9f994e72b81e16",
           "State": "available",
           "VpcId": "vpc-73705d2810bfa7a68",
           "CidrBlock": "10.0.1.0/24",
           "AvailableIpAddressCount": 251,
           "AvailabilityZone": "ap-south-1a",
           "DefaultForAz": false,
           "MapPublicIpOnLaunch": false
       }
   }
   ```

   (`...` hides the tags, ARN and DNS-name options.) Repeat for `public-b`,
   `private-a`, `private-b`.
4. List what you built with a JMESPath query that pulls the Name tag:

   ```
   $ aws ec2 describe-subnets --filters Name=vpc-id,Values=$VPC --query 'Subnets[].[Tags[?Key==`Name`]|[0].Value,CidrBlock,AvailabilityZone,AvailableIpAddressCount]' --output table
   -----------------------------------------------------
   |                  DescribeSubnets                  |
   +-----------+----------------+---------------+------+
   |  public-a |  10.0.1.0/24   |  ap-south-1a  |  251 |
   |  private-a|  10.0.11.0/24  |  ap-south-1a  |  251 |
   |  public-b |  10.0.2.0/24   |  ap-south-1b  |  251 |
   |  private-b|  10.0.12.0/24  |  ap-south-1b  |  251 |
   +-----------+----------------+---------------+------+
   ```

### 6. Public vs private: a first look

Here is the surprise for beginners: **there is no "public" checkbox on a
subnet.** A subnet is public only when its route table sends `0.0.0.0/0` to an
**internet gateway**. You build that in lesson 08. Until then, all four of
Ravi's subnets are private, whatever their names say.

The setting you can flip now is **auto-assign public IPv4**
(`MapPublicIpOnLaunch`): every instance launched there also gets a public IP.

```
$ aws ec2 modify-subnet-attribute --subnet-id <public-a id> --map-public-ip-on-launch
$ aws ec2 describe-subnets --filters Name=vpc-id,Values=$VPC --query 'Subnets[].[Tags[?Key==`Name`]|[0].Value,MapPublicIpOnLaunch]' --output text
public-a	True
private-a	False
public-b	True
private-b	False
```

A public IP without a route to an internet gateway is useless, and a route
without a public IP is useless too. You need both (plus a security group that
allows the traffic, lesson 09). Since February 2024 AWS charges for every
public IPv4 address (the announced rate was about $0.005 per hour each, roughly
$3.6 a month; check the VPC pricing page for your region and today's price), so
only the subnets that truly face the internet should hand them out.

### 7. Overlap: the mistake you cannot undo

Inside one VPC, AWS refuses overlapping subnets and subnets outside the VPC
range. Real output from the lab:

```
$ aws ec2 create-subnet --vpc-id $VPC --cidr-block 10.0.1.128/25 --availability-zone ap-south-1a
aws: [ERROR]: An error occurred (InvalidSubnet.Conflict) when calling the CreateSubnet operation: The CIDR '10.0.1.128/25' conflicts with another subnet
$ aws ec2 create-subnet --vpc-id $VPC --cidr-block 10.1.0.0/24
aws: [ERROR]: An error occurred (InvalidSubnet.Range) when calling the CreateSubnet operation: The CIDR '10.1.0.0/24' is invalid.
```

The dangerous overlap is **between networks** that AWS cannot see yet:

1. Anu's `notes-vpc` also picked `10.0.0.0/16`. Next year you want to peer the
   two VPCs: **impossible**, peering refuses overlapping ranges, and a Transit
   Gateway cannot route between them either.
2. The office LAN is `10.0.0.0/16` too and you add a site-to-site VPN: packets
   for `10.0.11.5` have two possible homes, so routing breaks.

The fix is a company-wide **IP address plan**: one `/16` per VPC from a
shared list (`10.0.0.0/16` shop, `10.1.0.0/16` notes, `10.2.0.0/16`
analytics...), and never the default `172.31.0.0/16` for real work, because
every default VPC in every account uses it. AWS's IPAM service automates this
in big organizations. If a VPC does run out of space, you can add a
**secondary CIDR** (for example `10.100.0.0/16`) instead of rebuilding.

### 8. The default VPC

Every region of a new account has a ready-made default VPC:

```
$ aws ec2 describe-vpcs --query "Vpcs[].[VpcId,CidrBlock,IsDefault]" --output table
----------------------------------------------------
|                   DescribeVpcs                   |
+------------------------+-----------------+-------+
|  vpc-68b741605dfcf8dc2 |  172.31.0.0/16  |  True |
+------------------------+-----------------+-------+
$ aws ec2 describe-subnets --query "Subnets[].[SubnetId,CidrBlock,AvailabilityZone,MapPublicIpOnLaunch,DefaultForAz]" --output table
-------------------------------------------------------------------------------
|                               DescribeSubnets                               |
+---------------------------+-----------------+--------------+-------+--------+
|  subnet-46b6bd98bd2b4e9d4 |  172.31.0.0/20  |  ap-south-1a |  True |  True  |
|  subnet-b4e800ba7f10c94ed |  172.31.16.0/20 |  ap-south-1b |  True |  True  |
|  subnet-c7079ea18f7f566b5 |  172.31.32.0/20 |  ap-south-1c |  True |  True  |
+---------------------------+-----------------+--------------+-------+--------+
```

One /20 per AZ, all public, all handing out public IPs, with an internet
gateway already attached. Great for a 5-minute test, bad for production: no
private tier, the same range in every account, and anything you launch without
choosing a subnet is on the internet. Many companies delete it.

### 9. Same idea in other clouds

| Idea | AWS | Azure | GCP |
|---|---|---|---|
| private network | VPC (one region) | Virtual Network, VNet (one region) | VPC network (**global**) |
| slice of it | subnet, in **one AZ** | subnet, spans the region's zones | subnet, **regional** (all zones) |
| reserved IPs per subnet | 5 | 5 | 4 |
| ready-made network | default VPC | none | `default` network (auto mode) |

So the "one subnet per AZ" habit is AWS-specific. In GCP one regional subnet
already covers every zone, and in Azure a subnet does too; you spread VMs
across zones instead.

### 10. Honest notes about the lab

The fake AWS checks overlap and range exactly like real AWS and reports the
same 251 free addresses. Two differences: it accepts a /29 subnet (real AWS
refuses anything smaller than /28), and the AZ list is fixed. Nothing is
routed for real: these are stored settings, which is exactly what you inspect
in real AWS too.

## Do it
Open the lab. You will create `shop-vpc` (`10.0.0.0/16`), four tagged subnets
in two AZs, work out how many IPs a /24 really gives you, predict and then see
the overlap error for `10.0.1.128/25`, turn on auto-assign public IP for the
public subnets only, and pick a non-overlapping range for Anu's `notes-vpc`.

## Check yourself
Take the quiz: reserved IPs, subnet vs AZ, what makes a subnet public, CIDR
sizes, overlap and peering, and the default VPC.

## Interview angle
"Design the network for a two-tier web app" is a classic. Say the CIDR out
loud (`10.0.0.0/16`), name the subnets per tier per AZ with their ranges, say
which are public and why (route to an IGW, next lesson), mention the 5
reserved IPs, leaving room to grow (and EKS pod IPs), and not overlapping with
other VPCs or the office. Interviewers also like "can you change a VPC's CIDR
later?" (no, but you can add a secondary CIDR).
