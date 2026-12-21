### Q: An EC2 instance in a private subnet cannot run apt update. Walk me through how you debug it.
**Mode:** no-ai

Follow the packet, hop by hop:

1. **Subnet's route table**: which table is associated with the subnet (or is
   it the main one)? Is there `0.0.0.0/0 -> nat-...`? A route with state
   `blackhole` means the NAT was deleted.
2. **NAT gateway**: state `available`, in a **public** subnet, has an Elastic IP.
3. **NAT's subnet route table**: `0.0.0.0/0 -> igw-...`. A NAT put in a
   private subnet by mistake has no way out.
4. **Internet gateway**: attached to this VPC.
5. **Security group** of the instance: outbound allows 80/443 (default SG
   allows all outbound).
6. **NACLs** on both subnets: stateless, so they must allow the outbound
   traffic **and** the return traffic on ephemeral ports 1024-65535.
7. **DNS**: `enableDnsSupport` on, and the instance can resolve the mirror
   (try `dig archive.ubuntu.com`).
8. Tools: VPC Reachability Analyzer for the config path, VPC Flow Logs to see
   ACCEPT/REJECT, `curl -v` from the instance via SSM Session Manager.

**Follow-ups:**
- Same symptoms but only in AZ b. What do you suspect? (Private subnet b routes to a NAT in AZ a that is down, or to a deleted NAT; per-AZ NAT design.)
- How do you reach the instance at all if it has no public IP? (SSM Session Manager, which needs the SSM agent, an instance role and a path to the SSM endpoints: NAT or interface endpoints.)

### Q: Why does a NAT gateway live in a public subnet, and why does it need an Elastic IP?
**Mode:** no-ai

The NAT gateway is the one component that talks to the internet on behalf of
the private servers, so it needs the internet path itself: its subnet's route
table must have `0.0.0.0/0 -> igw`. That makes it a public subnet. It needs a
public IPv4 so the internet can send replies back; the Elastic IP is that
address, and because it is static, partners can allow-list it. Private servers
keep only private IPs and route `0.0.0.0/0` to the NAT, which rewrites their
source address to the Elastic IP and tracks the connections.

**Follow-ups:**
- What is a private NAT gateway? (A NAT gateway without an Elastic IP, used to reach other private networks through a Transit Gateway or VPN when address ranges overlap.)
- NAT gateway vs NAT instance? (Managed, scales to many Gbps, highly available in its AZ, no patching, but costs more; a NAT instance is an EC2 you run, patch and scale yourself, with source/dest check disabled.)

### Q: What is longest prefix match? Give an example from a VPC route table.
**Mode:** no-ai

When several routes cover a destination, the router uses the one with the
longest prefix, the most specific. Private route table:
`10.0.0.0/16 -> local`, `0.0.0.0/0 -> nat`, `pl-s3 -> vpce`.

- `10.0.12.40` matches `/16` and `/0`: local wins.
- An S3 address matches the S3 prefix list (ranges like a /15) and `/0`: the
  endpoint wins, so S3 traffic skips the NAT.
- `203.0.113.10` matches only `/0`: NAT.

The `local` route always covers the VPC range. Since 2021 AWS even lets you
add a route more specific than a subnet's range (for example `10.0.12.0/24 ->`
a firewall appliance's network interface) to push traffic between subnets
through inspection; the same longest-match rule decides.

**Follow-ups:**
- Two routes with the same prefix length to different targets? (Not allowed for the same destination in one table; prefix lists and propagated routes have their own priority rules.)
- How does the router pick between a /24 peering route and a /16 TGW route for 10.1.5.9? (The /24.)

### Q: Design internet access for a 3-AZ production VPC. How many NAT gateways and route tables, and why?
**Mode:** no-ai

- One internet gateway (one per VPC).
- One public route table (`0.0.0.0/0 -> igw`) shared by the three public
  subnets.
- **Three** NAT gateways, one in each AZ's public subnet, each with its own
  Elastic IP.
- **Three** private route tables, one per AZ, each sending `0.0.0.0/0` to the
  NAT gateway **in the same AZ**.
- Gateway endpoints for S3 and DynamoDB on all private tables; interface
  endpoints for ECR, STS, Secrets Manager if traffic is heavy or the subnets
  should have no internet at all.

Why: a NAT gateway is only redundant inside its AZ. Sharing one NAT across AZs
creates a single point of failure and adds cross-AZ data charges. The cost is
three hourly NAT charges; dev environments often accept one NAT to save money.

**Follow-ups:**
- How would you cut NAT costs for a dev VPC? (One NAT, endpoints, or IPv6 with an egress-only IGW; schedule non-prod down at night.)
- Where would you see per-NAT traffic? (CloudWatch NAT gateway metrics like BytesOutToDestination, and Flow Logs.)

### Q: An AI assistant wrote this Terraform to give private subnets internet access. Review it.
**Mode:** ai-pair

```hcl
resource "aws_nat_gateway" "shop" {
  subnet_id     = aws_subnet.private_a.id
  allocation_id = aws_eip.nat.id
}

resource "aws_route_table" "private" {
  vpc_id = aws_vpc.shop.id
  route {
    cidr_block = "0.0.0.0/0"
    gateway_id = aws_internet_gateway.shop.id
  }
}

resource "aws_route_table_association" "private_a" {
  subnet_id      = aws_subnet.private_a.id
  route_table_id = aws_route_table.private.id
}
```

Problems:
1. The NAT gateway is in **`private_a`**. Its subnet has no route to the
   IGW, so the NAT has no way out. It must be in a public subnet
   (`aws_subnet.public_a.id`).
2. The private route table sends `0.0.0.0/0` to the **internet gateway**.
   That turns the "private" subnet into a public one (servers with public IPs
   become reachable, and servers without public IPs still cannot get out,
   because the IGW only translates for instances with a public IP). It should
   be `nat_gateway_id = aws_nat_gateway.shop.id`.
3. Only `private_a` is associated. `private_b` falls back to the main route
   table and stays without internet.
4. One NAT for all AZs is fine for dev, but say so: production wants one per AZ.
5. Missing `depends_on = [aws_internet_gateway.shop]` on the NAT gateway
   (AWS recommends it so the IGW exists first), and no tags.

Fixed core:

```hcl
resource "aws_nat_gateway" "shop" {
  subnet_id     = aws_subnet.public_a.id
  allocation_id = aws_eip.nat.id
  depends_on    = [aws_internet_gateway.shop]
  tags          = { Name = "shop-nat" }
}

resource "aws_route_table" "private" {
  vpc_id = aws_vpc.shop.id
  route {
    cidr_block     = "0.0.0.0/0"
    nat_gateway_id = aws_nat_gateway.shop.id
  }
  tags = { Name = "shop-private-rt" }
}
# associations for private_a AND private_b
```

How I verify: `terraform plan`, then `aws ec2 describe-route-tables` per
subnet (each private subnet -> nat, the NAT's subnet -> igw), Reachability
Analyzer from a private instance to the internet, and `curl -I
https://example.com` from the instance via Session Manager.

**Follow-ups:**
- The AI says "also add an Elastic IP to every private instance". Should you? (No. That only matters with an IGW route, which would make them public. The NAT's one Elastic IP covers everyone.)
- How would you add an S3 gateway endpoint in Terraform? (`aws_vpc_endpoint` with `vpc_endpoint_type = "Gateway"`, `service_name = "com.amazonaws.ap-south-1.s3"`, `route_table_ids = [aws_route_table.private.id]`.)

### Q: VPC peering or Transit Gateway: how do you choose?
**Mode:** no-ai

- **Peering**: direct link between two VPCs, no extra hop, no per-hour charge
  for the link (you pay data transfer), but **not transitive** and each pair
  needs its own peering and routes on both sides. Good for 2-3 VPCs.
- **Transit Gateway**: a regional hub; every VPC, VPN and Direct Connect
  attaches once; TGW route tables control who talks to whom (for example prod
  and dev isolated, both reaching shared services). Transitive, scales to
  thousands of attachments, costs per attachment-hour and per GB.
- Both need **non-overlapping CIDRs**.

**Follow-ups:**
- How many peerings for a full mesh of 10 VPCs? (10 x 9 / 2 = 45.)
- How would the office network reach all VPCs? (Site-to-site VPN or Direct Connect attached to the Transit Gateway.)
