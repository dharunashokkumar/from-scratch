### Q: Design the VPC for a two-tier web app (web servers + Postgres) in one AWS region. Give the CIDRs.
**Mode:** no-ai

- VPC `10.0.0.0/16` in `ap-south-1`. Big enough for growth and containers,
  and not overlapping with other VPCs or the office network.
- Two AZs at least (three for production):

```
public-a   10.0.1.0/24    ap-south-1a   load balancer, NAT gateway
public-b   10.0.2.0/24    ap-south-1b   load balancer, NAT gateway
private-a  10.0.11.0/24   ap-south-1a   app servers
private-b  10.0.12.0/24   ap-south-1b   app servers
data-a     10.0.21.0/24   ap-south-1a   Postgres primary
data-b     10.0.22.0/24   ap-south-1b   Postgres standby
```

- Only the load balancer lives in public subnets. App servers and the database
  have no public IPs; they reach the internet (for updates) through a NAT
  gateway, which is lesson 08.
- Each /24 gives 251 usable IPs because AWS reserves 5.
- Gaps in numbering (`10.0.3-10`, `10.0.13-20`) leave room for a third AZ or
  new tiers.

**Follow-ups:**
- Why put the database in its own subnets? (Separate route tables and NACLs, and RDS needs a DB subnet group across at least two AZs.)
- What would you change for EKS? (Much larger private subnets, for example /19 or /20, because every pod takes a VPC IP.)
- How do you make sure the next team does not reuse 10.0.0.0/16? (A shared IP address plan, or AWS IPAM handing out ranges.)

### Q: What makes a subnet "public" in AWS?
**Mode:** no-ai

A subnet is public when the **route table associated with it** has a route
for `0.0.0.0/0` (and `::/0` for IPv6) to an **internet gateway** attached to
the VPC. Nothing else. The subnet's name, and the auto-assign public IP
setting, do not make it public.

For an instance in it to be reachable it also needs a public IPv4 (auto-assign
or an Elastic IP) and a security group / NACL that allows the traffic.

**Follow-ups:**
- An instance has a public IP but cannot be reached. What do you check? (Route table to the IGW, IGW attached, security group inbound rule, NACL, OS firewall, the app listening on 0.0.0.0.)
- Is a subnet with a route to a NAT gateway public? (No. That is a private subnet with outbound-only internet.)

### Q: Why does a /24 subnet in AWS only give you 251 addresses?
**Mode:** no-ai

AWS reserves 5 addresses in every subnet: the network address (`.0`), the VPC
router (`.1`), the Amazon DNS resolver (`.2`, really VPC base + 2), one
reserved for future use (`.3`) and the last address (`.255`, broadcast, which
VPCs do not support). 256 - 5 = 251. For a /28 that means only 11 usable out
of 16, which is why tiny subnets fill up quickly.

**Follow-ups:**
- How many usable in a /20? (4,096 - 5 = 4,091.)
- Can you resize a subnet later? (No. You create a new one and move resources.)

### Q: Can you change the CIDR of a VPC after you create it? What if you run out of addresses?
**Mode:** no-ai

You cannot change or remove the **primary** CIDR. You can **add secondary
CIDR blocks** (up to 5 by default, for example `10.100.0.0/16`) and create new
subnets in them. Existing subnets keep their size. The real lesson is to plan
big at the start, because adding ranges later complicates routing, firewall
rules and peering.

**Follow-ups:**
- Any limits on the secondary range? (It must not overlap the primary or any peered network, and some ranges are restricted depending on the primary range.)
- What else eats IPs unexpectedly? (Load balancer nodes, NAT gateways, Lambda in a VPC, EKS pods, RDS, VPC interface endpoints.)

### Q: An AI assistant generated this Terraform for a "highly available" VPC. Review it.
**Mode:** ai-pair

```hcl
resource "aws_vpc" "shop" {
  cidr_block = "172.31.0.0/16"
}

resource "aws_subnet" "public" {
  vpc_id                  = aws_vpc.shop.id
  cidr_block              = "172.31.0.0/24"
  map_public_ip_on_launch = true
}

resource "aws_subnet" "private" {
  vpc_id     = aws_vpc.shop.id
  cidr_block = "172.31.0.0/23"
}
```

Problems:
1. `172.31.0.0/16` is the **default VPC range** in every account and region.
   Peering or VPN to any default VPC, or another team that also copied this,
   is impossible. Take a planned range like `10.0.0.0/16`.
2. The private subnet `172.31.0.0/23` **overlaps** the public `172.31.0.0/24`.
   AWS rejects it (`InvalidSubnet.Conflict`), so `terraform apply` fails
   halfway.
3. **No `availability_zone`**: AWS picks one for each subnet, and both could
   land in the same AZ. "Highly available" needs one subnet per tier in at
   least two AZs, set explicitly.
4. No Name tags: nobody can find these in the console or with `--filters`.
5. No internet gateway or route tables, so the "public" subnet is not public
   yet (fine if the next file adds them; ask).

Fixed sketch:

```hcl
resource "aws_vpc" "shop" {
  cidr_block = "10.0.0.0/16"
  tags       = { Name = "shop-vpc" }
}

resource "aws_subnet" "public_a" {
  vpc_id                  = aws_vpc.shop.id
  cidr_block              = "10.0.1.0/24"
  availability_zone       = "ap-south-1a"
  map_public_ip_on_launch = true
  tags                    = { Name = "public-a" }
}
# public_b 10.0.2.0/24 ap-south-1b, private_a 10.0.11.0/24, private_b 10.0.12.0/24
```

How I verify: `terraform validate` and `plan`, then after apply
`aws ec2 describe-subnets --filters Name=vpc-id,Values=...` and check CIDR, AZ
and `MapPublicIpOnLaunch` per subnet.

**Follow-ups:**
- How would you avoid hardcoding AZ names? (`data "aws_availability_zones"` and pick the first two, or use AZ IDs when accounts must match.)
- How would you compute the subnet CIDRs instead of typing them? (`cidrsubnet(var.vpc_cidr, 8, 1)` gives 10.0.1.0/24.)

### Q: Should you use the default VPC for production?
**Mode:** no-ai

No. The default VPC (`172.31.0.0/16`) has only public subnets that hand out
public IPs, has an internet gateway already attached, uses the same range in
every account (so it can never be peered with other default VPCs), and makes it
easy to launch something onto the internet by accident. It is fine for a quick
experiment. For real workloads create your own VPC with planned CIDRs and
private subnets; many companies delete the default VPCs entirely.

**Follow-ups:**
- If you delete the default VPC by mistake, can you get it back? (Yes, `aws ec2 create-default-vpc`.)
- What breaks when there is no default VPC? (Launches and tools that assume one, so you must always pass a subnet.)
