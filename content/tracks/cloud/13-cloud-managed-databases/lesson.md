---
id: cloud-managed-databases
title: Managed databases (RDS, Multi-AZ, replicas, backups, DynamoDB)
track: cloud
level: 2
minutes: 50
prerequisites: [cloud-vpc-subnets, cloud-security-groups-nacls, cloud-ec2]
skills: [aws-rds, rds-multi-az, rds-read-replicas, rds-backups-pitr, rds-parameter-groups, db-subnet-groups, dynamodb-basics]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Ravi's `shop` app has a web tier and a Postgres database. The web tier is easy
to replace: if one server dies, the load balancer sends traffic to the others.
The database is the opposite. It holds every order and every customer, and if
it is lost or corrupted, the business is gone. In the cloud you can run
Postgres yourself on an EC2 instance, or you can rent a **managed database**
(Amazon RDS) where AWS does the patching, the backups and the failover for you.
Interviewers for backend, DevOps and SRE roles ask about this every time:
"Multi-AZ or read replica?", "how do you restore to 14:05 yesterday?", "why is
your database in a private subnet?", "RDS or DynamoDB?". This lesson gives you
the picture behind each answer and lets you build it for real in the lab.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi's shop keeps one precious **ledger** (the
database). He has two choices. He can keep the ledger at **home in his own
cupboard** (Postgres on an EC2 he runs): he must buy the cupboard, fix its
lock, photocopy the pages every night and, if his house floods, find a new
house and retype everything. Or he can hand the ledger to a **bank's accounts
department** (RDS). The bank gives him one **counter window number** to talk
to. Behind the window a **main clerk** writes every entry. In **another
branch across town** (another Availability Zone) a **shadow clerk** copies
every line **before** the main clerk says "done" to Ravi. If the main branch
floods, the shadow clerk becomes the main clerk and the **same window number**
now opens at the other branch. For busy days the bank can also set up
**photocopy desks** that receive pages a little later and answer only
"read me the page" questions. Every night the bank takes a photo of the whole
ledger and keeps a **diary of every change**, so it can rebuild the ledger as
it was at any minute of the last 7 days.

- RDS = the bank's accounts department (AWS runs the database software, OS, disks, backups)
- self-managed Postgres on EC2 = the ledger in your own cupboard (you do everything)
- DB instance = the main clerk's desk (one database server: class like db.t3.micro + storage)
- endpoint = the counter window number (one DNS name like shopdb.xxxx.ap-south-1.rds.amazonaws.com)
- Multi-AZ standby = the shadow clerk in another branch (synchronous copy, cannot be read, takes over on failure)
- failover = the shadow clerk becomes main, the window number now points to that branch (DNS flips, about 1-2 minutes)
- read replica = a photocopy desk (asynchronous copy, readable, own endpoint, a little behind)
- replica lag = how many seconds the photocopy desk is behind the main clerk
- automated backup = nightly photo + diary of changes (kept 1-35 days, deleted with the retention)
- point-in-time restore (PITR) = rebuild the ledger as it was at 14:05 yesterday, into a NEW desk
- manual snapshot = a photo you ask for yourself; kept in the locker until you throw it away
- parameter group = the rule book the clerks follow (postgresql.conf settings you may change)
- DB subnet group = the list of back rooms (private subnets in 2+ AZs) where desks may be placed
- security group = the guard at the window (only the web tier may knock on port 5432)
- encryption at rest = the ledger written in a code only the bank's key (KMS) can read
- DynamoDB = a wall of pigeonholes, not a ledger: you find things only by the label on the box

The choices you will meet:

```
choice                      plain meaning                               consequence
--------------------------  ------------------------------------------  ---------------------------------------
Postgres on EC2             you install, patch, back up, fail over      full control, all the work and the risk
RDS single-AZ               one managed desk in one AZ                  cheap; AZ outage = downtime + restore
RDS Multi-AZ (instance)     + synchronous standby in another AZ         same endpoint survives an AZ loss; ~2x cost;
                                                                        standby is NOT readable
read replica                async readable copy, own endpoint           scales reads; may be seconds behind;
                                                                        writes still go to the primary only
automated backups + PITR    daily snapshot + transaction logs           restore to any second in 1-35 days
manual snapshot             one photo you keep                          survives deleting the DB; you delete it
Aurora                      AWS-built Postgres/MySQL-compatible engine  storage copied 6 ways over 3 AZs, up to
                                                                        15 readable replicas, faster failover
DynamoDB                    key-value / document NoSQL, serverless      no servers, scales to huge traffic,
                                                                        but you query only by key design
```

🎬 **What the RDS setup and a bad day do, step by step.** Ravi's `shop` app
runs in `ap-south-1` (Mumbai). Private subnets `10.0.11.0/24` (ap-south-1a)
and `10.0.12.0/24` (ap-south-1b).

```
event                                         state after it
--------------------------------------------  -----------------------------------------------------
create-db-subnet-group shop-db-subnets        allowed rooms: 10.0.11.0/24 (1a), 10.0.12.0/24 (1b)
create-db-instance shopdb --multi-az          primary desk in 1a, standby desk in 1b
  --backup-retention-period 7                 endpoint shopdb.xxxx...rds.amazonaws.com -> primary (1a)
  --no-publicly-accessible                    no public IP; only reachable inside the VPC
                                              backups: daily snapshot + logs, kept 7 days
app: INSERT order 1001 (Rs 600)               primary writes 1001 -> sends it to standby -> standby
                                              writes it -> ONLY THEN primary says "COMMIT ok"
                                              primary: 1001   standby: 1001
create-db-instance-read-replica               replica desk created from a copy of primary;
  shopdb-replica                              own endpoint shopdb-replica.xxxx...; read-only
app: INSERT order 1002                        primary: 1001,1002  standby: 1001,1002 (same instant)
                                              replica: 1001 (1002 arrives ~1 s later, async)
product page: SELECT on replica (t+0.2 s)     sees orders up to 1001 -> 0.2 s stale (replica lag)
product page: SELECT on replica (t+1.5 s)     sees 1001,1002 -> caught up
create-db-snapshot shopdb-before-v2           manual photo: 1001,1002; kept until Ravi deletes it
14:05  bad migration drops table orders       primary: no orders table (standby copies the drop too!)
                                              replica: drop arrives ~1 s later -> also gone
restore-db-instance-to-point-in-time 14:04    NEW instance shopdb-pitr with orders 1001,1002;
                                              old shopdb untouched; app must be pointed to it
02:10  AZ ap-south-1a loses power             primary unreachable
       RDS detects it, promotes standby       standby in 1b becomes primary
       DNS record of the endpoint flips       shopdb.xxxx... -> 1b (about 60-120 s of errors)
       app reconnects to the SAME name        writes continue: 1003, 1004 ...
       RDS builds a new standby               new standby in 1a (or another AZ) when it is back
02:20  everything healthy                     primary 1b + standby 1a; replica keeps following
```

What if Ravi had pointed his reads at the Multi-AZ standby, or thought the
standby was a backup? He can't read the standby at all, and a bad `DROP TABLE`
is copied to the standby in the same instant, so only a backup (PITR or a
snapshot) brings the data back, never the standby.

## Learn

### 1. Self-managed vs managed: who does what

With Postgres on EC2 **you** are the DBA and the sysadmin. With RDS, AWS takes
the boring and dangerous parts. You still own the data, the schema, the
queries and who may connect.

| Job | Postgres on EC2 | Amazon RDS |
|---|---|---|
| Buy server, disks, install Postgres | you | AWS |
| OS and Postgres minor patches | you | AWS, in a maintenance window you choose |
| Daily backups, log archiving, restore | you (scripts, pgBackRest) | AWS (automated backups, PITR) |
| Standby in another AZ and failover | you (Patroni, repmgr) | AWS (one flag: `--multi-az`) |
| Monitoring disk, CPU, connections | you | AWS gives metrics; you set alarms |
| Schema, indexes, slow queries, users | you | **still you** |
| Network access, security groups | you | **still you** |
| SSH into the database server | yes | **no** (you get an endpoint, not a server) |

Rule of thumb: choose RDS unless you need something RDS forbids (a Postgres
extension it does not support, superuser access, a custom build).

### 2. The building blocks you create before the database

1. **DB subnet group**: the list of subnets RDS may put the primary, the
   standby and their network cards in. It must cover **at least two AZs**,
   even for single-AZ, so RDS can move the database later. Use **private**
   subnets: the database never needs a route from the internet.
2. **Security group**: allow TCP 5432 only from the web tier's security group
   (not from `0.0.0.0/0`). Remember from the security-groups lesson that a
   rule can name another security group as its source.
3. **Parameter group**: on RDS you cannot edit `postgresql.conf`. Instead you
   create a parameter group (family `postgres16`), change values there, and
   attach it. Some settings apply immediately (dynamic), others only after a
   reboot (static, like `shared_buffers`).
4. **Encryption**: `--storage-encrypted` encrypts the disk, the backups,
   the snapshots and the replicas with a KMS key. You must choose it **at
   creation**; turning it on later means snapshot, copy-with-encryption, restore.

Here is the subnet group from the lab (real output from the fake AWS):

```
$ aws rds create-db-subnet-group --db-subnet-group-name shop-db-subnets \
    --db-subnet-group-description "shop private subnets" --subnet-ids $A $B
{
    "DBSubnetGroup": {
        "DBSubnetGroupName": "shop-db-subnets",
        "DBSubnetGroupDescription": "shop private subnets",
        "VpcId": "vpc-c6778a75e9db1a2d0",
        "SubnetGroupStatus": "Complete",
        "Subnets": [
            {
                "SubnetIdentifier": "subnet-c9fa515ba6e9f9ea2",
                "SubnetAvailabilityZone": {
                    "Name": "ap-south-1a"
                },
                "SubnetStatus": "Active"
            },
            {
                "SubnetIdentifier": "subnet-c326278a1f004cf16",
                "SubnetAvailabilityZone": {
                    "Name": "ap-south-1b"
                },
                "SubnetStatus": "Active"
            }
        ],
        "DBSubnetGroupArn": "arn:aws:rds:ap-south-1:123456789012:subgrp:shop-db-subnets"
    }
}
```

Two subnets, two AZs, `SubnetGroupStatus: Complete`.

### 3. Worked example: create Ravi's database

1. Look up the security group id by name: `SG=$(aws ec2
   describe-security-groups --filters Name=group-name,Values=shop-db-sg
   --query 'SecurityGroups[0].GroupId' --output text)`.
2. Create the instance. Read every flag; each one is a decision:

   ```
   $ aws rds create-db-instance --db-instance-identifier shopdb \
       --engine postgres --engine-version 16.4 --db-instance-class db.t3.micro \
       --allocated-storage 20 --master-username shopadmin \
       --master-user-password 'Lab-only-pass-123' --db-name shop \
       --db-subnet-group-name shop-db-subnets --vpc-security-group-ids $SG \
       --multi-az --backup-retention-period 7 --no-publicly-accessible \
       --storage-encrypted \
       --query 'DBInstance.{id:DBInstanceIdentifier,status:DBInstanceStatus,multiaz:MultiAZ,public:PubliclyAccessible,backup:BackupRetentionPeriod,enc:StorageEncrypted}'
   {
       "id": "shopdb",
       "status": "available",
       "multiaz": true,
       "public": false,
       "backup": 7,
       "enc": true
   }
   ```

   Honest note: real RDS shows `creating` for 10-20 minutes before
   `available`. The fake AWS makes it available at once. In real projects put
   the password in AWS Secrets Manager (`--manage-master-user-password`), never
   on the command line.
3. Find the endpoint the app will use:

   ```
   $ aws rds describe-db-instances --db-instance-identifier shopdb \
       --query 'DBInstances[0].{status:DBInstanceStatus,endpoint:Endpoint.Address,port:Endpoint.Port,az:AvailabilityZone,multiaz:MultiAZ,sng:DBSubnetGroup.DBSubnetGroupName,pg:DBParameterGroups}'
   {
       "status": "available",
       "endpoint": "shopdb.aaaaaaaaaa.ap-south-1.rds.amazonaws.com",
       "port": 5432,
       "az": "ap-south-1a",
       "multiaz": true,
       "sng": "shop-db-subnets",
       "pg": [
           {
               "DBParameterGroupName": "default.postgres16",
               "ParameterApplyStatus": "in-sync"
           }
       ]
   }
   ```

   The app's connection string becomes
   `postgres://shopadmin:...@shopdb.aaaaaaaaaa.ap-south-1.rds.amazonaws.com:5432/shop`.
   Notice `default.postgres16`: every instance starts with the default rule
   book, which you cannot edit. That is why you create your own.
4. Create and attach your own parameter group:

   ```
   $ aws rds create-db-parameter-group --db-parameter-group-name shop-pg16 \
       --db-parameter-group-family postgres16 --description "shop postgres 16 settings" \
       --query 'DBParameterGroup.DBParameterGroupName'
   "shop-pg16"
   $ aws rds modify-db-parameter-group --db-parameter-group-name shop-pg16 \
       --parameters 'ParameterName=log_min_duration_statement,ParameterValue=500,ApplyMethod=immediate'
   $ aws rds describe-db-parameters --db-parameter-group-name shop-pg16 --source user \
       --query 'Parameters[].[ParameterName,ParameterValue]' --output text
   log_min_duration_statement	500
   $ aws rds modify-db-instance --db-instance-identifier shopdb \
       --db-parameter-group-name shop-pg16 --apply-immediately
   ```

### 4. Multi-AZ vs read replicas (the classic interview question)

| | Multi-AZ standby | Read replica |
|---|---|---|
| Purpose | **availability** (survive an AZ failure) | **scale reads** (and reporting, cross-region DR) |
| Copying | **synchronous**: commit waits for the standby | **asynchronous**: replica follows later |
| Can you query it? | **no** | **yes**, read-only |
| Endpoint | the **same** endpoint as the primary | its **own** endpoint |
| On failure | RDS promotes it automatically, DNS flips | you may **promote** it by hand into a standalone DB |
| Data loss on failover | none (it had every commit) | up to the replica lag |

Create a replica and see both copies (real output):

```
$ aws rds create-db-instance-read-replica --db-instance-identifier shopdb-replica \
    --source-db-instance-identifier shopdb --db-instance-class db.t3.micro \
    --query 'DBInstance.{id:DBInstanceIdentifier,src:ReadReplicaSourceDBInstanceIdentifier,status:DBInstanceStatus}'
{
    "id": "shopdb-replica",
    "src": "shopdb",
    "status": "available"
}
$ aws rds describe-db-instances \
    --query 'DBInstances[].[DBInstanceIdentifier,ReadReplicaSourceDBInstanceIdentifier,MultiAZ,Endpoint.Address]' --output table
------------------------------------------------------------------------------------------------
|                                      DescribeDBInstances                                     |
+----------------+---------+-------+-----------------------------------------------------------+
|  shopdb        |  None   |  True |  shopdb.aaaaaaaaaa.ap-south-1.rds.amazonaws.com           |
|  shopdb-replica|  shopdb |  True |  shopdb-replica.aaaaaaaaaa.ap-south-1.rds.amazonaws.com   |
+----------------+---------+-------+-----------------------------------------------------------+
```

Two endpoints: writes go to `shopdb...`, heavy reads to `shopdb-replica...`.
The app must send each query to the right one (or use a proxy). Honest note:
the fake AWS copies `MultiAZ: True` onto the replica; on real RDS a replica is
single-AZ unless you ask for Multi-AZ on it.

You can rehearse a failover with `aws rds reboot-db-instance
--db-instance-identifier shopdb --force-failover`. On real RDS the
`AvailabilityZone` changes from `ap-south-1a` to `ap-south-1b` after a minute
or two; the fake AWS accepts the call but does not move anything.

### 5. Backups, PITR and snapshots

1. **Automated backups** (`--backup-retention-period 1..35`, 0 turns them
   off): RDS takes a daily snapshot in the backup window and uploads
   transaction logs about every 5 minutes. Together they let you restore to
   any second in the window, up to `LatestRestorableTime`.
2. **Point-in-time restore** always creates a **new** instance. You then
   point the app at it (or rename). The broken instance stays for forensics.

   ```
   $ aws rds describe-db-instances --db-instance-identifier shopdb \
       --query 'DBInstances[0].[LatestRestorableTime,PreferredBackupWindow,Engine,EngineVersion]' --output text
   2026-12-21T15:19:02.918203+00:00	13:14-13:44	postgres	16.4
   $ aws rds restore-db-instance-to-point-in-time --source-db-instance-identifier shopdb \
       --target-db-instance-identifier shopdb-pitr --restore-time 2026-12-21T10:00:00Z \
       --db-subnet-group-name shop-db-subnets --query 'DBInstance.{id:DBInstanceIdentifier,status:DBInstanceStatus}'
   {
       "id": "shopdb-pitr",
       "status": "available"
   }
   ```

3. **Manual snapshots** are kept until you delete them, even after the
   instance is deleted. Take one before every risky migration:

   ```
   $ aws rds create-db-snapshot --db-instance-identifier shopdb \
       --db-snapshot-identifier shopdb-before-v2 \
       --query 'DBSnapshot.{id:DBSnapshotIdentifier,type:SnapshotType,status:Status}'
   {
       "id": "shopdb-before-v2",
       "type": "manual",
       "status": "available"
   }
   $ aws rds describe-db-snapshots --db-instance-identifier shopdb \
       --query 'DBSnapshots[].[DBSnapshotIdentifier,SnapshotType,Status]' --output table
   -----------------------------------------------------------
   |                   DescribeDBSnapshots                   |
   +------------------------------+------------+-------------+
   |  rds:shopdb-2026-12-21-15-18 |  automated |  available  |
   |  shopdb-before-v2            |  manual    |  available  |
   +------------------------------+------------+-------------+
   ```

   The `rds:` one is the automated daily snapshot; it disappears with the
   retention window.
4. Neither Multi-AZ nor a replica is a backup: they faithfully copy your
   mistakes.

### 6. Aurora in one paragraph

**Amazon Aurora** speaks the Postgres (or MySQL) protocol but has its own
storage layer: every write is copied 6 ways across 3 AZs, replicas share that
storage (lag is usually milliseconds), failover is often under 30 seconds and
you get a **reader endpoint** that spreads reads over up to 15 replicas.
It costs more per hour; choose it when you need fast failover or many readers.
Aurora Serverless v2 scales capacity up and down with load.

### 7. DynamoDB basics

DynamoDB is not a relational database. There are no joins and no ad-hoc SQL.
You design the **key** around how you will read the data.

1. **Partition key** (`HASH`): decides which internal partition stores the
   item. All of one user's cart lives under `user_id = ravi`.
2. **Sort key** (`RANGE`, optional): orders items inside one partition key
   and lets you ask for ranges. `item_id` sorts the cart lines.
3. **Capacity**: `PAY_PER_REQUEST` (on-demand: pay per read/write, no
   planning, good for spiky or new apps) or `PROVISIONED` (you buy read and
   write capacity units per second, cheaper for steady, predictable traffic,
   can auto scale).

Real output from the lab:

```
$ aws dynamodb create-table --table-name carts \
    --attribute-definitions AttributeName=user_id,AttributeType=S AttributeName=item_id,AttributeType=S \
    --key-schema AttributeName=user_id,KeyType=HASH AttributeName=item_id,KeyType=RANGE \
    --billing-mode PAY_PER_REQUEST \
    --query 'TableDescription.{name:TableName,status:TableStatus,billing:BillingModeSummary.BillingMode}'
{
    "name": "carts",
    "status": "ACTIVE",
    "billing": "PAY_PER_REQUEST"
}
$ aws dynamodb put-item --table-name carts \
    --item '{"user_id":{"S":"ravi"},"item_id":{"S":"tea-500g"},"qty":{"N":"2"},"price":{"N":"180"}}'
$ aws dynamodb put-item --table-name carts \
    --item '{"user_id":{"S":"ravi"},"item_id":{"S":"rice-5kg"},"qty":{"N":"1"},"price":{"N":"420"}}'
$ aws dynamodb query --table-name carts --key-condition-expression 'user_id = :u' \
    --expression-attribute-values '{":u":{"S":"ravi"}}' --query 'Items[].[item_id.S,qty.N]' --output text
rice-5kg	1
tea-500g	2
```

`"S"` means string and `"N"` means number (sent as text). The query returned
Ravi's two lines sorted by `item_id`. Asking "all carts that contain
tea-500g" would need a full **scan** or a secondary index: that is the price
of key-based design.

### 8. When to choose which

1. Orders, payments, reports, joins, transactions across tables: **RDS
   Postgres** (or Aurora when you need fast failover and many readers).
2. Huge, simple key lookups at any scale (carts, sessions, device state,
   leaderboards): **DynamoDB**.
3. A need RDS cannot meet (special extension, OS access): Postgres on EC2,
   and accept the operations work.

| AWS | Azure | GCP |
|---|---|---|
| RDS for PostgreSQL | Azure Database for PostgreSQL (Flexible Server) | Cloud SQL for PostgreSQL |
| Aurora | Azure Cosmos DB for PostgreSQL / Hyperscale (closest) | AlloyDB |
| Multi-AZ | zone-redundant high availability | regional (HA) instance |
| read replica | read replica | read replica |
| DynamoDB | Cosmos DB | Firestore / Bigtable |

Cost: check the RDS pricing page for your region and month. Multi-AZ roughly
doubles the instance price (you pay for the standby), and each read replica is
billed like another instance. Backup storage up to the size of your database
is included; manual snapshots you forget about are not.

## Do it
Open the lab: you will build a DB subnet group over two private subnets, create
`shopdb` with Multi-AZ, 7-day backups and no public access, give it its own
parameter group, add a read replica, take a manual snapshot before a
migration, create a DynamoDB `carts` table and store Ravi's tea in it, and
answer which copy serves writes after a failover.

## Check yourself
Take the quiz: Multi-AZ vs read replica, synchronous vs asynchronous, PITR
creating a new instance, why private subnets, DynamoDB keys and capacity modes.

## Interview angle
Expect "Multi-AZ vs read replica?" as a warm-up, "the DBA dropped a table at
14:05, walk me through recovery" as a scenario, and "would you put carts in
Postgres or DynamoDB?" as a design question. Interviewers listen for:
synchronous vs asynchronous, same endpoint vs new endpoint, "a replica is not a
backup", PITR into a new instance, private subnets plus a security group that
only allows the app tier, and key design driven by access patterns.
