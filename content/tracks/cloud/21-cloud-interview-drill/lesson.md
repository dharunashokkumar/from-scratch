---
id: cloud-interview-drill
title: "Cloud interview drill: design, troubleshoot, cost and review a 3-tier app on AWS"
track: cloud
level: 3
minutes: 75
prerequisites: [cloud-break-fix, cloud-load-balancers-autoscaling, cloud-managed-databases, cloud-terraform-iac, cloud-cost-billing]
skills: [cloud-interview, cloud-system-design, high-availability, three-tier-architecture, cloud-security-review, cloud-cost-reasoning, explaining-tradeoffs]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
A cloud, DevOps or backend interview loop almost always has one round that
looks like this: a few **warm-up** questions ("region vs AZ?", "security group
vs NACL?"), one **design** question ("design a highly available, secure web
app on AWS"), a couple of **troubleshooting** questions ("users get 502s"),
something about **cost**, and now very often an **AI-pair** part: "here is an
IAM policy, Terraform or diagram an AI produced; what is wrong?". The same
knowledge you built in this track is tested in all of them. What decides the
result is the **shape** of your answers: do you ask before you draw, do you
walk a real request, do you name what breaks, what it costs and how it is
secured.

This lesson is the rehearsal. It gives you the answer framework, a fully worked
design for Ravi's shop (an Indian e-commerce startup), a hop-by-hop request
trace, and the habits for reviewing AI output. The interview questions at the end are the biggest
question bank of the track. The lab is the round itself: write the design, build
its core in the fake AWS with Terraform, review an AI's IAM policy, and answer a
rapid-fire round.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** A design interview is a **family meeting with an
architect who will build their house**. A good architect does not start
drawing a three-storey bungalow the moment she sits down. She first asks: how
many people live here, will the parents move in, what is the budget, is there
a water problem in this area? Then she sketches rooms, walks the family through
a normal morning in the house, asks "what if the power goes?", shows where the
locks are and who gets which key, and finally gives the cost in lakhs and where
it could be cut. The family (the interviewer) mostly judges **how she thinks**,
not whether the sketch is pretty.

- `clarifying requirements` = asking how many people, budget, special needs (users, peaks, data, rules)
- `numbers (scale estimate)` = "6 people, 2 cars, 1000 litres of water a day" (visits/day, peak x10, 20 GB of data)
- `boxes (tiers)` = rooms on the floor plan: gate, living room, kitchen, storeroom (ALB, app, database, S3)
- `availability zones` = two separate buildings in the same compound, each with its own power line
- `walking a request` = walking the family through a morning: gate, hall, kitchen, back (DNS, ALB, app, DB, response)
- `failure modes` = "what if the power goes / the tank leaks?" (instance dies, AZ dies, bad deploy)
- `Multi-AZ, Auto Scaling` = the inverter and the second water tank that take over by themselves
- `security` = locks on each door, and which key opens which room (security group chain, IAM roles)
- `cost` = the budget and where to save without making the house unsafe
- `AI-pair review` = checking a plan the junior draughtsman drew overnight: it looks complete, but the kitchen door opens onto the road

The stages of the round, and what each one is graded on:

```
stage               time    what you do                                    graded on
------------------  ------  ---------------------------------------------  ---------------------------------
warm-up             5 min   short, exact answers with one example          precise words, no rambling
clarify             5 min   ask about users, peaks, data, rules, team      asking BEFORE drawing
boxes               10 min  tiers, subnets, AZs, managed services          a design that fits the numbers
walk a request      5 min   one request hop by hop, with ports and rules   you understand how it really flows
failure modes       5 min   kill each box and one AZ, say what happens     no single point of failure left unnamed
security            5 min   SG chain, IAM roles, encryption, no SSH        least privilege by default
cost                5 min   biggest bills, how to cut them                 you know what costs money
troubleshoot        5 min   one incident, layer by layer                   a method, not guesses
AI-pair review      5 min   find what is wrong, fix it, say how to verify  never trusting output untested
```

🎬 **What one request does, step by step.** Priya in Chennai (public IP
198.51.100.7) opens shop.ravishop.in during the sale. The design from the lab,
in ap-south-1, two AZs:

```
hop  event                                         state after it
---  --------------------------------------------  ----------------------------------------------------------
1    browser asks DNS for shop.ravishop.in         Route 53 alias -> shop-alb-1.ap-south-1.elb.amazonaws.com
                                                   -> two ALB node IPs, one per AZ (1a and 1b)
2    TCP SYN 198.51.100.7:51514 -> ALB node :443   route: internet -> IGW -> public subnet 10.0.1.0/24
                                                   NACL: default allow; shop-alb-sg: 443 from 0.0.0.0/0 ALLOW
3    TLS handshake at the ALB                      ACM certificate for shop.ravishop.in; HTTPS ends here
4    ALB picks a target in shop-app-tg             healthy: 10.0.11.23 (1a), 10.0.12.41 (1b); picks 10.0.11.23
5    ALB node 10.0.1.25:40112 -> 10.0.11.23:8080   route: 10.0.0.0/16 local
                                                   shop-app-sg: 8080 from shop-alb-sg ALLOW (source is the ALB's SG)
6    app -> RDS endpoint shop-db...rds.amazonaws.com:5432
                                                   DNS -> 10.0.21.10 (primary in 1a); shop-db-sg: 5432 from
                                                   shop-app-sg ALLOW; standby 10.0.22.x copies every write
7    app -> S3 GetObject products/42.jpg           credentials from the instance role (no keys on disk);
                                                   route 0.0.0.0/0 -> NAT gateway (or an S3 gateway endpoint)
8    response 200 back the same way                SGs are stateful: replies allowed; ALB -> Priya's port 51514
--- the AZ ap-south-1a loses power ---
9    ALB health checks to 10.0.11.23 fail          target marked unhealthy, removed; DNS stops returning node 1a
10   RDS Multi-AZ fails over                       standby in 1b promoted; same endpoint name -> 10.0.22.x
                                                   (about a minute or two of failed DB connections)
11   Auto Scaling group sees 1 of min 2 healthy    launches a new app server in 1b (10.0.12.77)
12   Priya refreshes                               served by node 1b -> 10.0.12.41 -> DB in 1b: works;
                                                   nothing left in 1a is needed, the trace stops here
```

What if you jump straight to drawing (skip "clarify")? You might design a
multi-region, Kubernetes-based system for a 3-developer team with a tight
budget, and the interviewer marks you down for not asking the one question that
mattered: who will run this at 2 a.m.?

## Learn

### 1. The answer framework (say it out loud)

For any design question, walk these eight steps in order and tell the
interviewer which step you are on:

1. **Clarify.** Users and where they are, normal and peak load, the data and
   how precious it is, availability target, rules (data must stay in India),
   team size and budget, deadline.
2. **Estimate.** 50,000 visits a day is about 0.6 visits per second on
   average (50,000 / 86,400); with about 10 requests per visit that is 6
   requests per second, and with a 10x sale peak roughly 60 per second. Small: two or three modest
   app servers, not a fleet.
3. **Draw the boxes.** Edge (DNS, CDN), web/app tier, data tier, object
   storage, and the network around them (VPC, subnets, AZs).
4. **Walk one request** hop by hop (the trace above).
5. **Failure modes.** Kill each box, then one AZ, then a bad deploy.
6. **Security.** Network chain, identities, encryption, logging.
7. **Cost.** The two or three biggest bills and how you would cut them.
8. **Trade-offs and next steps.** What you chose not to do yet, and when you would.

### 2. The worked design for Ravi's shop

| Tier | AWS service | Where | Why |
|---|---|---|---|
| DNS + TLS | Route 53, ACM | global / ap-south-1 | alias to CloudFront and the ALB; free certificates |
| Edge | CloudFront (+ AWS WAF) | edge locations in India | images close to users, fewer bytes from the origin |
| Load balancer | ALB, internet-facing | public subnets, 1a + 1b | spreads traffic, health checks, TLS |
| App | EC2 in an Auto Scaling group (min 2) | private app subnets, 1a + 1b | survives one AZ; scales for sales |
| Database | RDS for PostgreSQL, Multi-AZ | private db subnets, 1a + 1b | managed backups and automatic failover |
| Images | S3 with Block Public Access | regional | durable, cheap, served via CloudFront |
| Outbound | one NAT gateway | public subnet 1a | patches for private servers |

Why not a single bigger EC2? It is a single point of failure: the Diwali
outages. Why not Kubernetes? Three developers and no on-call: EC2 with Auto
Scaling, or ECS on Fargate, is less to run. Why one region? The requirement is
"survive one AZ", and the data must stay in India; a second region is a later
step for disaster recovery (for example to ap-south-2, Hyderabad).

The network core you build in the lab, read back from the fake AWS:

```
$ aws ec2 describe-subnets --filters Name=vpc-id,Values=$VPC --query "sort_by(Subnets,&CidrBlock)[].[Tags[?Key==\`Name\`]|[0].Value,CidrBlock,AvailabilityZone,Tags[?Key==\`tier\`]|[0].Value]" --output table
------------------------------------------------------------
|                      DescribeSubnets                     |
+---------------+----------------+---------------+---------+
|  shop-public-1|  10.0.1.0/24   |  ap-south-1a  |  public |
|  shop-app-1   |  10.0.11.0/24  |  ap-south-1a  |  app    |
|  shop-app-2   |  10.0.12.0/24  |  ap-south-1b  |  app    |
|  shop-public-2|  10.0.2.0/24   |  ap-south-1b  |  public |
|  shop-db-1    |  10.0.21.0/24  |  ap-south-1a  |  db     |
|  shop-db-2    |  10.0.22.0/24  |  ap-south-1b  |  db     |
+---------------+----------------+---------------+---------+
```

(The sort is by text, so 10.0.11 comes before 10.0.2.) Every tier has one
subnet per AZ. Only the public route table points at the internet gateway; the
app and db subnets send `0.0.0.0/0` to the NAT gateway.

### 3. The security group chain

Each tier accepts traffic only from the **security group of the tier in
front of it**, never from a CIDR range:

```
$ aws ec2 describe-security-groups --filters Name=vpc-id,Values=$VPC Name=group-name,Values=shop-alb-sg,shop-app-sg,shop-db-sg --query "SecurityGroups[].[GroupName,GroupId,IpPermissions[0].FromPort,IpPermissions[0].UserIdGroupPairs[0].GroupId]" --output text
shop-alb-sg	sg-cf5e27b58371e1f8c	80	None
shop-app-sg	sg-3817b0d8c97af3d49	8080	sg-cf5e27b58371e1f8c
shop-db-sg	sg-399b1659d99ea81e4	5432	sg-3817b0d8c97af3d49
```

Read it as a chain: the app SG's source is the ALB SG's id, the DB SG's
source is the app SG's id. A new app server joins the chain just by being in
shop-app-sg; no IP list to update. In Terraform that is
`security_groups = [aws_security_group.alb.id]` inside the ingress block.

### 4. Failure modes, one box at a time

| What fails | What happens | What saves you |
|---|---|---|
| One app server | ALB health check `/health` fails, traffic goes to the others | target group health checks + ASG replaces it |
| One AZ | ALB node and targets in that AZ drop out | 2 AZs for ALB and ASG; RDS Multi-AZ failover |
| Primary database | standby promoted, same endpoint name | RDS Multi-AZ (writes pause for about a minute or two) |
| The single NAT gateway's AZ | private servers in the other AZ lose outbound internet | a second NAT gateway (more cost) or VPC endpoints |
| Bad deploy | errors rise on every server | rolling or blue-green deploy with health checks, quick rollback |
| Someone deletes data | rows or images gone | RDS point-in-time restore, S3 versioning |
| Sale traffic x10 | CPU and connections climb | ASG scaling policy, CloudFront for images, load test first |

Say the honest numbers: Multi-AZ is not zero downtime; failover takes time,
and the app must reconnect. Name the **single points of failure you kept on
purpose** (one NAT gateway) and why (cost).

### 5. Security, in the order the interviewer listens for it

1. **Network**: three subnet tiers; only the ALB and NAT in public subnets; the SG chain above; no SSH (use SSM Session Manager).
2. **Identity**: an IAM role on the app servers with only the actions it needs, no access keys anywhere, humans through SSO with MFA.
3. **Data**: TLS at CloudFront and the ALB; RDS and S3 encrypted at rest; S3 Block Public Access on; secrets in Secrets Manager.
4. **Detection**: CloudTrail, GuardDuty, alarms; WAF rules against common attacks.

### 6. Cost: name the drivers, not invented prices

The biggest bills in this design are usually **RDS Multi-AZ** (you pay for
two database instances), the **NAT gateway** (billed per hour even when idle,
plus per GB it processes), the **ALB** (per hour plus usage) and **data
transfer out** to the internet. Ways to cut: right-size and use Savings Plans
for the always-on minimum, scale in at night, serve images through CloudFront,
add an S3 gateway endpoint so S3 traffic skips the NAT gateway, lifecycle rules
for old objects, and Budgets with alerts. Always say "I would check the pricing
page for ap-south-1" rather than quoting a number you are not sure of.

### 7. Troubleshooting questions inside a design round

They reuse the checklists from the break-fix lesson. Typical ones and the
first thing to say:

1. **"Users see 502 Bad Gateway."** The ALB reached no healthy target or the
   target broke the connection: look at target health in shop-app-tg, the
   health check path and port, and the app SG allowing 8080 from the ALB's SG.
2. **"The app cannot reach the database."** Walk the chain: right endpoint and
   port, shop-db-sg allows 5432 from shop-app-sg, the DB is in the expected
   subnets, credentials and `pg_hba`/SSL settings.
3. **"Private servers cannot download updates."** The private route table's
   `0.0.0.0/0` must go to a NAT gateway that sits in a **public** subnet with
   its own route to the internet gateway.

### 8. The AI-pair part: review, do not trust

You get something an AI wrote and must find what is wrong, fix it and say how
you verify the fix. In the lab, an AI wrote this policy for the app servers
and said "ship it". Evaluate it before reading it twice:

```
$ policy-eval --policy ai-review/app-policy-ai.json --action s3:DeleteBucket --resource arn:aws:s3:::shop-prod-assets-123456789012
ALLOW
  request : arn:aws:iam::123456789012:user/learner -> s3:DeleteBucket on arn:aws:s3:::shop-prod-assets-123456789012
  reason  : allowed by identity policy app-policy-ai.json, statement AppStorage
$ policy-eval --policy ai-review/app-policy-ai.json --action iam:PassRole --resource arn:aws:iam::123456789012:role/admin
ALLOW
  request : arn:aws:iam::123456789012:user/learner -> iam:PassRole on arn:aws:iam::123456789012:role/admin
  reason  : allowed by identity policy app-policy-ai.json, statement LetTheAppLaunchWorkers
```

`s3:*` on `*` lets a compromised app server delete every bucket; `iam:PassRole`
on `*` lets it hand the admin role to a new instance or Lambda it creates,
which is a classic privilege escalation path. The fix is one statement with
`s3:GetObject` and `s3:PutObject` on `arn:aws:s3:::shop-prod-assets-123456789012/*`:

```
$ policy-eval --policy app-policy.json --action s3:GetObject --resource arn:aws:s3:::shop-prod-assets-123456789012/products/42.jpg
ALLOW
  request : arn:aws:iam::123456789012:user/learner -> s3:GetObject on arn:aws:s3:::shop-prod-assets-123456789012/products/42.jpg
  reason  : allowed by identity policy app-policy.json, statement ReadWriteProductImages
$ policy-eval --policy app-policy.json --action s3:DeleteBucket --resource arn:aws:s3:::shop-prod-assets-123456789012
IMPLICIT_DENY
  request : arn:aws:iam::123456789012:user/learner -> s3:DeleteBucket on arn:aws:s3:::shop-prod-assets-123456789012
  reason  : no statement allows this action on this resource (default is deny)
```

The same habit works for Terraform (look for `0.0.0.0/0` on database ports,
`publicly_accessible = true`, `skip_final_snapshot = true`, missing
`multi_az`) and for diagrams (a database in a public subnet, one AZ, keys in
user data). Say what you accept, what you reject, and the command that proves it.

### 9. What the fake AWS can and cannot show

In the lab, Terraform really creates the VPC, subnets, NAT gateway, security
groups, ALB, target group, DB subnet group and bucket in the fake AWS, and you
read them back with the CLI. It cannot boot the app servers or the RDS
instance, so the Auto Scaling group and the database stay in your design
document. In an interview that is normal too: you explain what you would build
and how you would check it.

### 10. The same design on Azure and GCP

| Part | AWS | Azure | GCP |
|---|---|---|---|
| Network | VPC, subnets | Virtual Network, subnets | VPC network, subnets |
| L7 load balancer | ALB | Application Gateway | External Application Load Balancer |
| Scaling servers | Auto Scaling group | Virtual Machine Scale Sets | Managed instance group |
| Managed Postgres, HA | RDS Multi-AZ | Azure Database for PostgreSQL (zone-redundant HA) | Cloud SQL (high availability) |
| Objects + CDN | S3 + CloudFront | Blob Storage + Azure Front Door | Cloud Storage + Cloud CDN |
| Firewall per instance | security group | network security group | firewall rules / tags |

### 11. Mistakes that sink candidates

1. Drawing before asking a single question.
2. One AZ, or a database in a public subnet.
3. "Open 0.0.0.0/0" or "give it admin" as a fix.
4. No failure modes, or claiming "zero downtime" for everything.
5. No idea what costs money.
6. Accepting AI output without running anything against it.

## Do it
Open the lab and treat it as the round: write /lab/design/architecture.md
for the scenario in /lab/drill/SCENARIO.txt, build the core (VPC over two AZs,
public/app/db subnets, NAT, security group chain, ALB, DB subnet group, private
encrypted bucket) with Terraform in /lab/drill, review the AI's IAM policy
with policy-eval and write a least-privilege one, then answer the rapid-fire
questions. Say every step out loud.

## Check yourself
Take the quiz: a mixed round over the whole track. Then work through
the interview questions, answering each one aloud before you read the model answer.

## Interview angle
This lesson is the interview angle. Habits that score: ask before you draw,
put numbers on the load, walk one request with ports and rules, kill each box
and one AZ, name the security group chain and the IAM role, know the two or
three biggest bills, and in any AI-pair question say what is wrong, the fix,
and the exact command that proves it.
