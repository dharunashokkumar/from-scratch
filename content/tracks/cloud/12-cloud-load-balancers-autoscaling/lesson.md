---
id: cloud-load-balancers-autoscaling
title: "Load balancers and Auto Scaling: no single server, no 3 a.m. restarts"
track: cloud
level: 2
minutes: 55
prerequisites: [cloud-ec2, cloud-security-groups-nacls]
skills: [application-load-balancer, network-load-balancer, target-groups, health-checks, auto-scaling-groups, launch-templates, target-tracking-scaling, high-availability]
interview_modes: [no-ai, ai-pair]
---

## Why it matters
Up to now Ravi's shop runs on `web-1`, one server in one AZ. If it crashes,
the shop is down. If Diwali traffic arrives, it falls over. If the AZ has a
bad day, it is gone. The cloud answer is two pieces that always come
together: a **load balancer**, one stable address that spreads requests over
many servers and stops sending to sick ones, and an **Auto Scaling group**,
which keeps the right number of identical servers alive across AZs and
replaces any that die. "Design a highly available web tier" is one of the
most common cloud and system-design interview questions, and this pair is
the answer's backbone. You will build it with the CLI and watch a dead server
get replaced.

## Picture
![diagram](diagram.d2)

## 💡 Understand it simply

🏠 **Real-life picture.** Think of a busy **dosa restaurant** on two floors
in Chennai on a Sunday morning.

- At the door stands the **receptionist**. Guests never pick a waiter
  themselves; she looks at who is free and sends each guest to a table. The
  restaurant has one famous address, whatever waiters work that day.
- A **floor manager** walks past every waiter every 10 seconds and asks "all
  OK?". A waiter who does not answer **3 times in a row** is taken off the
  floor: the receptionist stops sending guests to him. A new waiter must
  answer **2 times in a row** before he gets guests.
- A **staffing agency** has a contract: "at least 2 waiters on duty, normally
  2, never more than 4". Every new waiter is trained from the same **job
  card** (uniform, menu, how to serve). If one goes missing, the agency sends
  a replacement. If waiters are more than half busy on average, it sends
  more; if they stand idle, it sends some home.
- The restaurant has **two floors**, so if one floor's lights go out, the
  other floor keeps serving and the agency puts replacements there.

The words, mapped to the picture:

- load balancer = the receptionist (one DNS name, spreads requests, skips sick servers)
- ALB (Application Load Balancer) = a receptionist who reads the order slip (layer 7: sees HTTP host, path, headers, cookies)
- NLB (Network Load Balancer) = a highway toll gate that waves vehicles into lanes without looking inside (layer 4: TCP/UDP, very fast, static IPs)
- listener = the door the guests use (protocol + port, `HTTP :80`, `HTTPS :443`)
- listener rule = "parcel orders go to counter B" (`/api/*` -> another target group)
- target group = one team of waiters (the servers + port that receive the traffic)
- target = one waiter (an instance id + port, or an IP, or a Lambda)
- health check = the floor manager's "all OK?" (`GET /health`, expect 200)
- healthy / unhealthy threshold = how many good / bad answers in a row change the status
- deregistration delay (draining) = a waiter taken off the floor still finishes the plates on his tables
- sticky session = the same waiter serves your family all day (a cookie pins you to one target)
- cross-zone load balancing = the ground-floor receptionist may send guests upstairs too
- TLS termination = the receptionist opens the sealed envelope (decrypts HTTPS) and passes a plain note inside
- Auto Scaling group (ASG) = the staffing agency's contract (keeps N identical servers alive)
- launch template = the job card (AMI, type, security group, user data for each new server)
- min / desired / max = at least / normally / at most
- target tracking policy = "keep the average busyness at 50%" (adds or removes servers to hit a number)
- scale-in protection = "this waiter is serving a wedding party, do not send him home"
- health check type EC2 vs ELB = the agency checks only "did he come to work" vs also asks the floor manager

The load balancer types:

```
type     layer  sees                         good for                              note
ALB      7      HTTP: host, path, headers,   web apps, APIs, microservices,        TLS termination, path/host
                cookies                      gRPC, WebSockets                      rules, auth, WAF; DNS name only
NLB      4      TCP/UDP/TLS: IP + port       very high traffic, non-HTTP (MQTT,    static IP per AZ, keeps the
                                             game servers, databases), low latency client IP, millions of req/s
GWLB     3      IP packets                   firewalls / inspection appliances     GENEVE tunnel to appliances
Classic  4/7    old mix                      (legacy, 2009 era)                    do not use for new work

ASG health check type   replaces an instance when ...
EC2 (default)           the VM itself is impaired or stopped (status checks fail)
ELB                     the above, OR the target group marks it unhealthy (/health fails)
```

🎬 **What happens when one server gets sick, step by step (round by round).** `shop-asg`
has min 2 / desired 2 / max 4, health check type ELB, grace 120 s. `shop-tg`
checks `GET /health` every 10 s, healthy after 2 passes, unhealthy after 3
fails. Servers: `i-1` in ap-south-1a and `i-2` in ap-south-1b, both healthy.

```
time / event                         state after it
-----------------------------------  ----------------------------------------------------
10:00:00 i-2's disk fills up,        i-2 still "healthy" in shop-tg (no check yet)
         /health now returns 500     ALB still sends ~half the requests to i-2
10:00:10 check 1 on i-2: 500         fail 1 of 3 -> still healthy, still gets traffic
10:00:20 check 2 on i-2: 500         fail 2 of 3 -> still healthy, still gets traffic
10:00:30 check 3 on i-2: 500         fail 3 of 3 -> i-2 UNHEALTHY in shop-tg
                                     ALB sends ALL new requests to i-1 (only healthy one)
10:00:31 ASG reads target health     i-2 HealthStatus=Unhealthy (type ELB sees it)
         (type ELB)                  ASG: desired 2, healthy InService 1 -> must fix
10:00:32 ASG terminates i-2          i-2: Terminating; deregistered from shop-tg,
                                     draining: in-flight requests may finish (delay)
10:00:33 ASG launches i-3            from shop-lt, in ap-south-1b (keeps AZs balanced)
                                     i-3: Pending; grace period 120 s starts
10:01:05 i-3 boots, user data runs   python http.server on 8080 up, /health = 200
10:01:06 i-3 registered in shop-tg   target state: initial (not yet trusted)
10:01:15 check 1 on i-3: 200         pass 1 of 2 -> still initial, no traffic
10:01:25 check 2 on i-3: 200         pass 2 of 2 -> i-3 HEALTHY, ALB sends it traffic
10:01:26 ASG compares                InService healthy = 2 = desired 2 -> nothing to do
                                     (loop stops; checks keep running every 10 s)
```

Without health check type ELB (the default is EC2), the ASG would see that
`i-2`'s VM is running fine and never replace it: the ALB would just keep
skipping it, and you would run on one server until a human noticed.

## Learn

### 1. The pieces and how they connect

```
DNS name -> ALB (nodes in 2+ public subnets) -> listener :80 -> rule -> target group -> targets
                                                                            ^
                                                  Auto Scaling group registers/deregisters
                                                  instances built from the launch template
```

1. The **ALB** lives in at least two public subnets in different AZs. AWS
   runs ALB nodes there and gives you a DNS name. Never use its IPs: they
   change.
2. A **listener** waits on a protocol and port. Its **rules** match on host,
   path, header, method, source IP or query string and pick an action:
   forward to a target group, redirect (HTTP -> HTTPS), or a fixed response.
3. A **target group** holds targets and the **health check**. One ALB can
   serve many target groups (`/api/*` to the API servers, `/` to the web
   servers).
4. The **ASG** creates instances from a **launch template**, puts them in its
   subnets, and registers them in its target groups automatically.

| Thing | AWS | Azure | GCP |
|---|---|---|---|
| layer 7 LB | Application Load Balancer | Application Gateway (or Front Door, global) | external/internal Application Load Balancer |
| layer 4 LB | Network Load Balancer | Azure Load Balancer | passthrough Network Load Balancer |
| group of identical VMs | Auto Scaling group | Virtual Machine Scale Set | Managed instance group (MIG) + autoscaler |
| VM recipe | launch template | scale set model | instance template |

### 2. Launch template: the recipe

```
$ jq -c "{ImageId, InstanceType, SecurityGroupIds, MetadataOptions, UserData: (.UserData[:24] + \"...\")}" /lab/lt.json
{"ImageId":"ami-0717b6e82876e98bf","InstanceType":"t3.micro","SecurityGroupIds":["sg-b98e844f10ab5f8a0"],"MetadataOptions":{"HttpTokens":"required","HttpEndpoint":"enabled"},"UserData":"IyEvYmluL2Jhc2gKIyBCb290..."}
$ aws ec2 create-launch-template --launch-template-name shop-lt --version-description v1 --launch-template-data file:///lab/lt.json --query "LaunchTemplate.[LaunchTemplateName,LaunchTemplateId,LatestVersionNumber]" --output text
shop-lt	lt-2e2494f544aef918d	1
```

1. It holds everything `run-instances` took in lesson 10, except the subnet
   (the ASG picks subnets).
2. **User data must be base64 here.** `IyEvYmluL2Jhc2gK` is base64 for
   `#!/bin/bash\n`. With `run-instances` the CLI encoded it for you; inside
   launch template JSON it does not. Plain text gives a template that boots
   servers which run nothing.
3. Templates are **versioned**. A change creates version 2; the ASG uses
   `$Latest`, `$Default` or a fixed number. Rolling the fleet to a new
   version is an **instance refresh** (`aws autoscaling
   start-instance-refresh`).

### 3. Target group and health checks

```
$ aws elbv2 create-target-group --name shop-tg --protocol HTTP --port 8080 --vpc-id $VPC --target-type instance --health-check-path /health --health-check-interval-seconds 10 --healthy-threshold-count 2 --unhealthy-threshold-count 3 --matcher HttpCode=200 --query "TargetGroups[0].[TargetGroupName,Protocol,Port,HealthCheckPath,HealthCheckIntervalSeconds,HealthCheckTimeoutSeconds,HealthyThresholdCount,UnhealthyThresholdCount]" --output text
shop-tg	HTTP	8080	/health	10	5	2	3
```

1. Each ALB node checks each target every **interval** (10 s here), waits up
   to **timeout** (5 s) for an answer, and expects a code from the
   **matcher** (200).
2. Time to be pulled out: about interval x unhealthy threshold = 30 s. Time to
   be trusted: interval x healthy threshold = 20 s. AWS's defaults (30 s, 5
   healthy, 2 unhealthy) are slower; tune them.
3. A good `/health` is cheap and honest: it returns 200 when this server can
   do its job (process up, maybe a quick DB ping). Do not make it call five
   other services: one slow dependency would mark every server unhealthy at
   once.
4. Target states you will see: `initial` (being checked first time),
   `healthy`, `unhealthy`, `unused` (not in an enabled AZ), `draining`
   (being deregistered; in-flight requests finish within the
   deregistration delay, default 300 s, often lowered to 30-60 s).
5. The app's security group must allow the health check port from the ALB's
   security group, or every target is unhealthy with "Request timed out".

### 4. The ALB and its listener

```
$ aws elbv2 create-load-balancer --name shop-alb --type application --scheme internet-facing --subnets $PA $PB --security-groups $ALBSG --query "LoadBalancers[0].[DNSName,Scheme,State.Code,AvailabilityZones[].ZoneName]" --output json
[
    "shop-alb-1.ap-south-1.elb.amazonaws.com",
    "internet-facing",
    "provisioning",
    [
        "ap-south-1a",
        "ap-south-1b"
    ]
]
$ aws elbv2 create-listener --load-balancer-arn $ALB --protocol HTTP --port 80 --default-actions Type=forward,TargetGroupArn=$TG --query "Listeners[0].[Port,Protocol,DefaultActions[0].Type]" --output text
80	HTTP	forward
```

1. `internet-facing` needs public subnets (route to an internet gateway);
   `internal` ALBs sit in private subnets for service-to-service traffic.
2. An ALB needs subnets in **at least two AZs**.
3. In production: an **HTTPS :443** listener with a free ACM certificate
   (TLS terminates at the ALB), and the :80 listener only redirects to 443.
   Point your domain at the ALB with a Route 53 alias record (lesson 14).
4. The ALB adds `X-Forwarded-For` (the client's real IP) and
   `X-Forwarded-Proto` headers, because the app only sees the ALB's IP.
5. **Cross-zone load balancing**: ALB nodes in 1a can send to targets in 1b.
   It is always on for ALBs (it can be turned off per target group), off by
   default for NLBs. The fake AWS reports
   `load_balancing.cross_zone.enabled false` for the ALB; real AWS behaves as
   described.
6. **Sticky sessions** pin a client to a target with a cookie:
   ```
   $ aws elbv2 modify-target-group-attributes --target-group-arn $TG --attributes Key=stickiness.enabled,Value=true Key=stickiness.type,Value=lb_cookie Key=stickiness.lb_cookie.duration_seconds,Value=3600 --query 'Attributes[?starts_with(Key,`stickiness`)]' --output text
   stickiness.enabled	true
   stickiness.type	lb_cookie
   stickiness.lb_cookie.duration_seconds	3600
   ```
   Useful for old apps that keep sessions in memory; it makes load uneven and
   loses the session when that server dies. Better: keep sessions in Redis or
   the database and leave stickiness off.
7. An NLB is created the same way with `--type network`. It keeps the
   client's IP, gives one static IP per AZ (or your Elastic IPs), and can
   have security groups only if you attach them when you create it.

### 5. The Auto Scaling group

```
$ aws autoscaling create-auto-scaling-group --auto-scaling-group-name shop-asg --launch-template "LaunchTemplateName=shop-lt,Version=\$Latest" --min-size 2 --desired-capacity 2 --max-size 4 --vpc-zone-identifier "$AA,$AB" --target-group-arns $TG --health-check-type ELB --health-check-grace-period 120 --tags Key=Name,Value=shop-web,PropagateAtLaunch=true
$ aws autoscaling describe-auto-scaling-groups --auto-scaling-group-names shop-asg --query "AutoScalingGroups[0].Instances[].[InstanceId,AvailabilityZone,LifecycleState,HealthStatus]" --output table
----------------------------------------------------------------
|                   DescribeAutoScalingGroups                  |
+----------------------+--------------+------------+-----------+
|  i-21726b6d902f06fd9 |  ap-south-1a |  InService |  Healthy  |
|  i-e9066919be388a7c9 |  ap-south-1a |  InService |  Healthy  |
+----------------------+--------------+------------+-----------+
$ aws elbv2 describe-target-health --target-group-arn $TG --query "TargetHealthDescriptions[].[Target.Id,Target.Port,TargetHealth.State]" --output table
--------------------------------------------
|           DescribeTargetHealth           |
+----------------------+-------+-----------+
|  i-e9066919be388a7c9 |  8080 |  healthy  |
|  i-21726b6d902f06fd9 |  8080 |  healthy  |
+----------------------+-------+-----------+
```

1. `--vpc-zone-identifier` lists the **private** app subnets. Servers get no
   public IP; only the ALB is reachable from the internet.
2. The ASG keeps the count at **desired**, never below **min** or above
   **max**, and spreads instances evenly across the AZs.
3. **Honest note:** the fake AWS put both instances in ap-south-1a and marks
   targets `healthy` at once although nothing boots. Real AWS would place one
   in 1a and one in 1b, show `initial` while the servers boot, and only then
   `healthy` (if `/health` really answers).
4. **Health check grace period** (120 s): after launch, the ASG ignores
   failed health checks for this long, so a server still booting is not
   killed in a loop.
5. Instance **lifecycle states**: `Pending` -> `InService` -> `Terminating`
   -> `Terminated`, plus `Standby` (taken out of service by you, for
   debugging) and lifecycle hooks (`Pending:Wait`, `Terminating:Wait`) where a
   script can prepare or drain a server.

### 6. Scaling policies

```
$ aws autoscaling put-scaling-policy --auto-scaling-group-name shop-asg --policy-name cpu-50 --policy-type TargetTrackingScaling --target-tracking-configuration '{"PredefinedMetricSpecification":{"PredefinedMetricType":"ASGAverageCPUUtilization"},"TargetValue":50.0}' --query PolicyARN --output text
None
```

(The fake AWS stores the policy but returns no ARN and creates no alarms. Real
AWS returns the policy ARN and creates two CloudWatch alarms for you, one for
"too high" and one for "too low".)

How **target tracking** decides, worked example:

1. 2 servers, average CPU 90%, target 50%.
2. New desired = ceil(2 x 90 / 50) = ceil(3.6) = **4** (within max 4).
3. Two more servers launch; load spreads; average falls to about 45%.
4. Later traffic drops: 4 servers at 20% -> ceil(4 x 20 / 50) = 2. Scale-in
   is deliberately slower (it waits longer before removing servers) so a
   short dip does not remove capacity you need a minute later.
5. It never goes below min 2, never above max 4.

Other kinds: **step scaling** (if CPU > 70% add 2, > 90% add 4), **scheduled
scaling** (desired 6 every day at 19:00 IST for the evening rush),
**predictive scaling** (learns daily patterns). Good metrics besides CPU:
`ALBRequestCountPerTarget` (requests per server), queue depth for workers.

**Scale-in protection** stops the ASG from choosing a given instance when
scaling in: `aws autoscaling set-instance-protection --instance-ids ...
--protected-from-scale-in`. It does not protect against health-check
replacement or manual termination.

### 7. Watch a replacement

```
$ aws autoscaling terminate-instance-in-auto-scaling-group --instance-id $ID --no-should-decrement-desired-capacity --query "Activity.[StatusCode,Description]" --output text
InProgress	Terminating EC2 instance: i-21726b6d902f06fd9
$ aws autoscaling describe-auto-scaling-groups --auto-scaling-group-names shop-asg --query "AutoScalingGroups[0].Instances[].[InstanceId,AvailabilityZone,LifecycleState,HealthStatus]" --output table
----------------------------------------------------------------
|                   DescribeAutoScalingGroups                  |
+----------------------+--------------+------------+-----------+
|  i-e9066919be388a7c9 |  ap-south-1a |  InService |  Healthy  |
|  i-b23bff869cd740c80 |  ap-south-1a |  InService |  Healthy  |
+----------------------+--------------+------------+-----------+
```

`i-21726...` is gone, `i-b23bf...` is new: desired stayed 2, so the group
launched a replacement. With `--should-decrement-desired-capacity` instead,
desired would drop to 1 and nothing would replace it (but never below min).

### 8. High availability, put together

1. **Two or more AZs** for the ALB and the ASG. If ap-south-1a fails, the ALB
   stops using its 1a node, and the ASG launches replacements in 1b until
   desired (2) is met again. You briefly run on 1 server, so size `min` for
   "one AZ down" (many teams run min 3 over 3 AZs, or set the target so the
   survivors can carry the load).
2. **Stateless servers**: no data only on one server. Sessions in Redis or
   the DB, files in S3, database in RDS Multi-AZ (lesson 13).
3. **Health checks that mean something**, and health check type **ELB** on
   the ASG.
4. **Immutable deploys**: new launch template version + instance refresh, not
   SSH-and-edit.
5. **Draining** and graceful shutdown so deploys and scale-ins do not cut
   requests.

## Do it
Open the lab: build `shop-lt` (with base64 user data and IMDSv2), `shop-tg`
with a fast `/health` check, the internet-facing `shop-alb` with a listener on
80, `shop-asg` across two private subnets attached to the target group, a
CPU 50% target-tracking policy; then kill a server and watch the group replace
it, and answer two availability questions.

## Check yourself
Take the quiz: ALB vs NLB, listeners and target groups, health check timing,
min/desired/max, target tracking math, health check type EC2 vs ELB, and what
happens when an AZ fails.

## Interview angle
"Design a highly available web tier on AWS" expects: Route 53 -> ALB in 2-3
AZs (HTTPS with ACM) -> ASG of stateless servers in private subnets from a
launch template -> RDS Multi-AZ, with target tracking scaling and ELB health
checks. Follow-ups: ALB vs NLB, why health checks should be shallow, how
sticky sessions hurt, how a deploy rolls out (instance refresh, blue/green
target groups), and "an AZ fails: what happens, second by second?".
