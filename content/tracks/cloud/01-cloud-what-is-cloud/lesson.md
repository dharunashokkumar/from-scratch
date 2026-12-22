---
id: cloud-what-is-cloud
title: What "the cloud" really is
track: cloud
level: 0
minutes: 35
prerequisites: [net-http1, docker-why-containers]
skills: [cloud-models, iaas-paas-saas, capex-opex, aws-cli, jmespath-query, s3-basics]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Almost every backend, DevOps or SRE job today runs its code on someone else's
computers: AWS, Azure or Google Cloud. The first interview question is often
"what is the cloud, really?" and a fuzzy answer ("servers on the internet")
tells the interviewer you have only used it through a tutorial. A clear answer
(renting data-centre pieces by the minute through an API, who manages what in
IaaS, PaaS and SaaS, why companies trade a big up-front bill for a monthly
one) shows you understand the thing you will be paid to run. This lesson also
gives you your first real tool: the AWS command line, which you will use in
every lesson after this one.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi wants to start a small shop. He has two choices.

**Choice 1, build his own building (on-premises).** He buys land, pays a
builder, buys a generator, hires a watchman, and waits six months. He pays
lakhs of rupees before he sells one thing. If the shop is quiet, the empty
building still costs money. If Diwali brings ten times more customers, he
cannot add a floor in one night.

**Choice 2, rent space in a huge mall (the cloud).** The mall owner already
built the building, the power backup, the lifts and the security. Ravi walks
to the mall office, fills in a form, gets the keys to a shop unit in ten
minutes, and pays rent **by the hour he uses it**. During Diwali he rents two
more units for one week and gives them back after. He never sees the
generator room, he just uses the power.

The mall even offers three ways to rent:

- an **empty unit** where Ravi brings his own shelves, staff and stock,
- a **ready kiosk** with shelves and a billing machine already fitted, he only
  brings stock,
- a **food court counter** where he just buys a meal that someone else cooked.

Now map each word to the picture:

- cloud = the mall (someone else's huge building, rented out in small pieces)
- cloud provider (AWS, Azure, GCP) = the mall company that owns and runs it
- on-premises (on-prem) = Ravi's own building (you buy and run everything)
- data centre = the actual building with power, cooling and guards
- region = one mall in one city (Mumbai mall, Singapore mall)
- account = Ravi's tenant file in the mall office (who he is, what he rents, his bill)
- API = the mall office counter (every request, by form, phone or app, ends up here)
- console = the friendly website version of the counter (click buttons)
- CLI = typing your request on a form (`aws s3 mb ...`)
- IaC (Terraform) = a written list "I want these 5 units" the office keeps in sync
- IaaS = the empty unit (you run everything inside: OS, software, data)
- PaaS = the ready kiosk (the provider runs the OS and the software; you bring code and data)
- SaaS = the food court meal (you only use the finished app)
- serverless = paying per customer served, not per hour the unit is open
- elasticity = renting extra units for Diwali and returning them after
- pay-as-you-go = rent counted by the hour (or second), billed monthly
- CapEx = paying lakhs up front to build (capital expense)
- OpEx = paying monthly rent from normal income (operating expense)

The ways to rent, side by side:

```
model        what you rent                 you manage                   provider manages            example
-----------  ----------------------------  ---------------------------  --------------------------  -------------------
on-prem      nothing, you own it           EVERYTHING: building, power, nothing                     your own server room
                                           servers, OS, app, data
IaaS         virtual machines, disks,      OS, patches, runtime, app,   hardware, building, network AWS EC2, Azure VMs,
             networks                      data                         virtualisation             GCP Compute Engine
PaaS         a platform that runs your     your code and your data      also OS, patching, runtime, AWS RDS, Elastic
             code or database                                           scaling knobs              Beanstalk, Heroku
serverless   "run this function per        just the function code       everything else, even       AWS Lambda, Azure
(FaaS)       request"                      and its settings             when it runs                Functions
SaaS         a finished app                your data and your users     the whole app               Gmail, Slack, Zoho
```

🎬 **What happens when Ravi rents his first storage, step by step.** Ravi
opens a terminal in the lab, which already holds test keys for account
`123456789012` and region `ap-south-1`.

```
event                                           state after it
----------------------------------------------  --------------------------------------------------
aws sts get-caller-identity                     CLI signs an HTTPS request with Ravi's key and sends
                                                it to the STS API. Answer: Account 123456789012,
                                                Arn ...:user/moto. Nothing created, nothing billed.
aws ec2 describe-regions                        API returns the list of regions (39 in the fake AWS).
                                                Still nothing created.
aws s3 mb s3://shop-assets-123456789012         API call CreateBucket in ap-south-1.
                                                Account now owns 1 bucket, 0 objects.
                                                Meter starts: storage is billed per GB-month.
aws s3 cp site/index.html s3://shop-assets-...  API call PutObject. Bucket: 1 object,
                                                key site/index.html, 55 bytes.
aws s3 ls s3://shop-assets-... --recursive      API call ListObjectsV2. Prints the one object.
                                                (Reads cost a tiny amount per 1000 requests.)
aws s3 mb s3://shop-assets-123456789012 again   API says BucketAlreadyOwnedByYou: the name is taken
                                                (by you). Nothing changes. The loop of "ask the API,
                                                get an answer" stops here.
```

What if Ravi had built his own server room for the shop's Diwali peak? He
would pay for ten servers all year to use them for one week, which is exactly
the waste the cloud's pay-as-you-go model removes.

## Learn

### 1. The one-sentence definition

**The cloud is renting pieces of someone else's data centre (computers,
disks, networks and ready-made services) by the minute or second, and
asking for them through an API instead of a purchase order.**

Each part of that sentence matters:

1. **Someone else's data centre.** AWS, Microsoft and Google own buildings
   full of servers. You never touch the hardware.
2. **Pieces.** You do not rent a whole server room. You rent "one virtual
   machine with 2 CPUs and 1 GB RAM" or "55 bytes of storage".
3. **By the minute or second.** You pay only while the thing exists. Delete
   it and the meter stops.
4. **Through an API.** Every action, even a click on the website, becomes an
   HTTPS request to the provider's API. That is why the cloud can be fully
   automated, and why scripts, Terraform and CI pipelines can build whole
   systems in minutes.

### 2. On-premises vs cloud, and CapEx vs OpEx

| Question | On-premises | Cloud |
|---|---|---|
| Time to get a new server | weeks (buy, ship, rack, cable) | about a minute |
| Money | big up-front purchase (**CapEx**) | monthly bill for what you used (**OpEx**) |
| Unused capacity | you already paid, it sits idle | delete it, stop paying |
| Sudden 10x traffic | cannot buy servers tonight | add more in minutes (**elasticity**) |
| Who fixes a dead disk | your team, at 3 AM | the provider |
| Control and long-run cost | full control, can be cheaper when load is steady and huge | less control, can get expensive if you leave things running |

**CapEx** (capital expenditure) means buying assets up front, like a lakh-rupee
server you use for five years. **OpEx** (operating expenditure) means paying
as you go, like rent. Start-ups love OpEx because they keep their cash. Large
companies with steady, huge load sometimes move parts back on-prem because,
at that size, owning is cheaper. Neither is always right: interviewers like
hearing that trade-off.

### 3. IaaS, PaaS, SaaS and serverless

The question behind every model is: **where does your work stop and the
provider's work start?**

1. **IaaS (Infrastructure as a Service)**: you rent virtual machines, disks
   and networks. You install and patch the OS, the runtime and the app. AWS
   EC2 is the classic example.
2. **PaaS (Platform as a Service)**: you hand over your code or your database
   schema and the provider runs the OS, patches and runtime. AWS RDS (managed
   Postgres) and Elastic Beanstalk are examples.
3. **Serverless / FaaS (Function as a Service)**: a kind of PaaS where you
   upload one function and pay per request and per millisecond it runs. Idle
   costs zero. AWS Lambda is the example (lesson 15).
4. **SaaS (Software as a Service)**: you just use a finished app. Gmail,
   Slack, Zoho Books.

A quick test: **"Who installs the operating system security update?"** You
means IaaS. The provider, while you still write code or SQL, means PaaS or
serverless. Nobody asks you anything, you just log in, means SaaS.

### 4. Elasticity and pay-as-you-go, with numbers

Ravi's shop needs 2 small servers on a normal day and 10 during the Diwali
week. Prices here are **examples only**: a small server in Mumbai costs very
roughly one rupee an hour (check the provider's pricing page for the real,
current number for your region and size).

1. On-prem: he must buy for the peak, 10 servers, all year:
   `10 servers x 24 h x 365 days = 87,600 server-hours paid`.
2. Cloud: `2 x 24 x 358 days + 10 x 24 x 7 days = 17,184 + 1,680 = 18,864
   server-hours`.
3. He pays for about 22% of what the on-prem plan needed, and he never waited
   for a delivery truck.

**Elasticity** is that up-and-down. **Pay-as-you-go** is the billing that makes
it worth it. The trap is the other side: things you forget to delete keep
billing you every hour (lesson 19 is about cost).

### 5. The three big providers and their names

The ideas are the same everywhere; only the names change.

| Thing | AWS | Azure | GCP |
|---|---|---|---|
| Virtual machine | EC2 | Virtual Machines | Compute Engine |
| Object storage | S3 | Blob Storage | Cloud Storage |
| Managed Postgres | RDS | Azure Database for PostgreSQL | Cloud SQL |
| Functions | Lambda | Azure Functions | Cloud Run functions |
| Private network | VPC | Virtual Network (VNet) | VPC |
| Identity and access | IAM | Entra ID + Azure RBAC | Cloud IAM |
| Command line | `aws` | `az` | `gcloud` |
| Your billing container | account | subscription | project |

AWS has the biggest share, so this track uses it as the main example.

### 6. Four ways to talk to a cloud

All four end up as the **same API call**:

1. **Console**: the website. Good for looking around, bad for repeating.
2. **CLI**: `aws ...` in a terminal. Good for checks and scripts.
3. **SDK / API**: code (Python boto3, Go SDK) calling the same HTTPS API.
4. **IaC (Infrastructure as Code)**: Terraform or CloudFormation files that
   describe what should exist (lesson 17). Best for real systems.

You can see the raw API under the CLI. In the lab, `--debug` shows the request
the CLI builds (trimmed here):

```
botocore.endpoint - DEBUG - Making request for OperationModel(name=DescribeAvailabilityZones) ...
'body': {'Action': 'DescribeAvailabilityZones', 'Version': '2016-11-15'}, 'url': 'http://localhost:4566/'
'Authorization': b'AWS4-HMAC-SHA256 Credential=test/20261221/ap-south-1/ec2/aws4_request, ...
```

The `Authorization` header is the **signature** made from your secret key. On
real AWS the URL is `https://ec2.ap-south-1.amazonaws.com/`; in the lab it is
the fake AWS on `localhost:4566`.

### 7. What an account is

An **AWS account** is a container with a 12-digit number (ours is
`123456789012`). It holds everything you create, it is the boundary for the
bill, and it is a security wall: by default nothing in one account can touch
another account. Companies run many accounts (dev, staging, prod) grouped in
an **organization**. The first login of a new account is the **root user**,
which is so powerful you lock it away after day one (lesson 4).

### 8. Your first CLI session, walked through

The lab's CLI is already configured by environment variables, so you can type
right away. Every output below is from a real run in the lab.

1. **Who am I?** Always the first command in a new terminal:

   ```
   $ aws sts get-caller-identity
   {
       "UserId": "AKIAIOSFODNN7EXAMPLE",
       "Account": "123456789012",
       "Arn": "arn:aws:sts::123456789012:user/moto"
   }
   ```

   `Account` is the 12-digit account. `Arn` (Amazon Resource Name) is the
   full name of who you are. In real life this one command stops you from
   deleting things in production when you thought you were in dev.

2. **Pick what you want with `--query`.** `--query` uses a small language
   called **JMESPath** to cut the JSON down before printing:

   ```
   $ aws sts get-caller-identity --query Account --output text
   123456789012
   ```

3. **Choose the shape with `--output`.** Same data, three shapes:

   ```
   $ aws ec2 describe-regions --region-names ap-south-1 us-east-1 --output text
   REGIONS	ec2.ap-south-1.amazonaws.com	opt-in-not-required	ap-south-1
   REGIONS	ec2.us-east-1.amazonaws.com	opt-in-not-required	us-east-1

   $ aws ec2 describe-regions --region-names ap-south-1 us-east-1 \
       --query "Regions[].[RegionName,Endpoint]" --output table
   ------------------------------------------------
   |                DescribeRegions               |
   +-------------+--------------------------------+
   |  ap-south-1 |  ec2.ap-south-1.amazonaws.com  |
   |  us-east-1  |  ec2.us-east-1.amazonaws.com   |
   +-------------+--------------------------------+
   ```

   `json` (default) is for programs, `table` is for your eyes, `text` is for
   shell scripts (tab-separated, easy to put in a variable).

4. **JMESPath basics** you will use all the time:

   | Pattern | Meaning | Example |
   |---|---|---|
   | `Regions[]` | every item of a list | `Regions[].RegionName` |
   | `[0]` | the first item | `Regions[0].RegionName` |
   | `[?cond]` | filter | `Regions[?RegionName=='ap-south-1']` |
   | `starts_with(a, 'x')` | text test | `Regions[?starts_with(RegionName, 'ap-')]` |
   | `length(x)` | count | `length(Regions)` |
   | `{name: A}` | rename fields | `Regions[0:3].{name: RegionName, optin: OptInStatus}` |

   ```
   $ aws ec2 describe-regions --query "length(Regions[?starts_with(RegionName, 'ap-')])" --output text
   14
   ```

### 9. Your first bucket, and your first error

1. **Rent storage.** S3 stores files ("objects") in "buckets". Bucket names
   are global across all AWS customers, so we add the account number:

   ```
   $ aws s3 mb s3://shop-assets-123456789012
   make_bucket: shop-assets-123456789012
   $ aws s3 cp site/index.html s3://shop-assets-123456789012/site/index.html
   upload: site/index.html to s3://shop-assets-123456789012/site/index.html
   $ aws s3 ls s3://shop-assets-123456789012 --recursive
   2026-12-21 15:22:40         55 site/index.html
   ```

2. **The same thing through the lower-level API.** `aws s3` is a friendly
   layer; `aws s3api` maps one-to-one to API calls:

   ```
   $ aws s3api list-objects-v2 --bucket shop-assets-123456789012 \
       --query "Contents[?Key=='site/index.html'].Size" --output text
   55
   ```

3. **Errors are answers too.** Creating the bucket again:

   ```
   make_bucket failed: s3://shop-assets-123456789012 An error occurred (BucketAlreadyOwnedByYou)
   when calling the CreateBucket operation: Your previous request to create the named bucket
   succeeded and you already own it.
   ```

   The part in brackets is the **error code**. Search for it, never just the
   message.

### 10. Where the fake AWS differs from the real one

The lab runs **moto**, a fake AWS, inside your container. It answers the same
API calls with the same JSON shapes, so every command here works the same on
a real account. Differences to keep in mind: it does not check permissions
(every call is allowed), it sends no real network packets, virtual machines
never boot, it lists 39 regions including GovCloud and China (real accounts
only see those with special access), and **nothing is billed**. On a real
account, every `mb`, every VM and every GB costs money until you delete it.

## Do it
Open the lab. You will check who you are, list regions three ways, count the
Asia Pacific regions with a JMESPath filter, create the `shop-assets` bucket,
upload Ravi's home page and read its size back through the API, then sort
three services into IaaS, PaaS and SaaS.

## Check yourself
Take the quiz: CapEx vs OpEx, the three service models, elasticity maths,
`--query` and `--output`, and the order of a first CLI session.

## Interview angle
"Explain the cloud to a non-technical person" and "IaaS vs PaaS vs SaaS with an
example of each" are classic warm-ups. Strong answers use the "who patches the
OS?" test, mention the API (everything is automatable), and give a real
trade-off: elasticity and no up-front cost versus bills that grow if you forget
things, plus less control. Expect a follow-up on when on-prem still wins.
