### Q: Our AWS bill went from $4,000 to $8,000 last month. How do you find out why?
**Mode:** no-ai

1. **Cost Explorer**, last month vs the month before, grouped by **service**.
   One or two services usually explain most of the jump.
2. For the top mover, group by **usage type** (`APS3-NatGateway-Bytes`,
   `BoxUsage:m5.2xlarge`, `DataTransfer-Out-Bytes`) and by **region**, since a
   forgotten region is a classic.
3. Group by **cost allocation tag** (`Project`, `Env`, `Owner`) or resource
   (with the CUR in Athena) to get to one resource and one team.
4. **CloudTrail**: who created that resource and when (`RunInstances`,
   `CreateNatGateway`).
5. Usual suspects if nothing obvious: NAT gateway data (a new service pulling
   images or calling S3 without an endpoint), data transfer out, cross-AZ
   chatter, logs at DEBUG level, a load test left running, snapshots without
   retention.
6. Fix, then prevent: budgets with ACTUAL and FORECASTED alerts per team,
   Cost Anomaly Detection, tag policies and Terraform `default_tags`.

**Follow-ups:**
- Where do NAT gateway charges show up in Cost Explorer? (Under EC2, as "EC2-Other".)
- How fresh is billing data? (Hours behind; not real time.)

### Q: What costs money in AWS even when "nothing is running"?
**Mode:** no-ai

- **EBS volumes** of stopped instances and unattached volumes (per GB-month).
- **EBS snapshots** and AMIs, including snapshots of long-deleted volumes.
- **Public IPv4 addresses / Elastic IPs**, idle or attached (since Feb 2024).
- **NAT gateways** and **load balancers** (hourly, even with zero traffic).
- **S3** storage, including incomplete multipart uploads and old versions in
  versioned buckets.
- **CloudWatch Logs** storage with no retention, custom metrics, dashboards.
- **RDS**: a stopped database still pays for storage and starts again by
  itself after 7 days.
- **Route 53** hosted zones, **KMS** keys, **Secrets Manager** secrets
  (small, per month).

**Follow-ups:**
- How do you find these across all regions? (Loop `aws ec2 describe-regions` and run the checks per region, or use Cost Explorer grouped by region.)

### Q: How would you cut this bill by 30% without hurting reliability?
**Mode:** no-ai

In this order:
1. **Remove waste**: unattached volumes, idle IPs, orphaned snapshots, empty
   load balancers, forgotten dev stacks. Often 10-20% on its own.
2. **Lifecycle and retention**: log retention 14-30 days, S3 lifecycle to IA
   and Glacier, snapshot retention via Data Lifecycle Manager.
3. **Network**: S3/DynamoDB gateway endpoints instead of NAT, CloudFront in
   front of public downloads, keep chatty services in the same AZ.
4. **Rightsize**: Compute Optimizer and CloudWatch CPU/memory; move to
   Graviton where the code allows.
5. **Schedule**: dev and test off at night and weekends (about 65% of hours).
6. **Commit**: Compute Savings Plans for the steady baseline that is left;
   Spot for CI and batch.
Reliability guardrails: never remove Multi-AZ from production databases to
save money without a decision, keep backups, and test after each change.

**Follow-ups:**
- Savings Plan vs Reserved Instance? (Savings Plan commits dollars per hour and floats across instance families and Fargate/Lambda; an RI is tied to a type/region, still the option for RDS.)

### Q: An AI assistant wrote this "cleanup" script to save money. Would you run it?
**Mode:** ai-pair

```bash
for v in $(aws ec2 describe-volumes --query 'Volumes[].VolumeId' --output text); do
  aws ec2 delete-volume --volume-id $v
done
for s in $(aws ec2 describe-snapshots --query 'Snapshots[].SnapshotId' --output text); do
  aws ec2 delete-snapshot --snapshot-id $s
done
aws ec2 describe-addresses --query 'Addresses[].AllocationId' --output text | xargs -n1 aws ec2 release-address --allocation-id
```

No. Problems:
1. **No filter on volumes**: it tries to delete every volume, including
   attached production disks (in-use volumes fail, but any detached
   production data volume is gone). Filter `Name=status,Values=available`.
2. **No `--owner-ids self` on snapshots**: it lists public snapshots too
   (thousands of failing calls), and it deletes **all your backups**,
   including the only copy of a deleted database. Filter by tag and age, and
   check with the owner.
3. **Releases every Elastic IP**, including the one in DNS for the live site.
   Filter `AssociationId==null`, and know that a released IP is usually
   gone forever.
4. **No dry run**: print first, delete second. EC2 calls support `--dry-run`.
5. **One region only** (the default one): waste in other regions is missed.
6. No record of what was deleted. Save the list to a file first.

Safer version:

```bash
aws ec2 describe-volumes --filters Name=status,Values=available \
  --query 'Volumes[].[VolumeId,Size,Tags]' --output json > to-delete-volumes.json
aws ec2 describe-addresses --query 'Addresses[?AssociationId==null].AllocationId' --output text
# review the lists with the owners, snapshot volumes you are unsure about, then delete
```

How I verify: run the listing in each region, compare with Terraform state
(anything in state is not waste), take a final snapshot of any volume before
deleting it, and check the next day's cost in Cost Explorer.

**Follow-ups:**
- How would you automate this safely? (A weekly report, not auto-delete; tag-based exemptions like `keep=true`; AWS Config rules for unattached volumes and idle EIPs.)

### Q: A student's free-tier account shows a $60 bill. What probably happened?
**Mode:** no-ai

Likely causes, most common first:
1. A **NAT gateway** from a VPC tutorial (about $1.30/day in Mumbai, never free).
2. **Public IPv4 addresses** beyond the free allowance, or an idle Elastic IP.
3. **Two instances** running: 750 free hours a month cover one t2/t3.micro,
   not two.
4. A non-free type (t3.medium, m5, a GPU) or RDS with Multi-AZ.
5. Resources in a **region they forgot** (Bills page lists every region).
6. On newer accounts (after July 2025): the free credits ran out or the
   6-month free plan ended.

Fix: delete the resources in every region, set a $5 budget with email alerts,
and open a case with AWS Support: they often waive a first accidental bill.

**Follow-ups:**
- How do you see charges per region? (Billing > Bills, expand each service; Cost Explorer grouped by region.)

### Q: Why tag resources, and how do you make sure people do it?
**Mode:** no-ai

Tags (`Project`, `Env`, `Owner`, `CostCenter`) let the bill be split by team
and let you find the owner of any resource. Without them, a big untagged
m5.2xlarge is a mystery nobody dares to delete.

Enforcement:
1. Terraform provider `default_tags` so every resource gets them.
2. AWS Organizations **tag policies** for allowed keys and values.
3. **SCPs** or IAM conditions that deny `RunInstances` without required tags.
4. AWS Config rule `required-tags` with a weekly report.
5. **Activate** the keys as cost allocation tags in Billing, or they never
   appear in Cost Explorer and the CUR.

**Follow-ups:**
- Do tags apply to old costs once activated? (No, only from activation onward.)
