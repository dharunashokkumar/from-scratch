---
id: cloud-break-fix
title: "Cloud break-fix drill: an unreachable web server and an S3 Access Denied"
track: cloud
level: 3
minutes: 60
prerequisites: [cloud-routing-gateways, cloud-security-groups-nacls, cloud-ec2, cloud-iam-roles, cloud-iam-policies, cloud-storage-ebs-s3, cloud-dns-route53]
skills: [cloud-troubleshooting, vpc-reachability, network-acl-debugging, security-group-debugging, iam-access-denied, s3-bucket-policy, incident-response]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Two tickets fill most cloud on-call queues and most cloud troubleshooting
interviews: **"the site is down, the server does not answer"** and **"the app
gets Access Denied from S3"**. Both have the same trap: the cause can sit in
any one of six or seven places, and very often in two of them at once. People
who guess ("let me just open all ports", "let me give it S3 full access") make
the system less safe and still miss the second fault. People who walk a fixed
checklist, in the order a packet or a request really travels, find every fault
in minutes and can explain each one with evidence.

This lesson gives you the two checklists, shows each one running against a
broken account, and ends with a 40-minute drill in the fake AWS: five faults,
three on the network path and two in IAM, plus protections you must not break
while fixing them.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Ravi runs a small shop inside a **gated apartment
society** in Mumbai. Customers come from the public road. His shop assistant
also fetches stock from the society's **storeroom**. One morning customers
cannot reach the shop, and the assistant comes back from the storeroom with
empty hands. A good society secretary does not start knocking down walls. She
walks the path a customer walks, from the map to the shop counter, checking one
gate at a time. Then she walks the assistant's path to the storeroom, checking
one rule at a time.

- `DNS record shop.ravishop.in` = the society's address on Google Maps (points customers to the right gate)
- `instance web-1 running` = the shop shutter is up (a stopped shop answers nobody)
- `Elastic IP` = the fixed door number painted on the shop (it stays the same after a restart)
- `internet gateway (IGW)` = the society's main gate onto the public road (must be fitted to this society)
- `route 0.0.0.0/0 -> igw` = the signboard in the lane "to the main road, this way" (without it the lane is a dead end)
- `network ACL` = the guard at the lane barrier with a printed list: checks people going in AND coming out, has no memory, reads the list from the top and stops at the first line that matches
- `ephemeral ports 1024-65535` = the side door the replies leave by; the guard must let them out too
- `security group` = the shop's own doorman who remembers who walked in, so their answer may always walk out (stateful)
- `OS firewall / process listening` = the shopkeeper at the counter (if he is asleep, nothing else matters)
- `instance profile + role` = the assistant's staff ID card, clipped to the shop
- `identity policy` = what is printed on the ID card ("may take items from shelf X")
- `bucket policy` = the rules board on the storeroom door; a "BANNED" line beats any permission
- `permissions boundary / SCP` = the manager's cap stamped on the card / the society's rulebook for all flats
- `KMS key policy` = a padlock on the box inside the storeroom, with its own key list
- `Block Public Access` = the storeroom's "never open to strangers" lock (keep it on)
- `wrong bucket / region / prefix` = walking to the wrong storeroom or the wrong shelf

The two checklists, in the order the traffic travels:

```
UNREACHABLE (walk from the customer to the counter)
step  question                               how to look                                  classic fault
----  -------------------------------------  -------------------------------------------  ------------------------------
1     does the name point to the server?     dig / route53 list-resource-record-sets      old IP, wrong record
2     is the instance running?               ec2 describe-instances  State.Name           stopped, terminated
3     does it have a public address?         PublicIpAddress / describe-addresses         no public IP, EIP not attached
4     does the subnet route to the internet? route table of the subnet: 0.0.0.0/0 igw-  route missing, IGW detached
5     does the subnet's NACL allow it?       NACL inbound AND outbound, lowest rule wins  outbound ephemeral ports denied
6     does the security group allow it?      SG inbound on the port, from 0.0.0.0/0       source too narrow, wrong port
7     does the OS accept it?                 ss -tlnp, firewall (needs a shell on box)    app down, bound to 127.0.0.1

ACCESS DENIED (walk from the caller to the object)
step  question                               how to look                                  classic fault
----  -------------------------------------  -------------------------------------------  ------------------------------
1     who is really calling?                 sts get-caller-identity, instance profile    wrong role, no role, user keys
2     does its identity policy allow it?     role policies, policy-eval                   bucket ARN vs bucket/*, typo
3     does the bucket policy deny it?        get-bucket-policy                            leftover explicit Deny
4     do the guardrails allow it?            permissions boundary, SCP                    action missing from the cap
5     is the object encrypted with KMS?      head-object, KMS key policy                  role not in the key policy
6     is it a public access attempt?         get-public-access-block                      anonymous read blocked (good)
7     right bucket, region, key?             the exact ARN in the error / app config      staging bucket, wrong prefix
```

🎬 **What the drill does, step by step.** The broken account from the lab.
One check per line, one fix at a time, then the same question again:

```
step / action                              state found (or state after the fix)
-----------------------------------------  ---------------------------------------------------------
read INCIDENT.txt, CHANGES.txt, app.log    6 changes last night = 6 suspects; app log: GetObject AccessDenied
1 DNS shop.ravishop.in                     A -> 127.213.142.17 = the EIP of web-1          OK, move on
2 web-1 state                              running, private 10.0.1.4                        OK, move on
3 public address                           EIP 127.213.142.17 associated to web-1           OK, move on
4 route table of shop-public-1a            shop-public-rt: 10.0.0.0/16 local ONLY           FAULT 1
  fix: create-route 0.0.0.0/0 -> shop-igw  routes: 10.0.0.0/16 local, 0.0.0.0/0 igw (active)
  re-check                                 "replies from web-1 never leave the subnet"     next layer
5 NACL shop-public-nacl outbound           90 DENY 1024-65535 / 100 allow 443 / 110 allow 1024-65535
                                           a reply to port 51514 hits rule 90 first         FAULT 2
  fix: delete egress rule 90               outbound: 100 allow 443, 110 allow 1024-65535
  inbound (checked too)                    100 allow 443 0.0.0.0/0, 110 ssh office, 120 1024-65535  OK
6 SG shop-web-sg inbound                   443 from 10.0.0.0/16, 22 from 203.0.113.0/24    FAULT 3
  fix: revoke 10.0.0.0/16, allow 0.0.0.0/0 443 from 0.0.0.0/0, 22 still office only
7 OS / process                             cannot test in the fake AWS: say so; next = ss -tlnp on the box
--- network path open. Now Access Denied ---
1 caller                                   web-1 -> shop-app-profile -> role shop-app-role  OK
2 policy-eval GetObject logo.png           EXPLICIT_DENY: bucket policy, statement QuarantineAppRole
3 bucket policy                            DenyInsecureTransport (keep!) + QuarantineAppRole (INC-1840, closed 3 weeks ago)
  fix: remove ONLY QuarantineAppRole       policy-eval: IMPLICIT_DENY "no statement allows this"  next fault
2 identity policy again                    ReadAssets: s3:GetObject on arn:aws:s3:::shop-assets-123456789012
                                           the object is .../shop-assets-123456789012/images/logo.png FAULT 4
  fix: Resource -> ...-123456789012/*      policy-eval: ALLOW (statement ReadAssets)
4-7 boundary, SCP, KMS, BPA, ARN           none set / SSE-S3 / BPA all on / ARN correct     OK
re-check everything                        DeleteObject -> IMPLICIT_DENY, SecureTransport=false -> EXPLICIT_DENY,
                                           SSH not open to 0.0.0.0/0: nothing left, the walk stops here
```

What if you had stopped after the first IAM fix? policy-eval changed from
EXPLICIT_DENY to IMPLICIT_DENY, the app would still get the same "Access
Denied" text, and you might undo a correct fix: the message stayed the same,
the cause underneath it changed.

## Learn

### 1. Before you touch anything: scope and suspects

1. **Read the ticket.** Who is affected, since when, what exactly fails.
   "Spins, then times out" means packets are dropped somewhere (a missing
   route, a NACL, a security group). "Connection refused" would mean the
   packet arrived and nothing listened. Copy error text exactly.
2. **Read the last changes.** Most incidents follow a change. CHANGES.txt in
   the lab lists six. In real AWS, **CloudTrail** records every API call (who,
   when, what): `DeleteRoute`, `CreateNetworkAclEntry`,
   `RevokeSecurityGroupIngress`, `PutBucketPolicy` are exactly the events to
   look for.
3. **Find your resources by name.** Ids are random; Name tags are not:

```
$ aws ec2 describe-instances --filters Name=tag:Name,Values=web-1 --query "Reservations[].Instances[].[InstanceId,State.Name,PrivateIpAddress,PublicIpAddress,SubnetId]" --output table
----------------------------------------------------------------------------------------------
|                                      DescribeInstances                                     |
+----------------------+----------+-----------+-----------------+----------------------------+
|  i-9fed6293a0ca8d035 |  running |  10.0.1.4 |  127.213.142.17 |  subnet-a3192df534135ac0f  |
+----------------------+----------+-----------+-----------------+----------------------------+
```

That one line already answers checklist steps 2 and 3 (running, has a public
address). The fake AWS hands out odd addresses like 127.213.142.17; real AWS
gives you one from Amazon's pool for Mumbai.

### 2. Steps 1-3: name, state, address

1. **DNS.** In Route 53: `aws route53 list-resource-record-sets --hosted-zone-id <zone>`.
   On a real machine: `dig +short shop.ravishop.in`. The answer must be the
   Elastic IP. A record that still points at an old, released IP is a classic
   after a rebuild.
2. **State.** `stopped` or `terminated` ends the search. In real AWS also look
   at the **status checks** (`aws ec2 describe-instance-status`): a running
   instance can fail its system or instance check.
3. **Address.** An instance in a "public" subnet without a public IP or an
   Elastic IP is unreachable from outside, whatever the firewalls say:

```
$ aws ec2 describe-addresses --filters Name=tag:Name,Values=shop-web-eip --query "Addresses[].[PublicIp,InstanceId,AllocationId,AssociationId]" --output table
-------------------------------------------------------------------------------------------------------
|                                          DescribeAddresses                                          |
+----------------+----------------------+------------------------------+------------------------------+
|  127.213.142.17|  i-9fed6293a0ca8d035 |  eipalloc-96f0147c7100d5be2  |  eipassoc-ab2aa96b81ec47068  |
+----------------+----------------------+------------------------------+------------------------------+
```

### 3. Step 4: the route table decides if a subnet is public

A subnet is "public" only because its route table sends `0.0.0.0/0` to an
internet gateway that is **attached to the same VPC**. Look up the table by
the subnet, not by guessing its name (a subnet without an explicit
association uses the VPC's **main** route table):

```
$ aws ec2 describe-route-tables --filters Name=association.subnet-id,Values=$SUB --query "RouteTables[].{Name:Tags[?Key==\`Name\`]|[0].Value,Routes:Routes}" --output json
[
    {
        "Name": "shop-public-rt",
        "Routes": [
            {
                "DestinationCidrBlock": "10.0.0.0/16",
                "GatewayId": "local",
                "Origin": "CreateRouteTable",
                "State": "active"
            }
        ]
    }
]
```

Only the `local` route: traffic inside the VPC works, nothing leaves it. Fault
1. Check the gateway itself, then add the route:

```
$ aws ec2 describe-internet-gateways --filters Name=tag:Name,Values=shop-igw --query "InternetGateways[].[InternetGatewayId,Attachments[0].VpcId,Attachments[0].State]" --output text
igw-d1123caa45f6cb0cd	vpc-daf5d1e70357e22cb	available
$ aws ec2 create-route --route-table-id $RT --destination-cidr-block 0.0.0.0/0 --gateway-id $IGW
{
    "Return": true
}
$ aws ec2 describe-route-tables --route-table-ids $RT --query "RouteTables[0].Routes[].[DestinationCidrBlock,GatewayId,State]" --output text
10.0.0.0/16	local	active
0.0.0.0/0	igw-d1123caa45f6cb0cd	active
```

`available` is how AWS shows an attached gateway. A route whose State is
`blackhole` points at something that is gone (a deleted NAT gateway, a
detached gateway): same effect as no route.

### 4. Step 5: the network ACL, both directions

A NACL is **stateless**: it judges the request going in and the reply going
out as two unrelated packets. The browser's request arrives on port 443; the
reply leaves **to the browser's ephemeral port**, a random port from 1024 to
65535 (Linux uses 32768-60999, Windows 49152-65535). Read the rules sorted by
number, per direction:

```
$ aws ec2 describe-network-acls --filters Name=association.subnet-id,Values=$SUB --query "sort_by(NetworkAcls[0].Entries,&RuleNumber)[].[Egress,RuleNumber,RuleAction,Protocol,PortRange.From,PortRange.To,CidrBlock]" --output text
True	90	deny	6	1024	65535	0.0.0.0/0
False	100	allow	6	443	443	0.0.0.0/0
True	100	allow	6	443	443	0.0.0.0/0
False	110	allow	6	22	22	203.0.113.0/24
True	110	allow	6	1024	65535	0.0.0.0/0
False	120	allow	6	1024	65535	0.0.0.0/0
```

`True` = outbound (Egress), protocol `6` = TCP. Walk a reply to port 51514:
outbound rule 90 matches first, DENY, stop. Rule 110 would have allowed it but
is never reached. Inbound is fine (100 allows 443). Fault 2. The minimal fix is
to delete rule 90; the allow is already there:

```
$ aws ec2 delete-network-acl-entry --network-acl-id $NACL --egress --rule-number 90
$ aws ec2 describe-network-acls --network-acl-ids $NACL --query "sort_by(NetworkAcls[0].Entries[?Egress],&RuleNumber)[].[RuleNumber,RuleAction,PortRange.From,PortRange.To,CidrBlock]" --output text
100	allow	443	443	0.0.0.0/0
110	allow	1024	65535	0.0.0.0/0
```

Real AWS also shows the final catch-all rule `*` (number 32767, deny all) in
every NACL; the fake AWS does not list it, but the rule still applies: no
match means deny.

### 5. Step 6: the security group

A security group is **stateful**: if the request is allowed in, the reply is
allowed out automatically, so you only read its **inbound** rules here:

```
$ aws ec2 describe-security-groups --filters Name=group-name,Values=shop-web-sg --query "SecurityGroups[0].IpPermissions[].[IpProtocol,FromPort,ToPort,IpRanges[0].CidrIp,IpRanges[0].Description]" --output text
tcp	443	443	10.0.0.0/16	https
tcp	22	22	203.0.113.0/24	office-ssh
```

443 only from `10.0.0.0/16`, the inside of the VPC (left over from a load
test). Fault 3. Replace that one rule; the SSH rule stays as it is:

```
$ aws ec2 revoke-security-group-ingress --group-id $SG --ip-permissions "IpProtocol=tcp,FromPort=443,ToPort=443,IpRanges=[{CidrIp=10.0.0.0/16}]"
{
    "Return": true
}
$ aws ec2 authorize-security-group-ingress --group-id $SG --ip-permissions "IpProtocol=tcp,FromPort=443,ToPort=443,IpRanges=[{CidrIp=0.0.0.0/0,Description=https-from-internet}]" --query "SecurityGroupRules[].[IpProtocol,FromPort,CidrIpv4]" --output text
tcp	443	0.0.0.0/0
```

### 6. Step 7: inside the instance (the part the fake AWS cannot show)

With every cloud layer open, the last questions are on the machine itself:
is the app running (`systemctl status shop`), is it listening on the right
port and address (`ss -tlnp | grep 443`, `0.0.0.0` not `127.0.0.1`), is a host
firewall dropping it (`nft list ruleset`, `ufw status`), and does it answer
locally (`curl -kv https://localhost`)? You reach the box with SSM Session
Manager or SSH. In the lab, instances never boot, so say this step out loud
and move on; in an interview, saying it is part of the answer.

Real AWS has two tools that do steps 4-6 for you: **VPC Reachability
Analyzer** (draws the path and names the blocking component) and **VPC Flow
Logs** (`REJECT` records show which packets were dropped).

### 7. Access Denied, step 1: who is the caller?

The app does not use your credentials; it uses the role from the **instance
profile**. On the instance, `aws sts get-caller-identity` would print
`arn:aws:sts::123456789012:assumed-role/shop-app-role/i-...`. In the lab you
are a different caller (`arn:aws:sts::123456789012:user/moto`), so you find
the app's identity from the outside:

```
$ aws ec2 describe-instances --filters Name=tag:Name,Values=web-1 --query "Reservations[0].Instances[0].[SecurityGroups[].GroupName, IamInstanceProfile.Arn]" --output json
[
    [
        "shop-web-sg"
    ],
    "arn:aws:iam::123456789012:instance-profile/shop-app-profile"
]
$ aws iam get-instance-profile --instance-profile-name shop-app-profile --query "InstanceProfile.Roles[].[RoleName,Arn]" --output text
shop-app-role	arn:aws:iam::123456789012:role/shop-app-role
```

That is also why your own `aws s3 cp` proves nothing about the app: different
caller, different policies (and in the lab, your plain-http calls are denied
by the bucket's DenyInsecureTransport statement, a second reason).

### 8. Steps 2-3: identity policy and bucket policy, with policy-eval

AWS evaluates in a fixed order: an **explicit Deny anywhere wins**; then
guardrails (SCP, permissions boundary) must allow; then an Allow in the
identity policy **or** the bucket policy (same account) grants access;
nothing at all means **implicit deny**. policy-eval follows that order:

```
$ policy-eval --role shop-app-role --bucket shop-assets-123456789012 --action s3:GetObject --resource arn:aws:s3:::shop-assets-123456789012/images/logo.png
EXPLICIT_DENY
  request : arn:aws:iam::123456789012:role/shop-app-role -> s3:GetObject on arn:aws:s3:::shop-assets-123456789012/images/logo.png
  reason  : a Deny matched: resource policy bucket shop-assets-123456789012, statement QuarantineAppRole (Deny always wins)
```

The bucket policy has two statements: `DenyInsecureTransport` (deny any
request without TLS: a protection, keep it) and `QuarantineAppRole` (deny
GetObject and PutObject for shop-app-role), added during INC-1840 and never
lifted. Remove **only** that statement (`jq '.Statement |= map(select(.Sid !=
"QuarantineAppRole"))'`, then `put-bucket-policy`). Run the same command again:

```
IMPLICIT_DENY
  request : arn:aws:iam::123456789012:role/shop-app-role -> s3:GetObject on arn:aws:s3:::shop-assets-123456789012/images/logo.png
  reason  : no statement allows this action on this resource (default is deny)
```

A second fault was hiding behind the first. The role's policy:

```
$ aws iam get-role-policy --role-name shop-app-role --policy-name shop-app-s3 --query PolicyDocument --output json
{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Sid": "ListAssets",
            "Effect": "Allow",
            "Action": "s3:ListBucket",
            "Resource": "arn:aws:s3:::shop-assets-123456789012"
        },
        {
            "Sid": "ReadAssets",
            "Effect": "Allow",
            "Action": "s3:GetObject",
            "Resource": "arn:aws:s3:::shop-assets-123456789012"
        }
    ]
}
```

`s3:ListBucket` acts on the **bucket** (`arn:aws:s3:::name`); `s3:GetObject`
acts on **objects** (`arn:aws:s3:::name/key`). The ReadAssets resource must be
`arn:aws:s3:::shop-assets-123456789012/*`. After `put-role-policy`:

```
ALLOW
  request : arn:aws:iam::123456789012:role/shop-app-role -> s3:GetObject on arn:aws:s3:::shop-assets-123456789012/images/logo.png
  reason  : allowed by identity policy shop-app-role/shop-app-s3 (inline), statement ReadAssets
```

Now prove you did not open too much: `--action s3:DeleteObject` gives
`IMPLICIT_DENY`, and `--context aws:SecureTransport=false` gives
`EXPLICIT_DENY ... statement DenyInsecureTransport`. Real AWS has the **IAM
policy simulator** and **CloudTrail** (`errorCode: AccessDenied`) for this;
newer S3 error messages also name the kind of policy that denied you.

### 9. Steps 4-7: guardrails, KMS, Block Public Access, the exact ARN

1. **Permissions boundary**: `aws iam get-role --role-name shop-app-role --query Role.PermissionsBoundary` (here `None`).
2. **SCP**: set in AWS Organizations by the platform team; ask, or read them in the management account.
3. **KMS**: if `head-object` shows `ServerSideEncryption: aws:kms`, the role also needs `kms:Decrypt` on that key, and the **key policy** must allow it. A missing KMS permission also says Access Denied.
4. **Block Public Access** stops anonymous or public access. It never blocks a role in your own account, so turning it off is never the fix for an app's Access Denied.
5. **The exact ARN**: wrong bucket (`shop-assets-staging-...`), wrong key prefix (`img/` vs `images/`), wrong region in the app config. Copy the bucket and key from the app's error, not from memory.

### 10. AWS / Azure / GCP names for the tools

| Job | AWS | Azure | GCP |
|---|---|---|---|
| Path analysis | VPC Reachability Analyzer | Network Watcher (IP flow verify, connection troubleshoot) | Connectivity Tests |
| Dropped packets | VPC Flow Logs | VNet / NSG flow logs | VPC Flow Logs, Firewall Rules Logging |
| Who changed what | CloudTrail | Activity Log | Cloud Audit Logs |
| Why was I denied | IAM policy simulator | Azure RBAC "Check access" | Policy Troubleshooter |

### 11. Write the incident note

Three headings, short and factual: **Root cause** (each fault with its
evidence: a route list, a rule number, a policy-eval reason line), **Fix** (the
exact changes, and what you deliberately kept), **Prevention** (changes to
the system, not to people: Terraform with plan review, an expiry date on
temporary changes such as quarantines and load tests, a synthetic check that
loads the site and one S3 image every minute, IAM Access Analyzer on every
policy change).

## Do it
Open the lab: 40 minutes on the clock. Read INCIDENT.txt, CHANGES.txt and
app.log in /lab/incident, walk both checklists in order against the fake AWS,
fix the five faults without loosening any protection, and write
/lab/answers/incident.md. Hints open one at a time. Talk out loud as you go.

## Check yourself
Take the quiz: the order of the network checklist, stateless NACLs and
ephemeral ports, what makes a subnet public, the IAM evaluation order, bucket
ARN vs object ARN, and which "fixes" make things worse.

## Interview angle
Interviewers grade the walk, not the guess. Say the checklist before you run
it, read each layer with one command, name the evidence, change one thing,
re-check. Know the classic faults by heart: no 0.0.0.0/0 route to an attached
IGW, NACL outbound blocking ephemeral ports, security group source too narrow,
an explicit Deny left in a bucket policy, GetObject on the bucket ARN instead of
`bucket/*`, KMS key policy missing the role. Finish by saying what you kept
safe (SSH, Block Public Access, least privilege) and what prevents a repeat.
