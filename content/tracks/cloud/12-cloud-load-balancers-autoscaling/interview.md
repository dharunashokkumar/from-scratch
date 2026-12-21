### Q: Design a highly available web tier for Ravi's shop on AWS.
**Mode:** no-ai

```
Route 53 alias shop.example.in
  -> ALB (internet-facing, public subnets in ap-south-1a/1b/1c, alb-sg: 443 from anywhere)
       listener 443 (ACM cert) -> rules -> target group shop-tg (/health)
       listener 80 -> redirect to 443
  -> ASG shop-asg (private app subnets in 3 AZs, app-sg: 8080 from alb-sg)
       launch template: baked AMI, IMDSv2, instance role, small user data
       min 3 / desired 3 / max 12, health check type ELB, grace 120 s
       target tracking: ALBRequestCountPerTarget or CPU 50%
  -> RDS Postgres Multi-AZ (db-sg: 5432 from app-sg), Redis for sessions, S3 + CloudFront for images
```

Why each part: two or more AZs so an AZ failure leaves capacity; stateless
servers so any one can die; ELB health check type so a sick app (not just a
dead VM) is replaced; min sized so the surviving AZs carry the load; deploys by
new launch template version + instance refresh (or blue/green target groups);
CloudWatch alarms on 5xx rate, target response time, unhealthy host count.

**Follow-ups:**
- Why 3 AZs and min 3 rather than 2 and min 2? (Losing one AZ leaves 2 of 3 servers (67%) instead of 1 of 2 (50%).)
- Where does TLS end, and is ALB->app traffic encrypted? (At the ALB with ACM; inside the VPC it is plain HTTP unless compliance asks for re-encryption with HTTPS targets.)

### Q: ALB vs NLB: when do you use which?
**Mode:** no-ai

| | ALB | NLB |
|---|---|---|
| Layer | 7 (HTTP/HTTPS, gRPC, WebSocket) | 4 (TCP, UDP, TLS) |
| Routing | host, path, header, method, query, source IP rules | port only |
| TLS | terminates, SNI, many certs | can terminate TLS or pass through |
| IPs | changing, use the DNS name | one static IP per AZ, Elastic IPs possible |
| Client IP at the app | in `X-Forwarded-For` | preserved as the source IP |
| Extras | WAF, Cognito/OIDC auth, redirects, fixed responses, Lambda targets | extreme throughput, very low latency, PrivateLink |

Web apps and APIs: ALB. Non-HTTP protocols, fixed IPs for allow-lists,
millions of connections, or exposing a service over PrivateLink: NLB. A common
combo is NLB in front of ALB when someone needs static IPs and layer 7
routing.

**Follow-ups:**
- What is the Gateway Load Balancer for? (Sending traffic through a fleet of firewall/inspection appliances using GENEVE.)
- Why not the Classic Load Balancer? (Legacy; fewer features, no path routing; AWS is retiring it.)

### Q: Targets keep flapping between healthy and unhealthy and the ASG keeps replacing servers. How do you debug it?
**Mode:** no-ai

1. `aws elbv2 describe-target-health` gives a **reason** per target:
   `Target.Timeout` (network or a slow app), `Target.ResponseCodeMismatch`
   (wrong code, often a 301 redirect or 404 on the health path),
   `Target.FailedHealthChecks`.
2. Timeouts: `app-sg` must allow the health check port from `alb-sg`; the
   app must listen on `0.0.0.0`; NACLs need return ports.
3. Mismatch: the path exists? Returns exactly 200 (or widen the matcher to
   `200-299`)? Not behind auth?
4. Flapping under load: the health endpoint is too heavy (calls the DB and
   other services) or the server is CPU-starved (t3 out of credits). Make
   `/health` shallow, raise the timeout, scale on a better metric.
5. Replaced during boot: the grace period is shorter than the boot time
   (big user data). Raise it, or bake an AMI so boot is fast.
6. Check the ASG's activity history (`describe-scaling-activities`) for the
   reason each instance was terminated.

**Follow-ups:**
- Deep vs shallow health checks: what is the risk of deep ones? (A shared dependency fails, every target is marked unhealthy at once, and the ALB has nowhere to send traffic. ALB then "fails open" and sends to all, but the ASG may still churn.)

### Q: Explain target tracking scaling with numbers, and how you would scale a queue worker fleet instead of a web fleet.
**Mode:** no-ai

Target tracking keeps a metric near a target by changing desired capacity
roughly in proportion: desired = ceil(current x metric / target). 2 servers at
90% CPU with a 50% target -> ceil(3.6) = 4. AWS creates the alarms; scale-out
reacts in minutes, scale-in waits longer, and min/max bound it.

Web fleet: CPU or better `ALBRequestCountPerTarget` (requests per server).
Queue workers: the right signal is backlog per worker: (SQS
`ApproximateNumberOfMessagesVisible`) / (InService instances), published as a
custom metric, with a target like "100 messages per worker" derived from how
long a message takes and the acceptable delay. Scale-in protection or
lifecycle hooks let a worker finish its current message before it is
terminated.

**Follow-ups:**
- Why might scaling on CPU fail for a Node.js API? (Single-threaded, latency rises before CPU looks high; use request count or latency.)
- Scheduled scaling: when? (Known peaks: a sale at 20:00 IST; scale out before the spike rather than after.)

### Q: An AI assistant wrote this Terraform for the Auto Scaling group. Review it.
**Mode:** ai-pair

```hcl
resource "aws_launch_template" "shop" {
  name          = "shop-lt"
  image_id      = "ami-0717b6e82876e98bf"
  instance_type = "t3.micro"
  user_data     = file("user-data.sh")
  vpc_security_group_ids = [aws_security_group.app.id]
}

resource "aws_autoscaling_group" "shop" {
  name                = "shop-asg"
  min_size            = 1
  max_size            = 4
  desired_capacity    = 1
  vpc_zone_identifier = [aws_subnet.public_a.id]
  target_group_arns   = [aws_lb_target_group.shop.arn]
  launch_template {
    id = aws_launch_template.shop.id
  }
}
```

Problems, most serious first:
1. **One subnet in one AZ** (`public_a`) and **min 1**: no high availability at
   all. Use the private app subnets in at least two AZs and min 2 (or 3).
2. **Public subnet**: app servers should live in private subnets; only the ALB
   is public.
3. **`user_data = file(...)` without base64**: `aws_launch_template` expects
   base64. Use `filebase64("user-data.sh")` (or `base64encode(...)`), or the
   servers boot without running the script.
4. **No `health_check_type = "ELB"`** (default EC2) and no grace period: sick
   apps are never replaced. Add `health_check_type = "ELB"` and
   `health_check_grace_period = 120`.
5. **No `version`** in the `launch_template` block: it uses the default
   version, so template changes never roll out. Use `version = "$Latest"` (or
   the template's `latest_version`) plus an `instance_refresh` block.
6. **Hard-coded AMI**: resolve it with an `aws_ssm_parameter` data source or a
   baked AMI.
7. **No IMDSv2**: add `metadata_options { http_tokens = "required" }`.
8. No scaling policy: add `aws_autoscaling_policy` with target tracking.
9. Setting `desired_capacity` in Terraform fights the scaling policy (every
   apply resets it). Usually leave it out, or `ignore_changes` on it.

How I verify: `terraform plan` shows two private subnets and ELB health
checks; after apply, `aws autoscaling describe-auto-scaling-groups` shows
instances spread across AZs; `describe-launch-template-versions` user data
decodes to the script; `describe-target-health` shows healthy targets;
terminate one instance and watch a replacement arrive.

**Follow-ups:**
- The AI suggests `desired_capacity = 4` "to be safe". Thoughts? (It pays for 4 all the time and conflicts with autoscaling; set min for safety and let the policy decide.)

### Q: Your AI pair wants to turn on sticky sessions because "users get logged out randomly". What do you say?
**Mode:** ai-pair

The random logouts mean sessions live in each server's memory: a request that
lands on another server has no session. Stickiness hides that bug: load
becomes uneven (one server keeps its heavy users), and when a server is
replaced by the ASG or scaled in, everyone pinned to it is logged out anyway.
The real fix is to make servers stateless: store sessions in Redis
(ElastiCache) or the database, or use signed tokens (JWT in a secure cookie).
If stickiness is truly needed short-term, use a short duration and the
application cookie type, and plan the removal. Verify by logging in, killing
the server that served me, and confirming I am still logged in.

**Follow-ups:**
- What does the ALB do with sticky sessions when the pinned target becomes unhealthy? (Routes the client to a healthy target and sets a new cookie; the in-memory session is lost.)
