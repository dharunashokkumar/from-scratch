---
id: cloud-shared-responsibility
title: The shared responsibility model
track: cloud
level: 0
minutes: 40
prerequisites: [cloud-regions-azs]
skills: [shared-responsibility, s3-public-access, security-group-audit, access-key-hygiene, least-privilege-intro]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
"AWS is secure, so my app is secure" is the most expensive sentence in the
cloud. AWS keeps its buildings, hardware and its own software safe, but almost
every cloud breach you read about was a **customer** mistake: a storage bucket
anyone could read, an access key pushed to GitHub, SSH open to the whole
internet, a user with admin rights it never needed. The **shared
responsibility model** is the line that says who must do what. Interviewers
use it to see whether you know which half is your job, and the first week of
many DevOps jobs is exactly this lab: audit an account someone else built and
close the holes.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi rents a flat in a big **apartment society**.

The **builder and the society** look after the things Ravi cannot even reach:
the foundation and the walls, the compound wall, the guard at the main gate,
the lifts, the water tank, the power backup. If the lift breaks, it is the
society's job.

Ravi looks after **his own flat**: locking his door, deciding who gets a copy
of his key, not leaving a window open, keeping his valuables in the
cupboard, and the cooking he does in his kitchen. If he leaves his door wide
open and his laptop is stolen, the society guard did nothing wrong.

Some flats come **fully furnished and serviced**: the owner also fixes the
fridge and the geyser. Then Ravi does less, but he **still** decides who gets
a key and what he keeps inside. That never moves to someone else.

Now map each word:

- AWS = the builder and the society (security **OF** the cloud)
- customer (you) = Ravi in his flat (security **IN** the cloud)
- data centre, hardware, hypervisor = the building's foundation, walls and lifts
- EC2 (IaaS) = an empty flat: Ravi fits the lock, paints, fixes the plumbing (patches the OS)
- RDS, Lambda (PaaS, serverless) = a serviced flat: the owner fixes the appliances (OS, engine)
- S3 bucket = a cupboard in the flat (AWS builds the cupboard, you choose who opens it)
- public bucket = leaving the cupboard open on the corridor
- access key = a copy of the flat key; leaked key = a key copy dropped in the market
- security group open on 0.0.0.0/0 port 22 = a ladder left at the window for anyone in town
- admin policy on a small job's user = giving the newspaper boy the master key
- Block Public Access = a lock on the cupboard that refuses to stay open, even if someone tries

Who does what, as the service changes (AWS = them, YOU = you):

```
layer                              EC2 (IaaS)   RDS (PaaS)   Lambda (serverless)  S3 (storage)
---------------------------------  -----------  -----------  -------------------  ------------
buildings, power, guards           AWS          AWS          AWS                  AWS
servers, disks, network hardware   AWS          AWS          AWS                  AWS
hypervisor / virtualisation        AWS          AWS          AWS                  AWS
operating system patches           YOU          AWS          AWS                  AWS
database / runtime patches         YOU          AWS          AWS                  -
network rules (security groups)    YOU          YOU          YOU (if in a VPC)    -
your code                          YOU          -            YOU                  -
your data and its encryption       YOU          YOU          YOU                  YOU
who can access it (IAM, policies)  YOU          YOU          YOU                  YOU

The further right you go, the more AWS does.
The last two rows NEVER move to AWS.
```

🎬 **What the audit does, step by step.** You inherit the account of a
contractor who left. State at the start: bucket `notes-backups-...` with ACL
`public-read`, security group `notes-api-sg` with SSH from `0.0.0.0/0`, user
`old-deployer` with 2 keys (one leaked on GitHub) and an inline policy
`everything` (Action `*`, Resource `*`).

```
command                                        state after it
---------------------------------------------  ----------------------------------------------------
aws s3api get-bucket-acl (notes-backups)       you SEE: AllUsers READ -> anyone can read DB backups
aws s3api put-bucket-acl ... --acl private     grants: owner FULL_CONTROL only. Not public.
aws s3api put-public-access-block ... 4 x true bucket: public ACLs blocked AND ignored, public
                                               policies blocked. A future mistake is refused.
describe-security-groups (notes-api-sg)        you SEE: tcp 443 0.0.0.0/0, tcp 22 0.0.0.0/0
revoke-security-group-ingress 22 0.0.0.0/0     rules: tcp 443 0.0.0.0/0
authorize-security-group-ingress 22 office/32  rules: tcp 443 0.0.0.0/0, tcp 22 203.0.113.10/32
list-access-keys old-deployer                  you SEE: 2 Active keys, one is the leaked one
update-access-key leaked --status Inactive     leaked key: Inactive (calls with it now fail)
delete-access-key leaked                       old-deployer: 1 Active key (the CI one)
policy-eval old-deployer iam:CreateUser        ALLOW  (inline "everything" = full admin)
delete-user-policy everything                  old-deployer: no policies at all
put-user-policy upload-backups                 allows ONLY s3:PutObject on notes-backups/*
policy-eval old-deployer s3:PutObject backups  ALLOW          (CI keeps working)
policy-eval old-deployer iam:CreateUser        IMPLICIT_DENY  (no longer an admin)
policy-eval old-deployer s3:GetObject backups  IMPLICIT_DENY  (cannot even read the backups)
next finding?                                  none left: the audit loop stops here
```

What if you only delete the leaked key but leave the `everything` policy? The
next key that leaks from that user is again a master key to the whole account.

## Learn

### 1. The line in one sentence

**AWS is responsible for security OF the cloud; you are responsible for
security IN the cloud.**

1. **Of the cloud (AWS)**: physical buildings and guards, the hardware, the
   global network, the hypervisor that splits a server into VMs, and the
   software that runs the managed services themselves.
2. **In the cloud (you)**: everything you put there and every setting you
   choose: your data, who can access it (IAM), network rules, encryption
   settings, your OS on EC2, your code, your keys.

Azure and Google Cloud use the same idea (Google calls its version "shared
fate", meaning it also gives you safe defaults and tools).

### 2. The line moves with the service

The more the provider manages, the more of the stack is "theirs":

1. **EC2 (IaaS)**: you patch the guest OS, install the database, configure the
   firewall on the instance and the security group.
2. **RDS (PaaS)**: AWS patches the OS and the Postgres engine (in a maintenance
   window you pick). You still own the database users and passwords, the
   security group, whether it is publicly accessible, encryption, backups
   retention, and the data.
3. **Lambda (serverless)**: AWS runs and patches the servers and the language
   runtime. You own the function code, its libraries, its IAM role, and what
   it logs.
4. **S3**: AWS keeps the storage durable and available. You decide who can read
   and write, and whether objects are encrypted.

Two rows never move: **your data** and **who can access it**.

### 3. The four customer mistakes behind most breaches

1. **Public storage.** A bucket readable by `AllUsers` (anyone, no login).
   Many leaks of millions of customer records came from exactly this. Real
   AWS now makes new buckets private with Block Public Access on by default
   (since April 2023), so this usually happens when someone turns it off "to
   make a quick share work".
2. **Leaked long-lived keys.** An access key in a git repo, a Docker image or
   a pasted log. Bots scan public GitHub within minutes and use leaked keys to
   run crypto miners or steal data. In 2016 Uber's attackers found AWS
   credentials in a code repository and downloaded data on 57 million people.
3. **Open management ports.** SSH (22) or RDP (3389) or a database port (5432)
   open to `0.0.0.0/0`. Every IP on the internet can try to log in.
4. **Too much permission.** Admin rights on a user or role that needs one
   action. In the 2019 Capital One breach, an attacker got a server's role
   credentials through a misconfigured firewall, and the role could list and
   read far more S3 data than it needed.

Gartner predicted in 2019 that through 2025, 99% of cloud security failures
would be the customer's fault. The fixes are boring settings, which is good
news: you can check them with the CLI.

### 4. Finding a public bucket, walked through

1. List the buckets:

   ```
   $ aws s3 ls
   2026-12-21 15:31:13 shop-assets-123456789012
   2026-12-21 15:31:14 notes-backups-123456789012
   ```

2. Read each bucket's ACL (access control list), keeping only who and what:

   ```
   $ aws s3api get-bucket-acl --bucket notes-backups-123456789012 \
       --query "Grants[].[Grantee.URI,Permission]" --output text
   None	FULL_CONTROL
   http://acs.amazonaws.com/groups/global/AllUsers	READ
   ```

   `None FULL_CONTROL` is the owner (a canonical user id, so no URI).
   `AllUsers READ` means **anyone on the internet** can list the bucket.

3. Check the safety lock:

   ```
   $ aws s3api get-public-access-block --bucket notes-backups-123456789012
   An error occurred (NoSuchPublicAccessBlockConfiguration) ... The public access block configuration was not found
   ```

   No lock at all. Compare the healthy bucket:

   ```
   $ aws s3api get-public-access-block --bucket shop-assets-123456789012 --output table
   ||  BlockPublicAcls        |  True ||
   ||  BlockPublicPolicy      |  True ||
   ||  IgnorePublicAcls       |  True ||
   ||  RestrictPublicBuckets  |  True ||
   ```

4. Fix both layers: `put-bucket-acl --acl private`, then
   `put-public-access-block` with all four `true`. The four switches:

   | Setting | What it does |
   |---|---|
   | BlockPublicAcls | refuse NEW public ACLs |
   | IgnorePublicAcls | ignore any public ACL that already exists |
   | BlockPublicPolicy | refuse a bucket policy that makes it public |
   | RestrictPublicBuckets | even an existing public policy only works for AWS services and this account |

   Turn them on for the whole **account** too
   (`aws s3control put-public-access-block --account-id ...`) unless you
   really host a public website from S3 (and then prefer CloudFront in front).

### 5. Finding SSH open to the world

1. Ask EC2 for every security group that allows port 22 from anywhere:

   ```
   $ aws ec2 describe-security-groups --filters Name=ip-permission.cidr,Values=0.0.0.0/0 \
       Name=ip-permission.from-port,Values=22 --query "SecurityGroups[].GroupName" --output text
   notes-api-sg
   ```

2. Look at its rules:

   ```
   +-----+------+------+--------------+
   |  tcp|  443 |  443 |  0.0.0.0/0   |
   |  tcp|  22  |  22  |  0.0.0.0/0   |
   +-----+------+------+--------------+
   ```

   443 open to everyone is fine: it is a public HTTPS API. 22 is not.

3. Revoke the exact rule and add a narrow one (`/32` = one single address):

   ```
   +-----+------+------+--------------------+
   |  tcp|  443 |  443 |  0.0.0.0/0         |
   |  tcp|  22  |  22  |  203.0.113.10/32   |
   +-----+------+------+--------------------+
   ```

   Even better in real life: no SSH port at all, and use AWS Systems Manager
   Session Manager, which needs no open inbound port (lesson 10).

### 6. A leaked access key: the order matters

1. **Deactivate** the leaked key first (`update-access-key --status
   Inactive`). It stops working at once, and you can re-enable it if you
   picked the wrong one.
2. Check nothing that matters broke (CI still uses the other key).
3. **Delete** it.
4. Look at CloudTrail (lesson 18) for what the key did while it was public.
5. Ask why a long-lived key existed at all: CI systems should use roles with
   short-lived credentials (lesson 6).

```
$ aws iam list-access-keys --user-name old-deployer --query "AccessKeyMetadata[].[AccessKeyId,Status]" --output table
|  AKIARZPUZDIKIJC65GC2 |  Active  |      <- the leaked one (from leaked-key.txt)
|  AKIARZPUZDIKB3NE4I3X |  Active  |
... update-access-key --status Inactive, then delete-access-key ...
|  AKIARZPUZDIKB3NE4I3X |  Active  |
```

(Ids are random in every lab run.)

### 7. Too much permission: shrink it, then prove it

The inline policy on `old-deployer`:

```json
{"Version": "2012-10-17",
 "Statement": [{"Effect": "Allow", "Action": "*", "Resource": "*"}]}
```

`Action "*"` on `Resource "*"` is full admin. Replace it with exactly the one
thing the user does, then ask `policy-eval` (the lab's IAM decision tool,
because the fake AWS does not enforce permissions):

```
$ policy-eval --user old-deployer --action s3:PutObject --resource arn:aws:s3:::notes-backups-123456789012/db/new.sql
ALLOW
  reason  : allowed by identity policy old-deployer/upload-backups (inline), statement UploadBackupsOnly
$ policy-eval --user old-deployer --action iam:CreateUser --resource '*'
IMPLICIT_DENY
  reason  : no statement allows this action on this resource (default is deny)
```

That is **least privilege**: only what the job needs. Lessons 4 to 6 go deep.

### 8. Tools AWS gives you for your half

| Tool | What it finds |
|---|---|
| IAM Access Analyzer | resources shared outside your account, unused permissions |
| Trusted Advisor | open ports, public buckets, root without MFA |
| Security Hub | a checklist score against best-practice standards |
| GuardDuty | suspicious activity (a key used from an unusual country, crypto mining) |
| CloudTrail | who called which API, when, from where |
| AWS Config | records settings over time and flags rule breaks |

They are on the **customer** side of the line too: AWS provides them, you
must switch them on and read them.

### 9. Where the fake AWS differs

On real AWS a new bucket already has Block Public Access on and ACLs
disabled, so the lab's setup had to switch that off on purpose to recreate an
old account. The fake AWS also does not enforce Block Public Access when you
later call `put-bucket-acl --acl public-read` (real AWS refuses with
AccessDenied), and it does not enforce IAM at all. That is why you prove
permissions with `policy-eval` and prove settings by reading them back.

## Do it
Open the lab: an inherited account. Find the public bucket and lock it twice,
close SSH to the world while keeping HTTPS public, remove the leaked key
without breaking CI, shrink an admin user to one permission and prove it with
`policy-eval`, then sort six tasks into "aws" or "customer".

## Check yourself
Take the quiz: who patches what for EC2, RDS and Lambda, the four Block Public
Access switches, the safe order for a leaked key, and reading an ACL.

## Interview angle
"Explain the shared responsibility model" is a warm-up; the real test is a
follow-up like "so who patches the database on RDS?" or "a developer pushed an
access key to GitHub, what do you do in the first ten minutes?". Strong
answers name the line (of vs in), show how it moves from EC2 to Lambda, insist
that data and access are always yours, and give a concrete, ordered response
(deactivate, check, delete, investigate with CloudTrail, replace with roles).
