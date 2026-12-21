---
id: cloud-security-groups-nacls
title: "Security groups and network ACLs: the two firewalls of a VPC"
track: cloud
level: 1
minutes: 45
prerequisites: [cloud-vpc-subnets, cloud-routing-gateways]
skills: [security-groups, network-acls, stateful-vs-stateless, ephemeral-ports, tiered-network-security]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
In the last two lessons Ravi built `shop-vpc`: subnets, route tables and an
internet gateway. Routes decide **where a packet can go**. They do not decide
**whether it is allowed in**. If you stop there, anything that has a route to
your Postgres server can knock on port 5432. In AWS two firewalls decide that:
the **security group** (one per network card of a server) and the **network
ACL** (one per subnet). The single most common "my server is unreachable"
ticket in the cloud is a missing security group rule, and the second most
common is a NACL that forgot the return traffic. Every cloud and DevOps
interview asks "security group vs NACL?", and the follow-up is always "what
are ephemeral ports and why do NACLs need them?". After this lesson you can
answer both and build the classic three-tier lock-down: load balancer -> app
-> database, where each tier only accepts traffic from the tier in front of it.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a big **apartment society** in Mumbai.
The society has several **wings** (A wing, B wing, C wing). Each wing has a
**gate with a register book** at its entrance, and each **flat** has its own
**door with a watchman who knows the residents by face**.

- The wing gate guard (NACL) is strict and forgetful. He has a **numbered
  list of rules** taped to his cabin: "1. Never let in the delivery boy from
  flat 66. 2. Let in anyone from A wing going to the clinic. ... last line:
  nobody else." He reads the list from the top and acts on the **first line
  that matches**, then stops reading. He also checks people **going out**
  with a separate list, and he does **not remember** who he let in a minute
  ago. If the outgoing list does not mention them, he stops them on the way
  out too.
- The flat watchman (security group) only has a **guest list** ("people
  wearing an A-wing badge may come in for the clinic"). There is no "never
  let X in" line on it: if you are not on the guest list, you simply do not
  get in. And he **remembers faces**: if he let you in, he lets you walk out
  again without checking any list.

The words, mapped to the picture:

- VPC = the whole society (your private network, `10.0.0.0/16`)
- subnet = one wing of the society (`shop-db-a` = C wing, `10.0.21.0/24`)
- network ACL (NACL) = the wing gate guard with the numbered rule list (checks every packet entering or leaving the subnet)
- rule number = the line number on the guard's list (lower number is read first; first match wins)
- implicit deny `*` = the last line "nobody else" (rule 32767, you cannot delete it)
- security group (SG) = the flat watchman with the guest list (checks traffic to one network card of one server)
- inbound rule = "who may come in" (port + source)
- outbound rule = "where residents may go" (port + destination)
- stateful = the watchman remembers faces (a reply to an allowed visit goes out with no check)
- stateless = the gate guard forgets (the reply is checked again against the outbound list)
- SG reference (source = another SG) = "anyone wearing the A-wing badge" instead of "anyone from flat 101"
- ephemeral port = the temporary flat number the visitor gives for the reply (`1024-65535`, picked by the client's OS)
- ENI (network card) = the actual door of the flat; a security group is stuck on a door, not on the building

The two firewalls side by side:

```
                    SECURITY GROUP                   NETWORK ACL
attached to         a network card (ENI) of a        a subnet (every packet
                    server, load balancer, DB        entering or leaving it)
rules               ALLOW only                       ALLOW and DENY
order               none: all rules are checked,     numbered, lowest first,
                    any match allows                 FIRST match wins, then stop
memory              STATEFUL: replies auto-allowed   STATELESS: replies checked
                                                     again as new packets
default (new one)   IN: nothing  OUT: everything     custom NACL: IN nothing, OUT nothing
                                                     default NACL: IN all, OUT all
source can be       CIDR, or another SG (badge)      CIDR only
per resource        up to 5 per network card         exactly 1 per subnet
typical job         "app may talk to DB on 5432"     "block this bad IP range",
                                                     "subnet-wide guard rail"
```

🎬 **What happens to one Postgres query, step by step.** Ravi's app server
`10.0.11.25` (badge `app-sg`) in `shop-app-a` opens a connection to Postgres
`10.0.21.10:5432` (badge `db-sg`) in `shop-db-a`. Its Linux kernel picks the
ephemeral source port `49152`. The rules are exactly the ones you build in
the lab.

```
event                                   decision and state after it
--------------------------------------  -----------------------------------------------
packet 1 (SYN)                          10.0.11.25:49152 -> 10.0.21.10:5432 tcp
app-sg OUT                              rule "all traffic to 0.0.0.0/0" -> ALLOW
                                        conntrack on app server: 49152<->5432 remembered
default NACL of shop-app-a, OUT         rule 100 allow all -> ALLOW (stop reading)
-- packet crosses into shop-db-a --
db-nacl IN, read top to bottom:
   rule 50  deny all 10.0.11.66/32      source is .25, not .66 -> no match, read on
   rule 100 allow tcp 5432 10.0.11.0/24 .25 is inside /24, port 5432 -> MATCH: ALLOW
                                        (stop reading: rule * is never reached)
db-sg IN                                rule "tcp 5432 from app-sg": sender's card
                                        wears app-sg -> ALLOW
                                        conntrack on db card: 5432<->49152 remembered
Postgres answers (packet 2, SYN-ACK)    10.0.21.10:5432 -> 10.0.11.25:49152 tcp
db-sg OUT                               db-sg has NO outbound rules, but this is a
                                        REPLY to a remembered flow -> ALLOW (stateful)
db-nacl OUT, read top to bottom:
   rule 100 allow tcp 1024-65535        destination port 49152 is in 1024-65535,
            to 10.0.11.0/24             .25 inside /24 -> MATCH: ALLOW (stop)
default NACL of shop-app-a, IN          rule 100 allow all -> ALLOW
app-sg IN                               app-sg has no rule for port 49152, but it is a
                                        reply to a remembered flow -> ALLOW (stateful)
app receives SYN-ACK                    connection ESTABLISHED, the query runs

-- the quarantined box tries the same --
10.0.11.66:50000 -> 10.0.21.10:5432
db-nacl IN rule 50 deny 10.0.11.66/32   MATCH: DENY (stop reading; rule 100 never seen)
                                        packet dropped silently, client sees a timeout

-- a public-subnet machine tries it --
10.0.1.40:51000 -> 10.0.21.10:5432
db-nacl IN rule 50                      no match, read on
db-nacl IN rule 100                     10.0.1.40 not in 10.0.11.0/24, no match, read on
db-nacl IN rule * (32767) deny all      MATCH: DENY (end of list) -> dropped
                                        (db-sg would also have said no: no app-sg badge)
```

Without the outbound rule `100 allow tcp 1024-65535` in `db-nacl`, the query
packet still gets IN, but Postgres's reply is stopped at the subnet gate on
the way OUT, and the app sees a connection timeout even though "port 5432 is
open".

## Learn

### 1. Two firewalls, two places

A packet travelling from one server to another inside a VPC passes up to
**four** checkpoints:

1. the sender's **security group, outbound** (on the sender's network card)
2. the sender's subnet **NACL, outbound** (at the edge of the sender's subnet)
3. the receiver's subnet **NACL, inbound**
4. the receiver's **security group, inbound**

If both servers are in the **same** subnet, steps 2 and 3 are skipped: a
NACL only checks traffic that **crosses the subnet edge**. Security groups
check every packet to or from the card, even from a neighbour in the same
subnet.

| Thing | AWS | Azure | GCP |
|---|---|---|---|
| per-server, stateful, allow-only | Security group | Network security group (NSG) on a NIC or subnet, also stateful, but with numbered allow AND deny rules | VPC firewall rules (stateful, apply by network tags or service accounts) |
| per-subnet, stateless, numbered | Network ACL | no direct twin (an NSG on the subnet plays this role) | no direct twin (hierarchical firewall policies cover the "guard rail" job) |
| reference "the app tier" by group | SG as source | Application security group (ASG) | network tag / service account |

So the "stateful SG + stateless NACL" pair is very AWS-specific. In an
interview, say which cloud you mean.

### 2. Security groups: the rules

1. A security group belongs to **one VPC**. You attach it to a network card
   (ENI) of an instance, a load balancer, an RDS database, a Lambda in a VPC.
2. A rule is: **protocol** (tcp, udp, icmp, or `-1` = all), **port range**,
   and **source** (inbound) or **destination** (outbound). The source is a
   CIDR (`0.0.0.0/0`, `10.0.11.0/24`), a prefix list, or **another security
   group**.
3. There are only **allow** rules. Anything not allowed is denied. You cannot
   write "allow everyone except 203.0.113.7".
4. Rules are not ordered. AWS looks at all of them; if any one allows the
   packet, it passes.
5. **Stateful**: when an inbound connection is allowed, the replies go out
   without any outbound rule, and the other way round.
6. A **new** security group has no inbound rules (nothing gets in) and one
   outbound rule: all traffic to `0.0.0.0/0`.
7. Changes take effect within seconds on running servers. No reboot.

Create the load balancer's group in `shop-vpc` (real output from the lab):

```
$ aws ec2 create-security-group --group-name alb-sg --description "shop load balancer" --vpc-id $VPC
{
    "GroupId": "sg-9f950c91f29725518",
    "SecurityGroupArn": "arn:aws:ec2:ap-south-1:123456789012:security-group/sg-9f950c91f29725518"
}
$ aws ec2 describe-security-groups --group-ids $ALB_SG --query "SecurityGroups[0].IpPermissionsEgress"
[
    {
        "IpProtocol": "-1",
        "UserIdGroupPairs": [],
        "IpRanges": [
            {
                "CidrIp": "0.0.0.0/0"
            }
        ],
        "Ipv6Ranges": [],
        "PrefixListIds": []
    }
]
```

That one outbound entry is the default "all traffic out" rule. `IpProtocol:
"-1"` means every protocol and every port.

### 3. Security group referencing: the badge trick

Ravi's app servers come and go: the Auto Scaling group (lesson 12) adds one
at 10:00 with IP `10.0.11.25` and kills another at 10:05. If `db-sg` said
"allow 5432 from 10.0.11.25/32", he would be editing rules all day. If it said
"allow 5432 from 10.0.11.0/24", anything in that subnet (including the
quarantined box) gets in.

The answer is: **source = another security group**. "Allow 5432 from any
network card that wears the `app-sg` badge." New app server? It wears
`app-sg`, so it is in. Old one deleted? Its badge is gone with it.

```
$ aws ec2 authorize-security-group-ingress --group-id $APP_SG --protocol tcp --port 8080 --source-group $ALB_SG
{
    "Return": true,
    "SecurityGroupRules": [
        {
            "SecurityGroupRuleId": "sgr-86bc910facc2b6883",
            "GroupId": "sg-945e806fe1796a889",
            "IsEgress": false,
            "IpProtocol": "tcp",
            "FromPort": 8080,
            "ToPort": 8080,
            "ReferencedGroupInfo": {
                "GroupId": "sg-9f950c91f29725518",
                "UserId": "123456789012"
            },
            "Tags": []
        }
    ]
}
```

Notice `ReferencedGroupInfo` instead of `CidrIpv4`: the rule points at
`alb-sg`'s id, not at an address. Referencing works inside one VPC (and across
peered VPCs in the same region). It matches the **private** IP of a card that
wears the group.

### 4. The classic three-tier pattern, step by step

1. `alb-sg`: inbound tcp 443 from `0.0.0.0/0` (the whole internet may open
   HTTPS to the load balancer, and only that).
2. `app-sg`: inbound tcp 8080 from `alb-sg` (only the load balancer may talk
   to the app port; nobody can skip the ALB).
3. `db-sg`: inbound tcp 5432 from `app-sg` (only app servers may talk to
   Postgres).
4. Optional tightening: `db-sg` outbound: nothing. The database never starts
   connections, and its replies still go out because the group is stateful.

After the lab, the summary of the four groups in the VPC (real output):

```
$ aws ec2 describe-security-groups --filters Name=vpc-id,Values=$VPC --query "SecurityGroups[].[GroupName,length(IpPermissions),length(IpPermissionsEgress)]" --output table
------------------------
|DescribeSecurityGroups|
+----------+-----+-----+
|  default |  0  |  1  |
|  alb-sg  |  1  |  1  |
|  app-sg  |  1  |  1  |
|  db-sg   |  1  |  0  |
+----------+-----+-----+
```

Columns: name, number of inbound rules, number of outbound rules. `default`
is the group every VPC gets; leave it unused. (In real AWS the default group
also has one inbound rule "all traffic from this same group"; the fake AWS
shows 0.)

Should you also remove `app-sg`'s "all traffic out"? A stricter setup allows
only tcp 5432 to `db-sg` plus tcp 443 to the internet (for payment APIs via a
NAT gateway). That is good practice in production, but every forgotten
destination becomes an outage, so many teams keep "all out" on app servers and
lock down the inbound side hard. In the lab you keep it, and you remove it
only on the database.

Adding the same rule twice fails, which is handy in scripts:

```
$ aws ec2 authorize-security-group-ingress --group-id $DB_SG --protocol tcp --port 5432 --source-group $APP_SG
aws: [ERROR]: An error occurred (InvalidPermission.Duplicate) when calling the AuthorizeSecurityGroupIngress operation: The specified rule already exists
```

### 5. Network ACLs: numbered, stateless, allow AND deny

1. Every subnet is associated with **exactly one** NACL. A new VPC has a
   **default NACL** that allows everything in and out, and every subnet starts
   on it. That is why most people never notice NACLs until one breaks.
2. A NACL has two lists: **inbound** and **outbound**. Each entry has a rule
   number (1-32766), protocol, port range, CIDR, and **allow or deny**.
3. AWS reads entries from the **lowest number up** and applies the **first
   match**, then stops. Leave gaps (50, 100, 200) so you can insert rules
   later.
4. The last entry is always `*` (shown as 32767): deny everything. You cannot
   remove it.
5. A **custom** NACL you create starts with only the `*` rules: it denies
   everything until you add allows.
6. **Stateless**: a reply is checked like any new packet, against the other
   direction's list.

The default NACL of `shop-vpc` (real output):

```
$ aws ec2 describe-network-acls --filters Name=vpc-id,Values=$VPC Name=default,Values=true --query "NetworkAcls[0].Entries[].[Egress,RuleNumber,Protocol,CidrBlock,RuleAction]" --output table
------------------------------------------------
|              DescribeNetworkAcls             |
+-------+--------+-----+-------------+---------+
|  True |  100   |  -1 |  0.0.0.0/0  |  allow  |
|  True |  32767 |  -1 |  0.0.0.0/0  |  deny   |
|  False|  100   |  -1 |  0.0.0.0/0  |  allow  |
|  False|  32767 |  -1 |  0.0.0.0/0  |  deny   |
+-------+--------+-----+-------------+---------+
```

`Egress True` = outbound list, `False` = inbound list. Rule 100 allows all, so
the 32767 deny is never reached.

### 6. Ephemeral ports: why the outbound NACL needs 1024-65535

When the app connects to Postgres, only the **server** side has a fixed port
(5432). The **client** side gets a random high port from its OS: Linux uses
`32768-60999` (see `cat /proc/sys/net/ipv4/ip_local_port_range`), Windows
`49152-65535`, a NAT gateway or load balancer `1024-65535`. Postgres's reply
goes **to that port**. Because the NACL is stateless, the outbound list must
allow it. AWS recommends `1024-65535` so every client OS is covered.

The same applies the other way: if servers in `shop-db-a` ever start
connections out (for example to download updates), the **inbound** list needs
`1024-65535` from the destination for the replies.

### 7. Build `db-nacl`, a worked example

1. Create it (it starts empty: deny all):
   ```
   $ NACL=$(aws ec2 create-network-acl --vpc-id $VPC --tag-specifications "ResourceType=network-acl,Tags=[{Key=Name,Value=db-nacl}]" --query NetworkAcl.NetworkAclId --output text); echo $NACL
   acl-0443921b7e291d36b
   ```
2. Add the three entries (deny the quarantined box first, then allow the app
   subnet to 5432, then allow replies out):
   ```
   aws ec2 create-network-acl-entry --network-acl-id $NACL --ingress --rule-number 50 \
     --protocol -1 --cidr-block 10.0.11.66/32 --rule-action deny
   aws ec2 create-network-acl-entry --network-acl-id $NACL --ingress --rule-number 100 \
     --protocol tcp --port-range From=5432,To=5432 --cidr-block 10.0.11.0/24 --rule-action allow
   aws ec2 create-network-acl-entry --network-acl-id $NACL --egress --rule-number 100 \
     --protocol tcp --port-range From=1024,To=65535 --cidr-block 10.0.11.0/24 --rule-action allow
   ```
3. Read it back (real output; `6` is the protocol number of TCP):
   ```
   +-------+------+-----+-------+--------+-----------------+---------+
   |  False|  50  |  -1 |  None |  None  |  10.0.11.66/32  |  deny   |
   |  False|  100 |  6  |  5432 |  5432  |  10.0.11.0/24   |  allow  |
   |  True |  100 |  6  |  1024 |  65535 |  10.0.11.0/24   |  allow  |
   +-------+------+-----+-------+--------+-----------------+---------+
   ```
   Real AWS also prints the two `*` deny rules (32767) at the end. The fake
   AWS leaves them out of a custom NACL's list, but they are there in real AWS
   and you must reason with them.
4. Swap the subnet onto it. A subnet's association is replaced, never "added":
   ```
   $ aws ec2 replace-network-acl-association --association-id $ASSOC --network-acl-id $NACL
   {
       "NewAssociationId": "aclassoc-659864b5e20c98b69"
   }
   $ aws ec2 describe-network-acls --filters Name=association.subnet-id,Values=$SUB --query 'NetworkAcls[].Tags[?Key==`Name`].Value' --output text
   db-nacl
   ```
5. Rule numbers are unique per direction. Reusing one fails:
   `An error occurred (NetworkAclEntryAlreadyExists) ... The network acl entry identified by 100 already exists.`
   To change a rule, use `replace-network-acl-entry`.

### 8. When to use which

1. **Always** use security groups. They are the main firewall: per server,
   stateful, easy to reason about, and they can reference each other.
2. Use a NACL when you need what SGs cannot do:
   - an explicit **deny** (block one attacker IP or range for the whole subnet),
   - a **subnet-wide guard rail** that a developer cannot loosen by editing
     an SG on one server (for example "nothing in the DB subnets may talk to
     the internet"),
   - compliance that asks for two layers of network control.
3. Keep NACLs simple. Every NACL rule needs its mirror rule for replies, so
   complex NACLs are the classic cause of "it works from one subnet but not
   another" outages.

### 9. Honest note: the fake AWS stores, it does not enforce

In the lab, the fake AWS **stores** your groups, rules and NACL entries and
answers `describe-*` calls exactly like AWS, but no real packets flow
between servers, so nothing is actually blocked. That is why the lab checks
the configuration and asks you to **reason** about packets (the trace above)
in answer files. On a real account you would test with `nc -vz 10.0.21.10 5432`
from an app server and look at **VPC Flow Logs** (`ACCEPT` / `REJECT` lines
per packet flow, lesson 18).

## Do it
Open the lab. In `shop-vpc` you will create `alb-sg` (443 from the internet),
`app-sg` (8080 only from `alb-sg`) and `db-sg` (5432 only from `app-sg`),
remove the database's outbound rule and explain why replies still work, build
`db-nacl` with a deny, an allow and the return-traffic rule, attach it to the
database subnet, and answer three "will this packet get through?" questions.

## Check yourself
Take the quiz: stateful vs stateless, which firewall can deny, first-match
order in NACLs, ephemeral ports, and the default rules of a new SG and a new
NACL.

## Interview angle
"Security group vs NACL?" is a warm-up in almost every AWS interview. Give the
table answer (instance vs subnet, stateful vs stateless, allow-only vs
allow+deny, unordered vs numbered first-match) and then a real use: three-tier
SG chaining by group reference, and a NACL deny to block an IP range. The
follow-up that separates people is debugging: "the SG allows 5432 but the
connection times out", where you walk the four checkpoints and find the NACL
with no ephemeral-port return rule.
