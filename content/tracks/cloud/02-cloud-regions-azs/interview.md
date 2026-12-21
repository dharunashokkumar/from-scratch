### Q: Explain regions, Availability Zones and edge locations. How do they relate?
**Mode:** no-ai

- A **region** is a separate geographic area (ap-south-1 = Mumbai). Regions
  are isolated from each other; I choose one for almost every resource.
- An **Availability Zone** is one or more data centres inside a region with
  independent power, cooling and networking, physically separated from the
  other AZs but joined by low-latency private links. Mumbai has three.
- **Edge locations** are many small sites close to users that run the CDN
  (CloudFront), DNS (Route 53) and some security services. My VMs and
  databases do not run there.

The hierarchy is region > AZ, with edge locations sitting outside as a front
door. A VPC belongs to one region and spans its AZs; a subnet sits in exactly
one AZ.

**Follow-ups:**
- Name services that are global. (IAM, Route 53, CloudFront. S3 bucket names are global but data sits in one region.)
- What is the latency between AZs and why does it matter? (Single-digit milliseconds: fine for synchronous database replication, which is why Multi-AZ RDS works.)

### Q: How would you make a web app highly available in one region?
**Mode:** no-ai

1. Subnets in at least two AZs (three if the region has them).
2. At least one app copy in each AZ, managed by an Auto Scaling group so a
   dead copy is replaced automatically.
3. A load balancer in front (it is itself spread over the AZs), with health
   checks so traffic only goes to healthy copies.
4. A Multi-AZ database: synchronous standby in another AZ, automatic
   failover.
5. Enough spare capacity: if one of two AZs fails, the other must carry 100%
   of the traffic. Run each AZ at 50% or less, or use three AZs.
6. State outside the servers (database, S3, a cache), so any copy can serve
   any user.

This protects against one server or one AZ failing. It does not protect
against a region failure or against me deleting the data (that needs another
region and backups).

**Follow-ups:**
- Why does "two copies in the same AZ" not count? (One failure domain: one power cut takes both.)
- What does running in three AZs cost you? (More instances, cross-AZ data transfer charges, a bit more latency for chatty calls between AZs.)

### Q: How do you pick a region for a new product?
**Mode:** no-ai

In this order:
1. **Data residency and compliance**: where the data may legally live. In
   India, RBI requires payment system data to be stored only in India;
   sector regulators may add rules. I ask compliance, I do not guess.
2. **Latency**: close to most users.
3. **Service availability**: every service and instance type I need exists
   there (new ones launch in big regions first).
4. **Price**: the same thing costs different amounts per region.
5. **A second region for DR** if the business needs to survive a region loss.

For an Indian shop: ap-south-1 (Mumbai), with ap-south-2 (Hyderabad) for
backups or DR.

**Follow-ups:**
- Why not always use us-east-1 because it has everything first? (Latency for Indian users, possible legal issues, and it is the region where a large outage affects the most dependent services.)
- What are RTO and RPO for your design? (Define both, then give numbers for single-AZ, Multi-AZ and multi-region.)

### Q: What is the difference between an AZ name and an AZ ID?
**Mode:** no-ai

The name (`ap-south-1a`) is a label in my account. The ID (`aps1-az1`) names
the physical location and is identical across accounts. AWS has mapped names
to physical AZs differently per account, so two companies that both say "1a"
may be in different buildings. When placement across accounts matters (shared
VPC endpoints, lowest-latency links, capacity reservations), I compare IDs:
`aws ec2 describe-availability-zones --query "AvailabilityZones[].[ZoneName,ZoneId]"`.

**Follow-ups:**
- Where else do you see AZ IDs? (Subnet descriptions show AvailabilityZoneId; you can create a subnet with --availability-zone-id.)

### Q: An AI assistant wrote this Terraform for a "highly available" API. Review it.
**Mode:** ai-pair

```hcl
resource "aws_subnet" "app_1" {
  vpc_id            = aws_vpc.notes.id
  cidr_block        = "10.1.1.0/24"
  availability_zone = "ap-south-1a"
}

resource "aws_subnet" "app_2" {
  vpc_id            = aws_vpc.notes.id
  cidr_block        = "10.1.2.0/24"
  availability_zone = "ap-south-1a"
}

resource "aws_db_instance" "notes" {
  engine            = "postgres"
  instance_class    = "db.t3.micro"
  allocated_storage = 20
  multi_az          = false
}
```

What is wrong:
1. **Both subnets are in `ap-south-1a`.** Two subnets in one AZ give no
   protection; an AZ failure takes both. Put `app_2` in `ap-south-1b`.
2. **`multi_az = false`**: the database is a single point of failure. Set
   `multi_az = true` (and it needs a DB subnet group with subnets in two AZs).
3. **Hard-coded AZ names**: fine for a lab, but better to read them from
   `data "aws_availability_zones" "available"` so the code works in other
   regions.
4. Missing pieces for a real HA claim: no load balancer, no Auto Scaling group
   across both subnets, no backups setting (`backup_retention_period`).

Fixed core:

```hcl
data "aws_availability_zones" "available" { state = "available" }

resource "aws_subnet" "app" {
  count             = 2
  vpc_id            = aws_vpc.notes.id
  cidr_block        = "10.1.${count.index + 1}.0/24"
  availability_zone = data.aws_availability_zones.available.names[count.index]
}
```

How I would verify: `terraform plan` shows two different AZs; after apply,
`aws ec2 describe-subnets --filters Name=vpc-id,Values=<id> --query
"Subnets[].AvailabilityZone"` returns two different values, and `aws rds
describe-db-instances --query "DBInstances[].MultiAZ"` returns `true`.

**Follow-ups:**
- The AI says "two subnets is enough for HA". What else must be true? (Copies actually running in both, health checks, spare capacity, a Multi-AZ data layer.)
- How would you test the design? (Take the copies in one AZ out of the load balancer or stop them in a game day and watch the service stay up.)

### Q: Your company asks for "zero downtime even if Mumbai goes down". What do you tell them?
**Mode:** no-ai

That moves from multi-AZ to **multi-region**, which is a real step up in cost
and complexity. I would ask for target RTO and RPO first. Options, cheapest
first: backups copied to Hyderabad (RTO hours), a pilot-light copy with a
replicated database (RTO tens of minutes), warm standby, or active-active in
both regions (RTO near zero but hardest: data conflicts, global DNS routing,
double cost). I also check the residency rules still hold for the second
region (Hyderabad keeps data in India).

**Follow-ups:**
- Which AWS service routes users to the healthy region? (Route 53 health checks with failover routing, lesson 14.)
