### Q: (Warm-up) What is a region, what is an availability zone, and why should you care?
**Mode:** no-ai

A **region** is a geographic area with its own set of AWS data centres, for
example `ap-south-1` (Mumbai). Regions are independent: resources, prices and
even some services differ, and data stays in the region unless you move it.
An **availability zone** is one or more data centres inside a region with
separate power, cooling and networking, connected to the other AZs by fast,
low-latency links (`ap-south-1a`, `1b`, `1c`). You care because high
availability is built by spreading each tier over **at least two AZs** (one AZ
can fail), and disaster recovery or data-residency rules are decided at the
**region** level (customer data stays in India: ap-south-1, with ap-south-2 in
Hyderabad as a DR option).

**Follow-ups:**
- Is `ap-south-1a` the same physical place in every AWS account? (No, AZ names are mapped per account; AZ IDs like aps1-az1 are the stable ones.)
- What is cross-AZ traffic like? (Low latency, and it is billed per GB in each direction, so chatty cross-AZ designs cost money.)

### Q: (Warm-up) IAM user vs IAM role. Which do you give to an application on EC2?
**Mode:** no-ai

An **IAM user** is a long-lived identity with long-lived credentials
(password, access keys). An **IAM role** has no credentials of its own; a
trusted principal **assumes** it and gets **temporary** credentials from STS
that expire and rotate automatically. An app on EC2 gets a role through an
**instance profile**: the SDK fetches the temporary keys from the instance
metadata service, so no secret is ever written to disk or committed to git.
Humans should use SSO (IAM Identity Center) roles with MFA, not users with
keys. Users with access keys are a last resort (for example a third-party tool
outside AWS that cannot assume a role), and then with rotation and minimal rights.

**Follow-ups:**
- How does the app on ECS or EKS get a role? (ECS task role; EKS Pod Identity or IRSA.)
- Why require IMDSv2? (It needs a session token from a PUT request, which blocks most SSRF tricks that steal role credentials.)

### Q: (Warm-up) Security group vs network ACL, in one minute.
**Mode:** no-ai

Security groups sit on network interfaces (instances, ALB, RDS), are
**stateful** (replies are allowed automatically), have **allow rules only**,
and can reference **other security groups** as sources. NACLs sit on
**subnets**, are **stateless** (the reply needs its own rule, usually outbound
1024-65535), have numbered **allow and deny** rules where the lowest matching
number wins. In practice: security groups do the real work (the ALB -> app ->
DB chain); NACLs stay at the default allow-all or act as a coarse subnet guard,
for example to deny a bad IP range quickly.

**Follow-ups:**
- Requests arrive but replies never get back. Which one do you suspect? (The NACL's outbound rules.)

### Q: (Warm-up) S3, EBS and EFS: which for what?
**Mode:** no-ai

- **EBS**: a block disk for one EC2 instance in one AZ (the OS disk, a
  self-run database's data directory). Snapshots go to S3 behind the scenes.
- **EFS**: a managed NFS file system shared by many instances across AZs
  (shared uploads folder, legacy apps that need a POSIX file system).
- **S3**: object storage over HTTPS, practically unlimited, regional and very
  durable, accessed by key (product images, backups, logs, static sites). Not
  a file system: no in-place edits or file locks.

For Ravi's shop: OS disks on EBS, product images in S3 behind CloudFront,
nothing needs EFS.

**Follow-ups:**
- Can you attach one EBS volume to two instances? (Only io1/io2 Multi-Attach, same AZ, with a cluster-aware file system; normally no.)

### Q: (Design) Design a highly available, secure 3-tier web app on AWS for an Indian e-commerce startup.
**Mode:** no-ai

1. **Clarify**: users mostly in India, about 50,000 visits a day with 10x
   sale peaks, Postgres data about 20 GB that must not be lost, images about
   50 GB, survive one AZ, data stays in India, three developers, tight budget,
   three months.
2. **Estimate**: about 6 requests per second on average, about 60 at peak.
   Two or three small app servers handle it; the database is small.
3. **Boxes** (region ap-south-1, VPC 10.0.0.0/16, two AZs):
   - Route 53 + ACM; CloudFront with WAF for images and as the front door.
   - Public subnets (one per AZ): an internet-facing **ALB**, one NAT gateway.
   - Private app subnets: EC2 in an **Auto Scaling group**, min 2 (one per AZ),
     scaling on CPU or requests per target.
   - Private db subnets: **RDS PostgreSQL Multi-AZ**, automated backups,
     point-in-time restore.
   - **S3** for images, Block Public Access on, CloudFront origin access control.
4. **Walk a request**: DNS -> CloudFront/ALB on 443 (TLS ends there) -> a
   healthy app server on 8080 in either AZ -> RDS primary on 5432 -> S3 through
   the instance role -> response back (SGs are stateful).
5. **Failure modes**: an instance dies (health check + ASG), an AZ dies (the
   other AZ serves, RDS fails over in about a minute or two), a bad deploy
   (rolling or blue-green with health checks and rollback), deleted data
   (PITR, S3 versioning), a sale spike (scaling, CloudFront, a load test before).
6. **Security**: SG chain ALB -> app -> DB by security group reference, no SSH
   (SSM), least-privilege role, encryption in transit and at rest, Secrets
   Manager, CloudTrail and GuardDuty.
7. **Cost**: RDS Multi-AZ, NAT gateway, ALB and data transfer are the big
   items; Savings Plans for the minimum, CloudFront, an S3 gateway endpoint,
   Budgets with alerts.
8. **Trade-offs**: one NAT gateway (cheaper, but outbound from one AZ breaks if
   its AZ fails); EC2 + ASG rather than Kubernetes for a team of three; one
   region now, a backup copy to ap-south-2 as the next step.

**Follow-ups:**
- Where do sessions live if any app server can serve any request? (Stateless servers: sessions in a signed cookie, ElastiCache Redis or DynamoDB; not on local disk, and no sticky sessions as the only plan.)
- How do you deploy without downtime? (Rolling update of the ASG or blue-green with two target groups; the ALB only sends traffic to healthy targets; database migrations are backward compatible.)
- How would this change for 100x traffic? (Read replicas or caching for the database, queue for order processing, autoscaling limits, maybe containers on ECS/EKS, and a look at the DB's write limits.)

### Q: (Design) The business now wants disaster recovery: the shop must come back within 1 hour if the whole Mumbai region fails, losing at most 5 minutes of orders. What do you add?
**Mode:** no-ai

First translate: **RTO** (time to recover) = 1 hour, **RPO** (data you may
lose) = 5 minutes. That rules out "restore last night's backup" (RPO 24 h) and
does not need an expensive active-active setup. A **warm standby / pilot
light** in a second region fits, and to keep data in India that region is
ap-south-2 (Hyderabad):

1. Database: a **cross-region read replica** of RDS in ap-south-2 (asynchronous,
   lag usually seconds), promoted during a disaster. Also copy automated
   backups/snapshots cross-region.
2. Images: **S3 Cross-Region Replication** to a bucket in ap-south-2.
3. Infrastructure: the same Terraform with a region variable; a small ASG
   (or zero instances) and an ALB ready in ap-south-2; AMIs or container images
   copied there.
4. Traffic: Route 53 **failover** routing with health checks, low TTL.
5. A **runbook** and a DR test every quarter; a DR plan that was never tested
   is a guess.

Trade-off: the replica and standby cost money all the time; an hour of RTO
allows scaling the standby up only during a disaster.

**Follow-ups:**
- What breaks in "promote the replica" if the primary region comes back? (Split brain: you must fail back on purpose and re-sync, not let both accept writes.)

### Q: (Troubleshooting) After a deploy, users get 502 Bad Gateway from the ALB. Walk me through it.
**Mode:** no-ai

A 502 from an ALB means the ALB could not get a valid response from a target.
1. **Target health**: `aws elbv2 describe-target-health` for shop-app-tg. All
   unhealthy? Read the reason (`Target.Timeout`, `Target.ResponseCodeMismatch`,
   `Target.FailedHealthChecks`).
2. **Health check settings**: right port (8080) and path (`/health`), and
   does the new version still serve that path with 200?
3. **Network**: shop-app-sg allows 8080 from shop-alb-sg (a changed port in the
   deploy is common); NACLs of the app subnets.
4. **App**: on one instance via SSM: `systemctl status`, `ss -tlnp` (listening
   on 0.0.0.0:8080?), the app log; keep-alive timeout of the app shorter than
   the ALB's idle timeout causes sporadic 502s.
5. **ALB metrics and access logs**: `HTTPCode_ELB_502_Count` vs
   `HTTPCode_Target_5XX_Count` tells you whether the ALB or the app produced it.

Mitigate first: roll back the deploy (previous launch template version or the
blue target group), then investigate.

**Follow-ups:**
- What is the difference between 502, 503 and 504 from an ALB? (502: bad response or connection reset from the target; 503: no registered targets in the target group (if all are unhealthy, an ALB fails open and still tries them); 504: target did not answer within the idle timeout.)

### Q: (Troubleshooting) The app servers cannot connect to RDS after someone "tidied up" the network. How do you debug?
**Mode:** no-ai

1. From an app server (SSM): `getent hosts <rds endpoint>` resolves to a
   private 10.0.21.x/22.x address? `nc -zv <endpoint> 5432` connects or times out?
   A timeout means network; "connection refused" or an auth error means the DB.
2. **shop-db-sg**: 5432 from **shop-app-sg**; check the app instances really
   carry shop-app-sg (a new launch template may have a different SG).
3. **NACLs** on the app and db subnets: inbound 5432 on the db side, and the
   ephemeral reply ports in both directions.
4. **Route tables**: same VPC means the `local` route covers it; a different
   VPC means peering/Transit Gateway routes on **both** sides.
5. **The database**: status `available`, the endpoint and port in the app
   config, SSL requirement, credentials (Secrets Manager rotation), max connections.

Reachability Analyzer between the instance's ENI and the RDS ENI gives the
blocking component directly; VPC Flow Logs show REJECTs.

**Follow-ups:**
- Why use the RDS endpoint name and never its IP? (Failover moves the endpoint to the standby's IP.)

### Q: (Troubleshooting) Instances in a private subnet cannot reach the internet to install packages. Everything else works.
**Mode:** no-ai

Walk the outbound path: the private subnet's route table needs `0.0.0.0/0 ->
nat-...`; the NAT gateway must be `available` and sit in a **public** subnet
whose route table has `0.0.0.0/0 -> igw-...`; the NAT gateway needs an
Elastic IP; NACLs on both subnets must allow outbound 443/80 and the inbound
ephemeral replies; the instance's SG must allow outbound (the default allows
all). Classic faults: the NAT gateway placed in a private subnet, the private
route pointing at the IGW (no public IP, so nothing works), or the NAT's AZ
being down when there is only one. If only AWS services are needed (S3,
DynamoDB, ECR, SSM), VPC endpoints avoid the NAT entirely.

**Follow-ups:**
- Can an instance in a private subnet be reached from the internet through the NAT gateway? (No, NAT only lets connections out.)

### Q: (Cost) The AWS bill doubled this month and nobody knows why. What do you do?
**Mode:** no-ai

1. **Cost Explorer**: group by service, then by usage type, region and the
   `app`/`env` tags; compare with last month to find the line that grew.
2. Usual suspects: **NAT gateway data processing** (a job pulling large data
   from S3 or the internet through NAT), **data transfer out**, forgotten
   resources (unattached EBS volumes, old snapshots, idle load balancers,
   unused Elastic IPs), oversized or never-stopped dev instances, an Auto
   Scaling group stuck at max, CloudWatch Logs ingestion from a debug log level.
3. **Fix**: stop or delete waste, add an S3 gateway endpoint, right-size with
   Compute Optimizer, Savings Plans for the steady base, lifecycle rules.
4. **Prevent**: AWS Budgets with alerts per account and tag, Cost Anomaly
   Detection, tagging enforced in Terraform, a monthly review.

**Follow-ups:**
- Why can a small private subnet design be expensive? (Every byte to S3 or the internet through a NAT gateway is billed per GB on top of its hourly charge.)

### Q: (Cost) Name three ways to make the 3-tier design cheaper without hurting availability.
**Mode:** no-ai

1. **Commitments for the always-on part**: Compute Savings Plans or reserved
   instances for the minimum 2 app servers and RDS; on-demand (or Spot for
   stateless batch work) only for the peaks.
2. **Move traffic off expensive paths**: CloudFront for images (cheaper
   transfer, fewer origin requests), an S3 gateway endpoint so S3 traffic skips
   the NAT gateway.
3. **Right-size and schedule**: Graviton instances, right-sized RDS, scale in at
   night, dev and staging stopped outside office hours.

What I would not cut: Multi-AZ for the database and two AZs for the app, since
availability was a requirement; I would say that trade-off out loud.

**Follow-ups:**
- When is Spot a bad idea here? (For the only copy of a stateful component, or the minimum capacity of the web tier.)

### Q: (Security) Your team finds an AWS access key for an admin user in a public GitHub repo. What do you do, in order?
**Mode:** no-ai

1. **Contain now**: deactivate the key (then delete it), and check whether new
   keys, users or roles were created with it.
2. **Investigate**: CloudTrail for every call made with that access key id
   since it was pushed: new instances (crypto mining), changed policies,
   data reads, disabled logging. GuardDuty findings.
3. **Clean up** what the attacker created, rotate anything else that was in
   the repo, check the bill.
4. **Fix the cause**: no long-lived admin keys: SSO with MFA for humans, roles
   for workloads; secret scanning (GitHub push protection) in CI; least privilege.
5. Write the postmortem. Removing the commit is not a fix: the key was already
   public, and bots scan GitHub within minutes.

**Follow-ups:**
- How do you prevent it in this design? (Instance roles, no keys on servers; SCP denying iam:CreateAccessKey outside a break-glass role; Access Analyzer.)

### Q: (Security) Review this IAM policy an AI wrote for the app servers' role.
**Mode:** ai-pair

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {"Sid": "AppStorage", "Effect": "Allow", "Action": "s3:*", "Resource": "*"},
    {"Sid": "LetTheAppLaunchWorkers", "Effect": "Allow", "Action": "iam:PassRole", "Resource": "*"}
  ]
}
```

1. **`s3:*` on `*`**: the app could delete every bucket, rewrite bucket
   policies and read every bucket in the account. It needs only `s3:GetObject`
   and `s3:PutObject` on `arn:aws:s3:::shop-prod-assets-123456789012/*`.
2. **`iam:PassRole` on `*`**: with permission to launch anything (now or later),
   the app could pass the admin role to a new instance or Lambda and become
   admin. The app does not launch workers, so remove it; if it ever must, scope
   it to one role ARN and add `iam:PassedToService`.
3. Verification: policy-eval (or the IAM policy simulator) on the fixed policy:
   GetObject and PutObject on the bucket's objects ALLOW; DeleteBucket,
   PutBucketPolicy, DeleteObject, other buckets and PassRole IMPLICIT_DENY. Then
   IAM Access Analyzer's policy validation in CI, and after a few weeks the
   "last accessed" data to trim further.

**Follow-ups:**
- The AI says "s3:* is fine because the bucket policy restricts it". Is it? (Same account: either side allowing is enough, so the identity policy alone would grant it on every other bucket.)

### Q: (Security) Review this Terraform an AI wrote for the database.
**Mode:** ai-pair

```hcl
resource "aws_db_instance" "shop" {
  identifier          = "shop-db"
  engine              = "postgres"
  instance_class      = "db.t3.micro"
  allocated_storage   = 20
  username            = "admin"
  password            = "Shop@12345"
  publicly_accessible = true
  skip_final_snapshot = true
  vpc_security_group_ids = [aws_security_group.db.id]
}

resource "aws_security_group" "db" {
  ingress {
    from_port   = 5432
    to_port     = 5432
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
```

Problems, worst first:
1. **Public database**: `publicly_accessible = true` plus 5432 from
   `0.0.0.0/0` exposes Postgres to the internet. Fix: `false`, a
   `db_subnet_group_name` with the private db subnets, and ingress 5432 only from
   `security_groups = [aws_security_group.app.id]`.
2. **Password in code** (and in the state file): use
   `manage_master_user_password = true` (Secrets Manager) or a generated secret.
   Also `admin` is a reserved name for the Postgres engine on RDS.
3. **Not highly available**: no `multi_az = true`.
4. **Data loss risks**: `skip_final_snapshot = true`, no
   `backup_retention_period`, no `deletion_protection = true`.
5. **Not encrypted**: add `storage_encrypted = true` (and a KMS key if needed).
6. The SG has no `vpc_id`, so it lands in the default VPC.

Verify: `terraform plan` shows the changes; `tfsec`/`checkov` pass; after
apply, `aws rds describe-db-instances --query
'DBInstances[0].[PubliclyAccessible,MultiAZ,StorageEncrypted]'` prints
`False True True` and `describe-security-groups` shows only the app SG as source.

**Follow-ups:**
- Can you turn on encryption for an existing unencrypted RDS instance in place? (No: snapshot, copy the snapshot with encryption, restore from it.)

### Q: (Design review) An AI drew this architecture for the shop. What do you say?
**Mode:** ai-pair

"Route 53 -> one EC2 instance with an Elastic IP in a public subnet running
nginx, the app and Postgres; images on the instance's EBS volume; nightly
`pg_dump` to the same volume; SSH open to 0.0.0.0/0 for the developers."

1. **Single point of failure everywhere**: one instance, one AZ, database on
   the same box; this is exactly what failed during Diwali. Fix: ALB + ASG over
   two AZs, RDS Multi-AZ.
2. **Backups on the same volume** die with the volume. Fix: RDS automated
   backups and PITR, snapshots copied to another region.
3. **Images on EBS** do not scale or survive the instance: S3 + CloudFront.
4. **SSH from the world**: SSM Session Manager, no port 22.
5. **Everything public**: app and DB in private subnets, SG chain.

What I keep: it is cheap and simple; for a prototype that is fine. I say how
to get from it to the target design step by step (move images to S3, then the
DB to RDS, then add the ALB and ASG) so the team is never in a big-bang migration.

**Follow-ups:**
- What would you check after each migration step? (Synthetic checks on the site, error rates, RDS connections and replication, a restore test of the backups.)
