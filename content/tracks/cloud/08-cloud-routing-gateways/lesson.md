---
id: cloud-routing-gateways
title: Route tables, internet gateways and NAT
track: cloud
level: 1
minutes: 45
prerequisites: [cloud-vpc-subnets]
skills: [route-tables, internet-gateway, nat-gateway, elastic-ip, vpc-endpoints, longest-prefix-match, vpc-peering]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
After lesson 07, `shop-vpc` is a sealed box: four subnets, and not one packet
can reach the internet or come in. Real apps need three different things: the
load balancer must be **reachable from the internet**, the app servers must
**reach out** (OS updates, a payment API) **without being reachable**, and
traffic to S3 should not pay a toll. Route tables, the internet gateway, the
NAT gateway and VPC endpoints are how you get exactly that. "My instance in a
private subnet can't download packages", "what makes a subnet public?" and
"why is our NAT bill so high?" are daily DevOps questions and favourite
interview questions.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's gated township (the VPC) now gets **roads**.
At the exit of every block stands a **signboard** with a few lines like
"house numbers 10.0.x.x: use the inside lanes" and "everything else: go to the
main gate". The **main gate** opens onto the highway (the internet), but only
residents with a **road-facing postbox number** (a public IP) can send or
receive letters through it. The private blocks have no such postbox. Their
residents hand outgoing letters to the **courier office** that sits inside a
gate-side block. The courier sends each letter out with **its own fixed return
address**, writes in a register who sent what, and when a reply comes back,
it checks the register and carries it to the right resident. A stranger on the
highway can never start a delivery to a private resident: the courier has no
register line for it. Finally, there is a **private tunnel** from the private
blocks straight to the government warehouse (S3), with no courier fee.

- route table = the signboard at a block's exit (destination range -> where to send it)
- route = one line on the signboard (`0.0.0.0/0 -> igw-...`)
- local route = "inside the township: use the inside lanes" (`10.0.0.0/16 -> local`, always there, cannot be deleted)
- main route table = the default signboard for every block that has no signboard of its own
- association = hanging a signboard at a block's exit (one signboard per block, one signboard can serve many blocks)
- longest prefix match = when two lines fit, the more exact one wins (`10.0.0.0/16` beats `0.0.0.0/0`)
- internet gateway (IGW) = the main gate to the highway (two-way, for residents with a public IP)
- public subnet = a block whose signboard says "everything else -> main gate"
- NAT gateway = the courier office (outbound only, rewrites the sender to its own address, keeps a register)
- Elastic IP = the courier's fixed, registered return address (a static public IPv4)
- private subnet = a block whose signboard says "everything else -> courier", or has no exit at all
- gateway VPC endpoint = the private tunnel to the S3 warehouse (free, added as a signboard line)
- egress-only internet gateway = an exit-only gate, for IPv6 residents
- VPC peering = a private road between two townships; Transit Gateway = a central bus stand joining many

The targets a route line can point to:

```
target        written as        what happens to the packet                     typical line
local         local             stays inside the VPC, goes to the subnet        10.0.0.0/16 -> local
internet gw   igw-0abc...       out to / in from the internet (needs public IP) 0.0.0.0/0 -> igw
NAT gateway   nat-0abc...       out only, source rewritten to the Elastic IP    0.0.0.0/0 -> nat
VPC endpoint  vpce-0abc...      to S3 / DynamoDB privately (prefix list dest)   pl-xxxx -> vpce
egress-only   eigw-0abc...      IPv6 out only                                    ::/0 -> eigw
peering       pcx-0abc...       to one other VPC                                 10.1.0.0/16 -> pcx
transit gw    tgw-0abc...       to a hub that joins many VPCs / VPN / office    10.0.0.0/8 -> tgw
(no route)    -                 dropped: "no route to host" / timeout           -
```

🎬 **What the VPC router does, step by step.** App server `10.0.11.25` in
`private-a` calls the payment API at `203.0.113.10:443`. `shop-private-rt`:
`10.0.0.0/16 -> local`, `0.0.0.0/0 -> nat`, `S3 prefix list -> vpce`.
`shop-public-rt`: `10.0.0.0/16 -> local`, `0.0.0.0/0 -> igw`. The NAT gateway
lives in `public-a` at `10.0.1.200` with Elastic IP `13.126.40.7` (example
numbers).

```
hop / event                                route lookup and state after it
-----------------------------------------  -----------------------------------------------------
1 app sends SYN                            packet: 10.0.11.25:51514 -> 203.0.113.10:443
  router reads shop-private-rt             10.0.0.0/16? no. S3 list? no. 0.0.0.0/0? yes (/0)
                                           -> target nat-... (only match)
2 NAT gateway receives it                  register: 51514 from 10.0.11.25 <-> port 1024
                                           packet now: 13.126.40.7:1024 -> 203.0.113.10:443
  router reads shop-public-rt (NAT's       10.0.0.0/16? no. 0.0.0.0/0? yes -> igw-...
  own subnet public-a)
3 internet gateway                         sends it onto the internet as 13.126.40.7
4 payment API replies SYN-ACK              packet: 203.0.113.10:443 -> 13.126.40.7:1024
5 internet gateway                         13.126.40.7 belongs to the NAT gateway -> hand it over
6 NAT gateway checks the register          port 1024 = 10.0.11.25:51514 -> rewrite destination
                                           packet: 203.0.113.10:443 -> 10.0.11.25:51514
  router reads shop-public-rt              10.0.0.0/16 (/16) and 0.0.0.0/0 (/0) both fit
                                           longest prefix wins -> local
7 app server receives SYN-ACK              TCP handshake completes, HTTPS starts

8 app uploads to S3 (52.219.66.10)         shop-private-rt: S3 prefix list fits, 0.0.0.0/0 fits
                                           the prefix list is more specific -> vpce-... (no NAT fee)
9 app connects to Postgres 10.0.12.40      10.0.0.0/16 (/16) beats 0.0.0.0/0 -> local
10 stranger sends SYN to 13.126.40.7:22    NAT register has no line for port 22 -> dropped
11 stranger tries 10.0.11.25 directly      private IPs are not routable on the internet ->
                                           never even reaches AWS (stop)
```

Without the `0.0.0.0/0 -> nat` line in `shop-private-rt`, hop 1 finds no
match and the packet is dropped: `apt update` and the payment call hang until
they time out, while everything inside the VPC still works.

## Learn

### 1. Route tables and the local route

Every subnet is linked to exactly **one** route table. A route table is a
list of `destination -> target` lines. A brand-new VPC gets a **main route
table** with one line, and every subnet without an explicit association uses
it. Real output from the lab right after `shop-vpc` and its four subnets were
created:

```
$ aws ec2 describe-route-tables --filters Name=vpc-id,Values=$VPC
{
    "RouteTables": [
        {
            "Associations": [
                {
                    "Main": true,
                    "RouteTableAssociationId": "rtbassoc-f9030ada70016b627",
                    "RouteTableId": "rtb-19e0244ef09ea7794",
                    "AssociationState": {
                        "State": "associated"
                    }
                }
            ],
            "RouteTableId": "rtb-19e0244ef09ea7794",
            "Routes": [
                {
                    "DestinationCidrBlock": "10.0.0.0/16",
                    "GatewayId": "local",
                    "Origin": "CreateRouteTable",
                    "State": "active"
                }
            ],
            "Tags": [],
            "VpcId": "vpc-bd8532afc72528156",
            "OwnerId": "123456789012"
        }
    ]
}
```

1. `10.0.0.0/16 -> local` lets every subnet talk to every other subnet in the
   VPC. You cannot delete it. (Security groups and NACLs, lesson 09, are what
   block internal traffic.)
2. `"Main": true` means this table is the fallback for unassociated subnets.
   Best practice: leave the main table private (local only) and create named
   tables for public and private subnets, so a forgotten subnet is private by
   default.
3. **Longest prefix match:** when several routes fit a destination, the one
   with the longest prefix (most fixed bits) wins. `10.0.12.40` fits both
   `10.0.0.0/16` and `0.0.0.0/0`; `/16` is longer, so the packet stays local.

### 2. Internet gateway: the door to the internet

An internet gateway (IGW) is a VPC component that AWS scales and makes highly
available for you. It is free, and one VPC can have one IGW.

```
$ IGW=$(aws ec2 create-internet-gateway --tag-specifications 'ResourceType=internet-gateway,Tags=[{Key=Name,Value=shop-igw}]' --query InternetGateway.InternetGatewayId --output text)
$ aws ec2 attach-internet-gateway --internet-gateway-id $IGW --vpc-id $VPC
$ aws ec2 describe-internet-gateways --filters Name=tag:Name,Values=shop-igw
{
    "InternetGateways": [
        {
            "Attachments": [
                {
                    "State": "available",
                    "VpcId": "vpc-bd8532afc72528156"
                }
            ],
            "InternetGatewayId": "igw-21da5219a0fee9038",
            "OwnerId": "123456789012",
            "Tags": [
                {
                    "Key": "Name",
                    "Value": "shop-igw"
                }
            ]
        }
    ]
}
```

Your instance never actually holds its public IP. The OS only sees
`10.0.1.57`. The IGW keeps the mapping "public `13.233.x.x` = private
`10.0.1.57`" and rewrites addresses on the way in and out (a 1:1 NAT).

### 3. Making public-a and public-b public

A subnet is **public** when all of this is true:

1. An IGW is attached to the VPC.
2. The subnet's route table has `0.0.0.0/0 -> igw-...`.
3. Instances in it have a public IPv4 (auto-assign, lesson 07, or an Elastic IP).

Steps from the lab:

```
$ RT=$(aws ec2 create-route-table --vpc-id $VPC --tag-specifications 'ResourceType=route-table,Tags=[{Key=Name,Value=shop-public-rt}]' --query RouteTable.RouteTableId --output text)
$ aws ec2 create-route --route-table-id $RT --destination-cidr-block 0.0.0.0/0 --gateway-id $IGW
{
    "Return": true
}
$ aws ec2 associate-route-table --route-table-id $RT --subnet-id $PUB_A
{
    "AssociationId": "rtbassoc-4a7169f92abd8ba23",
    "AssociationState": {
        "State": "associated"
    }
}
$ aws ec2 associate-route-table --route-table-id $RT --subnet-id $PUB_B
```

Now read the whole VPC's routing in one view (the `subnets` are `public-a`
and `public-b`; the main table has none explicitly):

```
$ aws ec2 describe-route-tables --filters Name=vpc-id,Values=$VPC --query 'RouteTables[].{table:Tags[?Key==`Name`]|[0].Value,subnets:Associations[].SubnetId,routes:Routes[].[DestinationCidrBlock,GatewayId]}'
[
    {
        "table": null,
        "subnets": [],
        "routes": [
            [
                "10.0.0.0/16",
                "local"
            ]
        ]
    },
    {
        "table": "shop-public-rt",
        "subnets": [
            "subnet-34d262eefd01b9d49",
            "subnet-aaabd635c6026fdf1"
        ],
        "routes": [
            [
                "10.0.0.0/16",
                "local"
            ],
            [
                "0.0.0.0/0",
                "igw-21da5219a0fee9038"
            ]
        ]
    }
]
```

`private-a` and `private-b` are not listed anywhere, so they use the main
table: local only, fully isolated.

### 4. NAT gateway: out, but never in

Private servers need outbound internet. A **NAT gateway** does source NAT for
them:

1. It must sit in a **public** subnet (it uses that subnet's IGW route).
2. It needs an **Elastic IP**: a static public IPv4 you allocate to your
   account. All outbound traffic from the private subnets appears to come from
   that one address, which is handy when a partner (say the payment provider)
   wants to allow-list your IP.
3. The private route table sends `0.0.0.0/0` to it.

```
$ aws ec2 allocate-address --domain vpc --tag-specifications 'ResourceType=elastic-ip,Tags=[{Key=Name,Value=shop-nat-eip}]'
{
    "AllocationId": "eipalloc-b1c708640e47eed2b",
    "Domain": "vpc",
    "PublicIp": "127.18.176.122"
}
$ aws ec2 create-nat-gateway --subnet-id $PUB_A --allocation-id eipalloc-b1c708640e47eed2b --tag-specifications 'ResourceType=natgateway,Tags=[{Key=Name,Value=shop-nat}]'
{
    "NatGateway": {
        "CreateTime": "2026-12-21T15:39:30+00:00",
        "NatGatewayAddresses": [
            {
                "AllocationId": "eipalloc-b1c708640e47eed2b",
                "NetworkInterfaceId": "eni-c7dd0773e9d976690",
                "PrivateIp": "10.210.33.225",
                "PublicIp": "127.18.176.122",
                "AssociationId": "eipassoc-9db4c7ecc70d2e336"
            }
        ],
        "NatGatewayId": "nat-392083ae010ef1c5f",
        "State": "available",
        "SubnetId": "subnet-34d262eefd01b9d49",
        "VpcId": "vpc-bd8532afc72528156",
        ...
```

(Fake AWS quirks: the "public" IP is a `127.x` address and the NAT's private
IP is not inside `public-a`. In real AWS you would see a real public IP and a
private IP like `10.0.1.200`, and the NAT goes through `pending` for a minute
before `available`.) Then the private table:

```
$ PRT=$(aws ec2 create-route-table --vpc-id $VPC --tag-specifications 'ResourceType=route-table,Tags=[{Key=Name,Value=shop-private-rt}]' --query RouteTable.RouteTableId --output text)
$ aws ec2 create-route --route-table-id $PRT --destination-cidr-block 0.0.0.0/0 --nat-gateway-id nat-392083ae010ef1c5f
{
    "Return": true
}
$ aws ec2 associate-route-table --route-table-id $PRT --subnet-id $PRIV_A
$ aws ec2 associate-route-table --route-table-id $PRT --subnet-id $PRIV_B
```

### 5. What interviewers ask about NAT gateways

1. **One per AZ for high availability.** A NAT gateway lives in one AZ. If
   `ap-south-1a` fails, private servers in `1b` that route through the NAT in
   `1a` lose the internet too. Production uses one NAT per AZ and one private
   route table per AZ (`private-a -> nat-a`, `private-b -> nat-b`). The lab
   uses one to keep it short.
2. **Cost.** A NAT gateway costs per hour **and** per GB processed. In
   us-east-1 the list price has long been about $0.045 per hour and $0.045 per
   GB; check the VPC pricing page for ap-south-1 today. Heavy S3 traffic
   through NAT is the classic surprise bill, which is what endpoints fix.
3. **Inbound is impossible.** NAT only tracks connections started from inside.
   To reach a private server you use a load balancer in the public subnets, a
   bastion, or SSM Session Manager.
4. A **NAT instance** (an EC2 doing NAT) is the old, cheaper, do-it-yourself
   version: you patch it, scale it and disable its source/dest check yourself.

### 6. IPv6 and the egress-only internet gateway

IPv6 addresses in a VPC are normally public ones, so NAT is not used. To give IPv6
servers "outbound only", you create an **egress-only internet gateway** and
route `::/0 -> eigw-...` in the private table. It is the IPv6 twin of the NAT
idea, and it has no hourly charge.

### 7. VPC endpoints: reach AWS services without the internet

Calls to S3 normally go to S3's public IPs, so from a private subnet they take
the NAT path and pay the NAT's per-GB fee. A **gateway endpoint** (S3 and
DynamoDB only, free) adds a route whose destination is the service's **prefix
list** (AWS's managed list of S3's IP ranges in the region):

```
$ aws ec2 create-vpc-endpoint --vpc-id $VPC --vpc-endpoint-type Gateway --service-name com.amazonaws.ap-south-1.s3 --route-table-ids $PRT --tag-specifications 'ResourceType=vpc-endpoint,Tags=[{Key=Name,Value=shop-s3-endpoint}]' --query "VpcEndpoint.[VpcEndpointId,VpcEndpointType,ServiceName,State,RouteTableIds[0]]" --output text
vpce-4aefe06b6b3e3636c	Gateway	com.amazonaws.ap-south-1.s3	available	rtb-e53cf420605a6aa0a
$ aws ec2 describe-route-tables --route-table-ids $PRT --query "RouteTables[0].Routes"
[
    {
        "DestinationCidrBlock": "10.0.0.0/16",
        "GatewayId": "local",
        "Origin": "CreateRouteTable",
        "State": "active"
    },
    {
        "DestinationCidrBlock": "0.0.0.0/0",
        "NatGatewayId": "nat-392083ae010ef1c5f",
        "Origin": "CreateRoute",
        "State": "active"
    },
    {
        "DestinationPrefixListId": "pl-4d7c647de3e56d32b",
        "GatewayId": "vpce-4aefe06b6b3e3636c",
        "Origin": "CreateRoute",
        "State": "active"
    }
]
```

You never typed that third route: creating the endpoint added it. The prefix
list's ranges (for example a `/15` of S3 addresses) are more specific than
`0.0.0.0/0`, so S3 traffic takes the endpoint by longest prefix match. The
other kind, **interface endpoints** (PrivateLink), put a private network card
with a private IP into your subnet for almost any AWS service (ECR, Secrets
Manager, STS...). They are not free: an hourly fee per AZ plus per GB.

### 8. Longest prefix match, worked

`shop-private-rt` = `10.0.0.0/16 -> local`, `0.0.0.0/0 -> nat`,
`pl-S3 -> vpce`. For a server in `private-a`:

| Destination | Matching lines | Winner | Why |
|---|---|---|---|
| 10.0.12.40 (Postgres standby) | /16 local, /0 nat | local | 16 bits beat 0 |
| 10.0.1.10 (load balancer node) | /16 local, /0 nat | local | inside the VPC |
| 203.0.113.10 (payment API) | /0 nat | nat | only match |
| 52.219.66.10 (an S3 address) | S3 prefix list, /0 nat | vpce | the S3 range is longer than /0 |
| 10.1.0.5 (notes-vpc) | /0 nat | nat, then dropped | NAT does not route private ranges; you need peering |

### 9. Connecting VPCs: peering vs Transit Gateway

1. **VPC peering** (`pcx-`): a private link between two VPCs (same or other
   account or region). Both sides add routes (`10.1.0.0/16 -> pcx-...` in
   shop, `10.0.0.0/16 -> pcx-...` in notes). Ranges must not overlap. It is
   **not transitive**: if A peers with B and B with C, A still cannot reach C.
   With 10 VPCs, a full mesh is 45 peerings.
2. **Transit Gateway** (`tgw-`): a regional hub router. Each VPC (and the
   office VPN or Direct Connect) attaches once, and the hub's own route tables
   decide who reaches whom. Transitive, scales to thousands of VPCs, costs per
   attachment-hour and per GB.

Rule of thumb: two or three VPCs, peering; a growing company, Transit Gateway.

### 10. Same ideas in other clouds

| Idea | AWS | Azure | GCP |
|---|---|---|---|
| route table | route table per subnet | route table (UDR) per subnet | routes on the VPC network (tags select VMs) |
| internet door | internet gateway | built in (public IP on the NIC or a load balancer) | default internet gateway route |
| outbound-only NAT | NAT gateway + Elastic IP | NAT Gateway + public IP | Cloud NAT (on a Cloud Router) |
| private path to storage | gateway / interface endpoint | service endpoint / private endpoint | Private Google Access / Private Service Connect |
| VPC to VPC | peering, Transit Gateway | VNet peering, Virtual WAN | VPC Network Peering, Network Connectivity Center |

### 11. Honest notes about the lab

The fake AWS stores route tables, gateways, NAT gateways and endpoints with
the same structure as real AWS, and it adds the endpoint's prefix-list route
for you just like real AWS. But no packet ever moves: you cannot ping or curl
anything. The NAT gateway is `available` at once, its addresses are odd
(`127.x` public, `10.210.x` private), and `describe-prefix-lists` lists the S3
prefix list without its IP ranges. In real AWS, check routing with
`traceroute`, VPC Reachability Analyzer and VPC Flow Logs (lesson 18).

## Do it
Open the lab. Starting from `shop-vpc` with its four subnets, you will attach
`shop-igw`, build `shop-public-rt` and associate it with both public subnets,
decide which subnets are public, create an Elastic IP and the `shop-nat` NAT
gateway in `public-a`, build `shop-private-rt` through the NAT, add a free S3
gateway endpoint, and then play the router: longest prefix match for two
packets.

## Check yourself
Take the quiz: what makes a subnet public, where the NAT gateway lives,
longest prefix match, main vs custom route tables, gateway endpoints, peering
vs Transit Gateway.

## Interview angle
Expect "an instance in a private subnet can't reach the internet, walk me
through it" (route table -> NAT -> NAT's subnet route -> IGW, then security
groups and NACLs), "why put the NAT gateway in a public subnet?", "how do you
make it highly available?" (one per AZ) and "how do you cut the NAT bill?"
(gateway endpoints for S3/DynamoDB, interface endpoints for ECR). Draw the
packet path hop by hop, naming the route table used at each hop: that is what
separates a strong answer.
