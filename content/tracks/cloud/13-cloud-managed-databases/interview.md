### Q: What is the difference between RDS Multi-AZ and a read replica? When do you use each?
**Mode:** no-ai

They solve different problems.

- **Multi-AZ** is for **availability**. RDS keeps a standby in another AZ and
  copies every write **synchronously**: a commit returns only after the standby
  has it. The standby cannot be queried. If the primary or its AZ fails, RDS
  promotes the standby and flips the DNS of the **same endpoint**, usually in
  1-2 minutes, with no data loss. The app just reconnects.
- A **read replica** is for **read scaling** (and reporting or cross-region
  disaster recovery). It copies **asynchronously**, so it can lag. It is
  readable and has **its own endpoint**; the app must send reads there. It does
  not take over by itself; you can promote it by hand, and you may lose the
  writes it had not received.

In production you often use both: Multi-AZ on the primary for uptime, plus one
or two replicas for heavy reads. Neither is a backup.

**Follow-ups:**
- What does a user see during a Multi-AZ failover? (Connection errors for about 1-2 minutes; apps need retry logic and a short DNS TTL / no long-lived DNS cache.)
- How is Aurora different? (Shared storage copied 6 ways over 3 AZs, replicas with millisecond lag, a reader endpoint, failover often under 30 seconds.)
- How would you read your own write right after an order is placed? (Read it from the primary for that request, or accept lag on pages that can be slightly stale.)

### Q: A developer ran a bad migration at 14:05 and dropped the orders table in production. Walk me through recovery on RDS.
**Mode:** no-ai

1. Stop the bleeding: pause the deploy and the jobs that write to orders.
2. Do **not** fail over or promote a replica: both already copied the DROP.
3. Check `LatestRestorableTime` and the backup retention, then
   `aws rds restore-db-instance-to-point-in-time --source-db-instance-identifier shopdb --target-db-instance-identifier shopdb-1404 --restore-time <14:04 UTC>`
   (same subnet group, security group, parameter group). This creates a **new**
   instance.
4. Decide: either copy the `orders` table from the restored instance back into
   the live one (pg_dump of that table, keeps orders written after 14:05 in
   other tables), or switch the app to the restored instance if the whole
   database is untrustworthy.
5. Verify row counts and the latest order ids, then resume writes.
6. Afterwards: manual snapshot before every migration, migrations reviewed and
   tested on a restored copy, least-privilege DB users so the app user cannot
   DROP.

**Follow-ups:**
- Why does PITR not overwrite the existing instance? (Safety and forensics: you keep the broken one to compare; you choose when to switch.)
- What if automated backups were set to 0 days? (No PITR at all; only manual snapshots, if any.)
- How long does a restore take? (Minutes to hours depending on size and how many logs must be replayed; practise it, measure it, put it in the runbook.)

### Q: Why should the database be in a private subnet, and how does the app still reach it?
**Mode:** no-ai

A database never needs to be reached from the internet, and a public endpoint
invites password guessing and exploits. So: DB subnet group with private
subnets only (no route to an internet gateway), `--no-publicly-accessible`, and
a security group that allows TCP 5432 **only from the web tier's security
group**. The web tier runs in the same VPC and connects to the private
endpoint. Admins reach it through a bastion, SSM Session Manager port
forwarding or a VPN, not by opening 5432 to the world.

**Follow-ups:**
- What is the difference between the subnet being private and PubliclyAccessible=false? (Both matter: publicly accessible gives the endpoint a public IP, but it only works if the subnet routes to an IGW; set both safely.)
- How do you manage the master password? (Secrets Manager with rotation, `--manage-master-user-password`; the app reads it at start, never from git.)

### Q: Would you store shopping carts in RDS Postgres or DynamoDB?
**Mode:** no-ai

It depends on the access pattern. Carts are read and written by user id, often,
with simple items, and traffic spikes on sale days: that fits **DynamoDB**
very well, with partition key `user_id`, sort key `item_id`, on-demand
capacity and a TTL attribute to expire abandoned carts. Orders and payments
need transactions, joins and reporting: **Postgres**. When the user checks
out, the app writes the order into Postgres in a transaction and deletes the
cart items. If the team is small and traffic is modest, keeping carts in
Postgres is also fine: one less system to run.

**Follow-ups:**
- What is a hot partition? (One partition key getting far more traffic than others, e.g. a single global key; design keys that spread load.)
- How would you find "all carts containing tea-500g"? (A global secondary index on item_id, or don't: answer that question from analytics data.)
- On-demand or provisioned? (On-demand for new/spiky; provisioned with auto scaling for steady, predictable traffic, cheaper per request.)

### Q: An AI assistant wrote this Terraform for Ravi's database. Review it.
**Mode:** ai-pair

```hcl
resource "aws_db_instance" "shop" {
  identifier             = "shopdb"
  engine                 = "postgres"
  instance_class         = "db.t3.micro"
  allocated_storage      = 20
  username               = "shopadmin"
  password               = "Shop@12345"
  publicly_accessible    = true
  backup_retention_period = 0
  skip_final_snapshot    = true
  vpc_security_group_ids = [aws_security_group.db.id]  # allows 5432 from 0.0.0.0/0
}
```

Problems, most serious first:
1. `publicly_accessible = true` plus a security group open to `0.0.0.0/0`:
   the database is on the internet. Set `false`, use a `db_subnet_group_name`
   with private subnets, and allow 5432 only from the web tier's security group.
2. Password in plain text in code and state. Use
   `manage_master_user_password = true` (Secrets Manager) or a variable from a
   secret store.
3. `backup_retention_period = 0`: no automated backups, no point-in-time
   restore. Use 7 or more.
4. `skip_final_snapshot = true`: `terraform destroy` deletes everything with
   no last snapshot. Set `false` with a `final_snapshot_identifier`, and add
   `deletion_protection = true`.
5. No `multi_az = true`: one AZ outage means downtime.
6. No `storage_encrypted = true`; it cannot simply be switched on later.
7. No `engine_version` pin and no custom parameter group.

How I would verify: `terraform plan` shows the corrected attributes; after
apply, `aws rds describe-db-instances --query
'DBInstances[0].[PubliclyAccessible,MultiAZ,BackupRetentionPeriod,StorageEncrypted]'`
returns `False True 7 True`; a security group check (or a policy scanner such
as tfsec/checkov in CI) flags any `0.0.0.0/0` on 5432; and I restore a test
PITR once to prove backups work.

**Follow-ups:**
- The AI says "turn on encryption later with modify-db-instance". Is that right? (No: snapshot, copy the snapshot with encryption, restore from it, switch over.)
- What does deletion_protection stop? (API/console/Terraform deletes until you turn it off first.)

### Q: What does AWS still not do for you on RDS?
**Mode:** no-ai

AWS runs the hardware, OS, Postgres patching, backups and failover. You still
own: the schema, indexes and slow queries; choosing the instance size and
storage, and watching CPU, memory, connections and free storage with alarms;
security groups and who can connect; database users and least privilege;
testing restores; planning major version upgrades (you choose when); and cost
(idle replicas and forgotten snapshots keep billing). This is the shared
responsibility model applied to databases.

**Follow-ups:**
- What happens when storage fills up? (Writes fail; enable storage autoscaling and an alarm on FreeStorageSpace.)
- How do you handle too many connections from many app servers or Lambdas? (A pooler such as RDS Proxy or PgBouncer.)
