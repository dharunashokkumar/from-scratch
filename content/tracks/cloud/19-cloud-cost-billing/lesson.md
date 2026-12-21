---
id: cloud-cost-billing
title: Cloud cost, billing traps and budgets
track: cloud
level: 2
minutes: 55
prerequisites: [cloud-ec2, cloud-storage-ebs-s3, cloud-monitoring-logging]
skills: [cloud-billing, cost-optimization, aws-budgets, cost-allocation-tags, rightsizing, finops]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
In the cloud, **every resource is a running taxi meter**. Nobody sends a
warning when you forget a server; the bill simply arrives on the 3rd of next
month. Students lose real money this way every week: a NAT gateway left on
after a tutorial, a GPU instance "stopped" only in their head, an Elastic IP
nobody uses. Companies lose far more. Knowing **how the meter runs**, **where
the classic traps are**, and **how to set an alarm on money** is part of every
cloud and DevOps job, and interviewers love "our AWS bill doubled last month,
how do you find out why?". This lesson teaches you to read a bill, hunt waste
with the CLI, fix it, and put a budget alert in place.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Cloud billing is a **hostel with metered
everything**. Your room (an EC2 instance) is charged **per hour you keep the
key**, whether you sleep there or not. The storeroom where you keep boxes
(EBS volumes, snapshots, S3) is charged **per box per month**, even if you
moved out of the room and never open the boxes again. The hostel gate charges
**per kg of luggage you carry OUT** (data transfer out to the internet); bring
luggage in and it is free. Walking luggage between Block A and Block B
(availability zones) costs a little each way. The **courier desk** that sends
your parcels out for you (NAT gateway) charges a fixed fee **per hour it is
open** plus **per kg it handles**. A **reserved parking slot** with no car in
it (an idle Elastic IP) still costs rent. The warden's monthly statement (the
bill) lists every meter. And a **budget** is you telling the warden: "message
me when I have spent 80% of 50 dollars, or when you think I will cross 50".

- instance hours = room rent per hour while you hold the key (running), storage still charged when stopped
- EBS volume = a storeroom box (charged per GB-month while it exists, attached or not)
- snapshot = a photocopy of a box kept in the archive (per GB-month, forever unless deleted)
- S3 storage class = shelf type: front shelf (Standard), back shelf (Standard-IA), basement (Glacier)
- lifecycle rule = the warden's rule "after 30 days move to the back shelf, after 90 days throw away"
- data transfer out = luggage leaving through the gate (per GB to the internet)
- cross-AZ transfer = luggage between Block A and Block B (per GB, both directions)
- NAT gateway = the courier desk (per hour open + per GB handled)
- Elastic IP / public IPv4 = a parking slot (every public IPv4 is billed per hour, used or idle)
- log retention = how long the hostel keeps your old letters (forever, by default, at your cost)
- tag = the name sticker on every item, so the statement can be split per person and project
- budget = your message to the warden: alert at a % of a limit (ACTUAL or FORECASTED)
- free tier = the first few weeks of the hostel that are partly free, with fine print

How the meters run:

```
what                         billed by                     still billed when...
---------------------------  ----------------------------  -------------------------------------
EC2 instance (on-demand)     per second (Linux, 60 s min)   only while RUNNING (stopped = no compute)
EBS volume                   per GB-month provisioned      instance stopped, or volume unattached
EBS snapshot                 per GB-month stored           the source volume is long deleted
S3                           per GB-month + per request    nobody ever reads the objects
NAT gateway                  per hour + per GB processed   no traffic at all (hourly part)
Public IPv4 / Elastic IP     per hour per address          attached to nothing (idle)
Data transfer OUT            per GB to the internet        (IN from the internet is free)
Cross-AZ traffic             per GB, each direction        app in 1a talks to DB in 1b all day
CloudWatch Logs              per GB ingested + GB-month    retention "never expire" (the default)
Load balancer                per hour + per LCU            no targets behind it
RDS                          per hour + storage + backup   "stopped" RDS restarts itself after 7 days
```

🎬 **What the bill does, step by step (one day per round).** Anu's `notes` dev environment in
ap-south-1, November: one t3.micro (about $0.27/day), one NAT gateway (about
$1.34/day open + 1 GB/day processed, about $0.06), one idle Elastic IP (about
$0.12/day). Budget `notes-monthly`: limit $50, alert at ACTUAL > 80% ($40) and
FORECASTED > 100% ($50). On day 10 she starts an m5.2xlarge load test (about
$9.70/day) and forgets it. Daily cost = what the meters added that day;
forecast = spend so far / days so far x 30 (AWS's real forecast is smarter,
the idea is the same).

```
day  added today  spend so far  forecast   budget check                      what happens
---  -----------  ------------  ---------  --------------------------------  -------------------------
 1   1.79         1.79          53.66      forecast 53.66 > 50 (100%)        FORECASTED alert email:
                                                                             "NAT + IP alone > budget"
 2   1.79         3.58          53.66      forecast alert already sent       nothing new
 3   1.79         5.37          53.66      same                              nothing
 4   1.79         7.16          53.66      same                              nothing
 5   1.79         8.94          53.66      same                              nothing
 6   1.79         10.73         53.66      same                              nothing
 7   1.79         12.52         53.66      same                              nothing
 8   1.79         14.31         53.66      same                              nothing
 9   1.79         16.10         53.66      same                              nothing
10   11.48        27.58         82.75      actual 27.58 < 40                 m5.2xlarge starts
11   11.48        39.07         106.55     actual 39.07 < 40 (just!)         nothing
12   11.48        50.55         126.38     actual 50.55 > 40 (80%)           ACTUAL alert email
13   11.48        62.04         143.17     actual alert already sent         Anu ignores the email
14   11.48        73.52         157.55     -                                 Ravi asks "what is m5?";
                                                                             Anu stops it at midnight
15   1.79         75.31         150.62     -                                 back to the base 1.79/day
16   1.79         77.10         144.56     -                                 nothing
17   1.79         78.89         139.22     -                                 nothing
18   1.79         80.68         134.46     -                                 nothing
19   1.79         82.47         130.21     -                                 nothing
20   1.79         84.26         126.38     -                                 nothing
21   1.79         86.04         122.92     -                                 nothing
22   1.79         87.83         119.77     -                                 nothing
23   1.79         89.62         116.90     -                                 nothing
24   1.79         91.41         114.26     -                                 nothing
25   1.79         93.20         111.84     -                                 nothing
26   1.79         94.99         109.60     -                                 nothing
27   1.79         96.78         107.53     -                                 nothing
28   1.79         98.57         105.61     -                                 nothing
29   1.79         100.36        103.82     -                                 nothing
30   1.79         102.14        102.14     month closes                      bill: about $102, double
                                                                             the budget; meters reset
                                                                             to 0 on Dec 1, alerts re-arm
```

What if Anu had no budget at all? Nothing would have warned her on day 1
that the NAT gateway alone breaks a $50 budget, the m5 might have run all
month (about $290 more), and she would find out from the bill on December 3rd.
A budget only alerts; it never stops anything by itself.

## Learn

### 1. How a cloud bill is built

Every line on an AWS bill is **usage amount x unit price**. The units are
always one of these:

1. **Time**: per second or hour a thing exists or runs (EC2, NAT gateway,
   load balancer, RDS, public IPv4).
2. **Size over time**: per GB-month stored (EBS, snapshots, S3, logs).
3. **Requests**: per 1,000 or million calls (S3 GET/PUT, Lambda, API Gateway).
4. **Data moved**: per GB transferred (out to the internet, across AZs,
   across regions, through a NAT gateway).

Prices depend on the **region** (Mumbai is not the same as N. Virginia) and
change over time. All prices in this lesson are "about", for ap-south-1,
checked from memory of the public price lists in December 2026. **Always
check the real pricing page or the AWS Pricing Calculator before you decide
anything.** Rough Mumbai figures to build intuition:

| Item | About (ap-south-1, Dec 2026) | Per month if left on |
|---|---|---|
| t3.micro on-demand | $0.011/hour | about $8 |
| m5.2xlarge on-demand | $0.40/hour | about $290 |
| NAT gateway | $0.056/hour + $0.056/GB processed | about $40 + data |
| Public IPv4 address (idle or in use) | $0.005/hour | about $3.60 |
| EBS gp3 | $0.09/GB-month | 100 GB = about $9 |
| EBS snapshot | $0.05/GB-month | |
| Data transfer out to the internet | about $0.11/GB (after the first 100 GB/month free across AWS) | |
| Cross-AZ data | $0.01/GB each direction | |
| CloudWatch Logs ingestion | about $0.50/GB (check: varies by region) | |

### 2. The billing traps, one by one

1. **NAT gateway**: about $40/month just for existing, plus a charge on every
   GB through it, including your servers pulling Docker images and OS updates.
   Fixes: one NAT per environment for dev (not one per AZ), **VPC gateway
   endpoints for S3 and DynamoDB** (free, traffic skips the NAT), delete NAT in
   dev environments at night or use a small NAT instance.
2. **Data transfer out**: serving big files from EC2 to the internet. Put
   CloudFront in front (cheaper per GB, and caches). Inbound data is free.
3. **Cross-AZ traffic**: an app in ap-south-1a chatting with a database in
   ap-south-1b pays $0.01/GB each way. Fine for HA, expensive for chatty
   microservices that do not need it.
4. **Idle Elastic IPs and public IPv4**: since February 2024 every public
   IPv4 address costs about $0.005/hour, used or not. Release what you do not use.
5. **Unattached EBS volumes**: terminating an instance can leave extra data
   volumes behind (only volumes with "delete on termination" go away). They
   bill forever.
6. **Old snapshots**: daily backups with no expiry pile up; snapshots of
   volumes deleted years ago are common. Use **Data Lifecycle Manager** or AWS
   Backup with a retention period.
7. **Oversized instances**: m5.2xlarge at 4% CPU. **Rightsize** to what the
   metrics show (Compute Optimizer suggests sizes).
8. **Forgotten environments**: a load test, a demo, a hackathon stack. Tag
   everything with `Owner` and `Env`, and have Terraform destroy dev stacks.
9. **CloudWatch Logs without retention**: default is "never expire"; DEBUG
   logs at 50 GB/month grow forever.
10. **S3 without lifecycle**: logs and temp files in Standard forever. Add
    rules: move to Standard-IA after 30 days, to Glacier after 90, delete
    after 365. Also abort incomplete multipart uploads (hidden storage).
11. **"Stopped" is not "free"**: a stopped EC2 instance still pays for its EBS
    volumes and public IP. A stopped RDS database **starts again by itself
    after 7 days**.

### 3. Free tier and how students get surprise bills

AWS changed its free offer in July 2025. Accounts created before 15 July 2025
keep the old **12-month free tier** (for example 750 hours/month of t2.micro or
t3.micro, 30 GB of EBS, 5 GB of S3 Standard). Newer accounts choose a **Free
plan** with credits (up to about $200) for 6 months, or a paid plan. Read the
current free tier page for your account. Surprise bills come from things that
were **never free**: NAT gateways, public IPv4 addresses beyond the free
allowance, a second instance (750 free hours cover ONE instance all month, not
two), m5/c5/GPU types, RDS Multi-AZ, data transfer, and resources left in a
region you forgot you used. Two habits protect you: a budget on day one, and
checking **every region** in Billing > Bills, not just Mumbai.

### 4. Hunting waste with the CLI (real output from the lab)

1. Volumes attached to nothing have the status `available`:

   ```
   $ aws ec2 describe-volumes --filters Name=status,Values=available \
       --query "Volumes[].[VolumeId,Size,VolumeType,AvailabilityZone,Tags[?Key=='Name']|[0].Value]" --output table
   -----------------------------------------------------------------------
   |                           DescribeVolumes                           |
   +------------------------+------+------+--------------+---------------+
   |  vol-9304aaa92892dfc2d |  100 |  gp3 |  ap-south-1a |  old-db-data  |
   |  vol-1280f697edeea387d |  50  |  gp2 |  ap-south-1b |  None         |
   +------------------------+------+------+--------------+---------------+
   ```
2. Elastic IPs with no `AssociationId` are idle:

   ```
   $ aws ec2 describe-addresses \
       --query "Addresses[].[AllocationId,PublicIp,InstanceId,Tags[?Key=='Name']|[0].Value]" --output table
   |  eipalloc-a15f110b034abacdf |  127.27.88.243 |  i-268891be99ab9baf6  |  shop-web-ip    |
   |  eipalloc-43997c5ca856f3443 |  127.191.85.57 |                       |  old-bastion-ip |
   $ aws ec2 describe-addresses --query "Addresses[?AssociationId==null].AllocationId" --output text
   eipalloc-43997c5ca856f3443
   ```
3. Snapshots: always filter by owner and tag, never list everything (the
   fake AWS alone has hundreds of AMI snapshots). Compare each snapshot's
   `VolumeId` with the volumes that still exist:

   ```
   $ aws ec2 describe-snapshots --owner-ids self --filters Name=tag:Project,Values=shop \
       --query "Snapshots[].[SnapshotId,VolumeId,VolumeSize,Description]" --output table
   |  snap-6a2b4b38cbe28aae9|  vol-12b5806fcb7b82182  |  30 |  shop-web-1-data nightly    |
   |  snap-7d664a3171ee6a55b|  vol-59f87d543779f0844  |  8  |  shop-db backup 2025-03-01  |
   |  snap-72246623bd43d8885|  vol-59f87d543779f0844  |  8  |  shop-db backup 2025-04-01  |
   ```

   `aws ec2 describe-volumes --volume-ids vol-59f8...` fails with
   `InvalidVolume.NotFound`, so the last two are orphans. Before deleting a
   real backup, ask its owner: an orphaned snapshot can be the only copy.
4. Instances with no `Project` tag:

   ```
   $ aws ec2 describe-instances \
       --query "Reservations[].Instances[].[InstanceId,InstanceType,State.Name,Tags[?Key=='Project']|[0].Value]" --output table
   |  i-268891be99ab9baf6 |  t3.micro    |  running |  shop |
   |  i-cfda7e2ed5dbfa9e8 |  m5.2xlarge  |  running |  None |
   ```
5. Log groups that keep logs forever show `None` retention:

   ```
   $ aws logs describe-log-groups --query "logGroups[].[logGroupName,retentionInDays]" --output text
   /notes/api-debug	None
   /shop/app	14
   /shop/old-cron	None
   ```
6. A bucket with no lifecycle rule answers with an error:

   ```
   $ aws s3api get-bucket-lifecycle-configuration --bucket shop-logs-123456789012
   aws: [ERROR]: An error occurred (NoSuchLifecycleConfiguration) when calling the
   GetBucketLifecycleConfiguration operation: The lifecycle configuration does not exist
   ```

### 5. Reading a Cost and Usage Report

The detailed bill is the **Cost and Usage Report** (CUR, now called Data
Exports): CSV or Parquet files in S3, one row per resource per usage type per
hour or day. The lab's `/lab/billing/cur.csv` is a small, made-up November in
that shape. Summing cost by service with awk:

```
$ awk -F, 'NR>1 {s[$2]+=$6} END {for (k in s) printf "%.2f %s\n", s[k], k}' /lab/billing/cur.csv | sort -rn
408.02 AmazonEC2
49.72 AWSDataTransfer
45.90 AmazonCloudWatch
28.54 AmazonRDS
7.20 AmazonVPC
5.80 AmazonS3
```

And by usage type (column 3), top five:

```
290.88 APS3-BoxUsage:m5.2xlarge
50.40 APS3-NatGateway-Bytes
43.72 APS3-DataTransfer-Out-Bytes
40.32 APS3-NatGateway-Hours
30.00 APS3-DataProcessing-Bytes
```

`APS3` is the code for ap-south-1. Note that NAT gateway charges appear under
**AmazonEC2** (Cost Explorer shows them as "EC2-Other"), which is why people
miss them. In real accounts you would use **Cost Explorer** (group by service,
usage type or tag) or query the CUR with Athena. The fake AWS has no real
billing data: `aws ce get-cost-and-usage` returns an empty `ResultsByTime`.

### 6. Tags for cost allocation

Tags like `Project=shop`, `Env=prod`, `Owner=ravi` let the bill be split per
team. Two steps: tag every resource (enforce with Terraform `default_tags` in
the provider and with tag policies), and **activate** the tag keys as cost
allocation tags in the Billing console, after which they appear as
`resource_tags_user_project` columns in the CUR. Rows with an empty tag are
"unallocated" money that nobody owns; in the lab's bill that is about $388 of
$545.

### 7. Budgets and alerts

A budget watches spend and emails or notifies SNS. It does **not** stop
anything (Budget Actions can apply an IAM deny policy or stop instances, but
only if you configure them).

```
$ cat budget.json
{"BudgetName":"monthly-10-usd","BudgetLimit":{"Amount":"10","Unit":"USD"},"TimeUnit":"MONTHLY","BudgetType":"COST"}
$ aws budgets create-budget --account-id 123456789012 --budget file://budget.json \
    --notifications-with-subscribers file://notif.json
$ aws budgets describe-notifications-for-budget --account-id 123456789012 --budget-name monthly-10-usd
{
    "Notifications": [
        {
            "NotificationType": "ACTUAL",
            "ComparisonOperator": "GREATER_THAN",
            "Threshold": 80,
            "ThresholdType": "PERCENTAGE"
        },
        {
            "NotificationType": "FORECASTED",
            "ComparisonOperator": "GREATER_THAN",
            "Threshold": 100,
            "ThresholdType": "PERCENTAGE"
        }
    ]
}
```

`notif.json` is a list of `{"Notification": {...}, "Subscribers":
[{"SubscriptionType": "EMAIL", "Address": "ravi@example.com"}]}`. Real billing
data arrives with a delay of hours, so budgets are a safety net, not a
real-time brake. FORECASTED alerts also need some weeks of usage history
before AWS starts forecasting. Also enable **Cost Anomaly Detection** (free), which emails
when a service's spend jumps far above its normal pattern. The fake AWS stores
budgets and notifications but has no spend, and it does not implement
`describe-subscribers-for-notification`.

### 8. Paying less for what you keep

| Option | Discount vs on-demand (about) | Commitment | Good for |
|---|---|---|---|
| Rightsizing | whatever you cut | none | first step, always |
| Savings Plans (Compute) | up to about 66% | $/hour for 1 or 3 years | steady baseline across EC2, Fargate, Lambda |
| Reserved Instances | up to about 72% | one instance type, 1 or 3 years | steady RDS, specific EC2 |
| Spot instances | up to about 90% | can be taken back with 2 minutes' notice | batch jobs, CI runners, stateless workers |
| Graviton (ARM) types | about 20% cheaper per hour | rebuild images for arm64 | most Linux workloads |
| Turn off at night | about 65% for dev | a schedule | dev and test environments |

Order matters: **remove waste, then rightsize, then commit**. Buying a
3-year plan for an oversized, forgotten server locks in the waste.

| AWS | Azure | GCP |
|---|---|---|
| Cost Explorer | Cost Management + Billing | Cloud Billing reports |
| AWS Budgets | Budgets (Cost Management) | Budgets and alerts |
| Cost and Usage Report | Cost exports | Billing export to BigQuery |
| Savings Plans / RIs | Savings plan / Reservations | Committed use discounts |
| Spot instances | Spot VMs | Spot VMs |

## Do it
Open the lab: a messy account is waiting. You will find unattached volumes,
an idle Elastic IP, orphaned snapshots, an untagged oversized instance, log
groups with no retention and a bucket with no lifecycle rule; read last
month's bill with awk to find the top service, the NAT gateway cost and the
untagged spend; clean everything up without touching the live shop; and create
a budget with ACTUAL and FORECASTED email alerts.

## Check yourself
Take the quiz: how each meter runs, which traps keep billing when "stopped",
NAT gateway and data transfer costs, tags, budgets, and the order of savings.

## Interview angle
Expect "our AWS bill doubled, how do you investigate?", "what costs money even
when nothing is running?", "how would you cut this bill by 30%?" and "Savings
Plans vs Reserved Instances vs Spot". Interviewers listen for: Cost Explorer
grouped by service and usage type first, NAT gateway and data transfer as
usual suspects, tags and owners, budgets plus anomaly detection, and "waste,
then rightsize, then commit". In AI-pair rounds you may review a cleanup
script an AI wrote: look for deletes without a dry run, deleting snapshots that
are the only backup, no tag filter (it would delete production), and no
region loop.
